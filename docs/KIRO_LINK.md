# The Kiro link

Specter Scope listens to Kiro in two ways, and Kiro can listen to Specter Scope in one.

## 1. Kiro tells the monitor what it is doing (hooks)

Four hooks in `.kiro/hooks/` run `scripts/kiro-event.ps1` when you send a prompt, when a spec task starts, when a spec task finishes,
and when the agent's turn ends. The script appends one short line to

```
%LOCALAPPDATA%\specterscope\kiro-events.jsonl
```
(override with the environment variable `SPECTER_KIRO_FEED`), for example:

```
{"t":1762500000000,"type":"task-done"}
```

What the monitor does with it:

| Event | Effect |
|---|---|
| `prompt`, `task-start` | the panel shows `KIRO WORKING`; a small pulse |
| `task-done` | he cheers, and a "KIRO: TASK DONE" label shows (in Lively or Show) |
| `stop` | `KIRO WORKING` ends; a small pulse |

(In **Calm**, the default in the desktop client, the label still shows but he does not react. Switch to Lively from the right-click menu.)

**Privacy, by construction:**
- The script writes only the kind of event and the time. It never reads its standard input, which is where Kiro passes prompts and tool details. A test pipes a "secret prompt" in and checks it is absent from the file.
- The monitor reads the file strictly: a known kind, a time close to now, a short line. Everything else is ignored.
- There is no port. The monitor only reads the file. Past 64 KB the script trims it to the last 100 lines.
- A hook script always exits 0, so it can never block Kiro.

## 2. Kiro asks the monitor how the gateway is (MCP)

`mcp/specter-status.mjs` is a small MCP server with one read-only tool, `specter_status`. It returns whether the gateway is reachable,
what is running, stalls, errors, each provider's remaining quota, tokens per second, tokens today, and a plain-language hint
("quota is low: prefer small changes and ask before large ones"). If the gateway cannot be reached it says so and does not claim all is well.

Add it to your Kiro MCP settings (`.kiro/settings/mcp.json` in the workspace, or `~/.kiro/settings/mcp.json`), adjusting the path:

```json
{
  "mcpServers": {
    "specter-status": {
      "command": "node",
      "args": ["F:/path/to/this/repo/mcp/specter-status.mjs"],
      "env": { "MAGPIE_URL": "http://127.0.0.1:3425" },
      "disabled": false
    }
  }
}
```
The steering file `.kiro/steering/kiro-quota.md` already tells Kiro to use the tool before large work and to ask you when quota is low.

(An agent cannot write the files under `.kiro/settings/`, so this step is yours.)

## 3. The credits page

Click the window to cycle the third box. The page for the `kiro` provider is labelled `KIRO CREDITS`.

## Trying it

```powershell
pwsh scripts/kiro-event.ps1 -Type prompt     # the panel shows KIRO WORKING
pwsh scripts/kiro-event.ps1 -Type task-done  # he cheers (in Lively)
pwsh scripts/kiro-event.ps1 -Type stop       # it ends
pwsh scripts/test-all.ps1 -Only kiro         # the hook script's tests
pwsh scripts/test-all.ps1 -Only mcp          # the MCP server's tests
```
