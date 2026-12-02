package engine

import (
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
	"github.com/gdamore/tcell/v2"
)

func (r *Runtime) keyCollection(n *Node, e *tcell.EventKey) (bool, error) {
	ctx := r.widgetContext()
	handled, err := collections.HandleKey(ctx, n, e)
	r.syncWidgetContext(ctx)
	return handled, err
}

func (r *Runtime) mouseCollection(n *Node, e *tcell.EventMouse) (bool, error) {
	ctx := r.widgetContext()
	handled, err := collections.HandleMouse(ctx, n, e)
	r.syncWidgetContext(ctx)
	return handled, err
}
