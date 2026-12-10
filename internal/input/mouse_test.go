package input

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestMouseDispatchPropagationDragAndDisappear(t *testing.T) {
	clk := &fakeClock{now: time.Unix(5000, 0)}
	st := &State{}

	var childEvents, parentEvents []core.MouseEvent
	consumeChild := false

	child := widgets.Custom(nil).SetID("child").OnRawMouse(func(ev core.MouseEvent) bool {
		childEvents = append(childEvents, ev)
		return consumeChild
	})
	child.Rect = core.Rect{X: 2, Y: 3, W: 6, H: 4}
	child.Clip = core.Rect{X: 2, Y: 3, W: 6, H: 4}

	parent := widgets.Box(child).SetID("parent").Border(true).OnRawMouse(func(ev core.MouseEvent) bool {
		parentEvents = append(parentEvents, ev)
		return true
	})
	parent.Rect = core.Rect{X: 1, Y: 2, W: 10, H: 8}
	parent.Clip = core.Rect{X: 1, Y: 2, W: 10, H: 8}

	root := widgets.Box(parent).SetID("root")
	root.Rect = core.Rect{X: 0, Y: 0, W: 20, H: 15}
	root.Clip = core.Rect{X: 0, Y: 0, W: 20, H: 15}

	nodes := map[string]*widgets.Node{
		"root":   root,
		"parent": parent,
		"child":  child,
	}
	ctx := &widgets.Context{
		Root:  root,
		Nodes: nodes,
		State: map[string]*state.WidgetState{"root": {}, "parent": {}, "child": {}},
		Clock: clk,
	}

	if err := HandleMouse(ctx, st, tcell.NewEventMouse(4, 5, tcell.ButtonPrimary, tcell.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if len(childEvents) != 1 || len(parentEvents) != 1 {
		t.Fatalf("expected bubbling child->parent: child=%d parent=%d", len(childEvents), len(parentEvents))
	}
	if childEvents[0].LocalX != 2 || childEvents[0].LocalY != 2 || !childEvents[0].Ctrl || childEvents[0].Action != core.MousePress {
		t.Fatalf("unexpected child event: %+v", childEvents[0])
	}
	if parentEvents[0].LocalX != 2 || parentEvents[0].LocalY != 2 || st.DragID != "parent" {
		t.Fatalf("unexpected parent event / dragID=%q: %+v", st.DragID, parentEvents[0])
	}

	if err := HandleMouse(ctx, st, tcell.NewEventMouse(18, 14, tcell.ButtonPrimary, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if len(parentEvents) != 2 || parentEvents[1].Action != core.MouseDrag || parentEvents[1].X != 18 {
		t.Fatalf("drag capture outside bounds failed: %+v", parentEvents)
	}

	if err := HandleMouse(ctx, st, tcell.NewEventMouse(18, 14, tcell.ButtonNone, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if len(parentEvents) != 3 || parentEvents[2].Action != core.MouseRelease || st.DragID != "" {
		t.Fatalf("release during drag failed / dragID=%q: %+v", st.DragID, parentEvents)
	}

	consumeChild = true
	clk.Advance(500 * time.Millisecond)
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(4, 5, tcell.ButtonPrimary, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(4, 5, tcell.ButtonNone, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	clk.Advance(150 * time.Millisecond)
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(4, 5, tcell.ButtonPrimary, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	last := childEvents[len(childEvents)-1]
	if last.Clicks != 2 || len(parentEvents) != 3 {
		t.Fatalf("expected double-click consumed by child without parent bubbling: clicks=%d parentCount=%d", last.Clicks, len(parentEvents))
	}

	delete(ctx.Nodes, "child")
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(5, 5, tcell.ButtonPrimary, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if err := HandleMouse(ctx, st, tcell.NewEventMouse(5, 5, tcell.ButtonNone, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	if st.DragID != "" {
		t.Fatalf("expected DragID cleared after disappeared target release, got %q", st.DragID)
	}
}
