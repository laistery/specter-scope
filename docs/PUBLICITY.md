# Publicity: blog post and social posts (drafts)

The repository cannot post for you. These are ready to paste. Publish the blog post first, then put its link in the social posts.

Links to use:
- Demo: https://laistery.github.io/specter-scope/
- Repository: https://github.com/laistery/specter-scope
- Desktop download: https://github.com/laistery/specter-scope/releases/tag/v0.2.0
- Hashtag for the contest: #KiroweenHackathon26

---

## Blog post (English, for dev.to, Hashnode, Medium or AWS Builder Center)

**Title:** A Halloween face for my AI gateway: Specter Scope, built with Kiro

When an AI gateway goes wrong, it rarely shouts. A request hangs for two minutes. One provider's quota drains. Errors arrive in small bursts. You notice when the work has already stopped.

Specter Scope is a small, see-through, always-on-top window on the desktop. A character in a Halloween costume shows the gateway's health. It sleeps when nothing is happening. It sweats when errors pile up. It gets possessed when a request is stuck. It disappears when the gateway cannot be reached. You do not read it. You glance at it.

**What it reads.** The desktop client reads a local Magpie gateway, and any other Magpie-compatible gateway you add, with GET requests only. It opens no network port. A gateway's read key goes into the Windows credential store, is sent only to the address you typed, and is never shown again. It turns the answer into a fixed set of numbers and flags, and nothing else reaches the screen: no keys, no accounts, no prompts. A test feeds fake secrets into the reader on purpose and checks that none of them come out. If no gateway is found within eight seconds, the window shows demo data and says so on its plate.

**What it shows.** Seven states from a priority rule, with dwell times so the face does not flicker. A right-click Subscription menu lets you follow the tightest provider you use, or any one provider: the number on screen always names it and says what is left. A shield that wears down only when something is really wrong. A quiet panel with quota, tokens per second and tokens today. Two views: a large one for the whole panel, and a small one that is about the size of the pumpkin head. Scroll the wheel over the window to switch between them.

**How Kiro is part of it.**
- Most of the building was a conversation in Kiro: design, trying things, fixing what the real window showed.
- The spec in `.kiro/specs/specter-scope/` was written after most of the code existed. It says so at the top, and every requirement points at the test that checks it.
- Steering files in `.kiro/steering/` hold the rules the code must keep: never leak, never write, stay quiet, be honest.
- Kiro hooks run the tests when a file is saved. Four more hooks append one line per Kiro event (prompt, task start, task done, stop) to a small file. The monitor reads the file. The hook script never reads standard input, so prompts stay out of the file.
- An MCP server, `specter_status`, lets Kiro check the gateway's health and remaining quota before large work. I tested that call through Kiro itself.

**Timeline, stated plainly.** Development started on 8 November 2026. The planning notes are dated 31 October. The project was first put under git on 2 December, so the public history is one commit. Earlier history is on my machine, not in the repository.

**What does not work yet.** The desktop client is Windows only. It reads Magpie only. The tray icon and resizing by dragging an edge are not covered by tests. The gateway is the only data source that reports errors and quota, so Kiro's own events tell the monitor only whether Kiro is busy.

**Try it.** The web demo runs in any browser: https://laistery.github.io/specter-scope/ (it shows demo data and a DEMO plate). The Windows download is on the release page: https://github.com/laistery/specter-scope/releases/tag/v0.2.0

I built this for Kiroween 2026, Costume Contest. The code is MIT licensed. If you run a local AI gateway, I would like to hear what the face gets wrong.

---

## Social posts

**Post 1 (English, X or LinkedIn)**
Built Specter Scope for #KiroweenHackathon26: a see-through desktop costume that shows how my local AI gateway is doing. Asleep when idle. Sweating on errors. Possessed when a request hangs. Read-only, no network port. Web demo: https://laistery.github.io/specter-scope/ Blog: [link]

**Post 2 (English, the Kiro angle)**
Kiro hooks write one line per event to a file. A tiny monitor reads that file and the character reacts. The hook never reads standard input, so prompts never reach the file, and a test checks that. Specter Scope for #KiroweenHackathon26. Code: https://github.com/laistery/specter-scope

**Post 3 (Chinese, 即刻 or 微博)**
做了一个万圣节主题的桌面小工具 Specter Scope,参加 #KiroweenHackathon26。一个半透明的角色,显示本地 AI 网关的状态:空闲时睡觉,出错时冒汗,请求卡住时被附身。只读取数据,不开端口。网页演示:https://laistery.github.io/specter-scope/ 开源 MIT。

---

## Before posting
- Publish the blog first and paste its link into the posts and into `docs/SUBMISSION.md`.
- Attach a picture: `docs/img/small.png` or `docs/img/states.png`.
- Do not say you won or are expected to win. Say what you built.
