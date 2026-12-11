package layout

import (
	"math"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
)

func hideAnchor(n *widgets.Node) {
	n.Cache.AnchorUnresolved = true
	for node := range widgets.Ordered(n) {
		node.Rect, node.Clip = core.Rect{}, core.Rect{}
	}
}

func ResolveAnchors(root *widgets.Node, states map[string]*state.WidgetState, viewport core.Rect) error {
	return (measurePass{}).resolveAnchors(root, states, viewport)
}

func (m measurePass) resolveAnchors(root *widgets.Node, states map[string]*state.WidgetState, viewport core.Rect) error {
	links, err := widgets.AnchorLinks(root)
	if err != nil {
		for node := range widgets.Ordered(root) {
			if widgets.HasAnchor(node) {
				hideAnchor(node)
			}
		}
		return err
	}
	for _, link := range links {
		if widgets.IsSelectPopup(link.Node) {
			owner := link.Target
			link.Node.Cache.PopupOwner = owner.ID
			link.Node.Cache.PopupFilter = widgets.Flag(owner, "filterable")
			if widgets.Flag(owner, "disabled") || !widgets.SelectOpen(states[owner.ID]) {
				hideAnchor(link.Node)
				continue
			}
		}
		reachable := link.Visible && link.Target != nil && link.Target.Clip.W > 0 && link.Target.Clip.H > 0
		if link.Node.Type == "tooltip" {
			link.Node.Cache.TooltipReachable = reachable && widgets.Str(link.Node, "text", "") != "" &&
				!widgets.Flag(link.Node, "disabled") && !widgets.Flag(link.Target, "disabled")
			if !link.Node.Cache.TooltipReachable || !widgets.TooltipVisible(link.Node, states[link.Node.ID], link.Target, viewport) {
				hideAnchor(link.Node)
				continue
			}
		}
		if !reachable {
			hideAnchor(link.Node)
			continue
		}
		bounds := link.Target.Clip
		if link.Spec.Placement == core.AnchorCursor {
			bounds = cursorAnchor(link.Target, states[link.Target.ID])
		}
		var placed core.Rect
		if link.Node.Cache.PopupOwner != "" {
			w, h := widgets.SelectPopupSize(link.Target)
			placed = anchorRect(min(max(w, bounds.W), viewport.W), min(h, viewport.H), link.Spec, bounds, viewport)
		} else {
			placed = m.placeAnchor(link.Node, link.Spec, bounds, viewport)
		}
		if clip := placed.Intersect(viewport); clip.W == 0 || clip.H == 0 {
			hideAnchor(link.Node)
			continue
		}
		m.placeWithViewport(link.Node, placed, viewport, viewport)
		ApplyScroll(link.Node, states)
	}
	return nil
}

func (m measurePass) placeAnchor(n *widgets.Node, spec core.AnchorSpec, target, viewport core.Rect) core.Rect {
	iw, _ := m.intrinsic(n)
	w := int(math.Round(Bounded(n, "width", SizeProp(n, "width", viewport.W, iw), viewport.W)))
	if spec.Clamp {
		w = min(w, viewport.W)
	}
	ih := m.measuredHeight(n, w)
	h := int(math.Round(Bounded(n, "height", SizeProp(n, "height", viewport.H, ih), viewport.H)))
	if spec.Clamp {
		h = min(h, viewport.H)
	}
	return anchorRect(w, h, spec, target, viewport)
}

func anchorRect(w, h int, spec core.AnchorSpec, target, viewport core.Rect) core.Rect {
	position := func(side string) core.Rect {
		r := core.Rect{X: target.X + spec.OffsetX, Y: target.Y + spec.OffsetY, W: w, H: h}
		switch side {
		case core.AnchorAbove:
			r.Y -= h
		case core.AnchorLeft:
			r.X -= w
		case core.AnchorRight:
			r.X += target.W
		default:
			r.Y += target.H
		}
		return r
	}
	side := spec.Placement
	placed := position(side)
	if spec.Flip && !fitsAnchorAxis(placed, viewport, side) {
		other := position(oppositeAnchor(side))
		if fitsAnchorAxis(other, viewport, side) {
			placed = other
		}
	}
	if spec.Clamp {
		placed.X = min(max(placed.X, viewport.X), viewport.X+viewport.W-w)
		placed.Y = min(max(placed.Y, viewport.Y), viewport.Y+viewport.H-h)
	}
	return placed
}

func fitsAnchorAxis(rect, viewport core.Rect, side string) bool {
	if side == core.AnchorLeft || side == core.AnchorRight {
		return rect.X >= viewport.X && rect.X+rect.W <= viewport.X+viewport.W
	}
	return rect.Y >= viewport.Y && rect.Y+rect.H <= viewport.Y+viewport.H
}

func oppositeAnchor(side string) string {
	switch side {
	case core.AnchorAbove:
		return core.AnchorBelow
	case core.AnchorLeft:
		return core.AnchorRight
	case core.AnchorRight:
		return core.AnchorLeft
	default:
		return core.AnchorAbove
	}
}

func cursorAnchor(target *widgets.Node, st *state.WidgetState) core.Rect {
	x, y := target.Clip.X, target.Clip.Y
	switch target.Type {
	case "input", "textarea":
		if st != nil {
			rect := editors.Rect(target, st)
			lines := editors.Visual(target, st, rect.W, true)
			pos, dx, dy := lines.CursorView(rect, st)
			x, y = rect.X+pos[0]-dx, rect.Y+pos[1]-dy
		}
	case "custom":
		if target.Cache.CustomCursorSet {
			rect := ContentRect(target)
			x, y = rect.X+target.Cache.CustomCursorX, rect.Y+target.Cache.CustomCursorY
		}
	}
	return core.Rect{
		X: min(max(x, target.Clip.X), target.Clip.X+target.Clip.W-1),
		Y: min(max(y, target.Clip.Y), target.Clip.Y+target.Clip.H-1), W: 1, H: 1,
	}
}
