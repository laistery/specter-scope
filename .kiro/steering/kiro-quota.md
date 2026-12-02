# Look at the gateway before big work

If the `specter_status` tool is available (the Specter Scope MCP server), use it before starting something large or long-running,
such as a multi-file refactor, a long test run, or work that makes many model calls.

- If `connected` is false, say so: nothing is known about quota or errors, so do not assume everything is fine.
- If a quota is low (the tool's `advice` says so, roughly under 15 percent left), prefer small, focused changes and **ask the user before going large**.
- If an error storm or a stuck request is reported, do not start big batches; wait or ask.
- The tool is read-only and returns only numbers; it never needs, and must not be given, credentials.
