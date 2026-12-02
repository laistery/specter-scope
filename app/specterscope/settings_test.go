package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanLook_DropsAnythingMalformed(t *testing.T) {
	in := Look{
		Skin:     "cat",
		Variants: map[string]string{"cat": "white", "Bad Key": "x", "mummy": "../etc", "__proto__": "x", "pumpkin": "blue"},
		Motion:   "lively",
	}
	got := CleanLook(in)
	if got.Skin != "cat" || got.Motion != "lively" || got.Variants["cat"] != "white" || got.Variants["pumpkin"] != "blue" {
		t.Fatalf("good values lost: %+v", got)
	}
	if len(got.Variants) != 2 {
		t.Fatalf("bad values kept: %+v", got.Variants)
	}
	bad := CleanLook(Look{Skin: "<script>", Motion: "frenzy"})
	if bad.Skin != "" || bad.Motion != "" {
		t.Fatalf("junk accepted: %+v", bad)
	}
	many := Look{Variants: map[string]string{}}
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"} {
		many.Variants[k] = "x"
	}
	if len(CleanLook(many).Variants) > 8 {
		t.Fatal("too many variants kept")
	}
}

func TestSettings_SavesAndReloads(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "look.json")
	s := LoadSettings(p)
	if err := s.Set(Look{Skin: "mummy", Variants: map[string]string{"mummy": "gold"}, Motion: "show"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p + ".tmp"); err == nil {
		t.Fatal("temp file left behind")
	}
	again := LoadSettings(p).Get()
	if again.Skin != "mummy" || again.Variants["mummy"] != "gold" || again.Motion != "show" {
		t.Fatalf("not restored: %+v", again)
	}
	if b, _ := os.ReadFile(p); len(b) > maxLookBytes {
		t.Fatal("file too large")
	}
}

func TestSettings_QuietIsSavedAndChangesAreAnnounced(t *testing.T) {
	p := filepath.Join(t.TempDir(), "look.json")
	s := LoadSettings(p)
	var heard []Look
	s.OnChange = func(l Look) { heard = append(heard, l) }
	if err := s.Set(Look{Skin: "cat", Quiet: true, Motion: "lively"}); err != nil {
		t.Fatal(err)
	}
	if len(heard) != 1 || !heard[0].Quiet || heard[0].Skin != "cat" {
		t.Fatalf("callback: %+v", heard)
	}
	if g := LoadSettings(p).Get(); !g.Quiet || g.Skin != "cat" {
		t.Fatalf("not restored: %+v", g)
	}
	// the callback must be free to read the settings again without deadlocking
	s.OnChange = func(l Look) { _ = s.Get() }
	if err := s.Set(Look{Skin: "mummy"}); err != nil {
		t.Fatal(err)
	}
}

func TestSettings_ViewIsKeptOnlyIfItIsAKnownView(t *testing.T) {
	if got := CleanLook(Look{View: "small"}); got.View != "small" {
		t.Fatalf("small lost: %+v", got)
	}
	for _, bad := range []string{"", "tiny", "Large", "<script>", "../x", "__proto__"} {
		if got := CleanLook(Look{View: bad}); got.View != "" {
			t.Fatalf("%q accepted", bad)
		}
	}
	p := filepath.Join(t.TempDir(), "look.json")
	s := LoadSettings(p)
	s.Set(Look{View: "small", Skin: "cat"})
	if g := LoadSettings(p).Get(); g.View != "small" || viewOf(g) != "small" {
		t.Fatalf("not restored: %+v", g)
	}
	if viewOf(Look{}) != "large" || viewOf(Look{View: "x"}) != "large" {
		t.Fatal("the default view is large")
	}
}

func TestSettings_BrokenFileIsIgnored(t *testing.T) {
	p := filepath.Join(t.TempDir(), "look.json")
	os.WriteFile(p, []byte("{not json"), 0o600)
	if g := LoadSettings(p).Get(); g.Skin != "" || len(g.Variants) != 0 {
		t.Fatalf("garbage was loaded: %+v", g)
	}
	os.WriteFile(p, []byte(`{"skin":"cat\u0000","motion":"x"}`), 0o600)
	if g := LoadSettings(p).Get(); g.Skin != "" || g.Motion != "" {
		t.Fatalf("junk was loaded: %+v", g)
	}
}

func TestSettingsHandler(t *testing.T) {
	s := LoadSettings(filepath.Join(t.TempDir(), "look.json"))
	h := s.Handler(http.NotFoundHandler())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/look", strings.NewReader(`{"skin":"cat","variants":{"cat":"tabby"},"motion":"lively"}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("POST got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/look", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"tabby"`) {
		t.Fatalf("GET got %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/look", strings.NewReader(strings.Repeat("x", 5000))))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized POST got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/look", strings.NewReader("nope")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad JSON got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/look", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/other", nil))
	if rec.Code != 404 {
		t.Fatalf("other path got %d", rec.Code)
	}
}
