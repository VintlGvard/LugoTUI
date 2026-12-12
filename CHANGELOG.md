# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.5.0] - 2026-12-12

Lua `api_version` and IPC `protocol_version` stay at `1`. Keep existing retained apps, or adopt reactive rendering incrementally. Use keyed literals for public structs with new fields. See the [v0.4.1 → v0.5.0 guide](docs/migrate-0.5.0.md).

### Added
- Add flex wrapping, grid, responsive sizing, portals and anchored overlays. Modal stacks restore focus and expose close reasons, backdrop gestures and activation guards.
- Add a multiline composer, grapheme-aligned editor spans, virtual lists, richer collections, choice controls, draggable splits, tabs, forms, dialogs, toast stacks, tooltips and a command palette.
- Render styled documents, safe ANSI text, CommonMark/GFM streams, code blocks and unified diffs in viewports.
- Add key chords, mouse and window focus events, optional system clipboard adapters and terminal handoff with `Exec` and `Suspend`. Extend custom painting via optional Canvas interfaces without changing `Canvas`.
- Add `Runtime.Batch`, reactive subtree `Memo`, Lua `render(state)` and post-commit watchers, Go slots, declarative Lua appearance and opt-in confined Lua modules.
- Add the deterministic `tuitest.Pilot`, Harbor Log in Pure Go and hybrid modes, and generated JSON Schema and LuaLS references alongside the component catalog.
- Add opt-in local DevTools and separate read-only `inspect_metrics` on trusted local IPC sockets. Neither is enabled by default.

### Changed
- Reuse the active focus traversal during reconciliation and eliminate per-cell allocations in direct ASCII canvas prints.
- File-backed Lua reload tracks imported modules, validates a candidate before swapping, and keeps the last valid app on failure.
- Retained sparse edits can validate path-copied branches using indexed bound widgets and overlay presence; layout and viewport projections reuse bounded caches, and model `Set`/`Update` snapshots avoid eager widget-state deep clones when no drag capture is active. See the [checkpoint benchmarks](docs/benchmarks.md) for measured workloads and open budgets.
- Documented the Goluam v0.5.0 refactoring handoff and `timelineViewport` vs `VirtualList` comparison in [the migration guide](docs/migrate-0.5.0.md#goluam-refactoring-handoff-verified-v050-apis).
- Documented the tested Windows ConPTY `hInput` non-BMP Unicode input limitation in [the terminal guide](docs/terminal.md).

### Fixed
- Reset editor values and undo history when a reused widget ID changes binding, preventing masked input from appearing in another field.
- Roll back the outer transaction even when the caller recovers a nested `Batch` panic.
- Reject synchronous `Exec` and `Suspend` on the owner goroutine during initial view construction and teardown.
- Stop reading oversized system clipboard output without waiting for a blocked producer to time out.
- Preserve UTF-8 input and avoid an extra trailing newline in the PowerShell clipboard adapter.
- Report schema validation paths and Lua callsites when known without echoing unknown property spellings or values. Keep masked editor values out of selection copies and error diagnostics.
- Discard stale asynchronous clipboard results on a focus, modal or runtime change. Restore input and terminal modes after a child exits, including error paths.
- Use the script load budget for initial reactive `render(state)` evaluation during `Load` and `Reload`, keeping the 50 ms runtime render budget for interactive updates, and enforce LF line endings for generated schema and LuaLS artifacts across platforms.

## [0.4.1] - 2026-12-03

### Fixed
- Restore Lua dispatch tables and function environments after failed actions, retaining table identity. Lua clipboard writes are now published after commit rather than during evaluation.
- Execute nested `StageEffect` sequences in order and detach staged descriptors from caller-owned slices. Editor `on_change` commands report the widget as their origin.
- Preserve runtime settings on failed Go actions and managed reload. Recover panics from the initial managed view and headless rendering when recovery is enabled.
- Leave focus unchanged on rejected IPC `apply` requests and prevent reentrant requests from consuming staged events or discarding staged patches.
- Restore binary search for visible textarea rows and avoid constructing input callbacks on the draw path.
- Use the internal widget definitions for Text/Button rendering and measurement, Button activation and editor defaults. Generate the canonical component catalog and check it in CI.
- Preserve unnamed Lua node identity on patch-only commits, without rerunning whole-tree ID assignment.
- Start the interactive Linux sandbox screen on inherited terminal I/O without opening `/dev/tty` or dropping sandbox isolation.
- Fix a Windows named-pipe panic under the race detector. Release a worker's running slot before publishing its completion.

## [0.4.0] - 2026-12-02

### Added
- **Unified Component Schema, Default Registry & Scoped Identity (`ARCH-009`)**: Added declarative `ComponentSchema` table (`LookupComponentSchema`, `ComponentSchemas`, `KnownComponentTypes`) covering all 23 canonical widget types in `internal/core`, `DefaultRegistry()` / `(*Registry).Types()` in `internal/widgets`, `WidgetConstructors()` in `internal/script/lua`, and `core.ScopeNode` / `(*widgets.Node).Scope` / `widgets.ScopedID` to preserve widget state across tree reorders and reloads.
- **Unified Command Guard & Commit-Before-Effect Pipeline (`ARCH-010`)**: Added `Command`, `CommandGuard`, `Origin*` constants (`OriginProgram`, `OriginKeymap`, `OriginHelp`, `OriginWidget`, `OriginIPC`, `OriginTask`, `OriginHost`), `Effect` (`StageEffect`, sequential `Sequence`, `Delay`), and `WithCommandGuard` in `internal/core`, `internal/runtime`, `tui`, and `lugotui`, ensuring effects execute strictly after successful `Commit` and discard on rollback.
- **Theme Tokens, Capability Profile & Terminal Session Ledger (`ARCH-011`)**: Extended `Theme` with `AccentForeground`, `MutedForeground`, `BorderForeground`, and `ErrorForeground`; added `ResolveThemeTokens`, `CapabilityProfile` (`UnknownCapabilities`, `DefaultCapabilities`, `DetectCapabilities`), and idempotent `SessionLedger` in `internal/terminal`, integrated with `internal/runner`.
- **Separated Clocks, Redacted Replay, Fault Injection & Fuzz Suite (`ARCH-012`, `ARCH-014`)**: Exposed `state.Clocks` (`ModelRev`, `StructureRev`, `Generation`) via `(r *Runtime) Clocks()` while preserving v1 `Revision` semantics; added deterministic replay with redacted traces, fault-injection tests, Unicode golden oracle tests, headless neutral-contract tests, modular tests (`internal/input`, `internal/layout`, `internal/render`, `internal/script/lua`), and Go fuzz targets across protocol JSON decoding, Lua plain conversion, and runtime rollback.

### Changed
- **Modular Package Architecture (`ARCH-001`–`ARCH-008`, `ARCH-013`)**: Replaced `internal/engine` with strict layered internal packages (`core`, `state`, `terminal`, `protocol`, `transport`, `scheduler`, `widgets/{primitives,collections,editors}`, `layout`, `render`, `input`, `script/lua`, `runtime`, `runner`), split `tui/` into cohesive files (`runtime.go`, `program.go`, `builder.go`, `options.go`, `types.go`), and enforced acyclic package import boundaries via `TestArchitectureDependencies`.

## [0.3.3] - 2026-12-02

### Fixed
- **Pre-Clone Tree Shape & Atomic Transactions**: Validated tree node/depth limits via `core.CheckTreeShape` before cloning in `Commit` and `ValidateTree`; rolled back `WidgetState` (preserving editor cursor/selection and bound editor synchronization across `Set`, `Update`, `Action`, and non-`on_change` edits), deferred `notifyState` notifications until transaction commit, validated aggregate model limits before `on_change` commits, cloned collection item payloads before dispatching Go actions, and iteratively snapshotted deep Lua tables, non-string table keys, and nested upvalues in `Action` (bounded by `maxLuaSnapshotEntries`).
- **Action Registry, Reload & Event Queue Bounds**: Scoped removed inline action cleanup without colliding on shared prefixes (`SetInlineAction`), bounded `Action` / `Emit` / `EnqueueEvent` host event queues to `maxHostEvents` (256), returned an independent candidate runtime wrapper on Go `Reload` / `reloadGoRuntime`, and routed `Runtime.On` handlers to the active reloaded wrapper.
- **Render, Layout & Snapshot Consistency**: Invalidated `layoutValid` on tree/state mutations until re-laid out, inherited ancestor `hidden` visibility in `Runtime.Snapshot()`, preserved `InvalidateScreen` full-redraw tracking across `cellBuffer.begin`, synchronized cached layout text and draw/snapshot geometry on `Runtime.Layout`, restricted collection mouse clicks to rendered page rows, skipped hidden subtrees during unfocused keymap fallback, and normalized CRLF line breaks in `paintViewport`.
- **IPC, Runner Watcher & Sandbox Contracts**: Rejected imperative `ApplyJSON` operations in reactive `ViewFunc` mode, anchored hot-reload `fileStamp` tracking to the initial loaded file even on identical-timestamp modifications, and rejected non-nil `Program` control channels in `Sandbox` before launch.
- **Documentation Accuracy**: Clarified 60-node bundled demo vs. 300-node synthetic benchmark attributions in `README.md` and `docs/benchmarks.md`, documented `Commit` cloning, 1 MiB Lua source limits, and `internal/core` / `internal/text` layout in `docs/architecture.md`.

## [0.3.2] - 2026-12-01

### Added
- **`Node.OnPaste`**: Added `(*Node).OnPaste(func(text string) bool)` on `core.Node` (exposed on `lugotui.Node` / `tui.Node`) so `Custom` and other focusable widgets can intercept bracketed paste in `Runtime.Paste` and `WithPaste(true)`.

## [0.3.1] - 2026-12-01

### Added
- **`Program.RequestRender()`**: Added non-blocking `RequestRender()` method on `tui.Program` (backed by `ControlRender` in `internal/runner`) to schedule coalesced redraws from background goroutines.
- **`Rect.Width()` & `Rect.Height()`**: Added `Width()` and `Height()` helper methods on `core.Rect` (`lugotui.Rect` / `tui.Rect`) alongside existing `W` and `H` fields for consistency with `Canvas`.

### Fixed
- **Deterministic `sendControl` Stop Check**: Added an upfront non-blocking `<-p.done` check in `Program.sendControl` so calls after `Program.Run()` exits deterministically return `"program stopped"` without enqueuing into `p.control`.

## [0.3.0] - 2026-11-30

### Added
- **Context & Async `Program` Control**: Added `SendContext`, `SetContext`, `PatchContext`, `ReloadContext`, and non-blocking `Post`, `PostSet`, `PostPatch`, `PostReload` methods on `tui.Program`.
- **Extended IPC Snapshot Metadata**: Added `LayoutValid` and per-node `Visible`, `Enabled`, and `Focusable` fields to `Runtime.Snapshot()`.
- **IPC Connection Busy Response**: Returned structured `{"ok":false,"code":"busy"}` to excess connections when all 4 IPC slots are occupied.

### Changed
- **Single-Use `Program.Run` & Strict View Source Validation**: Rejected repeated or concurrent `Program.Run()` calls, rejected conflicting view sources (`ViewFunc`, `View`, `Source`, `AppFile`) in `runner.RunOptions`, and rejected imperative `Patch`/`Replace` in reactive `ViewFunc` mode.
- **IPC `message` & `OnEvent` Ordering**: Dispatched host events produced by IPC `message` requests synchronously before sending the reply, returning the final `revision` or `OnEvent` error.
- **Collection & Viewport Caching**: Cached `collectionItems` (keyed by revision, node, query, `ExpandedVer`, and `show_hidden`) and `viewportLines` (keyed by text, width, and wrap), and made `scrollDigest` deterministic over tree order.
- **Background Worker Accounting**: Tracked still-running background worker goroutines against the 32-task limit even after named task cancellation/replacement.

### Fixed
- **Action Rollback & Observer Isolation**: Snapshotted `Events` (including `host.dispatch(..., true)` payloads) on `Action` rollback, rejected nested `Action` calls, detached `StateObserver` values with `cloneValue` and `reflect.DeepEqual`, and synchronized bound editor state on failed `ViewFunc`/`ValidateModel` changes.
- **Layout, Text & Input Edge-Cases**: Recomputed `ScrollExtent` from final placed child bounds (including `min_height` and `margin`), preserved `"\r\n"` line breaks in `viewportLines`, preserved `OSC52Clipboard` cache on write errors, kept `InputFilter` from breaking `EventPaste` framing, scoped mouse drag to the active modal, and reset hot-reload watcher metadata when a watched file is missing.
- **Runner Batching & IPC Idle Deadline**: Capped `ControlMsg` drain loops to 32 items per cycle and enforced a 30-second idle read deadline on persistent IPC connections.

### Security
- **Windows Named Pipe ACL & Shutdown**: Enforced an owner-only current-user SDDL DACL and `PIPE_REJECT_REMOTE_CLIENTS` in `CreateNamedPipe`, and synchronized `winPipeListener.Close` with active `Accept` calls via `sync.WaitGroup`.
- **Sandbox Clipboard Isolation**: Disabled `stderr` OSC52 clipboard emission when running inside the Linux `bubblewrap` sandbox (`LUGOTUI_SANDBOXED=1`).

## [0.2.4] - 2026-11-26

### Added
- **Windows Named Pipe IPC**: Added `\\.\pipe\...` Named Pipe support via `golang.org/x/sys/windows` overlapped I/O in `internal/engine/transport_windows.go` alongside Unix domain sockets on `!windows` (`internal/engine/transport_unix.go`).

### Changed
- **Streaming Control Coalescing**: Drained queued `ControlMsg` batches and coalesced high-frequency `ControlSet` and `ControlPatch` redraws to the configured `FPS` frame interval (`16 ms` default) in `internal/runner/run.go`.

## [0.2.3] - 2026-11-19

### Added
- **Theme Presets & Root Facade Parity**: Re-exported `TokyoNightTheme`, `CatppuccinTheme`, `DraculaTheme`, and `NordTheme` in `tui` and `lugotui`, alongside `ReservedKeys`, `NodeJSON`, `ProtocolError`, `ErrorCode`, `Demo`, and `Code*` constants in root package `lugotui`.
- **Screen Cache Invalidation**: Added `Runtime.InvalidateScreen()` to force a clean redraw after terminal mode switches (`__alt_screen`) and resize signals.
- **Extended Inline Action Signatures & Shortcut Modifiers**: Supported `func()`, `func(any) error`, `func(string)`, and `func(string) error` in `SetInlineAction` with upfront validation, plus `Alt+<rune>` and `Alt+Shift+<rune>` in `keyMatches`.

### Fixed
- **Core Cloning, IDs & Tree Validation**: Deep-cloned `[]int`, `[]float64`, `float32`, and `Node.Props` in `CloneValue`/`CloneNode` (resetting `LinesCache`), bounded auto-generated IDs in `AutoAssignIDs` to `MaxIDBytes` (128 bytes), required `ID` on interactive/stateful widgets even when `disabled` or `hidden`, and validated builder properties (`backdrop`, `current_dir`, `path`, `close_on_esc`, `multi_select`, `show_icons`, `item_height`, `selected`, `[]float64` sides).
- **Layout, Border & Wide-Cell Rendering**: Unified border/padding insets (`nodeInsets`) and directional `margin` sides across `intrinsic`, `place`, `measuredHeight`, and `contentRect`, improved `row` height estimation, rendered partial borders (`NodeBorderSides`), tracked wide CJK/emoji continuation cells in `cellBuffer`, rendered custom `cursor_char` on focused editors, and formatted non-filterable `list` items cleanly.
- **Transactional Rollback, Pure-Go Reload & Lifecycle**: Completed rollback of `Root`, `Nodes`, `State`, `Revision`, `layoutValid`, screen modes, and `GoActions` in `Action` (including full Lua metatable/key upvalue snapshots), enforced modal focus-trapping and `close_on_esc` in `Commit`/`Key`, handled `nil`/missing keys and errors cleanly in `syncBoundWidgets`/`Toggle`/`ui.set`, supported Pure-Go `Reload("")`, serialized empty `--socket` `events` as `[]`, checked trailing newlines in `frameReader.Read`, fixed `__alt_screen` dispatch without `OnEvent`, held `OSC52Clipboard` lock across writes, and pre-validated named/debounced background tasks before cancelling prior runs.
- **Editors, Collections, Scroll & Primitives**: Added `KeyEnd` and `ScrollExtent` clamping to `scroll`, validated model mutations and notified state observers on editor changes, used `textWidth` in `Table` column widths, fixed `filepicker` `".."` visibility and `Backspace` navigation, guarded `mouseCollection` against drag re-activation and out-of-bounds `list` clicks, clamped `table` horizontal scroll, implemented `tree` `open_char`/`close_char`/`branch_indent`, fixed `viewport` soft-wrap logical line numbers and horizontal scroll clipping, synchronized `timer`/`stopwatch` pause props across ticks with rollback on `on_timeout` error, invalidated `help` layout on `?`, and fixed `README.md`, `docs/sandbox.md`, `docs/widgets.md`, `demo.lua`, and `skills/lugotui/SKILL.md`.

### Security
- **Input & Resource DoS Hardening**: Enforced `core.EstimateBytes` size checks and typed field validation (`validateCollection`), validated `progress.percent_format` placeholders, bounded `compiledRegexCache` to 256 entries, rejected host/non-serializable options in `runner.Sandbox`, and propagated `elf.Open` errors in `isDynamicallyLinkedELF`.

## [0.2.2] - 2026-11-14

### Changed
- **Modular Text & Core Packages**: Extracted Unicode/grapheme text processing into `internal/text` (`TextWidth`, `Graphemes`, `Truncate`, `Lines`, `LimitedLines`, `WrapLines`) and core geometry, themes, borders, value limits, directional sides, and tree utilities into `internal/core`.
- **Hot-Path Allocation Reductions**: Eliminated intermediate buffer allocations and quadratic string concatenation in text wrapping (`WrapLines`), added zero-allocation generic slice handling in `PropSides`, and added early-exit byte-limit checks in `ValidateModel`, reducing `BenchmarkLayout` heap allocations from 154 to 39 allocs/op.

### Fixed
- **Wrapped Span Offsets & Atomic Cursor**: Bound rich-text `spans` rendering to exact source byte ranges (`[StartByte, EndByte)`), positioned the hardware cursor atomically before `screen.Show()`, and skipped `Show()` when both frame cells and cursor state are unchanged.
- **Pure Layout & Scroll Clamping**: Removed tree mutations during `Draw` by computing `ScrollExtent` inside `Layout` (`place`) and separating `applyScroll` clamping; added `label` fallback in text resolution for buttons and widgets.
- **Full Lua Transaction Upvalue Rollback**: Snapshotted and restored closure upvalues (including nested/cyclic tables) alongside `_G` globals when an action or commit fails.
- **Editor Key Capture & Overlay Wheel Isolation**: Routed active `input`, `textarea`, and collection filter typing ahead of global/scope `keymap` and `help` bindings while preserving non-editor shortcuts and widget hooks, and scoped mouse wheel scroll targets to active `z_index` subtrees so sibling overlays block wheel pass-through.
- **GoActions With Middlewares**: Preserved `Options.Actions` (`GoActions`) in `toRunnerOptions` when `WithMiddleware` is also configured.

## [0.2.1] - 2026-11-13

### Changed
- **Minimum Go Version**: Lowered module requirement in `go.mod` from Go `1.26.0` to `1.24.0` (aligning `golang.org/x/sys`, `golang.org/x/term`, and `golang.org/x/text` with `tcell/v2@v2.13.10`) and updated `docs/install.md`.
- **Documentation & CI Clarity**: Streamlined `README.md` with restored demo GIF and aligned `make cover` / CI descriptions with the race-enabled coverage report.

### Fixed
- **Option Map Isolation & Chaining**: Captured an isolated handler snapshot in `WithHandlers` so caller map mutations do not affect `OnEvent` dispatch, and chained `WithOnEvent` with prior event handlers regardless of option order.

### Added
- **Root Facade Test Coverage**: Added unit tests for `lugotui.Map`, `lugotui.NewOSC52Clipboard`, and `lugotui.NewScreenRenderer` in `lugotui_test.go`.

## [0.2.0] - 2026-11-11

### Added
- **Pure-Go View Builder DSL**: Fluent, type-safe constructors for all 22 widgets (`Column`, `Row`, `Box`, `Panel`, `Text`, `Textf`, `Button`, `Input`, `Textarea`, `List`, `Table`, `Tree`, `Viewport`, `Filepicker`, `Spinner`, `Progress`, `Paginator`, `Timer`, `Stopwatch`, `Help`, `Cursor`, `Custom`, `Modal`) enabling 100% Go applications without writing Lua.
- **Zero-Boilerplate Inline Action Closures**: Directly attach logic via `.OnClickDo`, `.OnClickErr`, `.OnChangeText`, `.OnSubmitText`, `.OnSelectItem`, `.KeyDo`, and `.KeyErr` without registering string action names.
- **Hierarchical Key Event Bubbling**: Hotkey shortcuts bubble up the container hierarchy from focused children through parent containers (`Column`, `Row`, `Box`, `Panel`, `Overlay`) to modal/root scope.
- **Typed State & Lifecycle Helpers**: Added `rt.String()`, `rt.Int()`, `rt.Float()`, `rt.Bool()`, `rt.AddInt()`, `rt.ToggleBool()`, `rt.Update()`, `rt.Quit()`, and sentinel `ErrQuit`.
- **Custom Canvas Widget**: Added `Custom(func(c Canvas))` and `.OnPaint()` allowing arbitrary terminal drawing with local coordinates (`SetCell`, `Print`, `Printf`, `Fill`, `LineH`, `LineV`, `IsFocused`).
- **Customizable Border Shapes & Glyphs**: Supported `"rounded"`, `"double"`, `"thick"`, `"ascii"`, `"single"`, and custom 8-rune `BorderGlyphs` alongside `BorderFG`, `BorderBG`, and `TitleFG`.
- **Button Styling & Affixes**: Added `.Plain()`, `.Chevrons()`, `.Parens()`, `.Filled()`, `.Prefix()`, and `.Suffix()`.
- **Collection Cursor & Selection Styling**: Added `.CursorPrefix()`, `.SelectedFG()`, `.SelectedBG()`, and `.SelectedBold()`.
- **Low-Level Key Interception**: Added `.OnRawKey(func(e *tcell.EventKey) bool)` for direct keyboard event consumption.
- **Root Package Facade**: Mirrored the entire API under `github.com/VintlGvard/LugoTUI` (`lugotui.go`).

### Changed
- **Double-Buffered `cellBuffer` Diff Renderer**: Replaced direct tcell screen writing with an in-memory diff matrix, reducing heap allocations from 26,563 down to 18 allocs/op and render latency to 297 µs.
- **Architecture Decomposition**: Split god-files into modular subsystems (`builder.go`, `hooks.go`, `primitives.go`, `primitive_tick.go`, `sandbox_linux.go`, `sandbox_other.go`, `signals_unix.go`, `signals_windows.go`).

### Fixed
- Fixed `cloneNode(nil)` nil-pointer dereference in `Runtime.Replace`.
- Replaced panic on unexpected internal data type in TUI facade with safe nil return.
- Fixed `Modal` type alignment to engine `panel` component.

## [0.1.6] - 2026-11-10

### Changed
- Reduced per-frame heap allocations by 37% (`42,319` to `26,563` allocs/op) and frame render latency from `2.34 ms` to `1.39 ms` by eliminating `uniseg` `g.Runes()` slice allocations, `strings.Repeat` border strings, and redundant container cell fills.
- Cached compiled `validation_pattern` regular expressions (`sync.Map`) and `tcell` normalized key names (`sync.OnceValue`).
- Switched `StartTaskDebounced` to timer-first scheduling (`time.AfterFunc`) before spawning worker goroutines.

### Fixed
- Full transactional rollback of user-defined Lua `_G` globals, deep-cloned `Runtime.Data`, and widget state (`input`, `textarea`, `list`, `table`, `tree`, `timer`, `stopwatch`) when `Action` or `Commit` fails.
- Persistent AI agent IPC socket connections no longer disconnect after 2 seconds of idle time between JSON Lines frames (`frameReader`).
- `Runtime.Patch` and `Runtime.Replace` now accept standard Go `int` and `int64` numeric properties alongside `float64`.
- Headless `FocusNext`/`FocusPrev` before initial `Draw` and staged `ui.focus_next`/`ui.focus_prev`/`ui.focus_direction` inside Lua actions.
- Cleared stale `diagnostic` error banners on subsequent successful user input and preserved hardware cursor visibility when not overlapped by the bottom diagnostic row.
- Fixed word-wrap edge cases with leading/trailing spaces in `LimitedLines`, `spans` newline offset tracking in `paintText`, and control/tab sanitization on `Paste`.
- Validated static ELF linkage before entering `bubblewrap` in `--sandbox` mode and enforced `gofmt` verification in GitHub Actions CI.

### Security
- Guarded Lua `string.rep` against OOM allocation bypass by enforcing the 1 MiB string limit (`maxText`) prior to allocation.

## [0.1.5] - 2026-11-09

### Fixed
- Trailing newline in `tui/layout_test.go` causing `gofmt` failure.
- Replace `print()` with `sys.stdout.write()` in `.github/scripts/release.py` for Q.E.D. zero-debug compliance.

### Added
- Automated `gofmt` verification check to `make test`.

## [0.1.4] - 2026-11-07

### Added
- `on_change` event for collection navigation (`table`, `list`, `tree`, `filepicker`).
- File name in Lua stack traces via `LoadNamed` and `ReloadNamed`.
- Table column alignment and styled cell objects with fast left-align path.
- Built-in debounced tasks (`StartTaskDebounced`) and `host.dispatch` debounce.
- Batch atomic `ui.patch` and `ui.patch_all`.
- Modal focus isolation blocking global keymap.

## [0.1.3] - 2026-10-31

### Added
- 2D spatial navigation and explicit directional nav (`nav_up`, `nav_down`, `nav_left`, `nav_right`, `nav={}`).
- Widget-scoped keymap and `on_key` event interceptor.
- Programmatic focus APIs (`ui.focused`, `ui.focus_direction`, `ui.focus_next`, `ui.focus_prev`).

## [0.1.2] - 2026-10-30

### Fixed
- CLI and release automation improvements.

## [0.1.1] - 2026-10-29

### Fixed
- Minor bug fixes and performance improvements.

## [0.1.0] - 2026-10-28

### Added
- Initial LugoTUI release: Lua-driven TUI engine, widgets, hot reload, and agent IPC.
