# Architecture, Embedding & Engine Limits

Start with the managed `Program` unless you need to own the terminal loop. The same runtime serves Pure Go and Lua trees; the language and rendering mode determine how you change the tree, not who owns it.

---

## 1. Project Structure & Dependency Graph

```text
lugotui.go                   root library facade (package lugotui)
cmd/lugotui/main.go          standalone CLI executable entry point
tui/
  runtime.go                 public Runtime wrapper, loaders, and headless methods
  program.go                 Program lifecycle, control channel, and quick runners
  options.go                 functional options and runner adapter configuration
  types.go                   public type aliases, themes, and error codes
  builder.go                 Pure-Go View Builder DSL constructors
  *_test.go                  public API, architecture, oracle, and integration tests
tuitest/                    deterministic runner and simulation screen for tests
internal/
  assets/                    embedded demo.lua asset and string export
  core/                      stdlib-only values, neutral tree, identity, schema, commands
  runtime/                   Runtime coordinator (runtime, lifecycle, reconcile, transaction, reload)
  state/                     widget/collection/primitive state, edit history, revisions, observers
  layout/                    flex/grid layout, anchoring, measurement and scroll caches
  render/                    double-buffered CellBuffer, diff, Canvas, styles, renderer
  widgets/
    node.go, registry.go     mutable widget Node DSL, Context, traversal and tree validation
    primitives/              spinner, progress, paginator, timer, stopwatch, help, cursor
    collections/             list, table, tree, viewport, filepicker render and input
    editors/                 input and textarea validation, suggestions, prefix/position index
  input/                     keyboard, mouse, focus reconciliation/spatial nav, dispatch
  script/lua/                sandboxed gopher-lua VM, ui/host bindings, conversion, state snapshot
  scheduler/                 background task manager, timers, debouncing, cancellation
  protocol/                  IPC JSON protocol codecs, errors, and snapshot DTOs
  transport/                 IPC server, framing, Unix sockets and Windows named pipes
  terminal/                  Canvas, session ledger, capabilities and clipboard adapters
  text/                      graphemes, styled documents, Markdown, ANSI, code and diff
  runner/                    CLI adapter, Options, event loop, sandbox, OS signal handling
```

### Dependency Rules
Users import `github.com/VintlGvard/LugoTUI` (root facade) or `github.com/VintlGvard/LugoTUI/tui`. Dependencies follow a strict one-way DAG:
- `cmd/lugotui` depends on `internal/runner`.
- Public facade (`lugotui` / `tui`) depends on `internal/runner`, `internal/runtime`, and leaf internal packages.
- `internal/runner` depends on `internal/runtime` and `internal/transport`, `internal/protocol`, `internal/terminal`, `internal/widgets`, `internal/state`, `internal/core`, `internal/assets`.
- `internal/runtime` coordinates `internal/layout`, `internal/render`, `internal/input`, `internal/script/lua`, `internal/widgets/...`, `internal/scheduler`, `internal/protocol`, `internal/state`, `internal/terminal`, `internal/text`, `internal/core`, `internal/assets` (never `internal/runner`).
- `internal/script/lua` depends on `internal/widgets`, `internal/protocol`, `internal/core` via a `Host` callback bridge (never `internal/runtime`).
- `internal/core` depends only on the Go standard library (zero `tcell`, `gopher-lua`, `internal/text`, `internal/runtime`, or `internal/runner` imports).
- `internal/protocol` has zero `gopher-lua` imports.
- `internal/runtime` does **not** parse CLI flags, open application files, subscribe to OS signals, or own the terminal loop.
- The public runtime wraps the internal runtime; getters return detached data copies, and mutations use validated methods.

### Extension Guide
- **Add a component:** Update the canonical metadata in `internal/core` and regenerate [the component references](widgets.md#component-schema-and-generated-references). Lua uses canonical kinds where exposed; aliases and convenience constructors live in the Lua bridge. The internal registry is not a public plugin API.
- **Add a Lua operation:** Binding in `internal/script/lua/bindings.go`, host bridge in `internal/runtime/lifecycle.go`, atomic application in `internal/runtime/transaction.go`.
- **Transport or protocol changes:** Belong in `internal/protocol/` and `internal/transport/`, wired by `internal/runtime/reload.go` and never in the terminal loop.
- **Verification:** Run `make test check`. Use the public [Pilot harness](#deterministic-tests) for integration behavior and the [benchmark fixtures](benchmarks.md) for performance comparisons.

---

## 2. Mental Model & Go Entry Points

The runtime retains a validated node tree, an explicit model, and editor state. Layout calculations use dirty-tracking (`scrollDigest`, `layoutValid`), and terminal output uses a double-buffered cell-diff matrix (`cellBuffer`).

Choose your Go integration path:

- **Pure-Go Reactive (`lugotui.QuickViewFunc` / `tui.WithViewFunc`):** Write a `func(rt *Runtime) *Node` view function. Zero Lua VM overhead. LugoTUI automatically reconciles new trees, preserving widget focus, cursor position, selection, and scroll offsets.
- **Pure-Go Retained (`lugotui.QuickView` / `tui.WithView`):** Build the tree once; mutate via two-way `Bind` or surgical `rt.Set` / `rt.Patch`.
- **Lua (`lugotui.RunApp` / `tui.WithAppFile`):** `view` is a retained tree or an initial factory; `render(state)` is reactive. Both can use named Go actions and trusted Go [slots](hybrid-slots.md). File-backed apps [poll for reload](lua-apps.md#watching-files); inline source and embedded files do not poll by default.
- **Program Runner (`lugotui.NewProgram`):** Full control with functional options (`WithMiddleware`, `WithInputFilter`, `WithStateObserver`, `WithRenderer`, `WithClipboard`) and thread-safe control from other goroutines (`Send`, `Set`, `Patch`, `Reload`, `Quit`).
- **Low-level Embedding (`tui.Load`, `tui.LoadView`, `tui.LoadViewFunc`):** Creates only a headless runtime. Your own event loop owns the screen and calls `Key`, `Mouse`, `Paste`, `Draw`, `DrainEvents`, and `HandleTask`.

Use stable IDs and compatible widget types to keep state across reconciliation. For retained views, `Patch` and `Replace` change the tree. For reactive views, change the model and build from it; imperative tree mutations (including IPC `apply`) are rejected. Treat view functions, slot factories and paint callbacks as read-only. `Memo` avoids rebuilding a subtree, not running its layout or reading bound model values; see [the key and cache rules](widgets.md#memoizing-a-subtree-in-a-go-viewfunc).

---

## 3. Managed Runner Integration

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/VintlGvard/LugoTUI/tui"
)

func main() {
    err := tui.RunOptions(tui.Options{
        AppFile: "app.lua", // Use the companion Lua file below.
        Theme: tui.Theme{Background: "black", FocusForeground: "cyan"},
        ReservedKeys: &tui.ReservedKeys{
            Quit:   []string{"Ctrl+Q"},
            Reload: []string{"F6"},
        },
        OnEvent: func(r *tui.Runtime, event tui.HostEvent) error {
            if event.Action != "message.send" {
                return nil
            }
            payload, ok := event.Payload.(map[string]any)
            if !ok {
                return fmt.Errorf("message.send: payload must be object")
            }
            text, ok := payload["text"].(string)
            if !ok {
                return fmt.Errorf("message.send: text must be string")
            }
            _, err := r.StartTask("agent.text", func(ctx context.Context) (map[string]any, error) {
                if err := ctx.Err(); err != nil {
                    return nil, err
                }
                return map[string]any{"text": "Echo: " + text}, nil
            })
            return err
        },
    })
    if err != nil {
        log.Fatal(err)
    }
}
```

Save this companion `app.lua` next to the Go program and run `go run .` from that directory:

```lua
local ui = require('ui')
return {
  api_version = 1,
  view = ui.column {
    ui.input {id = 'message', bind = 'message', height = 1},
    ui.button {id = 'send', text = 'Send', on_click = 'send', height = 1},
    ui.text {id = 'reply', text = 'Waiting', height = 1}
  },
  actions = {
    send = function() host.dispatch('message.send', {text = ui.get('message') or ''}) end,
    ['agent.text'] = function(e) ui.patch('reply', {text = e.text}) end
  }
}
```

For a complete worker flow with user-visible errors and cancellation, see [examples/worker](../examples/worker/).

### Managed Runner Details
- **`OnEvent`:** Runs on the owner after commit. Keep it short; use a task or staged effect for blocking work.
- **Program control:** Call blocking `Program` methods (`Send`, `Set`, `Patch`, `Reload`, `Exec`, `Suspend`, `Sync`) off the owner. In action or event callbacks use permitted `Runtime` methods or non-blocking `Post*` for a later owner turn. `Program.Send` returns the action result; subsequent `OnEvent` errors go to diagnostics. Cancellation of a control wait does not guarantee that an already queued mutation was withdrawn. Transfer ownership of command payloads when submitting them; `Post` or cancellation can return before the owner reads them.
- **Terminal handoff:** `Program.Exec` / `Suspend` detect owner calls and return `ErrCallFromOwner`. Use `rt.Exec` / `rt.Suspend` or `Program.PostExec` / `PostSuspend` to queue a handoff from an owner callback. Same-turn runtime requests are serialized; a competing request during suspension can return `ErrAlreadySuspended`. The runner stops its timers and input pump, suspends terminal modes, runs the child or hook off the owner, then resumes before invoking `onDone` on the owner. If the handoff must wait for a successful commit, use a staged worker calling `Program.ExecContext` as in [Harbor Log](../examples/reference/README.md). Keep the command and arguments in trusted Go; Lua has no subprocess API.
- **Handler registration:** For a directly named action the last registration wins. `WithHandlers` also chains host event callbacks, so registering the same name more than once can run multiple handlers for a Lua `host.dispatch` event. Register each side-effecting handler once unless chaining is intentional.
- **Task results:** The runner receives results and invokes `HandleTask`. Success calls the named Go or Lua action with the returned payload. A worker error (including a recovered panic) does not call that action; it goes to diagnostics. To show an expected application failure and a retry in the UI, return a result payload that describes it.
- **Event Consumption:** When provided, `OnEvent` consumes host events exclusively (including when an agent socket is enabled; socket `events` is not a second subscriber). Without a callback, socket consumers retain the queue; without either, events are discarded.
- **Headless Checks:** `Check` and `Snapshot` options validate and render a single frame without opening a terminal window; they do not run the interactive event/worker loop.
- **Runtime Lifecycle:** The runner owns `Close`. Do not close a runtime passed to `OnEvent`, consume its task channel, or keep the runtime for later use. Successful reload closes the old runtime, cancels its tasks, and supplies a new runtime to subsequent callbacks; failure keeps the old runtime active. Shutdown cancels tasks without joining workers.
- **Reserved keys:** `ReservedKeys: nil` preserves `Ctrl+Q` / `Ctrl+C` to quit and `F5` to reload. A non-nil struct replaces both lists; an empty list disables that reserved action. `AppReservedKeys()` leaves `Ctrl+C` available for editing or app actions. Changing keyboard reservations does not disable OS interrupt/termination signals.
- **Theming:** `DefaultTheme()` returns the built-in defaults. Explicit styles override theme tokens. Lua reload resolves its new `theme` and `styles` over the Go base, rather than retaining old Lua overrides. See [appearance](lua-apps.md#theme-and-named-styles) and [terminal fallbacks](terminal.md).
- **Panic scope:** Managed startup, interactive callbacks and headless rendering recover panics by default. Low-level embedding owns its own recovery policy.

---

## 4. Low-Level Embedding

This headless example owns the screen directly and handles one worker result:

```go
package main

import (
    "context"
    "log"

    "github.com/VintlGvard/LugoTUI/tui"
    "github.com/gdamore/tcell/v2"
)

func run() error {
    r, err := tui.Load(`return {
        view = ui.text{id='result', text='Waiting'},
        actions = {done=function(e) ui.patch('result', {text=e.text}) end}
    }`)
    if err != nil {
        return err
    }
    defer r.Close()

    screen := tcell.NewSimulationScreen("UTF-8")
    if err := screen.Init(); err != nil {
        return err
    }
    defer screen.Fini()
    screen.SetSize(40, 5)

    r.Draw(screen, "")
    _, err = r.StartTask("done", func(ctx context.Context) (map[string]any, error) {
        if err := ctx.Err(); err != nil {
            return nil, err
        }
        return map[string]any{"text": "Ready"}, nil
    })
    if err != nil {
        return err
    }

    if err := r.HandleTask(<-r.TaskResults()); err != nil {
        return err
    }
    r.Draw(screen, "")
    return nil
}

func main() {
    if err := run(); err != nil {
        log.Fatal(err)
    }
}
```

- **Retained tree updates:** `Runtime.Patch(id, props)` and `Runtime.Replace(id, *tui.Node)` validate Go-side updates without JSON. In an action or batch they stage changes; in a reactive view write model values instead.
- **Manual Reload:** `Reload(source)` returns a candidate runtime. On success, close the old runtime and adopt the candidate. Failure leaves the old runtime fully usable. `Close` is idempotent; other calls require an active runtime.

---

## 5. Ownership, Goroutines & Background Tasks

### Ownership and transactions

The synchronous `Program.Exec` and `Program.Suspend` guard spans `Run`, including the initial `ViewFunc`, check mode and teardown. It compares a per-run atomic ID against the numeric prefix of `runtime.Stack` for the calling goroutine. This is a diagnostic implementation detail, not a stable Go API. An unrecognized header yields zero and disables detection; never rely on the guard for synchronization. From owner callbacks use the nonblocking `Post` variants, and never wait for the control queue from a view. A global “in callback” flag would also reject legitimate concurrent callers. Replacing the guard with explicit caller tokens would change the public contract.

All `Runtime` methods, even getters and `Close`, belong to one goroutine. The managed runner is that owner; an embedder supplies its own. `Node`, `Model` and `State` return detached values for inspection, not mutation handles. Copy worker inputs on the owner and return plain Go data. Never pass a live runtime, Lua VM value, borrowed screen or `Canvas` to a worker.

An `input` or `textarea` keeps its editor state only while its ID, type and binding match. Rebinding or unbinding starts a new editor history, including on `Patch` and `Replace`. Toggling password visibility on the same binding preserves the value.

An action already runs as a transaction. For related writes outside an action, use `rt.Batch(func() error { ... })` on the owner. A nested `Batch` joins the outer transaction; a nested action is not allowed. Model updates, retained tree edits, focus and scroll intents are validated against the final tree. A rejected transaction restores framework-owned state, including Lua globals and reachable closure upvalues, and suppresses staged host events, clipboard writes and effects. Keep `ApplyJSON`, `AgentReply` and `DrainEvents` at the owner boundary, outside actions.

Arbitrary Go closure changes and external effects cannot be undone. Use `StageEffect` inside a transaction to launch work after a successful commit; `StartTask` launches immediately. Staging copies effect descriptors but not captured values. Nested effect sequences run in order and deliver the last leaf's payload to the result action. A launch or callback failure after commit does not undo the committed UI. In particular, [Lua `watch`](lua-apps.md#watching-model-changes) runs in a bounded follow-up transaction, and [focus callbacks](widgets.md#5-interaction-focus--navigation-standards) run after a committed owner event.

### Background tasks

- The owner starts a worker with `StartTask`, `StartTaskNamed` or `StartTaskDebounced`. `CancelTask` and shutdown signal cancellation; they do not join the worker. A successful reload cancels the old generation instead of transferring its workers.
- In a custom loop, read `TaskResults()` on the owner and call `HandleTask(result)`. The channel is initially `nil` and is not closed by `Close`; do not range over it waiting for shutdown. Cancelled, stale and foreign results are ignored.
- A worker returns `map[string]any` with plain values (`nil`, strings, booleans, finite numbers, string-keyed maps and arrays). Keep integers within ±2⁵³ when passing them to Lua, and do not mutate the returned data afterward. The shared admission limit is 32 pending tasks, including delayed work, still-running cancelled workers and results not yet consumed.

## Deterministic tests

In Go tests, use `tuitest.New(t, ...)` with `WithView`, `WithViewFunc`, `WithSource`, `WithAppFile`, or `WithProgramFactory` for a real app factory. The factory must apply the supplied options so Pilot can attach its simulation screen and `VirtualClock`. Use `Press`, `Paste`, `Click`, `Drag`, `Resize` and `Advance` instead of wall-clock sleeps. `Drain` synchronizes queued runner turns; it does not wait for arbitrary worker I/O. Synchronize worker results separately when testing them.

Assert rendered text and focus, `Bounds`/`Clip`, or use `AssertGolden` and `AssertGoldenStyled` for whole frames. Review golden updates explicitly (`go test ./path/to/package -update-golden`). [Harbor Log tests](../examples/reference/main_test.go) cover both languages and a subprocess round-trip. Simulation verifies application behavior; test native input, modes and restoration in a PTY or the actual platform backend too.

---

## 6. Engine Limits & Performance Specifications

| Metric / Parameter | Hard Limit / Specification |
| --- | --- |
| Max Tree Nodes | 4,096 nodes |
| Max Tree Depth | 64 levels |
| Max Lua Script Size | 1 MiB (1,048,576 bytes; startup & reload) |
| Max Model Storage | 1 MiB serialized / 1,024 keys |
| Max Pending Host Events | 256 events |
| Max Undo Stack | 64 entries (~1 MiB total) |
| Lua-to-Go Expanded Values | 262,144 values (including keys; aliases count on each visit) |
| Aggregate String Budget | 1 MiB per conversion pass |
| Lua Init Timeout | 250 ms |
| Lua Action / Reactive Render / Watch Deadline | 50 ms each (shared by callbacks in one watch transaction) |
| Socket Request Size | 1 MiB (excluding line delimiter) |
| Max Concurrent Tasks | 32 pending tasks |

Sparse retained edits path-copy affected branches when eligible. Other updates can rebuild or validate more of the tree. Reactive Lua still keeps model and VM rollback snapshots; a Memo hit does not remove those costs. Treat `Node.Cache` as runtime-owned even though it remains public for compatibility.

Layout and widget projections use bounded caches keyed by the inputs they consume. Resize invalidates geometry; text, source, width and style changes can invalidate wrapped rows or measurements. A `VirtualList` only caches a bounded set of rows and may call templates again after eviction. Draw uses a cell diff, and the managed runner stops the animation ticker when nothing needs it. File polling and pending timers are separate wakeup sources. See [benchmarks](benchmarks.md) for fixture-specific results, not terminal FPS or cross-platform guarantees.
