# Migrate from v0.4.1 to v0.5.0

Retained Go trees and Lua `view` applications still work. Lua `api_version = 1` and IPC `protocol_version: 1` do not change. There is no need to switch an existing app to reactive rendering just to upgrade.

Before updating a dependency pin, check for positional literals of public structs such as `tui.Options` and `tui.Theme`: new fields require keyed literals or the corresponding `With…` options. Existing `Canvas` implementations do not need new methods. Cursor, grapheme and blending extensions are separate optional interfaces. Keep explicit IDs and widget types stable where focus, editor state or scroll should survive.

## Go: retained tree on v0.4.1

Save each Go example as `main.go` in a Go module using the version under test and run `go run .`. The retained program below validates a view and dispatches its named action. It prints `Recorded` on both versions.

```go
package main

import (
	"fmt"
	"log"

	"github.com/VintlGvard/LugoTUI/tui"
)

func main() {
	rt, err := tui.LoadView(tui.Column(
		tui.Text("Ready").SetID("status"),
		tui.Button("Record", "record").SetID("record"),
	), tui.WithAction("record", func(rt *tui.Runtime, _ any) error {
		return rt.Patch("status", map[string]any{"text": "Recorded"})
	}))
	if err != nil {
		log.Fatal(err)
	}
	defer rt.Close()
	if err := rt.Action("record", nil); err != nil {
		log.Fatal(err)
	}
	fmt.Println(rt.Node("status").Props["text"])
}
```

## Go: optional reactive view on v0.5.0

Move changing content to the model and derive the view from it. `LoadViewFunc` is the headless equivalent of `WithViewFunc`; do not leave imperative `Patch`, `Replace` or IPC `apply` calls on that path. The same action still prints `Recorded`.

```go
package main

import (
	"fmt"
	"log"

	"github.com/VintlGvard/LugoTUI/tui"
)

func main() {
	rt, err := tui.LoadViewFunc(func(rt *tui.Runtime) *tui.Node {
		return tui.Column(
			tui.Text(rt.String("status", "Ready")).SetID("status"),
			tui.Button("Record", "record").SetID("record"),
		)
	}, tui.WithAction("record", func(rt *tui.Runtime, _ any) error {
		return rt.Set("status", "Recorded")
	}))
	if err != nil {
		log.Fatal(err)
	}
	defer rt.Close()
	if err := rt.Action("record", nil); err != nil {
		log.Fatal(err)
	}
	fmt.Println(rt.Node("status").Props["text"])
}
```

Actions already commit as a unit. Use `rt.Batch(func() error { … })` on the owner for related writes made outside an action. Keep I/O out of views and stage work that must start after commit. See [ownership and transactions](architecture.md#ownership-and-transactions) and [Memo](widgets.md#memoizing-a-subtree-in-a-go-viewfunc).

## Lua: retained `view` on v0.4.1

Save this as `app.lua`. `lugotui --app app.lua --check` validates the initial tree on either version. In an interactive run, Enter on **Record** changes the status to `Recorded` without rebuilding the tree.

```lua
local ui = require("ui")

return {
    api_version = 1,
    view = ui.column {
        ui.button {id = "record", text = "Record", on_click = "record"},
        ui.text {id = "status", text = "Ready"},
    },
    actions = {
        record = function() ui.patch("status", {text = "Recorded"}) end,
    },
}
```

## Lua: optional `render(state)` on v0.5.0

Replace `view` with `render`, not both. Use `ui.set` to update the model; writing to the `state` table only changes the detached copy. The action name and IDs stay the same. The initial check and **Record** work as before.

```lua
local ui = require("ui")

return {
    api_version = 1,
    render = function(state)
        local status = type(state.status) == "string" and state.status or "Ready"
        return ui.column {
            ui.button {id = "record", text = "Record", on_click = "record"},
            ui.text {id = "status", text = status},
        }
    end,
    actions = {
        record = function() ui.set("status", "Recorded") end,
    },
}
```

See [Lua modules, watch callbacks and reload](lua-apps.md) for the restrictions on render-time imports, writes and host effects. Keeping the old `view` is the right choice if your client needs to update the tree through IPC `apply`.

## Incremental adoption

| If you need… | Start with… |
| --- | --- |
| Dialogs, confirmation and anchored choices | Use `Dialog` / `ConfirmDialog` and `Select`; use close callbacks to update visibility in reactive views instead of manually moving focus. |
| A multiline composer | Opt in to `SubmitOnEnter(true)` / `submit_on_enter = true`. `Ctrl+J` inserts a newline even when modified Enter does not reach the app. |
| A local child or system clipboard | Use the [managed runner](architecture.md#3-managed-runner-integration) and [clipboard policy](terminal.md#clipboard). Keep process and clipboard capabilities in the trusted Go host. |
| Streamed text, code or diff views | Use the existing viewport state with a `StyledDocument` / `RichView`, `MarkdownStream`, `CodeBlock` or `DiffView`. [Harbor Log](../examples/reference/README.md) exercises these in one app. |
| Native widgets in Lua | Pair `WithSlot` and `ui.slot` in a [trusted Go host](hybrid-slots.md). Add file imports explicitly with `WithLuaRoot` or `WithLuaFS`. |

## Goluam refactoring handoff (verified v0.5.0 APIs)

Compatibility of Goluam (`a076672`) against LugoTUI v0.5.0 is verified without modifying Goluam sources. When refactoring Goluam in its own cycle, use the verified LugoTUI v0.5.0 APIs below by subsystem:

- **Clipboard and terminal lifecycle**: `NewSystemClipboard` / `NewSystemClipboardWithOptions`, `NewCompositeClipboard` with `WithClipboard`, `Program.ExecContext` / `Runtime.ExecContext`, `Program.SuspendContext` / `Runtime.SuspendContext`, `Program.SetMouse` / `Runtime.SetMouse`, `Program.SetTitle` / `Runtime.SetTitle`, and `WithReservedKeys(AppReservedKeys())` when Ctrl+C must reach focused editors or stop-turn handlers instead of quitting immediately.
- **Modals, focus scopes, fuzzy selection, and layout**: `Dialog` / `ConfirmDialog` / `Modal` with `OnClose`, `CloseOnBackdrop`, `OnBackdropClick`, `Backdrop`, `Layer`, `ZIndex`, `AnchorTo` / `AnchorSpec`, `Select`, `CommandPalette` backed by `KeyBinding`, `RichList` / `List` with `ListItem`, `Filterable`, and `AlwaysFilter`, plus `Grid`, `Wrap`, `Split`, `Tabs`, `Runtime.Memo`, and `Runtime.Batch`.
- **Composer and autocomplete**: `Textarea` / `Input` with `WordWrap`, `WrapMode`, `SubmitOnEnter`, `AutoHeight`, `MinHeight`, `MaxHeight`, `CursorStyle`, and `EditorSpans` (`EditorSpan` with `Atomic` and `Tag` for non-business-logic token ranges).
- **Rich content and scrolling**: `StyledDocument`, `ParseANSI`, `RichView`, `MarkdownStream`, `CodeBlock`, `DiffView`, `SyntaxHighlighter`, `VirtualList`, `StickyBottom`, and `ShowScrollbar`.

Keep Goluam domain components and already-fixed infrastructure in Goluam:
- **`dirtyTracker`** was already fixed in Goluam Phase 0 and must **not** be listed for removal.
- **`timelineViewport`** remains recommended for Goluam's chat timeline in this cycle: in matched 10,000-entry (`120×36`) benchmarks, `timelineViewport` was faster on per-token `streaming_append` (~296 µs / 46.8 KB vs ~464 µs / 145.2 KB) and in-place `scroll_step` (~221 µs vs ~533 µs) due to direct `streamText` tail measurement and domain tool grouping, whereas LugoTUI `VirtualList` was faster on `warm_tail` (~124 µs / 368 B vs ~220 µs / 19.0 KB), ~9.9× faster on `resize_toggle` (~0.96 ms / 1.14 MB vs ~9.51 ms / 6.23 MB), and ~3× lower in steady heap (~2.43 MiB vs ~7.31 MiB). Adopt `VirtualList` selectively where resize speed or generic virtualized lists dominate rather than rewriting `timelineViewport` unnecessarily.
- **Domain logic stays in Goluam**: `ToolCardRegistry`, `redact.Scrubber`, `draftManager`, `daemon`/RPC, `/connect` and provider/model catalog flows, `TimeMachine`, `TraceInspector`, `Handoff`, `@file` resolution, and slash command business logic.
