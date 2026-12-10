package tuitest

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotW3GateLayoutAndNestedModalRollback(t *testing.T) {
	var builds, baseClicks, confirms atomic.Int32
	p := New(t, WithSize(32, 12), WithClock(tui.NewVirtualClock(time.Time{})), WithState("body", "short"),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			w, _ := rt.ViewportSize()
			children := []*tui.Node{
				rt.Memo("base", func() *tui.Node {
					builds.Add(1)
					return tui.Grid(
						tui.Input("").SetID("base").AutoFocus(),
						tui.Button("Base").SetID("base_button").OnClickDo(func() { baseClicks.Add(1) }),
						tui.Textarea("body").SetID("editor").AutoHeight(true).MaxHeight(3),
						tui.Row(tui.Text("first").Width(7), tui.Text("second").SetID("wrap_tail").Width(7)).FlexWrap(true),
					).GridColumns("1fr", "1fr")
				}),
				tui.Text("tag").SetID("target").Absolute(min(15, w-3), 5).Size(3, 1),
			}
			if rt.Bool("first") {
				modal := []*tui.Node{tui.Column(tui.Input("one").SetID("m1a"), tui.Input("two").SetID("m1b"))}
				if rt.Bool("second") {
					modal = append(modal, tui.Modal("m2", "Second",
						tui.Button("OK").SetID("confirm").OnClickDo(func() { confirms.Add(1) }),
					).AnchorTo("target", tui.AnchorBelow).AnchorFlip(true).Size(10, 3).Layer(tui.LayerDialog).ZIndex(2).
						GuardActivation(true).ArmDelay(100).OnClose("close_m2"))
				}
				children = append(children, tui.Modal("m1", "First", modal...).Absolute(3, 1).Size(14, 6).
					Layer(tui.LayerDialog).ZIndex(1).OnClose("close_m1"))
			}
			return tui.Column(children...)
		}),
		WithAction("close_m1", func(rt *tui.Runtime, _ any) error { return rt.Set("first", false) }),
		WithAction("close_m2", func(rt *tui.Runtime, _ any) error { return rt.Set("second", false) }),
		WithAction("reject", func(rt *tui.Runtime, _ any) error {
			return rt.Batch(func() error {
				if err := rt.Set("second", false); err != nil {
					return err
				}
				if err := rt.Set("body", "rejected"); err != nil {
					return err
				}
				return rt.ScrollTo("missing_scroll", 2)
			})
		}),
	)
	set := func(key string, value any) {
		t.Helper()
		if err := p.Program().Set(key, value); err != nil {
			t.Fatal(err)
		}
		p.Drain()
	}
	bounds := func(id string) tui.Rect {
		t.Helper()
		b, ok := p.Bounds(id)
		if !ok {
			t.Fatalf("no bounds for %q", id)
		}
		return b
	}
	p.AssertFocus("base")
	wideTail := bounds("wrap_tail")
	set("first", true)
	p.AssertFocus("m1a")
	p.Press("tab")
	p.AssertFocus("m1b")
	set("second", true)
	p.AssertFocus("confirm")
	assertLayoutBounds(t, p, "m2", tui.Rect{X: 15, Y: 6, W: 10, H: 3})
	p.Press("enter")
	if confirms.Load() != 0 {
		t.Fatal("guard allowed activation before its delay")
	}
	p.Advance(100 * time.Millisecond)
	p.Resize(22, 8)
	assertLayoutBounds(t, p, "m2", tui.Rect{X: 12, Y: 2, W: 10, H: 3})
	if narrowTail := bounds("wrap_tail"); narrowTail.Y <= wideTail.Y {
		t.Fatalf("nested row did not wrap after resize: %+v -> %+v", wideTail, narrowTail)
	}
	set("body", strings.Repeat("界", 12))
	editor := bounds("editor")
	if editor.H != 3 || builds.Load() != 1 {
		t.Fatalf("bound editor height=%d, memo builds=%d", editor.H, builds.Load())
	}
	if err := p.Program().Send("reject", nil); err == nil || !strings.Contains(err.Error(), "scroll target") {
		t.Fatalf("late scroll error = %v", err)
	}
	p.Drain()
	p.AssertFocus("confirm")
	assertLayoutBounds(t, p, "editor", editor)
	assertLayoutBounds(t, p, "m2", tui.Rect{X: 12, Y: 2, W: 10, H: 3})
	button := bounds("base_button")
	p.ClickAt(button.X, button.Y)
	if baseClicks.Load() != 0 {
		t.Fatal("base action received click through nested modals")
	}
	p.Press("enter")
	if confirms.Load() != 1 {
		t.Fatal("resize, bind update, or rollback rearmed the modal guard")
	}
	p.Resize(32, 12)
	assertLayoutBounds(t, p, "m2", tui.Rect{X: 15, Y: 6, W: 10, H: 3})
	p.Press("esc")
	p.AssertFocus("m1b")
	p.Press("esc")
	p.AssertFocus("base")
	p.Click("base_button")
	if baseClicks.Load() != 1 || builds.Load() != 1 {
		t.Fatalf("base clicks=%d, memo builds=%d", baseClicks.Load(), builds.Load())
	}
}
