package virtual

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func HandleKey(ctx *widgets.Context, n *widgets.Node, e *tcell.EventKey) (bool, error) {
	if n.Type != "virtual_list" || widgets.Flag(n, "disabled") {
		return false, nil
	}
	s := ctx.State[n.ID]
	p := cached(s)
	if p == nil || p.index.count == 0 {
		return false, nil
	}
	i := s.Selected
	switch e.Key() {
	case tcell.KeyEnter:
		return true, dispatch(ctx, n, p, i, "on_select")
	case tcell.KeyUp:
		i--
	case tcell.KeyDown:
		i++
	case tcell.KeyHome:
		i = 0
	case tcell.KeyEnd:
		i = p.index.count - 1
	case tcell.KeyPgUp, tcell.KeyPgDn:
		delta := max(1, p.frame.Body.H)
		if e.Key() == tcell.KeyPgUp {
			delta = -delta
		}
		layout.MoveScroll(s, 0, s.Scroll+delta)
		i, _ = p.index.locate(s.Scroll)
		return true, selectIndex(ctx, n, p, s, i)
	case tcell.KeyRune:
		switch e.Rune() {
		case 'k':
			i--
		case 'j':
			i++
		default:
			return false, nil
		}
	default:
		return false, nil
	}
	i = min(p.index.count-1, max(0, i))
	start := p.index.prefix(i)
	end := start + p.index.height(i)
	if start < s.Scroll || end > s.Scroll+p.frame.Body.H {
		target := start
		if start >= s.Scroll && p.index.height(i) <= p.frame.Body.H {
			target = end - p.frame.Body.H
		}
		layout.MoveScroll(s, 0, target)
	}
	return true, selectIndex(ctx, n, p, s, i)
}

func HandleMouse(ctx *widgets.Context, n *widgets.Node, ev core.MouseEvent) (bool, error) {
	if n.Type != "virtual_list" || widgets.Flag(n, "disabled") {
		return false, nil
	}
	s := ctx.State[n.ID]
	p := cached(s)
	if p == nil {
		return false, nil
	}
	if ev.Action == core.MouseWheel {
		switch ev.Button {
		case core.MouseWheelUp:
			return layout.MoveScroll(s, 0, s.Scroll-3), nil
		case core.MouseWheelDown:
			return layout.MoveScroll(s, 0, s.Scroll+3), nil
		}
		return false, nil
	}
	if ev.Action != core.MousePress || ev.Button != core.MouseLeft {
		return false, nil
	}
	if layout.JumpScrollbar(n, s, ev.X, ev.Y) {
		return true, nil
	}
	if ev.X < p.clip.X || ev.X >= p.clip.X+p.clip.W || ev.Y < p.clip.Y || ev.Y >= p.clip.Y+p.clip.H {
		return false, nil
	}
	offset := s.Scroll + ev.Y - p.frame.Body.Y
	if offset < 0 || offset >= p.index.total() {
		return true, nil
	}
	i, _ := p.index.locate(offset)
	if p.entries[i] != nil {
		p.choose(s, i)
		return true, dispatch(ctx, n, p, i, "on_select")
	}
	return true, nil
}

func selectIndex(ctx *widgets.Context, n *widgets.Node, p *projection, s *state.WidgetState, i int) error {
	if i < 0 || i == s.Selected {
		return nil
	}
	p.choose(s, i)
	return dispatch(ctx, n, p, i, "on_change")
}

func dispatch(ctx *widgets.Context, n *widgets.Node, p *projection, i int, prop string) error {
	if i < 0 || i >= p.index.count {
		return nil
	}
	action := widgets.Str(n, prop, "")
	if action == "" {
		return nil
	}
	value, err := core.CloneValue(p.item(i))
	if err != nil {
		return err
	}
	return ctx.Dispatch(core.OriginWidget, n.ID, action, map[string]any{"id": n.ID, "index": i + 1, "item_id": p.id(i), "value": value})
}
