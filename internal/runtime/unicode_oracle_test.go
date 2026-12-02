package runtime

import (
	"slices"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestUnicodeGoldenOracleCoordinatesAndWideClipping(t *testing.T) {
	clusters := text.Graphemes("a界👩‍💻e\u0301b")
	wantClusters := []string{"a", "界", "👩‍💻", "e\u0301", "b"}
	if !slices.Equal(clusters, wantClusters) {
		t.Fatalf("clusters = %q, want %q", clusters, wantClusters)
	}

	positions := state.EditorPositions(clusters, 20, false)
	wantCoords := [][2]int{{0, 0}, {1, 0}, {3, 0}, {5, 0}, {6, 0}, {7, 0}}
	if !slices.Equal(positions, wantCoords) {
		t.Fatalf("coords = %v, want %v", positions, wantCoords)
	}

	r, err := LoadNode(widgets.Column(
		widgets.Text("界x").SetID("wide").Width(1),
		widgets.Text("line1\r\nline2").SetID("crlf").Height(2),
	).SetID("root"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(10, 4)
	r.Draw(sim, "")

	ch0, _, _, _ := sim.GetContent(0, 0)
	if ch0 == '界' {
		t.Fatalf("2-cell rune rendered into 1-cell clipped region")
	}
	chLine2, _, _, _ := sim.GetContent(0, 2)
	if chLine2 != 'l' {
		t.Fatalf("CRLF second line cell(0,2) = %q, want 'l'", chLine2)
	}
}
