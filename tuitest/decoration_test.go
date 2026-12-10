package tuitest

import (
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotDividerAndBadgeNarrow(t *testing.T) {
	view := tui.Column(
		tui.Divider("Overview"),
		tui.Badge("Offline", "warn"),
		tui.Divider("界").Axis("vertical").Height(4),
	)
	lua := `return {view=ui.column {
  ui.divider {title="Overview"},
  ui.badge {text="Offline",severity="warn"},
  ui.divider {title="界",axis="vertical",height=4}
}}`
	for _, tc := range []struct {
		name string
		view Option
	}{{"Go", WithView(view)}, {"Lua", WithSource(lua)}} {
		t.Run(tc.name, func(t *testing.T) {
			p := New(t, tc.view, WithSize(24, 8), WithClock(tui.NewVirtualClock(time.Time{})))
			p.AssertFocus("")
			p.AssertContains("Overview")
			p.AssertContains("! Offline")
			p.AssertContains("界")
			p.Resize(1, 8)
			p.AssertContains("─")
			p.AssertContains("!")
			p.AssertContains("│")
			p.AssertNotContains("界")
		})
	}
}
