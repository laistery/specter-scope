# Video: 3 minutes

Goal in the first five seconds: *a haunted face that tells you your AI gateway's health.* Everything after proves it is real and well made.

How to make it easy to record: run the page with `?help=0&motion=show` (no key hints, big reactions), or the desktop client from
`SPECTER_QUERY="motion=show"`. The scripted demo loops through every state in 60 seconds, so one take covers the middle of the video.
For the desktop shots, put the window over a busy, bright desktop to show that it is truly see-through.

## Shot list

| Time | On screen | Say (short, in your own words) |
|---|---|---|
| 0:00 to 0:10 | Hard cut: the pumpkin, asleep, over a real desktop; then he wakes up | "This pumpkin is my AI gateway." |
| 0:10 to 0:30 | The 60 s loop at speed: awake, sweating (uneasy), cracking (alarm), possessed, offline | "Asleep when it is idle. Sweating when errors pile up. Possessed when a request hangs. Gone when the line is lost." |
| 0:30 to 0:50 | Close on alarm then ghost: wisps rising, shield breaking, STORM banner | "You do not read a dashboard. You glance at a face." |
| 0:50 to 1:10 | Click the panel: quota, tokens per second, tokens today. Idle: WORK and API step aside, then the compact view | "Quiet when quiet. Click for the numbers." |
| 1:10 to 1:35 | Scroll down over the window: it shrinks to the small view (bust and strip), scroll up to return. Right-click: Subscription, pick one provider; the strip and the status line change and name it. Then skin and colour: cycle all four skins, then a few colours. The menu shows the keys | "Scroll to choose how much of him you see. Four skins, four colours each. Same face, same rules." |
| 1:35 to 1:55 | Motion: Calm, then Lively: a finished call pulses, an error flinches (use the real gateway, or the demo loop); the window breathing; drag it between two monitors | "He reacts to real events, but only if you want him to. Calm is the default." |
| 1:55 to 2:25 | **Kiro.** Split screen: Kiro running a spec task, the character beside it. Run a prompt: `KIRO WORKING` appears. Task finishes: he cheers | "Kiro's hooks tell him what Kiro is doing. Nothing but the kind of event and the time is ever written." |
| 2:25 to 2:45 | Kiro asks `specter_status`; the reply: "quota is low, ask before large changes" | "And Kiro can ask him how the gateway is before it does big work." |
| 2:45 to 3:00 | Privacy lines (read-only, no port, allow-list) over the face; the `.kiro` folder; the test summary `pwsh scripts/test-all.ps1` all green. Aim to finish at 2:50 so the cut stays under three minutes | "It only looks. Specs, steering and hooks are in the repository, and the tests are green." |

## Things to show that a judge cannot easily see in screenshots
- Transparency over a bright desktop.
- The window breathing faster while tokens flow (record a long request on the real gateway).
- Moving the window to another monitor and restarting: it returns.
- The plate: `DEMO` on the web page and with no gateway; hidden with a real one; `SIMULATED` when you use the right-click "Simulate trouble".

## Say plainly
- The spec was written after most of the building; say so rather than imply otherwise.
- Tray and edge-resize are not covered by tests.
- The numbers are real: the Subscription menu and the status line name the provider, and the number is what is left in its tightest window (for example a 5-hour window).
- Other gateways are a settings window you open from the menu; the demo recording uses only your own Magpie.
