package main

// Extra gateways: other Magpie-compatible gateways (for example one on another computer) that the user adds with an
// address and a read key. Only their quotas are read, and only by GET. A gateway's key is kept in the operating system's
// credential store (Windows Credential Manager), never in the settings file, the snapshot or the page.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	maxGateways    = 5
	maxKeyBytes    = 512
	maxGatewayFile = 16 << 10
	gatewayTimeout = 3 * time.Second
	keyringService = "SpecterScope"
)

var gatewayName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,23}$`)

// Gateway is one extra gateway. It has no key field on purpose.
type Gateway struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
}

// ValidateGateway says whether one entry is acceptable. Plain http is allowed only for this computer.
func ValidateGateway(g Gateway) error {
	if !gatewayName.MatchString(g.Name) {
		return errors.New("name: 1 to 24 lowercase letters, digits or dashes")
	}
	if len(g.URL) > 200 {
		return errors.New("address: too long")
	}
	u, err := url.Parse(g.URL)
	if err != nil || u.Host == "" {
		return errors.New("address: needs https:// and a host name")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("address: no user name, query or fragment")
	}
	if u.Path != "" && u.Path != "/" {
		return errors.New("address: give the gateway's root address, without a path")
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !isLoopbackHost(u.Hostname()) {
			return errors.New("address: plain http is only allowed for localhost; use https for other computers")
		}
	default:
		return errors.New("address: must start with https:// (or http:// for localhost)")
	}
	return nil
}

func isLoopbackHost(h string) bool {
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// ValidateGatewayList checks the whole list: at most five entries, unique names, every entry valid.
func ValidateGatewayList(list []Gateway) error {
	if len(list) > maxGateways {
		return fmt.Errorf("at most %d gateways", maxGateways)
	}
	seen := map[string]bool{}
	for _, g := range list {
		if err := ValidateGateway(g); err != nil {
			return err
		}
		if seen[g.Name] {
			return errors.New("two gateways have the same name")
		}
		seen[g.Name] = true
	}
	return nil
}

// ValidateKey: one line, printable, no spaces at the ends, a sane length.
func ValidateKey(key string) error {
	if key == "" || len(key) > maxKeyBytes {
		return errors.New("key: 1 to 512 characters")
	}
	for _, r := range key {
		if r < 0x21 || r == 0x7f {
			return errors.New("key: no spaces or control characters")
		}
	}
	return nil
}

// LoadGateways reads the saved list. Anything malformed is dropped rather than repaired.
func LoadGateways(path string) []Gateway {
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) > maxGatewayFile {
		return nil
	}
	var list []Gateway
	if json.Unmarshal(b, &list) != nil {
		return nil
	}
	out := []Gateway{}
	seen := map[string]bool{}
	for _, g := range list {
		if len(out) < maxGateways && !seen[g.Name] && ValidateGateway(g) == nil {
			seen[g.Name] = true
			out = append(out, g)
		}
	}
	return out
}

// SaveGateways writes the list atomically (temporary file, then rename). It holds no keys.
func SaveGateways(path string, list []Gateway) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(list)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// DefaultGatewaysPath is <user config dir>/specterscope/gateways.json.
func DefaultGatewaysPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "specterscope", "gateways.json")
}

// KeyStore keeps one key per gateway name in the operating system's credential store.
type KeyStore interface {
	Get(name string) (string, bool)
	Set(name, key string) error
	Delete(name string) error
}

type osKeyStore struct{}

func keyringUser(name string) string { return "gateway/" + name }

func (osKeyStore) Get(name string) (string, bool) {
	k, err := keyring.Get(keyringService, keyringUser(name))
	return k, err == nil && k != ""
}
func (osKeyStore) Set(name, key string) error {
	return keyring.Set(keyringService, keyringUser(name), key)
}
func (osKeyStore) Delete(name string) error { return keyring.Delete(keyringService, keyringUser(name)) }

// GatewayStore holds the list the user configured. It is shared by the settings window and the poller.
type GatewayStore struct {
	mu       sync.Mutex
	path     string
	keys     KeyStore
	list     []Gateway
	onChange func([]Gateway)
}

func NewGatewayStore(path string, keys KeyStore, onChange func([]Gateway)) *GatewayStore {
	return &GatewayStore{path: path, keys: keys, list: LoadGateways(path), onChange: onChange}
}

// Get returns a copy of the list.
func (s *GatewayStore) Get() []Gateway {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Gateway(nil), s.list...)
}

// Save adds or replaces the gateway with that name. A non-empty key is stored in the credential store.
func (s *GatewayStore) Save(g Gateway, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := append([]Gateway(nil), s.list...)
	replaced := false
	for i := range next {
		if next[i].Name == g.Name {
			next[i] = g
			replaced = true
		}
	}
	if !replaced {
		next = append(next, g)
	}
	if err := ValidateGatewayList(next); err != nil {
		return err
	}
	if key != "" {
		if err := ValidateKey(key); err != nil {
			return err
		}
		if err := s.keys.Set(g.Name, key); err != nil {
			return errors.New("the key could not be stored in the credential store")
		}
	}
	if err := SaveGateways(s.path, next); err != nil {
		return err
	}
	s.list = next
	s.notify(next)
	return nil
}

// Delete removes a gateway and its key.
func (s *GatewayStore) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := []Gateway{}
	for _, g := range s.list {
		if g.Name != name {
			next = append(next, g)
		}
	}
	_ = s.keys.Delete(name) // a missing key is fine
	if err := SaveGateways(s.path, next); err != nil {
		return err
	}
	s.list = next
	s.notify(next)
	return nil
}

func (s *GatewayStore) notify(list []Gateway) {
	if s.onChange != nil {
		s.onChange(append([]Gateway(nil), list...))
	}
}

// Handler serves the settings window's requests inside the app (there is no network port).
// GET lists the gateways without keys; POST /api/gateways/save and /api/gateways/delete change them.
func (s *GatewayStore) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/gateways":
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			type view struct {
				Name    string `json:"name"`
				URL     string `json:"url"`
				Enabled bool   `json:"enabled"`
				HasKey  bool   `json:"hasKey"`
			}
			out := []view{}
			for _, g := range s.Get() {
				_, has := s.keys.Get(g.Name)
				out = append(out, view{Name: g.Name, URL: g.URL, Enabled: g.Enabled, HasKey: has})
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			json.NewEncoder(w).Encode(out)
		case "/api/gateways/save", "/api/gateways/delete":
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			body, err := io.ReadAll(io.LimitReader(r.Body, maxGatewayFile+1))
			if err != nil || len(body) > maxGatewayFile {
				http.Error(w, "too large", http.StatusRequestEntityTooLarge)
				return
			}
			if r.URL.Path == "/api/gateways/delete" {
				var d struct {
					Name string `json:"name"`
				}
				if json.Unmarshal(body, &d) != nil || !gatewayName.MatchString(d.Name) {
					http.Error(w, "bad request", http.StatusBadRequest)
					return
				}
				if err := s.Delete(d.Name); err != nil {
					http.Error(w, "not saved", http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
			var in struct {
				Name    string `json:"name"`
				URL     string `json:"url"`
				Enabled bool   `json:"enabled"`
				Key     string `json:"key"`
			}
			if json.Unmarshal(body, &in) != nil {
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			if err := s.Save(Gateway{Name: in.Name, URL: in.URL, Enabled: in.Enabled}, in.Key); err != nil {
				// the reason is safe to show: it names the field, never a key
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// gatewayClient never follows a redirect: a key goes only to the address the user typed.
func gatewayClient() *http.Client {
	return &http.Client{
		Timeout:       gatewayTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// gatewayQuotas reads one gateway's quotas with its key, GET only. Only provider ids and remaining percentages are kept.
func gatewayQuotas(hc *http.Client, base, key string) ([]ProviderQuota, bool) {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(base, "/")+"/v1/magpie/quotas?kept=1", nil)
	if err != nil {
		return nil, false
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return nil, false
	}
	var q struct {
		Data []struct {
			Provider string `json:"provider"`
			Windows  []struct {
				Remaining any `json:"remaining"`
			} `json:"windows"`
		} `json:"data"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&q) != nil {
		return nil, false
	}
	list := make([]ProviderQuota, 0, len(q.Data))
	for _, d := range q.Data {
		pq := ProviderQuota{Provider: d.Provider}
		for _, w := range d.Windows {
			if f, ok := w.Remaining.(float64); ok {
				pq.Remaining = append(pq.Remaining, f)
			}
		}
		list = append(list, pq)
	}
	return list, true
}

// loopbackURL: the address is this computer. Only those may be used without a key.
func loopbackURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && isLoopbackHost(u.Hostname())
}

// pollGateways reads every enabled extra gateway. A remote gateway without a key is skipped. A gateway that fails
// drops out of the next poll, so no old numbers are kept as if they were current.
func (p *Poller) pollGateways() {
	if p.gateways == nil || p.keys == nil {
		return
	}
	hc := gatewayClient()
	fresh := map[string][]ProviderQuota{}
	for _, g := range p.gateways() {
		if !g.Enabled {
			continue
		}
		key, has := p.keys.Get(g.Name)
		if !has && !loopbackURL(g.URL) {
			continue
		}
		if list, ok := gatewayQuotas(hc, g.URL, key); ok {
			fresh[g.Name] = list
		}
	}
	p.mu.Lock()
	p.extra = fresh
	p.mu.Unlock()
}

// Subscriptions lists the provider ids the last poll saw (sorted, at most 40). The menu copies them.
func (p *Poller) Subscriptions() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	names := make([]string, 0, len(p.allQuotas))
	for _, q := range p.allQuotas {
		names = append(names, q.Provider)
	}
	sort.Strings(names)
	return names
}
