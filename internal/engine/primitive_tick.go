package engine

import (
	"time"

	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets/primitives"
	"github.com/gdamore/tcell/v2"
)

func (r *Runtime) Tick(now time.Time) error {
	if r.isClosed() {
		return nil
	}
	ctx := r.widgetContext()
	err := primitives.Tick(ctx, now)
	r.syncWidgetContext(ctx)
	return err
}

func (r *Runtime) NeedsTick() bool {
	if r.isClosed() {
		return false
	}
	return primitives.NeedsTick(r.widgetContext())
}

func primitiveClock(n *Node, d time.Duration, countdown bool) string {
	return primitives.Clock(n, d, countdown)
}

func (r *Runtime) paintPrimitive(screen tcell.Screen, n *Node, st tcell.Style, cr, clip Rect) bool {
	return primitives.Paint(r.widgetContext(), screen, n, st, cr, clip)
}

func (r *Runtime) keyPrimitive(n *Node, e *tcell.EventKey) (bool, error) {
	ctx := r.widgetContext()
	handled, err := primitives.HandleKey(ctx, n, e)
	r.syncWidgetContext(ctx)
	return handled, err
}

func primitiveKeyMatches(key string, e *tcell.EventKey) bool {
	return terminal.KeyMatches(key, e)
}

func (r *Runtime) bindingKey(e *tcell.EventKey) (bool, error) {
	if r.Root == nil {
		return false, nil
	}
	ctx := r.widgetContext()
	handled, err := primitives.HandleBindingKey(ctx, r.scope(), e)
	r.syncWidgetContext(ctx)
	return handled, err
}
