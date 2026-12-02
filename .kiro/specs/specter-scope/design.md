# Specter Scope: Design

> Retrospective, like the requirements: it describes what was built and why, and marks the choices that mattered.

## Overview

Two programs share one page.

- **The page** (`web/index.html`, one file, no build step, no dependencies). It draws everything on a canvas: the
  character, his panel, the toasts. It contains the state machine, the shield, the reactions, the skins and a self-test.
- **The desktop client** (`app/specterscope`, Go and Wails v3). A frameless, transparent, always-on-top window that hosts
  the page, a read-only reader of the local gateway, a right-click menu, a tray icon, and memory for the window position.

The same page runs on its own in a browser as the public demo (synthetic data), and next to the Node bridge
(`bridge/magpie-bridge.mjs`) as a development tool.

```mermaid
flowchart LR
  subgraph Gateway["Magpie (local)"]
    G1["/v1/magpie/concurrency"]
    G2["/usage/requests"]
    G3["/quotas  /usage"]
  end
  subgraph Client["Desktop client (Go)"]
    R["Reader: 5 fixed GETs"]
    S["Snapshot: allow-listed fields"]
    K["Kiro feed reader"]
    ST["Settings + window memory"]
    M["Right-click menu + tray"]
  end
  subgraph Page["Page (one HTML file)"]
    SM["State machine"]
    FX["Reactions + breathing"]
    SK["Skins x variants"]
    UI["Canvas drawing"]
  end
  KH["Kiro hooks -> kiro-event.ps1"] -->|one line per event| F[("kiro-events.jsonl")]
  G1 --> R
  G2 --> R
  G3 --> R
  R --> S
  F --> K --> S
  S -->|"GET /api/state (inside the window)"| SM
  SM --> UI
  FX --> UI
  SK --> UI
  ST <-->|"/api/look"| SK
  M -->|"window.__menu('skin','cat')"| SK
  MCP["MCP: specter_status"] -.->|same reader| R
```

## Decisions that matter

| Decision | Why | Alternative rejected |
|---|---|---|
| The page cannot talk to the gateway; the reader does, and hands over a **fixed-shape snapshot** | The gateway returns accounts, keys and more. A snapshot of numbers and provider ids cannot carry them out, whatever the gateway sends. Also the gateway sends no CORS headers. | Letting the page fetch directly: blocked by CORS, and would put raw replies in the page. |
| **No network port**; page and reader talk through the Wails asset handler | Nothing else on the machine can ask the monitor anything. | A local HTTP server: simpler, but an open port. |
| Kiro link through a **file**, read-only on the monitor's side | No port, no protocol, trivially testable; the writer is a ten-line script. | A localhost endpoint the hooks POST to. |
| Errors come from the gateway's own **`failed=1` list** | A failed call can carry status 200; status >= 400 under-counts, and 499 is a client cancel. | `status >= 400`: what we started with. |
| Stall = oldest request that **left for the vendor** (phase upstream or none), ignoring stale records | Queued requests are waiting their turn, not stuck; a record open for hours is a leftover. | Oldest of all active requests. |
| Skins are **five drawing parts** driven by the same numbers | The state machine, panel and views never learn which skin is on; new skins are cheap. | One drawing per skin per state: 28 drawings instead of 5 parts. |
| Colour variants are **overrides on one palette**, all in one marked block of the file | A test can prove no colour literal exists outside it; a variant cannot name a colour that does not exist. | Per-skin palettes spread through the code. |
| Reactions go through a **gate** (one per gap, priority, level) and fade by exponential decay | Bounded and testable; Calm has none. | Free-running animations: charming for a minute, tiring after an hour. |
| The window is **created off screen** and moved by the app, saved by physical pixels with a DPI | Hidden windows are not created until shown, and Wails centres them then. Physical pixels are the only unit that is the same on every monitor. | Wails' own X/Y, which are logical and per-monitor. |
| Wails' drag message is **given the real cursor position** by a window-procedure wrapper | Wails 3.1.0 posts it with position 0, so Windows starts the drag from the screen corner and the window leaps. | Leaving it: the window jumps on every drag. |

## Components

### Reader (`magpie.go`)
Five fixed paths: hello, concurrency, requests (twice: all, and `failed=1`), quotas, usage. Pure functions
(`SummarizeActive`, `CountRecent`, `PickQuotas`, `RecentTps`, `ingestRows`) hold the logic; the poller only fetches.
`Snapshot()` is the only thing that leaves, built field by field.

### Page state machine
`wantedState(inputs)` is a pure priority ladder. `nextState` adds the dwell rules (immediate up, 3 s + 2 s down).
`shieldTarget` wears the shield from the same thresholds the labels use. Quota is deliberately not an input to either.

### Views (`layoutFor`)
A pure function from window size and a compact amount `k` to scale and offset. Three tiers (full, readouts, one line) are
chosen by the scale each would get (0.85 and 0.7 minimum). `k` blends any tier towards the one-line view for the idle look.
The drawing never leaves its box, at any size and any `k`.

### Reactions and breathing
`eventReaction -> gateReaction -> fx{pulse,flinch,cheer}` then `decayFx`. Skins read `fx` and the rig numbers. Breathing is a
phase accumulator whose rate follows `breathTempo(tps)`; amplitude only ever shrinks the picture from its fitted size.

### Window memory (`windowstate.go`)
`ChoosePlacement(saved, monitors)` is pure: it keeps the window where it was if a fifth of it is still on a monitor, converts
the size by DPI, clamps it fully inside the work area, and otherwise falls back to the same monitor rectangle, then the
main monitor. A test runs it over every saved position times every monitor layout and demands the result is visible.

### Menu, tray, settings (`ui.go`, `settings.go`)
Menu items run fixed calls in the page (`window.__menu(cmd, arg)`), built only from plain lowercase words, and the page
checks them again. The menu's ticks follow what the page saved (`Settings.OnChange`). The settings file holds a few short names.

## Error handling
- Gateway unreachable: `probe` goes `none -> lost` after 3 failed polls; the page shows *waiting* if it was never seen, otherwise *offline*; after 8 s with nothing it shows demo data and says so.
- Bad or missing settings, window state, or Kiro feed: ignored, defaults used, nothing thrown.
- A menu or address value that is not a known word: refused.
- Settings and window state are written to a temp file and renamed.

## Testing strategy
Three layers, all runnable with `pwsh scripts/test-all.ps1`:
1. **Pure logic** in the page (`?selftest=1`, run in headless Chrome): state machine, shield, layout, reactions, breathing, skins, parsing.
2. **Go tests**: reader (against a fake gateway that returns secrets on purpose), settings, window placement, Kiro feed, autostart (own registry key).
3. **Script and protocol tests**: the Node bridge, the MCP server over real stdio, the Kiro hook script.

Properties the tests state in general form, not just as examples:
- *Visible:* for every saved window position and every monitor layout, the chosen window rectangle lies inside some monitor.
- *Bounded drawing:* for every size and every compact amount, the drawn box lies inside the window and is centred.
- *Never leaks:* whatever the gateway or the feed contains, the snapshot, the MCP result and the event file hold only allow-listed fields.
- *Monotone views:* a taller window never gets a poorer view.
- *Breathing never grows past the fitted size*, and calm and quiet never react.
- *Every skin x variant x state draws*, including with all reactions at full strength.

What caught real defects, honestly attributed:
- *A test caught it:* `?skin=__proto__` passed the skin check, and so did the same name for fault types in the menu, until `own()` was added.
- *The user caught it, a test now pins it:* the shield draining during ordinary long requests (its thresholds had not followed the live ones).
- *Driving the real window caught it:* the window leaping on every drag (Wails posts the drag message without a position); a hidden window being re-centred when shown, which defeated position memory; keyboard focus staying on the monitor after launch.
