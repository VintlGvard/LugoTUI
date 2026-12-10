package widgets

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

const (
	maxPlacedCachedLines        = 64
	maxPlacedCachedBytesPerLine = 512
)

type placedGlyph struct {
	text  string
	width int
}

type placedTextCache struct {
	lines  []utext.WrappedLine
	glyphs map[int][]placedGlyph
}

func paintPlacedLine(cb terminal.CellWriter, n *Node, lines []utext.WrappedLine, row, x, y int, style tcell.Style, clip core.Rect) {
	cache, ok := n.Cache.LinesCacheData.(*placedTextCache)
	if !ok {
		cache = &placedTextCache{lines: lines, glyphs: make(map[int][]placedGlyph)}
		n.Cache.LinesCacheData = cache
	}
	glyphs, ok := cache.glyphs[row]
	if !ok {
		g := uniseg.NewGraphemes(lines[row].Text)
		for g.Next() {
			if width := g.Width(); width > 0 {
				glyphs = append(glyphs, placedGlyph{g.Str(), width})
			}
		}
		cache.glyphs[row] = glyphs
	}
	for _, glyph := range glyphs {
		if x >= clip.X && x+glyph.width <= clip.X+clip.W {
			putStyledCluster(cb, cb, true, x, y, glyph.text, glyph.width, style)
		}
		x += glyph.width
		if x >= clip.X+clip.W {
			break
		}
	}
}
