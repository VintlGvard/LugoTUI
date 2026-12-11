package render

import (
	"math"
	"math/bits"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type CellBuffer struct {
	CustomCursorChanged bool
	tcell.Screen
	w, h            int
	front           []DiffCell
	back            []DiffCell
	lastScreen      tcell.Screen
	forceAll        bool
	hasCursorState  bool
	cursorVisible   bool
	cursorX         int
	cursorY         int
	cursorStyle     tcell.CursorStyle
	capabilities    terminal.CapabilityProfile
	canvas          canvasImpl
	overlays        widgets.OverlayIndex
	rowTouched      []uint64
	prevRowNonEmpty []uint64
	lastBackDirty   []uint64
	combScratch     []rune
}

func (cb *CellBuffer) ensureRowBitsets(h int) {
	words := (h + 63) / 64
	resizeBits := func(b []uint64) []uint64 {
		if cap(b) < words {
			return make([]uint64, words)
		}
		return b[:words]
	}
	cb.rowTouched = resizeBits(cb.rowTouched)
	cb.prevRowNonEmpty = resizeBits(cb.prevRowNonEmpty)
	cb.lastBackDirty = resizeBits(cb.lastBackDirty)
}

func markRow(bits []uint64, y int) {
	if y >= 0 && y>>6 < len(bits) {
		bits[y>>6] |= 1 << uint(y&63)
	}
}

func markRowRange(bits []uint64, y0, y1 int) {
	for y := y0; y < y1; y++ {
		markRow(bits, y)
	}
}

func clearRowBit(bits []uint64, y int) {
	if y >= 0 && y>>6 < len(bits) {
		bits[y>>6] &^= 1 << uint(y&63)
	}
}

func hasRowBit(bits []uint64, y int) bool {
	return y >= 0 && y>>6 < len(bits) && (bits[y>>6]&(1<<uint(y&63))) != 0
}

func (cb *CellBuffer) SetCapabilities(cap terminal.CapabilityProfile) {
	if cb != nil {
		cb.capabilities = cap
	}
}

func (cb *CellBuffer) Capabilities() terminal.CapabilityProfile {
	if cb == nil {
		return terminal.UnknownCapabilities()
	}
	if !cb.capabilities.Known && cb.capabilities.Name == "" {
		return terminal.DefaultCapabilities()
	}
	return cb.capabilities
}

func (cb *CellBuffer) Invalidate() {
	if cb != nil {
		cb.forceAll = true
		cb.hasCursorState = false
		cb.cursorStyle = tcell.CursorStyleDefault
	}
}

func (cb *CellBuffer) Begin(s tcell.Screen, w, h int) {
	cb.Screen = s
	w, h = max(0, w), max(0, h)
	size := w * h
	needReset := cb.forceAll || cb.lastScreen != s || cb.w != w || cb.h != h || len(cb.front) != size
	if !needReset && size > 0 {
		mc0, _, st0, _ := s.GetContent(0, 0)
		mcN, _, stN, _ := s.GetContent(w-1, h-1)
		if mc0 != cb.front[0].mainc || st0 != cb.front[0].style || (!cb.front[size-1].continuation && (mcN != cb.front[size-1].mainc || stN != cb.front[size-1].style)) {
			needReset = true
		}
	}
	empty := DiffCell{mainc: ' ', width: 1, style: tcell.StyleDefault}
	if needReset {
		cb.lastScreen = s
		cb.w, cb.h = w, h
		if cap(cb.front) < size {
			cb.front = make([]DiffCell, size)
		} else {
			cb.front = cb.front[:size]
		}
		if cap(cb.back) < size {
			cb.back = make([]DiffCell, size)
		} else {
			cb.back = cb.back[:size]
		}
		cb.ensureRowBitsets(h)
		clear(cb.rowTouched)
		clear(cb.prevRowNonEmpty)
		clear(cb.lastBackDirty)
		for i := range cb.back {
			cb.back[i] = empty
		}
		cb.forceAll = true
		cb.hasCursorState = false
		cb.cursorStyle = tcell.CursorStyleDefault
		s.Clear()
		return
	}
	cb.forceAll = false
	for wordIdx := range cb.lastBackDirty {
		mask := cb.lastBackDirty[wordIdx] | cb.rowTouched[wordIdx]
		for mask != 0 {
			bit := bits.TrailingZeros64(mask)
			mask &= mask - 1
			y := wordIdx*64 + bit
			if y >= cb.h {
				break
			}
			row := cb.back[y*cb.w : (y+1)*cb.w]
			for x := range row {
				row[x] = empty
			}
		}
	}
	clear(cb.lastBackDirty)
	clear(cb.rowTouched)
}

func putCellWidthInSlice(cells []DiffCell, bw, bh, x, y int, mainc rune, comb string, w int, st tcell.Style) bool {
	if x < 0 || x >= bw || y < 0 || y >= bh {
		return false
	}
	if w < 1 {
		w = 1
	}
	idx := y*bw + x
	if cells[idx].continuation && x > 0 {
		cells[idx-1] = DiffCell{mainc: ' ', width: 1, style: cells[idx-1].style}
	}
	if cells[idx].width > 1 && x+1 < bw && cells[idx+1].continuation {
		cells[idx+1] = DiffCell{mainc: ' ', width: 1, style: cells[idx+1].style}
	}
	if w > 1 && x+1 < bw {
		if cells[idx+1].width > 1 && x+2 < bw && cells[idx+2].continuation {
			cells[idx+2] = DiffCell{mainc: ' ', width: 1, style: cells[idx+2].style}
		}
		cells[idx+1] = DiffCell{continuation: true, style: st}
	}
	cells[idx] = DiffCell{mainc: mainc, comb: comb, width: w, style: st}
	return true
}

func fillRectInSlice(cells []DiffCell, bw, bh int, r core.Rect, ch rune, st tcell.Style) bool {
	x0, y0 := max(0, r.X), max(0, r.Y)
	x1, y1 := min(bw, r.X+r.W), min(bh, r.Y+r.H)
	if x0 >= x1 || y0 >= y1 {
		return false
	}
	cell := DiffCell{mainc: ch, width: 1, style: st}
	for y := y0; y < y1; y++ {
		row := y * bw
		if x0 > 0 && cells[row+x0].continuation {
			cells[row+x0-1] = DiffCell{mainc: ' ', width: 1, style: cells[row+x0-1].style}
		}
		if x1 < bw && cells[row+x1].continuation {
			cells[row+x1] = DiffCell{mainc: ' ', width: 1, style: cells[row+x1].style}
		}
		for x := x0; x < x1; x++ {
			cells[row+x] = cell
		}
	}
	return true
}

func isLowColor(cap terminal.CapabilityProfile) bool {
	return cap.NoColor || (!cap.TrueColor && (!cap.Known || cap.Colors <= 16))
}

func dimRectInSlice(cells []DiffCell, bw, bh int, r core.Rect, amount float64, cap terminal.CapabilityProfile) bool {
	a, ok := normalizeAlpha(amount)
	if !ok {
		return false
	}
	x0, y0 := max(0, r.X), max(0, r.Y)
	x1, y1 := min(bw, r.X+r.W), min(bh, r.Y+r.H)
	if x0 >= x1 || y0 >= y1 {
		return false
	}
	lowColor := isLowColor(cap)
	factor := 1 - a
	for y := y0; y < y1; y++ {
		row := y * bw
		for x := x0; x < x1; x++ {
			cell := &cells[row+x]
			if lowColor {
				cell.style = cell.style.Dim(true)
				continue
			}
			fg, bg, _ := cell.style.Decompose()
			applied := false
			if fg != tcell.ColorDefault && fg != tcell.ColorReset {
				if fr, fg0, fb := fg.RGB(); fr >= 0 {
					cell.style = cell.style.Foreground(terminal.QuantizeRGB(
						scaleColorComponent(fr, factor),
						scaleColorComponent(fg0, factor),
						scaleColorComponent(fb, factor),
						cap,
					))
					applied = true
				}
			}
			if bg != tcell.ColorDefault && bg != tcell.ColorReset {
				if br, bg0, bb := bg.RGB(); br >= 0 {
					cell.style = cell.style.Background(terminal.QuantizeRGB(
						scaleColorComponent(br, factor),
						scaleColorComponent(bg0, factor),
						scaleColorComponent(bb, factor),
						cap,
					))
					applied = true
				}
			}
			if !applied || fg == tcell.ColorDefault {
				cell.style = cell.style.Dim(true)
			}
		}
	}
	return true
}

func blendRectInSlice(cells []DiffCell, bw, bh int, r core.Rect, tint tcell.Color, alpha float64, cap terminal.CapabilityProfile) bool {
	a, ok := normalizeAlpha(alpha)
	if !ok {
		return false
	}
	x0, y0 := max(0, r.X), max(0, r.Y)
	x1, y1 := min(bw, r.X+r.W), min(bh, r.Y+r.H)
	if x0 >= x1 || y0 >= y1 {
		return false
	}
	lowColor := isLowColor(cap)
	tr, tg, tb := tint.RGB()
	if lowColor || tr < 0 {
		return dimRectInSlice(cells, bw, bh, r, a, cap)
	}
	for y := y0; y < y1; y++ {
		row := y * bw
		for x := x0; x < x1; x++ {
			cell := &cells[row+x]
			fg, bg, _ := cell.style.Decompose()
			if fg != tcell.ColorDefault && fg != tcell.ColorReset {
				if fr, fg0, fb := fg.RGB(); fr >= 0 {
					cell.style = cell.style.Foreground(terminal.QuantizeRGB(
						blendColorComponent(fr, tr, a),
						blendColorComponent(fg0, tg, a),
						blendColorComponent(fb, tb, a),
						cap,
					))
				} else {
					cell.style = cell.style.Dim(true)
				}
			} else {
				cell.style = cell.style.Dim(true)
			}
			if bg != tcell.ColorDefault && bg != tcell.ColorReset {
				if br, bg0, bb := bg.RGB(); br >= 0 {
					cell.style = cell.style.Background(terminal.QuantizeRGB(
						blendColorComponent(br, tr, a),
						blendColorComponent(bg0, tg, a),
						blendColorComponent(bb, tb, a),
						cap,
					))
				}
			}
		}
	}
	return true
}

func (cb *CellBuffer) PutCellWidth(x, y int, mainc rune, comb string, w int, st tcell.Style) {
	if cb == nil {
		return
	}
	if putCellWidthInSlice(cb.back, cb.w, cb.h, x, y, mainc, comb, w, st) {
		markRow(cb.rowTouched, y)
	}
}

func (cb *CellBuffer) FillRect(r core.Rect, st tcell.Style) {
	if cb == nil {
		return
	}
	if fillRectInSlice(cb.back, cb.w, cb.h, r, ' ', st) {
		markRowRange(cb.rowTouched, max(0, r.Y), min(cb.h, r.Y+r.H))
	}
}

func (cb *CellBuffer) SetContent(x, y int, mainc rune, combc []rune, style tcell.Style) {
	var comb string
	if len(combc) > 0 {
		comb = string(combc)
	}
	w := uniseg.StringWidth(string(mainc) + comb)
	cb.PutCellWidth(x, y, mainc, comb, max(1, w), style)
}

func (cb *CellBuffer) GetCell(x, y int) (rune, string, tcell.Style, bool) {
	if cb == nil || x < 0 || x >= cb.w || y < 0 || y >= cb.h {
		return 0, "", tcell.StyleDefault, false
	}
	c := cb.back[y*cb.w+x]
	return c.mainc, c.comb, c.style, true
}

func normalizeAlpha(v float64) (float64, bool) {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, false
	}
	if v > 1 {
		return 1, true
	}
	return v, true
}

func scaleColorComponent(c int32, factor float64) int32 {
	return int32(math.Round(float64(c) * factor))
}

func blendColorComponent(orig, tint int32, alpha float64) int32 {
	return int32(math.Round(float64(orig)*(1-alpha) + float64(tint)*alpha))
}

func (cb *CellBuffer) DimRect(r core.Rect, amount float64) {
	if cb == nil {
		return
	}
	if dimRectInSlice(cb.back, cb.w, cb.h, r, amount, cb.Capabilities()) {
		markRowRange(cb.rowTouched, max(0, r.Y), min(cb.h, r.Y+r.H))
	}
}

func (cb *CellBuffer) BlendRect(r core.Rect, tint tcell.Color, alpha float64) {
	if cb == nil {
		return
	}
	if blendRectInSlice(cb.back, cb.w, cb.h, r, tint, alpha, cb.Capabilities()) {
		markRowRange(cb.rowTouched, max(0, r.Y), min(cb.h, r.Y+r.H))
	}
}

func (cb *CellBuffer) Flush(s tcell.Screen) bool {
	return cb.flush(s, nil)
}

func (cb *CellBuffer) flush(s tcell.Screen, dirty *int) bool {
	if cb.w <= 0 || cb.h <= 0 {
		return cb.forceAll
	}
	changed := cb.forceAll
	for y := 0; y < cb.h; y++ {
		touched := hasRowBit(cb.rowTouched, y)
		hadContent := hasRowBit(cb.prevRowNonEmpty, y)
		if !cb.forceAll && !touched && !hadContent {
			continue
		}
		rowStart := y * cb.w
		rowEnd := rowStart + cb.w
		rowBack := cb.back[rowStart:rowEnd]
		rowFront := cb.front[rowStart:rowEnd]
		for x := 0; x < cb.w; x++ {
			c := rowBack[x]
			if cb.forceAll || c != rowFront[x] {
				rowFront[x] = c
				if dirty != nil {
					(*dirty)++
				}
				if c.continuation {
					continue
				}
				changed = true
				var comb []rune
				if c.comb != "" {
					cb.combScratch = cb.combScratch[:0]
					for _, r := range c.comb {
						cb.combScratch = append(cb.combScratch, r)
					}
					comb = cb.combScratch
				}
				s.SetContent(x, y, c.mainc, comb, c.style)
			}
		}
		if touched {
			markRow(cb.prevRowNonEmpty, y)
		} else {
			clearRowBit(cb.prevRowNonEmpty, y)
		}
	}
	copy(cb.lastBackDirty, cb.rowTouched)
	clear(cb.rowTouched)
	cb.forceAll = false
	return changed
}

func (cb *CellBuffer) SyncCursor(s tcell.Screen, visible bool, x, y int) bool {
	return cb.SyncCursorWithStyle(s, visible, x, y, tcell.CursorStyleDefault, cb.Capabilities())
}

func (cb *CellBuffer) SyncCursorWithStyle(s tcell.Screen, visible bool, x, y int, style tcell.CursorStyle, cap terminal.CapabilityProfile) bool {
	effectiveStyle := style
	if !visible {
		effectiveStyle = tcell.CursorStyleDefault
	}
	posChanged := !cb.hasCursorState ||
		cb.cursorVisible != visible ||
		(visible && (cb.cursorX != x || cb.cursorY != y))
	styleChanged := cap.CursorStyle && (cb.cursorStyle != effectiveStyle)
	changed := posChanged || styleChanged
	if changed {
		if styleChanged {
			s.SetCursorStyle(effectiveStyle)
		}
		if visible {
			s.ShowCursor(x, y)
		} else {
			s.HideCursor()
		}
		cb.hasCursorState = true
		cb.cursorVisible = visible
		cb.cursorX = x
		cb.cursorY = y
		cb.cursorStyle = effectiveStyle
	}
	return changed
}
