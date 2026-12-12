# Widget Gallery

All screenshots below are captured directly from runnable LugoTUI v0.5.0 applications and examples in this repository (`1200×720` terminal captures via VHS).

## Hybrid Workspace & Streaming Markdown (`Harbor Log`)

Pure Go workspace mounted inside a multi-file Lua frame (`ui.slot("workspace")`) with `Split`, `Select`, `RichView` (`MarkdownStream`), `DiffView`, `Textarea` (`SubmitOnEnter` + `AutoHeight`), and `ToastHost`:

```sh
go run ./examples/reference -hybrid
```

![Harbor Log with Markdown streaming, DiffView, multiline composer, and ToastHost](assets/gallery/harbor-log.png)

Switching `Select` (`Revision diff` -> `Buoy source`) swaps `DiffView` to a syntax-highlighted `CodeBlock` with line numbers:

![Harbor Log showing syntax-highlighted Lua CodeBlock](assets/gallery/harbor-code.png)

## Command Palette & Anchored Overlays

Fuzzy-filtered `CommandPalette` modal preserving underlying focus and returning to the composer on close:

![Harbor Log Command Palette modal](assets/gallery/harbor-palette.png)

## Offline AI Chat (`examples/ai_chat`)

Minimal reactive Go chat interface (`WithViewFunc`, `MarkdownStream`, `RichView`, fenced code highlighting, `Badge`, and `SubmitOnEnter` `Textarea`) with zero network calls or API keys:

```sh
go run ./examples/ai_chat
```

![Offline AI Chat streaming Markdown and Go code](assets/gallery/ai-chat.png)

## Reactive Lua + Go Slot (`examples/reactive`)

Reactive Lua `render(state)` with `ui.memo`, `watch` observers, and a mounted Go editor slot (`WithSlot`):

```sh
go run ./examples/reactive
```

![Reactive Lua scene with mounted Go editor slot](assets/gallery/reactive-slot.png)

## Collections (`Table`, `Tree`, `List`, `Filepicker`)

Built-in interactive catalog (`lugotui`) showing structured columns, collapsible hierarchy, filterable list, and sandbox-safe filepicker:

```sh
lugotui
```

![Collections: Table, Tree, Filterable List, and Filepicker](assets/gallery/widgets-collections.png)

## Flexbox & Layered Positioning

Interactive Flex container alignment, justification, percentage/grow distribution, `align_self`, and `z_index` layers:

![Flexbox and layered layout showcase](assets/gallery/widgets-layout.png)

## Live DevTools Inspector (`F12`)

Opt-in local inspector (`--dev-tools` / `WithDevTools()`) inspecting the committed node tree, bounds/clipping, runtime metrics, and event categories:

```sh
lugotui --dev-tools
```

![DevTools inspector showing live node tree and bounds](assets/gallery/devtools-inspector.png)

See [Widgets, Pure-Go DSL & Lua Contract](widgets.md) and the [Component Schema Catalog](component-schema.md) for the complete widget reference.
