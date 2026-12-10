package runtime

import (
	"errors"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestRuntimeTextSelectionAfterCommitWithoutDraw(t *testing.T) {
	rollback := errors.New("rollback")
	doc := widgets.Text("").Bind("body").SetID("doc").Selectable(true)
	r, err := LoadNode(widgets.Column(doc, widgets.Text("old").SetID("status")), map[string]any{"body": "a界ébc"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(16, 3); err != nil {
		t.Fatal(err)
	}
	selectText := func() {
		t.Helper()
		for _, event := range []*tcell.EventMouse{
			tcell.NewEventMouse(0, 0, tcell.Button1, 0),
			tcell.NewEventMouse(4, 0, tcell.ButtonNone, 0),
		} {
			if err := r.Mouse(event); err != nil {
				t.Fatal(err)
			}
		}
		if r.Selection().Empty() {
			t.Fatal("expected a selected range")
		}
	}
	selectText()
	before := r.Selection()
	if err := r.Batch(func() error {
		if err := r.Set("body", "not committed"); err != nil {
			return err
		}
		r.ClearSelection()
		return rollback
	}); !errors.Is(err, rollback) || r.Selection() != before {
		t.Fatalf("failed transaction lost selection: %+v, %v", r.Selection(), err)
	}
	if err := r.Set("unrelated", true); err != nil {
		t.Fatal(err)
	}
	if err := r.Patch("status", map[string]any{"text": "new"}); err != nil {
		t.Fatal(err)
	}
	if got, err := r.CopySelection(); err != nil || got != "a界é" {
		t.Fatalf("headless copy after unrelated set: %q, %v", got, err)
	}
	if err := r.Set("body", "different"); err != nil {
		t.Fatal(err)
	}
	if err := r.Set("body", "a界ébc"); err != nil {
		t.Fatal(err)
	}
	if r.Selection().Active {
		t.Fatal("selection revived when previously selected content came back")
	}
	selectText()
	if err := r.Patch("doc", map[string]any{"width": 4}); err != nil {
		t.Fatal(err)
	}
	if got, err := r.CopySelection(); err != nil || got != "" || r.Selection().Active {
		t.Fatalf("headless copy used pre-patch geometry: %q, %v, range=%+v", got, err, r.Selection())
	}
}

func TestEditorMouseDragDoesNotApplyToReplacedValue(t *testing.T) {
	r, err := LoadNode(widgets.Input("body").SetID("edit"), map[string]any{"body": "initial"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(16, 3); err != nil {
		t.Fatal(err)
	}
	if err := r.Mouse(tcell.NewEventMouse(2, 0, tcell.Button1, 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Set("body", "replacement"); err != nil {
		t.Fatal(err)
	}
	before := r.State["edit"].Cursor
	if err := r.Mouse(tcell.NewEventMouse(5, 0, tcell.Button1, 0)); err != nil {
		t.Fatal(err)
	}
	if s := r.State["edit"]; s.Cursor != before || s.Anchor != -1 {
		t.Fatalf("stale drag moved cursor on the replacement: %d/%d, before=%d", s.Cursor, s.Anchor, before)
	}
}

func TestTextSelectionAcceptsNewMousePressAfterBlur(t *testing.T) {
	r, err := LoadNode(widgets.Text("visible").SetID("doc").Selectable(true), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Layout(12, 3); err != nil {
		t.Fatal(err)
	}
	mouse := func(x int, buttons tcell.ButtonMask) {
		t.Helper()
		if err := r.Mouse(tcell.NewEventMouse(x, 0, buttons, 0)); err != nil {
			t.Fatal(err)
		}
	}
	mouse(0, tcell.Button1)
	mouse(2, tcell.ButtonNone)
	if r.Selection().Empty() {
		t.Fatal("expected a selection before blur")
	}
	r.SetWindowFocused(false)
	if r.Selection().Active {
		t.Fatal("window blur retained the old selection")
	}
	mouse(0, tcell.Button1)
	mouse(4, tcell.ButtonNone)
	if got, err := r.CopySelection(); err != nil || got != "visi" {
		t.Fatalf("new mouse gesture without a focus notification: %q, %v", got, err)
	}
}
