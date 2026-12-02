# Data sources: Design

> Written before the code. Where the code later differs, this file is updated and the change is noted at the bottom.

## Overview

Today `Poller` (magpie.go) both reads Magpie and builds the `Snapshot`; `main.go` hands it to the page through
`Poller.Handler`. The change puts one small interface between "where numbers come from" and "what the page sees", and builds a
second live source through it so that the interface is exercised and not just declared.

```mermaid
flowchart LR
  M["Magpie reader (Poller)"] --> S
  K["Kiro-activity source"] --> S
  S["Source interface: ID() Start() Snapshot()"] --> Z["Sanitize"]
  Z --> H["/api/state handler (inside the window)"]
  H --> P["Page: state machine, shield, panel"]
  KF[("kiro-events.jsonl")] --> K
  KF --> M
```

The Kiro feed stays an overlay on the Magpie source (the `kiro` part of the snapshot: `KIRO WORKING`, cheers). The
Kiro-activity source uses the same feed to fill the *main* numbers when there is no gateway.

## Components

**`source.go` (new)**
```go
type Source interface {
    ID() string          // "magpie" | "kiro"
    Start(ctx context.Context)
    Snapshot() Snapshot  // allow-listed by the source; Sanitize runs again on the way out
}
func Sanitize(s Snapshot) Snapshot             // pure: clamps, drops, caps. Idempotent.
func ParseSourceSpec(v string) string          // pure: "auto" | "magpie" | "kiro"; anything else -> "auto"
func ChooseSource(spec string, kiro *KiroFeed, cfg Config) Source
func SourceHandler(src Source, next http.Handler) http.Handler   // replaces Poller.Handler
```

**Snapshot** gets two fields: `Source string "source"`, `QuotaKnown bool "quotaKnown"`. Nothing else changes, so the Node
bridge and the MCP server keep working (they ignore unknown fields; their tests are re-run).

**Magpie source**: `Poller` gains `ID() "magpie"` and sets `Source`/`QuotaKnown` (true when it holds at least one quota).

**Kiro-activity source** (`source_kiro.go`) mapping:

| Snapshot field | Value |
|---|---|
| `probe` | `up` if the feed file exists, else `none` |
| `inflight` | 1 while `KiroFeed` says a run is active, else 0 |
| `oldestS`, `errors30`, `storm`, `queued`, `waiting` | 0 / false |
| `quotas`, `tokens`, `tps` | empty / zero (`quotaKnown` false) |
| `kiro` | the feed's own snapshot, as now (cheers, `KIRO WORKING`) |

Why no stall: the state machine turns 45 s of "stuck" into worry and 90 s into a ghost. An agent turn of two minutes is
ordinary, so elapsed time is deliberately not reported.

**Liveness (R2)** is already how the Magpie reader behaves: a failed poll moves `probe` to `lost`, and the page shows the line
as lost. The new tests pin this down for both sources, so that no source can keep serving its last numbers.

**Page**: `metricPages` leaves out the quota pages when `quotaKnown === false`; the hover title uses `snap.source`. The page
treats a missing `quotaKnown` as true, so an older client and a newer page still agree.

**Menu**: one disabled item at the top of the right-click menu, text from the source id.

## Decisions and alternatives

| Choice | Instead of | Why |
|---|---|---|
| Interface in Go, chosen at start | Adapters in the page | The page must not touch files or the network; the trust boundary stays in Go. |
| Second source is Kiro's own activity | A file source fed by "any script" | A file needs a producer, and there is none; with no producer it is static data, which has no meaning here. Kiro activity is live today. |
| No replay or offline source | Recorded sessions for judges | A replay is the demo page again. The proof for a reviewer is the video of real traffic. |
| `SPECTER_SOURCE` env var | A menu picker | A picker is a settings screen to build and test; the choice rarely changes. |
| `Sanitize` applied to every source | Trust each source | One shared step is one place to test. |
| No elapsed-time stall for Kiro | Mapping run time to SLOW/STALLED | Would make a normal agent turn look like a fault. |

## Risks
- `Sanitize` must not change what Magpie users see today. A test compares the snapshot before and after for fixed inputs.
- The Kiro-activity source is honest but thin (busy or idle, and cheers). It proves the seam; it does not replace a gateway.
  The documentation says so (R4.5).
