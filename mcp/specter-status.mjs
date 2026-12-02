#!/usr/bin/env node
/*
 * Specter Scope status, as a Model Context Protocol server for Kiro (or any MCP client).
 *
 * One read-only tool, specter_status: how healthy the local AI gateway is right now and how much quota is left.
 * It reuses the same read-only reader as the monitor and returns only the allow-listed numbers, never keys, accounts,
 * prompts or replies. It talks over standard input and output; it opens no port and writes nothing.
 *
 *   node mcp/specter-status.mjs        speak MCP on stdin/stdout
 *   node mcp/selftest.mjs              the tests
 */
import { snapshot, startPollers } from '../bridge/magpie-bridge.mjs';
import { createInterface } from 'node:readline';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const VERSION = '0.1.0';
const TOOL = {
  name: 'specter_status',
  description: 'How healthy the local AI gateway (Magpie) is right now, and how much quota is left. Read-only. ' +
    'Use it before large or long-running work: if quota is low or the API is failing, ask the user before continuing.',
  inputSchema: { type: 'object', properties: {}, additionalProperties: false }
};

/* A plain-language hint from the numbers. Pure, so it can be tested. */
export function adviceFor(s) {
  if (!s || s.connected !== true) return 'The gateway is not reachable, so nothing is known about quota or errors. Do not assume it is fine.';
  const low = s.quota && Number.isFinite(s.quota.remainingPct) ? s.quota : null;
  const tips = [];
  if (low && low.remainingPct < 5) tips.push(`Quota for ${low.provider || 'a provider'} is almost gone (${low.remainingPct}% left): stop and ask the user before doing anything large.`);
  else if (low && low.remainingPct < 15) tips.push(`Quota for ${low.provider || 'a provider'} is low (${low.remainingPct}% left): prefer small, focused changes and ask before large ones.`);
  if (s.errorStorm) tips.push('The API is failing in bursts right now: expect retries, avoid starting big batches.');
  else if (s.errorsLast30s >= 2) tips.push('Several API errors in the last 30 seconds: results may be unreliable for a moment.');
  if (s.stalledSeconds >= 120) tips.push(`A request has been running for ${s.stalledSeconds} s without finishing: the upstream may be stuck.`);
  return tips.length ? tips.join(' ') : 'Everything looks normal.';
}

/* The tool result: allow-listed numbers only, rebuilt field by field from the monitor's snapshot. */
export function summarize(snap) {
  const num = (v) => (Number.isFinite(Number(v)) ? Number(v) : 0);
  const quotas = (Array.isArray(snap && snap.quotas) ? snap.quotas : []).slice(0, 6)
    .filter((q) => q && typeof q.provider === 'string' && /^[a-z0-9_.-]{1,24}$/i.test(q.provider))
    .map((q) => ({ provider: q.provider, remainingPct: num(q.pct) }));
  const out = {
    connected: !!snap && snap.probe === 'up',
    inFlight: num(snap && snap.inflight),
    queued: num(snap && snap.queued),
    stalledSeconds: num(snap && snap.oldestS),
    errorsLast30s: num(snap && snap.errors30),
    errorStorm: !!(snap && snap.storm),
    quota: quotas.length ? quotas[0] : null,
    quotas,
    tokensPerSecond: num(snap && snap.tps),
    tokensToday: { input: num(snap && snap.tokens && snap.tokens.in), output: num(snap && snap.tokens && snap.tokens.out) }
  };
  out.advice = adviceFor(out);
  return out;
}

/* One JSON-RPC message in, one response (or nothing) out. */
export function handleMessage(msg, getSnapshot = snapshot) {
  if (!msg || typeof msg !== 'object' || Array.isArray(msg) || msg.jsonrpc !== '2.0' || typeof msg.method !== 'string') {
    const id = msg && typeof msg === 'object' && 'id' in msg ? msg.id : null;
    return { jsonrpc: '2.0', id, error: { code: -32600, message: 'Invalid Request' } };
  }
  const isNote = !('id' in msg);
  const reply = (result) => (isNote ? null : { jsonrpc: '2.0', id: msg.id, result });
  const fail = (code, message) => (isNote ? null : { jsonrpc: '2.0', id: msg.id, error: { code, message } });
  switch (msg.method) {
    case 'initialize':
      return reply({
        protocolVersion: (msg.params && typeof msg.params.protocolVersion === 'string') ? msg.params.protocolVersion : '2024-11-05',
        capabilities: { tools: {} },
        serverInfo: { name: 'specter-status', version: VERSION }
      });
    case 'notifications/initialized':
    case 'notifications/cancelled':
      return null;
    case 'ping':
      return reply({});
    case 'tools/list':
      return reply({ tools: [TOOL] });
    case 'tools/call': {
      const name = msg.params && msg.params.name;
      if (name !== TOOL.name) return fail(-32602, 'Unknown tool');
      let text;
      try { text = JSON.stringify(summarize(getSnapshot()), null, 2); } catch { return reply({ isError: true, content: [{ type: 'text', text: 'Could not read the gateway status.' }] }); }
      return reply({ content: [{ type: 'text', text }] });
    }
    default:
      return fail(-32601, 'Method not found');
  }
}

function main() {
  startPollers();
  const rl = createInterface({ input: process.stdin, crlfDelay: Infinity });
  rl.on('line', (line) => {
    if (!line.trim()) return;
    let msg;
    try { msg = JSON.parse(line); } catch { process.stdout.write(JSON.stringify({ jsonrpc: '2.0', id: null, error: { code: -32700, message: 'Parse error' } }) + '\n'); return; }
    const res = handleMessage(msg);
    if (res) process.stdout.write(JSON.stringify(res) + '\n');
  });
  rl.on('close', () => process.exit(0));
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) main();
