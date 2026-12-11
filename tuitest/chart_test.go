package tuitest

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotChartsSignedAndNarrow(t *testing.T) {
	goView := tui.Column(
		tui.Sparkline(-3, 0, 3),
		tui.BarChart(-3, 0, 3).Labels("Loss", "Flat", "Gain"),
		tui.Sparkline(),
	)
	lua := `return {view=ui.column {
  ui.sparkline {values={-3, 0, 3}},
  ui.bar_chart {values={-3, 0, 3}, labels={"Loss", "Flat", "Gain"}},
  ui.sparkline {values={}},
}}`
	for _, tc := range []struct {
		name string
		view Option
	}{{"Go", WithView(goView)}, {"Lua", WithSource(lua)}} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(t, tc.view, WithSize(28, 8), WithClock(tui.NewVirtualClock(time.Time{})))
			p.AssertContains("▁▅█")
			p.AssertContains("Loss")
			p.AssertContains("-|")
			p.AssertContains("|+")
			p.AssertContains("No data")
			p.AssertFocus("")
			p.Resize(1, 8)
			p.AssertContains("█")
			p.AssertContains("-")
			p.AssertContains("+")
			p.AssertNotContains("Loss")
		})
	}
}
