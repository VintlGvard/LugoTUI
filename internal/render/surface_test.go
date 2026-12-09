package render

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type spyFallbackCanvas struct {
	w, h     int
	cells    map[[2]int]rune
	clusters map[[2]int]string
}

func (s *spyFallbackCanvas) Width() int        { return s.w }
func (s *spyFallbackCanvas) Height() int       { return s.h }
func (s *spyFallbackCanvas) Bounds() core.Rect { return core.Rect{W: s.w, H: s.h} }
func (s *spyFallbackCanvas) SetCell(x, y int, r rune, _ ...tcell.Style) {
	if s.cells == nil {
		s.cells = map[[2]int]rune{}
	}
	s.cells[[2]int{x, y}] = r
}
func (s *spyFallbackCanvas) Print(int, int, string, ...tcell.Style)       {}
func (s *spyFallbackCanvas) Printf(int, int, tcell.Style, string, ...any) {}
func (s *spyFallbackCanvas) Fill(core.Rect, rune, ...tcell.Style)         {}
func (s *spyFallbackCanvas) LineH(int, int, int, rune, ...tcell.Style)    {}
func (s *spyFallbackCanvas) LineV(int, int, int, rune, ...tcell.Style)    {}
func (s *spyFallbackCanvas) IsFocused() bool                              { return false }
func (s *spyFallbackCanvas) SetCluster(x, y int, cluster string, _ ...tcell.Style) {
	if s.clusters == nil {
		s.clusters = map[[2]int]string{}
	}
	s.clusters[[2]int{x, y}] = cluster
}

func TestSurfaceDrawResizeBoundAndBlit(t *testing.T) {
	huge := NewSurface(1<<30, 1<<30)
	if huge.Width()*huge.Height() > MaxSurfaceCells || huge.Width() <= 0 || huge.Height() <= 0 {
		t.Fatalf("unexpected bounded surface size: %dx%d", huge.Width(), huge.Height())
	}
	neg := NewSurface(-5, -2)
	if neg.Width() != 0 || neg.Height() != 0 {
		t.Fatalf("negative surface dimensions should clamp to 0, got %dx%d", neg.Width(), neg.Height())
	}

	s := NewSurface(8, 3)
	st := tcell.StyleDefault.Foreground(tcell.NewRGBColor(100, 150, 200)).Bold(true)
	s.Print(0, 0, "界A", st)
	s.SetCluster(0, 1, "e\u0301", st)
	s.SetCluster(2, 1, "界", st)
	s.SetCursor(2, 1)
	s.SetCursorStyle(core.CursorBar)
	vis, cx, cy, cs := s.Cursor()
	if !vis || cx != 2 || cy != 1 || cs != core.CursorBar {
		t.Fatalf("unexpected offscreen local cursor: vis=%v (%d,%d) %q", vis, cx, cy, cs)
	}
	s.HideCursor()
	if vis, _, _, _ := s.Cursor(); vis {
		t.Fatal("expected local cursor hidden after HideCursor")
	}

	s.Resize(3, 2)
	if r, _, _, ok := s.GetCell(0, 0); !ok || r != '界' {
		t.Fatalf("expected (0,0) wide glyph preserved after shrink, got (%q,%v)", r, ok)
	}
	if r, _, _, ok := s.GetCell(2, 1); !ok || r != ' ' {
		t.Fatalf("split wide glyph on resize edge should clear to space, got (%q,%v)", r, ok)
	}
	s.Resize(6, 3)
	if r, _, _, ok := s.GetCell(5, 2); !ok || r != ' ' {
		t.Fatalf("grown surface region should initialize to space, got (%q,%v)", r, ok)
	}

	s.Print(0, 0, "界B", st)
	s.BlendRect(core.Rect{X: 0, Y: 0, W: 3, H: 1}, tcell.NewRGBColor(0, 0, 0), 0.5)

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(10, 5)

	node := widgets.Custom(func(c terminal.Canvas) {
		s.Blit(c, 1, 1)
		s.BlitRect(c, core.Rect{X: 0, Y: 0, W: 4, H: 1}, 6, 3)
	}).SetID("host")
	node.Rect = core.Rect{X: 0, Y: 0, W: 10, H: 5}
	node.Clip = node.Rect

	var cb CellBuffer
	ctx := widgets.Context{
		Root:  node,
		Theme: core.DefaultTheme(),
		Capabilities: terminal.CapabilityProfile{
			Known:     true,
			Colors:    1 << 24,
			TrueColor: true,
		},
	}
	Draw(&ctx, &cb, sim, 10, 5, "")

	if r, _, rSt, _ := cb.GetCell(1, 1); r != '界' {
		t.Fatalf("blitted wide rune at (1,1) = %q, want '界'", r)
	} else {
		fg, _, _ := rSt.Decompose()
		if fr, _, _ := fg.RGB(); fr != 50 {
			t.Fatalf("blitted blended fg red = %d, want 50", fr)
		}
	}
	if r, _, _, _ := cb.GetCell(3, 1); r != 'B' {
		t.Fatalf("blitted char after wide rune at (3,1) = %q, want 'B'", r)
	}
	if r, comb, _, _ := cb.GetCell(1, 2); r != 'e' || comb != "\u0301" {
		t.Fatalf("blitted combining cluster at (1,2) = (%q, %q)", r, comb)
	}
	if r, _, _, _ := cb.GetCell(8, 3); r != 'B' {
		t.Fatalf("clipped blit at (8,3) = %q, want 'B'", r)
	}
	if r, _, _, _ := cb.GetCell(9, 3); r != ' ' {
		t.Fatalf("clipped blit beyond src width at (9,3) = %q, want ' '", r)
	}

	fb := &spyFallbackCanvas{w: 5, h: 3}
	s.Blit(fb, 0, 0)
	if fb.clusters[[2]int{0, 0}] != "界" || fb.clusters[[2]int{0, 1}] != "e\u0301" || fb.cells[[2]int{2, 0}] != 'B' {
		t.Fatalf("unexpected fallback blit result: clusters=%v cells=%v", fb.clusters, fb.cells)
	}
}
