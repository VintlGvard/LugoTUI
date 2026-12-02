package terminal

import (
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type CellWriter interface {
	tcell.Screen
	PutCellWidth(x, y int, mainc rune, comb string, w int, st tcell.Style)
	FillRect(r core.Rect, st tcell.Style)
}

func Put(s tcell.Screen, x, y int, text string, st tcell.Style, clip core.Rect) {
	if y < clip.Y || y >= clip.Y+clip.H {
		return
	}
	cb, isBuf := s.(CellWriter)
	if utext.IsASCII(text) {
		for i := 0; i < len(text); i++ {
			if x >= clip.X && x < clip.X+clip.W {
				if isBuf {
					cb.PutCellWidth(x, y, rune(text[i]), "", 1, st)
				} else {
					s.SetContent(x, y, rune(text[i]), nil, st)
				}
			}
			x++
			if x >= clip.X+clip.W {
				break
			}
		}
		return
	}
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		w := g.Width()
		if w == 0 {
			continue
		}
		if x >= clip.X && x+w <= clip.X+clip.W {
			cluster := g.Str()
			first, size := utf8.DecodeRuneInString(cluster)
			if isBuf {
				comb := ""
				if len(cluster) > size {
					comb = cluster[size:]
				}
				cb.PutCellWidth(x, y, first, comb, w, st)
			} else {
				var comb []rune
				if len(cluster) > size {
					comb = []rune(cluster[size:])
				}
				s.SetContent(x, y, first, comb, st)
			}
		}
		x += w
		if x >= clip.X+clip.W {
			break
		}
	}
}

func PutRune(s tcell.Screen, x, y int, r rune, st tcell.Style, clip core.Rect) {
	if x >= clip.X && x < clip.X+clip.W && y >= clip.Y && y < clip.Y+clip.H {
		if cb, ok := s.(CellWriter); ok {
			cb.PutCellWidth(x, y, r, "", 1, st)
		} else {
			s.SetContent(x, y, r, nil, st)
		}
	}
}

func Fill(s tcell.Screen, r core.Rect, st tcell.Style) {
	if cb, ok := s.(CellWriter); ok {
		cb.FillRect(r, st)
		return
	}
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			s.SetContent(x, y, ' ', nil, st)
		}
	}
}
