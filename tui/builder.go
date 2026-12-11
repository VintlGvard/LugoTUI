package tui

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/render"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type TableColumn = widgets.TableColumn
type TableColumnSpec = widgets.TableColumnSpec
type TableRow = core.TableRow

type TreeItem = widgets.TreeItem
type TreeItemSpec = core.TreeItemSpec

type FileEntry = widgets.FileEntry

type HelpBinding = widgets.HelpBinding

type HighlightSpan = widgets.HighlightSpan
type ChoiceOption = core.ChoiceOption

func Checkbox(bind string, label ...string) *Node { return widgets.Checkbox(bind, label...) }
func Switch(bind string, label ...string) *Node   { return widgets.Switch(bind, label...) }
func RadioGroup(bind string, options ...ChoiceOption) *Node {
	return widgets.RadioGroup(bind, options...)
}
func Select(bind string, options ...ChoiceOption) *Node { return widgets.Select(bind, options...) }
func Tabs(panes ...*Node) *Node                         { return widgets.Tabs(panes...) }
func Split(first, second *Node) *Node                   { return widgets.Split(first, second) }
func Tab(id, label string, children ...*Node) *Node     { return widgets.Tab(id, label, children...) }
func Divider(title ...string) *Node                     { return widgets.Divider(title...) }
func Badge(text string, severity ...string) *Node       { return widgets.Badge(text, severity...) }
func ToastHost(toasts ...*Node) *Node                   { return widgets.ToastHost(toasts...) }
func Toast(id, text string, severity ...string) *Node   { return widgets.Toast(id, text, severity...) }
func Tooltip(id, target, text string) *Node             { return widgets.Tooltip(id, target, text) }
func Sparkline(values ...float64) *Node                 { return widgets.Sparkline(values...) }
func BarChart(values ...float64) *Node                  { return widgets.BarChart(values...) }

func Form(children ...*Node) *Node    { return widgets.Form(children...) }
func FormSubmit(label string) *Node   { return widgets.FormSubmit(label) }
func FormCancel(label string) *Node   { return widgets.FormCancel(label) }
func FieldError(fieldID string) *Node { return widgets.FieldError(fieldID) }
func FormSummary() *Node              { return widgets.FormSummary() }

type BorderGlyphs = core.BorderGlyphs

type BorderSides = core.BorderSides

type Canvas = terminal.Canvas

type CursorCanvas = terminal.CursorCanvas

type ClusterCanvas = terminal.ClusterCanvas

type BlendCanvas = terminal.BlendCanvas

type Surface = render.Surface

func NewSurface(w, h int) *Surface {
	return render.NewSurface(w, h)
}

type Layer = core.Layer

const (
	LayerBase     = core.LayerBase
	LayerPopup    = core.LayerPopup
	LayerDialog   = core.LayerDialog
	LayerToast    = core.LayerToast
	LayerCritical = core.LayerCritical
)

type CursorStyle = core.CursorStyle

const (
	CursorDefault           = core.CursorDefault
	CursorBlock             = core.CursorBlock
	CursorBar               = core.CursorBar
	CursorUnderline         = core.CursorUnderline
	CursorBlinkingBlock     = core.CursorBlinkingBlock
	CursorSteadyBlock       = core.CursorSteadyBlock
	CursorBlinkingBar       = core.CursorBlinkingBar
	CursorSteadyBar         = core.CursorSteadyBar
	CursorBlinkingUnderline = core.CursorBlinkingUnderline
	CursorSteadyUnderline   = core.CursorSteadyUnderline
)

func BorderTop() BorderSides    { return core.BorderTop() }
func BorderRight() BorderSides  { return core.BorderRight() }
func BorderBottom() BorderSides { return core.BorderBottom() }
func BorderLeft() BorderSides   { return core.BorderLeft() }
func BorderAll() BorderSides    { return core.BorderAll() }
func BorderNone() BorderSides   { return core.BorderNone() }

var (
	BorderSingle  = core.SingleBorder
	BorderRounded = core.RoundedBorder
	BorderDouble  = core.DoubleBorder
	BorderThick   = core.ThickBorder
	BorderASCII   = core.ASCIIBorder
)

func NewNode(kind string, children ...*Node) *Node {
	return widgets.NewNode(kind, children...)
}

func Column(children ...*Node) *Node  { return widgets.Column(children...) }
func Row(children ...*Node) *Node     { return widgets.Row(children...) }
func Grid(children ...*Node) *Node    { return widgets.Grid(children...) }
func Box(children ...*Node) *Node     { return widgets.Box(children...) }
func Overlay(children ...*Node) *Node { return widgets.Overlay(children...) }
func Portal(layer Layer, children ...*Node) *Node {
	return widgets.Portal(layer, children...)
}
func Spacer() *Node { return widgets.Spacer() }

func Panel(title string, children ...*Node) *Node {
	return widgets.Panel(title, children...)
}

func Scroll(children ...*Node) *Node {
	return widgets.Scroll(children...)
}

func Modal(id, title string, children ...*Node) *Node {
	return widgets.Modal(id, title, children...)
}

func Dialog(id, title string, body *Node, actions ...*Node) *Node {
	return widgets.Dialog(id, title, body, actions...)
}

func ConfirmDialog(id, title, message, confirm, cancel string) *Node {
	return widgets.ConfirmDialog(id, title, message, confirm, cancel)
}

func CommandPalette(id string, bindings ...KeyBinding) *Node {
	return widgets.CommandPalette(id, bindings...)
}

func Custom(paintFn func(c Canvas)) *Node {
	return widgets.Custom(paintFn)
}

func Text(text string) *Node {
	return widgets.Text(text)
}

func Textf(format string, args ...any) *Node {
	return widgets.Textf(format, args...)
}

func Button(label string, onClick ...string) *Node {
	return widgets.Button(label, onClick...)
}

func Input(bindKey string, placeholder ...string) *Node {
	return widgets.Input(bindKey, placeholder...)
}

func Textarea(bindKey string, placeholder ...string) *Node {
	return widgets.Textarea(bindKey, placeholder...)
}

func List(items ...string) *Node {
	return widgets.List(items...)
}

func RichList(items ...ListItem) *Node {
	return widgets.RichList(items...)
}

func Table(columns []TableColumn, rows [][]string) *Node {
	return widgets.Table(columns, rows)
}

func RichTable(columns []TableColumnSpec, rows []TableRow) *Node {
	return widgets.RichTable(columns, rows)
}

func Tree(items ...TreeItem) *Node {
	return widgets.Tree(items...)
}

func RichTree(items ...TreeItemSpec) *Node {
	return widgets.RichTree(items...)
}

func Viewport(text string, highlights ...HighlightSpan) *Node {
	return widgets.Viewport(text, highlights...)
}

func VirtualList(count int, renderItem ...func(index, width int) *Node) *Node {
	return widgets.VirtualList(count, renderItem...)
}

func Filepicker(entries ...FileEntry) *Node {
	return widgets.Filepicker(entries...)
}

func Spinner(preset ...string) *Node {
	return widgets.Spinner(preset...)
}

func Progress(percent float64) *Node {
	return widgets.Progress(percent)
}

func Paginator(page, perPage, total int) *Node {
	return widgets.Paginator(page, perPage, total)
}

func Timer(durationMs int, onTimeout ...string) *Node {
	return widgets.Timer(durationMs, onTimeout...)
}

func Stopwatch() *Node {
	return widgets.Stopwatch()
}

func Help(bindings ...HelpBinding) *Node {
	return widgets.Help(bindings...)
}

func HelpFromBindings(bindings ...KeyBinding) *Node {
	return widgets.HelpFromBindings(bindings...)
}

func Cursor() *Node {
	return widgets.Cursor()
}

func If(cond bool, node *Node) *Node {
	return widgets.If(cond, node)
}

func IfElse(cond bool, thenNode, elseNode *Node) *Node {
	return widgets.IfElse(cond, thenNode, elseNode)
}

func Map[T any](items []T, fn func(index int, item T) *Node) []*Node {
	return widgets.Map(items, fn)
}
