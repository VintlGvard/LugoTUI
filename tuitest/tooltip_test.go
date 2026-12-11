package tuitest

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotTooltipFocusHoverAndPassThrough(t *testing.T) {
	p := New(t, WithSize(28, 8), WithClock(tui.NewVirtualClock(time.Time{})), WithSource(`return {view=ui.column {
  ui.button {id="outside", text="Outside", height=1},
  ui.button {id="trigger", text="Trigger", height=1},
  ui.button {id="under", text="Underlying", height=1, on_click="hit"},
  ui.text {id="result", bind="result"},
  ui.tooltip {id="hint", text="Helpful hint", delay=50, anchor={target="trigger", placement="below"}},
}, actions={hit=function() ui.set("result", "Click reached button") end}}`))
	p.AssertFocus("outside")
	p.Hover("trigger")
	p.Advance(20 * time.Millisecond)
	p.AssertNotContains("Helpful hint")
	p.Advance(60 * time.Millisecond)
	p.AssertContains("Helpful hint")
	p.AssertFocus("outside")
	p.ClickAt(1, 2)
	p.AssertContains("Click reached button")
	p.AssertFocus("under")
	p.Hover("outside")
	p.AssertNotContains("Helpful hint")
	p.Press("shift+tab")
	p.AssertFocus("trigger")
	p.Advance(80 * time.Millisecond)
	p.AssertContains("Helpful hint")
	p.Press("esc")
	p.Advance(80 * time.Millisecond)
	p.AssertNotContains("Helpful hint")
	p.AssertFocus("trigger")
}

func TestPilotTooltipFlipsAndRearmsAfterResize(t *testing.T) {
	p := New(t, WithSize(30, 7), WithClock(tui.NewVirtualClock(time.Time{})), WithView(tui.Column(
		tui.Button("Details").SetID("trigger").Prop("position", "absolute").Left(0).Bottom(0).Size(10, 1),
		tui.Tooltip("hint", "trigger", "Keyboard hint").TooltipDelay(40),
	)))
	p.AssertFocus("trigger")
	p.Advance(90 * time.Millisecond)
	if !strings.Contains(p.Line(5), "Keyboard hint") {
		t.Fatalf("tooltip did not flip above the bottom edge: %q", p.Text())
	}
	p.Resize(15, 5)
	p.AssertNotContains("Keyboard hint")
	p.Advance(90 * time.Millisecond)
	if !strings.Contains(p.Line(3), "Keyboard hint") {
		t.Fatalf("tooltip did not rearm at the resized edge: %q", p.Text())
	}
}
