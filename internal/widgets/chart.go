package widgets

import (
	"math"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
)

func Sparkline(values ...float64) *Node { return NewNode("sparkline").Values(values...) }
func BarChart(values ...float64) *Node  { return NewNode("bar_chart").Values(values...) }

func (n *Node) Values(values ...float64) *Node { return n.Prop("values", slices.Clone(values)) }
func (n *Node) Labels(labels ...string) *Node  { return n.Prop("labels", slices.Clone(labels)) }

type chartData struct {
	values    []float64
	labels    []string
	low, high float64
	width     int
	empty     string
}

func chartProjection(n *Node) *chartData {
	if cached, ok := n.Cache.LinesCacheData.(*chartData); ok {
		return cached
	}
	d := &chartData{}
	switch values := n.Props["values"].(type) {
	case []float64:
		d.values = values
	case []any:
		d.values = make([]float64, len(values))
		for i, v := range values {
			d.values[i], _ = core.FloatVal(v)
		}
	}
	if len(d.values) == 0 {
		d.empty = Str(n, "empty_text", "No data")
		d.width = utext.TextWidth(d.empty)
	} else {
		d.low, d.high = d.values[0], d.values[0]
		for _, v := range d.values[1:] {
			d.low, d.high = min(d.low, v), max(d.high, v)
		}
		switch labels := n.Props["labels"].(type) {
		case []string:
			d.labels = labels[:min(len(labels), len(d.values))]
		case []any:
			d.labels = make([]string, min(len(labels), len(d.values)))
			for i := range d.labels {
				d.labels[i], _ = labels[i].(string)
			}
		}
		for _, label := range d.labels {
			d.width = max(d.width, utext.TextWidth(label))
		}
	}
	n.Cache.LinesCacheData = d
	return d
}

func chartFraction(v, low, high float64) float64 {
	if low == high {
		return 0.5
	}
	if low < 0 && high > 0 {
		scale := max(-low, high)
		return (v/scale - low/scale) / (high/scale - low/scale)
	}
	return (v - low) / (high - low)
}

func measureChart(n *Node) (int, int) {
	d := chartProjection(n)
	if len(d.values) == 0 {
		return max(1, d.width), 1
	}
	if n.Type == "sparkline" {
		return len(d.values), 1
	}
	return 12 + d.width, len(d.values)
}

func paintChart(screen tcell.Screen, n *Node, _ string, style tcell.Style, bounds, clip core.Rect) {
	visible := bounds.Intersect(clip)
	if visible.W <= 0 || visible.H <= 0 {
		return
	}
	d := chartProjection(n)
	if len(d.values) == 0 {
		terminal.Put(screen, bounds.X, bounds.Y, d.empty, style, visible)
		return
	}
	if n.Type == "sparkline" {
		paintSparkline(screen, style, bounds, visible, d)
		return
	}
	paintBars(screen, style, bounds, visible, d)
}

func paintSparkline(screen tcell.Screen, style tcell.Style, bounds, visible core.Rect, d *chartData) {
	if bounds.Y != visible.Y {
		return
	}
	levels := [...]rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	start := max(0, len(d.values)-bounds.W)
	for x, i := visible.X, start+visible.X-bounds.X; x < visible.X+visible.W && i < len(d.values); x, i = x+1, i+1 {
		glyph := '·'
		if d.low != 0 || d.high != 0 {
			level := int(math.Round(chartFraction(d.values[i], d.low, d.high) * 7))
			glyph = levels[min(7, max(0, level))]
		}
		terminal.PutRune(screen, x, bounds.Y, glyph, style, visible)
	}
}

func paintBars(screen tcell.Screen, style tcell.Style, bounds, visible core.Rect, d *chartData) {
	labelWidth := min(d.width, (bounds.W-1)/2)
	x := bounds.X
	if labelWidth > 0 {
		x += labelWidth + 1
	}
	width := bounds.X + bounds.W - x
	labels := visible.Intersect(core.Rect{X: bounds.X, Y: bounds.Y, W: labelWidth, H: bounds.H})
	low, high := min(0, d.low), max(0, d.high)
	span := width - 1
	axis := int(math.Round(chartFraction(0, low, high) * float64(span)))
	if low < 0 && high > 0 && span >= 2 {
		axis = max(1, min(axis, span-1))
	}
	for y := visible.Y; y < visible.Y+visible.H && y-bounds.Y < len(d.values); y++ {
		i := y - bounds.Y
		if labelWidth != 0 && labels.W != 0 && i < len(d.labels) {
			terminal.Put(screen, bounds.X, y, d.labels[i], style, labels)
		}
		paintBar(screen, style, visible, x, y, span, axis, d.values[i], low, high)
	}
}

func paintBar(screen tcell.Screen, style tcell.Style, clip core.Rect, x, y, span, axis int, v, low, high float64) {
	if span < 2 && v != 0 {
		glyph := '+'
		if v < 0 {
			glyph = '-'
		}
		terminal.PutRune(screen, x, y, glyph, style, clip)
		return
	}
	terminal.PutRune(screen, x+axis, y, '|', style, clip)
	if v < 0 {
		length := max(1, int(math.Round(v/low*float64(axis))))
		paintRule(screen, core.Rect{X: x + axis - length, Y: y, W: length, H: 1}, clip, '-', style)
	}
	if v > 0 {
		length := max(1, int(math.Round(v/high*float64(span-axis))))
		paintRule(screen, core.Rect{X: x + axis + 1, Y: y, W: length, H: 1}, clip, '+', style)
	}
}
