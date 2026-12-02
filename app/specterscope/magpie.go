package main

// Read-only reader for a local Magpie. Go port of prototype/magpie-bridge.mjs.
//
// Rules this file keeps:
//   - only four fixed GET requests ever leave this program (plus /api/hello); nothing is written
//   - only the few fields we need are decoded at all, so e-mails, keys, hosts and prompts that
//     Magpie may return never reach a Go value
//   - the only thing the page can ask for is Snapshot, a fixed struct of numbers, a state flag and
//     a provider id

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	zombieSeconds    = 1800.0 // a request "in flight" for longer than this is a stale record, not a stall
	recentProviderMs = 3 * 3600 * 1000
	maxBody          = 8 << 20
)

var providerID = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,24}$`)

type Config struct {
	BaseURL        string
	APIBase        string
	ExtraProviders []string
}

func LoadConfig() Config {
	c := Config{BaseURL: "http://127.0.0.1:3425", APIBase: "/v1/magpie", ExtraProviders: []string{"kiro"}}
	if v := os.Getenv("MAGPIE_URL"); v != "" {
		c.BaseURL = strings.TrimRight(v, "/")
	}
	if v := os.Getenv("MAGPIE_API_BASE"); v != "" {
		c.APIBase = v
	}
	if v := os.Getenv("QUOTA_PROVIDERS"); v != "" {
		c.ExtraProviders = nil
		for _, s := range strings.Split(v, ",") {
			if s = strings.TrimSpace(s); s != "" {
				c.ExtraProviders = append(c.ExtraProviders, s)
			}
		}
	}
	return c
}

// ---------- pure logic (unit tested) ----------

// IsRealError is only a fallback: 499 means the client cancelled, which is not an API failure.
// The source of truth for "failed" is Magpie's own failed=1 list (a failed row can carry status 200).
func IsRealError(status float64) bool { return status >= 400 && status != 499 }

// Active is the part of Magpie's in-flight record we read: how long it has run and where it waits.
type Active struct {
	Ms    float64 `json:"ms"`
	Phase string  `json:"phase"`
}

// IsQueued: "slot" and "rpm" mean waiting in a queue on our side; "upstream" (or no phase) means out at the vendor.
func IsQueued(a Active) bool { return a.Phase == "slot" || a.Phase == "rpm" }

// SummarizeActive: a queued request waits its turn, it is not stalled, so only requests that left for
// the vendor count toward oldestS. Records older than zombieS are stale entries and are ignored.
func SummarizeActive(active []Active, zombieS float64) (inflight, queued int, oldestS float64) {
	inflight = len(active)
	for _, a := range active {
		if IsQueued(a) {
			queued++
			continue
		}
		s := a.Ms / 1000
		if s >= 0 && s <= zombieS && s > oldestS {
			oldestS = s
		}
	}
	return inflight, queued, math.Round(oldestS*10) / 10
}

func CountRecent(errTimesMs []int64, nowMs int64) (errors30 int, storm bool) {
	e5 := 0
	for _, t := range errTimesMs {
		if nowMs-t <= 30000 {
			errors30++
		}
		if nowMs-t <= 5000 {
			e5++
		}
	}
	return errors30, e5 >= 3
}

type ProviderQuota struct {
	Provider  string
	Remaining []float64 // only values that really were numbers
}

// PickQuotas: the tightest window of each provider you actually use (plus the extra ones, e.g. kiro),
// tightest first, at most max entries. The first one is the quota the character's face reacts to.
func PickQuotas(list []ProviderQuota, used map[string]bool, extra []string, max int) []Quota {
	want := map[string]bool{}
	for p := range used {
		want[p] = true
	}
	for _, p := range extra {
		want[p] = true
	}
	out := []Quota{}
	for _, p := range list {
		if !want[p.Provider] || !providerID.MatchString(p.Provider) {
			continue
		}
		best, found := 0.0, false
		for _, rem := range p.Remaining {
			if math.IsNaN(rem) || math.IsInf(rem, 0) {
				continue
			}
			pct := math.Max(0, math.Min(100, rem))
			if !found || pct < best {
				best, found = pct, true
			}
		}
		if !found {
			continue
		}
		pct := math.Round(best*10) / 10
		merged := false
		for i := range out { // the same provider with several accounts is one entry: the tightest of them
			if out[i].Provider == p.Provider {
				if pct < out[i].Pct {
					out[i].Pct = pct
				}
				merged = true
				break
			}
		}
		if !merged {
			out = append(out, Quota{Pct: pct, Provider: p.Provider})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Pct != out[j].Pct {
			return out[i].Pct < out[j].Pct
		}
		return out[i].Provider < out[j].Provider
	})
	if max > 0 && len(out) > max {
		out = out[:max]
	}
	return out
}

// PickQuota is the single tightest one.
func PickQuota(list []ProviderQuota, used map[string]bool, extra []string) (Quota, bool) {
	q := PickQuotas(list, used, extra, 1)
	if len(q) == 0 {
		return Quota{}, false
	}
	return q[0], true
}

// RecentTps: output tokens per second of generation over the calls that finished within windowMs.
// Generation time is the call time minus the wait for the first token. 0 when nothing finished lately.
func RecentTps(rows []Row, nowMs, windowMs int64) float64 {
	tok, ms := 0.0, 0.0
	for _, r := range rows {
		start, err := time.Parse(time.RFC3339Nano, r.T)
		if err != nil || r.Out <= 0 || r.Ms <= 0 {
			continue
		}
		if nowMs-(start.UnixMilli()+int64(r.Ms)) > windowMs {
			continue
		}
		gen := r.Ms
		if r.TTFT > 0 && r.TTFT < r.Ms {
			gen = r.Ms - r.TTFT
		}
		if gen < 200 {
			continue // too short to say anything about speed
		}
		tok += r.Out
		ms += gen
	}
	if ms <= 0 {
		return 0
	}
	return math.Round(tok/(ms/1000)*10) / 10
}

// cleanMs: a call duration as whole milliseconds, 0 for anything that is not a sensible number, capped at 10 hours.
func cleanMs(v float64) int64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0
	}
	if v > 36000000 {
		return 36000000
	}
	return int64(v)
}

// Tokens are the two totals taken from Magpie's usage summary; nothing else in it is read.
type Tokens struct {
	In  int64 `json:"in"`
	Out int64 `json:"out"`
}

func cleanTokens(in, out float64) Tokens {
	n := func(v float64) int64 {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return 0
		}
		return int64(v)
	}
	return Tokens{In: n(in), Out: n(out)}
}

// ---------- what the page may see ----------

type Quota struct {
	Pct      float64 `json:"pct"`
	Provider string  `json:"provider"`
}
type Event struct {
	Seq   int64 `json:"seq"`
	AgeMs int64 `json:"ageMs"`
	Err   bool  `json:"err"`
	Ms    int64 `json:"ms"` // how long the call took
}
type Snapshot struct {
	Probe    string   `json:"probe"`
	Inflight int      `json:"inflight"`
	OldestS  float64  `json:"oldestS"`
	Waiting  int      `json:"waiting"`
	Queued   int      `json:"queued"`
	Errors30 int      `json:"errors30"`
	Storm    bool     `json:"storm"`
	Quota    Quota    `json:"quota"`
	Quotas   []Quota  `json:"quotas"`
	Tps      float64  `json:"tps"`
	Tokens   Tokens   `json:"tokens"`
	Kiro     KiroSnap `json:"kiro"`
	Events   []Event  `json:"events"`
	Subs     []Quota  `json:"subs"` // every provider's tightest window (up to 40): what the menu can follow
	At       int64    `json:"at"`
}

// ---------- poller ----------

type ev struct {
	seq int64
	t   int64
	err bool
	ms  int64
}

type Poller struct {
	cfg  Config
	hc   *http.Client
	now  func() time.Time
	Kiro *KiroFeed // optional: what Kiro's hooks reported

	mu        sync.Mutex
	probe     string
	failures  int
	active    []Active
	waiting   int
	events    []ev
	errTimes  []int64
	seq       int64
	seen      map[string]int64
	firstRows bool
	used      map[string]int64
	quota     *Quota
	quotas    []Quota
	tps       float64
	tokens    Tokens

	// extra gateways (gateways.go): the list is read at each poll, the keys come from the credential store,
	// and extra holds each enabled gateway's quotas from the last poll (a gateway that fails drops out)
	gateways func() []Gateway
	keys     KeyStore
	extra    map[string][]ProviderQuota
	// every provider the last poll saw, with its tightest window: the menu picks from these, not only from quotas
	allQuotas []Quota
}

func NewPoller(cfg Config) *Poller {
	return &Poller{
		cfg:       cfg,
		hc:        &http.Client{Timeout: 2500 * time.Millisecond},
		now:       time.Now,
		probe:     "none",
		seen:      map[string]int64{},
		used:      map[string]int64{},
		firstRows: true,
	}
}

// getJSON only ever receives constant paths built in the four poll functions below.
func (p *Poller) getJSON(pathAndQuery string, out any) bool {
	resp, err := p.hc.Get(p.cfg.BaseURL + pathAndQuery)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return false
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(out) == nil
}

func (p *Poller) pollHello() {
	var h struct {
		Name string `json:"name"`
	}
	if p.getJSON("/api/hello", &h) && h.Name != "" {
		p.mu.Lock()
		if p.probe == "none" {
			p.probe = "up"
		}
		p.mu.Unlock()
	}
}

func (p *Poller) pollConcurrency() {
	var c struct {
		Active  []Active `json:"active"`
		Waiting int      `json:"waiting"`
	}
	ok := p.getJSON(p.cfg.APIBase+"/concurrency", &c)
	p.mu.Lock()
	defer p.mu.Unlock()
	if !ok {
		p.failures++
		if p.failures >= 3 {
			p.probe = "lost"
		}
		return
	}
	p.failures = 0
	p.probe = "up"
	p.active = c.Active
	p.waiting = c.Waiting
}

// Row is the part of a Magpie request row we read.
type Row struct {
	RouteID  json.Number `json:"route_id"`
	T        string      `json:"t"`
	Ms       float64     `json:"ms"`
	Provider string      `json:"provider"`
	Out      float64     `json:"out"`
	TTFT     float64     `json:"ttft_ms"`
}

type rowList struct {
	Rows []Row `json:"rows"`
}

func (p *Poller) pollRequests() {
	// failed ids first (Magpie's own definition), then the plain list for the pulses
	var fl, all rowList
	if !p.getJSON(p.cfg.APIBase+"/usage/requests?period=today&limit=60&failed=1", &fl) {
		return
	}
	if !p.getJSON(p.cfg.APIBase+"/usage/requests?period=today&limit=60", &all) {
		return
	}
	failed := make(map[string]bool, len(fl.Rows))
	for _, r := range fl.Rows {
		failed[r.RouteID.String()] = true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now().UnixMilli()
	p.ingestRows(all.Rows, failed, now)
	p.tps = RecentTps(all.Rows, now, 300000)
}

func (p *Poller) pollTokens() {
	var u struct {
		Input  float64 `json:"input"`
		Output float64 `json:"output"`
	}
	if !p.getJSON(p.cfg.APIBase+"/usage?period=today", &u) {
		return
	}
	p.mu.Lock()
	p.tokens = cleanTokens(u.Input, u.Output)
	p.mu.Unlock()
}

// ingestRows turns one poll of the request list into pulses. The caller holds p.mu.
// The very first poll is history: it only fills seen and used, it never pulses.
func (p *Poller) ingestRows(rows []Row, failed map[string]bool, now int64) {
	first := p.firstRows
	p.firstRows = false
	for _, row := range rows {
		start, err := time.Parse(time.RFC3339Nano, row.T)
		if err != nil {
			continue
		}
		startMs := start.UnixMilli()
		if row.Provider != "" && now-startMs < recentProviderMs {
			p.used[row.Provider] = now
		}
		key := row.RouteID.String()
		if _, dup := p.seen[key]; dup {
			continue
		}
		p.seen[key] = now
		end := startMs + int64(row.Ms)
		if first || now-end > 60000 {
			continue // history is never replayed onto the scope
		}
		isErr := failed[key]
		p.seq++
		p.events = append(p.events, ev{seq: p.seq, t: end, err: isErr, ms: cleanMs(row.Ms)})
		if isErr {
			p.errTimes = append(p.errTimes, end)
		}
	}
	if len(p.seen) > 3000 {
		for k, t := range p.seen {
			if now-t > 600000 {
				delete(p.seen, k)
			}
		}
	}
	for prov, t := range p.used {
		if now-t > recentProviderMs {
			delete(p.used, prov)
		}
	}
}

func (p *Poller) pollQuotas() {
	var q struct {
		Data []struct {
			Provider string `json:"provider"`
			Windows  []struct {
				Remaining any `json:"remaining"`
			} `json:"windows"`
		} `json:"data"`
	}
	localOK := p.getJSON(p.cfg.APIBase+"/quotas?kept=1", &q)
	p.mu.Lock()
	defer p.mu.Unlock()
	if !localOK && len(p.extra) == 0 {
		return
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
	// the extra gateways add their providers; their providers are always shown, like the extra ones from QUOTA_PROVIDERS
	extraNames := append([]string(nil), p.cfg.ExtraProviders...)
	for _, lst := range p.extra {
		list = append(list, lst...)
		for _, pq := range lst {
			extraNames = append(extraNames, pq.Provider)
		}
	}
	used := map[string]bool{}
	for prov := range p.used {
		used[prov] = true
	}
	everyone := map[string]bool{}
	for _, pq := range list {
		everyone[pq.Provider] = true
	}
	p.allQuotas = PickQuotas(list, everyone, nil, 40)
	if qs := PickQuotas(list, used, extraNames, 6); len(qs) > 0 {
		p.quotas = qs
		best := qs[0]
		p.quota = &best
	}
}

// Snapshot is the only thing that ever leaves the poller.
func (p *Poller) Snapshot() Snapshot {
	now := p.now().UnixMilli()
	p.mu.Lock()
	defer p.mu.Unlock()
	kept := p.events[:0]
	for _, e := range p.events {
		if now-e.t < 60000 {
			kept = append(kept, e)
		}
	}
	p.events = kept
	keptErr := p.errTimes[:0]
	for _, t := range p.errTimes {
		if now-t < 60000 {
			keptErr = append(keptErr, t)
		}
	}
	p.errTimes = keptErr
	inflight, queued, oldest := SummarizeActive(p.active, zombieSeconds)
	e30, storm := CountRecent(p.errTimes, now)
	q := Quota{Pct: 100}
	if p.quota != nil {
		q = Quota{Pct: math.Max(0, math.Min(100, p.quota.Pct))}
		if providerID.MatchString(p.quota.Provider) {
			q.Provider = p.quota.Provider
		}
	}
	quotas := []Quota{}
	for _, pq := range p.quotas {
		if providerID.MatchString(pq.Provider) {
			quotas = append(quotas, Quota{Pct: math.Max(0, math.Min(100, pq.Pct)), Provider: pq.Provider})
		}
	}
	tps := p.tps
	if math.IsNaN(tps) || math.IsInf(tps, 0) || tps < 0 {
		tps = 0
	}
	events := []Event{}
	for _, e := range p.events {
		if now-e.t < 20000 {
			events = append(events, Event{Seq: e.seq, AgeMs: now - e.t, Err: e.err, Ms: e.ms})
		}
	}
	kiro := KiroSnap{Events: []KiroEvent{}}
	if p.Kiro != nil {
		kiro = p.Kiro.Snapshot()
	}
	return Snapshot{Probe: p.probe, Inflight: inflight, OldestS: oldest, Waiting: p.waiting, Queued: queued,
		Errors30: e30, Storm: storm, Quota: q, Quotas: quotas, Tps: tps, Tokens: p.tokens, Kiro: kiro, Events: events, Subs: append([]Quota{}, p.allQuotas...), At: now}
}

// Start polls in the background until ctx is cancelled.
func (p *Poller) Start(ctx context.Context) {
	run := func(every time.Duration, fn func()) {
		go func() {
			fn()
			t := time.NewTicker(every)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					fn()
				}
			}
		}()
	}
	run(5*time.Second, p.pollHello)
	run(1*time.Second, p.pollConcurrency)
	run(3*time.Second, p.pollRequests)
	run(20*time.Second, p.pollQuotas)
	run(20*time.Second, p.pollGateways)
	run(30*time.Second, p.pollTokens)
}

// Handler answers GET /api/state inside the app. Everything else goes to the page assets.
// There is no network port: the page and this handler talk inside the window.
func (p *Poller) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/state" {
			if r.Method != http.MethodGet {
				http.Error(w, "read only", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			json.NewEncoder(w).Encode(p.Snapshot())
			return
		}
		next.ServeHTTP(w, r)
	})
}
