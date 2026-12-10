package collections

import (
	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type tableView struct {
	columns, body core.Rect
	page, maxX    int
	markerWidth   int
	indicatorY    int
}

func prepareTable(ctx *widgets.Context, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, cr core.Rect) (*tableProjection, tableView) {
	v := tableView{columns: cr, body: Body(n, cr), indicatorY: -1}
	if widgets.Flag(n, "multi_select") && cr.W >= 4 {
		v.markerWidth = 2
		v.columns.X += v.markerWidth
		v.columns.W -= v.markerWidth
	}
	p := tableItems(ctx, n, c).withWidth(c, v.columns.W)
	v.maxX = max(0, p.totalWidth-v.columns.W)
	if v.maxX > 0 && cr.H > 0 && cr.W > 0 {
		if Option(n, "show_header", true) {
			v.indicatorY = cr.Y
		} else if v.body.H > 1 {
			v.body.H--
			v.indicatorY = v.body.Y + v.body.H
		} else if cr.W > 1 {
			v.indicatorY = cr.Y
		}
	}
	v.page = VisiblePage(n, v.body, 1)
	c.X = max(0, min(c.X, v.maxX))
	p.restore(s, c)
	revealChoice(s, len(p.items), v.page)
	return p, v
}

func paintTable(ctx *widgets.Context, screen tcell.Screen, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, st tcell.Style, cr, clip core.Rect) {
	p, v := prepareTable(ctx, n, s, c, cr)
	colClip := clip.Intersect(v.columns)
	if Option(n, "show_header", true) && cr.H > 0 {
		paintTableRow(ctx, screen, p, nil, true, v.columns.X-c.X, cr.Y, st.Bold(true), colClip)
	}
	if len(p.items) == 0 && v.body.H > 0 {
		terminal.Put(screen, v.body.X, v.body.Y, widgets.Str(n, "empty_text", "No rows"), st.Dim(true), v.body.Intersect(clip))
	}
	for row := 0; row < min(v.page, v.body.H) && s.Scroll+row < len(p.items); row++ {
		i, y := s.Scroll+row, v.body.Y+row
		style := st
		marked := widgets.Flag(n, "multi_select") && tableMarked(c, p, i)
		if i == s.Selected {
			style = selectedStyle(ctx, n, st)
		} else if marked {
			style = st.Reverse(true)
		}
		terminal.Fill(screen, core.Rect{X: cr.X, Y: y, W: cr.W, H: 1}.Intersect(clip), style)
		if v.markerWidth > 0 && marked {
			terminal.Put(screen, cr.X, y, "✓", style, clip)
		}
		paintTableRow(ctx, screen, p, tableCells(p.items[i].Value), false, v.columns.X-c.X, y, style, colClip)
	}
	if v.indicatorY >= 0 {
		if cr.W == 1 && c.X > 0 && c.X < v.maxX {
			terminal.Put(screen, cr.X, v.indicatorY, "↔", st, clip)
			return
		}
		if c.X > 0 {
			terminal.Put(screen, cr.X, v.indicatorY, "‹", st, clip)
		}
		if c.X < v.maxX {
			terminal.Put(screen, cr.X+cr.W-1, v.indicatorY, "›", st, clip)
		}
	}
}

func paintTableRow(ctx *widgets.Context, screen tcell.Screen, p *tableProjection, cells []any, header bool, x, y int, style tcell.Style, clip core.Rect) {
	for i, span := range p.spans {
		col := core.Rect{X: x + span.Start, Y: y, W: span.Size, H: 1}
		if col.X >= clip.X+clip.W {
			break
		}
		visible := clip.Intersect(col)
		if visible.W <= 0 || visible.H <= 0 {
			continue
		}
		fields, _ := p.data.columns[i].(map[string]any)
		align, _ := fields["align"].(string)
		cellStyle := style
		var label string
		if header {
			label, _ = fields["title"].(string)
			if p.order.Column == i+1 {
				arrow := "↑"
				if p.order.Desc {
					arrow = "↓"
				}
				terminal.Put(screen, col.X+col.W-1, y, arrow, style, visible)
				col.W = max(0, col.W-2)
				visible = visible.Intersect(col)
			}
		} else {
			var cell map[string]any
			label, cell = tableCell(cells, i)
			cellStyle, align = tableCellStyle(ctx, style, align, cell)
		}
		drawX := col.X
		if align == "right" || align == "center" {
			padding := max(0, col.W-text.TextWidth(label))
			if align == "center" {
				padding /= 2
			}
			drawX += padding
		}
		terminal.Put(screen, drawX, y, label, cellStyle, visible)
	}
}

func tableCellStyle(ctx *widgets.Context, base tcell.Style, align string, cell map[string]any) (tcell.Style, string) {
	if cell == nil {
		return base, align
	}
	if a, ok := cell["align"].(string); ok && a != "" {
		align = a
	}
	fg, _ := cell["fg"].(string)
	bg, _ := cell["bg"].(string)
	base = terminal.ApplyStyle(base, core.NewStyle().FG(fg).BG(bg), ctx.Capabilities)
	if bold, _ := cell["bold"].(bool); bold {
		base = base.Bold(true)
	}
	return base, align
}
