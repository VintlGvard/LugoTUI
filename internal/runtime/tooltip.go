package runtime

import (
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func (r *Runtime) updateTooltips(now time.Time, advance bool) (waiting bool) {
	for _, n := range r.Nodes {
		if n.Type != "tooltip" {
			continue
		}
		st := r.State[n.ID]
		var prev *state.TooltipState
		if st != nil && st.Primitive != nil {
			prev = st.Primitive.Tooltip
		}
		if prev != nil && prev.Target == r.hoveredID {
			target := r.Nodes[prev.Target]
			if target == nil || prev.Bounds != target.Clip || prev.Width != r.lastLayoutW || prev.Height != r.lastLayoutH {
				r.hoveredID = ""
			}
		}
		target := r.tooltipTrigger(n)
		if target == nil {
			if prev != nil {
				st.Primitive.Tooltip = nil
				r.tooltipVisibilityChanged(prev.Shown)
			}
			continue
		}
		next := state.TooltipState{Target: target.ID, Bounds: target.Clip, Width: r.lastLayoutW, Height: r.lastLayoutH,
			DelayMS: widgets.TooltipDelayMS(n), TTLMS: widgets.TooltipTTLMS(n), Started: now}
		if prev != nil && prev.Target == next.Target && prev.Bounds == next.Bounds &&
			prev.Width == next.Width && prev.Height == next.Height && prev.DelayMS == next.DelayMS && prev.TTLMS == next.TTLMS {
			next = *prev
		}
		if !next.Dismissed && advance {
			elapsed := now.Sub(next.Started)
			if next.TTLMS > 0 && elapsed >= time.Duration(next.DelayMS+next.TTLMS)*time.Millisecond {
				next.Shown, next.Dismissed = false, true
			} else if elapsed >= time.Duration(next.DelayMS)*time.Millisecond {
				next.Shown = true
			}
		}
		if prev == nil || *prev != next {
			if st == nil {
				st = &state.WidgetState{Anchor: -1}
				r.State[n.ID] = st
			}
			if st.Primitive == nil {
				st.Primitive = &state.PrimitiveState{}
			}
			retained := next
			st.Primitive.Tooltip = &retained
			r.tooltipVisibilityChanged(next.Shown != (prev != nil && prev.Shown))
		}
		waiting = waiting || !next.Dismissed && (!next.Shown || next.TTLMS > 0)
	}
	return waiting
}

func (r *Runtime) needsTooltipMotion() bool {
	if !r.layoutSizeKnown {
		return true
	}
	for _, n := range r.Nodes {
		if n.Type == "tooltip" && n.Cache.TooltipReachable {
			return true
		}
	}
	return false
}

func (r *Runtime) tooltipTrigger(n *widgets.Node) *widgets.Node {
	if !n.Cache.TooltipReachable || r.windowUnfocused || widgets.Flag(n, "hidden") {
		return nil
	}
	spec, err := core.ParseAnchor(n.Props["anchor"])
	if err != nil || spec.TargetID != r.Focus && spec.TargetID != r.hoveredID {
		return nil
	}
	target := r.Nodes[spec.TargetID]
	if target == nil || widgets.Hidden(target) || widgets.Flag(target, "disabled") || !r.overlayIndex.InScope(target) {
		return nil
	}
	return target
}

func (r *Runtime) tooltipVisibilityChanged(changed bool) {
	if changed {
		r.layoutValid = false
		r.AnimationRevision++
	}
}

func (r *Runtime) dismissTooltips() {
	for id, n := range r.Nodes {
		st := r.State[id]
		if n.Type != "tooltip" || st == nil || st.Primitive == nil || st.Primitive.Tooltip == nil || st.Primitive.Tooltip.Dismissed {
			continue
		}
		tip := *st.Primitive.Tooltip
		r.tooltipVisibilityChanged(tip.Shown)
		tip.Shown, tip.Dismissed = false, true
		st.Primitive.Tooltip = &tip
	}
}
