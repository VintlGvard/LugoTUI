---
name: lugotui
description: Build, test, debug or migrate LugoTUI terminal apps in Pure Go or Go and Lua. Use for the LugoTUI DSL, require("ui"), slots, reactive rendering, composer, modal focus, key chords, rich views, tuitest.Pilot, DevTools, local JSON Lines IPC or the Linux Lua sandbox.
---

# LugoTUI v0.5.0

Check the consumer's module version before suggesting APIs. This guide describes v0.5.0; follow the pinned revision's source and `--help` on an older app. Lua `api_version` and IPC `protocol_version` remain `1`. See the [v0.4.1 migration guide](https://vintlgvard.github.io/LugoTUI/docs/migrate-0.5.0.html) for runnable old and new code.

## Choose the view model

| View model | Use | Change the view |
| --- | --- | --- |
| Retained Go | `lugotui.QuickView` or `WithView(root)` | Model bindings and `rt.Patch` / `rt.Replace`. |
| Reactive Go | `lugotui.QuickViewFunc` or `WithViewFunc(fn)` | Derive a new tree from model values. Do not patch or replace it. |
| Retained Lua | `WithAppFile`, `RunApp` or CLI `--app`; return `view` | A table or one-time factory, with bindings and `ui.patch` / `ui.replace` in actions. |
| Reactive Lua | Same host; return `render = function(state) ... end` **instead of** `view` | Write the model with `ui.set` in actions; render reads a detached draft snapshot. |
| Hybrid | `WithSlot("workspace", builder)` and `ui.slot("workspace", {...})` | Go and Lua share one tree and one runtime. The slot factory runs on mount, not every model change. |

Use a managed `Program` for terminal and lifecycle control. For headless Go embedding use `tui.Load`, `LoadView` or `LoadViewFunc`; the embedder owns input, drawing, task delivery and closing. Check [`tui`](https://pkg.go.dev/github.com/VintlGvard/LugoTUI@v0.5.0/tui) and the [root facade](https://pkg.go.dev/github.com/VintlGvard/LugoTUI@v0.5.0). For Lua, verify properties and constructors against the [schema](https://vintlgvard.github.io/LugoTUI/docs/component-schema.html), [LuaLS annotations](https://github.com/VintlGvard/LugoTUI/blob/v0.5.0/docs/lugotui.d.lua) and [Go/Lua parity](https://vintlgvard.github.io/LugoTUI/docs/go-lua-parity.html). The annotations are for the editor, not `require`.

## Use the existing widgets

- Give widgets stable explicit IDs when targeting them, testing focus or preserving state on resize and reload. Do not depend on the generated IDs of internal widget pieces.
- Use `Dialog` and `ConfirmDialog` for nested overlays; the top visible modal owns focus and the backdrop. Use a close action to update model-driven visibility. The confirmation guard needs a paint and elapsed time before activation. Use `Select` for an anchored choice and `Tooltip` for a passive hint; do not hand-roll draw or mouse hit regions for these.
- For a composer choose `Textarea(...).SubmitOnEnter(true)` / `submit_on_enter = true`. `Ctrl+J` adds a hard newline if the terminal cannot report modified Enter. Keep ordinary typing and terminal paste usable; add app shortcuts deliberately. `AppReservedKeys()` lets Ctrl+C reach the editor; the default managed runner reserves it for quit. A command palette does not install a global shortcut by itself.
- Use `RichView` (Lua `ui.viewport{document=...}`), `MarkdownStream`, `CodeBlock` and `DiffView` for rich content. Start with `VirtualList` for a large passive list; its bounded row cache can rebuild on resize or eviction. Go `Canvas` extensions are optional interfaces, not new required methods.

[Harbor Log](https://vintlgvard.github.io/LugoTUI/examples/reference/README.html) combines these widgets, key chords and a terminal handoff. The [widget guide](https://vintlgvard.github.io/LugoTUI/docs/widgets.html) describes overlay priority, focus restoration, close reasons and scroll. Use [terminal fallbacks](https://vintlgvard.github.io/LugoTUI/docs/terminal.html) for keyboards without modified Enter, monochrome and mouse/clipboard limits.

## Keep work on the right side of a commit

1. Use `Runtime` only on its owner goroutine, even for reads. Do not keep it or Lua VM values in goroutines. Pass detached inputs to worker functions. Outside the owner, submit through `Program`; inside callbacks, use the current `Runtime` or `Post*`, never a blocking `Program` call. Views, slot builders and paint callbacks must be read-only.
2. Actions already stage framework-owned state. Use `rt.Batch` for groups of owner writes outside an action. Focus/scroll intents validate against the final tree. Failed actions suppress staged host events, effects and clipboard writes, but cannot undo Go closure changes or external I/O. Use `StageEffect` for work that must start after commit; `StartTask` launches immediately. A Lua `watch` callback runs in its own post-commit transaction, so a watcher failure does not undo the original change.
3. Keep interactive `Exec` / `Suspend`, system clipboard and files in trusted Go. Queue handoff from an owner callback or call `Program.ExecContext` from a worker, as Harbor Log does. Give Lua only the capabilities it needs; `ui.clipboard_get` can read the configured adapter in actions and `ui.clipboard_set` stages a write. Default OSC 52 reads the last local write, not the system clipboard.
4. In a reactive view, memoize an expensive subtree only if its inputs are stable. Change the `Memo` / `ui.memo` key when captured values change; configure the node inside the builder and mount it once. Keys are not widget IDs. Only mounted entries from the last successful render survive; reload starts with an empty memo cache. Retained Lua's `ui.memo` does not cache.

For file-backed Lua use `WithLuaRoot` or `--lua-root` to allow confined imports, `WithLuaFS` for a trusted Go filesystem. Load new imports during initialization; hot reload watches the dependency graph and preserves the last valid app. Without that explicit filesystem, only `require("ui")` is supported. The in-process VM is not a security boundary. Use the stock static CLI with [Linux `--sandbox`](https://vintlgvard.github.io/LugoTUI/docs/sandbox.html) for untrusted scripts, without a socket, DevTools, module filesystem or Go hooks.

## Verify before claiming success

```sh
lugotui --app app.lua --check
lugotui --app app.lua --snapshot
```

`--check` loads, lays out and paints one headless frame. `--snapshot` prints semantic JSON, not the terminal content. Use these commands for standalone trusted Lua only. For a Go host, run the consumer's Go tests. Only in a LugoTUI checkout, try `go run ./examples/reference -hybrid -check` and `go test ./examples/reference`.

For interactive tests, drive `tuitest.Pilot` with keyboard, paste, clicks, resize and `Advance`; assert text, focus, bounds and clipping. Use `WithProgramFactory` to run the same options as the app alongside the harness options. Synchronize worker completion separately from the virtual clock. A green headless test or cross-build does not replace a native terminal handoff/restore test. Review the [architecture and test contracts](https://vintlgvard.github.io/LugoTUI/docs/architecture.html#deterministic-tests).

When editing component metadata or Lua bindings, regenerate the catalog/JSON Schema and LuaLS from [the documented commands](https://vintlgvard.github.io/LugoTUI/docs/widgets.html#component-schema-and-generated-references), then run the drift and parity tests. Do not hand-edit generated files. When authoring Lua, [configure LuaLS](https://vintlgvard.github.io/LugoTUI/docs/lua-apps.html#lua-language-server) and run a runtime check too.

## Inspect a running app safely

- For visual geometry and focus, start with `--dev-tools` or `WithDevTools()`, then F12. Use `--dev-tools-key` if needed. It is local and does not enable the socket. Model values are not shown by default; do not opt secrets into the model allowlist or use them as node IDs.
- For agent automation, use a private local `--socket` / `WithSocket(path)` endpoint and the [v1 wire contract](https://vintlgvard.github.io/LugoTUI/docs/socket-protocol.html). Send one JSON object per line. Socket clients are trusted: `message` can invoke app actions, `apply` can mutate retained trees, and `events` drains the only queue (if Go `OnEvent` does not consume it). Do not forward the socket over a network.

```jsonl
{"method":"snapshot"}
{"method":"message","action":"record","payload":{"text":"local example"}}
{"method":"inspect_metrics"}
```

Use `snapshot.result.Revision` in `packet.revision` for `apply`, and check `LayoutValid` before using `Bounds`. Reactive views reject `apply`; register an action that updates the model instead. Use the `payload` field for `message`, not `event`. `inspect_metrics` needs explicit `--debug-ipc` or `WithIPCDebug(true)` and a live socket; without it expect `unknown_command`. It returns frame timings and bounded event categories, not payloads, text, geometry, or the model. No debug write method exists. See [DevTools and diagnostics](https://vintlgvard.github.io/LugoTUI/docs/dev-tools.html) for redaction limits and check error `code` rather than matching the prose.
