# Specter Scope: Tasks

Legend: `[x]` done. Tasks marked *(built before this spec)* were done conversationally and are listed so the spec is complete;
the rest were done against this spec. `[ ]` is open.

## Reader and snapshot
- [x] 1. Read-only reader of the gateway, Go and Node, with a fixed-shape snapshot *(built before this spec)*
  - [x] 1.1 Errors from the gateway's own `failed=1` list; client cancels (499) are not errors
  - [x] 1.2 Stall only from requests that left for the vendor; stale records and queued requests ignored
  - [x] 1.3 First poll is history
  - [x] 1.4 One quota per used provider, tightest first; tokens per second; tokens today
  - [x] 1.5 Call duration on events (for the long-call cheer)
  - _Requirements: R1, R2, R3_

## Page
- [x] 2. State machine, shield, banners *(built before this spec)* _R2, R3_
- [x] 3. Adaptive layout, compact idle view, hover details off by default _R4_
- [x] 4. Four skins x four variants, with the contrast and drawing tests _R5_
- [x] 5. Motion: breathing that follows token speed, reactions with gate and levels, treats, wisps, bat, frame-rate drop _R4, R6_
- [x] 6. Quiet panel (WORK and API step aside when idle) _R4.4_
- [x] 7. Demo fallback when no gateway is found; scripted demo reactions for the web demo _R8, R6_
- [x] 8. Menu entry point `window.__menu` that refuses anything but known words _R5.4, R7.5_

- [x] 8a. Small view: its own strip layout (pumpkin-sized), mouse wheel / `V` / menu, saved with the look (a double-click and then a corner button were tried and dropped: one clashed with the page click, the other was odd to look at) _R4.7, R4.8_

## Desktop client
- [x] 9. Transparent frameless always-on-top window; single instance *(built before this spec)* _R4.2, R7.3_
- [x] 10. Drag fix: give Wails' drag message the real cursor position _R7.1_
- [x] 11. Settings file with an `OnChange` hook; look saved by the app, not the browser _R5.5_
- [x] 12. Window position and size memory, several monitors and DPI _R7.1, R7.2_
  - [x] 12.1 `ChoosePlacement` as a pure function with a test over every position x layout
  - [x] 12.2 Create off screen and move after Wails has placed it (a hidden window is re-centred when shown)
  - [x] 12.3 Per-view window size (Large / Small), resize around the centre, start in the saved view _R4.9_
- [x] 13. Hand the keyboard focus back after launch; fault-faking shortcuts off in the client _R6.7, R7.4_
- [x] 14. Right-click menu and tray; menu ticks follow the saved choice _R7.5_
- [x] 15. Start with Windows (current user's Run key only) _R7.6_
- [ ] 16. Exercise the tray icon and tray menu (today: the program builds and runs with them; no test and no one has looked closely) _R7_
- [ ] 17. Verify resizing by dragging an edge in the real window _R7.1_
- [ ] 17a. Scroll the wheel over the real window and watch it switch view (needs the user's mouse; today only the page logic, the resize and a start in Small are verified) _R4.7, R4.9_

## Kiro link
- [x] 18. Hook script that writes only kind and time, never reads stdin, always exits 0 _R9.2_
- [x] 19. Strict feed reader in Go; "KIRO WORKING" label; reactions for task-done, stop, prompt _R9.1, R9.3_
- [x] 20. MCP server `specter_status` over stdio, read-only, allow-listed output, honest when the gateway is unreachable _R9.4_
- [x] 21. Project hooks: Kiro events -> file; save -> tests _R9_
- [ ] 22. Add `specter-status` to the user's MCP settings (needs the user: agents cannot write `.kiro/settings/`) _R9.4_
- [x] 23. Kiro credits page labelled as such _R9.5_

## Release
- [x] 24. Repository hygiene: single page under `web/`, bridge under `bridge/`, old experiments archived and ignored
- [x] 25. `scripts/test-all.ps1` runs every suite
- [x] 26. Portable package (zip) with the exe, README, licence and the demo page: `scripts/package.ps1` (5 MB; unzipped and run on its own)
- [x] 27a. Pages and test workflows written (`.github/workflows/pages.yml`, `ci.yml`); **never run**, they need the repository on GitHub
- [ ] 27b. Put the repository on GitHub, set Pages to "GitHub Actions", check the demo URL and that CI is green
- [ ] 28. Record the 3 minute video (storyboard in `docs/VIDEO_SCRIPT.md`)
- [ ] 29. Final submission text (a draft with the honest account of how Kiro was used is in `docs/SUBMISSION.md`; fill in the links)
- [ ] 30. Make the first commit (the repository is initialised but nothing is committed; the author's own name and e-mail are needed)
- [ ] 31. Settle the CPU measurement: the two measuring scripts disagree (about 4 to 10 percent against 12 to 18 percent of one core)
- [x] 32. Program icon and version information (pumpkin icon drawn in code, `scripts/make-icon.go`)

## Added after the first build
- [x] 23. Other gateways: address and read key, keys in the credential store, a settings window from the menu _R10.1, R10.2, R10.3, R10.4_
- [x] 24. Subscription submenu, and a fix for choosing a provider that is not in use (regression test) _R10.5_
- [ ] 25. Window name on the number (5 hours, 7 days) and vendor adapters: not started _R10.5_
