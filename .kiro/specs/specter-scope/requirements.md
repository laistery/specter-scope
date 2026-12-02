# Specter Scope: Requirements

> **Status: retrospective.** Most of Specter Scope was built conversationally in Kiro before this spec existed.
> This document was written afterwards to pin down what the program must do and to tie each requirement to the test
> that checks it. Where a requirement has no test yet it says so in "Not yet covered". It is not a claim that the work
> was spec-first.

## Introduction

Specter Scope is a small see-through, always-on-top window. A costumed character (a pumpkin doll, a black cat, a mummy or
a gingerbread man) shows at a glance how a local AI gateway (Magpie) is doing. The character's face is the status; a small
panel shows the numbers. It must be quiet when all is well, readable at a glance when it is not, and it must never leak
anything the user would not want on screen.

Terms: **state** is one of waiting, asleep, awake, uneasy, alarm, ghost, offline. **Reaction** is a brief gesture for a
real event. **Skin** is a character; **variant** is one of its four colour sets. **Gateway** is Magpie.

## Requirements

### R1. Read-only, and nothing sensitive leaves the reader
**User story:** As someone who runs an AI gateway with keys and accounts, I want the monitor to only look, so that it can
never change anything or show anything private.

1. THE reader SHALL only issue HTTP GET requests to the gateway and SHALL never write to it.
2. THE reader SHALL decode only the fields it needs, and THE snapshot given to the page SHALL contain only an allow-listed set of numbers, flags and provider ids.
3. IF the gateway's replies contain e-mail addresses, keys, hosts, session ids, prompts or replies, THEN none of them SHALL appear in the snapshot.
4. THE program SHALL NOT open a network port; the page and the reader SHALL talk inside the window.
5. THE program SHALL NOT display money amounts, and SHALL NOT use pop-ups or modal dialogs.

*Verified by:* bridge "the snapshot carries nothing but the allow-listed fields..."; Go `TestSnapshot_OnlyAllowListedFields`,
`TestPoller_AgainstFakeMagpie_NoLeak`, `TestHandler_ReadOnly`; page "source rules: no currency sign, no modal calls, no colour literals outside the colour block".

### R2. Connection state
**User story:** As a user, I want one face that tells me whether the gateway is idle, working, in trouble or gone.

1. THE state SHALL follow this priority: no connection yet (waiting) < lost (offline) < stalled (ghost) < error storm (alarm) < repeated errors or slow request (uneasy) < calls in flight (awake) < idle (asleep).
2. WHEN the wanted state is worse than the current one, THE state SHALL change immediately.
3. WHEN the wanted state is better, THE state SHALL stay for at least 3 s and the better condition SHALL hold for 2 s before it changes.
4. A single error SHALL NOT make the character uneasy; two within 30 s SHALL.
5. Requests in flight for longer than 30 minutes SHALL be ignored as stale records, not counted as a stall.
6. Requests waiting in the gateway's own queue (phases "slot", "rpm") SHALL NOT count as stalled.
7. Calls cancelled by the client (status 499) SHALL NOT count as errors; the gateway's own "failed" list SHALL decide what is an error.
8. THE very first poll SHALL be treated as history and SHALL NOT produce pulses or errors.

*Verified by:* page "state priority...", "de-escalation..." and the other state-machine checks; bridge and Go tests `IsRealError`,
`SummarizeActive_ZombieAndQueue`, `IngestRows_ColdStartIsHistory`, `IngestRows_FailedListDecidesErrors`.

### R3. Shield and quota
1. THE shield SHALL fall only when the labels stop saying "calm": from 2 errors in 30 s, from a storm, and from the slow-request threshold up to the ghost threshold.
2. A request of ordinary length (up to the slow threshold) and a single error SHALL cost the shield nothing.
3. Quota SHALL NEVER change the character's state or the shield; low quota SHALL only pale the face.
4. THE third readout SHALL show each provider the user actually uses (tightest first), then tokens per second, then tokens today; a click SHALL move to the next page and SHALL NOT change any state.
5. Tokens per second SHALL be the generation speed of recent calls with the wait for the first token left out.

*Verified by:* page "shield: ordinary slow requests and a single error cost nothing...", "click: cycles the third box...", "number format";
bridge "tokens per second...", "one quota per provider...".

### R4. Adapts to the window
1. THE drawing SHALL fill any window size, centred, and SHALL choose a richer or simpler view (full, readouts only, one line) by size so text stays readable.
2. THE window SHALL be fully see-through; nothing SHALL be painted behind the character except his panel.
3. WHEN he has slept for 30 s and the mouse has been still, THE view SHALL ease into a compact one; any activity or a state above asleep SHALL bring the full view back at once.
4. WHEN nothing is happening (no calls, no trouble), THE WORK and API boxes SHALL step aside and the quota box SHALL take the whole width; they SHALL return as soon as there is something to report.
5. THE details (state list, raw numbers, caption, key hints) SHALL be off by default.
6. THE whole picture SHALL breathe; the breathing SHALL speed up and deepen with the current token speed, SHALL stop when offline or in quiet mode, and SHALL never make the picture larger than its fitted size.

7. THERE SHALL be two views, Large and Small, switched by the mouse wheel over the window, the `V` key or the menu; the choice SHALL be remembered. Small SHALL be a layout of its own (a bust and a thin strip with the shield bar, one state word and one number, about the size of the pumpkin head), with type that does not scale, and SHALL fall back to the one-line view when the window is too small for the strip.
8. THE view switch SHALL NOT share a gesture with the page click: scrolling down SHALL go to Small and up to Large (each direction names its target, so repeats change nothing), ctrl + wheel SHALL be left to the browser, and a click SHALL only turn the page.
9. IN the desktop client, switching view SHALL resize the window around its centre, keep it inside the monitor, and give each view the size the user last gave it (Large 640 x 424 and Small 160 x 180 to start with).

*Verified by:* page "adaptive view..." (three checks), "idle view...", "floating details...", "quiet panel...", "breathing..." (two checks), "small view..." (five checks), "wheel..." (two checks); Go `TestSkinCatalogMatchesThePage` (view names agree), the `ResizeForView` / `ViewDip` tests in `windowstate_test.go`. Checked by hand in the real window: starting in Small gave 160 x 180 (240 x 270 px at 150 %) with the centre unchanged. *Not yet exercised:* the live mouse wheel in the real window (the agent may not drive the user's mouse; the same handler is tested with synthetic wheel events in the page).

### R5. Skins and colours
1. THE program SHALL offer four skins, each with four colour variants, and SHALL start with the pumpkin doll.
2. EVERY skin and variant SHALL draw in all seven states, with every reaction at full strength, without errors.
3. THE main colour of every skin and variant SHALL contrast with a dark backdrop by at least 2.5 : 1.
4. UNKNOWN or hostile skin, variant or motion names (from an address, a stored file, or the menu) SHALL be refused and replaced by defaults; prototype names such as `__proto__` SHALL never count as valid.
5. THE choice SHALL be remembered between runs; in the desktop client it SHALL be saved in the app's own settings file.

*Verified by:* page "skins: ..." (two checks), "colour variants..." (two checks), "look memory..." (three checks), "own-property guard"; Go `TestCleanLook_DropsAnythingMalformed`,
`TestSettings_SavesAndReloads`, `TestSettingsHandler`, `TestSkinCatalogMatchesThePage`.

### R6. Motion that is not annoying
1. THE program SHALL have three motion levels: Calm (default in the client), Lively and Show; the web demo SHALL start Lively.
2. IN Calm there SHALL be no event reactions; only breathing, blinking and the state itself.
3. A finished call SHALL pulse, an error SHALL make him flinch (without changing his state), a successful call over 60 s and each whole million tokens in a day SHALL make him cheer.
4. REACTIONS SHALL be limited to one per gap (1.5 s; 0.7 s in Show); a more important one MAY cut in; events older than 4 s SHALL not be replayed.
5. QUIET mode SHALL silence all reactions and breathing.
6. WHEN he is asleep or offline and nothing else is moving, THE drawing SHALL slow to about 12 frames per second.
7. THE fault-faking shortcuts (E K P L D, 1-7) SHALL be off in the desktop client; the same actions SHALL be in the right-click menu, labelled as simulated.
8. WHEN anything on screen is simulated or previewed, THE plate SHALL say so; WHEN the numbers are real and nothing is simulated, THE plate SHALL be hidden.

*Verified by:* page "motion levels...", "reactions..." (three checks), "token milestone...", "frame rate...", "desktop client...", "plate...", "menu commands...", "wisps...", "bat...".

### R7. The window behaves
1. THE window SHALL be draggable from anywhere and resizable, and SHALL remember its position and size between runs.
2. ON several monitors THE window SHALL return to its monitor; IF that monitor is gone, it SHALL land on the main one; IT SHALL never end up out of sight; IF the monitor's scale changed, the size SHALL be converted.
3. THE program SHALL be single-instance; starting it again SHALL bring the first window forward.
4. AFTER starting, THE keyboard focus SHALL be handed back to the window the user was in.
5. THE right-click menu SHALL offer skin, colour, motion, simulated trouble, quiet mode, always on top, start with Windows, reset position, hide to tray and quit; its ticks SHALL follow the saved choice.
6. "Start with Windows" SHALL only touch the current user's Run key.

*Verified by:* Go `TestChoosePlacement_*` (ten checks, including one over every saved position and monitor layout), `TestWinState_FileRoundTripAndGarbage`,
`TestAnchoredLParam`, `TestAutostart_OnOffAndQuoting`, `TestSkinCatalogMatchesThePage`. *Not yet covered by a test:* focus hand-back (measured by hand, three of three runs), the tray, edge-dragging.

### R8. Works without Magpie
1. IF no gateway is found within 8 s of starting, THE client SHALL show its demo data and say so on the plate; WHEN a gateway appears, it SHALL switch to real data and say so.
2. ONCE a gateway has been seen, a later disappearance SHALL show as a real "line lost", not as demo data.
3. A gateway never seen SHALL read as "waiting", not "line lost".

*Verified by:* page "no Magpie: demo data after the grace period...".

### R9. Kiro link
1. Kiro hooks MAY append one line per event (`prompt`, `task-start`, `task-done`, `stop`) to a small file; the program SHALL read only new lines, strictly, and SHALL ignore everything else.
2. THE hook script SHALL write only the event kind and the time, SHALL never read the standard input (where Kiro puts prompts and tool details), and SHALL always exit 0.
3. WHEN Kiro is busy, the panel SHALL say "KIRO WORKING"; a finished task SHALL make him cheer; a stop or prompt SHALL pulse.
4. A read-only MCP tool `specter_status` SHALL let Kiro ask how healthy the gateway is and how much quota is left; it SHALL return only allow-listed numbers and a plain-language hint, and SHALL say plainly when the gateway is unreachable.
5. THE Kiro credits page SHALL be labelled as such.

*Verified by:* Go `TestParseKiroLine`, `TestKiroFeed_*`; `scripts/kiro-event.test.ps1`; `mcp/selftest.mjs`; page "Kiro events...".

## Not yet covered
- Tray icon and tray menu behaviour (builds and runs; not exercised by a test, not looked at closely).
- Resizing by dragging an edge in the real window.
- Visual quality of motion over time (checked on still images only).

### R10. Other gateways and subscriptions *(added after the first build, same rules as R1 and R5)*
1. THE user SHALL be able to add up to five other Magpie-compatible gateways, each with an address and a read key, from a settings window in the right-click menu.
2. A gateway's key SHALL be kept only in the operating system's credential store. It SHALL NOT appear in any settings file, the snapshot, the page, a log or an error message, and the settings window SHALL show only whether a key is stored.
3. ONLY `https` addresses SHALL be used, plain `http` only for localhost; an address SHALL NOT carry a user name, query or path. A redirect SHALL NOT be followed, so a key never goes to a second address.
4. A gateway that stops answering SHALL drop out of the next update; no old numbers SHALL be kept as current.
5. THE right-click menu SHALL have a Subscription submenu: *Auto (providers in use)*, or any provider id the gateways report. A chosen provider SHALL show its own number even when it is not in use, and the number and the status line SHALL name the provider and say what is left.

*Verified by:* Go `TestValidateGateway`, `TestValidateGatewayListAndKey`, `TestGatewaysFileHoldsNoKey`, `TestGatewayHandlerNeverShowsKeys`, `TestGatewayPollKeyOnlyToItsAddress_AndNoRedirects`, `TestSubscriptionListHasProvidersOutsideTheQuotaList` (the regression for a provider not in use), `TestSnapshot_OnlyAllowListedFields`; page "subscriptions..." (three checks); the real credential store, `TestOSKeyStoreRoundTrip` (needs `SPECTER_KEYRING_TEST=1`). *Not yet covered:* the settings window and the menu items are not driven by a test; they were checked by building and starting the client.
