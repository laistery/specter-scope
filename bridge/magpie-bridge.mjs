#!/usr/bin/env node
/*
 * Read-only bridge: local Magpie  ->  the gingerbread page.
 *
 *   node prototype/magpie-bridge.mjs            start (then open http://127.0.0.1:8787/?live=1)
 *   node prototype/magpie-bridge.mjs --selftest run the unit tests, no network needed
 *
 * Rules this file keeps:
 *   - only four fixed GET requests go to Magpie; nothing else is ever forwarded or written
 *   - listens on 127.0.0.1 only, GET only, Host header checked, no CORS headers
 *   - the only thing that leaves is a small allow-listed snapshot: numbers, a state flag and
 *     a provider id. No e-mail, host, key, account, prompt or file path is ever copied.
 * Settings (environment): MAGPIE_URL, MAGPIE_API_BASE, PORT, QUOTA_PROVIDERS (comma list, default "kiro")
 */
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const CFG = {
  magpie: process.env.MAGPIE_URL || 'http://127.0.0.1:3425',
  apiBase: process.env.MAGPIE_API_BASE || '/v1/magpie',
  port: Number(process.env.PORT || 8787),
  extraProviders: (process.env.QUOTA_PROVIDERS || 'kiro').split(',').map((s) => s.trim()).filter(Boolean),
  zombieS: 1800,            /* a request "in flight" for longer than this is a stale record, not a stall */
  recentProviderMs: 3 * 3600 * 1000
};

/* ---------- pure logic (unit tested below) ---------- */

/* Fallback only: 499 means the client cancelled, which is not an API failure. The real source of
   truth for "failed" is Magpie's own failed=1 list (a failed row can even carry status 200). */
export function isRealError(status) { return Number.isFinite(status) && status >= 400 && status !== 499; }

/* Magpie "phase": slot / rpm = waiting in a queue on our side; upstream (or none) = out at the vendor. */
export function isQueued(a) { const p = String((a && a.phase) || ''); return p === 'slot' || p === 'rpm'; }

/* A queued request is waiting its turn, not stalled, so only requests that left for the vendor count
   toward "oldest". Records older than zombieS are stale entries and ignored. */
export function summarizeActive(active, zombieS) {
  const list = Array.isArray(active) ? active : [];
  let oldest = 0, queued = 0;
  for (const a of list) {
    if (isQueued(a)) { queued++; continue; }
    const s = Number(a && a.ms) / 1000;
    if (Number.isFinite(s) && s >= 0 && s <= zombieS && s > oldest) oldest = s;
  }
  return { inflight: list.length, queued, oldestS: Math.round(oldest * 10) / 10 };
}

export function countRecent(errTimes, now) {
  let e30 = 0, e5 = 0;
  for (const t of errTimes) {
    if (now - t <= 30000) e30++;
    if (now - t <= 5000) e5++;
  }
  return { errors30: e30, storm: e5 >= 3 };
}

/* The tightest remaining window of each provider you actually use (plus the extra ones, e.g. kiro),
   tightest first. The first entry is the one the character's face reacts to. */
export function pickQuotas(providers, usedProviders, extra, max = 6) {
  const want = new Set([...(usedProviders || []), ...(extra || [])]);
  const out = [];
  for (const p of Array.isArray(providers) ? providers : []) {
    const id = String((p && p.provider) || '');
    if (!want.has(id) || !/^[a-z0-9_.-]{1,24}$/i.test(id)) continue;
    let best = null;
    for (const w of Array.isArray(p.windows) ? p.windows : []) {
      const rem = Number(w && w.remaining);
      if (!Number.isFinite(rem)) continue;
      const pct = Math.max(0, Math.min(100, rem));
      if (best === null || pct < best) best = pct;
    }
    if (best === null) continue;
    const pct = Math.round(best * 10) / 10;
    const same = out.find((q) => q.provider === id);          /* the same provider with several accounts is one entry: the tightest of them */
    if (same) { if (pct < same.pct) same.pct = pct; } else out.push({ pct, provider: id });
  }
  out.sort((a, b) => a.pct - b.pct || (a.provider < b.provider ? -1 : 1));
  return out.slice(0, max);
}
export function pickQuota(providers, usedProviders, extra) { return pickQuotas(providers, usedProviders, extra, 1)[0] || null; }

/* Output tokens per second of generation, over the calls that finished in the last few minutes.
   Generation time is the call time minus the wait for the first token. 0 when nothing finished lately. */
export function recentTps(rows, now, windowMs = 300000) {
  let tok = 0, ms = 0;
  for (const r of Array.isArray(rows) ? rows : []) {
    const start = Date.parse(r && r.t), total = Number(r && r.ms), out = Number(r && r.out);
    if (!Number.isFinite(start) || !Number.isFinite(total) || !Number.isFinite(out) || out <= 0) continue;
    if (now - (start + total) > windowMs) continue;
    const ttft = Number(r.ttft_ms);
    const gen = total - (Number.isFinite(ttft) && ttft > 0 && ttft < total ? ttft : 0);
    if (gen < 200) continue;                       /* too short to say anything about speed */
    tok += out; ms += gen;
  }
  return ms > 0 ? Math.round((tok / (ms / 1000)) * 10) / 10 : 0;
}

/* A call duration as whole milliseconds; 0 for anything that is not a sensible number, capped at 10 hours. */
export function cleanMs(v) { const n = Number(v); return Number.isFinite(n) && n > 0 ? Math.min(36000000, Math.floor(n)) : 0; }

/* Only the two token totals are taken from Magpie's usage summary; everything else in it is ignored. */
export function parseTokens(usage) {
  const n = (v) => (Number.isFinite(Number(v)) && Number(v) > 0 ? Math.floor(Number(v)) : 0);
  return { in: n(usage && usage.input), out: n(usage && usage.output) };
}

/* ---------- state and pollers ---------- */

const state = {
  probe: 'none', failures: 0, active: [], waiting: 0,
  events: [], errTimes: [], seq: 0, seen: new Map(), firstRows: true,
  usedProviders: new Map(), quota: null, quotas: [], subs: [], tps: 0, tokens: { in: 0, out: 0 }
};

/* Turns one poll of the request list into pulses. Pure apart from the state object it is given.
   The very first poll is history: it only fills `seen` and the used-provider list, it never pulses. */
export function ingestRows(st, rows, failedIds, now) {
  const first = st.firstRows;
  st.firstRows = false;
  for (const row of rows) {
    const start = Date.parse(row && row.t);
    if (!Number.isFinite(start)) continue;
    if (row.provider && now - start < CFG.recentProviderMs) st.usedProviders.set(String(row.provider), now);
    const key = String(row.route_id);
    if (st.seen.has(key)) continue;
    st.seen.set(key, now);
    const end = start + (Number(row.ms) || 0);
    if (first || now - end > 60000) continue;               /* history is never replayed onto the scope */
    const err = failedIds.has(key);
    st.events.push({ seq: ++st.seq, t: end, err, ms: cleanMs(row.ms) });
    if (err) st.errTimes.push(end);
  }
  if (st.seen.size > 3000) { const keep = [...st.seen.entries()].slice(-1500); st.seen = new Map(keep); }
  for (const [p, t] of st.usedProviders) if (now - t > CFG.recentProviderMs) st.usedProviders.delete(p);
}
async function getJson(pathAndQuery) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), 2500);
  try {
    const r = await fetch(CFG.magpie + pathAndQuery, { signal: ctl.signal });
    return r.ok ? await r.json() : null;
  } catch { return null; } finally { clearTimeout(timer); }
}
let busy = { hello: false, conc: false, rows: false, quota: false, tokens: false };
async function guarded(name, fn) { if (busy[name]) return; busy[name] = true; try { await fn(); } finally { busy[name] = false; } }

const pollHello = () => guarded('hello', async () => {
  const j = await getJson('/api/hello');
  if (j && j.name) { state.helloAt = Date.now(); if (state.probe === 'none') state.probe = 'up'; }
});
const pollConcurrency = () => guarded('conc', async () => {
  const j = await getJson(CFG.apiBase + '/concurrency');
  if (!j) { state.failures++; if (state.failures >= 3) state.probe = 'lost'; return; }
  state.failures = 0; state.probe = 'up';
  state.active = Array.isArray(j.active) ? j.active : [];
  state.waiting = Number(j.waiting) || 0;
});
const pollRequests = () => guarded('rows', async () => {
  /* failed ids first (Magpie's own definition), then the plain list for the pulses */
  const fj = await getJson(CFG.apiBase + '/usage/requests?period=today&limit=60&failed=1');
  if (!fj || !Array.isArray(fj.rows)) return;
  const failedIds = new Set(fj.rows.map((r) => String(r && r.route_id)));
  const j = await getJson(CFG.apiBase + '/usage/requests?period=today&limit=60');
  if (!j || !Array.isArray(j.rows)) return;
  ingestRows(state, j.rows, failedIds, Date.now());
  state.tps = recentTps(j.rows, Date.now());
});
const pollTokens = () => guarded('tokens', async () => {
  const j = await getJson(CFG.apiBase + '/usage?period=today');
  if (j) state.tokens = parseTokens(j);
});
const pollQuotas = () => guarded('quota', async () => {
  const j = await getJson(CFG.apiBase + '/quotas?kept=1');
  if (!j || !Array.isArray(j.data)) return;
  const list = pickQuotas(j.data, [...state.usedProviders.keys()], CFG.extraProviders);
  const everyone = [...new Set((Array.isArray(j.data) ? j.data : []).map((d) => d && d.provider).filter((p) => typeof p === 'string' && /^[a-zA-Z0-9_.-]{1,24}$/.test(p)))];
  state.subs = pickQuotas(j.data, everyone, [], 40);
  if (list.length) { state.quotas = list; state.quota = list[0]; }
});

/* rebuilt field by field, so nothing extra can ride along */
export function safeQuota(q) {
  const pct = q && Number.isFinite(Number(q.pct)) ? Math.max(0, Math.min(100, Number(q.pct))) : 100;
  const id = q && /^[a-z0-9_.-]{1,24}$/i.test(String(q.provider)) ? String(q.provider) : '';
  return { pct, provider: id };
}

/* the only object that ever leaves this program */
export function snapshot(now = Date.now()) {
  state.events = state.events.filter((e) => now - e.t < 60000);
  state.errTimes = state.errTimes.filter((t) => now - t < 60000);
  const a = summarizeActive(state.active, CFG.zombieS);
  const r = countRecent(state.errTimes, now);
  return {
    probe: state.probe,
    inflight: a.inflight,
    oldestS: a.oldestS,
    waiting: state.waiting,
    queued: a.queued,
    errors30: r.errors30,
    storm: r.storm,
    quota: safeQuota(state.quota),
    quotas: (Array.isArray(state.quotas) ? state.quotas : []).slice(0, 6).map(safeQuota).filter((q) => q.provider),
    subs: (Array.isArray(state.subs) ? state.subs : []).slice(0, 40).map(safeQuota).filter((q) => q.provider),
    tps: Number.isFinite(Number(state.tps)) && Number(state.tps) > 0 ? Math.round(Number(state.tps) * 10) / 10 : 0,
    tokens: parseTokens(state.tokens && { input: state.tokens.in, output: state.tokens.out }),
    events: state.events.filter((e) => now - e.t < 20000).map((e) => ({ seq: e.seq, ageMs: now - e.t, err: !!e.err, ms: cleanMs(e.ms) })),
    at: now
  };
}

/* ---------- unit tests (no network) ---------- */

function selfTest() {
  const results = [];
  const check = (name, fn) => { let ok = false, info = ''; try { const r = fn(); ok = r === true; if (!ok) info = String(r); } catch (e) { info = 'threw ' + e.message; } results.push({ name, ok, info }); };

  check('client cancels (499) are not API errors; real failures are', () =>
    !isRealError(499) && !isRealError(200) && !isRealError(0) && isRealError(429) && isRealError(503) && isRealError(530) && !isRealError(NaN));
  check('a request open for hours is a stale record, not a stall', () => {
    const s = summarizeActive([{ ms: 8610963 }, { ms: 61000 }, { ms: 4000 }], CFG.zombieS);
    return s.inflight === 3 && s.oldestS === 61 ? true : JSON.stringify(s);
  });
  check('queued requests (slot/rpm) are not stalls; upstream and phase-less ones are', () => {
    const s = summarizeActive([{ ms: 400000, phase: 'slot' }, { ms: 200000, phase: 'rpm' }, { ms: 70000, phase: 'upstream' }, { ms: 20000 }], CFG.zombieS);
    return s.inflight === 4 && s.queued === 2 && s.oldestS === 70 ? true : JSON.stringify(s);
  });
  check('cold start: the first poll is history and never pulses or counts as errors', () => {
    const st = { firstRows: true, seen: new Map(), events: [], errTimes: [], seq: 0, usedProviders: new Map() };
    const now = Date.now();
    const rows = [{ route_id: 1, t: new Date(now - 5000).toISOString(), ms: 1000, provider: 'kiro' }, { route_id: 2, t: new Date(now - 4000).toISOString(), ms: 1000, provider: 'kiro' }];
    ingestRows(st, rows, new Set(['2']), now);
    if (st.events.length || st.errTimes.length || !st.usedProviders.has('kiro')) return 'first poll leaked: ' + JSON.stringify(st.events);
    ingestRows(st, rows, new Set(['2']), now + 3000);
    return st.events.length === 0 ? true : 'same rows pulsed twice';
  });
  check('failed rows come from the failed list, even with status 200; cancelled 499 rows are not errors', () => {
    const st = { firstRows: false, seen: new Map(), events: [], errTimes: [], seq: 0, usedProviders: new Map() };
    const now = Date.now(), t = (ago) => new Date(now - ago).toISOString();
    const rows = [
      { route_id: 10, t: t(3000), ms: 500, status: 200 },
      { route_id: 11, t: t(3000), ms: 500, status: 499 },
      { route_id: 12, t: t(3000), ms: 500, status: 200 },
      { route_id: 13, t: t(120000), ms: 500, status: 530 }
    ];
    ingestRows(st, rows, new Set(['12', '13']), now);
    const errs = st.events.filter((e) => e.err).length;
    return st.events.length === 3 && errs === 1 && st.errTimes.length === 1 ? true : JSON.stringify([st.events.length, errs]);
  });  check('error counting uses time windows; a storm needs three within five seconds', () => {
    const now = 100000;
    const a = countRecent([now - 20000, now - 3000], now), b = countRecent([now - 4000, now - 2000, now - 500], now), c = countRecent([now - 40000], now);
    return a.errors30 === 2 && !a.storm && b.storm && c.errors30 === 0 ? true : JSON.stringify([a, b, c]);
  });
  check('quota: tightest window among the providers you use, plus kiro; others are ignored', () => {
    const data = [
      { provider: 'zcode', windows: [{ remaining: 73.6 }] },
      { provider: 'kiro', windows: [{ remaining: 100 }, { remaining: 94.7 }] },
      { provider: 'qoder', windows: [{ remaining: 41.6 }] },
      { provider: 'bad name!', windows: [{ remaining: 1 }] }
    ];
    const q = pickQuota(data, ['zcode'], ['kiro']);
    if (!q || q.provider !== 'zcode' || q.pct !== 73.6) return JSON.stringify(q);
    const qk = pickQuota(data, [], ['kiro']);
    if (!qk || qk.provider !== 'kiro' || qk.pct !== 94.7) return 'kiro alone: ' + JSON.stringify(qk);
    const q2 = pickQuota(data, ['zcode', 'qoder'], ['kiro']);
    if (!q2 || q2.provider !== 'qoder') return JSON.stringify(q2);
    return pickQuota([], [], ['kiro']) === null ? true : 'empty list should give null';
  });
  check('quota values are clamped to 0..100 and non-numbers are skipped', () => {
    const q = pickQuota([{ provider: 'kiro', windows: [{ remaining: '*' }, { remaining: -5 }, { remaining: null }] }], [], ['kiro']);
    return q && q.pct === 0 ? true : JSON.stringify(q);
  });
  check('the snapshot carries nothing but the allow-listed fields, even if the input is full of secrets', () => {
    state.active = [{ ms: 3000, agent: 'someone@example.com', session: 'sess-secret', model: 'm', provider: 'p', api_key: 'sk-secret-123', host: 'private.example.net' }];
    state.events = [{ seq: 1, t: Date.now() - 1000, err: false, email: 'a@b.c', key: 'sk-x' }];
    state.errTimes = []; state.quota = { pct: 50, provider: 'kiro', user: 'me@example.com' };
    state.quotas = [{ pct: 50, provider: 'kiro', user: 'me@example.com' }, { pct: 70, provider: 'bad name!', key: 'sk-secret-123' }];
    state.tps = 31.26; state.tokens = { in: 1200, out: 300, email: 'a@b.c' };
    const txt = JSON.stringify(snapshot());
    const bad = ['@', 'secret', 'sk-', 'example', 'private', 'session', 'agent', 'host', 'email'].filter((w) => txt.toLowerCase().includes(w));
    const top = Object.keys(snapshot()).sort().join(',');
    if (bad.length) return 'leaked: ' + bad.join(',');
    return top === 'at,errors30,events,inflight,oldestS,probe,queued,quota,quotas,storm,subs,tokens,tps,waiting' ? true : 'unexpected fields: ' + top;
  });
  check('one quota per provider you use, tightest first; the first one is the face-pale quota', () => {
    const data = [
      { provider: 'zcode', windows: [{ remaining: 73.6 }, { remaining: 90 }] },
      { provider: 'kiro', windows: [{ remaining: 100 }, { remaining: 94.7 }] },
      { provider: 'qoder', windows: [{ remaining: 41.6 }] },
      { provider: 'idle', windows: [{ remaining: 5 }] }
    ];
    const l = pickQuotas(data, ['zcode', 'qoder'], ['kiro']);
    if (l.map((q) => q.provider + ':' + q.pct).join(',') !== 'qoder:41.6,zcode:73.6,kiro:94.7') return JSON.stringify(l);
    if (pickQuotas(data, ['zcode', 'qoder'], ['kiro'], 2).length !== 2) return 'max not applied';
    const q = pickQuota(data, ['zcode', 'qoder'], ['kiro']);
    return q && q.provider === 'qoder' ? true : JSON.stringify(q);
  });
  check('several accounts of one provider are one quota entry, the tightest of them, in either order', () => {
    const a = { provider: 'raccoon', windows: [{ remaining: 60.1 }] }, b = { provider: 'raccoon', windows: [{ remaining: 78.1 }, { remaining: 90 }] };
    const l1 = pickQuotas([a, { provider: 'kiro', windows: [{ remaining: 81.2 }] }, b], ['raccoon'], ['kiro']);
    const l2 = pickQuotas([b, a], ['raccoon'], []);
    if (l1.length !== 2 || l1[0].provider !== 'raccoon' || l1[0].pct !== 60.1) return JSON.stringify(l1);
    return l2.length === 1 && l2[0].pct === 60.1 ? true : JSON.stringify(l2);
  });
  check('tokens per second: generation speed of recent calls, first-token wait excluded, old and tiny calls ignored', () => {
    const now = Date.now(), t = (ago) => new Date(now - ago).toISOString();
    const rows = [
      { t: t(20000), ms: 10000, ttft_ms: 2000, out: 400 },        /* 8 s of generation, 400 tokens */
      { t: t(50000), ms: 6000, ttft_ms: 1000, out: 250 },         /* 5 s, 250 tokens */
      { t: t(900000), ms: 10000, ttft_ms: 0, out: 99999 },        /* too old */
      { t: t(10000), ms: 100, ttft_ms: 50, out: 5000 },           /* too short to measure */
      { t: t(10000), ms: 9000, ttft_ms: 100, out: 0 }             /* no output */
    ];
    const v = recentTps(rows, now);
    if (v !== Math.round((650 / 13) * 10) / 10) return 'got ' + v;
    return recentTps([], now) === 0 && recentTps(null, now) === 0 ? true : 'empty should be 0';
  });
  check('token totals: only input and output are read, negatives and junk become 0', () => {
    const a = parseTokens({ input: 1500.9, output: 300, email: 'x@y.z', cost: 9 });
    const b = parseTokens({ input: -5, output: 'abc' });
    return a.in === 1500 && a.out === 300 && Object.keys(a).sort().join() === 'in,out' && b.in === 0 && b.out === 0 ? true : JSON.stringify([a, b]);
  });
  check('events carry the call duration and nothing else new; junk durations become 0', () => {
    const now = Date.now();
    state.events = [{ seq: 1, t: now - 1000, err: false, ms: 61500, email: 'a@b.c' }, { seq: 2, t: now - 900, err: true, ms: 'junk' }, { seq: 3, t: now - 800, err: false, ms: 9e12 }];
    const evs = snapshot(now).events;
    if (evs.length !== 3 || evs[0].ms !== 61500 || evs[1].ms !== 0 || evs[2].ms !== 36000000 || evs[1].err !== true) return JSON.stringify(evs);
    return Object.keys(evs[0]).sort().join() === 'ageMs,err,ms,seq' ? true : 'event fields: ' + Object.keys(evs[0]);
  });
  check('quota object in the snapshot has only pct and provider', () => {
    state.quota = { pct: 50, provider: 'kiro', user: 'me@example.com', windowName: 'x' };
    const q = snapshot().quota;
    return Object.keys(q).sort().join(',') === 'pct,provider' || 'extra keys: ' + Object.keys(q);
  });

  for (const r of results) console.log((r.ok ? '[OK] ' : '[FAIL] ') + r.name + (r.info ? ' -> ' + r.info : ''));
  const fails = results.filter((r) => !r.ok).length;
  console.log('BRIDGE SELFTEST ' + (fails ? 'FAIL ' : 'PASS ') + (results.length - fails) + '/' + results.length);
  process.exit(fails ? 1 : 0);
}

/* ---------- http ---------- */

function send(res, code, body, type = 'text/plain; charset=utf-8') {
  res.writeHead(code, { 'Content-Type': type, 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff' });
  res.end(body);
}
function serve() {
  const server = http.createServer((req, res) => {
    const host = String(req.headers.host || '').toLowerCase();
    if (host !== '127.0.0.1:' + CFG.port && host !== 'localhost:' + CFG.port) return send(res, 403, 'forbidden');
    if (req.method !== 'GET') return send(res, 405, 'read only');
    const p = new URL(req.url, 'http://local').pathname;
    if (p === '/api/state') return send(res, 200, JSON.stringify(snapshot()), 'application/json; charset=utf-8');
    if (p === '/' || p === '/index.html') {
      try { return send(res, 200, fs.readFileSync(path.join(HERE, '..', 'web', 'index.html')), 'text/html; charset=utf-8'); }
      catch { return send(res, 500, 'page file missing'); }
    }
    send(res, 404, 'not found');
  });
  server.listen(CFG.port, '127.0.0.1', () => {
    console.log('bridge listening on http://127.0.0.1:' + CFG.port + '/?live=1   (read-only; Magpie at ' + CFG.magpie + CFG.apiBase + ')');
  });
  startPollers();
}

/* Starts the five read-only polls of Magpie. Exported so other read-only front ends (the MCP status server) can reuse them. */
let pollersStarted = false;
export function startPollers() {
  if (pollersStarted) return;
  pollersStarted = true;
  const timers = [
    [pollHello, 5000], [pollConcurrency, 1000], [pollRequests, 3000], [pollQuotas, 20000], [pollTokens, 30000]
  ];
  for (const [fn, every] of timers) { fn(); setInterval(fn, every).unref(); }
}

if (process.argv.includes('--selftest')) selfTest();
else if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) serve();
