package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// memKeys stands in for the credential store.
type memKeys struct{ m map[string]string }

func newMemKeys() *memKeys { return &memKeys{m: map[string]string{}} }
func (k *memKeys) Get(name string) (string, bool) {
	v, ok := k.m[name]
	return v, ok
}
func (k *memKeys) Set(name, key string) error { k.m[name] = key; return nil }
func (k *memKeys) Delete(name string) error {
	if _, ok := k.m[name]; !ok {
		return errors.New("not found")
	}
	delete(k.m, name)
	return nil
}

func TestValidateGateway(t *testing.T) {
	good := []Gateway{
		{Name: "office", URL: "https://gw.example.com"},
		{Name: "mac-2", URL: "https://gw.example.com/"},
		{Name: "local", URL: "http://localhost:3425"},
		{Name: "local4", URL: "http://127.0.0.1:3425"},
	}
	for _, g := range good {
		if err := ValidateGateway(g); err != nil {
			t.Errorf("%+v should be accepted: %v", g, err)
		}
	}
	bad := map[string]Gateway{
		"plain http to another computer": {Name: "x", URL: "http://192.168.1.20:3425"},
		"name with a space":              {Name: "my gw", URL: "https://gw.example.com"},
		"name with a capital":            {Name: "Office", URL: "https://gw.example.com"},
		"empty name":                     {Name: "", URL: "https://gw.example.com"},
		"no scheme":                      {Name: "x", URL: "gw.example.com"},
		"ftp":                            {Name: "x", URL: "ftp://gw.example.com"},
		"user name in the address":       {Name: "x", URL: "https://me:pw@gw.example.com"},
		"a path":                         {Name: "x", URL: "https://gw.example.com/v1"},
		"a query":                        {Name: "x", URL: "https://gw.example.com/?k=1"},
		"too long":                       {Name: "x", URL: "https://" + strings.Repeat("a", 250) + ".com"},
	}
	for why, g := range bad {
		if ValidateGateway(g) == nil {
			t.Errorf("%s should be refused: %+v", why, g)
		}
	}
}

func TestValidateGatewayListAndKey(t *testing.T) {
	list := []Gateway{}
	for i := 0; i < 6; i++ {
		list = append(list, Gateway{Name: "g" + string(rune('a'+i)), URL: "https://gw.example.com"})
	}
	if ValidateGatewayList(list) == nil {
		t.Error("six gateways should be refused")
	}
	dup := []Gateway{{Name: "a", URL: "https://x.example.com"}, {Name: "a", URL: "https://y.example.com"}}
	if ValidateGatewayList(dup) == nil {
		t.Error("two gateways with one name should be refused")
	}
	for _, k := range []string{"", "has space", "tab\there", strings.Repeat("k", maxKeyBytes+1)} {
		if ValidateKey(k) == nil {
			t.Errorf("key %q should be refused", k)
		}
	}
	if ValidateKey("sk-abc_123.DEF") != nil {
		t.Error("a normal key should be accepted")
	}
}

func TestGatewaysFileHoldsNoKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "specterscope", "gateways.json")
	keys := newMemKeys()
	s := NewGatewayStore(path, keys, nil)
	if err := s.Save(Gateway{Name: "office", URL: "https://gw.example.com", Enabled: true}, "SECRET-KEY-123"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "SECRET-KEY-123") {
		t.Fatalf("the key was written to the settings file: %s", raw)
	}
	if keys.m["office"] != "SECRET-KEY-123" {
		t.Fatal("the key did not reach the credential store")
	}
	again := NewGatewayStore(path, newMemKeys(), nil)
	if got := again.Get(); len(got) != 1 || got[0].URL != "https://gw.example.com" {
		t.Fatalf("list not restored: %+v", got)
	}
}

func TestGatewayHandlerNeverShowsKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gateways.json")
	keys := newMemKeys()
	s := NewGatewayStore(path, keys, nil)
	h := s.Handler(http.NotFoundHandler())

	do := func(method, target, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, target, strings.NewReader(body)))
		return rec
	}
	if rec := do(http.MethodPost, "/api/gateways/save", `{"name":"office","url":"https://gw.example.com","enabled":true,"key":"SECRET-KEY-123"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("save got %d", rec.Code)
	}
	rec := do(http.MethodGet, "/api/gateways", "")
	if strings.Contains(rec.Body.String(), "SECRET-KEY-123") {
		t.Fatalf("the list shows the key: %s", rec.Body.String())
	}
	var view []map[string]any
	if json.Unmarshal(rec.Body.Bytes(), &view) != nil || len(view) != 1 || view[0]["hasKey"] != true {
		t.Fatalf("list wrong: %s", rec.Body.String())
	}
	if rec := do(http.MethodPost, "/api/gateways/save", `{"name":"bad","url":"http://10.0.0.5","key":"SECRET-KEY-123"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("an insecure address should be refused, got %d", rec.Code)
	} else if strings.Contains(rec.Body.String(), "SECRET-KEY-123") {
		t.Fatal("an error message echoes the key")
	}
	if rec := do(http.MethodPost, "/api/gateways/delete", `{"name":"office"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("delete got %d", rec.Code)
	}
	if _, ok := keys.m["office"]; ok {
		t.Fatal("the key stayed in the store after delete")
	}
	if rec := do(http.MethodGet, "/api/gateways/save", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET on save should be refused, got %d", rec.Code)
	}
}

func TestGatewayPollKeyOnlyToItsAddress_AndNoRedirects(t *testing.T) {
	const secret = "someone@example.com KEY-XYZ-789"
	var gotAuth string
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/magpie/quotas", func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte(`{"data":[{"provider":"mistral","email":"` + secret + `","windows":[{"remaining":42.5}]}]}`))
	})
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"provider":"redirected","windows":[{"remaining":1}]}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	// every path on this one redirects to the data above; a client that followed it would show "redirected"
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+"/moved", http.StatusFound)
	}))
	defer redir.Close()

	keys := newMemKeys()
	keys.m["office"] = "KEY-XYZ-789"
	gws := []Gateway{{Name: "office", URL: srv.URL, Enabled: true}, {Name: "off", URL: srv.URL, Enabled: false}}

	cfg := Config{BaseURL: "http://127.0.0.1:1", APIBase: "/v1/magpie", ExtraProviders: nil}
	p := NewPoller(cfg)
	p.gateways = func() []Gateway { return gws }
	p.keys = keys
	p.pollGateways()
	p.pollQuotas()

	if gotAuth != "Bearer KEY-XYZ-789" {
		t.Fatalf("the key was not sent to the configured gateway: %q", gotAuth)
	}
	snap := p.Snapshot()
	body, _ := json.Marshal(snap)
	if strings.Contains(string(body), "example.com") || strings.Contains(string(body), "KEY-XYZ") {
		t.Fatalf("a secret reached the snapshot: %s", body)
	}
	found := false
	for _, q := range snap.Quotas {
		if q.Provider == "mistral" && q.Pct == 42.5 {
			found = true
		}
	}
	if !found {
		t.Fatalf("the gateway's quota is missing: %+v", snap.Quotas)
	}
	if !hasSub(snap.Subs, "mistral", 42.5) {
		t.Fatalf("the subscription list is missing the provider: %+v", snap.Subs)
	}

	// a redirect must not be followed: the key would go to another address
	p2 := NewPoller(cfg)
	p2.gateways = func() []Gateway { return []Gateway{{Name: "r", URL: redir.URL, Enabled: true}} }
	keys.m["r"] = "KEY-XYZ-789"
	p2.keys = keys
	p2.pollGateways()
	p2.pollQuotas()
	for _, q := range p2.Snapshot().Quotas {
		if q.Provider == "redirected" {
			t.Fatal("a redirect was followed")
		}
	}
}

func hasSub(list []Quota, provider string, pct float64) bool {
	for _, q := range list {
		if q.Provider == provider && q.Pct == pct {
			return true
		}
	}
	return false
}

// Regression: a provider that is not in use and not pinned in QUOTA_PROVIDERS (here dumate) must still be
// in the subscription list, or choosing it in the menu shows some other provider's number.
func TestSubscriptionListHasProvidersOutsideTheQuotaList(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/magpie/quotas", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"provider":"kiro","windows":[{"remaining":94.7}]},{"provider":"dumate","windows":[{"remaining":9.75396}]}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	p := NewPoller(Config{BaseURL: srv.URL, APIBase: "/v1/magpie", ExtraProviders: []string{"kiro"}})
	p.pollQuotas()
	snap := p.Snapshot()
	if !hasSub(snap.Subs, "dumate", 9.8) {
		t.Fatalf("dumate is missing from the subscription list: %+v", snap.Subs)
	}
	if got := p.Subscriptions(); !containsString(got, "dumate") || !containsString(got, "kiro") {
		t.Fatalf("menu names: %v", got)
	}
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
