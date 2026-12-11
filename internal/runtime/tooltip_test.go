package runtime

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func tooltipRuntime(t testing.TB, ttlMS int) (*Runtime, *core.VirtualClock) {
	t.Helper()
	r, err := LoadNode(widgets.Column(
		widgets.Scroll(widgets.Button("Trigger").SetID("trigger").Height(1), widgets.Text("history").Height(12)).SetID("history").Height(5),
		widgets.Tooltip("hint", "trigger", "Additional details").TooltipDelay(60).TTL(ttlMS),
	), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	clock := core.NewVirtualClock(time.Time{})
	r.clock = clock
	if err := r.Layout(28, 5); err != nil {
		t.Fatal(err)
	}
	if err := r.SetFocus("history"); err != nil {
		t.Fatal(err)
	}
	return r, clock
}

func tickTooltip(t testing.TB, r *Runtime, clock *core.VirtualClock, delta time.Duration) {
	t.Helper()
	clock.Advance(delta)
	if err := r.Tick(clock.Now()); err != nil {
		t.Fatal(err)
	}
	if err := r.Layout(28, 5); err != nil {
		t.Fatal(err)
	}
}

func TestTooltipScrollAndUnmountClearStaleHover(t *testing.T) {
	r, clock := tooltipRuntime(t, 0)
	if err := r.Mouse(tcell.NewEventMouse(1, 0, tcell.ButtonNone, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	tickTooltip(t, r, clock, time.Second)
	if widgets.Hidden(r.Nodes["hint"]) || r.NeedsTick() {
		t.Fatal("hover should show a persistent tooltip without keeping the ticker active")
	}
	if err := r.ScrollTo("history", 5); err != nil {
		t.Fatal(err)
	}
	tickTooltip(t, r, clock, time.Second)
	if !widgets.Hidden(r.Nodes["hint"]) || r.NeedsTick() || r.NeedsMouseMotion() {
		t.Fatal("scrolling the target out of view did not clean up the tooltip")
	}
	if err := r.ScrollTo("history", 0); err != nil {
		t.Fatal(err)
	}
	tickTooltip(t, r, clock, time.Second)
	if !widgets.Hidden(r.Nodes["hint"]) || r.NeedsTick() {
		t.Fatal("a stale hover rearmed after scrolling")
	}
	if err := r.Mouse(tcell.NewEventMouse(1, 0, tcell.ButtonNone, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	tickTooltip(t, r, clock, time.Second)
	if widgets.Hidden(r.Nodes["hint"]) {
		t.Fatal("fresh hover did not rearm the tooltip")
	}
	if err := r.Replace("history", widgets.Scroll(widgets.Text("No trigger")).SetID("history").Height(5)); err != nil {
		t.Fatal(err)
	}
	tickTooltip(t, r, clock, time.Second)
	if !widgets.Hidden(r.Nodes["hint"]) || r.NeedsTick() || r.NeedsMouseMotion() {
		t.Fatal("unmounting the target retained a hint or input interest")
	}
}

func TestTooltipTTLAndValidation(t *testing.T) {
	r, clock := tooltipRuntime(t, 100)
	if err := r.Patch("hint", map[string]any{"focusable": true}); err == nil {
		t.Fatal("an inactive hint accepted focus via patch")
	}
	if err := r.Patch("hint", map[string]any{"delay": 0.5}); err == nil {
		t.Fatal("accepted a fractional tooltip delay")
	}
	if err := r.SetFocus("trigger"); err != nil {
		t.Fatal(err)
	}
	if !r.NeedsTick() {
		t.Fatal("focus did not arm the hint")
	}
	tickTooltip(t, r, clock, 60*time.Millisecond)
	if widgets.Hidden(r.Nodes["hint"]) || !r.NeedsTick() {
		t.Fatal("hint did not appear and schedule its expiry")
	}
	tickTooltip(t, r, clock, 100*time.Millisecond)
	if !widgets.Hidden(r.Nodes["hint"]) || r.NeedsTick() {
		t.Fatal("expired hint did not return to idle")
	}
}

func BenchmarkTooltipRetained(b *testing.B) {
	r, clock := tooltipRuntime(b, 0)
	if err := r.SetFocus("trigger"); err != nil {
		b.Fatal(err)
	}
	r.NeedsTick()
	tickTooltip(b, r, clock, time.Second)
	b.ReportAllocs()
	for b.Loop() {
		if r.NeedsTick() {
			b.Fatal("retained tooltip keeps the ticker active")
		}
	}
}
