package tuitest

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotMemoKeepsFocusScrollAndBoundText(t *testing.T) {
	var builds, focuses atomic.Int32
	p := New(t, WithSize(36, 10), WithClock(tui.NewVirtualClock(time.Time{})),
		WithInitialData(map[string]any{"name": "before"}),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			section := rt.Memo("section", func() *tui.Node {
				builds.Add(1)
				return tui.Column(
					tui.Text("").Bind("name").SetID("label").Height(1),
					tui.Input("name").SetID("first").AutoFocus().OnFocusDo(func() { focuses.Add(1) }),
					tui.Input("").SetID("second"),
					tui.Scroll(
						tui.Text("first row").SetID("head").Height(1),
						tui.Text("middle").Height(6),
						tui.Text("last row").SetID("tail").Height(1),
					).SetID("list").Height(2),
				).SetID("section")
			})
			return tui.Column(tui.Textf("rev %d", rt.Int("tick")).Height(1), section)
		}), WithAction("end", func(rt *tui.Runtime, _ any) error { return rt.ScrollToBottom("list") }),
	)
	p.AssertFocus("first")
	p.AssertContains("before")
	p.Press("tab")
	p.AssertFocus("second")
	if err := p.Program().Send("end", nil); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	p.AssertVisible("tail")
	p.AssertNotContains("first row")
	mountFocuses := focuses.Load()
	if mountFocuses != 1 {
		t.Fatalf("initial focus callbacks = %d", mountFocuses)
	}
	if err := p.Program().Set("name", "renamed"); err != nil {
		t.Fatal(err)
	}
	if err := p.Program().Set("tick", 1); err != nil {
		t.Fatal(err)
	}
	p.Resize(42, 10)
	p.AssertFocus("second")
	p.AssertVisible("tail")
	p.AssertNotContains("first row")
	p.AssertContains("renamed")
	if builds.Load() != 1 || focuses.Load() != mountFocuses {
		t.Fatalf("memo hit rebuilt or remounted: builds=%d focuses=%d", builds.Load(), focuses.Load())
	}
}

func TestPilotMemoRepositionsAnchorsWithoutRearmingModal(t *testing.T) {
	var builds, triggers atomic.Int32
	p := New(t, WithSize(35, 14), WithClock(tui.NewVirtualClock(time.Time{})),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			return tui.Column(
				tui.Input("").SetID("base"),
				tui.Text("anchor").SetID("anchor").Height(1).Absolute(rt.Int("offset", 2), 2).Hidden(rt.Bool("hide")),
				rt.Memo("dialog", func() *tui.Node {
					builds.Add(1)
					return tui.Modal("dialog", "Confirm", tui.Button("Apply").SetID("confirm").OnClickDo(func() { triggers.Add(1) })).
						Size(15, 4).AnchorTo("anchor", "below").GuardActivation(true).ArmDelay(100)
				}),
			)
		}),
	)
	p.AssertFocus("confirm")
	p.Press("enter")
	if triggers.Load() != 0 {
		t.Fatal("guard did not block initial activation")
	}
	p.Advance(100 * time.Millisecond)
	before, ok := p.Bounds("dialog")
	if !ok {
		t.Fatal("missing dialog bounds")
	}
	set := func(key string, value any) {
		t.Helper()
		if err := p.Program().Set(key, value); err != nil {
			t.Fatal(err)
		}
		p.Drain()
	}
	set("offset", 9)
	after, ok := p.Bounds("dialog")
	if !ok || after.X-before.X != 7 {
		t.Fatalf("memoized dialog did not move, before=%+v after=%+v", before, after)
	}
	p.Press("enter")
	if triggers.Load() != 1 {
		t.Fatal("memo hit rearmed an existing dialog or lost its action")
	}
	set("hide", true)
	p.AssertHidden("dialog")
	p.AssertFocus("base")
	set("hide", false)
	p.AssertFocus("confirm")
	p.Press("enter")
	if triggers.Load() != 1 || builds.Load() != 1 {
		t.Fatalf("visibility change must rearm the guard without rebuilding: triggers=%d builds=%d", triggers.Load(), builds.Load())
	}
}
