package input

import (
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/gdamore/tcell/v2"
)

const doubleClickWindow = 400 * time.Millisecond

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

func primaryMouseButton(btns tcell.ButtonMask) core.MouseButton {
	switch {
	case btns&tcell.ButtonPrimary != 0:
		return core.MouseLeft
	case btns&tcell.ButtonSecondary != 0:
		return core.MouseRight
	case btns&tcell.ButtonMiddle != 0:
		return core.MouseMiddle
	default:
		return core.MouseNone
	}
}

func wheelMouseButton(btns tcell.ButtonMask) (core.MouseButton, bool) {
	switch {
	case btns&tcell.WheelUp != 0:
		return core.MouseWheelUp, true
	case btns&tcell.WheelDown != 0:
		return core.MouseWheelDown, true
	case btns&tcell.WheelLeft != 0:
		return core.MouseWheelLeft, true
	case btns&tcell.WheelRight != 0:
		return core.MouseWheelRight, true
	default:
		return core.MouseNone, false
	}
}

func classifyMouseEvent(ctx *widgets.Context, st *State, e *tcell.EventMouse) core.MouseEvent {
	x, y := e.Position()
	btns := e.Buttons()
	mods := e.Modifiers()
	now := time.Now()
	if ctx != nil && ctx.Clock != nil {
		now = ctx.Clock.Now()
	}
	ev := core.MouseEvent{
		X:     x,
		Y:     y,
		Ctrl:  mods&tcell.ModCtrl != 0,
		Alt:   mods&tcell.ModAlt != 0,
		Shift: mods&tcell.ModShift != 0,
	}
	if wb, isWheel := wheelMouseButton(btns); isWheel {
		ev.Action = core.MouseWheel
		ev.Button = wb
		return ev
	}
	curBtn := primaryMouseButton(btns)
	var prevDown core.MouseButton = core.MouseNone
	if st != nil && st.DownButton != "" {
		prevDown = st.DownButton
	}
	if curBtn != core.MouseNone {
		if prevDown == core.MouseNone {
			ev.Action = core.MousePress
			ev.Button = curBtn
			if st != nil {
				st.DownButton = curBtn
				st.MouseDown = btns&tcell.Button1 != 0
				if !st.LastClickTime.IsZero() && now.Sub(st.LastClickTime) <= doubleClickWindow && st.LastClickX == x && st.LastClickY == y && st.LastClickButton == curBtn {
					st.ClickCount++
				} else {
					st.ClickCount = 1
				}
				st.LastClickX = x
				st.LastClickY = y
				st.LastClickButton = curBtn
				st.LastClickTime = now
				ev.Clicks = st.ClickCount
			} else {
				ev.Clicks = 1
			}
			return ev
		}
		ev.Action = core.MouseDrag
		ev.Button = prevDown
		if st != nil {
			st.MouseDown = btns&tcell.Button1 != 0
		}
		return ev
	}
	if prevDown != core.MouseNone {
		ev.Action = core.MouseRelease
		ev.Button = prevDown
		if st != nil {
			st.DownButton = core.MouseNone
			st.MouseDown = false
		}
		return ev
	}
	ev.Action = core.MouseMove
	ev.Button = core.MouseNone
	return ev
}

func withLocalCoords(ev core.MouseEvent, n *widgets.Node) core.MouseEvent {
	if n == nil {
		return ev
	}
	cr := layout.ContentRect(n)
	ev.LocalX = ev.X - cr.X
	ev.LocalY = ev.Y - cr.Y
	return ev
}

func hitTestMouse(root *widgets.Node, x, y int) (hit *widgets.Node, hitScroll *widgets.Node) {
	var walk func(*widgets.Node, *widgets.Node)
	walk = func(n, curScroll *widgets.Node) {
		if n == nil || widgets.Flag(n, "hidden") || x < n.Clip.X || x >= n.Clip.X+n.Clip.W || y < n.Clip.Y || y >= n.Clip.Y+n.Clip.H {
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
	walk(root, nil)
	return hit, hitScroll
}

func dispatchMouseToNode(ctx *widgets.Context, st *State, node *widgets.Node, ev core.MouseEvent) (handled bool, err error) {
	if node == nil || widgets.Flag(node, "disabled") {
		return false, nil
	}
	localEv := withLocalCoords(ev, node)
	if node.RawMouse != nil && node.RawMouse(localEv) {
		if ev.Action == core.MousePress && st != nil && node.ID != "" {
			st.DragID = node.ID
		}
		return true, nil
	}
	if act := widgets.Str(node, "on_mouse", ""); act != "" {
		if ev.Action == core.MousePress && st != nil && node.ID != "" {
			st.DragID = node.ID
		}
		return true, ctx.Dispatch(core.OriginWidget, node.ID, act, localEv.Payload(node.ID))
	}
	return false, nil
}

func HandleMouse(ctx *widgets.Context, st *State, e *tcell.EventMouse) error {
	if e == nil {
		return nil
	}
	ReconcileFocus(ctx, st)
	scope := Scope(ctx.Root)
	ev := classifyMouseEvent(ctx, st, e)
	x, y := ev.X, ev.Y

	if st != nil && st.DragID != "" && (ev.Action == core.MouseDrag || ev.Action == core.MouseRelease) {
		dragNode := ctx.Nodes[st.DragID]
		if dragNode != nil && InScope(ctx.Root, dragNode) && !widgets.Flag(dragNode, "hidden") {
			handled, err := dispatchMouseToNode(ctx, st, dragNode, ev)
			if handled {
				if ev.Action == core.MouseRelease {
					st.DragID = ""
				}
				return err
			}
			if ev.Action == core.MouseDrag && ev.Button == core.MouseLeft {
				if s := ctx.State[dragNode.ID]; s != nil && (dragNode.Type == "input" || dragNode.Type == "textarea") {
					MouseCursor(dragNode, s, x, y)
				}
				return nil
			}
		}
		st.DragID = ""
		if ev.Action == core.MouseRelease {
			return nil
		}
	}
	if ev.Action != core.MouseDrag && ev.Action != core.MousePress && st != nil {
		st.DragID = ""
	}

	hit, hitScroll := hitTestMouse(scope, x, y)
	if hit == nil {
		return nil
	}

	leftPressed := ev.Action == core.MousePress && ev.Button == core.MouseLeft
	if leftPressed && widgets.Focusable(hit) {
		ctx.Focus = hit.ID
	}

	if handled, err := dispatchMouseToNode(ctx, st, hit, ev); handled || err != nil {
		return err
	}
	for _, anc := range FindAncestors(scope, hit) {
		if handled, err := dispatchMouseToNode(ctx, st, anc, ev); handled || err != nil {
			return err
		}
	}

	if ev.Action == core.MouseWheel && hit.Type != "list" && hit.Type != "table" && hit.Type != "viewport" && hit.Type != "tree" && hit.Type != "filepicker" && hitScroll != nil {
		hit = hitScroll
	}
	s := ctx.State[hit.ID]
	if s == nil {
		return nil
	}
	if leftPressed || ev.Action == core.MouseWheel {
		if handled, err := collections.HandleMouse(ctx, hit, e); handled || err != nil {
			return err
		}
	}
	if leftPressed && widgets.Focusable(hit) {
		if hit.Type == "input" || hit.Type == "textarea" {
			MouseCursor(hit, s, x, y)
			s.Anchor = s.Cursor
			if st != nil {
				st.DragID = hit.ID
			}
			return nil
		}
		if def, ok := widgets.DefaultRegistry().Lookup(hit.Type); ok && def.Activate != nil {
			return def.Activate(ctx, hit)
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
		if ev.Button == core.MouseWheelDown {
			s.Scroll += 3
			if hit.Cache.ScrollExtent > 0 {
				s.Scroll = min(s.Scroll, max(0, hit.Cache.ScrollExtent-layout.ContentRect(hit).H))
			}
		}
		if ev.Button == core.MouseWheelUp {
			s.Scroll = max(0, s.Scroll-3)
		}
	}
	if hit.Type == "list" {
		if ev.Button == core.MouseWheelDown {
			s.Selected = min(max(0, len(ctx.Items(hit))-1), s.Selected+3)
		}
		if ev.Button == core.MouseWheelUp {
			s.Selected = max(0, s.Selected-3)
		}
	}
	return nil
}
