# Widgets, Pure-Go DSL & Lua Contract

Use this guide for widget behavior and the [component catalog](component-schema.md) for exact kinds, properties and events. See [Go/Lua parity](go-lua-parity.md) before moving a widget between languages.

### Component schema and generated references

`internal/core` holds the canonical component metadata. It generates the [Markdown catalog](component-schema.md), [JSON Schema](component-schema.json) and [LuaLS annotations](lugotui.d.lua). JSON Schema describes canonical JSON node authoring, not the IPC request envelope, Go callbacks or Lua-only values. It does not capture every legacy form or cross-field check; the runtime remains authoritative. `Dialog` and other convenience constructors may emit a different canonical kind than their constructor name.

When metadata or Lua signatures change, regenerate and review the artifacts together:

```sh
go test ./internal/core -run '^TestComponentSchemaReference$' -update-schema-reference
go test ./internal/script/lua -run '^TestLuaLSReference$' -update-luals
```

Normal `go test` checks drift and parity between the schema, registry, Lua constructors and runtime validation. The annotations are an editor library, not a module to load from Lua; see [LuaLS setup](lua-apps.md#lua-language-server).

---

## 1. Pure-Go View Builder DSL

LugoTUI provides a type-safe, fluent Go API (`github.com/VintlGvard/LugoTUI` or `github.com/VintlGvard/LugoTUI/tui`) for building declarative widget trees.

### Constructors
- **Containers**:
  - `Column(children ...*Node) *Node` — Flex container with vertical column direction.
  - `Row(children ...*Node) *Node` — Flex container with horizontal row direction.
  - `Box(children ...*Node) *Node` — Generic flex container.
  - `Grid(children ...*Node) *Node` — Track-based grid with row-major placement.
  - `Panel(title string, children ...*Node) *Node` — Styled container with title, border, and padding.
  - `Scroll(children ...*Node) *Node` — Scrollable container.
  - `Overlay(children ...*Node) *Node` — Floating container placed above standard layout flow.
  - `Modal(id, title string, children ...*Node) *Node` — Modal panel with focus trapping and a default Escape close request. For a body and footer use `Dialog`.
  - `Spacer() *Node` — Flex space consumer (`Box().Grow(1)`).
- **Primitives & Indicators**:
  - `Text(text string) *Node` — Static or bound text display.
  - `Textf(format string, args ...any) *Node` — Formatted text display.
  - `Button(label string, onClick ...string) *Node` — Clickable button.
  - `Spinner(preset ...string) *Node` — Animated spinner (12 presets).
  - `Progress(percent float64) *Node` — Progress bar (`0.0` .. `1.0`).
  - `Paginator(page, perPage, total int) *Node` — Pagination control.
  - `Timer(durationMs int, onTimeout ...string) *Node` — Countdown timer.
  - `Stopwatch() *Node` — Elapsed time counter.
  - `Help(bindings ...HelpBinding) *Node` — Interactive keybinding bar.
  - `Cursor() *Node` — Custom blinking or steady terminal cursor.
  - `Custom(paintFn func(c Canvas)) *Node` — Custom drawing widget with full access to terminal canvas, cells, lines, text, and local coordinates.
- **Editors**:
  - `Input(bindKey string, placeholder ...string) *Node` — Single-line text input with selection and undo.
  - `Textarea(bindKey string, placeholder ...string) *Node` — Multi-line text editor with line numbers and grapheme navigation.
- **Collections**:
  - `List(items ...string) *Node` — List view with optional live fuzzy filtering (`.Filterable(true)`). `RichList(...ListItem)` or `.ListItems(...)` accepts structured items.
  - `Table(columns []TableColumn, rows [][]string) *Node` — Data table with columns and cell alignment.
  - `Tree(items ...TreeItem) *Node` — Hierarchical tree widget with collapsible branches.
  - `Viewport(text string, highlights ...HighlightSpan) *Node` — Scrollable text view with Vim navigation.
  - `VirtualList(count int, renderItem ...func(index, width int) *Node) *Node` — Fixed- or variable-height virtual collection.
  - `Filepicker(entries ...FileEntry) *Node` — Host-supplied filesystem picker.
- **Conditional & List Utilities**:
  - `If(cond bool, node *Node) *Node` — Renders `node` if true, nil otherwise (containers automatically ignore nil children).
  - `IfElse(cond bool, thenNode, elseNode *Node) *Node`
  - `Map[T any](items []T, fn func(i int, item T) *Node) []*Node`

### Fluent Chainable `*Node` Methods
- **Identity & Binding**: `.SetID(id)`, `.Bind(key)`, `.Prop(key, val)`, `.Add(children...)`, `.When(cond, fn)`, `.Focusable(bool)`
- **Dimensions & Flex**: `.Width(w)`, `.Height(h)`, `.Size(w, h)`, `.MinWidth(w)`, `.MaxWidth(w)`, `.MinHeight(h)`, `.MaxHeight(h)`, `.Grow(g)`, `.Shrink(s)`, `.Flex(g)`, `.Padding(p)`, `.Margin(m)`, `.Gap(g)`, `.Align(a)`, `.Justify(j)`, `.ZIndex(z)`, `.Absolute(left, top)`
- **Appearance & Custom Borders**:
  - `.Text(s)`, `.Title(s)`, `.Placeholder(s)`, `.FG(color)`, `.BG(color)`, `.Color(fg, bg)`, `.Bold(bool)`, `.Wrap(bool)`
  - `.Border("rounded" | "double" | "thick" | "ascii" | "single" | bool)` — customizable border shapes
  - `.BorderFG(color)`, `.BorderBG(color)`, `.BorderColor(fg, bg)`, `.TitleFG(color)` — dedicated border and title styling
  - `.BorderGlyphs(BorderGlyphs)` — full custom 8-rune border glyph sets (`Top`, `Bottom`, `Left`, `Right`, `TopLeft`, `TopRight`, `BottomLeft`, `BottomRight`)
- **Widget-Specific Styling**:
  - **Button**: `.Plain()` (no brackets), `.Chevrons()` (`< text >`), `.Parens()` (`( text )`), `.Filled()` (solid background block), `.Prefix(s)`, `.Suffix(s)`
  - **List & Table**: `.CursorPrefix("❯ ")`, `.SelectedFG(color)`, `.SelectedBG(color)`, `.SelectedBold(bool)`
- **Behavior & State**: `.Hidden(bool)`, `.Disabled(bool)`, `.Modal(bool)`, `.Masked(bool)`, `.MaxLength(n)`, `.Filterable(bool)`, `.ShowHeader(bool)`, `.ShowLineNumbers(bool)`, `.SoftWrap(bool)`, `.Page(page, perPage, total)`
- **Zero-Boilerplate Inline Closures**:
  - `.OnClickDo(func())` / `.OnClickErr(func() error)` — inline button click handler
  - `.OnChangeText(func(text string))` — live text input change handler
  - `.OnSubmitText(func(text string))` — input submit (Enter) handler
  - `.OnSelectItem(func(index int, value any))` — collection activation handler
  - `.KeyDo(chord, func())` / `.KeyErr(chord, func() error)` — shortcut closure (bubbles up container hierarchy)
  - `.OnRawKey(func(e *tcell.EventKey) bool)` — low-level keyboard event interception (returns true to consume)
  - `.OnPaint(func(c Canvas))` — custom canvas drawing pass

### Grid and wrapping flex containers

```go
tui.Grid(tui.Text("Name"), tui.Text("Ada"), tui.Text("Status"), tui.Text("Ready")).
    GridColumns("auto", "1fr").GridRows(1, "auto").Gap(1)
tui.Row(tui.Button("Save"), tui.Button("Cancel")).FlexWrap(true).Gap(1)
```

In Lua use `ui.grid{grid_columns={"auto","1fr"}, grid_rows={1,"auto"}, gap=1, ...}` and `ui.row{flex_wrap=true, ...}`. Grid accepts up to 128 explicitly declared tracks per axis. A number sets a track in cells; `"25%"` uses the grid's inner dimension; `"auto"` fits the largest child contribution; `"2fr"` shares the space left after fixed, percentage and auto tracks and gaps. On an unconstrained axis, percentage and fractional tracks take their content size. With no declared columns there is one `"1fr"` column; rows not explicitly declared are `"auto"`. Declared empty tracks still occupy space. The grid rounds cumulative track edges, and children respect size, min/max, margin and alignment within their cells. When a cell is smaller than its child, the cell takes precedence.

`FlexWrap(true)` enables greedy wrapping on `Row`, `Column` and `Box`. Rows wrap left to right and then down; columns wrap top to bottom and then across when given a finite height. Without a height constraint, a column measures as one line. Each line applies its own flex grow/shrink, gap and justification; its cross size comes from its children. Hidden, absolute, portal and anchored children take no grid cell or flex line slot. Tab order stays in declaration order, and resize/scroll use the same clipping and anchor rules as other containers.

### Responsive layout and editor height

`rt.ViewportSize()` returns `(width, height)` in terminal cells. `rt.Breakpoint()` uses width: `xs` below 40, `sm` from 40, `md` from 60, `lg` from 80, and `xl` from 120. Both are available before the first program view; inline mode caps the height at `InlineHeight`. If a Go view reads either value, each distinct effective viewport resize runs the view at most once. If a resize produces an invalid view, the previous tree is laid out at the new size and the error is reported without an automatic retry. Detached runtimes start at `(0, 0)`; `Resize(w, h)` can re-run a responsive view, whereas `Layout(w, h)` always places the current tree without running the view.

```go
func view(rt *tui.Runtime) *tui.Node {
    editor := tui.Textarea("draft").SetID("draft").AutoHeight(true).MinHeight(2).MaxHeight(8)
    if rt.Breakpoint() == "xs" {
        return tui.Column(editor)
    }
    return tui.Column(editor).MaxWidth(80).AlignSelf("center")
}
```

A root with `MaxWidth(...).AlignSelf("center")` takes the available width up to that limit and centers inside the viewport. For a centered child of a column, set `.Prop("width", "100%")` as well if it should fill up to the limit instead of using its intrinsic width. `Textarea(...).AutoHeight(true)` sizes from the actual wrapped editor value (including user edits and bound text), after insets, prompt and line-number gutter. It respects min/max and parent constraints; an explicit height overrides it. Textareas without auto-height keep their existing sizing.

Lua uses `local w,h = ui.viewport_size()`, `ui.breakpoint()`, `max_width`, `align_self="center"`, and `auto_height=true` on `ui.textarea`. Retained Lua sees the initial viewport in its view factory and the latest viewport in actions; resize does not call the Lua factory again.

### Wrapping and navigating editors

`Textarea` wraps at grapheme boundaries by default (`WrapMode("char")`). `WrapMode("word")` or `WordWrap(true)` chooses whole words when possible, falling back to graphemes for long tokens. `WrapMode("none")` (`WordWrap(false)`) keeps hard lines and scrolls horizontally to the caret. In Lua the equivalent is `wrap = "char"`, `"word"`, or `"none"`.

`Input` remains single-line and scrolls horizontally by default. Opt in with `WrapMode("word")` or `WrapMode("char")` to show visual continuation rows, then give it a larger `Height` or enable `AutoHeight`. This does not change its data or Enter behavior. In both widgets, soft wrapping never inserts a newline, drops whitespace from the value, or splits a grapheme. Spaces at the end of a whole-word row can be clipped. A glyph wider than the content area is not partially painted. Up/Down and mouse positions use the visual rows; Textarea Home/End still go to the beginning/end of the hard line. Line numbers are shown only at the start of each hard line.

`Textarea(...).SubmitOnEnter(true)` (`submit_on_enter = true` in Lua) changes plain Enter from newline to `on_submit`. Shift+Enter, Alt+Enter and Ctrl+J insert a newline when the terminal reports those as distinct key events. Ctrl+Enter still submits in either mode. A terminal that reports a modified key as plain Enter cannot distinguish the two commands.

Alt+Up / Alt+Down move between hard lines, skipping their visual continuations and aiming at the same column. Ctrl+Left / Ctrl+Right or Alt+B / Alt+F move by words; Ctrl+W / Alt+Backspace delete to the previous word boundary. Ctrl+U / Ctrl+K delete to the edge of the hard line. Explicit focused bindings still have first priority. Alt+Up / Alt+Down, and the submit, newline and listed word/line commands in `SubmitOnEnter` mode, also give configured scoped shortcuts, chords, Help and ancestor bindings precedence. Ordinary typing and unmodified Backspace retain their editing priority.

### Styled and atomic editor spans

```go
tui.Textarea("").SetID("edit").Text("a界éz").EditorSpans(
    tui.EditorSpan{Start: 1, End: 7, FG: "red", Bold: true, Atomic: true, Tag: "chip"},
)
```

```lua
ui.textarea { id = "edit", text = "a界éz", editor_spans = {
    { start = 1, ["end"] = 7, fg = "red", bold = true, atomic = true, tag = "chip" },
} }
```

`Input` and `Textarea` accept up to 256 spans. `Start` and `End` are **zero-based UTF-8 byte offsets**, half-open (`[Start, End)`) into the live editor value, not terminal columns or Go `WidgetState.Cursor` indices. Both must be grapheme boundaries. `FG`, `BG`, `Bold` and `Italic` use normal terminal style capabilities; overlapping styles apply in declaration order. `Tag` is application metadata, with no special syntax or behavior.

Atomic spans cannot overlap each other. Keyboard movement skips their interiors, clicks snap to an edge, and selecting or deleting any part acts on the whole span. Edits cannot merge an outside grapheme into an atom. Insertion at either edge is outside the span, insertion inside a regular span extends it, and deleting all of a span removes it. Edits, including paste, move the live byte ranges with the text; undo and redo restore both state and spans.

Use `rt.EditorSpans("edit")` in Go or `ui.editor_spans("edit")` in Lua for a copy of the live spans. Patch `editor_spans` to replace the declaration; use an empty array to clear it. An identical declaration on a retained editor leaves its live spans alone. Replacing bound text externally clears live spans and their history rather than assigning stale ranges to new text. Apply a new declaration to style the replacement. Invalid declarations fail transactionally. Spans on password or hidden-echo editors are not exposed by the accessor or painted.

`Echo("password")` (`echo = "password"`) renders one mask grapheme per input grapheme and uses that mask for layout and selection. `echo = "none"` hides glyphs entirely. Neither mode copies or cuts editor text, including after a mouse drag. Snapshots omit editor values; errors from masked editor change/submit callbacks are reported without the original message. The underlying error is still available to trusted Go code via error unwrapping. Editing, bindings and callbacks still receive the real value: do not log it or render it in a separate widget.

Mouse selection in `Text(...).Selectable(true)` (`selectable = true`) survives updates to other nodes. A change to the selected node's text, wrap mode or content size clears the range rather than copying from stale visual coordinates. The selection also clears on window blur or a change of modal scope. Use `rt.CopySelection()` to copy the live range; its validity is not tied to the global runtime revision.

### Memoizing a subtree in a Go `ViewFunc`

Use `rt.Memo(key, build)` to skip building a section on subsequent renders with the same key. In this example, changing the heading does not rebuild the summary. Update `summary` and `summary_version` together when the summary changes.

```go
func view(rt *tui.Runtime) *tui.Node {
    key := fmt.Sprintf("summary:%d", rt.Int("summary_version"))
    panel := rt.Memo(key, func() *tui.Node {
        return tui.Panel("Summary", tui.Text(rt.String("summary"))).SetID("summary")
    })
    return tui.Column(tui.Text(rt.String("heading")), panel)
}
```

- The key must be 1–128 bytes and unique across the render, including nested memos. Mount the result at most once. Call `Memo` only during a `ViewFunc` (otherwise it panics), and apply setters such as `.SetID()` inside the builder, not to the returned placeholder.
- Change the key whenever a value used to build the subtree or captured by an inline callback changes. Use a section prefix and a version when the input is large. Inline callbacks keep the closures created by the cached build, not new closures from later renders. Keep builders free of side effects: hits never call them.
- A memo key is not a widget ID. Use stable `.SetID()` values for reordered or dynamic children. Generated IDs still follow the normal parent/position rules. If those IDs change, the runtime updates the affected memo section without rerunning its builder.
- Hits reuse the owned subtree and unchanged widget state. Layout still reacts to new dimensions, ancestors and anchor targets. `Bind` reads the current model (including bound text and editor values) without changing the key.
- Only keys mounted in the last successful render stay cached. Failed renders and rolled-back batches keep the previous entries. A reload starts with an empty memo cache; normal widget state migration by ID and type still applies.

### Custom Canvas API (`Canvas`)
Widgets created with `Custom(paintFn)` or nodes with `.OnPaint(paintFn)` receive a `Canvas` interface with local coordinates `(0, 0)` at content top-left:
- `c.Width() int`, `c.Height() int`, `c.Bounds() Rect`
- `c.SetCell(x, y int, r rune, st ...tcell.Style)` writes one cell. Use `Print` for wide or combining graphemes.
- `c.Print(x, y int, text string, st ...tcell.Style)`
- `c.Printf(x, y int, st tcell.Style, format string, args ...any)`
- `c.Fill(r Rect, ch rune, st ...tcell.Style)`
- `c.LineH(x, y, w int, ch rune, st ...tcell.Style)`
- `c.LineV(x, y, h int, ch rune, st ...tcell.Style)`
- `c.IsFocused() bool`

`tui.Style` is the neutral style value used elsewhere; it is not `tcell.Style`. Check for `CursorCanvas`, `ClusterCanvas` or `BlendCanvas` with type assertions before using those extensions. Do not require new methods on existing `Canvas` implementations or store a canvas past the paint callback.

---

## 2. Lua Application Contract

A LugoTUI application in Lua returns a root table with the following structure:

```lua
return {
  api_version = 1,
  view = tree_or_factory_function,
  actions = { ... },
  keymap = { ... }
}
```

The embedded module is loaded via `local ui = require('ui')`.

### View Factory vs. Reactive Rendering

**`view` is an initial-tree factory, not a reactive render function.**
- If `view` is a function, it runs **once** when `Load` or `Reload` reaches view construction (including attempts that later fail validation).
- A table is also accepted directly as `view`.
- `ui.set` does **not** re-invoke `view`; changing model data alone does not rebuild node properties or child hierarchies.
- `ui.memo(key, fn)` runs `fn` on every call in retained mode and returns its node table. The key must be a string of 1–128 bytes; the result is still validated. There is no retained Lua subtree cache.

Use `render = function(state) ... end` **instead of** `view` for a reactive app. Render reads a detached model snapshot and must not perform host mutations. Change the model with `ui.set` in an action or watcher; `ui.patch` and `ui.replace` are for retained views only. In a reactive render, `ui.memo` uses the [same successful-render cache as Go](#memoizing-a-subtree-in-a-go-viewfunc). For examples and execution budgets see [Lua applications](lua-apps.md#reactive-views).

### Explicit Update Paths

In a retained view, use one of three explicit update paths:

1. **`bind` / `source`:**
   - `bind`: displays model strings and synchronizes editor values bidirectionally.
   - `source`: reads model arrays for list widgets (`ui.list`).
2. **`ui.patch(id, props)`:** stage property updates on an existing node.
3. **`ui.replace(id, tree)`:** stage full subtree replacement when the structure changes.

### Complete Example with Component Composition

Lua functions can be used for component composition without any custom widget registration. Components return standard built-in node tables:

```lua
local ui = require('ui')

local function labeled_input(id, label, key)
  return ui.column {
    ui.text { text = label, height = 1 },
    ui.input { id = id, bind = key, height = 1 }
  }
end

return {
  api_version = 1,
  view = function()
    return ui.column {
      labeled_input('name_input', 'Name', 'name'),
      ui.text { id = 'preview', bind = 'name', height = 1 },
      ui.text { id = 'status', text = 'Idle', height = 1 },
      ui.box { id = 'details', height = 1 },
      ui.button { id = 'save', text = 'Save', on_click = 'save', height = 1 }
    }
  end,
  actions = {
    save = function()
      local name = ui.get('name') or ''
      ui.set('name', string.upper(name))
      ui.patch('status', { text = 'Saved' })
      ui.replace('details', ui.text { id = 'details', text = name, height = 1 })
    end
  }
}
```

### Core Lua Operations

- `ui.patch(id, props)`: Stage property updates for the node with identifier `id`.
- `ui.replace(id, tree)`: Stage subtree replacement for the node with identifier `id`.
- `ui.get(key)`: Read a value from the explicit model.
- `ui.set(key, value)`: Write a value to the explicit model.
- `ui.focus(id)`: Stage a request for keyboard focus, validated against the final tree and active scope.
- `ui.focused()`: Return the ID of the currently focused node, or `nil`.
- `ui.focus_direction(dir)`: Move focus in direction `'up'`, `'down'`, `'left'`, or `'right'` using explicit and spatial navigation. Returns target ID or `nil`.
- `ui.focus_next()`: Advance focus forward in document order (equivalent to Tab). Returns target ID or `nil`.
- `ui.focus_prev()`: Retreat focus backward in document order (equivalent to Shift+Tab). Returns target ID or `nil`.
- `host.dispatch(action, payload)`: Queue a host event to Go; no external side effects during candidate initialization.
- `ui.clipboard_set(text)` / `ui.clipboard_get()`: An action can read back its staged value. Only the final staged write reaches the configured backend, after commit. Initialization cannot access the host clipboard; `render` cannot perform clipboard I/O. A post-commit backend error does not undo the committed UI update. See [clipboard capability and trust](terminal.md#clipboard).

### Action Transactions & Reload Semantics

- **Transactional consistency:** Staged UI operations, model values, host events, and focus commit together. This does not undo external Go callback I/O or work already started with `StartTask`.
- **State migration across reload:** Failed actions restore reachable Lua tables, globals and function environments/upvalues. Reload starts a new VM; keep persistent application state in the explicit model (`ui.get` / `ui.set`).
- **Input preservation:** Editor keystrokes remain valid user input even when an `on_change` callback fails. Stable `(id, type)` pairs preserve editor state (cursor, scroll, text) across reloads.
- **Data binding:** Bind editor strings with `bind`; bind list arrays with `source`.
- **Event signatures:** Callbacks receive events exposing `id`, `value`, and one-based `index` where applicable.

---

## 3. Flexbox Layout System

LugoTUI implements a subset of Flexbox optimized for terminal cell grids:

- **Dimensions:** `width` and `height` accept cell counts (integers), percentage strings (e.g. `'50%'`), or `'auto'`.
- **Flex distribution:** `grow`, `shrink`, `basis` (numeric), `min_width`, `max_width`, `min_height`, `max_height`.
- **Alignment:**
  - `direction`: `'row'` or `'column'`.
  - `justify`: `'start'`, `'center'`, `'end'`, `'space-between'`, `'space-around'`.
  - `align`: `'start'`, `'center'`, `'end'`, `'stretch'`.
  - `align_self`: override container alignment for individual items (`'start'`, `'center'`, `'end'`, `'stretch'`).
- **Spacing:** Uniform `padding`, `margin`, `gap` (in terminal cells).
- **Positioning:** `position = 'absolute'`, with offsets (`top`, `bottom`, `left`, `right`) and `z_index` stacking.
- **Sizing model:** Border-box sizing. [Flex wrapping](#grid-and-wrapping-flex-containers) is an opt-in container setting (`flex_wrap = true`), independent of text `wrap`.
- **Text wrapping:** `wrap = 'none'` disables word wrapping (soft-wrap by default).
- **Rich text styling:** `spans = {{ text = '...', fg = 'red', bold = true }}` supplies rich text spans.
- **Modals:** `modal = true` traps focus within the active scope. Escape requests a close by default; see [focus and close semantics](#5-interaction-focus--navigation-standards).

---

## 4. Native Widgets Catalog

Widgets use LugoTUI nodes, Lua actions, and retained state. No secondary event loop or external UI framework is involved.

### Primitives & Containers
- `ui.box`: Generic flex container with optional borders (`border = 'single' | 'double' | 'rounded' | 'none'`), `title`, and styling.
- `ui.row`: Flex container with `direction = 'row'`.
- `ui.column`: Flex container with `direction = 'column'`.
- `ui.panel`: Box styled with title and container background.
- `ui.text`: Text display supporting `bind`, `spans`, and `wrap = 'none'`.
- `ui.button`: Clickable button with `text`, `on_click` action name, and focus handling.
- `ui.scroll`: Scrollable container.
- `ui.overlay`: Floating container placed above standard layout flow.

### Checkbox and Switch

`Checkbox("enabled", "Enable feature")` and `Switch("online", "Online")` bind a boolean to the model. Use `.Checked(true)` to supply the initial value when the key does not exist. Pass an empty bind key for local state. Lua uses `ui.checkbox` and `ui.switch` with `bind`, `label`, `checked` and `on_change`.

Space, Enter and a primary click toggle the value. Disabled controls do not accept focus or toggle. The callback receives `{id, value}` (`value` is a boolean); Go also offers `.OnChangeBool` and `.OnChangeBoolErr`. The update and callback commit together: an error rolls back the value, callback mutations and queued events. External model updates repaint without firing `on_change`.

### RadioGroup

`RadioGroup("plan", ChoiceOption{Value: "basic", Label: "Basic"}, ...)` and `ui.radio_group {id="plan", bind="plan", options={"basic", {value="pro", label="Professional", disabled=true}}}` use stable, unique string values. `label` defaults to `value`. Use `.Axis("vertical")` / `axis="vertical"` for Up/Down; the default horizontal layout uses Left/Right. Home/End and a primary click select an enabled option. A missing, invalid or disabled current value displays no selection and does not rewrite the model. Choose an option to update it and invoke `on_change` once with `{id, value}`; external updates do not invoke it.

### Select

`Select("plan", ChoiceOption{Value: "basic", Label: "Basic"}, ...).Filterable(true)` and `ui.select {id="plan", bind="plan", options={"basic", "pro"}, filterable=true}` share the same value and option model as RadioGroup. Enter, Space, Down or a click opens an anchored List outside the parent's clip. When filterable, type directly to search. Up/Down skips disabled options, and Enter or a click chooses an enabled option. Escape and outside clicks dismiss without changing the value. The trigger regains focus; the popup flips and clamps at the terminal edge. `on_change` receives `{id, value}` only when the value changes. A rejected action leaves the old value and the popup open. Missing, invalid and disabled values display the placeholder instead of rewriting model state.

### Tabs

Use `Tabs(Tab("notes", "Notes", ...), Tab("status", "Status", ...)).Active("notes")`. In Lua, use `ui.tabs {id="tabs", active="notes", ui.box {id="notes", label="Notes", ...}, ui.box {id="status", label="Status", ...}}`. A pane's ID is its stable value, and `label` defaults to the ID. Left/Right changes the active pane; use Up/Down with `Axis("vertical")` / `axis="vertical"`. The header follows the selected tab when it overflows. Clicks, Home and End are supported; disabled panes cannot be opened. Missing or disabled values fall back to the first enabled pane without changing the model. `Bind` / `bind` optionally keeps the active ID in the model. User changes send `{id, value}` to `on_change` transactionally. Inactive panes retain widget state but do not paint, receive input or own overlays. Tab from the header enters the active panel; when a model update hides the focused content, focus falls back within the visible scope.

### Split

`Split(left, right).Ratio(0.6).MinSize(4)` makes a horizontal split with a one-cell divider. For stacked panes use `.Axis("vertical")`; `.SplitSize(10)` chooses the first pane's size in cells instead of a ratio. Lua: `ui.split {id="panes", axis="vertical", split_size=10, min_size=4, top, bottom}`. Provide exactly two panes and use either `ratio` or `split_size`. Pane proportions or fixed cell counts survive terminal resize, subject to the available space and the minimum for both panes. If space runs out, the effective minimum drops to half of the remaining cells, rounded down.

Focus the divider with Tab or a primary click, then resize with Left/Right or Up/Down for the corresponding axis. Dragging the divider captures the pointer until release, including outside the pane. Escape or loss of the window/modal scope during a drag restores the starting position; disabled dividers do not resize. Divider state is retained with the Split ID until its axis or sizing declaration changes.

### Divider and Badge

`Divider("Overview")` / `ui.divider {title="Overview"}` draws a horizontal rule with an optional title; `.Axis("vertical")` / `axis="vertical"` turns it upright. The rule remains visible when the title cannot fit. `Badge("Offline", "warn")` / `ui.badge {text="Offline", severity="warn"}` uses the theme's semantic foreground unless an explicit style overrides it. `neutral`, `info`, `success`, `warn` and `error` have distinct marks (`-`, `i`, `+`, `!`, `x`), including in monochrome and at one cell wide. Neither component takes focus by default.

### Sparkline and BarChart

`Sparkline(-2, 0, 4)` / `ui.sparkline {values={-2, 0, 4}}` shows the most recent samples that fit the width. Heights are scaled to the full series; a nonzero constant is a level mark and all zeroes are dots. `BarChart(-2, 0, 4).Labels("Loss", "Flat", "Gain")` / `ui.bar_chart {values={-2, 0, 4}, labels={"Loss", "Flat", "Gain"}}` draws a single series in source order. A zero axis is `|`, with negative bars extending left (`-`) and positive bars right (`+`), even without color. Empty data displays `No data` or `empty_text`. Widths and labels are clipped in terminal cells. Both accept up to 4,096 finite numbers; non-finite samples are rejected before a view or patch commits. Use `.Values(...)` or patch `values` to update the series.

### Dialog and ConfirmDialog

`Dialog("settings", "Settings", body, save, cancel)` / `ui.dialog {id="settings", title="Settings", body=body, actions={save, cancel}}` composes a modal Panel and a footer Row. The same modal layer, dim backdrop, focus trap, close handling and restoration also apply to nested dialogs. Mark an intended default button with `.AutoFocus()` / `auto_focus=true`. This chooses initial focus without taking Enter away from a focused editor. A button marked `.DialogCancel()` / `dialog_cancel=true` requests the same modal close as Escape; `on_close` receives `reason="cancel"` or `"escape"`. Use `OnClose` / `on_close` to update visibility when the app manages the dialog declaratively. A retained view without a close handler uses the standard modal hide behavior.

`ConfirmDialog("confirm", "Review", "Apply changes?", "apply", "cancel")` / `ui.confirm_dialog {id="confirm", title="Review", text="Apply changes?", on_confirm="apply", on_cancel="cancel"}` gives Cancel initial focus and uses the modal activation guard. The stable button IDs are `confirm/cancel` and `confirm/confirm` for this example. A missing confirmation action disables Confirm. Confirmation calls the named action; the action decides whether to close the dialog. A cancel action is optional and handles both the button and Escape. Both constructors produce `panel` nodes in snapshots and on the wire.

### ToastHost and Toast

Mount `ToastHost(Toast("saved-42", "Settings saved", "success").TTL(2500))` inside the view. The Lua equivalent is `ui.toast_host { ui.toast {id="saved-42", text="Settings saved", severity="success", ttl=2500} }`. The host is a transparent, bottom-right stack in the `toast` layer. It accepts up to eight toast children, in declaration order, and never takes focus or draws above a critical modal. Empty space in the stack does not capture the mouse.

`ttl` is in milliseconds, defaults to `3000`, and accepts `0` for a notification that stays until clicked or removed. A primary click dismisses the row; `disabled=true` disables that gesture. Expiry uses the program's clock and does not keep the ticker active after the last timed toast disappears. IDs identify notification instances: a rerender with the same ID and TTL does not restart a dismissed or expired toast. Use a fresh ID for a new notification, or change the TTL explicitly to start a new lifetime.

### CommandPalette

`CommandPalette("commands", NewKeyBinding([]string{"Ctrl+S"}, "save", "Save changes").WithCategory("File"))` uses the same `KeyBinding` values as `HelpFromBindings`. With no explicit bindings, it reads the runtime key registry, including `SetKeyBindingEnabled` updates. Lua uses `ui.command_palette {id="commands", keys={ui.key {keys={"Ctrl+S"}, action="save", help="Save changes", category="File"}}}` and the same default to registered bindings when the palette's `keys` prop is omitted. A descriptor may omit its shortcut list in a palette. `help` is the label; `enabled = false` disables that entry. Use `.Title(...)` / `title` for a custom heading. The first 256 bindings are considered; duplicate action names take the first binding. An explicit `keys` list supplies metadata only; it does not create global shortcuts.

The palette is a Dialog with an AlwaysFilter Rich List. Type or paste to search labels, actions, groups and shortcuts. Arrow keys skip disabled entries; Enter or mouse activates an available action using the normal widget command pipeline. Actions can close the palette or leave it open. Escape dismisses it even with a nonempty query and restores the preceding focus. The list retains its query unless the app resets it. Go/Lua actions and an explicitly enabled host fallback determine availability; ordinary command guards still apply at dispatch.

### Tooltip

`Tooltip("send_hint", "send", "Send the current draft").TooltipDelay(350)` and `ui.tooltip {id="send_hint", text="Send the current draft", anchor={target="send"}, delay=350}` show a hint when the target widget is hovered or receives keyboard focus. Put the tooltip in the same scope as its target. It defaults to placement below the target with the usual anchor flip/clamp. The tooltip never takes focus and mouse events pass through it.

`delay` defaults to 350 ms. Optional `.TTL(ms)` / `ttl` dismisses after that many milliseconds past the delay; `0` (the default) leaves it visible until the pointer and focus leave the target or Escape is pressed. Both intervals use the program clock. Scroll or resize that moves the target invalidates its old tooltip placement: keyboard focus can rearm the delay, but hover requires a fresh pointer event. Hidden, disabled, clipped-out or removed targets do not show hints.

### Form

```go
Form(
    Input("name").SetID("name").Required(true),
    FieldError("name"),
    Input("secret").SetID("secret").Echo("password").Required(true),
    FieldError("secret"),
    FormSummary(),
    Row(FormSubmit("Save"), FormCancel("Cancel")),
).SetID("profile").Gap(1).OnSubmit("save").OnCancel("cancel")
```

```lua
ui.form { id="profile", gap=1, on_submit="save", on_cancel="cancel",
  ui.input {id="name", bind="name", required=true},
  ui.text {field_error="name"},
  ui.input {id="secret", bind="secret", echo="password", required=true},
  ui.text {field_error="secret"},
  ui.text {form_summary=true},
  ui.row {
    ui.button {id="save_button", text="Save", form_action="submit"},
    ui.button {id="cancel_button", text="Cancel", form_action="cancel"},
  },
}
```

The nearest form owns its buttons and visible, enabled bound fields. Nested forms are independent. `required` checks non-blank Input/Textarea, true Checkbox/Switch, or an enabled RadioGroup/Select choice. Editors also honor `validation_pattern` / `validation_error`. Submit via a form button with Enter, Space or mouse; it either invokes `on_submit` once or shows the per-field messages and summary, then focuses the first invalid focusable field. Reports are displayed only while their field configuration and bound values match. Cancel clears the report and pending validation without changing bound values; use `on_cancel` if the app should reset them. Both callbacks receive only the form `id`; trusted handlers read bound values from the runtime. For masked fields the report uses `Invalid value` instead of caller-provided details, and submit/cancel failures from a form containing a masked editor have a redacted diagnostic.

For asynchronous validation call `rt.BeginFormValidation("profile")` and carry the returned ticket through an existing task or staged effect. On the runtime owner, call `rt.ApplyFormValidation("profile", ticket, map[string]string{"name": "Already used"})`. The Lua action equivalents are `ui.begin_form_validation("profile")` and `ui.apply_form_validation("profile", ticket, {name="Already used"})`. A ticket is single-use, starts from the current committed revision (the action's resulting revision when issued in an action), and is superseded by a newer request. A different revision, form snapshot or cancelled request returns `false` without changing UI state. This is conservative: an unrelated commit also makes a ticket stale, so issue a new request if needed. An empty map clears the report; a validation result never auto-submits the form.

The [workbench example](../examples/workbench/app.lua) combines a multiline composer, command palette and profile form. Run `go run ./cmd/lugotui --app examples/workbench/app.lua`. Use F2 to open the palette, search for `Edit profile` or `F3`, then press Enter. Saving an empty profile focuses the name field; enter a name and choose Save to return to the composer.

### Collections
- **`ui.table`:** Data table with [flexible columns, sorting and multiple selection](#table).
- **`ui.tree`:** Hierarchical tree with [lazy expansion, filtering and custom icons](#tree).
- **`ui.list`:** Plain or grouped list with [rich items, fuzzy filtering and status messages](#rich-list).
- **`ui.viewport`:** Scrollable text view with Vim bindings (`j` / `k`, `d` / `u`, `g` / `G`, `h` / `l`). Supports `soft_wrap`, `show_line_numbers`, and `highlights`.
- **`ui.virtual_list`:** [Virtual collection](#virtuallist) with lazy row templates and stable scroll anchors.

### Viewport

`Viewport(text, highlights...)` and `ui.viewport` share the same behavior. Bind `text` to a model string to stream content. `HighlightSpan{Start, End}` (Lua `{start=..., ["end"]=...}`) is a one-based, inclusive range of grapheme clusters, counting hard newlines as one cluster. Highlights reverse the inherited widget style. Line numbers count hard lines, not wrapped rows.

`StickyBottom(true)` / `sticky_bottom=true` starts at the end and follows appends while at the end. Scrolling up pauses following; reaching the end resumes it. Reflow preserves the logical line and grapheme at the top, to the nearest wrapped row, while reading above the end. `ShowScrollbar(true)` / `show_scrollbar=true` reserves a vertical rail; Lua or `.Prop("show_scrollbar", "auto")` reserves it only when needed. Main-body scroll works with keyboard and mouse; clicking the rail jumps to a relative position. `ScrollX(n)` / `scroll_x=n` sets the initial horizontal offset in cells when unwrapped. The existing `ScrollTo`, `ScrollToBottom`, and `IsAtBottom` methods (Lua `ui.scroll_to`, `ui.scroll_to_bottom`, `ui.is_at_bottom`) accept a Viewport ID.

Mouse drag selects text by default; use `Selectable(false)` / `selectable=false` to opt out. `CopyOnSelect(true)` / `copy_on_select=true` copies on release; `Ctrl+C` copies through the configured clipboard when not reserved by the application. Copies preserve graphemes and hard line breaks (CRLF becomes LF), not soft wraps. Resize keeps the logical selection. Replacing content clears it; appends keep ranges on unchanged lines. Plain `Text` still requires opt-in selection.

#### Styled documents

In Go, `NewStyledDocument(lines ...StyledLine)` takes hard lines of `StyledSpan{Text, Style}` and returns an immutable document. Each span must be valid UTF-8 without line breaks or terminal controls (tabs are allowed). Input widths are ignored; the zero document is one empty line. `PlainText()` preserves the text, tabs, and hard newlines.

`WrapStyledLines(document, width)` returns independently editable visual rows; a width of `0` or less disables soft wrapping. Width is in terminal columns. A grapheme wider than the requested width is kept whole on a row. If a style boundary falls inside a grapheme, the grapheme takes the style of its first byte. Tabs advance to the next four-column stop in the hard line; wrapped spans use spaces for display, without changing the document or the copied text.

`ParseANSI(input)` converts untrusted ANSI text to a styled document. It accepts at most 1 MiB of input and interprets at most 4 KiB of payload per sequence. SGR supports standard and bright colors, indexed and RGB colors (semicolon and colon forms), bold, dim, italic, underline, reverse, strike, and resets. OSC8 opens and closes link metadata independently of SGR. Only absolute HTTP(S) targets with a host, no credentials, and no whitespace, bidi overrides, or control characters are kept (up to 2,048 bytes). Other control sequences, including OSC52, are discarded, as are incomplete sequences and malformed UTF-8 bytes. Tabs and newlines remain text; carriage returns do not move the cursor.

#### RichView

```go
doc, err := tui.ParseANSI("\x1b[1;32mOK\x1b[0m\tёж 👩‍💻")
if err != nil {
    return err
}
view := tui.RichView(doc).SetID("log").SoftWrap(true).StickyBottom(true)
```

```lua
local doc = ui.parse_ansi("\027[1;32mOK\027[0m\tёж 👩‍💻")
return {view=ui.viewport{id="log", document=doc, soft_wrap=true, sticky_bottom=true}}
```

To render Go `[]StyledLine`, pass `lines...` to `NewStyledDocument` and give the resulting document to `RichView`. The Lua literal form is `ui.styled_document { {spans={{text="OK", style={fg="2", bold=true}}, {text=" tail"}}} }`. It returns an opaque immutable document, not a model value; Lua literal tables use the normal table and text limits.

RichView is a Viewport with a `document` property. The document takes precedence over `text` and `bind`. To replace it, patch `document` with a new immutable value (`rt.Patch` / `ui.patch`). Build or parse the document once per update, outside the frame path. The Viewport paints only visible rows and reuses geometry when styles alone change, and finished hard-line geometry when the text grows by appending. `ParseANSI` is a one-shot parser, not an incremental stream decoder.

Selection and the clipboard use the same logical graphemes as wrapping, preserving tabs and hard newlines without escape codes, link targets, or line numbers. Links come only from sanitized document spans. They are display metadata, never an application action; if the terminal does not support OSC8, the label and other styling remain visible without a link.

#### Markdown

`tui.ParseMarkdown(source, tui.MarkdownOptions{Width: 60, Theme: theme})` and `ui.parse_markdown(source, 60)` return styled documents for `RichView` / `ui.viewport`. The width is optional and fits tables to the available content columns when possible; the viewport handles ordinary soft wrapping. In Lua, pass `{width = 60, theme = theme}` instead of the width alone to use a custom syntax palette for fenced code.

The renderer supports CommonMark and GFM tables, task lists, strikethrough, and autolinks. Fences share CodeBlock's syntax highlighter and control-sequence filtering. Raw HTML is not rendered; images become `[image: alt text]` and are never fetched. Links use the same HTTP(S)-only policy as `ParseANSI`. Input and styled output are limited to 1 MiB, nesting to 32 levels, and tables to 32 columns and 1,024 body rows.

To stream a document in Go, keep a zero-value `tui.MarkdownStream` on the runtime owner. In an action:

```go
if err := stream.Append(chunk); err != nil {
    return err
}
doc, err := stream.Document(tui.MarkdownOptions{Width: contentWidth, Theme: rt.Theme()})
if err != nil {
    return err
}
return rt.Patch("markdown", map[string]any{"document": doc})
```

In Lua, a host can send `chunk` events with `text` and a `finish` event when the response ends:

```lua
local stream = ui.markdown_stream()
local function publish()
    ui.patch("markdown", {document=stream:document()})
end
return {
    view=ui.viewport{id="markdown", document=stream:document(),
                    soft_wrap=true, sticky_bottom=true},
    actions={
        chunk=function(event) stream:append(event.text); publish() end,
        finish=function() stream:finalize(); publish() end,
    },
}
```

`Source()` / `:source()` returns all accepted source bytes, including any tail not yet visible. `Finalize()` / `:finalize()` flushes that tail, is idempotent and produces the same styled content as a one-shot parse with the same options. `SetText(full)` / `:set_text(full)` replaces the source and reopens the stream. Treat the stream as mutable and use it serially; published documents remain immutable. Failed Lua actions roll back stream mutations together with widget patches.

Confirmed independent fragments stay cached. Late link definitions can restyle earlier fragments; a large unfinished fragment (over 2 KiB) refreshes in batches rather than on every append. Pass the new width to `Document` / `:document(width)` if tables must reflow after resize, and republish the returned snapshot. Sticky bottom and selection follow the RichView rules; clipboard copy returns displayed plain text, not Markdown source. For a Go `VirtualList` of text previews, `BlockCount()` and zero-based `Block(index, options...)` expose fragments, including the active tail. `MarkdownBlock.ID` is the starting source byte offset within that source generation; `Stable` means the fragment's boundaries are confirmed, not that its link styles can never change.

#### Syntax highlighting

`NewSyntaxHighlighter(language)` returns a lightweight `SyntaxHighlighter` for Go, Lua, JSON, YAML, Bash, Python, JavaScript, TypeScript, SQL, or unified diff. Names are case-insensitive and common short aliases such as `yml`, `py`, `js`, and `ts` work. An unknown name produces no tokens.

`Highlight(source, yield)` calls `yield(SyntaxToken{Start, End, Kind})` with ordered, non-overlapping UTF-8 byte ranges `[Start, End)` and stops when `yield` returns false. Unstyled gaps are omitted. Custom Go highlighters implement this same interface and must not retain the callback. `token.Kind.Style(theme)` maps kinds to the existing syntax and diff theme tokens. The built-ins operate on the whole source so multiline literals and comments can cross lines. They do not validate the language grammar or perform semantic analysis.

#### CodeBlock

```go
tui.CodeBlock("package main\n\nfunc main() {}\n", "go").SetID("source").
    ShowLineNumbers(true).HighlightLines(3).SoftWrap(true)
```

```lua
ui.code_block {
  id = "source", text = "package main\n\nfunc main() {}\n", language = "go",
  show_line_numbers = true, highlight_lines = {3}, soft_wrap = true,
}
```

CodeBlock is a Viewport with a `language` label (use `""` for plain). The header stays above the scroll area and is hidden when only one content row fits. `highlight_lines` uses one-based hard line numbers; both the highlight and numbering follow soft wraps. Use Viewport navigation (`j`/`k`, arrows, PageUp/Down, Home/End) and horizontal scrolling when wrapping is off. The `text` source can be replaced or bound to a model string, subject to the existing 1 MiB UI text budget. Built-in lexical ranges are cached by source and language; theme and size changes reuse them. An explicit styled `document` takes precedence and can supply an application's custom highlighting instead.

With focus, `c` copies the entire source through the application clipboard; dragging selects a range as in Viewport. Headers, gutters and soft line breaks are never copied. Printable UTF-8, tabs, LF and CRLF are preserved; terminal escapes (including SGR and OSC8), other control bytes and malformed UTF-8 are removed from raw code before lexing, painting and copying.

#### DiffView

```go
tui.DiffView(unifiedPatch).SetID("diff").DiffMode("auto").ShowScrollbar(true)
```

```lua
return {view=ui.diff_view{id="diff", text=patch, diff_mode="auto", show_scrollbar=true}}
```

DiffView takes unified diff **text**, not paths or commands. It defaults to soft wrap and old/new line numbers. `unified` always uses one pane. `auto` uses two panes from 72 usable columns; `side_by_side` requests them from 24 columns, provided both gutters leave space for content. Use `SoftWrap(false)` / `soft_wrap=false` to pan the panes together instead of wrapping. File and hunk headers and the missing-newline marker span the full width. Unrecognized lines remain visible as plain text; binary patches show their marker rather than encoded payload.

The current terminal theme supplies diff colors. In contiguous removal/addition runs, paired lines get bold underlines on changed tokens without splitting visible graphemes. The comparison is limited to 2,048 bytes and 64 tokens on either side, and 1,048,576 combined bytes and comparison cells per document. Pairs beyond the budget retain line colors without intraline marks.

Use `n` / `p` or the two-key chords `] c` / `[ c` to jump between hunk headings. `Space` toggles the targeted hunk after a jump, or the hunk at the top of the viewport. `z` toggles long context runs, keeping the first and last two lines of a run with at least six lines. `CollapseContext(true)` / `collapse_context=true` starts with context collapsed. Fold state persists through resize and is reset on source replacement.

The `c` key copies the full sanitized unified source, including folded lines and binary patch records hidden from the display. Drag selection addresses that same source, also in two-pane mode: its endpoints bound a unified range, not a rectangle. Numbers, fold labels, split separators and soft wraps are display-only. The same 1 MiB text budget and control-sequence filtering as CodeBlock apply.

### VirtualList

```go
tui.VirtualList(50_000, func(i, width int) *tui.Node {
    return tui.Textf("Message %d", i+1).Wrap(true)
}).SetID("history").EstimateHeight(2).Overscan(3).StickyBottom(true).ShowScrollbar(true)
```

```lua
ui.virtual_list {
  id = "history", source = "messages", estimate_height = 2, overscan = 3,
  sticky_bottom = true, show_scrollbar = "auto", empty_text = "No messages",
  render_item = function(i, width, item)
    return ui.text {text = item.text, wrap = "word"}
  end,
}
```

- The list needs an ID. It reads `source`, inline `items` (`.Items` / `.ListItems` in Go), or `count`, in that order. A missing source is empty. Strings and count-only items have positional identity. For prepend and reorder, use records `{id, text, ...}` with unique IDs; `text` is optional if the template supplies it. Plain strings and the record text are drawn as wrapped text when there is no template. The item limit is 100,000, separate from the UI node limit; inline and model data retain the 1 MiB budget.
- The default estimated height is 1 cell. `EstimateHeight` / `estimate_height` seeds unknown heights; the widget measures the materialized rows at the usable width. `ItemHeight` / `item_height` instead fixes the height and skips dynamic measurement. Heights are capped at 10,000 cells; a row taller than the viewport is clipped, not stretched. `Overscan` / `overscan` specifies extra items on each side (default 2, 0–32), subject to the shared node and text limits.
- The top item's ID and its in-row cell offset keep the reading position when heights, width or data change. If the ID is removed, the list uses the nearest valid ordinal. Width changes invalidate widths and measurements; append and prepend may reuse unaffected rows. Use `ItemVersion` / `item_version` to invalidate templates and measurements that depend on data outside the item or on changed renderer inputs. `StickyBottom` / `sticky_bottom` follows while at the end, not while reading above it. The scrollbar accepts `true` or `"auto"`; click the rail to seek. `ScrollTo` is in cells; `ScrollToIndex` is zero-based in Go, `ui.scroll_to_index` is one-based in Lua. The index is validated against the committed data.
- Go callbacks receive `(index, width)` with a zero-based index; Lua receives `(index, width, item)` with a one-based index and the source item, or `nil` in count mode. The returned view is passive (text, containers, or a Go Canvas). It cannot bind, take focus, handle events, or create anchors or overlays outside the row. Lua templates run with a shared preparation deadline, no UI writes, and restored Lua globals/upvalues. Bad templates produce `Item unavailable` and a diagnostic. Renderers should be side-effect-free: they may be called again after eviction, resize or invalidation.
- Up/Down or `j`/`k`, Home/End and PageUp/PageDown navigate; the wheel scrolls without moving the selection. The list owns focus, not its rendered row nodes. Eviction retains the logical selection even offscreen; Enter activates that ID, and navigation reveals the next selection. If the ID is missing, Enter does nothing until it returns or the user picks another row. `on_select` (Enter or row click) and `on_change` (keyboard selection change) get `id`, one-based source `index`, `item_id` (empty for positional items), and raw `value` (nil in count mode).

#### Rich List

```go
tui.RichList(tui.ListItem{
    ID: "kyiv", Text: "Київ", Description: "Capital", Detail: "UA",
    Group: "Cities", SearchTerms: []string{"Kyiv"}, Boost: 4, Value: "UA-30",
}).SetID("cities").AlwaysFilter(true).EmptyText("No cities found").OnHighlight("preview").OnSelect("open")
```

```lua
ui.list {
  id = "cities", always_filter = true, empty_text = "No cities found",
  on_highlight = "preview", on_select = "open",
  items = {{ id = "kyiv", text = "Київ", description = "Capital", detail = "UA",
    group = "Cities", search_terms = {"Kyiv"}, boost = 4, value = "UA-30" }}
}
```

- Strings and legacy item objects still work. `Source(key)` / `source` can read an array from the model, including Go `[]tui.ListItem`. Use a unique, non-empty item ID to preserve the highlight across reorder and replacement. If that ID is temporarily missing or disabled, Enter does not submit another item. The highlight returns when the same enabled ID reappears; an explicit navigation or filter change can choose another item.
- `Filterable(true)` / `filterable` opens the query with `/`; Enter or Escape leaves query editing. `AlwaysFilter(true)` / `always_filter` accepts typing and clipboard paste without `/`; Enter activates, Escape clears a non-empty query. Matching is case-insensitive over Unicode text, description and `search_terms`. Positive `boost` improves rank among matches; ties retain source order. Groups follow first appearance in the ranked results. Headers and disabled items are skipped by navigation and cannot be activated.
- `.Loading(true)` / `loading` or `.ErrorText(message)` / `error_text` replaces the rows and blocks activation. Error text takes precedence; `.EmptyText(message)` / `empty_text` is used when no items match. On narrow terminals the main label has priority over `detail`.
- `OnHighlight` / `on_highlight` fires on user-driven changes of the highlighted item, not on paint or passive model updates. `OnHighlightItem(func(index int, value any))` is the typed Go helper. Activation and highlight callbacks include `item_id` for an item with an ID; `index` is the original one-based source index. With an explicit item `value` the callbacks receive that value; otherwise they receive the legacy item. `on_highlight` includes `query` and supersedes the legacy movement form of `on_change`; query edits still send `on_change`.

#### Table

```go
tui.RichTable([]tui.TableColumnSpec{
    {Title: "Name", Width: "auto"}, {Title: "Notes", Width: "1fr"},
}, []tui.TableRow{
    {ID: "kyiv", Cells: []any{"Київ", "Capital"}},
}).SetID("cities").Sortable(true).SortColumn(1).MultiSelect(true).OnSelect("open")
```

```lua
ui.table {
  id = "cities", sortable = true, sort_column = 1, multi_select = true, on_select = "open",
  columns = {{title = "Name", width = "auto"}, {title = "Notes", width = "1fr"}},
  rows = {{id = "kyiv", cells = {"Київ", "Capital"}}}
}
```

- Widths are positive integer cells, percentages of the available column viewport, `auto` (widest cell or heading), or positive fractions such as `1fr` of the remaining width. An omitted width in a new column spec means `auto`. Cells can be text or `{text, align, fg, bg, bold}` objects; `align` accepts `left`, `center`, and `right`. The legacy Go `Table([]TableColumn, [][]string)` and Lua row arrays still work.
- `SortColumn` / `sort_column` is one-based (`0` for source order); `SortDesc(true)` / `sort_desc` sets descending order. `Sortable(true)` / `sortable` lets users sort by clicking a header, toggle direction with `s`, or switch columns with `Alt+Left`/`Alt+Right`. Sorting compares Unicode lowercase text, not numbers; equal keys retain source order in either direction. Arrow keys or `j`/`k` navigate rows; `Left`/`Right` or a horizontal wheel scroll the columns. `‹`/`›` indicate hidden columns. `EmptyText` / `empty_text` replaces the default `No rows`.
- Prefer unique IDs in row objects, including rows supplied by `Source(key)` / `source` (Go `[]tui.TableRow` or Lua row objects). A highlighted ID survives sorting and data replacement; Enter does not submit a different row if that ID is temporarily missing. For `MultiSelect(true)` / `multi_select`, Space, Ctrl-click or a click in the mark gutter toggles a row mark without activating it. The separate marks survive reorder by ID; rows without IDs keep marks only for the same source array.
- `on_select` (Enter or ordinary row click) and `on_change` (highlight movement) keep the original one-based source `index` and raw row `value`, adding `row_id` for ID rows. With multiple selection they also provide `selected_ids` and `selected_indices` for marked rows present in the current source, in source order. The highlight is independent of the marks.

#### Tree

```go
tui.RichTree(tui.TreeItemSpec{ID: "logs", Text: "Logs", Lazy: true, Icon: "📁"}).
    SetID("browser").Source("branches").Filterable(true).OnExpand("load_children")
```

```lua
ui.tree {
  id = "browser", source = "branches", filterable = true, on_expand = "load_children",
  items = {{id = "logs", text = "Logs", lazy = true, icon = "📁"}}
}
```

- IDs must be unique across the whole tree. An item's `expanded` sets its initial expansion; after user input the explicit expansion and highlight are retained by ID across source replacements. A temporarily absent highlighted node cannot activate another node. Go `Tree(...TreeItem)` is unchanged. Use `RichTree` / `.TreeItems` for inline items or `[]tui.TreeItemSpec` as model data with `Source(key)`; Lua uses nested item objects with `children`. `ShowIcons(false)` / `show_icons = false` hides item icons without hiding disclosure glyphs. `open_char`, `close_char` and `branch_indent` configure the disclosure and indentation.
- Right expands a branch or enters its first visible child; Left collapses or moves to the parent. Space and a click on the disclosure toggle expansion. Up/Down or `j`/`k` move the highlight; Enter or a label click activates. `on_select`, `on_change` and `on_expand` receive `{id, item_id, index, value}`: `id` is the widget ID, `index` is one-based in visible preorder, `value` is the item object.
- `OnExpand` / `on_expand` runs only when the user opens a `lazy` item that has no children. A successful request is issued once per opening, even if children are still pending. A failed action leaves the branch closed so the user can retry. A lazy placeholder without children starts closed even with `expanded = true`. An action can add children by updating the model source with the same parent ID (Go `Set`, Lua `ui.set`). Use existing tasks for asynchronous work; filtering, redraw and resize never request data. Go also provides `OnExpandItem` and `OnExpandItemErr` callbacks.
- With `Filterable(true)` / `filterable`, `/` or a click in the query row starts editing. Enter ends editing; Escape clears the query. Matching is case-insensitive and retains ancestors of matching labels, including paths through collapsed nodes. These temporary paths do not change retained expansion; clearing the query restores the previous highlight unless the user navigated the results or clicked a node. `EmptyText` / `empty_text` replaces `No nodes` for an empty tree or no matches. Malformed model data renders `Invalid tree data` and cannot activate rows.

### Motion & Indicators
- **`ui.cursor`:** Configurable blinking, static, or hidden cursor modes with customizable blink rates.
- **`ui.spinner`:** Animated spinner supporting 12 built-in presets (`line`, `dot`, `mini_dot`, `jump`, `pulse`, `points`, `globe`, `moon`, `monkey`, `meter`, `hamburger`, `ellipsis`) or custom `frames`, with `interval` in milliseconds.
- **`ui.progress`:** Progress bar with `percent` between `0` and `1`, optional animation, `percent_format`, and a two-color `gradient = { 'from_color', 'to_color' }` array.
- **`ui.paginator`:** Pagination control with zero-based `page`, `per_page`, `total`, display modes (`mode = 'numeric'` or `'dots'`), and Vim keys (`h` / `l`).

### Time Widgets
- **`ui.timer`:** Countdown timer counting down from `duration` in milliseconds, invoking `on_timeout` once.
- **`ui.stopwatch`:** Elapsed time counter counting up.
- *Common timer features:* Both support `running`, numeric `reset_key`, Space to pause/resume, and `r` to reset.

### Editors & Inputs
- **`ui.input` / `ui.textinput`:** Single-line text editor supporting `prompt`, `placeholder`, grapheme-based `char_limit`, suggestions, `cursor_mode`, and `validation_pattern`. Validation failures report an `error` string in callbacks without silently rejecting edits. `echo = 'password'` masks text; `echo = 'none'` hides text.
- **`ui.textarea`:** Multi-line text editor with `line_numbers`, full grapheme navigation, and multiline editing.

### Keybindings & Help
- **`ui.help`:** Interactive help overlay displaying configured key bindings: `keys = { ui.key { keys = { 'x' }, help = 'Example', action = 'example' } }`. Each help entry needs 1–32 key names. Supports expanded help (`full = true`, toggled with `?`). Entries with `enabled = false` do not execute.

### Filesystem Controls
- **`ui.filepicker`:** Renders host-supplied filesystem entries passed via `items` or `source`. Displays human-readable file sizes (`show_size`) and permission bits (`show_permissions`). Directory navigation triggers `on_navigate`; Lua code receives no direct filesystem access.

---

## 5. Interaction, Focus & Navigation Standards

- **ID stability:** Stateful widgets require stable `id` properties across reloads.
- **Overlay priority:** Promoted overlays (`portal`, `layer`, or an anchor) paint above the regular tree, ordered by layer (`base` < `popup` < `dialog` < `toast` < `critical`), then `z_index`, then stable traversal order. Promotion keeps the logical parent. A stock popup or tooltip owned by a dialog stays with that dialog's layer when it would otherwise be below it. Hit testing follows the stack from front to back; passive tooltips pass through. Assign a confirmation to `critical` when it must appear above notifications.
- **Top modal:** The frontmost visible modal establishes the active focus scope. Tab/Shift+Tab, directional navigation and keymaps stay in it; covered content does not receive the modal's input. When the top scope closes, restore the previously focused eligible widget in the underlying scope, falling back to an eligible target there if needed. A stale focus ID is not enough to restore an unmounted or disabled widget.
- **Close requests:** Unconsumed Escape with `close_on_esc` enabled requests closure of the active modal only. `OnClose` / `on_close` receives `{ id, reason }`, not an automatic hide after the callback; the action decides visibility. Retained modals without a close action can hide themselves. In reactive views provide a close action that updates the model. Failed close actions keep committed visibility and focus.
- **Backdrop gestures:** `CloseOnBackdrop(true)` / `close_on_backdrop = true` requests closure with `reason = "backdrop"`. The press and release must both be outside the visible clip of the same top modal; its border is inside. Overlays above the modal still receive their own clicks. `OnBackdropClick` / `on_backdrop_click` runs even without automatic closing; if both callbacks are configured, it runs before `on_close` in the same transaction. Both receive `{ id, reason }` and share the close latch with Escape.
- **Approval dialogs:** `GuardActivation(true)` / `guard_activation = true` prevents Enter, Space and paste (including Ctrl+V) until the modal has been painted and 150 ms have passed since opening. `ArmDelay(ms)` / `arm_delay` overrides the delay; a positive delay enables the guard on its own. Tab and Escape are not suppressed. A custom renderer must call `Runtime.Draw` to satisfy the paint condition.
- **Widget focus lifecycle:** `OnBlur` / `on_blur` runs before `OnFocus` / `on_focus`, as separate actions with `OriginFocus` and `{ id, focus }` (`focus` is the currently focused ID). Notifications follow the committed owner event; redraw, a rolled-back focus change and terminal focus loss don't emit widget notifications. When the old widget is hidden, removed or replaced by a different type, blur uses its pre-commit handler. A callback can change focus; feedback is capped at eight transitions per event and reported as an error.
- **Initial focus:** `AutoFocus()` / `auto_focus = true` picks the first newly mounted, visible, enabled focusable target in the active scope. Showing a previously hidden subtree or replacing a node with a different type counts as a new mount; redraws and same-ID, same-type updates do not. An explicit focus intent takes precedence. Closing an upper modal restores the lower scope's previous focus rather than rerunning its autofocus.
- **Scroll containers:** `StickyBottom(true)` / `sticky_bottom = true` starts at the bottom, follows it while there, and stops following when the user scrolls up. Reaching the bottom resumes following. `ShowScrollbar(true)` / `show_scrollbar = true` always reserves a column when available; `"auto"` reserves it when measuring with that column reserved predicts overflow and leaves room for content. `OverflowX(true)` / `overflow_x = true` enables horizontal offsets; `ScrollX(x)` / `scroll_x` sets a declarative offset. A focused scroll container accepts horizontal arrows and vertical navigation; nested scroll containers pass wheel movement up when they cannot move.
- **Scroll intents:** `rt.ScrollTo(id, y)` or `rt.ScrollTo(id, x, y)`, `rt.ScrollToBottom(id)`, and `rt.IsAtBottom(id)` have Lua equivalents `ui.scroll_to`, `ui.scroll_to_bottom`, and `ui.is_at_bottom`. Offsets are zero-based cells, clamped to the next layout's scroll extent. An intent in an action or batch takes effect only after a successful commit; an invalid target in the final tree rejects the transaction. `IsAtBottom` reads the last completed layout and is false before the container is measured.
- **Anchored overlays:** `node.AnchorTo("trigger", tui.AnchorBelow).AnchorOffset(1, 0)` or `anchor = { target = "trigger", placement = "below", offset_x = 1 }` places a node relative to the visible portion of a target after scrolling. Supported placements are `above`, `below` (default), `left`, `right`, and `cursor`. The popup layer is the default; `Layer` / `layer` overrides it. `AnchorFlip(false)` and `AnchorClamp(false)` (Lua `flip = false`, `clamp = false`) opt out of fitting the overlay into the viewport. The root cannot be anchored. Targets can be absent, but neither an anchored subtree nor its descendants can serve as anchor targets. A hidden, clipped or missing target removes its overlay from paint, hit testing and focus without changing the model.
- **Indexing convention:** Collections use **1-based** `index` in selection callbacks; paginator `page` is **0-based**.
- **Collection callbacks:**
  - `on_select`: Triggered when an item or row is activated (e.g. `Enter` key or direct mouse click). Payload: `{ id = "<node_id>", index = <1-based index>, value = <item/row value> }`.
  - `on_change`: Triggered when active item/row selection changes via keyboard arrows, Vim keys (`j`/`k`/`g`/`G`), or mouse click/wheel. Payload: `{ id = "<node_id>", index = <1-based index>, value = <item/row value> }`.
  - In `ui.list` with `filterable = true`, filter query changes trigger `on_change` with `{ id = "<node_id>", query = "<query>", value = "<query>" }` (distinguished by the presence of `query` rather than `index`).
- **Time advancement:** Embedders must call `Tick(time.Time)` from the runtime owner loop while `NeedsTick()` is true. The managed runner handles ticks automatically; `Draw` alone does not advance time.
- **Directional Navigation:**
  - `nav_up`, `nav_down`, `nav_left`, `nav_right`: Explicit target node `id` for arrow key navigation (or `'none'` to disable navigation in that direction).
  - `nav = { up = '...', down = '...', left = '...', right = '...' }`: Structured table alternative.
- **2D Spatial Navigation:**
  - Buttons automatically navigate to adjacent widgets using 2D edge distance projection on all arrow keys.
  - `spatial_nav = true`: Opt-in on any node or globally in the root spec table (`return { spatial_nav = true, ... }`).
  - On `ui.input`: `spatial_nav = true` allows `Up` and `Down` arrow keys to jump to vertically adjacent widgets while preserving cursor movement on `Left` and `Right`.
  - On `ui.table` and `ui.list`: `spatial_nav = true` allows `Left` and `Right` arrow keys to jump to adjacent panels while preserving row selection on `Up` and `Down`.
- **Node-level Keymaps & Interception:**
  - `keymap = { ['Space'] = 'action', ['i'] = 'install' }`: Widget-specific keyboard shortcuts active while the widget has focus.
  - `on_key = 'action'`: Intercepts keystrokes on the focused node, passing `{ id, key, rune, ctrl, alt, shift, focus }` in the event payload.
- **Hierarchical Key Event Bubbling:**
  - When a keystroke is not consumed by the focused widget, it bubbles upward through ancestor containers (`Node` -> `Parent` -> `Grandparent` -> `Root/Modal`).
  - Keymaps attached to parent containers (`Column(...).KeyDo("ctrl+s", fn)` or `ui.column{ keymap = { ... } }`) catch unhandled hotkeys from their children.
- **Managed runner defaults:**
  - `Tab` / `Shift+Tab`: Move focus forward / backward.
  - `F5`: Manual reload trigger.
  - `Ctrl+Q` / `Ctrl+C`: Quit application. Use `AppReservedKeys()` to leave Ctrl+C to the app.
  - No global palette or scratchpad shortcut is installed. Register app actions explicitly with `WithKeyBindings` or a scoped keymap. `WithLeader("F3", time.Second)` and a binding for `"F3 r"` are used in [Harbor Log](../examples/reference/view.go); `PendingChord()` / `ui.pending_chord()` reports the prefix while waiting.
  - Mouse: Click to focus/select, wheel scroll, drag selection (requires terminal mouse reporting).
