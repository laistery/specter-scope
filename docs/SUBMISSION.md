# Submission draft: Specter Scope (Kiroween 2026, Costume Contest)

> Draft for the submission form. Edit the parts in [brackets]. Check the numbers against `pwsh scripts/test-all.ps1` before you paste them.

## One line
A see-through desktop costume that shows how your local AI gateway is doing with a Halloween character's face: asleep, working, sweating, cracking, possessed, gone.

## Inspiration
Dashboards are read; faces are glanced at. I run a local AI gateway that hands out calls and quota, and what I wanted to know ten times a day was only "is it fine?". A creature that sleeps when all is well and gets possessed when a request hangs answers that in half a second, and it is the kind of interface that belongs in Halloween.

## What it does
- A frameless, **fully transparent**, always-on-top window with a character in costume: a pumpkin doll (default), black cat, mummy or gingerbread man, four colours each.
- **The face is the status.** Seven states from a priority ladder with dwell rules (escalate at once, calm down slowly). A shield wears down only when something is really wrong; quota never changes his state, it only pales his face.
- **A quiet panel.** WORK, API and QUOTA boxes that step aside when nothing is happening; click for each provider's quota, tokens per second, tokens today.
- **Motion you choose:** Calm (breathing only), Lively (reactions to real events), Show. The whole window breathes, faster with the token speed.
- Fits any window size, remembers its place across monitors and scales, right-click menu, tray, start with Windows.
- **Reads, never writes.** Only GETs, to Magpie and to any extra gateway the user adds. A fixed allow-list of numbers reaches the screen. No network port. An extra gateway's key is kept in the Windows credential store and is never shown again.
- **Choose what it follows.** The right-click menu has a Subscription submenu: auto (the tightest of the providers in use), or any one provider. The number on screen always says which provider it is and that it is what is left.

## Timeline
- **Planning notes: 31 October 2026.** The planning documents in the project's history are dated 31 October, after the submission period opened on 30 October.
- **Development started: 8 November 2026.** Most of the building happened in Kiro, in conversation, from that date.
- **First put under git: 2 December 2026.** The repository's public history therefore shows a single commit on that day. That commit is a snapshot, not the start of the work. Earlier history stayed on my own machine and is not in the repository. I did not change any commit date.

## How I built it with Kiro
I want to be exact about this.

- **Most of the building was conversation in Kiro**, in vibe mode: design talk, trying things, fixing what the real window showed.
- **The spec was written afterwards** (`.kiro/specs/specter-scope/`, marked retrospective at the top). Its value is that every requirement is tied to the test that checks it, and the things I did not cover are listed as open.
- **Steering** (`.kiro/steering/`) holds the rules the code must keep: never leak or write, be quiet, be honest; how it is built; how to add a skin.
- **Hooks** (`.kiro/hooks/`): saving the page or the Go code runs the tests. Four more tell the running monitor what Kiro is doing.
- **Kiro is part of the product:**
  - Hooks append one line per event to a small file; the monitor reads it. While Kiro works the panel says `KIRO WORKING`; a finished spec task makes the character cheer. The hook script never reads standard input, where Kiro puts prompts, and a test checks that.
  - An **MCP server** gives Kiro a read-only tool, `specter_status`, so it can look at the gateway's health and remaining quota before big work. A steering rule tells it to ask me when quota is low.
- **What testing found.** Choosing a provider that was not in use in the menu showed another provider's number; a regression test now pins it, after a real session showed it. The page tests itself (`?selftest=1`, 58 checks). Tests found `?skin=__proto__` slipping through a lookup. I found, by driving the real window, that Wails posts its drag message without a cursor position (the window leapt on every drag), that a hidden window is re-centred when shown (which broke position memory), and that the keyboard focus stayed on the monitor after launch. I noticed the shield draining on ordinary long requests in use, and a test now pins the rule.

## Challenges
- Making "quiet" a feature: a single error must not worry him, an ordinary long request must not wear the shield, and the fault-faking keys must not fire while you type.
- A transparent window that survives several monitors with different scaling.
- Keeping the reader tight enough that nothing the gateway returns (accounts, keys, prompts) can reach the screen, and testing that with a fake gateway that returns secrets on purpose.

## Accomplishments
- A character you can read in half a second, in four skins and sixteen colours, all drawn in code (no image files), one HTML file for the page.
- The privacy properties are tested, not only claimed.
- It works with no gateway at all (demo data, and it says so).

## What I learned
Reaction is a budget. The first version did a little of everything all the time; the good version does nothing until something real happens.

## What's next
A second data source that uses only Kiro's own activity, so the face works without any gateway. It is planned in `.kiro/specs/data-sources/` and not built yet. Also open: tests for the tray and for edge-resizing; adapters for individual vendors (today a vendor appears only through a gateway that reports it); and printing the window's name on the number (MiniMax-CN shows its 5-hour window, not its 7-day one, but the screen does not say so yet).

## Built with
Go, Wails v3, WebView2, go-keyring (Windows Credential Manager), JavaScript (canvas), Node (MCP server), PowerShell, Kiro.

## Links
- Repository: https://github.com/laistery/specter-scope
- Live demo page (runs in the browser, shows demo data, says so): https://laistery.github.io/specter-scope/
- Desktop download (Windows, unzip and run): https://github.com/laistery/specter-scope/releases/tag/v0.2.0
- Video (under 3 minutes): [to be added after upload]
- Blog post: [to be added after publishing; the draft is in docs/PUBLICITY.md]
