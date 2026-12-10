package collections

import (
	"fmt"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type listLayout struct {
	body                              core.Rect
	title, filter, status, help, page int
}

func listRegions(n *widgets.Node, cr core.Rect) listLayout {
	b := listLayout{body: cr, title: -1, filter: -1, status: -1, help: -1, page: -1}
	filterable := listFilterable(n)
	if b.body.H > 1 && Option(n, "show_title", filterable) && widgets.Str(n, "title", "") != "" {
		b.title = b.body.Y
		b.body.Y++
		b.body.H--
	}
	if b.body.H > 1 && filterable {
		b.filter = b.body.Y
		b.body.Y++
		b.body.H--
	}
	footer := []struct {
		key string
		row *int
	}{{"show_status", &b.status}, {"show_help", &b.help}, {"show_pagination", &b.page}}
	available := 0
	for _, item := range footer {
		if b.body.H-available > 1 && Option(n, item.key, filterable) {
			*item.row = available
			available++
		}
	}
	b.body.H -= available
	for _, item := range footer {
		if *item.row >= 0 {
			*item.row += b.body.Y + b.body.H
		}
	}
	return b
}

func listStride(n *widgets.Node, p *listProjection) int {
	return max(p.stride, int(widgets.Num(n, "item_height", 1)))
}

func selectedStyle(ctx *widgets.Context, n *widgets.Node, style tcell.Style) tcell.Style {
	style = style.Reverse(true)
	if fg := widgets.Str(n, "selected_fg", ""); fg != "" {
		style = style.Foreground(terminal.ResolveColor(fg, ctx.Capabilities)).Reverse(false)
	}
	if bg := widgets.Str(n, "selected_bg", ""); bg != "" {
		style = style.Background(terminal.ResolveColor(bg, ctx.Capabilities)).Reverse(false)
	}
	if widgets.Flag(n, "selected_bold") {
		style = style.Bold(true)
	}
	return style
}

func cursorPrefix(n *widgets.Node) string {
	if prefix := widgets.Str(n, "cursor_prefix", ""); prefix != "" {
		return prefix
	}
	if widgets.Flag(n, "show_cursor") {
		return "❯ "
	}
	return ""
}

func paintList(ctx *widgets.Context, screen tcell.Screen, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, st tcell.Style, cr, clip core.Rect) {
	p := listItems(ctx, n, c)
	p.restore(s, c)
	regions := listRegions(n, cr)
	body := regions.body
	stride := listStride(n, p)
	page := VisiblePage(n, body, stride)
	revealChoice(s, len(p.items), page)
	if regions.title >= 0 {
		terminal.Put(screen, cr.X, regions.title, widgets.Str(n, "title", ""), st.Bold(true), clip)
	}
	if regions.filter >= 0 {
		prefix := "/ "
		if c.Editing || widgets.Flag(n, "always_filter") {
			prefix = "Filter: "
		}
		terminal.Put(screen, cr.X, regions.filter, prefix+c.Query, st, clip)
	}
	if regions.status >= 0 {
		terminal.Put(screen, cr.X, regions.status, fmt.Sprintf("%d items", p.count), st, clip)
	}
	if regions.help >= 0 {
		help := "↑/↓ select • enter open • / filter"
		if widgets.Flag(n, "always_filter") {
			help = "↑/↓ select • enter open • type to filter"
		}
		terminal.Put(screen, cr.X, regions.help, help, st, clip)
	}
	if regions.page >= 0 {
		terminal.Put(screen, cr.X, regions.page, fmt.Sprintf("%d / %d", max(0, s.Selected)/page+1, max(1, (len(p.items)+page-1)/page)), st, clip)
	}
	clip = body.Intersect(clip)
	if message := listMessage(n, p.count); message != "" || listUnavailable(n) {
		terminal.Put(screen, body.X, body.Y, message, st.Dim(true), clip)
		return
	}
	prefix := cursorPrefix(n)
	blankPrefix := strings.Repeat(" ", text.TextWidth(prefix))
	for i := s.Scroll; i < min(len(p.items), s.Scroll+page); i++ {
		row := body.Y + (i-s.Scroll)*stride
		bounds := core.Rect{X: body.X, Y: row, W: body.W, H: min(stride, body.Y+body.H-row)}
		if visible := bounds.Intersect(clip); visible.W > 0 && visible.H > 0 {
			paintListItem(ctx, screen, n, p.items[i], i == s.Selected, prefix, blankPrefix, st, bounds, clip)
		}
	}
}

func paintListItem(ctx *widgets.Context, screen tcell.Screen, n *widgets.Node, it Item, selected bool, prefix, blankPrefix string, style tcell.Style, bounds, clip core.Rect) {
	line := clip.Intersect(core.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: 1})
	if it.Header {
		terminal.Put(screen, bounds.X, bounds.Y, it.Text, style.Bold(true).Dim(true), line)
		return
	}
	labelPrefix := blankPrefix
	if selected {
		style = selectedStyle(ctx, n, style)
		labelPrefix = prefix
	}
	if it.Disabled {
		style = style.Dim(true)
	}
	terminal.Fill(screen, bounds.Intersect(clip), style)
	labelWidth := bounds.W
	if it.Detail != "" {
		width := text.TextWidth(it.Detail)
		if width > 0 && width+1 < bounds.W && text.TextWidth(labelPrefix+it.Text)+width+1 <= bounds.W {
			labelWidth -= width + 1
			terminal.Put(screen, bounds.X+labelWidth+1, bounds.Y, it.Detail, style.Dim(true), line)
		}
	}
	line = line.Intersect(core.Rect{X: bounds.X, Y: bounds.Y, W: labelWidth, H: 1})
	terminal.Put(screen, bounds.X, bounds.Y, labelPrefix+it.Text, style, line)
	if it.Description != "" && bounds.H > 1 {
		line := clip.Intersect(core.Rect{X: bounds.X, Y: bounds.Y + 1, W: bounds.W, H: 1})
		terminal.Put(screen, bounds.X+min(2, max(0, bounds.W-1)), bounds.Y+1, it.Description, style.Dim(true), line)
	}
}
