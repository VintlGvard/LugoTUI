# Examples

Run these from the repository root. Harbor Log, the reactive app, the offline AI chat and the worker accept `-check` in place of an interactive run. The standalone CLI uses `--check`.

| Example | Run | What it shows |
| --- | --- | --- |
| [Harbor Log](reference/README.md) | `go run ./examples/reference` or `go run ./examples/reference -hybrid` | Pure Go and embedded multi-file Lua frames with the same Go workspace. Try streamed Markdown, diff/code, a composer, mouse resize, stacked dialogs and a local terminal handoff. |
| [Offline AI Chat](ai_chat/README.md) | `go run ./examples/ai_chat` | Minimal offline chat UI with reactive `WithViewFunc`, simulated `MarkdownStream` chunking, `RichView`, fenced code highlighting, and a `SubmitOnEnter` multiline composer. |
| [Reactive app](reactive/) | `go run ./examples/reactive` or `go run ./examples/reactive -go` | A file-backed Lua scene with a Go slot, matching Go rendering, and a watched appearance module. |
| [Hybrid slot](hybrid_slot/) | `go run ./examples/hybrid_slot` | A native Go input and Lua status in the same view, with a named Go action. |
| [Lua workbench](workbench/app.lua) | `go run ./cmd/lugotui --app examples/workbench/app.lua` | A standalone retained Lua view with forms, palette and composer. It needs no host code. |
| [Worker](worker/README.md) | `go run ./examples/worker` | Lua dispatch to a Go worker with results, cancellation and errors. |

For a deterministic check of inputs, focus, clipping and timing, see the [Harbor Log Pilot tests](reference/main_test.go). For the smallest upgrade example that runs without a terminal, see [the migration guide](../docs/migrate-0.5.0.md).
