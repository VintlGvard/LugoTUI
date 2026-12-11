package widgets

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
)

func TestViewportProjectionReusesShapesAcrossAppendAndResize(t *testing.T) {
	n := Viewport("").SoftWrap(true)
	n.Cache.LastPropText = "👩‍💻界ab\r\nx🙂"
	s := &state.WidgetState{}
	narrow := PrepareViewport(n, s, 2, 2)
	unchanged := PrepareViewport(n, state.CloneWidgetState(s), 2, 2)
	if unchanged != narrow || narrow.Len() != 5 {
		t.Fatalf("expected retained projection with five visual rows, got %d", narrow.Len())
	}
	wider := PrepareViewport(n, s, 4, 2)
	if wider.doc != narrow.doc || wider.Len() != 3 || wider.RetainAnchor(narrow, 1) != 0 {
		t.Fatal("resize reshaped logical lines or lost the top grapheme")
	}
	n.Cache.LastPropText += "yz\nnew"
	appended := PrepareViewport(n, s, 4, 2)
	if appended.doc.lines[0].shaped != wider.doc.lines[0].shaped || appended.doc.lines[1].shaped == wider.doc.lines[1].shaped {
		t.Fatal("append should shape only changed and new lines")
	}
	r := core.TextRange{Anchor: core.TextPos{Line: 0, Col: 1}, Focus: core.TextPos{Line: 1, Col: 2}}
	if got := appended.CopyText(r); got != "界ab\nx🙂" {
		t.Fatalf("logical copy = %q", got)
	}
}

func TestRichViewportSharesMeasuredGeometryAndRetainsPrefix(t *testing.T) {
	makeDocument := func(tail string, style core.Style) core.StyledDocument {
		t.Helper()
		doc, err := core.NewStyledDocument(
			core.StyledLine{Spans: []core.StyledSpan{{Text: "界\t👩‍💻", Style: style}}},
			core.StyledLine{Spans: []core.StyledSpan{{Text: tail}}},
		)
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}
	initial := makeDocument("x", core.NewStyle().Bold(true))
	n := Viewport("").SoftWrap(true).Prop("document", initial)
	s := &state.WidgetState{}
	if w, ok := MeasureStyledViewport(n, s); !ok || w != 6 {
		t.Fatalf("intrinsic width with tab = %d, want 6", w)
	}
	measured := n.Cache.ViewportMeasure.(viewportMeasure).doc
	p := PrepareViewport(n, s, 4, 2)
	if p.doc != measured || p.Len() != 3 || n.Cache.ViewportMeasure != nil {
		t.Fatal("measurement and viewport did not share geometry")
	}
	restyled := makeDocument("x", core.NewStyle().Italic(true))
	n.Prop("document", restyled)
	if next := PrepareViewport(n, s, 4, 2); next != p {
		t.Fatal("span-only update rebuilt projection")
	}
	updated := makeDocument("x🙂", core.Style{})
	n.Prop("document", updated)
	MeasureStyledViewport(n, s)
	next := PrepareViewport(n, s, 4, 2)
	if next.doc.lines[0].shaped != p.doc.lines[0].shaped || next.doc.lines[1].shaped == nil {
		t.Fatal("append should retain the prefix and shape the changed tail")
	}
	span := core.TextRange{Anchor: core.TextPos{Col: 1}, Focus: core.TextPos{Line: 1, Col: 2}}
	if got := next.CopyText(span); got != "\t👩‍💻\nx🙂" {
		t.Fatalf("copy of tabs and wrapped graphemes = %q", got)
	}
}

func TestDiffProjectionReusesParsedSourceAndGeometry(t *testing.T) {
	const src = "@@ -1 +1 @@\n-old 👩‍💻\n+new 👩‍🚀\n"
	n := Viewport(src).SetID("diff").DiffMode("auto").SoftWrap(true)
	n.Cache.LastPropText = src
	s := &state.WidgetState{}
	MeasureStyledViewport(n, s)
	before := PrepareViewport(n, s, 88, 8)
	if again := PrepareViewport(n, s, 88, 8); again != before {
		t.Fatal("unchanged source rebuilt the projection")
	}
	n.Cache.LastPropText = "\x1b[1m" + src
	updated := PrepareViewport(n, s, 88, 8)
	if updated == before || updated.doc != before.doc || updated.diff != before.diff || updated.format.diff != before.format.diff {
		t.Fatal("controls-only change lost cached parse, layout or geometry")
	}
	narrow := PrepareViewport(n, s, 32, 8)
	if narrow.diff.layout.split || narrow.format != updated.format || narrow.doc != updated.doc {
		t.Fatal("resize reparsed or reshaped the diff")
	}
	ctx := &Context{State: map[string]*state.WidgetState{n.ID: s}}
	ToggleDiffFold(ctx, n, narrow, true)
	folded := PrepareViewport(n, s, 32, 8)
	if !ctx.LayoutDirty || folded == narrow || folded.format != narrow.format || folded.DiffFoldLabel(1) != "[...] 2 hunk lines hidden" {
		t.Fatal("hunk folding did not invalidate only visual rows")
	}
}

func BenchmarkViewport5000Projection(b *testing.B) {
	base := strings.Repeat("event 界 👩‍💻 with a long message\n", 5000)
	for _, mode := range []string{"cold", "append", "resize"} {
		b.Run(mode, func(b *testing.B) {
			n := Viewport("").SoftWrap(true)
			n.Cache.LastPropText = base
			s := &state.WidgetState{}
			p := PrepareViewport(n, s, 20, 40)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.Collection.ViewportCache = p
				width := 20
				n.Cache.LastPropText = base
				switch mode {
				case "cold":
					s.Collection.ViewportCache = nil
				case "append":
					n.Cache.LastPropText = base + "arrived\n"
				case "resize":
					width = 32
				}
				PrepareViewport(n, s, width, 40)
			}
		})
	}
}

func BenchmarkDiffViewport5000Projection(b *testing.B) {
	source := "@@ -1,5001 +1,5001 @@\n" + strings.Repeat(" unchanged setting 界\n", 5000) + "-old\n+new"
	for _, mode := range []string{"cached", "resize", "fold"} {
		b.Run(mode, func(b *testing.B) {
			n := Viewport(source).DiffMode("auto").SoftWrap(true).ShowLineNumbers(true)
			n.Cache.LastPropText = source
			s := &state.WidgetState{}
			initial := PrepareViewport(n, s, 88, 24)
			width := 88
			var folds *state.DiffFolds
			switch mode {
			case "resize":
				width = 40
			case "fold":
				folds = &state.DiffFolds{Source: source, Context: true}
			}
			b.ReportAllocs()
			for b.Loop() {
				s.Collection.ViewportCache = initial
				s.Collection.DiffFolds = folds
				PrepareViewport(n, s, width, 24)
			}
		})
	}
}
