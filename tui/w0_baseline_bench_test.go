package tui_test

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkViewport5000(b *testing.B) {
	line := "2026-12-09T22:00:00Z INFO runtime/reconcile completed frame layout and paint pass\n"
	benchmarkViewportDraw(b, tui.Viewport(strings.Repeat(line, 5000)))
}

func BenchmarkRichViewport5000(b *testing.B) {
	for _, tc := range []struct{ name, line string }{
		{"SGR", "2026-12-09T22:00:00Z \x1b[1;32mINFO\x1b[0m runtime/reconcile completed frame layout and paint pass\n"},
		{"UnicodeOSC8", "2026-12-09T22:00:00Z \x1b[1;32mINFO\x1b[0m 界 👩‍💻 é\t\x1b]8;;https://example.org/a\x07help\x1b]8;;\x07 with a long message\n"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			doc, err := tui.ParseANSI(strings.Repeat(tc.line, 5000))
			if err != nil {
				b.Fatal(err)
			}
			benchmarkViewportDraw(b, tui.RichView(doc))
		})
	}
}

func benchmarkViewportDraw(b *testing.B, viewport *tui.Node) {
	b.Helper()
	root := tui.Column(viewport.SetID("vp").Size(120, 40)).SetID("root")
	r, err := tui.LoadView(root)
	if err != nil {
		b.Fatal(err)
	}
	defer r.Close()

	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		b.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(120, 40)
	r.Draw(s, "")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Draw(s, "")
	}
}
