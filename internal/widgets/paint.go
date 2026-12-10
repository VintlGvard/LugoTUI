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

func cachedLineSpans(n *Node, txt string, width int, wrap bool, limit int, writable bool) []utext.WrappedLine {
	if n != nil && n.Cache.LinesCacheValid && n.Cache.LinesCacheText == txt && n.Cache.LinesCacheWidth == width && n.Cache.LinesCacheWrap == wrap && n.Cache.LinesCacheLimit == limit {
		switch lines := n.Cache.LinesCacheData.(type) {
		case []utext.WrappedLine:
			return lines
		case *placedTextCache:
			return lines.lines
		}
	}
	lines := utext.WrapLines(txt, width, wrap, limit)
	if n != nil && writable {
		n.Cache.LinesCacheText = txt
		n.Cache.LinesCacheWidth = width
		n.Cache.LinesCacheWrap = wrap
		n.Cache.LinesCacheLimit = limit
		n.Cache.LinesCacheData = lines
		n.Cache.LinesCacheValid = true
	}
	return lines
}

func resolveNodeSpans(screen tcell.Screen, n *Node, txt string, base tcell.Style) (string, []tcell.Style, []int) {
	spans, ok := n.Props["spans"].([]any)
	if !ok {
		return txt, nil, nil
	}
	styles := make([]tcell.Style, 0, len(spans))
	ends := make([]int, 0, len(spans))
	total := 0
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
	return PlainText(n), styles, ends
}

func putStyledCluster(screen tcell.Screen, cb terminal.CellWriter, isBuf bool, x, y int, cluster string, w int, st tcell.Style) {
	first, size := utf8.DecodeRuneInString(cluster)
	if isBuf {
		comb := ""
		if len(cluster) > size {
			comb = cluster[size:]
		}
		cb.PutCellWidth(x, y, first, comb, w, st)
		return
	}
	var comb []rune
	if len(cluster) > size {
		comb = []rune(cluster[size:])
	}
	screen.SetContent(x, y, first, comb, st)
}

func PaintText(screen tcell.Screen, n *Node, txt string, base tcell.Style, cr, clip core.Rect) {
	paintText(screen, n, txt, base, cr, clip, max(0, clip.Y+clip.H-cr.Y), false)
}

func PaintPlacedText(screen tcell.Screen, n *Node, txt string, base tcell.Style, cr, clip core.Rect) {
	paintText(screen, n, txt, base, cr, clip, cr.H, true)
}

func paintText(screen tcell.Screen, n *Node, txt string, base tcell.Style, cr, clip core.Rect, limit int, placed bool) {
	txt, styles, ends := resolveNodeSpans(screen, n, txt, base)
	spanIndex := 0
	cb, isBuf := screen.(terminal.CellWriter)
	lines := cachedLineSpans(n, txt, cr.W, Str(n, "wrap", "") != "none", limit, true)
	for y, end := max(0, clip.Y-cr.Y), min(len(lines), cr.H, clip.Y+clip.H-cr.Y); y < end; y++ {
		wl := lines[y]
		if len(styles) == 0 {
			if placed && isBuf && y < maxPlacedCachedLines && len(wl.Text) <= maxPlacedCachedBytesPerLine && !utext.IsASCII(wl.Text) {
				paintPlacedLine(cb, n, lines, y, cr.X, cr.Y+y, base, clip)
			} else {
				terminal.Put(screen, cr.X, cr.Y+y, wl.Text, base, clip)
			}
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
			cluster := g.Str()
			if w > 0 && x >= clip.X && x+w <= clip.X+clip.W && cr.Y+y >= clip.Y && cr.Y+y < clip.Y+clip.H {
				putStyledCluster(screen, cb, isBuf, x, cr.Y+y, cluster, w, st)
			}
			x += w
			offset += len(cluster)
		}
	}
}

func PaintTextWithSelection(screen tcell.Screen, n *Node, txt string, base, selStyle tcell.Style, sel core.TextRange, cr, clip core.Rect) {
	if sel.Empty() {
		PaintText(screen, n, txt, base, cr, clip)
		return
	}
	txt, styles, ends := resolveNodeSpans(screen, n, txt, base)
	spanIndex := 0
	cb, isBuf := screen.(terminal.CellWriter)
	lines := cachedLineSpans(n, txt, cr.W, Str(n, "wrap", "") != "none", max(0, clip.Y+clip.H-cr.Y), true)
	for y, end := max(0, clip.Y-cr.Y), min(len(lines), cr.H, clip.Y+clip.H-cr.Y); y < end; y++ {
		wl := lines[y]
		offset := wl.StartByte
		x := cr.X
		col := 0
		g := uniseg.NewGraphemes(wl.Text)
		for g.Next() {
			st := base
			if len(styles) > 0 {
				for spanIndex < len(ends) && offset >= ends[spanIndex] {
					spanIndex++
				}
				if spanIndex < len(styles) {
					st = styles[spanIndex]
				}
			}
			if sel.Contains(core.TextPos{Line: y, Col: col}) {
				st = selStyle
			}
			w := g.Width()
			cluster := g.Str()
			if w > 0 && x >= clip.X && x+w <= clip.X+clip.W && cr.Y+y >= clip.Y && cr.Y+y < clip.Y+clip.H {
				putStyledCluster(screen, cb, isBuf, x, cr.Y+y, cluster, w, st)
			}
			x += w
			offset += len(cluster)
			col++
		}
	}
}

func TextPositionAt(n *Node, txt string, cr core.Rect, x, y int) core.TextPos {
	if n == nil || cr.W <= 0 || cr.H <= 0 {
		return core.TextPos{}
	}
	if _, ok := n.Props["spans"].([]any); ok {
		txt = PlainText(n)
	}
	lines := cachedLineSpans(n, txt, cr.W, Str(n, "wrap", "") != "none", cr.H, false)
	if len(lines) == 0 {
		return core.TextPos{}
	}
	row := y - cr.Y
	if row < 0 {
		return core.TextPos{Line: 0, Col: 0}
	}
	if row >= len(lines) {
		row = len(lines) - 1
		return core.TextPos{Line: row, Col: len(utext.Graphemes(lines[row].Text))}
	}
	if x < cr.X {
		return core.TextPos{Line: row, Col: 0}
	}
	px := cr.X
	col := 0
	g := uniseg.NewGraphemes(lines[row].Text)
	for g.Next() {
		w := g.Width()
		if w > 0 && x < px+w {
			return core.TextPos{Line: row, Col: col}
		}
		px += w
		col++
	}
	return core.TextPos{Line: row, Col: col}
}

func ExtractSelectedText(n *Node, txt string, cr core.Rect, sel core.TextRange) string {
	if n == nil || sel.Empty() || cr.W <= 0 || cr.H <= 0 {
		return ""
	}
	if _, ok := n.Props["spans"].([]any); ok {
		txt = PlainText(n)
	}
	lines := cachedLineSpans(n, txt, cr.W, Str(n, "wrap", "") != "none", cr.H, false)
	if len(lines) == 0 {
		return ""
	}
	gLines := make([][]string, len(lines))
	for i, wl := range lines {
		gLines[i] = utext.Graphemes(wl.Text)
	}
	return sel.Extract(gLines)
}
