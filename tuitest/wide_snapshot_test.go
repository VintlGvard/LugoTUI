package tuitest

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotWideSnapshotHidesOldContinuationCell(t *testing.T) {
	p := New(t, WithSize(12, 3), WithView(tui.Text("xy").SetID("label")))
	p.AssertContains("xy")
	if err := p.Program().Patch("label", map[string]any{"text": "界"}); err != nil {
		t.Fatal(err)
	}
	p.Drain()
	if got := strings.TrimSpace(p.Line(0)); got != "界" {
		t.Fatalf("snapshot displayed a stale continuation cell: %q", got)
	}
}
