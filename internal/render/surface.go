package render

import (
	"fmt"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

const MaxSurfaceCells = 1 << 20

type Surface struct {
	w, h          int
	cells         []DiffCell
	baseSt        tcell.Style
	capabilities  terminal.CapabilityProfile
	cursorVisible bool
	cursorX       int
	cursorY       int
	cursorStyle   core.CursorStyle
}

func clampSurfaceSize(w, h int) (int, int) {
	w, h = max(0, w), max(0, h)
	if w == 0 || h == 0 {
		return w, h
	}
	if w > MaxSurfaceCells {
		w = MaxSurfaceCells
	}
	if int64(w)*int64(h) > MaxSurfaceCells {
		h = MaxSurfaceCells / w
	}
	return w, h
}

func NewSurface(w, h int) *Surface {
	w, h = clampSurfaceSize(w, h)
	s := &Surface{
		w:            w,
		h:            h,
		cells:        make([]DiffCell, w*h),
		baseSt:       tcell.StyleDefault,
		capabilities: terminal.DefaultCapabilities(),
	}
	s.Clear()
	return s
}

func (s *Surface) Width() int {
	if s == nil {
		return 0
	}
	return s.w
}

func (s *Surface) Height() int {
	if s == nil {
		return 0
	}
	return s.h
}

func (s *Surface) Bounds() core.Rect {
	if s == nil {
		return core.Rect{}
	}
	return core.Rect{X: 0, Y: 0, W: s.w, H: s.h}
}

func (s *Surface) IsFocused() bool { return false }

func (s *Surface) SetCapabilities(cap terminal.CapabilityProfile) {
	if s != nil {
		s.capabilities = cap
	}
}

func (s *Surface) Clear(st ...tcell.Style) {
	if s == nil {
		return
	}
	style := s.baseSt
	if len(st) > 0 {
		style = st[0]
	}
	empty := DiffCell{mainc: ' ', width: 1, style: style}
	for i := range s.cells {
		s.cells[i] = empty
	}
}

func (s *Surface) GetCell(x, y int) (rune, string, tcell.Style, bool) {
	if s == nil || x < 0 || x >= s.w || y < 0 || y >= s.h {
		return 0, "", tcell.StyleDefault, false
	}
	c := s.cells[y*s.w+x]
	return c.mainc, c.comb, c.style, true
}

func (s *Surface) styleOrBase(st []tcell.Style) tcell.Style {
	if len(st) > 0 {
		return st[0]
	}
	return s.baseSt
}

func (s *Surface) SetCell(x, y int, r rune, st ...tcell.Style) {
	if s == nil {
		return
	}
	putCellWidthInSlice(s.cells, s.w, s.h, x, y, r, "", 1, s.styleOrBase(st))
}

func (s *Surface) SetCluster(x, y int, cluster string, st ...tcell.Style) {
	if s == nil || cluster == "" || x < 0 || x >= s.w || y < 0 || y >= s.h {
		return
	}
	cl, _, gw, _ := uniseg.FirstGraphemeClusterInString(cluster, -1)
	if cl == "" || gw <= 0 || x+gw > s.w {
		return
	}
	first, size := utf8.DecodeRuneInString(cl)
	comb := ""
	if len(cl) > size {
		comb = cl[size:]
	}
	putCellWidthInSlice(s.cells, s.w, s.h, x, y, first, comb, gw, s.styleOrBase(st))
}

func (s *Surface) Print(x, y int, txt string, st ...tcell.Style) {
	if s == nil || y < 0 || y >= s.h || txt == "" {
		return
	}
	style := s.styleOrBase(st)
	if utext.IsASCII(txt) {
		for i := 0; i < len(txt); i++ {
			if x >= 0 && x < s.w {
				putCellWidthInSlice(s.cells, s.w, s.h, x, y, rune(txt[i]), "", 1, style)
			}
			x++
			if x >= s.w {
				break
			}
		}
		return
	}
	g := uniseg.NewGraphemes(txt)
	for g.Next() {
		gw := g.Width()
		if gw <= 0 {
			continue
		}
		if x >= 0 && x+gw <= s.w {
			cl := g.Str()
			first, size := utf8.DecodeRuneInString(cl)
			comb := ""
			if len(cl) > size {
				comb = cl[size:]
			}
			putCellWidthInSlice(s.cells, s.w, s.h, x, y, first, comb, gw, style)
		}
		x += gw
		if x >= s.w {
			break
		}
	}
}

func (s *Surface) Printf(x, y int, st tcell.Style, format string, args ...any) {
	if s == nil {
		return
	}
	s.Print(x, y, fmt.Sprintf(format, args...), st)
}

func (s *Surface) Fill(r core.Rect, ch rune, st ...tcell.Style) {
	if s == nil {
		return
	}
	fillRectInSlice(s.cells, s.w, s.h, r, ch, s.styleOrBase(st))
}

func (s *Surface) LineH(x, y, w int, ch rune, st ...tcell.Style) {
	if s == nil || w <= 0 {
		return
	}
	fillRectInSlice(s.cells, s.w, s.h, core.Rect{X: x, Y: y, W: w, H: 1}, ch, s.styleOrBase(st))
}

func (s *Surface) LineV(x, y, h int, ch rune, st ...tcell.Style) {
	if s == nil || h <= 0 {
		return
	}
	fillRectInSlice(s.cells, s.w, s.h, core.Rect{X: x, Y: y, W: 1, H: h}, ch, s.styleOrBase(st))
}

func (s *Surface) DimRect(r core.Rect, factor float64) {
	if s == nil {
		return
	}
	dimRectInSlice(s.cells, s.w, s.h, r, factor, s.capabilities)
}

func (s *Surface) BlendRect(r core.Rect, color tcell.Color, alpha float64) {
	if s == nil {
		return
	}
	blendRectInSlice(s.cells, s.w, s.h, r, color, alpha, s.capabilities)
}

func (s *Surface) SetCursor(x, y int) {
	if s == nil {
		return
	}
	s.cursorVisible = true
	s.cursorX = x
	s.cursorY = y
}

func (s *Surface) HideCursor() {
	if s == nil {
		return
	}
	s.cursorVisible = false
}

func (s *Surface) SetCursorStyle(style core.CursorStyle) {
	if s == nil {
		return
	}
	s.cursorStyle = style
}

func (s *Surface) Cursor() (bool, int, int, core.CursorStyle) {
	if s == nil {
		return false, 0, 0, core.CursorDefault
	}
	return s.cursorVisible, s.cursorX, s.cursorY, s.cursorStyle
}

func (s *Surface) Resize(w, h int) {
	if s == nil {
		return
	}
	nw, nh := clampSurfaceSize(w, h)
	if nw == s.w && nh == s.h {
		return
	}
	size := nw * nh
	next := make([]DiffCell, size)
	empty := DiffCell{mainc: ' ', width: 1, style: s.baseSt}
	for i := range next {
		next[i] = empty
	}
	copyW, copyH := min(s.w, nw), min(s.h, nh)
	for y := 0; y < copyH; y++ {
		oldRow := y * s.w
		newRow := y * nw
		copy(next[newRow:newRow+copyW], s.cells[oldRow:oldRow+copyW])
		if copyW > 0 && copyW < s.w && s.cells[oldRow+copyW].continuation {
			next[newRow+copyW-1] = DiffCell{mainc: ' ', width: 1, style: next[newRow+copyW-1].style}
		}
	}
	s.w, s.h = nw, nh
	s.cells = next
}

func (s *Surface) Blit(dst terminal.Canvas, dstX, dstY int) {
	if s == nil {
		return
	}
	s.BlitRect(dst, s.Bounds(), dstX, dstY)
}

func (s *Surface) BlitRect(dst terminal.Canvas, src core.Rect, dstX, dstY int) {
	if s == nil || dst == nil {
		return
	}
	src = src.Intersect(s.Bounds())
	if src.W <= 0 || src.H <= 0 {
		return
	}
	dstW, dstH := dst.Width(), dst.Height()
	if dstW <= 0 || dstH <= 0 {
		return
	}
	dx0 := max(0, dstX)
	dy0 := max(0, dstY)
	dx1 := min(dstW, dstX+src.W)
	dy1 := min(dstH, dstY+src.H)
	if dx0 >= dx1 || dy0 >= dy1 {
		return
	}

	if cv, ok := dst.(*canvasImpl); ok {
		if cv.screen == nil {
			return
		}
		eff := cv.effectiveClip()
		cw, isWriter := cv.screen.(terminal.CellWriter)
		for dy := dy0; dy < dy1; dy++ {
			sy := src.Y + (dy - dstY)
			absY := cv.cr.Y + dy
			if absY < eff.Y || absY >= eff.Y+eff.H {
				continue
			}
			for dx := dx0; dx < dx1; dx++ {
				sx := src.X + (dx - dstX)
				cell := s.cells[sy*s.w+sx]
				if cell.continuation {
					continue
				}
				absX := cv.cr.X + dx
				w := max(1, cell.width)
				if absX < eff.X || absX+w > eff.X+eff.W {
					continue
				}
				if isWriter {
					cw.PutCellWidth(absX, absY, cell.mainc, cell.comb, w, cell.style)
				} else {
					var comb []rune
					if cell.comb != "" {
						comb = []rune(cell.comb)
					}
					cv.screen.SetContent(absX, absY, cell.mainc, comb, cell.style)
				}
			}
		}
		return
	}

	if dstSurf, ok := dst.(*Surface); ok {
		for dy := dy0; dy < dy1; dy++ {
			sy := src.Y + (dy - dstY)
			for dx := dx0; dx < dx1; dx++ {
				sx := src.X + (dx - dstX)
				cell := s.cells[sy*s.w+sx]
				if cell.continuation {
					continue
				}
				w := max(1, cell.width)
				if dx+w > dstSurf.w {
					continue
				}
				putCellWidthInSlice(dstSurf.cells, dstSurf.w, dstSurf.h, dx, dy, cell.mainc, cell.comb, w, cell.style)
			}
		}
		return
	}

	cc, hasCluster := dst.(terminal.ClusterCanvas)
	for dy := dy0; dy < dy1; dy++ {
		sy := src.Y + (dy - dstY)
		for dx := dx0; dx < dx1; dx++ {
			sx := src.X + (dx - dstX)
			cell := s.cells[sy*s.w+sx]
			if cell.continuation {
				continue
			}
			w := max(1, cell.width)
			if dx+w > dstW {
				continue
			}
			if hasCluster && (cell.comb != "" || w > 1) {
				cc.SetCluster(dx, dy, string(cell.mainc)+cell.comb, cell.style)
			} else {
				dst.SetCell(dx, dy, cell.mainc, cell.style)
			}
		}
	}
}
