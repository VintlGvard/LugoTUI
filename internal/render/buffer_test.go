package render

import (
	"math"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestCellBufferWideContinuationAndCanvas(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(10, 4)

	var cb CellBuffer
	cb.Begin(sim, 10, 4)
	cb.SetContent(1, 0, '界', nil, tcell.StyleDefault)
	if !cb.back[0*10+2].continuation {
		t.Fatal("expected continuation flag after wide rune")
	}
	cb.SetContent(2, 0, 'A', nil, tcell.StyleDefault)
	if cb.back[0*10+1].mainc != ' ' {
		t.Fatalf("expected overwritten wide rune lead cell to clear to space, got %q", cb.back[0*10+1].mainc)
	}

	cb.SetContent(4, 1, '界', nil, tcell.StyleDefault)
	cb.FillRect(core.Rect{X: 5, Y: 1, W: 2, H: 1}, tcell.StyleDefault)
	if cb.back[1*10+4].mainc != ' ' {
		t.Fatalf("expected FillRect over continuation cell to clear lead cell, got %q", cb.back[1*10+4].mainc)
	}

	if !cb.Flush(sim) {
		t.Fatal("expected initial Flush to report changes")
	}
	if cb.Flush(sim) {
		t.Fatal("expected identical frame Flush to report no changes")
	}
	if !cb.SyncCursor(sim, true, 3, 2) {
		t.Fatal("expected initial cursor sync to report change")
	}
	if cb.SyncCursor(sim, true, 3, 2) {
		t.Fatal("expected unchanged cursor sync to report false")
	}

	canvas := &canvasImpl{
		screen:  sim,
		cr:      core.Rect{X: 1, Y: 1, W: 6, H: 2},
		clip:    core.Rect{X: 1, Y: 1, W: 6, H: 2},
		focused: true,
		baseSt:  tcell.StyleDefault,
	}
	canvas.Print(0, 0, "hi")
	canvas.LineH(0, 1, 3, '-')
	if canvas.Width() != 6 || canvas.Height() != 2 || !canvas.IsFocused() {
		t.Fatalf("unexpected canvas metadata: w=%d h=%d focused=%v", canvas.Width(), canvas.Height(), canvas.IsFocused())
	}
	mc, _, _, _ := sim.GetContent(1, 1)
	if mc != 'h' {
		t.Fatalf("expected clipped canvas print at (1,1) = 'h', got %q", mc)
	}
}

func TestCellBufferGetCellDimAndBlendRect(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(12, 4)

	var cb CellBuffer
	cb.SetCapabilities(terminal.CapabilityProfile{Known: true, Colors: 1 << 24, TrueColor: true})
	cb.Begin(sim, 12, 4)

	if _, _, _, ok := cb.GetCell(-1, 0); ok {
		t.Fatal("expected out-of-bounds GetCell false")
	}
	if _, _, _, ok := cb.GetCell(12, 0); ok {
		t.Fatal("expected out-of-bounds right GetCell false")
	}

	baseSt := tcell.StyleDefault.Foreground(tcell.NewRGBColor(200, 100, 50)).Background(tcell.NewRGBColor(40, 80, 120))
	cb.SetContent(1, 0, '界', nil, baseSt)
	cb.SetContent(3, 0, 'e', []rune{'\u0301'}, baseSt)
	cb.SetContent(5, 0, 'Z', nil, baseSt)

	cb.DimRect(core.Rect{X: -2, Y: 0, W: 6, H: 1}, 0.5)
	r, _, st, ok := cb.GetCell(1, 0)
	if !ok || r != '界' {
		t.Fatalf("expected wide glyph preserved after DimRect, got (%q, %v)", r, ok)
	}
	if !cb.back[0*12+2].continuation {
		t.Fatal("expected wide glyph continuation ownership preserved after DimRect")
	}
	fg, bg, _ := st.Decompose()
	fr, fg0, fb := fg.RGB()
	br, bg0, bb := bg.RGB()
	if fr != 100 || fg0 != 50 || fb != 25 || br != 20 || bg0 != 40 || bb != 60 {
		t.Fatalf("unexpected dimmed RGB: fg=(%d,%d,%d) bg=(%d,%d,%d)", fr, fg0, fb, br, bg0, bb)
	}

	rComb, comb, _, ok := cb.GetCell(3, 0)
	if !ok || rComb != 'e' || comb != "\u0301" {
		t.Fatalf("expected combining glyph preserved, got (%q, %q, %v)", rComb, comb, ok)
	}

	_, _, stZ, _ := cb.GetCell(5, 0)
	if stZ != baseSt {
		t.Fatal("cell outside clipped DimRect should be unchanged")
	}

	cb.BlendRect(core.Rect{X: 5, Y: 0, W: 2, H: 1}, tcell.NewRGBColor(0, 200, 250), 0.5)
	_, _, stBlended, _ := cb.GetCell(5, 0)
	bfg, bbg, _ := stBlended.Decompose()
	bfr, bfg0, bfb := bfg.RGB()
	bbr, bbg0, bbb := bbg.RGB()
	if bfr != 100 || bfg0 != 150 || bfb != 150 || bbr != 20 || bbg0 != 140 || bbb != 185 {
		t.Fatalf("unexpected blended RGB: fg=(%d,%d,%d) bg=(%d,%d,%d)", bfr, bfg0, bfb, bbr, bbg0, bbb)
	}

	cb.DimRect(core.Rect{X: 5, Y: 0, W: 2, H: 1}, math.NaN())
	cb.BlendRect(core.Rect{X: 5, Y: 0, W: 2, H: 1}, tcell.NewRGBColor(0, 0, 0), -0.5)
	_, _, stUnchanged, _ := cb.GetCell(5, 0)
	if stUnchanged != stBlended {
		t.Fatal("NaN or non-positive alpha should be a no-op")
	}

	cb.SetCapabilities(terminal.CapabilityProfile{Known: true, Colors: 16})
	cb.Begin(sim, 12, 4)
	cb.SetContent(0, 0, 'X', nil, tcell.StyleDefault.Foreground(tcell.PaletteColor(1)))
	cb.DimRect(core.Rect{X: 0, Y: 0, W: 1, H: 1}, 0.5)
	_, _, st16, _ := cb.GetCell(0, 0)
	if _, _, attrs := st16.Decompose(); attrs&tcell.AttrDim == 0 {
		t.Fatal("16-color DimRect should set AttrDim fallback")
	}

	cb.SetCapabilities(terminal.CapabilityProfile{Known: true, NoColor: true})
	cb.Begin(sim, 12, 4)
	cb.SetContent(0, 0, 'Y', nil, tcell.StyleDefault)
	cb.BlendRect(core.Rect{X: 0, Y: 0, W: 1, H: 1}, tcell.NewRGBColor(10, 20, 30), 0.7)
	_, _, stNoCol, _ := cb.GetCell(0, 0)
	if _, _, attrs := stNoCol.Decompose(); attrs&tcell.AttrDim == 0 {
		t.Fatal("NO_COLOR BlendRect should set AttrDim fallback")
	}
}

func TestModalBackdropScrimLayering(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(24, 8)

	root := widgets.Box(
		widgets.Text("BG").SetID("bg_txt").FG("#c0caf5").BG("#1a1b26").Size(6, 1),
		widgets.Modal("dlg", "Modal", widgets.Text("IN").SetID("in_txt").FG("#c0caf5").BG("#1a1b26")).
			Backdrop("scrim").
			Inset(2, 4, 2, 4).
			ZIndex(10),
		widgets.Text("TOP").SetID("top_txt").FG("#ffffff").BG("#1a1b26").Absolute(0, 7).Size(4, 1).ZIndex(20),
	).SetID("root")

	layout.Layout(root, 24, 8)
	var cb CellBuffer
	ctx := widgets.Context{
		Root:  root,
		Theme: core.TokyoNightTheme(),
		Capabilities: terminal.CapabilityProfile{
			Known:     true,
			Colors:    1 << 24,
			TrueColor: true,
		},
	}
	Draw(&ctx, &cb, sim, 24, 8, "")

	_, _, bgSt, _ := sim.GetContent(0, 0)
	bgFg, _, _ := bgSt.Decompose()
	origCol := tcell.GetColor("#c0caf5")
	if bgFg == origCol {
		t.Fatalf("expected background text behind modal scrim to be dimmed/blended, still %v", bgFg)
	}

	inNode := widgets.FindNode(root, "in_txt")
	mc, _, inSt, _ := sim.GetContent(inNode.Rect.X, inNode.Rect.Y)
	inFg, _, _ := inSt.Decompose()
	if mc != 'I' || inFg != origCol {
		t.Fatalf("modal content should not be dimmed by backdrop scrim: ch=%q fg=%v want %v", mc, inFg, origCol)
	}

	topC, _, topSt, _ := sim.GetContent(0, 7)
	topFg, _, _ := topSt.Decompose()
	if topC != 'T' || topFg != tcell.GetColor("#ffffff") {
		t.Fatalf("higher z-index layer should not be dimmed by lower modal scrim: ch=%q fg=%v", topC, topFg)
	}
}

func TestDirectCanvasASCIIClipsWithoutAllocations(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(8, 2)
	sim.Fill('.', tcell.StyleDefault)
	style := tcell.StyleDefault.Bold(true)
	canvas := canvasImpl{
		screen: sim,
		cr:     core.Rect{X: 1, Y: 1, W: 6, H: 1},
		clip:   core.Rect{X: 2, Y: 1, W: 4, H: 1},
		baseSt: style,
	}
	allocs := testing.AllocsPerRun(100, func() {
		canvas.Print(-1, 0, "ab ~09cd")
	})
	for x, want := range ".. ~09.." {
		ch, _, st, width := sim.GetContent(x, 1)
		if ch != want || width != 1 || (st == style) != (x >= 2 && x < 6) {
			t.Fatalf("cell %d: %q, width %d, style %v", x, ch, width, st)
		}
	}
	if allocs != 0 {
		t.Fatalf("warm direct ASCII print: %v allocations", allocs)
	}
}

func TestCanvasFastPathClippingAndBorrowedLifetime(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(12, 4)

	var escaped terminal.Canvas
	node := widgets.Custom(func(c terminal.Canvas) {
		escaped = c
		c.Fill(core.Rect{X: -1, Y: 0, W: 6, H: 2}, ' ')
		c.Print(-2, 0, "ABCD")
		c.Print(0, 1, "界X")
		c.LineH(0, 2, 4, '=')
		c.LineV(5, 0, 3, '|')
	}).SetID("c")
	node.Rect = core.Rect{X: 2, Y: 1, W: 6, H: 3}
	node.Clip = core.Rect{X: 2, Y: 1, W: 6, H: 3}

	var cb CellBuffer
	ctx := widgets.Context{Root: node, Theme: core.DefaultTheme()}
	Draw(&ctx, &cb, sim, 12, 4, "")

	if c0, _, _, _ := sim.GetContent(2, 1); c0 != 'C' {
		t.Fatalf("negative local x clipped print at (2,1) = %q, want 'C'", c0)
	}
	if cw, _, _, _ := sim.GetContent(2, 2); cw != '界' {
		t.Fatalf("wide glyph at (2,2) = %q, want '界'", cw)
	}
	if cx, _, _, _ := sim.GetContent(4, 2); cx != 'X' {
		t.Fatalf("char after wide glyph at (4,2) = %q, want 'X'", cx)
	}
	if cl, _, _, _ := sim.GetContent(7, 1); cl != '|' {
		t.Fatalf("LineV at (7,1) = %q, want '|'", cl)
	}

	escaped.Print(0, 0, "MUTATED")
	escaped.Fill(core.Rect{X: 0, Y: 0, W: 4, H: 1}, '#')
	if c0, _, _, _ := cb.GetCell(2, 1); c0 == '#' || c0 == 'M' {
		t.Fatalf("borrowed canvas mutated buffer after callback returned: %q", c0)
	}
}

type legacyMockCanvas struct{}

func (legacyMockCanvas) Width() int                                   { return 10 }
func (legacyMockCanvas) Height() int                                  { return 5 }
func (legacyMockCanvas) Bounds() core.Rect                            { return core.Rect{W: 10, H: 5} }
func (legacyMockCanvas) SetCell(int, int, rune, ...tcell.Style)       {}
func (legacyMockCanvas) Print(int, int, string, ...tcell.Style)       {}
func (legacyMockCanvas) Printf(int, int, tcell.Style, string, ...any) {}
func (legacyMockCanvas) Fill(core.Rect, rune, ...tcell.Style)         {}
func (legacyMockCanvas) LineH(int, int, int, rune, ...tcell.Style)    {}
func (legacyMockCanvas) LineV(int, int, int, rune, ...tcell.Style)    {}
func (legacyMockCanvas) IsFocused() bool                              { return false }

func TestOptionalCanvasCapabilitiesAndClusterBlend(t *testing.T) {
	var legacy terminal.Canvas = legacyMockCanvas{}
	if _, ok := legacy.(terminal.CursorCanvas); ok {
		t.Fatal("legacy mock Canvas should not implement CursorCanvas")
	}
	if _, ok := legacy.(terminal.ClusterCanvas); ok {
		t.Fatal("legacy mock Canvas should not implement ClusterCanvas")
	}
	if _, ok := legacy.(terminal.BlendCanvas); ok {
		t.Fatal("legacy mock Canvas should not implement BlendCanvas")
	}

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(16, 4)

	noBufCanvas := &canvasImpl{
		screen: sim,
		cr:     core.Rect{X: 0, Y: 0, W: 16, H: 4},
		clip:   core.Rect{X: 0, Y: 0, W: 16, H: 4},
		baseSt: tcell.StyleDefault,
	}
	noBufCanvas.DimRect(core.Rect{X: 0, Y: 0, W: 4, H: 1}, 0.5)
	noBufCanvas.BlendRect(core.Rect{X: 0, Y: 0, W: 4, H: 1}, tcell.ColorRed, 0.5)

	var cb CellBuffer
	node := widgets.Custom(func(c terminal.Canvas) {
		cc, ok1 := c.(terminal.ClusterCanvas)
		bc, ok2 := c.(terminal.BlendCanvas)
		cur, ok3 := c.(terminal.CursorCanvas)
		if !ok1 || !ok2 || !ok3 {
			t.Fatalf("expected optional canvas interfaces: cluster=%v blend=%v cursor=%v", ok1, ok2, ok3)
		}
		st := tcell.StyleDefault.Foreground(tcell.NewRGBColor(200, 100, 50)).Background(tcell.NewRGBColor(20, 40, 60))
		cc.SetCluster(0, 0, "👩‍💻", st)
		cc.SetCluster(2, 0, "e\u0301", st)
		cc.SetCluster(3, 0, "界", st)
		cc.SetCluster(15, 0, "界", st)
		bc.DimRect(core.Rect{X: 0, Y: 0, W: 2, H: 1}, 0.5)
		cur.SetCursor(1, 0)
		cur.SetCursorStyle(core.CursorBar)
	}).SetID("opt")
	node.Rect = core.Rect{X: 0, Y: 0, W: 16, H: 4}
	node.Clip = node.Rect

	ctx := widgets.Context{
		Root:  node,
		Theme: core.DefaultTheme(),
		Capabilities: terminal.CapabilityProfile{
			Known:     true,
			Colors:    1 << 24,
			TrueColor: true,
		},
	}
	Draw(&ctx, &cb, sim, 16, 4, "")

	rZWJ, combZWJ, stZWJ, _ := cb.GetCell(0, 0)
	if rZWJ != '👩' || combZWJ == "" {
		t.Fatalf("expected ZWJ cluster at (0,0), got (%q, %q)", rZWJ, combZWJ)
	}
	fgZWJ, _, _ := stZWJ.Decompose()
	if fr, _, _ := fgZWJ.RGB(); fr != 100 {
		t.Fatalf("expected dimmed RGB fg red=100, got %d", fr)
	}
	rComb, comb, _, _ := cb.GetCell(2, 0)
	if rComb != 'e' || comb != "\u0301" {
		t.Fatalf("expected combining cluster at (2,0), got (%q, %q)", rComb, comb)
	}
	rWide, _, _, _ := cb.GetCell(3, 0)
	if rWide != '界' {
		t.Fatalf("expected wide cluster at (3,0), got %q", rWide)
	}
	rClip, _, _, _ := cb.GetCell(15, 0)
	if rClip != ' ' {
		t.Fatalf("wide cluster overflowing right clip edge should not be drawn, got %q", rClip)
	}
}

type setContentCountScreen struct {
	tcell.Screen
	setCalls int
}

func (s *setContentCountScreen) SetContent(x, y int, mainc rune, combc []rune, style tcell.Style) {
	s.setCalls++
	s.Screen.SetContent(x, y, mainc, combc, style)
}

func TestCellBufferDirtyRowMaskAndHotPathScenarios(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(16, 6)
	scr := &setContentCountScreen{Screen: sim}

	var cb CellBuffer
	cb.Begin(scr, 16, 6)
	cb.SetContent(1, 0, 'A', nil, tcell.StyleDefault)
	cb.SetContent(0, 2, '界', nil, tcell.StyleDefault)
	cb.SetContent(2, 4, 'e', []rune{'\u0301'}, tcell.StyleDefault)
	if !cb.Flush(scr) {
		t.Fatal("initial Flush should report changed")
	}
	if got, _, _, _ := sim.GetContent(2, 4); got != 'e' {
		t.Fatalf("expected combining glyph base 'e' at (2,4), got %q", got)
	}

	scr.setCalls = 0
	cb.Begin(scr, 16, 6)
	cb.SetContent(1, 0, 'A', nil, tcell.StyleDefault)
	cb.SetContent(0, 2, '界', nil, tcell.StyleDefault)
	cb.SetContent(2, 4, 'e', []rune{'\u0301'}, tcell.StyleDefault)
	if cb.Flush(scr) || scr.setCalls != 0 {
		t.Fatalf("identical frame should not flush or call SetContent, setCalls=%d", scr.setCalls)
	}

	scr.setCalls = 0
	cb.Begin(scr, 16, 6)
	cb.SetContent(1, 0, 'A', nil, tcell.StyleDefault.Bold(true))
	if !cb.Flush(scr) {
		t.Fatal("style-only change and disappeared rows must flush")
	}
	if r2, _, _, _ := sim.GetContent(0, 2); r2 != ' ' {
		t.Fatalf("disappeared wide row 2 must be erased to space, got %q", r2)
	}
	if r4, _, _, _ := sim.GetContent(2, 4); r4 != ' ' {
		t.Fatalf("disappeared combining row 4 must be erased to space, got %q", r4)
	}
	if _, _, st0, _ := sim.GetContent(1, 0); st0 != tcell.StyleDefault.Bold(true) {
		t.Fatalf("style-only change at (1,0) not flushed: %+v", st0)
	}

	scr.setCalls = 0
	cb.Begin(scr, 16, 6)
	cb.SetContent(1, 0, 'A', nil, tcell.StyleDefault.Bold(true))
	if cb.Flush(scr) || scr.setCalls != 0 {
		t.Fatalf("cleared rows should stay skipped on subsequent identical frame, setCalls=%d", scr.setCalls)
	}

	cb.Begin(scr, 16, 6)
	cb.SetContent(4, 1, '界', nil, tcell.StyleDefault)
	cb.SetContent(5, 1, 'X', nil, tcell.StyleDefault)
	cb.SetContent(0, 3, 'e', []rune{'\u0301', '\u0327'}, tcell.StyleDefault)
	cb.SetContent(5, 3, 'Z', nil, tcell.StyleDefault)
	if !cb.Flush(scr) {
		t.Fatal("expected partial wide overwrite and multi-combining flush")
	}
	if lead, _, _, _ := sim.GetContent(4, 1); lead != ' ' {
		t.Fatalf("overwritten wide lead cell at (4,1) = %q, want ' '", lead)
	}
	if ch, _, _, _ := sim.GetContent(5, 1); ch != 'X' {
		t.Fatalf("overwriting cell at (5,1) = %q, want 'X'", ch)
	}
	if ch, comb, _, _ := sim.GetContent(0, 3); ch != 'e' || string(comb) != "\u0301\u0327" {
		t.Fatalf("expected multi-combining rune at (0,3), got (%q, %q)", ch, string(comb))
	}
	if ch, comb, _, _ := sim.GetContent(5, 3); ch != 'Z' || len(comb) != 0 {
		t.Fatalf("reused combScratch leaked combining marks onto (5,3): (%q, %v)", ch, comb)
	}

	cb.Begin(scr, 16, 6)
	cb.FillRect(core.Rect{X: 2, Y: 1, W: 6, H: 3}, tcell.StyleDefault.Background(tcell.ColorBlue))
	cb.SetContent(3, 2, 'M', nil, tcell.StyleDefault)
	if !cb.Flush(scr) {
		t.Fatal("overlay open should flush")
	}
	if ch, _, _, _ := sim.GetContent(3, 2); ch != 'M' {
		t.Fatalf("overlay cell at (3,2) = %q, want 'M'", ch)
	}
	cb.Begin(scr, 16, 6)
	cb.SetContent(0, 3, 'R', nil, tcell.StyleDefault)
	if !cb.Flush(scr) {
		t.Fatal("overlay close should flush restored/cleared region")
	}
	if ch, _, st, _ := sim.GetContent(3, 2); ch != ' ' || st != tcell.StyleDefault {
		t.Fatalf("closed overlay cell at (3,2) should reset to space/default, got (%q, %+v)", ch, st)
	}

	sim.SetSize(20, 8)
	cb.Begin(scr, 20, 8)
	cb.SetContent(19, 7, 'W', nil, tcell.StyleDefault)
	if !cb.Flush(scr) {
		t.Fatal("resize grow should flush")
	}
	if ch, _, _, _ := sim.GetContent(19, 7); ch != 'W' {
		t.Fatalf("resized cell at (19,7) = %q, want 'W'", ch)
	}
	sim.SetSize(10, 4)
	cb.Begin(scr, 10, 4)
	cb.SetContent(9, 3, 'S', nil, tcell.StyleDefault)
	if !cb.Flush(scr) {
		t.Fatal("resize shrink should flush")
	}
	if ch, _, _, _ := sim.GetContent(9, 3); ch != 'S' {
		t.Fatalf("shrunk cell at (9,3) = %q, want 'S'", ch)
	}
}
