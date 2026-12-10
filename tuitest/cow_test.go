package tuitest

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotSparsePatchPreservesAnchoredModalGuardAndScroll(t *testing.T) {
	var activations atomic.Int32
	p := New(t, WithSize(30, 12), WithView(tui.Column(
		tui.Scroll(
			tui.Text("first").Height(1),
			tui.Text("target").SetID("target").Height(1),
			tui.Text("tail").Height(8),
		).SetID("sc").Height(3),
		tui.Text("before").SetID("caption"),
		tui.Modal("dialog", "Approval", tui.Button("Confirm", "activate").SetID("confirm")).
			AnchorTo("target", tui.AnchorBelow).Size(16, 5).GuardActivation(true).ArmDelay(100),
	)), WithAction("activate", func(*tui.Runtime, any) error {
		activations.Add(1)
		return nil
	}), WithAction("scroll", func(rt *tui.Runtime, _ any) error {
		return rt.ScrollTo("sc", 1)
	}), WithAction("patch", func(rt *tui.Runtime, _ any) error {
		return rt.Patch("caption", map[string]any{"text": "after"})
	}))
	send := func(action string) {
		t.Helper()
		if err := p.Program().Send(action, nil); err != nil {
			t.Fatal(err)
		}
		p.Drain()
	}
	send("scroll")
	before, ok := p.Bounds("dialog")
	if !ok || before.Y != 1 {
		t.Fatalf("anchor was not scrolled: %+v", before)
	}
	p.AssertFocus("confirm")
	p.Advance(99 * time.Millisecond)
	send("patch")
	after, ok := p.Bounds("dialog")
	if !ok || after != before {
		t.Fatalf("sparse patch changed scroll or anchor: before=%+v after=%+v", before, after)
	}
	p.AssertFocus("confirm")
	p.Press("enter")
	if activations.Load() != 0 {
		t.Fatal("patch prematurely armed the modal")
	}
	p.Advance(time.Millisecond)
	p.Press("enter")
	if activations.Load() != 1 {
		t.Fatal("patch reset the modal mount epoch or activation guard")
	}
}
