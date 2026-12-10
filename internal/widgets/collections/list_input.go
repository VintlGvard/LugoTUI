package collections

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func handleListKey(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, e *tcell.EventKey) (bool, error) {
	p := listItems(ctx, n, c)
	p.restore(s, c)
	always := widgets.Flag(n, "always_filter")
	filterable := listFilterable(n)
	if CapturesFilterKey(ctx, n, e) {
		if !always && (e.Key() == tcell.KeyEscape || e.Key() == tcell.KeyEnter) {
			c.Editing = false
			return true, nil
		}
		next, err := editFilterQuery(c.Query, e)
		if err != nil {
			return true, err
		}
		return true, changeListQuery(ctx, n, s, c, p, next)
	}
	if filterable && e.Key() == tcell.KeyRune && e.Rune() == '/' {
		c.Editing = true
		return true, nil
	}
	if listUnavailable(n) {
		return true, nil
	}
	if e.Key() == tcell.KeyEnter {
		return true, activateListItem(ctx, n, p, s.Selected)
	}
	page := VisiblePage(n, Body(n, widgets.ContentRect(n)), listStride(n, p))
	if target, step, ok := moveChoice(e, s.Selected, len(p.items), page, filterable); ok {
		return true, selectListItem(ctx, n, s, c, p, p.nearest(target, step), false)
	}
	return !filterable, nil
}

func handleListMouse(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, e *tcell.EventMouse) (bool, error) {
	p := listItems(ctx, n, c)
	p.restore(s, c)
	regions := listRegions(n, widgets.ContentRect(n))
	body := regions.body
	buttons := e.Buttons()
	x, y := e.Position()
	if buttons&tcell.Button1 != 0 && y == regions.filter && x >= body.X && x < body.X+body.W {
		c.Editing = true
		return true, nil
	}
	if listUnavailable(n) {
		return true, nil
	}
	delta := 3
	if listFilterable(n) {
		delta = 1
	}
	if buttons&tcell.WheelUp != 0 {
		return true, selectListItem(ctx, n, s, c, p, p.nearest(s.Selected-delta, -1), false)
	}
	if buttons&tcell.WheelDown != 0 {
		return true, selectListItem(ctx, n, s, c, p, p.nearest(s.Selected+delta, 1), false)
	}
	if buttons&tcell.Button1 == 0 {
		return true, nil
	}
	if x < body.X || x >= body.X+body.W {
		return true, nil
	}
	if y < body.Y || y >= body.Y+body.H {
		return true, nil
	}
	stride := listStride(n, p)
	page := VisiblePage(n, body, stride)
	revealChoice(s, len(p.items), page)
	row := (y - body.Y) / stride
	index := s.Scroll + row
	if row >= page || !p.selectable(index) {
		return true, nil
	}
	return true, selectListItem(ctx, n, s, c, p, index, true)
}

func activateListItem(ctx *widgets.Context, n *widgets.Node, p *listProjection, index int) error {
	if listUnavailable(n) || !p.selectable(index) {
		return nil
	}
	if action := widgets.Str(n, "on_select", ""); action != "" {
		return ctx.Dispatch(core.OriginWidget, n.ID, action, listEvent(n, p.items[index]))
	}
	return nil
}

func selectListItem(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, p *listProjection, next int, activate bool) error {
	if !p.selectable(next) {
		return nil
	}
	old := saveChoice(s, c)
	p.choose(s, c, next)
	action := widgets.Str(n, "on_highlight", "")
	highlight := action != ""
	if action == "" && widgets.Flag(n, "filterable") {
		action = widgets.Str(n, "on_change", "")
	}
	if action != "" && next != old.selected {
		item := p.items[next]
		event := listEvent(n, item)
		if highlight {
			event["query"] = c.Query
		}
		if err := ctx.Dispatch(core.OriginWidget, n.ID, action, event); err != nil {
			old.restore(ctx, n.ID)
			return err
		}
		live := liveList(ctx, n.ID)
		if !activate || live == nil || ctx.Focus != n.ID {
			return nil
		}
		n = live
		_, c = State(ctx, n)
		p = listItems(ctx, n, c)
		if item.ID != "" {
			next = p.indexOf(item.ID)
		} else if !p.selectable(next) || !state.EqualValue(item.Value, p.items[next].Value) {
			return nil
		}
	}
	if activate {
		return activateListItem(ctx, n, p, next)
	}
	return nil
}

type savedChoice struct {
	selected, scroll int
	id, query        string
	hasChoice        bool
}

func saveChoice(s *state.WidgetState, c *state.CollectionState) savedChoice {
	return savedChoice{s.Selected, s.Scroll, c.ChoiceID, c.Query, c.HasChoice}
}

func (p savedChoice) restore(ctx *widgets.Context, id string) {
	if s := ctx.State[id]; s != nil && s.Collection != nil {
		s.Selected, s.Scroll = p.selected, p.scroll
		s.Collection.ChoiceID, s.Collection.HasChoice, s.Collection.Query = p.id, p.hasChoice, p.query
	}
}

func liveList(ctx *widgets.Context, id string) *widgets.Node {
	n := ctx.Nodes[id]
	if n != nil && n.Type == "list" && !widgets.Flag(n, "disabled") && !widgets.Flag(n, "hidden") && !listUnavailable(n) {
		return n
	}
	return nil
}

func dispatchListHighlight(ctx *widgets.Context, n *widgets.Node, item Item, query, action string) error {
	event := listEvent(n, item)
	event["query"] = query
	return ctx.Dispatch(core.OriginWidget, n.ID, action, event)
}

func PasteListFilter(ctx *widgets.Context, n *widgets.Node, clean string) error {
	if clean == "" {
		return nil
	}
	s, c := State(ctx, n)
	next, err := appendFilterQuery(c.Query, clean)
	if err != nil {
		return err
	}
	return changeListQuery(ctx, n, s, c, listItems(ctx, n, c), next)
}

func changeListQuery(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, p *listProjection, query string) error {
	if query == c.Query {
		return nil
	}
	p.restore(s, c)
	old := saveChoice(s, c)
	previous, hadPrevious := Item{}, p.selectable(s.Selected)
	if hadPrevious {
		previous = p.items[s.Selected]
	}
	c.Query = query
	p = listItems(ctx, n, c)
	p.choose(s, c, matchOrFirst(p.choices, old.id))
	s.Scroll = 0
	if action := widgets.Str(n, "on_change", ""); action != "" {
		if err := ctx.Dispatch(core.OriginWidget, n.ID, action, map[string]any{"id": n.ID, "value": query, "query": query}); err != nil {
			old.restore(ctx, n.ID)
			return err
		}
		n = liveList(ctx, n.ID)
		if n == nil || ctx.Focus != n.ID {
			return nil
		}
		s, c = State(ctx, n)
		p = listItems(ctx, n, c)
		p.restore(s, c)
	}
	if action := widgets.Str(n, "on_highlight", ""); action != "" && !listUnavailable(n) && p.selectable(s.Selected) {
		item := p.items[s.Selected]
		if hadPrevious && (old.id != "" && item.ID == old.id || old.id == "" && item.Index == previous.Index && state.EqualValue(item.Value, previous.Value)) {
			return nil
		}
		return dispatchListHighlight(ctx, n, item, c.Query, action)
	}
	return nil
}
