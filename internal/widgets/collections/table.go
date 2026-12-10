package collections

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type tableData struct {
	source, columns []any
	tracks          []core.GridTrack
	natural         []int
	items           []Item
	sortLabels      bool
}

type tableProjection struct {
	choices
	data       *tableData
	order      state.TableOrder
	width      int
	spans      []layout.TrackSpan
	totalWidth int
}

func validateTable(n *widgets.Node) error {
	cols, ok := Array(n.Props["columns"])
	if !ok || len(cols) == 0 {
		return fmt.Errorf("table columns must be a nonempty array")
	}
	for _, col := range cols {
		if err := validateTableColumn(col); err != nil {
			return err
		}
	}
	if raw, ok := n.Props["sort_column"]; ok {
		column, isNumber := core.FloatVal(raw)
		if _, positive := Number(raw); !isNumber || column != 0 && (!positive || column > float64(len(cols))) {
			return fmt.Errorf("sort_column must be 0 or a one-based column index")
		}
	}
	rows, ok := Array(n.Props["rows"])
	if !ok {
		return fmt.Errorf("table rows must be an array")
	}
	ids := make(map[string]struct{})
	for _, row := range rows {
		if m, ok := row.(map[string]any); ok {
			if err := checkKeys(m, "id", "cells"); err != nil {
				return err
			}
			id, _ := m["id"].(string)
			_, duplicate := ids[id]
			if id == "" || len(id) > core.MaxIDBytes || duplicate {
				return fmt.Errorf("table row id must be a unique nonempty string of at most %d bytes", core.MaxIDBytes)
			}
			ids[id] = struct{}{}
			row = m["cells"]
		}
		cells, ok := Array(row)
		if !ok || len(cells) != len(cols) {
			return fmt.Errorf("table row must have %d cells", len(cols))
		}
		for _, cell := range cells {
			if err := validateTableCell(cell); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateTableColumn(value any) error {
	m, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("table column must be an object")
	}
	if err := checkKeys(m, "title", "width", "align"); err != nil {
		return err
	}
	if _, ok := m["title"].(string); !ok {
		return fmt.Errorf("table column title must be string")
	}
	if _, ok := tableTrack(m["width"]); !ok {
		return fmt.Errorf("table column width must be a positive integer, percentage, auto, or a fraction (e.g. 1fr)")
	}
	return validateCellAlign(m)
}

func validateTableCell(value any) error {
	if _, ok := value.(string); ok {
		return nil
	}
	m, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("table cells must be strings or cell objects")
	}
	if err := checkKeys(m, "text", "fg", "bg", "align", "bold"); err != nil {
		return err
	}
	if _, ok := m["text"].(string); !ok {
		return fmt.Errorf("table cell text must be string")
	}
	for _, key := range []string{"fg", "bg"} {
		if v, ok := m[key]; ok {
			if _, ok := v.(string); !ok {
				return fmt.Errorf("table cell %s must be string", key)
			}
		}
	}
	if v, ok := m["bold"]; ok {
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("table cell bold must be boolean")
		}
	}
	return validateCellAlign(m)
}

func validateCellAlign(fields map[string]any) error {
	if v, ok := fields["align"]; ok && v != "left" && v != "right" && v != "center" {
		return fmt.Errorf("table alignment must be left, right, or center")
	}
	return nil
}

func tableTrack(v any) (core.GridTrack, bool) {
	if v == nil {
		return core.GridTrack{}, true
	}
	if _, ok := v.(string); ok {
		return core.ParseGridTrack(v)
	}
	width, ok := Number(v)
	return core.GridTrack{Kind: core.GridFixed, Value: float64(width)}, ok
}

func tableCells(row any) []any {
	if m, ok := row.(map[string]any); ok {
		row = m["cells"]
	}
	cells, _ := Array(row)
	return cells
}

func tableCell(cells []any, column int) (string, map[string]any) {
	if column < 0 || column >= len(cells) {
		return "", nil
	}
	if label, ok := cells[column].(string); ok {
		return label, nil
	}
	fields, _ := cells[column].(map[string]any)
	label, _ := fields["text"].(string)
	return label, fields
}

func tableItems(ctx *widgets.Context, n *widgets.Node, c *state.CollectionState) *tableProjection {
	cols, _ := Array(n.Props["columns"])
	rows, _ := Array(n.Props["rows"])
	if key := widgets.Str(n, "source", ""); key != "" {
		rows = ctx.Items(n)
	}
	declared := state.TableOrder{Column: int(widgets.Num(n, "sort_column", 0)), Desc: widgets.Flag(n, "sort_desc")}
	order := declared
	var old *tableProjection
	if c != nil {
		if c.Table == nil || c.Table.Declared != declared {
			if c.Table == nil {
				c.Table = &state.TableState{}
			}
			c.Table.Declared, c.Table.Order = declared, declared
		}
		order = c.Table.Order
		old, _ = c.Projection.(*tableProjection)
		if old != nil && !sameArray(old.data.source, rows) {
			maps.DeleteFunc(c.Table.Marks, func(key state.TableMark, _ bool) bool { return key.ID == "" })
		}
	}
	if order.Column < 0 || order.Column > len(cols) {
		order = declared
	}
	sortLabels := widgets.Flag(n, "sortable") || order.Column > 0
	var data *tableData
	if old != nil && old.data.sortLabels == sortLabels && sameArray(old.data.columns, cols) && sameArray(old.data.source, rows) {
		if old.order == order {
			return old
		}
		data = old.data
	} else {
		data = buildTableData(rows, cols, sortLabels)
	}
	p := &tableProjection{choices: indexChoices(sortTableRows(data.items, order), 0), data: data, order: order, width: -1}
	if old != nil && old.data == data {
		p.width, p.spans, p.totalWidth = old.width, old.spans, old.totalWidth
	}
	if c != nil {
		c.Projection = p
	}
	return p
}

func buildTableData(rows, cols []any, sortLabels bool) *tableData {
	d := &tableData{
		source: rows, columns: cols, sortLabels: sortLabels,
		tracks: make([]core.GridTrack, len(cols)), natural: make([]int, len(cols)),
		items: make([]Item, 0, len(rows)),
	}
	var auto []int
	for i, col := range cols {
		fields, _ := col.(map[string]any)
		d.tracks[i], _ = tableTrack(fields["width"])
		if d.tracks[i].Kind == core.GridAuto {
			label, _ := fields["title"].(string)
			d.natural[i] = max(1, text.TextWidth(label))
			if sortLabels {
				d.natural[i] += 2
			}
			auto = append(auto, i)
		}
	}
	for i, value := range rows {
		var id string
		if m, ok := value.(map[string]any); ok {
			id, _ = m["id"].(string)
			if id == "" || len(id) > core.MaxIDBytes || tableCells(value) == nil {
				continue
			}
		}
		d.items = append(d.items, Item{ID: id, Index: i + 1, Value: value})
		if len(auto) != 0 {
			cells := tableCells(value)
			for _, j := range auto {
				label, _ := tableCell(cells, j)
				d.natural[j] = max(d.natural[j], text.TextWidth(label))
			}
		}
	}
	return d
}

func sortTableRows(items []Item, order state.TableOrder) []Item {
	if order.Column <= 0 || len(items) < 2 {
		return items
	}
	type sortKey struct {
		index int
		label string
	}
	keys := make([]sortKey, len(items))
	for i, row := range items {
		label, _ := tableCell(tableCells(row.Value), order.Column-1)
		keys[i] = sortKey{i, strings.ToLower(label)}
	}
	slices.SortStableFunc(keys, func(a, b sortKey) int {
		if order.Desc {
			return cmp.Compare(b.label, a.label)
		}
		return cmp.Compare(a.label, b.label)
	})
	ordered := make([]Item, len(items))
	for i, key := range keys {
		ordered[i] = items[key.index]
	}
	return ordered
}

func (p *tableProjection) withWidth(c *state.CollectionState, width int) *tableProjection {
	if p.width == width {
		return p
	}
	next := *p
	next.width = width
	next.spans, next.totalWidth = layout.ResolveTrackSpans(p.data.tracks, p.data.natural, width, 1)
	c.Projection = &next
	return &next
}
