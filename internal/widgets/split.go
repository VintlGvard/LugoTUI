package widgets

import (
	"errors"
	"math"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

func Split(first, second *Node) *Node { return NewNode("split", first, second) }

func (n *Node) Ratio(fraction float64) *Node {
	delete(n.Props, "split_size")
	return n.Prop("ratio", fraction)
}

func (n *Node) SplitSize(cells int) *Node {
	delete(n.Props, "ratio")
	return n.Prop("split_size", cells)
}

func (n *Node) MinSize(cells int) *Node { return n.Prop("min_size", cells) }

func ValidateSplit(n *Node) error {
	if len(n.Children) != 2 {
		return errors.New("split requires exactly two panes")
	}
	if _, sized := n.Props["split_size"]; sized && n.Props["ratio"] != nil {
		return errors.New("split accepts ratio or split_size, not both")
	}
	return nil
}

func splitSpec(n *Node) state.SplitSpec {
	spec := state.SplitSpec{Vertical: Str(n, "axis", "") == "vertical", Initial: Num(n, "ratio", .5)}
	if size, ok := core.FloatVal(n.Props["split_size"]); ok {
		spec.Fixed, spec.Initial = true, size
	}
	return spec
}

func splitState(s *state.WidgetState, spec state.SplitSpec) *state.SplitState {
	if s != nil && s.Primitive != nil && s.Primitive.Split != nil && s.Primitive.Split.Spec == spec {
		return s.Primitive.Split
	}
	return nil
}

func ReconcileSplit(n *Node, s *state.WidgetState) *state.WidgetState {
	if s.Primitive == nil || s.Primitive.Split == nil || s.Primitive.Split.Spec == splitSpec(n) {
		return s
	}
	next := *s
	primitive := *s.Primitive
	primitive.Split = nil
	next.Primitive = &primitive
	return &next
}

func splitEdit(s *state.WidgetState, spec state.SplitSpec) *state.SplitState {
	if split := splitState(s, spec); split != nil {
		return split
	}
	if s.Primitive == nil {
		s.Primitive = &state.PrimitiveState{}
	}
	s.Primitive.Split = &state.SplitState{Spec: spec, Position: spec.Initial}
	return s.Primitive.Split
}

func splitLimits(n *Node, bounds core.Rect, vertical bool) (divider, space, minimum int) {
	length := bounds.W
	if vertical {
		length = bounds.H
	}
	divider = min(1, length)
	space = max(0, length-divider)
	return divider, space, min(int(Num(n, "min_size", 1)), space/2)
}

func SplitRects(n *Node, s *state.WidgetState, bounds core.Rect) (first, divider, second core.Rect) {
	spec := splitSpec(n)
	thickness, space, minimum := splitLimits(n, bounds, spec.Vertical)
	position := spec.Initial
	if split := splitState(s, spec); split != nil {
		position = split.Position
	}
	if !spec.Fixed {
		position *= float64(space)
	}
	before := min(max(minimum, int(math.Round(position))), space-minimum)
	after := space - before
	if spec.Vertical {
		return core.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: before},
			core.Rect{X: bounds.X, Y: bounds.Y + before, W: bounds.W, H: thickness},
			core.Rect{X: bounds.X, Y: bounds.Y + before + thickness, W: bounds.W, H: after}
	}
	return core.Rect{X: bounds.X, Y: bounds.Y, W: before, H: bounds.H},
		core.Rect{X: bounds.X + before, Y: bounds.Y, W: thickness, H: bounds.H},
		core.Rect{X: bounds.X + before + thickness, Y: bounds.Y, W: after, H: bounds.H}
}

func moveSplit(ctx *Context, n *Node, s *state.WidgetState, bounds core.Rect, cells, old int, spec state.SplitSpec) {
	_, space, minimum := splitLimits(n, bounds, spec.Vertical)
	cells = min(max(minimum, cells), space-minimum)
	if cells == old || space == 0 {
		return
	}
	position := float64(cells)
	if !spec.Fixed {
		position /= float64(space)
	}
	splitEdit(s, spec).Position = position
	ctx.LayoutDirty = true
}

func handleSplit(ctx *Context, n *Node, e *tcell.EventKey) (bool, error) {
	s := ctx.State[n.ID]
	if s == nil || Flag(n, "disabled") || e.Modifiers() != 0 || SplitDragging(n, s) {
		return false, nil
	}
	spec := splitSpec(n)
	bounds := ContentRect(n)
	first, _, _ := SplitRects(n, s, bounds)
	prev, next, old := tcell.KeyLeft, tcell.KeyRight, first.W
	if spec.Vertical {
		prev, next, old = tcell.KeyUp, tcell.KeyDown, first.H
	}
	switch e.Key() {
	case prev:
		moveSplit(ctx, n, s, bounds, old-1, old, spec)
	case next:
		moveSplit(ctx, n, s, bounds, old+1, old, spec)
	default:
		return false, nil
	}
	return true, nil
}

func SplitDragging(n *Node, s *state.WidgetState) bool {
	if n == nil || n.Type != "split" {
		return false
	}
	split := splitState(s, splitSpec(n))
	return split != nil && split.Dragging
}

func CancelSplitDrag(ctx *Context, n *Node) bool {
	if n == nil || n.Type != "split" {
		return false
	}
	s := ctx.State[n.ID]
	if s == nil || s.Primitive == nil || s.Primitive.Split == nil || !s.Primitive.Split.Dragging {
		return false
	}
	split := s.Primitive.Split
	ctx.LayoutDirty = ctx.LayoutDirty || split.Start != split.Position
	split.Position, split.Dragging = split.Start, false
	return true
}

func pointerSplit(ctx *Context, n *Node, ev core.MouseEvent) (bool, error) {
	s := ctx.State[n.ID]
	if s == nil || ev.Button != core.MouseLeft {
		return false, nil
	}
	spec, bounds := splitSpec(n), ContentRect(n)
	first, divider, _ := SplitRects(n, s, bounds)
	if ev.Action == core.MousePress {
		hit := divider.Intersect(n.Clip)
		if ev.X < hit.X || ev.X >= hit.X+hit.W || ev.Y < hit.Y || ev.Y >= hit.Y+hit.H {
			return false, nil
		}
		split := splitEdit(s, spec)
		split.Start, split.Dragging = split.Position, true
		return true, nil
	}
	split := splitState(s, spec)
	if split == nil || !split.Dragging || ev.Action != core.MouseDrag && ev.Action != core.MouseRelease {
		return false, nil
	}
	if spec.Vertical {
		moveSplit(ctx, n, s, bounds, ev.LocalY, first.H, spec)
	} else {
		moveSplit(ctx, n, s, bounds, ev.LocalX, first.W, spec)
	}
	if ev.Action == core.MouseRelease {
		split.Dragging = false
	}
	return true, nil
}

func paintSplit(ctx *Context, screen tcell.Screen, n *Node, style tcell.Style, bounds, clip core.Rect) {
	_, divider, _ := SplitRects(n, ctx.State[n.ID], bounds)
	glyph := '│'
	if Str(n, "axis", "") == "vertical" {
		glyph = '─'
	}
	visible := divider.Intersect(clip)
	for y := visible.Y; y < visible.Y+visible.H; y++ {
		for x := visible.X; x < visible.X+visible.W; x++ {
			terminal.PutRune(screen, x, y, glyph, style, visible)
		}
	}
}
