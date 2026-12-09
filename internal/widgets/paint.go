package widgets

import (
	"strings"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

func PlainText(n *Node) string {
	if spans, ok := n.Props["spans"].([]any); ok {
		var b strings.Builder
		for _, v := range spans {
			m, _ := v.(map[string]any)
			s, _ := m["text"].(string)
			b.WriteString(s)
		}
		return b.String()
	}
	return Str(n, "text", Str(n, "title", ""))
}

func cachedLineSpans(n *Node, txt string, width int, wrap bool, limit int) []utext.WrappedLine {
	if n != nil && n.Cache.LinesCacheValid && n.Cache.LinesCacheText == txt && n.Cache.LinesCacheWidth == width && n.Cache.LinesCacheWrap == wrap && n.Cache.LinesCacheLimit == limit {
		if lines, ok := n.Cache.LinesCacheData.([]utext.WrappedLine); ok {
			return lines
		}
	}
	lines := utext.WrapLines(txt, width, wrap, limit)
	if n != nil {
		n.Cache.LinesCacheText = txt
		n.Cache.LinesCacheWidth = width
		n.Cache.LinesCacheWrap = wrap
		n.Cache.LinesCacheLimit = limit
		n.Cache.LinesCacheData = lines
		n.Cache.LinesCacheValid = true
	}
	return lines
}

func PaintText(screen tcell.Screen, n *Node, txt string, base tcell.Style, cr, clip core.Rect) {
	var styles []tcell.Style
	var ends []int
	total := 0
	if spans, ok := n.Props["spans"].([]any); ok {
		styles = make([]tcell.Style, 0, len(spans))
		ends = make([]int, 0, len(spans))
		cap := terminal.DefaultCapabilities()
		if cp, ok := screen.(interface {
			Capabilities() terminal.CapabilityProfile
		}); ok {
			cap = cp.Capabilities()
		} else if screen != nil {
			cap = terminal.DetectCapabilities(screen)
		}
		for _, v := range spans {
			m := v.(map[string]any)
			st := terminal.ApplyStyle(base, core.StyleFromProps(m), cap)
			s, _ := m["text"].(string)
			total += len(s)
			ends = append(ends, total)
			styles = append(styles, st)
		}
		txt = PlainText(n)
	}
	spanIndex := 0
	cb, isBuf := screen.(terminal.CellWriter)
	for y, wl := range cachedLineSpans(n, txt, cr.W, Str(n, "wrap", "") != "none", max(0, clip.Y+clip.H-cr.Y)) {
		if y >= cr.H {
			break
		}
		if len(styles) == 0 {
			terminal.Put(screen, cr.X, cr.Y+y, wl.Text, base, clip)
			continue
		}
		offset := wl.StartByte
		x := cr.X
		g := uniseg.NewGraphemes(wl.Text)
		for g.Next() {
			st := base
			for spanIndex < len(ends) && offset >= ends[spanIndex] {
				spanIndex++
			}
			if spanIndex < len(styles) {
				st = styles[spanIndex]
			}
			w := g.Width()
			if w > 0 && x >= clip.X && x+w <= clip.X+clip.W && cr.Y+y >= clip.Y && cr.Y+y < clip.Y+clip.H {
				cluster := g.Str()
				first, size := utf8.DecodeRuneInString(cluster)
				if isBuf {
					comb := ""
					if len(cluster) > size {
						comb = cluster[size:]
					}
					cb.PutCellWidth(x, cr.Y+y, first, comb, w, st)
				} else {
					var comb []rune
					if len(cluster) > size {
						comb = []rune(cluster[size:])
					}
					screen.SetContent(x, cr.Y+y, first, comb, st)
				}
			}
			x += w
			offset += len(g.Str())
		}
	}
}
