package engine

import (
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets/collections"
)

type collectionState = state.CollectionState

type collectionItem = collections.Item

func cloneCollectionState(s *collectionState) *collectionState { return state.CloneCollectionState(s) }

func isCollection(n *Node) bool { return collections.IsCollection(n) }

func (r *Runtime) collectionState(n *Node) (*WidgetState, *collectionState) {
	return collections.State(r.widgetContext(), n)
}

func validateCollection(n *Node) error { return collections.Validate(n) }

func (r *Runtime) collectionItems(n *Node, c *collectionState) []collectionItem {
	return collections.Items(r.widgetContext(), n, c)
}

func collectionOption(n *Node, key string, def bool) bool {
	return collections.Option(n, key, def)
}

func collectionPageSize(n *Node, cr Rect) int { return collections.PageSize(n, cr) }

func collectionVisiblePage(n *Node, body Rect, stride int) int {
	return collections.VisiblePage(n, body, stride)
}

func collectionBody(n *Node, cr Rect) Rect { return collections.Body(n, cr) }

func collectionStride(n *Node, items []collectionItem) int {
	return collections.Stride(n, items)
}

func collectionClamp(s *WidgetState, count int) { collections.Clamp(s, count) }

func collectionReveal(s *WidgetState, count, page int) { collections.Reveal(s, count, page) }

func collectionExpanded(c *collectionState, it collectionItem) bool {
	return collections.Expanded(c, it)
}

func collectionFileAllowed(n *Node, it collectionItem) bool {
	return collections.FileAllowed(n, it)
}

func collectionEventPayload(n *Node, index int, value any) map[string]any {
	return collections.EventPayload(n, index, value)
}

func (r *Runtime) collectionActivate(n *Node, s *WidgetState, c *collectionState, items []collectionItem) error {
	ctx := r.widgetContext()
	err := collections.Activate(ctx, n, s, items)
	r.syncWidgetContext(ctx)
	return err
}
