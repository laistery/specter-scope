# Specter Scope: product rules

Specter Scope is a see-through, always-on-top window where a costumed character shows how a local AI gateway (Magpie) is doing.
The spec is in `.kiro/specs/specter-scope/`. These are the rules that must hold in every change.

## Never leak, never write
- The reader only issues **GET** requests to the gateways it reads: the local Magpie, and any extra gateway the user adds. It never writes to any of them.
- An extra gateway's **key** lives only in the operating system's credential store (Windows Credential Manager). It is sent only in the
  `Authorization` header, only to the address the user typed. Redirects are never followed. A key never goes into a settings file, the snapshot,
  the page, a log or an error message. Plain http is accepted only for localhost. A test checks all of this with a fake gateway.
- What reaches the page is a **fixed-shape snapshot of numbers, flags and provider ids**. Do not add a field that could carry an
  e-mail address, key, host, account, session id, prompt, reply or file path. If a new number is needed, add it to the allow-list
  in the Go snapshot, the Node bridge, **and** their tests that feed secrets in on purpose and check nothing comes out.
- Do not open a network port. The page and the reader talk inside the window; Kiro talks to the monitor through a file.
- Do not show money amounts. No pop-ups, no modal dialogs, no sounds.
- The Kiro hook script writes only an event kind and a time, and never reads standard input.

## Be quiet
- Quota never changes the character's state or the shield; low quota only pales the face.
- A single error or an ordinary long request must cost nothing. The shield wears only where the labels stop saying "calm".
- Escalation is immediate; de-escalation waits (3 s minimum, then 2 s clear).
- Motion defaults to **Calm** in the desktop client: only breathing, blinking and the state. Reactions are for Lively and Show.
- The fault-faking shortcuts stay off in the desktop client; they live in the right-click menu and the plate says SIMULATED.

## Be honest
- The plate shows when the numbers are not real (demo data, simulated trouble, a previewed state) and hides when they are.
- If no gateway is found the client shows demo data and says so; it never pretends to be connected.
- Do not claim the project was built spec-first. The spec is retrospective and says so.
