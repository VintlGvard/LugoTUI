package render

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

func paintScrollbar(screen tcell.Screen, viewport, clip core.Rect, style tcell.Style, offset, maxOffset int) {
	if viewport.H <= 0 {
		return
	}
	x := viewport.X + viewport.W - 1
	thumb := max(1, int(int64(viewport.H)*int64(viewport.H)/int64(viewport.H+maxOffset)))
	top := 0
	if maxOffset > 0 {
		top = int(int64(viewport.H-thumb) * int64(offset) / int64(maxOffset))
	}
	for y := 0; y < viewport.H; y++ {
		ch := '│'
		if y >= top && y < top+thumb {
			ch = '┃'
		}
		terminal.PutRune(screen, x, viewport.Y+y, ch, style, clip)
	}
}
