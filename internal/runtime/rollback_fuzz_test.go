package runtime

import (
	"reflect"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func FuzzActionRollbackAndCommit(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5})
	f.Add([]byte{2, 2, 1, 0, 3})
	f.Add([]byte{4, 5, 1, 2})

	f.Fuzz(func(t *testing.T, ops []byte) {
		r, err := Load(`
			local ui = require("ui")
			return {
				view = ui.box {
					id = "root",
					padding = 1,
					ui.button { id = "btn", text = "0", on_click = "inc" },
					ui.input { id = "inp", bind = "text" },
				},
				actions = {
					inc = function()
						local n = (ui.get("count") or 0) + 1
						ui.set("count", n)
						ui.patch("btn", { text = tostring(n) })
					end,
					bad = function()
						ui.set("ephemeral", "must_rollback")
						ui.patch("btn", { text = "bad" })
						error("injected failure")
					end,
				},
			}
		`)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { r.Close() }()

		for idx, op := range ops {
			if idx >= 24 {
				break
			}
			beforeRev := r.Revision
			beforeClocks := r.Clocks()
			beforeModel, _ := core.CloneValue(r.Data)

			switch op % 6 {
			case 0:
				if err := r.Update(map[string]any{"text": "updated"}); err != nil {
					t.Fatalf("unexpected Update error: %v", err)
				}
			case 1:
				if err := r.Set("text", "direct"); err != nil {
					t.Fatalf("unexpected Set failure: %v", err)
				}
			case 2:
				if err := r.Action("inc", nil); err != nil {
					t.Fatalf("valid action inc failed: %v", err)
				}
			case 3:
				if err := r.Action("bad", nil); err == nil {
					t.Fatal("expected error for bad action")
				}
				if r.Revision != beforeRev || r.Clocks() != beforeClocks || !reflect.DeepEqual(beforeModel, r.Data) {
					t.Fatal("failed action leaked mutation or clock drift")
				}
			case 4:
				if err := r.Replace("btn", &widgets.Node{Type: "unknown_widget_kind", ID: "bad"}); err == nil {
					t.Fatal("expected error replacing with unknown widget kind")
				}
				if r.Revision != beforeRev || r.Clocks() != beforeClocks || !reflect.DeepEqual(beforeModel, r.Data) {
					t.Fatal("failed Replace rollback leaked state")
				}
			case 5:
				r.Staged = append(r.Staged, widgets.Operation{ID: "nonexistent_node", Props: map[string]any{"text": "x"}})
				if err := r.Commit(); err == nil {
					t.Fatal("expected Commit error for unknown target ID")
				}
				if r.Revision != beforeRev || r.Clocks() != beforeClocks || !reflect.DeepEqual(beforeModel, r.Data) {
					t.Fatal("failed Commit did not roll back state and clocks")
				}
			}
		}
	})
}
