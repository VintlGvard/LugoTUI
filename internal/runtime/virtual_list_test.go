package runtime

import (
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/VintlGvard/LugoTUI/internal/widgets/virtual"
)

func TestVirtualMaterializationSharesCommittedTreeBudget(t *testing.T) {
	r, err := Load(fmt.Sprintf(`
local children = {ui.virtual_list {id="items", height=4, item_height=1, count=50000}}
for i=2,%d do children[i] = ui.text {height=0, text=""} end
return {view=ui.column(children)}
`, core.MaxNodes-2))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(10, 4); err != nil {
		t.Fatal(err)
	}
	frame := virtual.VisibleFrame(r.State["items"])
	if len(frame.Rows) != 1 || frame.Err == nil {
		t.Fatalf("materialized beyond remaining budget: rows=%d err=%v", len(frame.Rows), frame.Err)
	}
}

func TestVirtualRetainsWindowUntilItemVersionChanges(t *testing.T) {
	calls := 0
	n := widgets.VirtualList(50_000, func(_, _ int) *widgets.Node {
		calls++
		return widgets.NewNode("text").Text("cached row")
	}).SetID("items").ItemHeight(1).Overscan(0)
	r, err := LoadNode(n, nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	first := func() *widgets.Node {
		t.Helper()
		if err := r.Layout(12, 4); err != nil {
			t.Fatal(err)
		}
		return virtual.VisibleFrame(r.State["items"]).Rows[0].Node
	}
	initial := first()
	if err := r.Set("unrelated", true); err != nil {
		t.Fatal(err)
	}
	if unchanged := first(); unchanged != initial || calls != 4 {
		t.Fatalf("unrelated transaction invalidated window: calls=%d", calls)
	}
	if err := r.Patch("items", map[string]any{"item_version": 1}); err != nil {
		t.Fatal(err)
	}
	if replaced := first(); replaced == initial || calls != 8 {
		t.Fatalf("new item version did not invalidate window: calls=%d", calls)
	}
}

func TestVirtualScrollIndexValidationRollsBackFinalModel(t *testing.T) {
	rows := []any{"one", "two", "three", "four", "five"}
	r, err := LoadNode(widgets.VirtualList(0).SetID("items").Source("rows").ItemHeight(1),
		map[string]any{"rows": rows}, map[string]func(*Runtime, map[string]any) error{
			"shrink-then-jump": func(rt *Runtime, _ map[string]any) error {
				if err := rt.Set("rows", []any{"one"}); err != nil {
					return err
				}
				return rt.ScrollToIndex("items", 4)
			},
		}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(10, 2); err != nil {
		t.Fatal(err)
	}
	if err := r.Action("shrink-then-jump", nil); err == nil || !strings.Contains(err.Error(), "index out of range") {
		t.Fatalf("invalid final scroll intent error = %v", err)
	}
	if pending := r.State["items"].ScrollBox.Pending; pending != nil || len(r.Data["rows"].([]any)) != len(rows) {
		t.Fatalf("rejected scroll intent published data or state: pending=%v rows=%v", pending, r.Data["rows"])
	}
}
