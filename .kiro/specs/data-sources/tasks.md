# Data sources: Tasks

Legend: `[ ]` open, `[x]` done. Every task here is done against `requirements.md` and `design.md`, in this order.
Tests are written with each task, not after.

## Contract
- [ ] 1. Write `docs/DATA_SOURCES.md`: the problem in two paragraphs, every snapshot field with range and meaning, and what Kiro-activity does and does not tell you _R1.2, R4.5, R7_
- [ ] 2. `source.go`: `Source` interface, `Sanitize` (pure), `ParseSourceSpec` (pure); table tests, including hostile values _R1.4, R3.3, R6.2_
- [ ] 3. `Poller` implements `Source`; add `source` and `quotaKnown` to `Snapshot`; golden test that the Magpie snapshot is unchanged for fixed inputs _R1.3, R1.5_
- [ ] 4. `SourceHandler` replaces `Poller.Handler`; `ChooseSource`; wire `main.go` _R3.1, R3.2_

## Sources and liveness
- [ ] 5. Kiro-activity source with the mapping in the design; tests: active run, no run, missing feed, never a stall _R4_
- [ ] 6. Liveness tests for both sources: when polling stops or fails, `probe` becomes `lost`, and no old numbers are served as current _R2.2_

## Page and menu
- [ ] 7. Page: quota pages only when `quotaKnown` is not false; hover title names the source; self-test for both _R5.1, R5.2_
- [ ] 8. Menu line showing the source; keep the page copy in step (`sync-page.ps1`) _R3.4_

## Words and proof
- [ ] 9. Real window, once per source: `magpie` (real traffic through the gateway) and `kiro` (hooks on, a real Kiro task); screenshots _R2.4, R3, R4_
- [ ] 10. Reposition README, `docs/SUBMISSION.md`, `docs/VIDEO_SCRIPT.md` (lead with the problem; the video shows real traffic); add `docs/ADDING_A_SOURCE.md` _R7, R2.4_
- [ ] 11. Full `scripts/test-all.ps1`, `gofmt`, `go vet`; Node bridge and MCP tests re-run unchanged _R6.1_

## Process log
- 2026-11-08: requirements, design and tasks written. No code for this feature exists.
- 2026-11-08: first review by the user. Point raised: a data source that is a static or offline file has no meaning; the signal
  must be live, with Magpie as the main source. Changes: the file source (R4) and the demo-feed script were removed, "live or
  labelled" (R2) and "problem and rationale" were added, the Kiro-activity source was kept as the second live source.
- 2026-12-02: built the extra-gateway part (quotas only, Magpie-compatible endpoint, keys in the credential store; see `specter-scope/requirements.md` R10). Not built: the file source and the Kiro-activity-only source. The contract sections above are still the plan, not a description of the code.
