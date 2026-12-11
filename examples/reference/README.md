# Harbor Log

A local watch desk for Pier 07. Replay an incoming field report, inspect the matching buoy signal revision, leave a note for the crew, and hand the terminal to a local child. No network, credentials, or persistent data are needed.

From the repository root:

```sh
go run ./examples/reference              # Pure Go
go run ./examples/reference -hybrid      # Lua frame and the same Go workspace
go run ./examples/reference -hybrid -check
go test ./examples/reference
```

Use a terminal around 100×24 cells to see both panes comfortably. `-dev-tools` enables the F12 inspector in either mode. The hybrid mode embeds `app.lua` and `chrome.lua` with `WithLuaFS`; it does not poll those source files. For a file-backed live-reload example, see [reactive](../reactive/).

| Try it | What to look for |
| --- | --- |
| `F4` | The local report arrives in chunks. `Timer` drives `MarkdownStream`; snapshots go to a sticky `RichView`. Scroll up to pause following, then return to the bottom. |
| Open **Revision diff**, pick **Buoy source** | The stock `Select` opens an anchored options list. Switch between `DiffView` and the highlighted `CodeBlock`; drag the divider to resize the `Split`. |
| Type or paste a note, then press `Enter` | `Ctrl+J` adds a line without submitting. An empty note shows a prompt; a submitted note clears the composer and produces a short-lived toast. The status shows its first line. |
| Hover over **F2 Commands**, or press `F2` | The tooltip does not take focus. The command palette searches local actions; `Esc` returns to the previous focus. |
| Press `F3`, then `r` within a second | Open the Handoff dialog. **Terminal check** opens a nested confirmation with **Cancel** focused. A click outside closes only the top dialog. |
| Confirm the terminal check | After the action commits, a worker calls `Program.ExecContext` with this executable and a fixed argument, without a shell. It prints one line, exits, and the app resumes with the draft focus restored. On failure the status gives a reason and you can retry from Handoff. |

`Ctrl+Q` quits. Without mouse support use Tab, the arrow keys, Enter, and Esc for the controls; resize the terminal to give the panes more room. Some terminals consume function keys; the on-screen **F2 Commands** button also opens the palette.

See [view.go](view.go) for the widgets and bindings, [replay.go](replay.go) for streaming, and [actions.go](actions.go) for the terminal round-trip. The Lua files provide the header, tooltip and status; `ui.slot("workspace", ...)` mounts the native workspace in the same tree.
