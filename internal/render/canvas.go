package render

import (
	"fmt"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type canvasImpl struct {
	screen         tcell.Screen
	cb             *CellBuffer
	cr             core.Rect
	clip           core.Rect
	focused        bool
	baseSt         tcell.Style
	cursorSet      bool
	cursorHidden   bool
	cursorX        int
	cursorY        int
	cursorStyle    core.CursorStyle
	cursorStyleSet bool
}

func (c *canvasImpl) Width() int        { return c.cr.W }
func (c *canvasImpl) Height() int       { return c.cr.H }
func (c *canvasImpl) Bounds() core.Rect { return core.Rect{X: 0, Y: 0, W: c.cr.W, H: c.cr.H} }
func (c *canvasImpl) IsFocused() bool   { return c.focused }

func (c *canvasImpl) effectiveClip() core.Rect {
	return c.cr.Intersect(c.clip)
}

func (c *canvasImpl) SetCell(x, y int, r rune, st ...tcell.Style) {
	if c == nil || c.screen == nil || x < 0 || x >= c.cr.W || y < 0 || y >= c.cr.H {
		return
	}
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	terminal.PutRune(c.screen, c.cr.X+x, c.cr.Y+y, r, s, c.effectiveClip())
}

func (c *canvasImpl) Print(x, y int, txt string, st ...tcell.Style) {
	if c == nil || c.screen == nil || y < 0 || y >= c.cr.H || txt == "" {
		return
	}
	eff := c.effectiveClip()
	absY := c.cr.Y + y
	if absY < eff.Y || absY >= eff.Y+eff.H {
		return
	}
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	terminal.Put(c.screen, c.cr.X+x, absY, txt, s, eff)
}

func (c *canvasImpl) Printf(x, y int, st tcell.Style, format string, args ...any) {
	if c == nil || c.screen == nil {
		return
	}
	c.Print(x, y, fmt.Sprintf(format, args...), st)
}

func (c *canvasImpl) Fill(r core.Rect, ch rune, st ...tcell.Style) {
	if c == nil || c.screen == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	abs := core.Rect{X: c.cr.X + r.X, Y: c.cr.Y + r.Y, W: r.W, H: r.H}.Intersect(c.effectiveClip())
	if abs.W <= 0 || abs.H <= 0 {
		return
	}
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	if ch == ' ' {
		terminal.Fill(c.screen, abs, s)
		return
	}
	for y := abs.Y; y < abs.Y+abs.H; y++ {
		for x := abs.X; x < abs.X+abs.W; x++ {
			terminal.PutRune(c.screen, x, y, ch, s, abs)
		}
	}
}

func (c *canvasImpl) LineH(x, y, w int, ch rune, st ...tcell.Style) {
	if c == nil || c.screen == nil || w <= 0 || y < 0 || y >= c.cr.H {
		return
	}
	abs := core.Rect{X: c.cr.X + x, Y: c.cr.Y + y, W: w, H: 1}.Intersect(c.effectiveClip())
	if abs.W <= 0 || abs.H <= 0 {
		return
	}
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	if ch == ' ' {
		terminal.Fill(c.screen, abs, s)
		return
	}
	for px := abs.X; px < abs.X+abs.W; px++ {
		terminal.PutRune(c.screen, px, abs.Y, ch, s, abs)
	}
}

func (c *canvasImpl) LineV(x, y, h int, ch rune, st ...tcell.Style) {
	if c == nil || c.screen == nil || h <= 0 || x < 0 || x >= c.cr.W {
		return
	}
	abs := core.Rect{X: c.cr.X + x, Y: c.cr.Y + y, W: 1, H: h}.Intersect(c.effectiveClip())
	if abs.W <= 0 || abs.H <= 0 {
		return
	}
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	if ch == ' ' {
		terminal.Fill(c.screen, abs, s)
		return
	}
	for py := abs.Y; py < abs.Y+abs.H; py++ {
		terminal.PutRune(c.screen, abs.X, py, ch, s, abs)
	}
}

func (c *canvasImpl) SetCluster(x, y int, cluster string, st ...tcell.Style) {
	if c == nil || c.screen == nil || cluster == "" || x < 0 || x >= c.cr.W || y < 0 || y >= c.cr.H {
		return
	}
	cl, _, gw, _ := uniseg.FirstGraphemeClusterInString(cluster, -1)
	if cl == "" || gw <= 0 {
		return
	}
	eff := c.effectiveClip()
	absX, absY := c.cr.X+x, c.cr.Y+y
	if absY < eff.Y || absY >= eff.Y+eff.H || absX < eff.X || absX+gw > eff.X+eff.W {
		return
	}
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	first, size := utf8.DecodeRuneInString(cl)
	if cw, ok := c.screen.(terminal.CellWriter); ok {
		comb := ""
		if len(cl) > size {
			comb = cl[size:]
		}
		cw.PutCellWidth(absX, absY, first, comb, gw, s)
		return
	}
	var comb []rune
	if len(cl) > size {
		comb = []rune(cl[size:])
	}
	c.screen.SetContent(absX, absY, first, comb, s)
}

func (c *canvasImpl) DimRect(r core.Rect, factor float64) {
	if c == nil || c.screen == nil || c.cb == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	abs := core.Rect{X: c.cr.X + r.X, Y: c.cr.Y + r.Y, W: r.W, H: r.H}.Intersect(c.effectiveClip())
	if abs.W > 0 && abs.H > 0 {
		c.cb.DimRect(abs, factor)
	}
}

func (c *canvasImpl) BlendRect(r core.Rect, color tcell.Color, alpha float64) {
	if c == nil || c.screen == nil || c.cb == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	abs := core.Rect{X: c.cr.X + r.X, Y: c.cr.Y + r.Y, W: r.W, H: r.H}.Intersect(c.effectiveClip())
	if abs.W > 0 && abs.H > 0 {
		c.cb.BlendRect(abs, color, alpha)
	}
}

func (c *canvasImpl) SetCursor(x, y int) {
	if c == nil || c.screen == nil {
		return
	}
	c.cursorSet = true
	c.cursorHidden = false
	c.cursorX = x
	c.cursorY = y
}

func (c *canvasImpl) HideCursor() {
	if c == nil || c.screen == nil {
		return
	}
	c.cursorSet = true
	c.cursorHidden = true
}

func (c *canvasImpl) SetCursorStyle(style core.CursorStyle) {
	if c == nil || c.screen == nil {
		return
	}
	c.cursorStyleSet = true
	c.cursorStyle = style
}
