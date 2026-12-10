package collections

import (
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

const maxTableMarks = 10000

func handleTableKey(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, e *tcell.EventKey) (bool, error) {
	p, v := prepareTable(ctx, n, s, c, widgets.ContentRect(n))
	if target, step, ok := moveChoice(e, s.Selected, len(p.items), v.page, true); ok {
		return true, selectTableRow(ctx, n, s, c, p, p.nearest(target, step), false, false)
	}
	switch e.Key() {
	case tcell.KeyEnter:
		return true, activateTableRow(ctx, n, c, p, s.Selected)
	case tcell.KeyLeft, tcell.KeyRight:
		delta := 1
		if e.Key() == tcell.KeyLeft {
			delta = -1
		}
		if widgets.Flag(n, "sortable") && e.Modifiers()&tcell.ModAlt != 0 {
			column := max(1, min(p.order.Column+delta, len(p.spans)))
			if column != p.order.Column {
				setTableOrder(ctx, n, s, c, p, state.TableOrder{Column: column})
			}
		} else {
			c.X = max(0, min(v.maxX, c.X+delta))
		}
	case tcell.KeyRune:
		switch e.Rune() {
		case 's':
			if !widgets.Flag(n, "sortable") {
				return false, nil
			}
			sortTableBy(ctx, n, s, c, p, max(1, p.order.Column))
		case ' ':
			if !widgets.Flag(n, "multi_select") {
				return false, nil
			}
			toggleTableMark(c, p, s.Selected)
		default:
			return false, nil
		}
	}
	return true, nil
}

func handleTableMouse(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, e *tcell.EventMouse) (bool, error) {
	switch e.Buttons() {
	case tcell.WheelUp:
		return handleTableKey(ctx, n, s, c, tcell.NewEventKey(tcell.KeyUp, 0, 0))
	case tcell.WheelDown:
		return handleTableKey(ctx, n, s, c, tcell.NewEventKey(tcell.KeyDown, 0, 0))
	case tcell.WheelLeft:
		return handleTableKey(ctx, n, s, c, tcell.NewEventKey(tcell.KeyLeft, 0, 0))
	case tcell.WheelRight:
		return handleTableKey(ctx, n, s, c, tcell.NewEventKey(tcell.KeyRight, 0, 0))
	}
	if e.Buttons()&tcell.Button1 == 0 {
		return true, nil
	}
	cr := widgets.ContentRect(n)
	p, v := prepareTable(ctx, n, s, c, cr)
	x, y := e.Position()
	if y == cr.Y && x >= v.columns.X && x < v.columns.X+v.columns.W && Option(n, "show_header", true) && widgets.Flag(n, "sortable") {
		x += c.X - v.columns.X
		for i, span := range p.spans {
			if x >= span.Start && x < span.Start+span.Size {
				sortTableBy(ctx, n, s, c, p, i+1)
				break
			}
		}
		return true, nil
	}
	if x < v.body.X || x >= v.body.X+v.body.W || y < v.body.Y || y-v.body.Y >= min(v.body.H, v.page) {
		return true, nil
	}
	toggle := widgets.Flag(n, "multi_select") && (x < cr.X+v.markerWidth || e.Modifiers()&tcell.ModCtrl != 0)
	return true, selectTableRow(ctx, n, s, c, p, s.Scroll+y-v.body.Y, !toggle, toggle)
}

func sortTableBy(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, p *tableProjection, column int) {
	setTableOrder(ctx, n, s, c, p, state.TableOrder{Column: column, Desc: p.order.Column == column && !p.order.Desc})
}

func setTableOrder(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, p *tableProjection, order state.TableOrder) {
	oldIndex := s.Selected
	c.Table.Order = order
	next := tableItems(ctx, n, c)
	if !p.selectable(oldIndex) || c.ChoiceID != "" {
		next.restore(s, c)
		return
	}
	next.choose(s, c, tableRowIndex(next, p.items[oldIndex]))
}

func tableRowIndex(p *tableProjection, row Item) int {
	if row.ID != "" {
		return p.indexOf(row.ID)
	}
	return slices.IndexFunc(p.items, func(it Item) bool { return it.Index == row.Index && state.EqualValue(it.Value, row.Value) })
}

func selectTableRow(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, p *tableProjection, index int, activate, toggle bool) error {
	if !p.selectable(index) {
		return nil
	}
	old := saveChoice(s, c)
	p.choose(s, c, index)
	if action := widgets.Str(n, "on_change", ""); action != "" && old.selected != index {
		item := p.items[index]
		if err := ctx.Dispatch(core.OriginWidget, n.ID, action, tableEvent(n, c, p, index)); err != nil {
			old.restore(ctx, n.ID)
			return err
		}
		n = liveChoiceNode(ctx, n.ID, "table")
		if n == nil || !activate && !toggle {
			return nil
		}
		_, c = State(ctx, n)
		p = tableItems(ctx, n, c)
		index = tableRowIndex(p, item)
	}
	if toggle && widgets.Flag(n, "multi_select") {
		toggleTableMark(c, p, index)
	}
	if activate {
		return activateTableRow(ctx, n, c, p, index)
	}
	return nil
}

func activateTableRow(ctx *widgets.Context, n *widgets.Node, c *state.CollectionState, p *tableProjection, index int) error {
	if action := widgets.Str(n, "on_select", ""); action != "" && p.selectable(index) {
		return ctx.Dispatch(core.OriginWidget, n.ID, action, tableEvent(n, c, p, index))
	}
	return nil
}

func tableMark(p *tableProjection, index int) (state.TableMark, bool) {
	if !p.selectable(index) {
		return state.TableMark{}, false
	}
	item := p.items[index]
	if item.ID != "" {
		return state.TableMark{ID: item.ID}, p.indexOf(item.ID) == index
	}
	return state.TableMark{Index: item.Index}, true
}

func tableMarked(c *state.CollectionState, p *tableProjection, index int) bool {
	mark, ok := tableMark(p, index)
	return ok && c.Table.Marks[mark]
}

func toggleTableMark(c *state.CollectionState, p *tableProjection, index int) {
	mark, ok := tableMark(p, index)
	if !ok {
		return
	}
	if c.Table.Marks[mark] {
		delete(c.Table.Marks, mark)
	} else if len(c.Table.Marks) < maxTableMarks {
		if c.Table.Marks == nil {
			c.Table.Marks = make(map[state.TableMark]bool)
		}
		c.Table.Marks[mark] = true
	}
}

func tableEvent(n *widgets.Node, c *state.CollectionState, p *tableProjection, index int) map[string]any {
	row := p.items[index]
	event := EventPayload(n, row.Index, row.Value)
	if row.ID != "" {
		event["row_id"] = row.ID
	}
	if widgets.Flag(n, "multi_select") {
		ids, indices := []any{}, []any{}
		if len(c.Table.Marks) > 0 {
			for _, item := range p.data.items {
				mark := state.TableMark{ID: item.ID}
				if item.ID == "" {
					mark.Index = item.Index
				} else if p.indexOf(item.ID) < 0 {
					continue
				}
				if c.Table.Marks[mark] {
					indices = append(indices, item.Index)
					if item.ID != "" {
						ids = append(ids, item.ID)
					}
				}
			}
		}
		event["selected_ids"], event["selected_indices"] = ids, indices
	}
	return event
}
