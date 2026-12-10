package tuitest

import (
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotRichTableSortAndSelectByID(t *testing.T) {
	rows := []tui.TableRow{
		{ID: "d", Cells: []any{"Дуб", "3", "界", "尾"}},
		{ID: "b", Cells: []any{"birch", "1", "é", "tail"}},
		{ID: "b2", Cells: []any{"BIRCH", "2", "ё", "more"}},
	}
	columns := []tui.TableColumnSpec{
		{Title: "Name", Width: 8},
		{Title: "N", Width: "20%", Align: "right"},
		{Title: "字", Width: "auto"},
		{Title: "End", Width: "1fr"},
	}
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.Column(tui.RichTable(columns, nil).SetID("records").Height(6).Source("rows").
			Sortable(true).SortColumn(1).MultiSelect(true).
			OnSelect("pick")).Key("F1", "reorder").Key("F2", "partial").Key("F3", "restore").Key("F4", "empty"))},
		{"Lua", WithSource(`return {view=ui.column{
			keymap={F1="reorder",F2="partial",F3="restore",F4="empty"},
			ui.table{id="records", height=6, source="rows", sortable=true, sort_column=1, multi_select=true, on_select="pick",
				columns={{title="Name",width=8},{title="N",width="20%",align="right"},{title="字",width="auto"},{title="End",width="1fr"}}}
		}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var events []map[string]any
			var mu sync.Mutex
			p := New(t, WithSize(30, 6), WithClock(tui.NewVirtualClock(time.Time{})), tc.view, WithState("rows", rows),
				WithHandlers(map[string]tui.ActionHandler{
					"pick": func(_ *tui.Runtime, event any) error {
						mu.Lock()
						defer mu.Unlock()
						events = append(events, event.(map[string]any))
						return nil
					},
					"reorder": func(rt *tui.Runtime, _ any) error { return rt.Set("rows", []tui.TableRow{rows[2], rows[1], rows[0]}) },
					"partial": func(rt *tui.Runtime, _ any) error { return rt.Set("rows", rows[:1]) },
					"restore": func(rt *tui.Runtime, _ any) error { return rt.Set("rows", rows) },
					"empty":   func(rt *tui.Runtime, _ any) error { return rt.Set("rows", []tui.TableRow{}) },
				}))
			if !strings.Contains(p.Line(1), "birch") || !strings.Contains(p.Line(2), "BIRCH") || !strings.Contains(p.Line(1), "é") {
				t.Fatalf("initial stable ascending order and widths: %q", p.Text())
			}
			p.ClickAt(0, 1)
			p.Press("End", "Space", "Home")
			p.ClickAt(3, 0)
			if !strings.Contains(p.Line(1), "Дуб") || !strings.Contains(p.Line(2), "birch") {
				t.Fatalf("header sort did not toggle descending with stable ties: %q", p.Text())
			}
			p.Press("F1", "Enter", "F2", "Enter", "F3", "Enter")
			p.Press("Alt+Right")
			if !strings.Contains(p.Line(1), "birch") {
				t.Fatalf("keyboard sort column not applied: %q", p.Text())
			}
			p.Resize(6, 6)
			p.AssertContains("›")
			p.Press("Right", "Right")
			p.AssertContains("‹")
			p.Press("F4", "Enter")
			p.Resize(30, 6)
			p.AssertContains("No rows")
			mu.Lock()
			defer mu.Unlock()
			if len(events) != 2 || events[0]["row_id"] != "b" || events[0]["index"] != 2 ||
				!reflect.DeepEqual(events[0]["selected_ids"], []any{"b", "d"}) ||
				!reflect.DeepEqual(events[1]["selected_ids"], []any{"d", "b"}) {
				t.Fatalf("activation lost row identity or marks: %#v", events)
			}
		})
	}
}
