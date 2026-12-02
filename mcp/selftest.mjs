/* Tests for the MCP status server. Run: node mcp/selftest.mjs */
import { handleMessage, summarize, adviceFor } from './specter-status.mjs';
import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const results = [];
const check = async (name, fn) => {
  let ok = false, info = '';
  try { const r = await fn(); ok = r === true; if (!ok) info = String(r); } catch (e) { info = 'threw ' + e.message; }
  results.push({ name, ok, info });
};

const snap = (o = {}) => ({
  probe: 'up', inflight: 2, queued: 1, oldestS: 12, errors30: 0, storm: false, tps: 31.2,
  quota: { pct: 90, provider: 'kiro' }, quotas: [{ pct: 90, provider: 'kiro' }, { pct: 40, provider: 'zcode' }],
  tokens: { in: 1000, out: 250 }, events: [], at: 1, ...o
});

await check('the protocol basics: initialize, list, ping, notifications, unknown methods, bad requests', () => {
  const init = handleMessage({ jsonrpc: '2.0', id: 1, method: 'initialize', params: { protocolVersion: '2025-03-26' } });
  if (init.result.protocolVersion !== '2025-03-26' || init.result.serverInfo.name !== 'specter-status' || !init.result.capabilities.tools) return JSON.stringify(init);
  if (handleMessage({ jsonrpc: '2.0', method: 'notifications/initialized' }) !== null) return 'a notification got a reply';
  const list = handleMessage({ jsonrpc: '2.0', id: 2, method: 'tools/list' });
  if (list.result.tools.length !== 1 || list.result.tools[0].name !== 'specter_status') return 'tools ' + JSON.stringify(list);
  if (JSON.stringify(handleMessage({ jsonrpc: '2.0', id: 3, method: 'ping' }).result) !== '{}') return 'ping';
  if (handleMessage({ jsonrpc: '2.0', id: 4, method: 'resources/list' }).error.code !== -32601) return 'unknown method';
  if (handleMessage({ jsonrpc: '2.0', id: 5, method: 'tools/call', params: { name: 'rm_rf' } }).error.code !== -32602) return 'unknown tool';
  for (const bad of [null, 5, 'x', [], {}, { jsonrpc: '1.0', method: 'ping', id: 1 }, { jsonrpc: '2.0', id: 9 }]) {
    const r = handleMessage(bad);
    if (!r || !r.error || r.error.code !== -32600) return 'bad request accepted: ' + JSON.stringify(bad);
  }
  return true;
});

await check('the tool returns the allow-listed numbers and an honest hint', () => {
  const r = handleMessage({ jsonrpc: '2.0', id: 1, method: 'tools/call', params: { name: 'specter_status' } }, () => snap());
  const out = JSON.parse(r.result.content[0].text);
  const keys = Object.keys(out).sort().join();
  if (keys !== 'advice,connected,errorStorm,errorsLast30s,inFlight,queued,quota,quotas,stalledSeconds,tokensPerSecond,tokensToday') return 'fields: ' + keys;
  if (!out.connected || out.inFlight !== 2 || out.tokensPerSecond !== 31.2 || out.quotas.length !== 2) return JSON.stringify(out);
  return out.quota.provider === 'kiro' && out.tokensToday.input === 1000 ? true : JSON.stringify(out.quota);
});

await check('nothing but the allow-listed fields can get through, whatever the snapshot contains', () => {
  const dirty = snap({ email: 'a@b.c', apiKey: 'sk-secret-123', session: 'sess-1', host: 'private.example.net',
    quotas: [{ pct: 50, provider: 'kiro', user: 'me@example.com' }, { pct: 10, provider: 'bad name!' }, { pct: 20, provider: 'x'.repeat(40) }],
    tokens: { in: 5, out: 6, account: 'someone@example.com' } });
  const txt = JSON.stringify(summarize(dirty)).toLowerCase();
  const bad = ['@', 'secret', 'sk-', 'private', 'session', 'bad name', 'xxxx'].filter((w) => txt.includes(w));
  if (bad.length) return 'leaked: ' + bad.join();
  return summarize(dirty).quotas.length === 1 ? true : 'invalid provider names must be dropped: ' + JSON.stringify(summarize(dirty).quotas);
});

await check('the hint: unreachable gateway is not "fine"; low quota, error storms and stuck requests are called out', () => {
  if (!/not reachable/.test(adviceFor({ connected: false }))) return 'disconnected';
  if (!/almost gone/.test(adviceFor(summarize(snap({ quotas: [{ pct: 3, provider: 'kiro' }] }))))) return 'almost gone';
  if (!/is low/.test(adviceFor(summarize(snap({ quotas: [{ pct: 12, provider: 'kiro' }] }))))) return 'low';
  if (!/bursts/.test(adviceFor(summarize(snap({ storm: true }))))) return 'storm';
  if (!/running for 300 s/.test(adviceFor(summarize(snap({ oldestS: 300 }))))) return 'stuck';
  if (adviceFor(summarize(snap())) !== 'Everything looks normal.') return 'normal: ' + adviceFor(summarize(snap()));
  const s0 = summarize(null);
  return s0.connected === false && /not reachable/.test(s0.advice) && s0.quota === null ? true : 'null snapshot: ' + JSON.stringify(s0);
});

await check('over real stdin and stdout: one JSON message per line, garbage gets an error and the server carries on', async () => {
  const child = spawn(process.execPath, [path.join(HERE, 'specter-status.mjs')], { env: { ...process.env, MAGPIE_URL: 'http://127.0.0.1:1' }, stdio: ['pipe', 'pipe', 'inherit'] });
  const lines = [];
  let buf = '';
  child.stdout.on('data', (d) => { buf += d; let i; while ((i = buf.indexOf('\n')) >= 0) { lines.push(buf.slice(0, i)); buf = buf.slice(i + 1); } });
  const send = (o) => child.stdin.write((typeof o === 'string' ? o : JSON.stringify(o)) + '\n');
  send({ jsonrpc: '2.0', id: 1, method: 'initialize', params: {} });
  send('this is not json');
  send({ jsonrpc: '2.0', method: 'notifications/initialized' });
  send({ jsonrpc: '2.0', id: 2, method: 'tools/call', params: { name: 'specter_status' } });
  const t0 = Date.now();
  while (lines.length < 3 && Date.now() - t0 < 8000) await new Promise((r) => setTimeout(r, 50));
  child.stdin.end();
  const got = lines.map((l) => JSON.parse(l));
  if (got.length !== 3) return 'expected 3 replies, got ' + got.length + ': ' + lines.join(' | ');
  if (got[0].id !== 1 || got[1].error.code !== -32700 || got[2].id !== 2) return JSON.stringify(got);
  const out = JSON.parse(got[2].result.content[0].text);
  return out.connected === false && /not reachable/.test(out.advice) ? true : 'unreachable gateway reported as: ' + got[2].result.content[0].text;
});

for (const r of results) console.log((r.ok ? '[OK] ' : '[FAIL] ') + r.name + (r.info ? ' -> ' + r.info : ''));
const fails = results.filter((r) => !r.ok).length;
console.log('MCP SELFTEST ' + (fails ? 'FAIL ' : 'PASS ') + (results.length - fails) + '/' + results.length);
process.exit(fails ? 1 : 0);
