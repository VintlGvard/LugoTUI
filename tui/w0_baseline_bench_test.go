package tui_test

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkViewport5000(b *testing.B) {
	line := "2026-12-09T22:00:00Z INFO runtime/reconcile completed frame layout and paint pass\n"
	content := strings.Repeat(line, 5000)
	root := tui.Column(
		tui.Viewport(content).SetID("vp").Size(120, 40),
	).SetID("root")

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
