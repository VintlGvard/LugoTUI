package render

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkCanvasPrintASCII(b *testing.B) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		b.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(120, 40)

	b.Run("direct", func(b *testing.B) {
		var cb CellBuffer
		cb.Begin(sim, 120, 40)
		cv := &canvasImpl{
			screen: sim,
			cr:     core.Rect{X: 0, Y: 0, W: 120, H: 40},
			clip:   core.Rect{X: 0, Y: 0, W: 120, H: 40},
			baseSt: tcell.StyleDefault,
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			cv.Print(0, i%40, "status: ready [00:12] item=alpha-001")
		}
	})

	b.Run("direct-buffer", func(b *testing.B) {
		var cb CellBuffer
		cb.Begin(sim, 120, 40)
		cv := &canvasImpl{
			screen: &cb,
			cb:     &cb,
			cr:     core.Rect{X: 0, Y: 0, W: 120, H: 40},
			clip:   core.Rect{X: 0, Y: 0, W: 120, H: 40},
			baseSt: tcell.StyleDefault,
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			cv.Print(0, i%40, "status: ready [00:12] item=alpha-001")
		}
	})

	b.Run("draw", func(b *testing.B) {
		var cb CellBuffer
		node := widgets.Custom(func(c terminal.Canvas) {
			for y := 0; y < 10; y++ {
				c.Print(0, y, "status: ready [00:12] item=alpha-001")
			}
		}).SetID("c")
		node.Rect = core.Rect{X: 0, Y: 0, W: 120, H: 40}
		node.Clip = node.Rect
		ctx := widgets.Context{Root: node, Theme: core.DefaultTheme()}
		Draw(&ctx, &cb, sim, 120, 40, "")
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			Draw(&ctx, &cb, sim, 120, 40, "")
		}
	})
}
