package render

import (
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
)

type canvasImpl struct {
	screen  tcell.Screen
	cr      core.Rect
	clip    core.Rect
	focused bool
	baseSt  tcell.Style
}

func (c *canvasImpl) Width() int        { return c.cr.W }
func (c *canvasImpl) Height() int       { return c.cr.H }
func (c *canvasImpl) Bounds() core.Rect { return core.Rect{X: 0, Y: 0, W: c.cr.W, H: c.cr.H} }
func (c *canvasImpl) IsFocused() bool   { return c.focused }

func (c *canvasImpl) SetCell(x, y int, r rune, st ...tcell.Style) {
	if x < 0 || x >= c.cr.W || y < 0 || y >= c.cr.H {
		return
	}
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	terminal.PutRune(c.screen, c.cr.X+x, c.cr.Y+y, r, s, c.clip)
}

func (c *canvasImpl) Print(x, y int, txt string, st ...tcell.Style) {
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	curX := x
	for _, g := range text.Graphemes(txt) {
		gw := text.TextWidth(g)
		if curX >= 0 && curX < c.cr.W && y >= 0 && y < c.cr.H {
			terminal.Put(c.screen, c.cr.X+curX, c.cr.Y+y, g, s, c.clip)
		}
		curX += gw
	}
}

func (c *canvasImpl) Printf(x, y int, st tcell.Style, format string, args ...any) {
	c.Print(x, y, fmt.Sprintf(format, args...), st)
}

func (c *canvasImpl) Fill(r core.Rect, ch rune, st ...tcell.Style) {
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			c.SetCell(x, y, ch, s)
		}
	}
}

func (c *canvasImpl) LineH(x, y, w int, ch rune, st ...tcell.Style) {
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	for i := 0; i < w; i++ {
		c.SetCell(x+i, y, ch, s)
	}
}

func (c *canvasImpl) LineV(x, y, h int, ch rune, st ...tcell.Style) {
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	for i := 0; i < h; i++ {
		c.SetCell(x, y+i, ch, s)
	}
}
