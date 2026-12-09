package render

import (
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

type canvasImpl struct {
	screen  tcell.Screen
	cb      *CellBuffer
	cr      core.Rect
	clip    core.Rect
	focused bool
	baseSt  tcell.Style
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
