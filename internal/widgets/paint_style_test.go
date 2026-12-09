package widgets

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/gdamore/tcell/v2"
)

func TestPaintTextWithFullSpanStyles(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(20, 2)

	n := Text("").SetID("rich").
		Prop("spans", []any{
			map[string]any{
				"text":            "AB",
				"style":           core.NewStyle().FG("red").Bold(true),
				"italic":          true,
				"dim":             true,
				"strikethrough":   true,
				"reverse":         true,
				"underline_style": core.UnderlineCurly,
				"underline_color": "green",
				"url":             "https://example.com",
			},
			map[string]any{
				"text": "CD",
				"bold": false,
			},
		})
	base := tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)
	r := core.Rect{X: 0, Y: 0, W: 20, H: 1}
	PaintText(sim, n, "", base, r, r)

	mc, _, st, _ := sim.GetContent(0, 0)
	if mc != 'A' {
		t.Fatalf("cell(0,0) = %q, want 'A'", mc)
	}
	fg, _, attrs := st.Decompose()
	if fg != tcell.GetColor("red") {
		t.Fatalf("cell(0,0) fg = %v, want red", fg)
	}
	wantAttrs := tcell.AttrBold | tcell.AttrItalic | tcell.AttrDim | tcell.AttrStrikeThrough | tcell.AttrReverse | tcell.AttrUnderline
	if attrs&wantAttrs != wantAttrs {
		t.Fatalf("cell(0,0) attrs = %v, want %v", attrs, wantAttrs)
	}
	if st.GetUnderlineStyle() != tcell.UnderlineStyleCurly {
		t.Fatalf("cell(0,0) underline style = %v, want curly", st.GetUnderlineStyle())
	}
	if st.GetUnderlineColor() != tcell.GetColor("green") {
		t.Fatalf("cell(0,0) underline color = %v, want green", st.GetUnderlineColor())
	}

	mc2, _, st2, _ := sim.GetContent(2, 0)
	if mc2 != 'C' {
		t.Fatalf("cell(2,0) = %q, want 'C'", mc2)
	}
	fg2, _, attrs2 := st2.Decompose()
	if fg2 != tcell.ColorWhite || attrs2&tcell.AttrBold != 0 {
		t.Fatalf("cell(2,0) should inherit white and override bold=false, got fg=%v attrs=%v", fg2, attrs2)
	}
}
