# Examples

Run these from the repository root. Harbor Log, the reactive app, the offline AI chat and the worker accept `-check` in place of an interactive run. The standalone CLI uses `--check`.

| Example | Run | What it shows |
| --- | --- | --- |
| [Orbit](#orbit) | `go run ./examples/orbit` | Swap a ringed planet for a live UTF-8 byte inspector while typing. |
| [Request trace](trace/) | `go run ./examples/trace` | Change a Lua chart around a focused Go input. Includes a [Pilot test](trace/main_test.go) for reload and rollback. |
| [Harbor Log](reference/README.md) | `go run ./examples/reference` or `go run ./examples/reference -hybrid` | Pure Go and embedded multi-file Lua frames with the same Go workspace. Try streamed Markdown, diff/code, a composer, mouse resize, stacked dialogs and a local terminal handoff. |
| [Offline AI Chat](ai_chat/README.md) | `go run ./examples/ai_chat` | Minimal offline chat UI with reactive `WithViewFunc`, simulated `MarkdownStream` chunking, `RichView`, fenced code highlighting, and a `SubmitOnEnter` multiline composer. |
| [Reactive app](reactive/) | `go run ./examples/reactive` or `go run ./examples/reactive -go` | A file-backed Lua scene with a Go slot, matching Go rendering, and a watched appearance module. |
| [Hybrid slot](hybrid_slot/) | `go run ./examples/hybrid_slot` | A native Go input and Lua status in the same view, with a named Go action. |
| [Lua workbench](workbench/app.lua) | `go run ./cmd/lugotui --app examples/workbench/app.lua` | A standalone retained Lua view with forms, palette and composer. It needs no host code. |
| [Worker](worker/README.md) | `go run ./examples/worker` | Lua dispatch to a Go worker with results, cancellation and errors. |

For a deterministic check of inputs, focus, clipping and timing, see the [Harbor Log Pilot tests](reference/main_test.go). For the smallest upgrade example that runs without a terminal, see [the migration guide](../docs/migrate-0.5.0.md).

## Orbit

Run `go run ./examples/orbit` from the repository root. Type `Aλ` into the flight log. In [relay.lua](orbit/relay.lua), replace `"planet"` with `"signal"` and save. The [Go canvas](orbit/scene/scene.go) reads the same draft and shows `41 CE BB`. Keep typing: the newest bytes appear on the right, with non-ASCII bytes in peach. Try `"missing"` to reject a reload. Restore `"planet"` and quit with Ctrl+C.

The [browser version](https://vintlgvard.github.io/LugoTUI/#orbit) runs the layout and the same drawing functions in Go/WASM. It accepts a limited view expression. Use the [native example](orbit/main.go) for full Lua.

## Request trace

Run `go run ./examples/trace` from a checkout. The samples are fictional and the note is in memory. Type a draft, then set `details = true` in [trace.lua](trace/trace.lua) and save. The sparkline becomes a bar chart. The Go input keeps its ID, binding, text and focus. To see rollback, temporarily insert `error("Bad layout")` on the first line. Keep typing, undo the edit, then quit with Ctrl+C.

`go test ./examples/trace` replays the edits on a temporary copy and compares three 42-column screens with the [text fixtures](trace/testdata/). It requests reload directly so the test doesn't depend on filesystem polling.
