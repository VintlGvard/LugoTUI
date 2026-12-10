package widgets

import (
	"sort"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
)

type optionLayout struct {
	options []core.ChoiceOption
	items   []any
	indices map[string]int
	starts  []int
	widths  []int
	width   int
	total   int
	first   int
}

func choiceOptions(n *Node) *optionLayout {
	if cached, ok := n.Cache.LinesCacheData.(*optionLayout); ok {
		return cached
	}
	options, _ := core.ParseChoiceOptions(n.Props["options"])
	p := buildOptionLayout(options)
	n.Cache.LinesCacheData = p
	return p
}

func buildOptionLayout(options []core.ChoiceOption) *optionLayout {
	p := &optionLayout{
		options: options, indices: make(map[string]int, len(options)),
		starts: make([]int, len(options)), widths: make([]int, len(options)), first: -1,
	}
	for i, option := range options {
		if !option.Disabled && p.first == -1 {
			p.first = i
		}
		w := text.TextWidth(option.Label) + 4
		p.indices[option.Value] = i
		p.starts[i], p.widths[i] = p.total, w
		p.width = max(p.width, w)
		p.total += w + 1
	}
	p.total = max(0, p.total-1)
	return p
}

func (p *optionLayout) index(value any) int {
	s, _ := value.(string)
	if i, ok := p.indices[s]; ok && !p.options[i].Disabled {
		return i
	}
	return -1
}

func (p *optionLayout) next(selected, step int) int {
	for i := selected + step; i >= 0 && i < len(p.options); i += step {
		if !p.options[i].Disabled {
			return i
		}
	}
	return -1
}

func (n *Node) Axis(axis string) *Node                     { return n.Prop("axis", axis) }
func (n *Node) Value(value string) *Node                   { return n.Prop("value", value) }
func (n *Node) Options(options ...core.ChoiceOption) *Node { return n.Prop("options", options) }

func RadioGroup(bind string, options ...core.ChoiceOption) *Node {
	n := NewNode("radio_group").Options(options...)
	if bind != "" {
		n.Bind(bind)
	}
	return n
}

func measureRadio(n *Node) (int, int) {
	p := choiceOptions(n)
	if len(p.options) == 0 {
		return len("No options"), 1
	}
	if Str(n, "axis", "") == "vertical" {
		return p.width, len(p.options)
	}
	return p.total, 1
}

func chooseOption(ctx *Context, n *Node, p *optionLayout, index int) error {
	if index < 0 || index >= len(p.options) || p.options[index].Disabled || ctx.ChangeControl == nil || !Focusable(n) {
		return nil
	}
	value, prop := p.options[index].Value, ControlProperty(n)
	if ctx.ControlValue(n, prop) == value {
		return nil
	}
	return ctx.ChangeControl(n, prop, value)
}

func handleRadio(ctx *Context, n *Node, e *tcell.EventKey) (bool, error) {
	p := choiceOptions(n)
	return handleOptionKey(ctx, n, e, p, p.index(ctx.ControlValue(n, "value")))
}

func handleOptionKey(ctx *Context, n *Node, e *tcell.EventKey, p *optionLayout, selected int) (bool, error) {
	vertical := Str(n, "axis", "") == "vertical"
	var index int
	switch {
	case e.Key() == tcell.KeyHome || activationKey(e) && selected < 0:
		index = p.next(-1, 1)
	case e.Key() == tcell.KeyEnd:
		index = p.next(len(p.options), -1)
	case !vertical && e.Key() == tcell.KeyRight || vertical && e.Key() == tcell.KeyDown:
		index = p.next(selected, 1)
	case !vertical && e.Key() == tcell.KeyLeft || vertical && e.Key() == tcell.KeyUp:
		if selected < 0 {
			selected = len(p.options)
		}
		index = p.next(selected, -1)
	case activationKey(e):
		return true, nil
	default:
		return false, nil
	}
	return true, chooseOption(ctx, n, p, index)
}

func radioOffset(p *optionLayout, selected int, size int, vertical bool) int {
	if selected < 0 {
		return 0
	}
	if vertical {
		return max(0, selected+1-size)
	}
	return min(p.starts[selected], max(0, p.starts[selected]+p.widths[selected]-size))
}

func pointerRadio(ctx *Context, n *Node, ev core.MouseEvent) (bool, error) {
	if ev.Action != core.MousePress || ev.Button != core.MouseLeft {
		return false, nil
	}
	p := choiceOptions(n)
	return pointerOption(ctx, n, p, p.index(ctx.ControlValue(n, "value")), ContentRect(n), ev.LocalX, ev.LocalY)
}

func pointerOption(ctx *Context, n *Node, p *optionLayout, selected int, cr core.Rect, x, y int) (bool, error) {
	if x < 0 || y < 0 || x >= cr.W || y >= cr.H {
		return true, nil
	}
	if Str(n, "axis", "") == "vertical" {
		return true, chooseOption(ctx, n, p, y+radioOffset(p, selected, cr.H, true))
	}
	if y != 0 {
		return true, nil
	}
	x += radioOffset(p, selected, cr.W, false)
	i := sort.Search(len(p.starts), func(i int) bool { return p.starts[i]+p.widths[i] > x })
	if i >= len(p.starts) || x < p.starts[i] {
		return true, nil
	}
	return true, chooseOption(ctx, n, p, i)
}

func paintRadio(ctx *Context, screen tcell.Screen, n *Node, st tcell.Style, cr, clip core.Rect) {
	p := choiceOptions(n)
	if len(p.options) == 0 {
		terminal.Put(screen, cr.X, cr.Y, "No options", st.Dim(true), clip)
		return
	}
	selected := p.index(ctx.ControlValue(n, "value"))
	paintOptions(screen, n, p, selected, st, cr, clip, "( ) ", "(*) ")
}

func paintOptions(screen tcell.Screen, n *Node, p *optionLayout, selected int, st tcell.Style, cr, clip core.Rect, marker, activeMarker string) {
	clip = cr.Intersect(clip)
	if clip.W <= 0 || clip.H <= 0 {
		return
	}
	vertical := Str(n, "axis", "") == "vertical"
	off, first, limit := radioOffset(p, selected, cr.W, false), 0, len(p.options)
	if vertical {
		off = radioOffset(p, selected, cr.H, true)
		first, limit = off, min(limit, off+cr.H)
	} else {
		first = sort.Search(limit, func(i int) bool { return p.starts[i]+p.widths[i] > off })
		limit = sort.Search(limit, func(i int) bool { return p.starts[i] >= off+cr.W })
	}
	disabled := Flag(n, "disabled")
	for i := first; i < limit; i++ {
		option := p.options[i]
		x, y := cr.X+p.starts[i]-off, cr.Y
		if vertical {
			x, y = cr.X, cr.Y+i-off
		}
		style, mark := st, marker
		if i == selected {
			mark = activeMarker
		}
		if option.Disabled || disabled {
			style = style.Dim(true)
		}
		terminal.Put(screen, x, y, mark, style, clip)
		terminal.Put(screen, x+4, y, option.Label, style, clip)
	}
}
