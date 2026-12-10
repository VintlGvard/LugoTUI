package input

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestHoverEnterLeaveScopeCleanup(t *testing.T) {
	st := &State{}
	var log []string

	a := widgets.Button("A", "click_a").SetID("a").OnHover("enter_a").OnLeave("leave_a")
	a.Rect = core.Rect{X: 0, Y: 0, W: 8, H: 1}
	a.Clip = a.Rect
	b := widgets.Button("B", "click_b").SetID("b").OnHover("enter_b").OnLeave("leave_b")
	b.Rect = core.Rect{X: 0, Y: 1, W: 8, H: 1}
	b.Clip = b.Rect
	modal := widgets.Box(widgets.Button("M", "click_m").SetID("m")).SetID("dlg").Modal(true).Hidden(true)
	modal.Rect = core.Rect{X: 0, Y: 0, W: 10, H: 4}
	modal.Clip = modal.Rect

	root := widgets.Box(a, b, modal).SetID("root")
	root.Rect = core.Rect{X: 0, Y: 0, W: 20, H: 10}
	root.Clip = root.Rect

	ctx := &widgets.Context{
		Root: root,
		Nodes: map[string]*widgets.Node{
			"root": root,
			"a":    a,
			"b":    b,
			"dlg":  modal,
		},
		State: map[string]*state.WidgetState{"a": {}, "b": {}},
		Command: func(cmd widgets.WidgetCommand) error {
			log = append(log, cmd.ID+":"+cmd.NodeID)
			return nil
		},
	}

	if err := HandleMouse(ctx, st, tcell.NewEventMouse(2, 0, tcell.ButtonNone, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if st.HoveredID != "a" || ctx.Hovered != "a" {
		t.Fatalf("expected HoveredID='a', got state=%q ctx=%q", st.HoveredID, ctx.Hovered)
	}

	if err := HandleMouse(ctx, st, tcell.NewEventMouse(2, 1, tcell.ButtonNone, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if st.HoveredID != "b" || ctx.Hovered != "b" {
		t.Fatalf("expected HoveredID='b', got state=%q ctx=%q", st.HoveredID, ctx.Hovered)
	}
	wantLog := []string{"enter_a:a", "leave_a:a", "enter_b:b"}
	if len(log) != len(wantLog) {
		t.Fatalf("unexpected hover log %v, want %v", log, wantLog)
	}
	for i := range wantLog {
		if log[i] != wantLog[i] {
			t.Fatalf("log[%d]=%q, want %q", i, log[i], wantLog[i])
		}
	}

	modal.Props["hidden"] = false
	ReconcileFocus(ctx, st)
	if st.HoveredID != "" || ctx.Hovered != "" {
		t.Fatalf("expected hover cleared on modal switch, got state=%q ctx=%q", st.HoveredID, ctx.Hovered)
	}
}
