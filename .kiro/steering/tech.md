# Specter Scope: how it is built

## Layout
- `web/index.html`: the page. **One file, no build step, no dependencies.** The source of truth for everything visual and for the state logic.
- `app/specterscope/`: the desktop client (Go, Wails v3). `frontend/dist/index.html` there is a **generated copy** of the page: run `app/specterscope/sync-page.ps1` after changing the page, never edit the copy.
- `bridge/magpie-bridge.mjs`: Node twin of the reader, a development tool. It must stay in step with `app/specterscope/magpie.go`.
- `mcp/`: the MCP server `specter_status` (read-only).
- `scripts/`: `test-all.ps1`, the Kiro hook script, packaging.
- `archive/` is git-ignored history; do not build on it.

## Tests: run them
- Everything: `pwsh scripts/test-all.ps1`. One suite: `-Only page | bridge | go | mcp | kiro`.
- The page tests itself: open `web/index.html?selftest=1`. Add a check for every new pure function.
- A change to the snapshot needs the same change, with tests, in **both** Go and Node.
- `gofmt` must report nothing; `go vet ./...` must be clean.

## Page conventions
- **Every colour literal lives in the block between `/*COLORS-BEGIN*/` and `/*COLORS-END*/`**, including skin variants. A test fails otherwise.
- The source must not contain a dollar sign or a modal call (`alert`, `confirm`, `prompt`); a test fails otherwise.
- Use `own(obj, key)` for any lookup by a name that came from outside (address, file, menu). `obj[name]` accepts `__proto__`.
- Logic goes in pure functions that take their inputs and return a value; drawing reads state. That is what makes the self-test possible.
- Window size is never assumed: draw in the 640 x 424 space and let `layoutFor` place it.

## Go conventions
- Windows-only code lives in `*_windows.go` with a stub in `*_other.go`.
- Files the program writes (settings, window state) are written to a temp file then renamed; reads accept only small, well-formed content.
- Menu items run fixed calls built from plain lowercase words (`window.__menu('skin','cat')`); the page re-checks them.

## Gotchas learned the hard way
- A hidden Wails window is not created until shown, and is centred then. The client creates the window off screen and moves it.
- Wails 3.1.0 posts the drag message with no cursor position; `dragfix_windows.go` supplies it. Do not remove it.
- `.kiro/settings/` cannot be written by an agent; MCP settings must be edited by the user.
- When driving the real window from a test, never move the user's mouse.

## Credentials and extra gateways
- Keys for extra gateways live only in the Windows Credential Manager, through `go-keyring` (`gateways.go`, service `SpecterScope`, user `gateway/<name>`). Never write a key to a file, a log, the snapshot or the page.
- The settings page `web/gateways.html` is copied as it is by `sync-page.ps1` (no Wails runtime). It only calls `/api/gateways`.
- The real credential store has one test, skipped by default: `SPECTER_KEYRING_TEST=1 go test -run TestOSKeyStoreRoundTrip ./...`.
- The subscription menu is built from `Poller.Subscriptions()`; the page checks every word it gets back (`isSub`), and the menu sends only `sub` with a provider id.
