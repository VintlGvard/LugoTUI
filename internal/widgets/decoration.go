package widgets

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
)

func Divider(title ...string) *Node {
	n := NewNode("divider")
	if len(title) != 0 {
		n.Title(title[0])
	}
	return n
}

func Badge(text string, severity ...string) *Node {
	n := NewNode("badge").Text(text)
	if len(severity) != 0 {
		n.Severity(severity[0])
	}
	return n
}

func (n *Node) Severity(severity string) *Node { return n.Prop("severity", severity) }

type decorationLabel struct {
	text  string
	width int
}

func measureDecorationLabel(n *Node, prop string) *decorationLabel {
	if cached, ok := n.Cache.LinesCacheData.(*decorationLabel); ok {
		return cached
	}
	label := Str(n, prop, "")
	if end := strings.IndexAny(label, "\r\n"); end >= 0 {
		label = label[:end]
	}
	cached := &decorationLabel{label, utext.TextWidth(label)}
	n.Cache.LinesCacheData = cached
	return cached
}

func measureDivider(n *Node) (int, int) {
	label := measureDecorationLabel(n, "title")
	if Str(n, "axis", "") == "vertical" {
		if label.width > 0 {
			return label.width, 3
		}
		return 1, 1
	}
	if label.width == 0 {
		return 1, 1
	}
	return label.width + 2, 1
}

func paintRule(screen tcell.Screen, bounds, clip core.Rect, glyph rune, style tcell.Style) {
	visible := bounds.Intersect(clip)
	for y := visible.Y; y < visible.Y+visible.H; y++ {
		for x := visible.X; x < visible.X+visible.W; x++ {
			terminal.PutRune(screen, x, y, glyph, style, visible)
		}
	}
}

func paintDivider(screen tcell.Screen, n *Node, _ string, style tcell.Style, bounds, clip core.Rect) {
	label := measureDecorationLabel(n, "title")
	if Str(n, "axis", "") == "vertical" {
		x := bounds.X + bounds.W/2
		mid := bounds.Y + bounds.H/2
		if label.width > 0 && label.width <= bounds.W && bounds.H >= 3 {
			paintRule(screen, core.Rect{X: x, Y: bounds.Y, W: 1, H: mid - bounds.Y}, clip, '│', style)
			paintRule(screen, core.Rect{X: x, Y: mid + 1, W: 1, H: bounds.Y + bounds.H - mid - 1}, clip, '│', style)
			terminal.Put(screen, bounds.X+(bounds.W-label.width)/2, mid, label.text, style, clip.Intersect(bounds))
			return
		}
		paintRule(screen, core.Rect{X: x, Y: bounds.Y, W: 1, H: bounds.H}, clip.Intersect(bounds), '│', style)
		return
	}
	line := core.Rect{X: bounds.X, Y: bounds.Y + bounds.H/2, W: bounds.W, H: min(1, bounds.H)}
	if label.width == 0 || label.width+2 > line.W {
		paintRule(screen, line, clip, '─', style)
		return
	}
	x := line.X + (line.W-label.width)/2
	end := x + label.width + 1
	paintRule(screen, core.Rect{X: line.X, Y: line.Y, W: x - line.X - 1, H: line.H}, clip, '─', style)
	paintRule(screen, core.Rect{X: end, Y: line.Y, W: line.X + line.W - end, H: line.H}, clip, '─', style)
	terminal.Put(screen, x, line.Y, label.text, style, clip.Intersect(line))
}

func measureBadge(n *Node) (int, int) {
	width := measureDecorationLabel(n, "text").width
	if width == 0 {
		return 1, 1
	}
	return width + 2, 1
}

func badgeSeverity(n *Node) int {
	switch Str(n, "severity", "neutral") {
	case "info":
		return 1
	case "success":
		return 2
	case "warn":
		return 3
	case "error":
		return 4
	default:
		return 0
	}
}

func BadgeStyle(n *Node, theme *core.Theme, style tcell.Style, cap terminal.CapabilityProfile) tcell.Style {
	colors := [...]string{theme.MutedForeground, theme.InfoForeground, theme.SuccessForeground, theme.WarningForeground, theme.ErrorForeground}
	color := colors[badgeSeverity(n)]
	if _, authored := core.StyleFromProps(n.Props).Foreground(); !authored && color != "" {
		return style.Foreground(terminal.ResolveColor(color, cap))
	}
	return style
}

func paintBadge(screen tcell.Screen, n *Node, _ string, style tcell.Style, bounds, clip core.Rect) {
	mark := rune("-i+!x"[badgeSeverity(n)])
	clip = bounds.Intersect(clip)
	terminal.PutRune(screen, bounds.X, bounds.Y, mark, style, clip)
	terminal.Put(screen, bounds.X+2, bounds.Y, measureDecorationLabel(n, "text").text, style, clip)
}
