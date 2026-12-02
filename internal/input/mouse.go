package input

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/gdamore/tcell/v2"
)

func MouseCursor(n *widgets.Node, s *state.WidgetState, x, y int) {
	cr := editors.Rect(n, s)
	x -= cr.X
	y -= cr.Y
	if n.Type == "input" {
		x += s.Scroll
		y = 0
	} else {
		y += s.Scroll
	}
	_, positions := editors.Index(n, s, cr.W)
	s.Cursor = NearestPosition(positions, x, y)
}

func releaseMouse(st *State, e *tcell.EventMouse) bool {
	if e.Buttons()&tcell.Button1 == 0 {
		if st != nil {
			st.DragID = ""
		}
		return true
	}
	return false
}

func HandleMouse(ctx *widgets.Context, st *State, e *tcell.EventMouse) error {
	x, y := e.Position()
	down := e.Buttons()&tcell.Button1 != 0
	pressed := down && (st == nil || !st.MouseDown)
	if st != nil {
		st.MouseDown = down
	}
	var hit *widgets.Node
	var hitScroll *widgets.Node
	var walk func(*widgets.Node, *widgets.Node)
	walk = func(n, curScroll *widgets.Node) {
		if widgets.Flag(n, "hidden") || x < n.Clip.X || x >= n.Clip.X+n.Clip.W || y < n.Clip.Y || y >= n.Clip.Y+n.Clip.H {
			return
		}
		if n.Type == "scroll" {
			curScroll = n
		}
		hit = n
		hitScroll = curScroll
		for _, c := range widgets.SortedChildren(n) {
			walk(c, curScroll)
		}
	}
	ReconcileFocus(ctx, st)
	if st != nil && st.DragID != "" && e.Buttons()&tcell.Button1 != 0 {
		if n := ctx.Nodes[st.DragID]; InScope(ctx.Root, n) {
			if s := ctx.State[n.ID]; s != nil {
				MouseCursor(n, s, x, y)
			}
			return nil
		}
		st.DragID = ""
	}
	releaseMouse(st, e)
	walk(Scope(ctx.Root), nil)
	if hit == nil {
		return nil
	}
	if e.Buttons()&(tcell.WheelDown|tcell.WheelUp|tcell.WheelLeft|tcell.WheelRight) != 0 && hit.Type != "list" && hit.Type != "table" && hit.Type != "viewport" && hit.Type != "tree" && hit.Type != "filepicker" && hitScroll != nil {
		hit = hitScroll
	}
	s := ctx.State[hit.ID]
	if s == nil {
		return nil
	}
	if pressed && widgets.Focusable(hit) {
		ctx.Focus = hit.ID
	}
	if pressed || e.Buttons()&(tcell.WheelUp|tcell.WheelDown|tcell.WheelLeft|tcell.WheelRight) != 0 {
		if handled, err := collections.HandleMouse(ctx, hit, e); handled || err != nil {
			return err
		}
	}
	if pressed && widgets.Focusable(hit) {
		if hit.Type == "input" || hit.Type == "textarea" {
			MouseCursor(hit, s, x, y)
			s.Anchor = s.Cursor
			if st != nil {
				st.DragID = hit.ID
			}
			return nil
		}
		if hit.Type == "button" {
			return ctx.Dispatch(core.OriginWidget, hit.ID, widgets.Str(hit, "on_click", ""), map[string]any{"id": hit.ID})
		}
		if hit.Type == "list" {
			cr := layout.ContentRect(hit)
			if x < cr.X || x >= cr.X+cr.W || y < cr.Y || y >= cr.Y+cr.H {
				return nil
			}
			items := ctx.Items(hit)
			index := y - cr.Y + s.Scroll
			if index < 0 || index >= len(items) {
				return nil
			}
			s.Selected = index
			return ctx.Dispatch(core.OriginWidget, hit.ID, widgets.Str(hit, "on_select", ""), collections.EventPayload(hit, index+1, items[index]))
		}
	}
	if hit.Type == "scroll" {
		if e.Buttons()&tcell.WheelDown != 0 {
			s.Scroll += 3
			if hit.Cache.ScrollExtent > 0 {
				s.Scroll = min(s.Scroll, max(0, hit.Cache.ScrollExtent-layout.ContentRect(hit).H))
			}
		}
		if e.Buttons()&tcell.WheelUp != 0 {
			s.Scroll = max(0, s.Scroll-3)
		}
	}
	if hit.Type == "list" {
		if e.Buttons()&tcell.WheelDown != 0 {
			s.Selected = min(max(0, len(ctx.Items(hit))-1), s.Selected+3)
		}
		if e.Buttons()&tcell.WheelUp != 0 {
			s.Selected = max(0, s.Selected-3)
		}
	}
	return nil
}
