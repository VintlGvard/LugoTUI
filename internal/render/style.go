package render

import (
	"strings"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

func ThemeStyle(theme core.Theme, n *widgets.Node, focused bool) tcell.Style {
	return terminal.ResolveThemeStyle(theme, widgets.Str(n, "fg", ""), widgets.Str(n, "bg", ""), widgets.Flag(n, "bold"), focused)
}

func BorderGlyphsFor(n *widgets.Node) (bool, core.BorderGlyphs) {
	if !widgets.NodeBorderSides(n).Any() {
		return false, core.BorderGlyphs{}
	}
	if bg, ok := n.Props["border_glyphs"].(core.BorderGlyphs); ok {
		return true, bg
	}
	bVal := n.Props["border"]
	styleName := widgets.Str(n, "border_style", "")
	if s, ok := bVal.(string); ok && s != "" && s != "false" {
		styleName = s
	}
	switch strings.ToLower(styleName) {
	case "rounded":
		return true, core.RoundedBorder
	case "double":
		return true, core.DoubleBorder
	case "thick", "heavy":
		return true, core.ThickBorder
	case "ascii":
		return true, core.ASCIIBorder
	default:
		return true, core.SingleBorder
	}
}

func CachedLineSpans(n *widgets.Node, txt string, width int, wrap bool, limit int) []utext.WrappedLine {
	if n != nil && n.Cache.LinesCacheValid && n.Cache.LinesCacheText == txt && n.Cache.LinesCacheWidth == width && n.Cache.LinesCacheWrap == wrap && n.Cache.LinesCacheLimit == limit {
		if cached, ok := n.Cache.LinesCacheData.([]utext.WrappedLine); ok {
			return cached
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

func PaintText(screen tcell.Screen, n *widgets.Node, txt string, base tcell.Style, cr, clip core.Rect) {
	var styles []tcell.Style
	var ends []int
	total := 0
	if spans, ok := n.Props["spans"].([]any); ok {
		styles = make([]tcell.Style, 0, len(spans))
		ends = make([]int, 0, len(spans))
		for _, v := range spans {
			m := v.(map[string]any)
			st := base
			if fg, ok := m["fg"].(string); ok {
				st = st.Foreground(tcell.GetColor(fg))
			}
			if bg, ok := m["bg"].(string); ok {
				st = st.Background(tcell.GetColor(bg))
			}
			if b, ok := m["bold"].(bool); ok {
				st = st.Bold(b)
			}
			s, _ := m["text"].(string)
			total += len(s)
			ends = append(ends, total)
			styles = append(styles, st)
		}
		txt = layout.PlainText(n)
	}
	spanIndex := 0
	cb, isBuf := screen.(terminal.CellWriter)
	for y, wl := range CachedLineSpans(n, txt, cr.W, widgets.Str(n, "wrap", "") != "none", max(0, clip.Y+clip.H-cr.Y)) {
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
