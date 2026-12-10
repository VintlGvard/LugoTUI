package collections

import (
	"fmt"
	"slices"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestTableProjectionWidthsAndInvalidation(t *testing.T) {
	n := widgets.RichTable([]widgets.TableColumnSpec{
		{Title: "A", Width: 6}, {Title: "B", Width: "25%"}, {Title: "界"}, {Title: "D", Width: "2fr"},
	}, nil).SetID("table").Source("rows").Sortable(true)
	rows := []any{map[string]any{"id": "row", "cells": []any{"a", "b", "界界é", "d"}}}
	ctx := &widgets.Context{Data: map[string]any{"rows": rows}}
	s, c := State(ctx, n)
	p, _ := prepareTable(ctx, n, s, c, core.Rect{W: 20, H: 4})
	want := []layout.TrackSpan{{Start: 0, Size: 6}, {Start: 7, Size: 5}, {Start: 13, Size: 5}, {Start: 19, Size: 1}}
	if p.totalWidth != 20 || !slices.Equal(p.spans, want) {
		t.Fatalf("20 columns: %v, span %d", p.spans, p.totalWidth)
	}
	toggleTableMark(c, p, s.Selected)
	ctx.Revision++
	clone := state.CloneCollectionState(c)
	if tableItems(ctx, n, clone) != p || !tableMarked(clone, p, 0) {
		t.Fatal("unrelated commit/clone discarded the projection or marks")
	}
	toggleTableMark(clone, p, 0)
	if !tableMarked(c, p, 0) {
		t.Fatal("a draft table changed live marks")
	}
	next, _ := prepareTable(ctx, n, s, c, core.Rect{W: 30, H: 4})
	want = []layout.TrackSpan{{Start: 0, Size: 6}, {Start: 7, Size: 8}, {Start: 16, Size: 5}, {Start: 22, Size: 8}}
	if next == p || next.data != p.data || next.totalWidth != 30 || !slices.Equal(next.spans, want) {
		t.Fatalf("resize: %v, span %d, reused data: %v", next.spans, next.totalWidth, next.data == p.data)
	}
	ctx.Data["rows"] = []any{map[string]any{"id": "row", "cells": []any{"a", "b", "界", "z"}}}
	next, _ = prepareTable(ctx, n, s, c, core.Rect{W: 30, H: 4})
	if next.data == p.data || next.spans[2].Size != 4 || !tableMarked(c, next, 0) {
		t.Fatal("source replacement did not refresh auto width or lost the ID mark")
	}
}

func TestTableValidatesRichRowsAndColumns(t *testing.T) {
	columns := []widgets.TableColumnSpec{{Title: "A", Width: "1fr"}}
	row := core.TableRow{ID: "a", Cells: []any{map[string]any{"text": "界", "fg": "red", "bold": true}}}
	n := widgets.RichTable(columns, []core.TableRow{row})
	if err := Validate(widgets.CloneNode(n)); err != nil {
		t.Fatal(err)
	}
	for _, node := range []*widgets.Node{
		widgets.RichTable(columns, []core.TableRow{row, row}),
		widgets.RichTable(columns, []core.TableRow{{ID: "a", Cells: []any{"a", "b"}}}),
		widgets.RichTable(columns, nil).SortColumn(2),
		widgets.RichTable(columns, nil).Prop("sort_column", 1.5),
		widgets.RichTable([]widgets.TableColumnSpec{{Title: "A", Width: "101%"}}, nil),
		widgets.RichTable([]widgets.TableColumnSpec{{Title: "A", Width: "NaNfr"}}, nil),
	} {
		if err := Validate(widgets.CloneNode(node)); err == nil {
			t.Errorf("accepted invalid table: %#v", node.Props)
		}
	}
}

func BenchmarkTableProjection(b *testing.B) {
	n := widgets.RichTable([]widgets.TableColumnSpec{{Title: "Name", Width: "auto"}, {Title: "Value", Width: "1fr"}}, nil).
		SetID("table").Source("rows").Sortable(true).SortColumn(1)
	rows := make([]any, 2048)
	for i := range rows {
		rows[i] = map[string]any{"id": fmt.Sprint(i), "cells": []any{fmt.Sprintf("Київ界 %04d", (17*i)%len(rows)), "élan"}}
	}
	for _, mode := range []string{"retained", "resize", "sort"} {
		b.Run(mode, func(b *testing.B) {
			ctx := &widgets.Context{Data: map[string]any{"rows": rows}}
			s, c := State(ctx, n)
			cr := core.Rect{W: 40, H: 5}
			prepareTable(ctx, n, s, c, cr)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ctx.Revision++
				switch mode {
				case "resize":
					cr.W = 41 - i%2
				case "sort":
					c.Table.Order.Desc = !c.Table.Order.Desc
				}
				prepareTable(ctx, n, s, c, cr)
			}
		})
	}
}
