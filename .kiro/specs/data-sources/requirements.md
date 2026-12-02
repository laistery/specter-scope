# Data sources: Requirements

> **Status: written before any code.** Created 2026-11-08, after Specter Scope 0.1 was running. Revised the same day after
> the first review (the file source and the demo-feed script were dropped; see "Process log" in `tasks.md`). Nothing here
> is implemented yet. The older spec, `specter-scope/`, is retrospective and says so; this one is written the other way round.

## Problem and rationale

**The problem.** Work that goes through AI models fails quietly. A request hangs for minutes, one provider's quota drains,
errors come in a burst, and you find out when the work stops. A dashboard has to be opened and read; a tool's own screen
covers only that tool.

**What helps.** A live signal you can take in with a glance. The face is the glance: asleep when idle, awake when busy,
sweating when errors pile up, possessed when a request is stuck. It only has meaning if it is live. A face that shows
yesterday's numbers is a screen saver. So this program has **no replay and no offline source**. The only thing that is
not live is the browser demo, which is a rehearsal of the seven states, and it says DEMO on its plate.

**Why a gateway.** An AI gateway is the one place every call passes through. It knows, in real time, what is running, what
is stuck, what failed, what is left of each provider's quota and how fast tokens flow, and it can be read with plain local
GETs. Magpie is the gateway we run and whose source we have read; our reader is checked against its real behaviour (which
records count as errors, which requests count as stuck). **We claim Magpie and nothing else.**

**Why still a seam.** Gateways change. The face needs a handful of numbers, not Magpie. Keeping that boundary honest means
writing the numbers down as a contract, and proving it with a second source that is also live: Kiro's own activity, which
the existing hooks already report as it happens.

**The numbers the face needs** (the snapshot): link state (`probe`), requests in flight, age of the oldest request that is
really out (`oldestS`), recent errors and whether they are a storm, per-provider quota left, tokens per second, tokens today,
per-call events (for reactions), and the Kiro overlay.

**Who can check what.** The user: live, on their own machine. A reviewer without Magpie: the video of a real session, the
tests (which feed hostile data in on purpose), and the browser demo, labelled as a rehearsal.

Terms: **source** is whatever produces the numbers. **Snapshot** is the fixed-shape record the page reads at `/api/state`.

## Requirements

### R1. One contract, whatever the source
**User story:** As someone who may swap the data source later, I want the page to depend on a documented snapshot and on
nothing else, so that a new source never means changing the face.

1. THE page SHALL read only the snapshot; it SHALL contain no knowledge of any particular source.
2. THE snapshot fields, their ranges and their meaning SHALL be written down in `docs/DATA_SOURCES.md`.
3. THE snapshot SHALL name its source (`source`: `magpie` or `kiro`) and say whether a quota is known (`quotaKnown`).
4. EVERY source's output SHALL pass through one `Sanitize` step before the page can see it: numbers clamped to their range,
   NaN and infinity turned into 0, lists capped, provider ids kept only if they match the id pattern, everything else dropped.
5. FOR the same inputs, THE Magpie source SHALL give the same snapshot as before this change, apart from the two new fields.

### R2. Live, or labelled
1. EVERY number on the face SHALL come from a source that is being read now, or the plate SHALL say DEMO.
2. WHEN a source stops answering, THE face SHALL show the line as lost; it SHALL NOT keep showing the last numbers as if they were current.
3. THE program SHALL NOT replay recorded data and SHALL NOT read a static file as a data source.
4. THE video and the submission SHALL show real traffic from a real session, not the browser demo.

### R3. Choosing the source
1. THE source SHALL be chosen at start by the `SPECTER_SOURCE` environment variable: `auto` (also when unset), `magpie` or `kiro`.
2. `auto` SHALL behave exactly as the program does today.
3. ANY other value SHALL be refused and replaced by `auto`.
4. THE right-click menu SHALL show which source is in use, as a line that cannot be clicked.

### R4. Kiro activity as a second live source (needs nothing but the hooks)
**User story:** As a Kiro user without a gateway, I want the character to wake up when Kiro is working, so that I can use
Specter Scope with nothing else installed.

1. WHILE the feed says a Kiro run is active, THE snapshot SHALL report one request in flight; otherwise none.
2. THIS source SHALL NOT report a stall, errors, tokens or a quota (`quotaKnown` false): a long agent turn is normal, and the
   character must not look worried about it.
3. THE probe SHALL be `up` while the feed file exists and `none` if it does not.
4. A finished task SHALL still make him cheer, as with the existing Kiro link.
5. THE documentation SHALL say plainly that this source tells you less than a gateway does.

### R5. Honest on screen
1. THE panel SHALL show a quota page only when `quotaKnown` is true.
2. THE hover title SHALL name the source in use (for example "LIVE: KIRO ACTIVITY"), not Magpie in every case.
3. IF no data arrives within 8 s, THE existing demo fallback and its plate SHALL apply to every source alike.

### R6. Nothing weakens
1. THE guarantees of the first spec (R1 there: GET-only, no port, no secrets reach the page) SHALL still hold for every source.
2. THE existing tests that feed secrets in on purpose SHALL keep passing and SHALL also run through `Sanitize`.

### R7. Say what it is
1. THE README, the submission text and the video script SHALL lead with the problem above, describe Specter Scope as a
   face for a live AI-load signal, name Magpie as the source it reads today, and say how another source would be added.
2. THEY SHALL NOT suggest that other gateways are supported.

## Out of scope
- A file, replay or recorded-data source. It would have no producer today; revisit when a real second producer exists.
- A source picker in the menu (the source is fixed at start).
- Sources that fetch over the network other than Magpie's own local GETs.
- Changing the MCP server; it keeps reading Magpie.
- A Node twin for the Kiro source (`bridge/` stays the twin of the Magpie reader).
