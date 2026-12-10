package editors

import (
	"strconv"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func WrapMode(n *widgets.Node) text.EditorWrap {
	switch widgets.Str(n, "wrap", "") {
	case "word":
		return text.WordEditorWrap
	case "char":
		return text.CharEditorWrap
	case "none":
		return text.NoEditorWrap
	}
	if n.Type == "textarea" {
		return text.CharEditorWrap
	}
	return text.NoEditorWrap
}

func VisualRows(n *widgets.Node) bool {
	return n.Type == "textarea" || WrapMode(n) != text.NoEditorWrap
}

type visualKey struct {
	value, mask string
	width       int
	wrap        text.EditorWrap
	multiline   bool
	masked      bool
}

type VisualLayout struct {
	text.EditorLines
	key      visualKey
	Clusters []string
}

func Visual(n *widgets.Node, s *state.WidgetState, width int, cache bool) *VisualLayout {
	key := visualKey{value: s.Value, width: max(1, width), wrap: WrapMode(n), multiline: n.Type == "textarea"}
	switch widgets.Str(n, "echo", "normal") {
	case "password":
		key.masked, key.mask = true, widgets.Str(n, "echo_character", "*")
	case "none":
		key.masked = true
	}
	if previous, ok := n.Cache.LinesCacheData.(*VisualLayout); ok && previous.key == key {
		return previous
	}
	clusters := s.EditorClusters()
	var mask *string
	if key.masked {
		mask = &key.mask
	}
	l := &VisualLayout{key: key, Clusters: clusters, EditorLines: text.WrapEditorLines(clusters, key.width, key.multiline, key.wrap, mask)}
	if cache {
		n.Cache.LinesCacheData = l
	}
	return l
}

func (l *VisualLayout) Glyph(index int) string {
	if l.key.masked {
		return l.key.mask
	}
	return l.Clusters[index]
}

func (l *VisualLayout) LinePrefix(n *widgets.Node, line int) string {
	return formatPrefix(n, l.LogicalLines, line)
}

func formatPrefix(n *widgets.Node, lineCount, line int) string {
	prefix := Prompt(n)
	if n.Type != "textarea" || !widgets.Flag(n, "line_numbers") {
		return prefix
	}
	digits := len(strconv.Itoa(lineCount))
	if line == 0 {
		return prefix + strings.Repeat(" ", digits+1)
	}
	number := strconv.Itoa(line)
	return prefix + strings.Repeat(" ", digits-len(number)) + number + " "
}

func LinePrefix(n *widgets.Node, value string, line int) string {
	lines := 1
	if n.Type == "textarea" && widgets.Flag(n, "line_numbers") {
		lines += strings.Count(value, "\n")
		if strings.ContainsRune(value, '\r') {
			lines += strings.Count(value, "\r") - strings.Count(value, "\r\n")
		}
	}
	return formatPrefix(n, lines, line)
}

func PrefixWidth(n *widgets.Node, value string) int {
	return text.TextWidth(LinePrefix(n, value, 1))
}

func Rect(n *widgets.Node, s *state.WidgetState) core.Rect {
	cr := widgets.ContentRect(n)
	width := min(cr.W, PrefixWidth(n, s.Value))
	cr.X += width
	cr.W -= width
	return cr
}

func Index(n *widgets.Node, s *state.WidgetState, width int) ([]string, [][2]int) {
	l := Visual(n, s, width, false)
	return Graphemes(n, s), l.Positions()
}

func (l *VisualLayout) Origin(viewport core.Rect, s *state.WidgetState) (x, y int) {
	if !l.key.multiline && l.key.wrap == text.NoEditorWrap {
		return s.Scroll, 0
	}
	if l.key.wrap == text.NoEditorWrap {
		x = s.ScrollX
	}
	return x, min(s.Scroll, max(0, len(l.Rows)-viewport.H))
}

func (l *VisualLayout) CursorView(viewport core.Rect, s *state.WidgetState) (caret [2]int, x, y int) {
	caret = l.Position(s.Cursor)
	x, y = l.Origin(viewport, s)
	if l.key.wrap == text.NoEditorWrap {
		x = reveal(caret[0], x, viewport.W)
	} else {
		x = 0
		caret[0] = min(caret[0], max(0, viewport.W-1))
	}
	y = reveal(caret[1], y, viewport.H)
	return caret, x, y
}

func (l *VisualLayout) StoreOrigin(s *state.WidgetState, x, y int) {
	if !l.key.multiline && l.key.wrap == text.NoEditorWrap {
		s.Scroll, s.ScrollX = x, 0
		return
	}
	s.Scroll, s.ScrollX = y, x
}

func reveal(cursor, scroll, size int) int {
	return min(cursor, max(scroll, cursor-max(1, size)+1))
}
