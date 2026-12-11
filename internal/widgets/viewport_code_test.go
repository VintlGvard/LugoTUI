package widgets

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

func TestCodeViewportCompilationAndReuse(t *testing.T) {
	const src = "\x1b[31mvar x = `界`\r\n// é\n"
	n := Viewport(src).Prop("language", "go").SoftWrap(true)
	n.Cache.LastPropText = src
	st := &state.WidgetState{}
	MeasureStyledViewport(n, st)
	measured := n.Cache.ViewportMeasure.(viewportMeasure)
	p := PrepareViewport(n, st, 6, 4)
	if p.doc != measured.doc || p.format != measured.format || !p.HasSyntax() {
		t.Fatalf("compiled view not shared with measure: %+v, measured %+v", p.format, measured.format)
	}
	if kind, end := p.SyntaxAt(0); kind != text.SyntaxKeyword || end != 3 {
		t.Fatalf("first token = %v,%d", kind, end)
	}
	if resized := PrepareViewport(n, st, 12, 4); resized.doc != p.doc || resized.format != p.format {
		t.Fatal("resize recompiled unchanged code")
	}
	n.Prop("language", "unknown")
	if plain := PrepareViewport(n, st, 12, 4); plain.doc != p.doc || plain.HasSyntax() || plain.format == p.format {
		t.Fatal("language-only update did not retain sanitized geometry")
	}
	if s, ok := p.CopySource(src); !ok || s != "var x = `界`\r\n// é\n" {
		t.Fatalf("copy = %q, %v", s, ok)
	}
	if _, ok := p.CopySource("different"); ok {
		t.Fatal("allowed copying stale source")
	}
}
