package input

import (
	"errors"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/VintlGvard/LugoTUI/internal/widgets/virtual"
	"github.com/gdamore/tcell/v2"
)

const doubleClickWindow = 400 * time.Millisecond

func editorNode(n *widgets.Node) bool {
	return n != nil && (n.Type == "input" || n.Type == "textarea")
}

func MouseCursor(n *widgets.Node, s *state.WidgetState, x, y int) {
	cr := editors.Rect(n, s)
	lines := editors.Visual(n, s, cr.W, true)
	dx, dy := lines.Origin(cr, s)
	row := y - cr.Y + dy
	if !editors.VisualRows(n) {
		row = 0
	}
	s.Cursor = s.LiveMarks().Snap(lines.NearestPosition(x-cr.X+dx, row), 0)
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
	now := clockNow(ctx)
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

func hitTestSubtree(overlays *widgets.OverlayIndex, entryRoot *widgets.Node, x, y int) (hit *widgets.Node, hitScroll *widgets.Node) {
	var walk func(*widgets.Node, *widgets.Node)
	walk = func(n, curScroll *widgets.Node) {
		if n == nil || widgets.Hidden(n) || x < n.Clip.X || x >= n.Clip.X+n.Clip.W || y < n.Clip.Y || y >= n.Clip.Y+n.Clip.H {
			return
		}
		if n != entryRoot && overlays.IsPortal(n) {
			return
		}
		if n.Type == "scroll" {
			curScroll = n
		}
		if n.Type != "toast_host" && n.Type != "tooltip" {
			hit = n
			hitScroll = curScroll
		}
		for _, c := range widgets.SortedChildren(n) {
			walk(c, curScroll)
		}
	}
	walk(entryRoot, nil)
	return hit, hitScroll
}

func hitTestOverlays(overlays *widgets.OverlayIndex, scope *widgets.Node, x, y int) (hit *widgets.Node, hitScroll *widgets.Node, hitRoot *widgets.Node, allowFocus bool) {
	if overlays == nil || len(overlays.Entries) == 0 {
		h, hs := hitTestSubtree(nil, scope, x, y)
		return h, hs, scope, true
	}
	activeModal := overlays.ActiveModal()
	if activeModal == nil {
		for i := len(overlays.Entries) - 1; i >= 0; i-- {
			entry := overlays.Entries[i]
			h, hs := hitTestSubtree(overlays, entry.Node, x, y)
			if h != nil {
				return h, hs, entry.Node, true
			}
		}
		return nil, nil, scope, true
	}
	modalIdx := overlays.ActiveModalEntryIndex()
	if modalIdx < 0 {
		h, hs := hitTestSubtree(overlays, activeModal, x, y)
		return h, hs, activeModal, true
	}
	for i := len(overlays.Entries) - 1; i > modalIdx; i-- {
		entry := overlays.Entries[i]
		h, hs := hitTestSubtree(overlays, entry.Node, x, y)
		if h != nil {
			return h, hs, entry.Node, false
		}
	}
	h, hs := hitTestSubtree(overlays, activeModal, x, y)
	if h != nil {
		return h, hs, activeModal, true
	}
	return nil, nil, activeModal, false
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
	if def, ok := widgets.DefaultRegistry().Lookup(node.Type); ok && def.Pointer != nil && InScopeFromContext(ctx, node) {
		handled, err := def.Pointer(ctx, node, localEv)
		if handled && node.Type == "split" && ev.Action == core.MousePress && st != nil {
			st.DragID = node.ID
		}
		return handled, err
	}
	return false, nil
}

func isHoverTargetNode(n *widgets.Node) bool {
	if n == nil || n.ID == "" || widgets.Flag(n, "disabled") {
		return false
	}
	return widgets.Str(n, "hover_fg", "") != "" ||
		widgets.Str(n, "hover_bg", "") != "" ||
		widgets.Str(n, "on_hover", "") != "" ||
		widgets.Str(n, "on_leave", "") != "" ||
		widgets.Str(n, "on_mouse", "") != "" ||
		n.RawMouse != nil ||
		widgets.Focusable(n)
}

func resolveHoverTarget(scope, hit *widgets.Node) string {
	if hit == nil {
		return ""
	}
	if isHoverTargetNode(hit) {
		return hit.ID
	}
	for _, anc := range FindAncestors(scope, hit) {
		if isHoverTargetNode(anc) {
			return anc.ID
		}
	}
	return hit.ID
}

func updateHoverState(ctx *widgets.Context, st *State, scope, hit *widgets.Node, ev core.MouseEvent) error {
	if st == nil {
		return nil
	}
	nextHover := resolveHoverTarget(scope, hit)
	prevHover := st.HoveredID
	if nextHover == prevHover {
		ctx.Hovered = nextHover
		return nil
	}
	st.HoveredID = nextHover
	ctx.Hovered = nextHover
	var firstErr error
	if prevHover != "" {
		if prevNode := ctx.Nodes[prevHover]; prevNode != nil && !widgets.Flag(prevNode, "disabled") {
			if act := widgets.Str(prevNode, "on_leave", ""); act != "" {
				firstErr = ctx.Dispatch(core.OriginWidget, prevNode.ID, act, withLocalCoords(ev, prevNode).Payload(prevNode.ID))
			}
		}
	}
	if nextHover != "" {
		if nextNode := ctx.Nodes[nextHover]; nextNode != nil && !widgets.Flag(nextNode, "disabled") {
			if act := widgets.Str(nextNode, "on_hover", ""); act != "" {
				if err := ctx.Dispatch(core.OriginWidget, nextNode.ID, act, withLocalCoords(ev, nextNode).Payload(nextNode.ID)); err != nil && firstErr == nil {
					firstErr = err
				}
			}
		}
	}
	return firstErr
}

func ensureClipboard(ctx *widgets.Context) terminal.Clipboard {
	if ctx.Clipboard == nil {
		ctx.Clipboard = terminal.NewOSC52Clipboard(nil)
	}
	return ctx.Clipboard
}

func copySelectedNodeText(ctx *widgets.Context, n *widgets.Node) error {
	txt := ctx.SelectedNodeText(n)
	if txt == "" {
		return nil
	}
	return ensureClipboard(ctx).Write(txt)
}

func backdropMouse(st *State, modal *widgets.Node, hit *widgets.Node, ev core.MouseEvent) (consumed, click bool) {
	if st == nil {
		return false, false
	}
	isBackdrop := modal != nil && hit == nil
	switch ev.Action {
	case core.MousePress:
		if isBackdrop && ev.Button == core.MouseLeft {
			st.BackdropPress = BackdropPress{Captured: true, Epoch: st.ActiveModalEpoch()}
		}
	case core.MouseDrag:
		return st.BackdropPress.Captured, false
	case core.MouseRelease:
		press := st.BackdropPress
		st.BackdropPress = BackdropPress{}
		return press.Captured || isBackdrop, isBackdrop && press.Epoch != 0 && press.Epoch == st.ActiveModalEpoch()
	case core.MouseWheel:
		return isBackdrop, false
	}
	return false, false
}

func CancelSplitCapture(ctx *widgets.Context, st *State) bool {
	if st == nil || st.DragID == "" || !widgets.CancelSplitDrag(ctx, ctx.Nodes[st.DragID]) {
		return false
	}
	st.DragID = ""
	return true
}

func dragSplit(ctx *widgets.Context, st *State, overlays *widgets.OverlayIndex, ev core.MouseEvent) (bool, error) {
	if st == nil || st.DragID == "" || ev.Action != core.MouseDrag && ev.Action != core.MouseRelease {
		return false, nil
	}
	n := ctx.Nodes[st.DragID]
	if !widgets.SplitDragging(n, ctx.State[st.DragID]) {
		return false, nil
	}
	if ctx.Focus != n.ID || !widgets.Focusable(n) || !overlays.IsMouseReachable(n) {
		CancelSplitCapture(ctx, st)
		return true, nil
	}
	def, _ := widgets.DefaultRegistry().Lookup(n.Type)
	_, err := def.Pointer(ctx, n, withLocalCoords(ev, n))
	if ev.Action == core.MouseRelease {
		st.DragID = ""
	}
	return true, err
}

func HandleMouse(ctx *widgets.Context, st *State, e *tcell.EventMouse) error {
	if e == nil {
		return nil
	}
	ReconcileFocus(ctx, st)
	overlays := widgets.ResolveOverlayIndex(ctx)
	scope := ScopeFromContext(ctx)
	ev := classifyMouseEvent(ctx, st, e)
	if handled, err := dragSplit(ctx, st, overlays, ev); handled || err != nil {
		return err
	}
	x, y := ev.X, ev.Y
	hit, hitScroll, hitRoot, allowFocus := hitTestOverlays(overlays, scope, x, y)
	modal := overlays.ActiveModal()
	epoch := st.ActiveModalEpoch()
	consumed, backdropClick := backdropMouse(st, modal, hit, ev)
	if consumed && ev.Action == core.MouseRelease {
		st.DragID = ""
		st.Selecting = false
	}
	var hoverErr error
	if ev.Action != core.MouseDrag {
		hoverErr = updateHoverState(ctx, st, hitRoot, hit, ev)
	}
	if consumed {
		if backdropClick && ctx.BackdropClick != nil && epoch == st.ActiveModalEpoch() {
			return errors.Join(hoverErr, ctx.BackdropClick(modal.ID))
		}
		return hoverErr
	}
	if overlays != nil && (overlays.Root != ctx.Root || overlays.Rev != ctx.Revision) {
		overlays = widgets.ResolveOverlayIndex(ctx)
		scope = ScopeFromContext(ctx)
		hit, hitScroll, hitRoot, allowFocus = hitTestOverlays(overlays, scope, x, y)
	}

	if st != nil && st.Selecting && (ev.Action == core.MouseDrag || ev.Action == core.MouseRelease) {
		dragNode := ctx.Nodes[st.DragID]
		if !ctx.ValidTextSelection(dragNode) || !InScopeFromContext(ctx, dragNode) {
			ctx.ClearTextSelection()
			st.cancelTextDrag()
			return hoverErr
		}
		if ev.Button == core.MouseLeft {
			ctx.Selection.Range.Focus = ctx.TextSelectionPosition(dragNode, x, y)
		}
		if ev.Action == core.MouseRelease {
			st.Selecting = false
			st.DragID = ""
			if ctx.Selection.Empty() {
				ctx.ClearTextSelection()
				return hoverErr
			}
			if ctx.CopyOnSelect || widgets.Flag(dragNode, "copy_on_select") {
				if err := copySelectedNodeText(ctx, dragNode); err != nil {
					return err
				}
			}
		}
		return hoverErr
	}

	if st != nil && st.DragID != "" && (ev.Action == core.MouseDrag || ev.Action == core.MouseRelease) {
		dragNode := ctx.Nodes[st.DragID]
		if dragNode != nil && overlays.IsMouseReachable(dragNode) && !widgets.Flag(dragNode, "hidden") {
			handled, err := dispatchMouseToNode(ctx, st, dragNode, ev)
			if handled {
				if ev.Action == core.MouseRelease {
					st.DragID = ""
				}
				if err != nil {
					return err
				}
				return hoverErr
			}
			if ev.Action == core.MouseDrag && ev.Button == core.MouseLeft {
				if editorNode(dragNode) {
					s := ctx.State[dragNode.ID]
					if ctx.Focus != dragNode.ID || !widgets.Focusable(dragNode) || !overlays.InScope(dragNode) || s == nil || s.Anchor < 0 {
						st.DragID = ""
					} else {
						MouseCursor(dragNode, s, x, y)
					}
				}
				return hoverErr
			}
		}
		st.DragID = ""
		if ev.Action == core.MouseRelease {
			return hoverErr
		}
	}
	if ev.Action != core.MouseDrag && ev.Action != core.MousePress && st != nil {
		st.DragID = ""
		st.Selecting = false
	}

	leftPressed := ev.Action == core.MousePress && ev.Button == core.MouseLeft
	if hit == nil {
		if leftPressed {
			ctx.ClearTextSelection()
		}
		return hoverErr
	}

	if leftPressed && allowFocus && widgets.Focusable(hit) {
		ctx.Focus = hit.ID
		RecordTopFocus(ctx, st, hit.ID)
	}

	if handled, err := dispatchMouseToNode(ctx, st, hit, ev); handled || err != nil {
		if leftPressed {
			ctx.ClearTextSelection()
		}
		if err != nil {
			return err
		}
		return hoverErr
	}
	for _, anc := range FindAncestors(hitRoot, hit) {
		if handled, err := dispatchMouseToNode(ctx, st, anc, ev); handled || err != nil {
			if leftPressed {
				ctx.ClearTextSelection()
			}
			if err != nil {
				return err
			}
			return hoverErr
		}
	}

	if leftPressed {
		ctx.ClearTextSelection()
		if allowFocus && ctx.StartTextSelectionAt(hit, x, y) {
			if st != nil {
				st.DragID = hit.ID
				st.Selecting = true
			}
			return hoverErr
		}
	}

	if allowFocus && hit.Type == "virtual_list" && (leftPressed || ev.Action == core.MouseWheel) {
		if handled, err := virtual.HandleMouse(ctx, hit, ev); handled || err != nil {
			if err != nil {
				return err
			}
			return hoverErr
		}
	}
	if ev.Action == core.MouseWheel && hit.Type != "list" && hit.Type != "table" && hit.Type != "viewport" && hit.Type != "tree" && hit.Type != "filepicker" && hitScroll != nil {
		hit = hitScroll
	}
	s := ctx.State[hit.ID]
	if s == nil {
		return hoverErr
	}
	if leftPressed || ev.Action == core.MouseWheel {
		if handled, err := collections.HandleMouse(ctx, hit, e); handled || err != nil {
			if err != nil {
				return err
			}
			return hoverErr
		}
	}
	if leftPressed && widgets.Focusable(hit) {
		if editorNode(hit) {
			if !allowFocus {
				return hoverErr
			}
			MouseCursor(hit, s, x, y)
			s.Anchor = s.Cursor
			if st != nil {
				st.DragID = hit.ID
			}
			return hoverErr
		}
		if def, ok := widgets.DefaultRegistry().Lookup(hit.Type); ok && def.Activate != nil {
			if err := def.Activate(ctx, hit); err != nil {
				return err
			}
			return hoverErr
		}
	}
	if hit.Type == "scroll" {
		if ev.Action == core.MouseWheel && !moveWheelScroll(s, ev.Button) {
			for _, ancestor := range FindAncestors(hitRoot, hit) {
				if ws := ctx.State[ancestor.ID]; ancestor.Type == "scroll" && ws != nil &&
					!widgets.Flag(ancestor, "disabled") && moveWheelScroll(ws, ev.Button) {
					break
				}
			}
		}
	}
	return hoverErr
}

func moveWheelScroll(st *state.WidgetState, button core.MouseButton) bool {
	x, y := st.ScrollX, st.Scroll
	switch button {
	case core.MouseWheelDown:
		y += 3
	case core.MouseWheelUp:
		y -= 3
	case core.MouseWheelRight:
		x += 3
	case core.MouseWheelLeft:
		x -= 3
	}
	return layout.MoveScroll(st, x, y)
}
