package widgets

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

type tabLayout struct {
	children []*Node
	options  *optionLayout
}

func Tabs(panes ...*Node) *Node { return NewNode("tabs", panes...) }

func Tab(id, label string, children ...*Node) *Node {
	return NewNode("box", children...).SetID(id).Label(label)
}

func (n *Node) Active(id string) *Node { return n.Prop("active", id) }

func tabOptions(n *Node) *optionLayout {
	if cached, ok := n.Cache.LinesCacheData.(*tabLayout); ok && len(cached.children) == len(n.Children) &&
		(len(n.Children) == 0 || &cached.children[0] == &n.Children[0]) {
		return cached.options
	}
	options := make([]core.ChoiceOption, len(n.Children))
	for i, pane := range n.Children {
		options[i] = core.ChoiceOption{Value: pane.ID, Label: Str(pane, "label", pane.ID), Disabled: Flag(pane, "disabled") || Flag(pane, "hidden")}
	}
	p := buildOptionLayout(options)
	n.Cache.LinesCacheData = &tabLayout{children: n.Children, options: p}
	return p
}

func TabIndex(n *Node, value any) int {
	p := tabOptions(n)
	if i := p.index(value); i >= 0 {
		return i
	}
	return p.first
}

func TabHeaderSize(n *Node) (int, int) {
	p := tabOptions(n)
	return p.width, len(p.options)
}

func TabRects(n *Node, content core.Rect) (header, body core.Rect) {
	header, body = content, content
	if Str(n, "axis", "") == "vertical" {
		w, _ := TabHeaderSize(n)
		header.W = min(w, max(1, content.W/2), content.W)
		body.X += header.W
		body.W -= header.W
	} else {
		header.H = min(content.H, 1)
		body.Y += header.H
		body.H -= header.H
	}
	return header, body
}

func handleTabs(ctx *Context, n *Node, e *tcell.EventKey) (bool, error) {
	return handleOptionKey(ctx, n, e, tabOptions(n), TabIndex(n, ctx.ControlValue(n, "active")))
}

func pointerTabs(ctx *Context, n *Node, ev core.MouseEvent) (bool, error) {
	if ev.Action != core.MousePress || ev.Button != core.MouseLeft {
		return false, nil
	}
	bar, _ := TabRects(n, ContentRect(n))
	return pointerOption(ctx, n, tabOptions(n), TabIndex(n, ctx.ControlValue(n, "active")), bar, ev.LocalX, ev.LocalY)
}

func paintTabs(state PaintState, screen tcell.Screen, n *Node, st tcell.Style, cr, clip core.Rect) {
	bar, _ := TabRects(n, cr)
	p := tabOptions(n)
	if len(p.options) == 0 {
		terminal.Put(screen, bar.X, bar.Y, "No tabs", st.Dim(true), bar.Intersect(clip))
		return
	}
	paintOptions(screen, n, p, TabIndex(n, state.ControlValue(n, "active")), st, bar, clip, "    ", ">   ")
}
