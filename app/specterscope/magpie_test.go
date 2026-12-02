package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestIsRealError(t *testing.T) {
	if IsRealError(499) || IsRealError(200) || IsRealError(0) {
		t.Fatal("499/200/0 must not be errors")
	}
	if !IsRealError(429) || !IsRealError(503) || !IsRealError(530) {
		t.Fatal("429/503/530 must be errors")
	}
}

func TestSummarizeActive_ZombieAndQueue(t *testing.T) {
	in, q, old := SummarizeActive([]Active{{Ms: 8610963}, {Ms: 61000}, {Ms: 4000}}, zombieSeconds)
	if in != 3 || q != 0 || old != 61 {
		t.Fatalf("zombie: got %d %d %v", in, q, old)
	}
	in, q, old = SummarizeActive([]Active{
		{Ms: 400000, Phase: "slot"}, {Ms: 200000, Phase: "rpm"}, {Ms: 70000, Phase: "upstream"}, {Ms: 20000},
	}, zombieSeconds)
	if in != 4 || q != 2 || old != 70 {
		t.Fatalf("queued: got %d %d %v", in, q, old)
	}
}

func TestCountRecent(t *testing.T) {
	now := int64(100000)
	if e, s := CountRecent([]int64{now - 20000, now - 3000}, now); e != 2 || s {
		t.Fatalf("a: %d %v", e, s)
	}
	if e, s := CountRecent([]int64{now - 4000, now - 2000, now - 500}, now); e != 3 || !s {
		t.Fatalf("b: %d %v", e, s)
	}
	if e, _ := CountRecent([]int64{now - 40000}, now); e != 0 {
		t.Fatalf("c: %d", e)
	}
}

func TestPickQuota(t *testing.T) {
	list := []ProviderQuota{
		{Provider: "zcode", Remaining: []float64{73.6}},
		{Provider: "kiro", Remaining: []float64{100, 94.7}},
		{Provider: "qoder", Remaining: []float64{41.6}},
		{Provider: "bad name!", Remaining: []float64{1}},
	}
	q, ok := PickQuota(list, map[string]bool{"zcode": true}, []string{"kiro"})
	if !ok || q.Provider != "zcode" || q.Pct != 73.6 {
		t.Fatalf("zcode+kiro: %+v", q)
	}
	q, ok = PickQuota(list, nil, []string{"kiro"})
	if !ok || q.Provider != "kiro" || q.Pct != 94.7 {
		t.Fatalf("kiro alone: %+v", q)
	}
	q, _ = PickQuota(list, map[string]bool{"zcode": true, "qoder": true}, []string{"kiro"})
	if q.Provider != "qoder" {
		t.Fatalf("qoder: %+v", q)
	}
	if _, ok := PickQuota(nil, nil, []string{"kiro"}); ok {
		t.Fatal("empty list must give nothing")
	}
	q, _ = PickQuota([]ProviderQuota{{Provider: "kiro", Remaining: []float64{-5}}}, nil, []string{"kiro"})
	if q.Pct != 0 {
		t.Fatalf("clamp: %+v", q)
	}
}

func TestPickQuotas_OnePerProviderTightestFirst(t *testing.T) {
	list := []ProviderQuota{
		{Provider: "zcode", Remaining: []float64{73.6, 90}},
		{Provider: "kiro", Remaining: []float64{100, 94.7}},
		{Provider: "qoder", Remaining: []float64{41.6}},
		{Provider: "idle", Remaining: []float64{5}},
	}
	got := PickQuotas(list, map[string]bool{"zcode": true, "qoder": true}, []string{"kiro"}, 6)
	names := []string{}
	for _, q := range got {
		names = append(names, q.Provider)
	}
	if strings.Join(names, ",") != "qoder,zcode,kiro" || got[0].Pct != 41.6 || got[2].Pct != 94.7 {
		t.Fatalf("got %+v", got)
	}
	if len(PickQuotas(list, map[string]bool{"zcode": true, "qoder": true}, []string{"kiro"}, 2)) != 2 {
		t.Fatal("max not applied")
	}
}

func TestPickQuotas_SeveralAccountsOfOneProviderAreOneEntry(t *testing.T) {
	list := []ProviderQuota{
		{Provider: "raccoon", Remaining: []float64{60.1}},
		{Provider: "workbuddy", Remaining: []float64{62.9}},
		{Provider: "raccoon", Remaining: []float64{78.1, 90}},
		{Provider: "kiro", Remaining: []float64{81.2}},
	}
	got := PickQuotas(list, map[string]bool{"raccoon": true, "workbuddy": true}, []string{"kiro"}, 6)
	if len(got) != 3 || got[0].Provider != "raccoon" || got[0].Pct != 60.1 || got[1].Provider != "workbuddy" || got[2].Provider != "kiro" {
		t.Fatalf("got %+v", got)
	}
	// and in the other order the tightest still wins
	rev := []ProviderQuota{list[2], list[0]}
	if g := PickQuotas(rev, map[string]bool{"raccoon": true}, nil, 6); len(g) != 1 || g[0].Pct != 60.1 {
		t.Fatalf("reverse order: %+v", g)
	}
}

func TestRecentTps(t *testing.T) {
	now := time.Now()
	at := func(ago time.Duration) string { return now.Add(-ago).UTC().Format(time.RFC3339Nano) }
	rows := []Row{
		{T: at(20 * time.Second), Ms: 10000, TTFT: 2000, Out: 400}, // 8 s of generation
		{T: at(50 * time.Second), Ms: 6000, TTFT: 1000, Out: 250},  // 5 s
		{T: at(15 * time.Minute), Ms: 10000, Out: 99999},           // too old
		{T: at(10 * time.Second), Ms: 100, TTFT: 50, Out: 5000},    // too short to measure
		{T: at(10 * time.Second), Ms: 9000, TTFT: 100, Out: 0},     // no output
	}
	got := RecentTps(rows, now.UnixMilli(), 300000)
	want := math.Round(650.0/13.0*10) / 10
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	if RecentTps(nil, now.UnixMilli(), 300000) != 0 {
		t.Fatal("empty should be 0")
	}
}

func TestCleanMs(t *testing.T) {
	if cleanMs(1234.9) != 1234 || cleanMs(-5) != 0 || cleanMs(math.NaN()) != 0 || cleanMs(math.Inf(1)) != 0 || cleanMs(9e12) != 36000000 {
		t.Fatal("cleanMs")
	}
}

func TestSnapshot_EventsCarryDuration(t *testing.T) {
	p := NewPoller(Config{})
	p.firstRows = false
	now := time.Now()
	r := rowAt("1", 3*time.Second, now, "")
	r.Ms = 61500
	r.T = now.Add(-64 * time.Second).UTC().Format(time.RFC3339Nano) // ended 2.5 s ago
	p.ingestRows([]Row{r}, map[string]bool{}, now.UnixMilli())
	evs := p.Snapshot().Events
	if len(evs) != 1 || evs[0].Ms != 61500 || evs[0].Err {
		t.Fatalf("events: %+v", evs)
	}
}

func TestCleanTokens(t *testing.T) {
	if c := cleanTokens(1500.9, 300); c.In != 1500 || c.Out != 300 {
		t.Fatalf("%+v", c)
	}
	if c := cleanTokens(-5, math.NaN()); c.In != 0 || c.Out != 0 {
		t.Fatalf("%+v", c)
	}
}

func rowAt(id string, ago time.Duration, now time.Time, provider string) Row {
	return Row{RouteID: json.Number(id), T: now.Add(-ago).UTC().Format(time.RFC3339Nano), Ms: 500, Provider: provider}
}

func TestIngestRows_ColdStartIsHistory(t *testing.T) {
	p := NewPoller(Config{})
	now := time.Now()
	rows := []Row{rowAt("1", 5*time.Second, now, "kiro"), rowAt("2", 4*time.Second, now, "kiro")}
	failed := map[string]bool{"2": true}
	p.ingestRows(rows, failed, now.UnixMilli())
	if len(p.events) != 0 || len(p.errTimes) != 0 {
		t.Fatalf("first poll leaked: %d events, %d errors", len(p.events), len(p.errTimes))
	}
	if _, ok := p.used["kiro"]; !ok {
		t.Fatal("first poll must still record used providers")
	}
	p.ingestRows(rows, failed, now.Add(3*time.Second).UnixMilli())
	if len(p.events) != 0 {
		t.Fatal("same rows pulsed twice")
	}
}

func TestIngestRows_FailedListDecidesErrors(t *testing.T) {
	p := NewPoller(Config{})
	p.firstRows = false
	now := time.Now()
	rows := []Row{
		rowAt("10", 3*time.Second, now, ""),   // ok
		rowAt("11", 3*time.Second, now, ""),   // cancelled by the client, not failed
		rowAt("12", 3*time.Second, now, ""),   // failed although status could be 200
		rowAt("13", 120*time.Second, now, ""), // too old to pulse
	}
	p.ingestRows(rows, map[string]bool{"12": true, "13": true}, now.UnixMilli())
	errs := 0
	for _, e := range p.events {
		if e.err {
			errs++
		}
	}
	if len(p.events) != 3 || errs != 1 || len(p.errTimes) != 1 {
		t.Fatalf("events=%d errs=%d errTimes=%d", len(p.events), errs, len(p.errTimes))
	}
}

// The snapshot must carry exactly the allow-listed fields, whatever the input looks like.
func TestSnapshot_OnlyAllowListedFields(t *testing.T) {
	p := NewPoller(Config{})
	p.probe = "up"
	p.active = []Active{{Ms: 3000, Phase: "upstream"}}
	p.quota = &Quota{Pct: 50, Provider: "kiro"}
	b, err := json.Marshal(p.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	json.Unmarshal(b, &m)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if got := strings.Join(keys, ","); got != "at,errors30,events,inflight,kiro,oldestS,probe,queued,quota,quotas,storm,subs,tokens,tps,waiting" {
		t.Fatalf("unexpected fields: %s", got)
	}
	q := m["quota"].(map[string]any)
	if len(q) != 2 {
		t.Fatalf("quota fields: %v", q)
	}
}

// Magpie replies with more than we ask for (accounts, keys, prompts). None of it may reach the snapshot.
func TestPoller_AgainstFakeMagpie_NoLeak(t *testing.T) {
	const secret = "someone@example.com sk-secret-123 private.example.net"
	mux := http.NewServeMux()
	mux.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"name":"magpie"}`))
	})
	mux.HandleFunc("/v1/magpie/concurrency", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"waiting":1,"active":[{"ms":3000,"phase":"upstream","agent":"` + secret + `","session":"sess-secret"},{"ms":9000,"phase":"slot","api_key":"sk-secret-123"}]}`))
	})
	mux.HandleFunc("/v1/magpie/usage/requests", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"rows":[],"account":"` + secret + `"}`))
	})
	mux.HandleFunc("/v1/magpie/quotas", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"provider":"kiro","email":"` + secret + `","windows":[{"remaining":94.7}]}]}`))
	})
	mux.HandleFunc("/v1/magpie/usage", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"input":1500,"output":300,"accounts":[{"name":"` + secret + `"}],"sessions":[{"id":"sess-secret"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	p := NewPoller(Config{BaseURL: srv.URL, APIBase: "/v1/magpie", ExtraProviders: []string{"kiro"}})
	p.pollHello()
	p.pollConcurrency()
	p.pollRequests()
	p.pollQuotas()
	p.pollTokens()

	snap := p.Snapshot()
	if snap.Probe != "up" || snap.Inflight != 2 || snap.Queued != 1 || snap.OldestS != 3 || snap.Quota.Pct != 94.7 {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	if len(snap.Quotas) != 1 || snap.Quotas[0].Provider != "kiro" || snap.Tokens.In != 1500 || snap.Tokens.Out != 300 {
		t.Fatalf("quotas/tokens: %+v %+v", snap.Quotas, snap.Tokens)
	}
	b, _ := json.Marshal(snap)
	low := strings.ToLower(string(b))
	for _, bad := range []string{"@", "secret", "sk-", "example", "private", "session", "agent", "email"} {
		if strings.Contains(low, bad) {
			t.Fatalf("leaked %q in %s", bad, b)
		}
	}
}

func TestPoller_LostAfterThreeFailures(t *testing.T) {
	p := NewPoller(Config{BaseURL: "http://127.0.0.1:1", APIBase: "/v1/magpie"})
	p.hc.Timeout = 300 * time.Millisecond
	p.probe = "up"
	for i := 0; i < 3; i++ {
		p.pollConcurrency()
	}
	if p.Snapshot().Probe != "lost" {
		t.Fatal("three failures should report lost")
	}
}

func TestHandler_ReadOnly(t *testing.T) {
	p := NewPoller(Config{})
	h := p.Handler(http.NotFoundHandler())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/state", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Type"), "json") {
		t.Fatalf("GET got %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/other", nil))
	if rec.Code != 404 {
		t.Fatalf("other path got %d", rec.Code)
	}
}
