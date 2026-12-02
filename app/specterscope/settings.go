package main

// The one thing this program writes to disk: which skin, which colour variant and which motion level you chose.
// It lives in the per-user config folder, never next to Magpie, and holds nothing but a few short names.

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

var nameRe = regexp.MustCompile(`^[a-z]{1,16}$`)

const maxLookBytes = 1024

// Look is the saved choice. Every name is checked against a strict pattern; the page checks them
// against its own lists again before using them.
type Look struct {
	Skin     string            `json:"skin"`
	Variants map[string]string `json:"variants"`
	Motion   string            `json:"motion"`
	Quiet    bool              `json:"quiet"`
	View     string            `json:"view"` // large or small
	Sub      string            `json:"sub"`  // the subscription the face follows: "auto" (the tightest) or a provider id
}

var motionLevels = map[string]bool{"calm": true, "lively": true, "show": true}

// CleanLook keeps only well-formed short names; anything else is dropped, not repaired.
func CleanLook(in Look) Look {
	out := Look{Variants: map[string]string{}}
	if nameRe.MatchString(in.Skin) {
		out.Skin = in.Skin
	}
	n := 0
	for k, v := range in.Variants {
		if n >= 8 {
			break
		}
		if nameRe.MatchString(k) && nameRe.MatchString(v) {
			out.Variants[k] = v
			n++
		}
	}
	if motionLevels[in.Motion] {
		out.Motion = in.Motion
	}
	out.Quiet = in.Quiet
	if in.Sub == "auto" || providerID.MatchString(in.Sub) {
		out.Sub = in.Sub
	}
	if ValidView(in.View) {
		out.View = in.View
	}
	return out
}

type Settings struct {
	path string
	mu   sync.Mutex
	cur  Look
	// OnChange, if set, is told about every stored choice (used to keep the right-click menu's ticks in step).
	OnChange func(Look)
}

// DefaultSettingsPath is <user config dir>/specterscope/look.json.
func DefaultSettingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "specterscope", "look.json")
}

func LoadSettings(path string) *Settings {
	s := &Settings{path: path, cur: Look{Variants: map[string]string{}}}
	if path == "" {
		return s
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) > maxLookBytes {
		return s
	}
	var l Look
	if json.Unmarshal(b, &l) == nil {
		s.cur = CleanLook(l)
	}
	return s
}

func (s *Settings) Get() Look {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := Look{Skin: s.cur.Skin, Motion: s.cur.Motion, Quiet: s.cur.Quiet, View: s.cur.View, Sub: s.cur.Sub, Variants: map[string]string{}}
	for k, v := range s.cur.Variants {
		cp.Variants[k] = v
	}
	return cp
}

// Set stores the cleaned choice and writes it out atomically (temp file, then rename).
func (s *Settings) Set(l Look) error {
	l = CleanLook(l)
	s.mu.Lock()
	s.cur = l
	cb := s.OnChange
	err := s.write(l)
	s.mu.Unlock()
	if cb != nil {
		cb(l)
	}
	return err
}

func (s *Settings) write(l Look) error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Handler serves GET and POST /api/look inside the app (there is no network port). Everything else goes on to next.
func (s *Settings) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/look" {
			next.ServeHTTP(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			json.NewEncoder(w).Encode(s.Get())
		case http.MethodPost:
			body, err := io.ReadAll(io.LimitReader(r.Body, maxLookBytes+1))
			if err != nil || len(body) > maxLookBytes {
				http.Error(w, "too large", http.StatusRequestEntityTooLarge)
				return
			}
			var l Look
			if json.Unmarshal(body, &l) != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			if err := s.Set(l); err != nil {
				http.Error(w, "not saved", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
