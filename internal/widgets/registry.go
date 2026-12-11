package widgets

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
)

type PrimitiveFlagWriter interface {
	SetPrimitiveFlag(ctx *Context, id, key string, value bool, next state.PrimitiveState) func()
}

type WidgetCommand struct {
	core.Command
	Control  *Node
	Property string
	Value    any
}

type Context struct {
	BackdropClick     func(id string) error
	Root              *Node
	Nodes             map[string]*Node
	Overlays          *OverlayIndex
	State             map[string]*state.WidgetState
	Data              map[string]any
	Theme             core.Theme
	Focus             string
	Hovered           string
	Selection         core.SelectionState
	SelectionSource   TextSelectionSource
	CopyOnSelect      bool
	Revision          uint64
	AnimationRevision uint64
	LayoutDirty       bool
	Inline            bool
	WindowUnfocused   bool
	Capabilities      terminal.CapabilityProfile
	Clipboard         terminal.Clipboard
	Clock             core.Clock
	RequestPaste      func(targetID string) error
	Command           func(cmd WidgetCommand) error
	Action            func(name string, payload map[string]any) error
	Changed           func(n *Node, s *state.WidgetState) error
	PrimitiveFlags    PrimitiveFlagWriter
}

func (c *Context) Text(n *Node) string {
	if doc, ok := RichViewportDocument(n); ok {
		return doc.PlainText()
	}
	if n.Cache.FormDisplay {
		return n.Cache.LayoutText
	}
	if key := Str(n, "bind", ""); key != "" {
		if value, ok := c.Data[key].(string); ok {
			return value
		}
	}
	return Str(n, "text", "")
}

func (c *Context) Items(n *Node) []any {
	if n.Cache.PopupOwner != "" {
		if owner := c.Nodes[n.Cache.PopupOwner]; owner != nil {
			return SelectItems(owner)
		}
	}
	if IsPaletteList(n) {
		if provider, ok := c.PrimitiveFlags.(interface{ PaletteItems(*Node) []any }); ok {
			return provider.PaletteItems(n)
		}
		return nil
	}
	if key := Str(n, "source", ""); key != "" {
		if items, ok := c.Data[key].([]any); ok {
			return items
		}
	}
	items, _ := n.Props["items"].([]any)
	return items
}

func (c *Context) Dispatch(origin, nodeID, action string, payload map[string]any) error {
	if action == "" {
		return nil
	}
	if c.Command != nil {
		return c.Command(WidgetCommand{Command: core.Command{
			ID:      action,
			Origin:  origin,
			NodeID:  nodeID,
			Focus:   c.Focus,
			Payload: payload,
		}})
	}
	if c.Action != nil {
		return c.Action(action, payload)
	}
	return nil
}

func (c *Context) ChangeControl(n *Node, prop string, value any) error {
	if c.Command == nil {
		return nil
	}
	return c.Command(WidgetCommand{Control: n, Property: prop, Value: value})
}

type PaintState struct {
	Data   map[string]any
	Widget *state.WidgetState
}

func (s PaintState) ControlValue(n *Node, prop string) any {
	return ResolveControlValue(n, prop, s.Data, s.Widget)
}

type Definition struct {
	kind         string
	Measure      func(n *Node) (width, height int)
	MeasureLabel func(n *Node, label string) string
	SingleLine   bool
	WrapHeight   bool
	Paint        func(screen tcell.Screen, n *Node, label string, st tcell.Style, cr, clip core.Rect)
	PaintState   func(state PaintState, screen tcell.Screen, n *Node, st tcell.Style, cr, clip core.Rect)
	Handle       func(ctx *Context, n *Node, e *tcell.EventKey) (bool, error)
	Pointer      func(ctx *Context, n *Node, ev core.MouseEvent) (bool, error)
	Activate     func(ctx *Context, n *Node) error
	InitialValue func(n *Node) string
}

func (d Definition) Schema() (core.ComponentSchema, bool) { return core.LookupComponentSchema(d.kind) }

type Registry struct {
	defs map[string]Definition
}

var defaultRegistry = func() *Registry {
	reg := &Registry{defs: map[string]Definition{}}
	for _, kind := range core.KnownComponentTypes() {
		def := Definition{kind: kind}
		switch kind {
		case "text", "tooltip":
			def.Paint = PaintText
			def.WrapHeight = true
		case "button":
			def.Paint = paintButton
			def.MeasureLabel = measureButtonLabel
			def.SingleLine = true
			def.Activate = activateButton
			def.Handle = handleButton
		case "checkbox", "switch":
			def.SingleLine = true
			def.MeasureLabel = measureToggleLabel
			def.PaintState = paintToggle
			def.Handle = handleToggle
			def.Activate = activateToggle
		case "radio_group":
			def.Measure = measureRadio
			def.PaintState = paintRadio
			def.Handle = handleRadio
			def.Pointer = pointerRadio
		case "select":
			def.Measure = measureSelect
			def.PaintState = paintSelect
			def.Handle = handleSelect
			def.Activate = activateSelect
		case "tabs":
			def.PaintState = paintTabs
			def.Handle = handleTabs
			def.Pointer = pointerTabs
		case "split":
			def.PaintState = paintSplit
			def.Handle = handleSplit
			def.Pointer = pointerSplit
		case "divider":
			def.Measure = measureDivider
			def.Paint = paintDivider
		case "badge":
			def.Measure = measureBadge
			def.Paint = paintBadge
		case "toast":
			def.Measure = measureBadge
			def.Paint = paintBadge
			def.Pointer = pointerToast
		case "sparkline", "bar_chart":
			def.Measure = measureChart
			def.Paint = paintChart
		case "input", "textarea":
			def.InitialValue = editorInitialValue
			def.SingleLine = kind == "input"
		}
		reg.defs[kind] = def
	}
	return reg
}()

func DefaultRegistry() *Registry {
	return defaultRegistry
}

func (r *Registry) Lookup(typ string) (Definition, bool) {
	def, ok := r.defs[typ]
	return def, ok
}

func (r *Registry) Types() []string {
	return core.KnownComponentTypes()
}

func editorInitialValue(n *Node) string { return Str(n, "text", "") }

func activateButton(ctx *Context, n *Node) error {
	if Flag(n, "dialog_cancel") {
		return ctx.ChangeControl(n, "dialog_cancel", true)
	}
	if role := Str(n, "form_action", ""); role != "" && ctx.Command != nil {
		return ctx.ChangeControl(n, "form_action", role)
	}
	return ctx.Dispatch(core.OriginWidget, n.ID, Str(n, "on_click", ""), map[string]any{"id": n.ID})
}

func handleButton(ctx *Context, n *Node, e *tcell.EventKey) (bool, error) {
	if e.Key() == tcell.KeyEnter || (e.Key() == tcell.KeyRune && e.Rune() == ' ') {
		return true, activateButton(ctx, n)
	}
	return false, nil
}

func measureButtonLabel(n *Node, label string) string {
	prefix, suffix := ButtonAffixes(n)
	return prefix + label + suffix
}

func paintButton(screen tcell.Screen, n *Node, label string, style tcell.Style, bounds, clip core.Rect) {
	prefix, suffix := ButtonAffixes(n)
	affixWidth := text.TextWidth(prefix) + text.TextWidth(suffix)
	switch {
	case bounds.W <= 0 || bounds.W >= affixWidth+text.TextWidth(label):
		label = prefix + label + suffix
	case bounds.W >= affixWidth:
		label = prefix + text.Truncate(label, bounds.W-affixWidth) + suffix
	default:
		label = strings.TrimSpace(prefix) + strings.TrimSpace(suffix)
		if text.TextWidth(label) > bounds.W {
			label = string([]rune(label)[:1])
		}
	}
	PaintText(screen, n, label, style, bounds, clip)
}

type TableColumn struct {
	Title string
	Width int
	Align string
}

type TableColumnSpec struct {
	Title string
	Width any
	Align string
}

type TreeItem struct {
	ID       string
	Text     string
	Expanded bool
	Children []TreeItem
}

func (t TreeItem) toMap() map[string]any {
	kids := make([]any, len(t.Children))
	for i, c := range t.Children {
		kids[i] = c.toMap()
	}
	return map[string]any{
		"id":       t.ID,
		"text":     t.Text,
		"expanded": t.Expanded,
		"children": kids,
	}
}

type FileEntry struct {
	Text        string
	Name        string
	Path        string
	IsDir       bool
	Size        any
	Permissions string
}

func (f FileEntry) toMap() map[string]any {
	label := f.Text
	if label == "" {
		label = f.Name
	}
	path := f.Path
	if path == "" {
		path = label
	}
	m := map[string]any{
		"text":   label,
		"path":   path,
		"is_dir": f.IsDir,
	}
	if f.Size != nil && f.Size != "" {
		m["size"] = f.Size
	}
	if f.Permissions != "" {
		m["permissions"] = f.Permissions
	}
	return m
}

type HelpBinding struct {
	Keys        []string
	Description string
	Action      string
	Disabled    bool
}

type HighlightSpan struct {
	Start int
	End   int
}

func NewNode(kind string, children ...*Node) *Node {
	n := &Node{
		Type:  kind,
		Props: make(map[string]any),
	}
	n.Add(children...)
	CompleteSelect(n)
	return n
}

func Column(children ...*Node) *Node  { return NewNode("column", children...) }
func Row(children ...*Node) *Node     { return NewNode("row", children...) }
func Grid(children ...*Node) *Node    { return NewNode("grid", children...) }
func Box(children ...*Node) *Node     { return NewNode("box", children...) }
func Overlay(children ...*Node) *Node { return NewNode("overlay", children...) }

func Portal(layer core.Layer, children ...*Node) *Node {
	n := NewNode("overlay", children...).Portal(true)
	if layer != "" {
		n.Layer(layer)
	}
	return n
}
func Spacer() *Node { return NewNode("box").Grow(1) }

func Panel(title string, children ...*Node) *Node {
	return NewNode("panel", children...).Title(title).Border(true).Padding(1)
}

func Scroll(children ...*Node) *Node {
	return NewNode("scroll", children...)
}

func Modal(id, title string, children ...*Node) *Node {
	return NewNode("panel", children...).
		SetID(id).
		Title(title).
		Border(true).
		Modal(true)
}

func Custom(paintFn func(c terminal.Canvas)) *Node {
	n := NewNode("custom")
	n.CustomPaint = paintFn
	return n
}

func Text(s string) *Node {
	return NewNode("text").Text(s)
}

func Textf(format string, a ...any) *Node {
	return NewNode("text").Textf(format, a...)
}

func Button(label string, onClick ...string) *Node {
	n := NewNode("button").Text(label)
	if len(onClick) > 0 && onClick[0] != "" {
		n.OnClick(onClick[0])
	}
	return n
}

func Input(bindKey string, placeholder ...string) *Node {
	n := NewNode("input")
	if bindKey != "" {
		n.Bind(bindKey)
	}
	if len(placeholder) > 0 && placeholder[0] != "" {
		n.Placeholder(placeholder[0])
	}
	return n
}

func Textarea(bindKey string, placeholder ...string) *Node {
	n := NewNode("textarea")
	if bindKey != "" {
		n.Bind(bindKey)
	}
	if len(placeholder) > 0 && placeholder[0] != "" {
		n.Placeholder(placeholder[0])
	}
	return n
}

func List(items ...string) *Node {
	return NewNode("list").Items(items...)
}

func RichList(items ...core.ListItem) *Node {
	return NewNode("list").ListItems(items...)
}

func Table(columns []TableColumn, rows [][]string) *Node {
	cols := make([]any, len(columns))
	for i, c := range columns {
		width := c.Width
		if width <= 0 {
			width = max(text.TextWidth(c.Title)+2, 8)
		}
		m := map[string]any{
			"title": c.Title,
			"width": width,
		}
		if c.Align != "" {
			m["align"] = c.Align
		}
		cols[i] = m
	}
	rawRows := make([]any, len(rows))
	for i, r := range rows {
		cells := make([]any, len(columns))
		for j := range columns {
			if j < len(r) {
				cells[j] = r[j]
			} else {
				cells[j] = ""
			}
		}
		rawRows[i] = cells
	}
	return NewNode("table").Prop("columns", cols).Prop("rows", rawRows).ShowHeader(true)
}

func RichTable(columns []TableColumnSpec, rows []core.TableRow) *Node {
	return NewNode("table").TableColumns(columns...).TableRows(rows...).ShowHeader(true)
}

func Tree(items ...TreeItem) *Node {
	raw := make([]any, len(items))
	for i, item := range items {
		raw[i] = item.toMap()
	}
	return NewNode("tree").Prop("items", raw)
}

func RichTree(items ...core.TreeItemSpec) *Node {
	return NewNode("tree").TreeItems(items...)
}

func Viewport(content string, highlights ...HighlightSpan) *Node {
	hl := make([]any, len(highlights))
	for i, h := range highlights {
		hl[i] = map[string]any{"start": h.Start, "end": h.End}
	}
	return NewNode("viewport").Prop("text", content).Prop("highlights", hl)
}

func Filepicker(entries ...FileEntry) *Node {
	items := make([]any, len(entries))
	for i, e := range entries {
		items[i] = e.toMap()
	}
	return NewNode("filepicker").Prop("items", items)
}

func Spinner(preset ...string) *Node {
	n := NewNode("spinner").Prop("running", true)
	if len(preset) > 0 && preset[0] != "" {
		n.Prop("preset", preset[0])
	}
	return n
}

func Progress(percent float64) *Node {
	return NewNode("progress").Prop("percent", percent).Prop("show_percentage", true)
}

func Paginator(page, perPage, total int) *Node {
	if perPage < 1 {
		perPage = 1
	}
	return NewNode("paginator").Prop("page", page).Prop("per_page", perPage).Prop("total", total)
}

func Timer(durationMs int, onTimeout ...string) *Node {
	n := NewNode("timer").Prop("duration", durationMs).Prop("running", true)
	if len(onTimeout) > 0 && onTimeout[0] != "" {
		n.OnTimeout(onTimeout[0])
	}
	return n
}

func Stopwatch() *Node {
	return NewNode("stopwatch").Prop("running", true)
}

func Help(bindings ...HelpBinding) *Node {
	keys := make([]any, len(bindings))
	for i, b := range bindings {
		m := map[string]any{
			"keys": b.Keys,
			"help": b.Description,
		}
		if b.Action != "" {
			m["action"] = b.Action
		}
		if b.Disabled {
			m["enabled"] = false
		}
		keys[i] = m
	}
	return NewNode("help").Prop("keys", keys)
}

func HelpFromBindings(bindings ...core.KeyBinding) *Node {
	return NewNode("help").Prop("keys", keyBindingProps(bindings))
}

func keyBindingProps(bindings []core.KeyBinding) []any {
	keys := make([]any, len(bindings))
	for i, b := range bindings {
		m := map[string]any{
			"keys": b.Keys,
			"help": b.Description,
		}
		if b.Action != "" {
			m["action"] = b.Action
		}
		if b.Category != "" {
			m["category"] = b.Category
		}
		if !b.Enabled {
			m["enabled"] = false
		}
		keys[i] = m
	}
	return keys
}

func Cursor() *Node {
	return NewNode("cursor").Prop("mode", "blink")
}

func If(cond bool, node *Node) *Node {
	if cond {
		return node
	}
	return nil
}

func IfElse(cond bool, thenNode, elseNode *Node) *Node {
	if cond {
		return thenNode
	}
	return elseNode
}

func Map[T any](items []T, fn func(index int, item T) *Node) []*Node {
	out := make([]*Node, 0, len(items))
	for i, item := range items {
		if n := fn(i, item); n != nil {
			out = append(out, n)
		}
	}
	return out
}

func ButtonAffixes(n *Node) (string, string) {
	bStyle := Str(n, "button_style", "")
	prefix := Str(n, "prefix", "")
	suffix := Str(n, "suffix", "")
	if prefix == "" && suffix == "" {
		switch strings.ToLower(bStyle) {
		case "plain":
			return "", ""
		case "parens":
			return "( ", " )"
		case "chevrons":
			return "< ", " >"
		case "filled":
			return " ", " "
		default:
			return "[ ", " ]"
		}
	}
	return prefix, suffix
}
