package widgets

import (
	"errors"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
)

func ToastHostProps() map[string]any {
	return map[string]any{"layer": string(core.LayerToast), "right": 0, "bottom": 0,
		"width": 44, "max_width": "100%", "max_height": "100%", "justify": "end"}
}

func ToastHost(toasts ...*Node) *Node {
	return NewNode("toast_host", toasts...).PropsMap(ToastHostProps())
}

func Toast(id, message string, severity ...string) *Node {
	n := NewNode("toast").SetID(id).Text(message)
	if len(severity) != 0 {
		n.Severity(severity[0])
	}
	return n
}

func (n *Node) TTL(milliseconds int) *Node { return n.Prop("ttl", milliseconds) }

func ValidateToastNode(n *Node) error {
	if Flag(n, "modal") || Flag(n, "focusable") || n.RawKey != nil || n.PasteFn != nil || Str(n, "backdrop", "") != "" {
		return errors.New("toast notifications must be non-modal and non-focusable")
	}
	if n.Type == "toast" {
		if len(n.Children) != 0 || IsPortalNode(n) {
			return errors.New("toast cannot have children or supply its own portal")
		}
		return nil
	}
	if layer, _, _ := NodeLayer(n); layer != core.LayerToast || HasAnchor(n) {
		return errors.New("toast_host must use the toast layer without an anchor")
	}
	if len(n.Children) > 8 {
		return errors.New("toast_host accepts up to 8 notifications")
	}
	for _, child := range n.Children {
		if child == nil || child.Type != "toast" {
			return errors.New("toast_host accepts only toast children")
		}
	}
	return nil
}

func ToastDismissed(n *Node, st *state.WidgetState) bool {
	return st != nil && st.Primitive != nil && st.Primitive.TimedOut && st.Primitive.Duration == Num(n, "ttl", 3000)
}

func toastLifetime(ctx *Context, n *Node, now time.Time) *state.PrimitiveState {
	st := ctx.State[n.ID]
	if st == nil {
		st = &state.WidgetState{Anchor: -1}
		ctx.State[n.ID] = st
	}
	if st.Primitive == nil {
		st.Primitive = &state.PrimitiveState{}
	}
	p := st.Primitive
	if ttl := Num(n, "ttl", 3000); !p.Initialized || p.Duration != ttl {
		p.Duration, p.Last, p.Initialized, p.TimedOut = ttl, now, true, false
	}
	return p
}

func ToastNeedsTick(ctx *Context, n *Node) bool {
	if Num(n, "ttl", 3000) == 0 || ToastDismissed(n, ctx.State[n.ID]) {
		return false
	}
	if ctx.Clock != nil {
		toastLifetime(ctx, n, ctx.Clock.Now())
	}
	return true
}

func TickToast(ctx *Context, n *Node, now time.Time) {
	if Num(n, "ttl", 3000) == 0 {
		return
	}
	p := toastLifetime(ctx, n, now)
	if !p.TimedOut && now.Sub(p.Last) >= time.Duration(p.Duration)*time.Millisecond {
		dismissToast(ctx, p)
	}
}

func dismissToast(ctx *Context, p *state.PrimitiveState) {
	p.TimedOut = true
	ctx.LayoutDirty = true
	ctx.AnimationRevision++
}

func pointerToast(ctx *Context, n *Node, ev core.MouseEvent) (bool, error) {
	if ev.Action != core.MousePress || ev.Button != core.MouseLeft {
		return false, nil
	}
	dismissToast(ctx, toastLifetime(ctx, n, time.Time{}))
	return true, nil
}
