package tuitest

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotBackdropOnlyClosesTopOnOutsideRelease(t *testing.T) {
	var baseHits atomic.Int32
	p := New(t, WithSize(30, 12), WithView(tui.Box(
		tui.Box().Size(30, 12).OnRawMouse(func(tui.MouseEvent) bool {
			baseHits.Add(1)
			return true
		}),
		tui.Modal("lower", "Lower", tui.Button("Lower").SetID("lower_button")).
			Absolute(6, 3).Size(14, 6).Layer(tui.LayerDialog).CloseOnBackdrop(true),
		tui.Modal("upper", "Upper", tui.Button("Upper").SetID("upper_button")).
			Absolute(6, 3).Size(14, 6).Layer(tui.LayerDialog).ZIndex(1).CloseOnBackdrop(true),
	)))
	p.Drag(6, 3, 0, 0)
	p.ClickAt(6, 3)
	p.Drag(0, 0, 6, 3)
	p.ScrollAt(0, 0, 1)
	p.AssertFocus("upper_button")
	p.ClickAt(0, 0)
	p.AssertFocus("lower_button")
	p.ClickAt(0, 0)
	if got := baseHits.Load(); got != 0 {
		t.Fatalf("base received %d modal mouse events", got)
	}
}

func TestPilotGuardBlocksActivationButNotNavigation(t *testing.T) {
	var activated, pasted atomic.Int32
	p := New(t, WithView(tui.Box(tui.Modal("dlg", "Approval",
		tui.Button("Confirm").SetID("confirm").OnClickDo(func() { activated.Add(1) }).
			OnPaste(func(string) bool { pasted.Add(1); return true }),
		tui.Button("Details").SetID("details"),
	).Absolute(4, 2).Size(24, 8).GuardActivation(true).ArmDelay(100))))
	p.AssertFocus("confirm")
	p.Press("enter", "space", "tab")
	p.AssertFocus("details")
	p.Press("backtab")
	p.AssertFocus("confirm")
	p.Paste("x")
	p.Advance(99 * time.Millisecond)
	p.Press("enter")
	if activated.Load() != 0 || pasted.Load() != 0 {
		t.Fatalf("early activation=%d paste=%d", activated.Load(), pasted.Load())
	}
	p.Advance(time.Millisecond)
	p.Press("enter")
	p.Paste("y")
	if activated.Load() != 1 || pasted.Load() != 1 {
		t.Fatalf("armed activation=%d paste=%d", activated.Load(), pasted.Load())
	}
}
