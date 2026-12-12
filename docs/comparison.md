# LugoTUI vs Bubble Tea, OpenTUI, and tview

An objective architectural comparison of **LugoTUI v0.5.0** against three widely used terminal UI frameworks: **[Bubble Tea (v2)](https://github.com/charmbracelet/bubbletea)**, **[OpenTUI](https://github.com/anomalyco/opentui)**, and **[tview](https://github.com/rivo/tview)**.

> **Scope note:** This comparison reflects documented capabilities from each project's official repository and documentation as of December 2026. It avoids unverified benchmarks or cross-workload throughput claims.

## Feature matrix

| Dimension | LugoTUI (`v0.5.0`) | Bubble Tea (`v2`) + Lip Gloss + Bubbles | OpenTUI (`anomalyco/opentui`) | tview (`rivo/tview`) |
| --- | --- | --- | --- | --- |
| **Primary languages** | Go (1.24+) + embedded Lua 5.1 | Go | Zig native core (C ABI) with TypeScript/JS (Bun), React, Solid, and Rust/Go bindings | Go |
| **Core architecture** | Transactional retained or reactive node tree (`Runtime` + double-buffered cell renderer over `tcell`, `CGO_ENABLED=0`) | Elm Architecture (`Model` -> `Update` -> `View() tea.View`) with Cursed cell renderer | Native Zig renderer + C FFI with Yoga Flexbox, supporting imperative core and React/Solid reconcilers | Imperative `tview.Primitive` object tree over `tcell` with `Application` event loop |
| **Declarative UI** | Built-in Go DSL (`Column`, `Row`, `Grid`, `Panel`, ...) and Lua `ui.*` tables | `View() tea.View` struct (`AltScreen`, `MouseMode`, etc.) paired with Lip Gloss v2 `Layer`/`Canvas` composition | Declarative JSX with `@opentui/react` and `@opentui/solid`, plus imperative `@opentui/core` | Imperative widget setters (`SetBorder`, `SetTitle`, `Flex.AddItem`, `Grid.AddItem`) |
| **Reactive rendering** | Built-in `WithViewFunc` / Lua `render(state)`, `Runtime.Batch`, `watch` observers, and `Memo` subtree caching | Unidirectional Elm loop re-evaluates `View()` on every `tea.Msg` | Fine-grained reactivity via Solid signals (`@opentui/solid`) or React reconciliation (`@opentui/react`) | Manual/imperative state updates on widgets followed by `Draw()` / `QueueUpdateDraw()` |
| **Layout & widgets** | Built-in Flex (with wrap), CSS-like `Grid`, `Split`, `Tabs`, `Portal`/anchored `Overlay`, stacked `Dialog`/`ConfirmDialog`, `Textarea` with spans, `VirtualList`, `Table`, `Tree`, `Select`, `CommandPalette`, `Toast`, `Tooltip`, charts | Lip Gloss v2 box/join/layer layout + separate `bubbles` package (textinput, textarea, list, table, viewport, spinner, progress, filepicker) | Yoga Flexbox layout + `@opentui/core` renderables (box, text, input, select, scrollbox, code, diff, markdown) + `@opentui/three` | Built-in `Flex`, `Grid`, `Pages`, `Frame`, `Form`, `Table`, `TreeView`, `TextView`, `TextArea`, `List`, `Modal`, `DropDown`, `Image` |
| **Hot reload** | Built-in file-backed Lua reload (150 ms default poll + `F5`), multi-file dependency graph tracking, rollback to last valid app on failure, and widget state migration | External rebuild/restart tools (e.g., `air`) for Go code | Runtime watch workflows via Bun (`bun --watch`) | External rebuild/restart tools for Go code |
| **Go / Lua hybrid** | Native `ui.slot` / `WithSlot` mounts Go widgets and `Canvas` inside Lua layouts in one tree, focus order, and transaction | Go only (unless you embed a separate scripting engine yourself) | Multi-language bindings via C ABI / FFI (TypeScript/Bun primary; Go/Rust bindings exist) | Go only |
| **Streaming Markdown** | Built-in `MarkdownStream` + `RichView` (`goldmark` incremental block/fragment caching, `CodeBlock`, `DiffView`) | `glamour` renders Markdown documents (commonly composed inside a `bubbles/viewport`) | Built-in `MarkdownRenderable` with streaming/container support in `@opentui/core` | `TextView` supports color tags and regions; no built-in Markdown parser |
| **Testing tools** | Built-in `tuitest.Pilot` with `VirtualClock`, keyboard/mouse/paste simulation, bounds/clipping assertions, and `--check` / `--snapshot` CLI flags | `charmbracelet/x/exp/teatest/v2` + in-memory `Update`/`View` calls and golden text snapshots | `@opentui/core/testing` (`createTestRenderer`, `captureCharFrame`, `mockInput`, `mockMouse`) | `tcell.SimulationScreen` via `Application.SetScreen` and direct cell inspection |
| **IPC & DevTools** | Opt-in local JSON Lines IPC (`--socket`, `snapshot`, `apply`, `message`, `events`, read-only `inspect_metrics`) + F12 in-app `DevTools` overlay (Tree, Runtime, Events, Model) | No built-in IPC socket or in-app node tree inspector | Built-in `console` subsystem (`consoleMode`); no standardized local JSON IPC protocol | No built-in IPC socket or in-app node tree inspector |

## Architectural differences

### LugoTUI
LugoTUI combines a single `CGO_ENABLED=0` Go binary with an embedded, sandboxed Lua 5.1 VM (`gopher-lua`) sharing one node tree, layout pass, focus stack, and double-buffered renderer. You can write an entire app in Pure Go (`WithView` or reactive `WithViewFunc`), in Lua (`view` or reactive `render(state)`), or mix both via `ui.slot` / `WithSlot`. Built-in transactional state rollback, `tuitest.Pilot`, `--check` validation, opt-in F12 DevTools, and a local JSON Lines IPC socket target both human developers and automated agent tooling.

### Bubble Tea (v2) + Lip Gloss + Bubbles
Bubble Tea has the largest Go TUI ecosystem and a proven Elm-inspired unidirectional architecture (`Model` -> `Update` -> `View`). Version 2 (`charm.land/bubbletea/v2`) introduces the cell-based Cursed Renderer, declarative `tea.View` properties, and Lip Gloss v2 `Layer`/`Canvas` composition, plus companion libraries such as `huh` (forms), `glamour` (Markdown), and `wish` (SSH-served TUIs). Choose Bubble Tea when you want pure-Go Elm ergonomics, broad community packages, or SSH serving out of the box.

### OpenTUI
OpenTUI uses a native Zig rendering core with Yoga Flexbox layout and exposes TypeScript/JavaScript (Bun), React, SolidJS, and Rust/Go bindings. It powers tools such as OpenCode and excels if your team already writes TypeScript/React/Solid and wants native-speed rendering or specialized packages like `@opentui/three` and `@opentui/ssh`. Unlike LugoTUI's zero-CGO single Go binary, OpenTUI's JS/TS workflows depend on Bun/FFI and the Zig native library.

### tview
`tview` is a long-standing Go widget library built directly on `tcell`. Its imperative OOP API (`Flex`, `Grid`, `Pages`, `Form`, `Table`, `TreeView`) is straightforward to adopt if you prefer mutating widget objects directly rather than learning reactive state trees or Elm `tea.Cmd` message passing. It does not include built-in hot reload, Markdown streaming, reactive subtree memoization, or agent IPC/DevTools.

## When to choose which

- **Choose LugoTUI** when you want a zero-CGO Go framework with built-in Flexbox/Grid, stacked modal/overlay focus policies, reactive or retained views, hot-reloadable Lua UI layouts or Go/Lua hybrid plugins, incremental `MarkdownStream` + `CodeBlock`/`DiffView`, deterministic `tuitest.Pilot` testing, and opt-in DevTools/IPC for AI-agent automation.
- **Choose Bubble Tea (v2)** when you want strict Elm MVU state management in pure Go, mature Charm ecosystem components (`huh`, `wish`, `glamour`), and wide community familiarity.
- **Choose OpenTUI** when you are building in TypeScript/Bun with React or SolidJS and want Yoga Flexbox on top of a Zig rendering core.
- **Choose tview** when you want classic imperative `tcell` widgets (`Table`, `TreeView`, `Form`, `Pages`) in Go with minimal architectural ceremony.
