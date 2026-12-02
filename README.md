# Specter Scope

**A costume for your AI gateway.** A small see-through window floats on your desktop. A character in a Halloween costume
shows, with his face, how your local AI gateway is doing. Asleep when it is idle. Busy when calls are running. Sweating when
errors pile up. Cracking in a storm. **Possessed** when a request hangs. Gone when the line is lost. A small panel holds the
numbers; when nothing is happening the panel goes quiet too.

![The four skins](docs/img/skins.png)

It is built for **Kiroween 2026, Costume Contest** ("a haunting UI that enhances function"): the creepy part *is* the
function. You do not read a dashboard, you glance at a face.

## Try it

- **In a browser, no install:** the live demo is at https://laistery.github.io/specter-scope/ (or open `web/index.html` locally). It runs on a looping demo script that goes through every state. Press `?` for the keys.
- **Desktop client (Windows):** download `SpecterScope-<version>-windows-x64.zip` from the [v0.2.0 release](https://github.com/laistery/specter-scope/releases/tag/v0.2.0), unzip it, run `SpecterScope.exe`. It reads a local [Magpie](https://github.com/yetone/magpie) gateway; if it cannot find one within 8 seconds it shows demo data and says so on its plate.

### Keys and mouse

The right-click menu lists these too, so you can find them without this page.

| Action | Desktop client | Browser |
|---|---|---|
| Next number in the third box | Click | Click |
| Switch Large / Small | Scroll down (Small) or up (Large), or `V` | Scroll, or `V` |
| Move the window | Drag it | (not applicable) |
| Menu: skin, colour, motion, quiet, reset, hide, quit | Right-click | (not applicable) |
| Skin / colour / motion / quiet | `S` / `C` / `M` / `Q` | same |
| Always on top | `Ctrl+T` (or the menu) | (not applicable) |
| Quit | `Ctrl+Q` (or the menu) | (not applicable) |
| Show or hide the key help | (not in the client) | `?` |
| Force a state, pause, simulate trouble, restart | (off in the client) | `1`–`7`, `Space`, `E` `K` `P` `L` `D`, `R`, `A` (auto), `H` (pin the details) |

The browser keys that fake trouble or force a state are off in the desktop client, so a stray key press cannot change what you see while you work.

### The seven states
![States](docs/img/states.png)

| State | When | Face |
|---|---|---|
| waiting | not connected yet | half asleep, dim |
| asleep | connected, idle | eyes closed, breathing slowly |
| awake | calls are running | eyes open, tapping |
| uneasy | two errors in 30 s, or a slow request | sweating |
| alarm | an error storm | cracking, eyes glowing red, shaking |
| ghost | a request has been stuck for minutes | pale, hollow eyes, wisps rise off him |
| offline | the gateway is gone | faded and grey |

Quota never changes his state. Low quota only pales his face.

### Four skins, four colours each
Pumpkin doll (default), black cat, mummy, gingerbread man. `S` changes the skin, `C` the colour, or use the right-click menu.

![Colours](docs/img/colours.png)

## What it does for you

- **Glance, do not read.** The face is the status. The panel shows the shield (it wears down only when something is really wrong), what is running, the API's health, and the quota. **Click** the window to flip the third box between each provider's quota, tokens per second, and tokens today.
- **Quiet when quiet.** Idle and fine: the WORK and API boxes step aside, and after 30 s of sleep the whole thing eases into a compact view. The whole window breathes; faster when tokens are flowing.
- **Motion you choose.** *Calm* (default): breathing and the state, nothing else. *Lively*: he reacts to real events: a finished call pulses, an error makes him flinch, a long call that worked and each million tokens make him cheer. *Show*: bigger, for demos.
- **Two views.** **Scroll the mouse wheel** over the window (down = Small, up = Large), or press `V`, or use the right-click menu, to switch between *Large* (the whole panel, 640 x 424) and *Small* (160 x 180, about the size of the pumpkin head): the bust above a thin strip with the shield bar, one word and one number. Small is its own layout, not a shrunken Large, and each view remembers the size you give it. The window keeps its centre when it switches.
- **Fits any window.** Drag an edge: it re-lays out for the size. See-through, always on top, remembers where it was, across several monitors and scales.

![Small view](docs/img/small.png)
- **Right-click** for skin, colour, motion, simulated trouble, quiet mode, always on top, start with Windows, reset position, hide to tray, quit.

## Choosing what it shows

- **Subscription (right-click menu):** *Auto (providers in use)*, which follows the tightest of the providers you are using, or any one provider the gateway reports. The choice is saved, and the number and the status line always name the provider and say what is left.
- **Other gateways... (right-click menu):** add another Magpie-compatible gateway with its address and a read key. Up to five. Plain http only for localhost. The key goes to the Windows credential store and is never shown again. A gateway that stops answering drops out of the list at the next update.
- The providers in the menu are the ones your gateways report. `QUOTA_PROVIDERS` still adds providers to the quota list at start-up.

## Privacy: it only looks

- It sends only **GET** requests to the gateways it reads (your Magpie, and any extra gateway you add) and never writes to them. An extra gateway's key is kept in the Windows credential store, sent only to the address you typed, and never shown again.
- Only a fixed list of numbers and provider ids ever reaches the screen. Accounts, keys, e-mail addresses, hosts, session ids, prompts and replies are never decoded into anything. Tests feed secrets in on purpose and check nothing comes out.
- It opens **no network port**. The page and the reader talk inside the window.
- It shows no money amounts and uses no pop-ups.
- The only things it writes: a few short names (skin, colour, motion) and the window position, in your user config folder.
- When the numbers are not real (demo data, simulated trouble, a previewed state) a plate says so; when they are real the plate hides.

## Built with Kiro

Kiro is used in two ways. The honest summary first: most of this project was built conversationally in Kiro, and the spec in
`.kiro/specs/specter-scope/` was **written afterwards** (it says so at the top) to pin down what the program must do and tie each requirement to the test that checks it.

**In the repository (`.kiro/`):**
- `specs/specter-scope/`: requirements, design (with a diagram), tasks, with open items left open.
- `steering/`: the product rules (never leak, be quiet, be honest), how it is built, how to add a skin, and a rule for looking at the gateway before big work.
- `hooks/`: tests run when the page or the Go code is saved; four hooks tell the monitor what Kiro is doing.

**In the product:**
- **Kiro hooks drive the character.** A hook script appends one line (`{"t":…,"type":"task-done"}`) per event to a small file. Specter Scope reads new lines; no port, no prompt text. While Kiro works the panel says `KIRO WORKING`; a finished spec task makes him cheer.
- **An MCP tool, `specter_status`,** lets Kiro ask how healthy the gateway is and how much quota is left, and says plainly when it cannot reach it. A steering rule tells Kiro to ask before big work when quota is low. See `docs/KIRO_LINK.md` to set it up.
- The Kiro credits get their own page in the panel.

## Build and test

Needs Go 1.26, Node 20+, and (for the page tests) Chrome or Edge.

```powershell
pwsh scripts/test-all.ps1            # every suite: page, bridge, go, mcp, kiro
pwsh scripts/test-all.ps1 -Only go   # one of them
cd app/specterscope
./sync-page.ps1                      # copy web/index.html into the client
go build -ldflags "-H windowsgui -s -w" -o bin/specterscope.exe .
pwsh scripts/package.ps1             # dist\SpecterScope-<version>-windows-x64.zip
pwsh scripts/smoke-client.ps1        # start it 6 times, check the window is on screen where it was saved
pwsh scripts/measure.ps1             # CPU and memory in several situations
# on Windows, the credential store test (writes and removes one entry; skipped unless you set the variable):
$env:SPECTER_KEYRING_TEST = '1'; go test -run TestOSKeyStoreRoundTrip ./...
```

Settings for the client (environment variables): `MAGPIE_URL` (default `http://127.0.0.1:3425`), `MAGPIE_API_BASE` (`/v1/magpie`), `QUOTA_PROVIDERS` (extra providers to always show, default `kiro`).

### Layout
```
web/index.html          the page: one file, no build, no dependencies; it tests itself (?selftest=1)
web/gateways.html       the settings page for other gateways (served inside the desktop client)
app/specterscope/       the desktop client (Go, Wails v3); gateways.go holds the other gateways and the credential store
bridge/                 a Node twin of the reader, for development
mcp/                    the MCP server for Kiro
scripts/                tests, packaging, the Kiro hook script
docs/                   guides
.kiro/                  specs, steering, hooks
```

### Publish the demo
`.github/workflows/pages.yml` publishes `web/` to GitHub Pages when the repository is on GitHub with Pages set to "GitHub Actions". The page works from any static host: it is a single file.

## What it costs

Measured on a 32-logical-core Windows machine: a 15-second sample of the default view (Large, Calm, live data) came to about
**7 percent of one core**. The web view renderer took 3.6 percent, its GPU process 1.7, the program itself 0.5, and the other
processes almost nothing (`scripts/cpu-by-process.ps1`). The working sets of all the processes add up to about 420 MB; shared pages are
counted in each, so the real figure is lower. `scripts/measure.ps1` covers the other situations (sleep, busy, Show motion, wisps).
The executable is about 12 MB.

## Known limits

- Windows only for the desktop client (the page runs anywhere).
- Magpie is the main source. An extra gateway must speak Magpie's quota endpoint (`/v1/magpie/quotas`) with a read key. There are no adapters for individual vendors yet, so a vendor is shown only through a gateway that already reports it.
- A provider's number is its tightest window (for example MiniMax-CN shows its 5-hour window at 27 percent while its 7-day window is at 84 percent). The number does not yet print the window's name on the screen.
- *Auto (providers in use)* follows the tightest of the providers you are using. A provider you have not used recently appears in the menu, and shows its own number when you choose it.
- The tray icon and tray menu, and resizing by dragging an edge, have not been exercised by any test (the program starts and runs with them; nobody has looked at them closely yet).
- Motion was checked on still images and by watching, not by an automated test of how it looks over time.

## Licence
MIT. See `LICENSE`.
