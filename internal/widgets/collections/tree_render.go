package collections

import (
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func paintTree(ctx *widgets.Context, screen tcell.Screen, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, st tcell.Style, cr, clip core.Rect) {
	p := treeItems(ctx, n, c)
	p.restore(s, c)
	body := treeBody(n, cr)
	if body.Y > cr.Y {
		prefix := "/ "
		if c.Editing {
			prefix = "Filter: "
		}
		terminal.Put(screen, cr.X, cr.Y, prefix+c.Query, st, clip.Intersect(cr))
	}
	page := VisiblePage(n, body, 1)
	revealChoice(s, len(p.items), page)
	clip = clip.Intersect(body)
	if clip.W == 0 || clip.H == 0 {
		return
	}
	if !p.hasEnabled {
		label := widgets.Str(n, "empty_text", "No nodes")
		if p.data.invalid {
			label = "Invalid tree data"
		}
		terminal.Put(screen, body.X, body.Y, label, st.Dim(true), clip)
		return
	}
	cursor := cursorPrefix(n)
	blankCursor := strings.Repeat(" ", text.TextWidth(cursor))
	gutter := treeGutter(n)
	for row := 0; row < min(page, body.H) && s.Scroll+row < len(p.items); row++ {
		index := s.Scroll + row
		it := p.items[index]
		style, prefix := st, blankCursor
		if index == s.Selected {
			style, prefix = selectedStyle(ctx, n, st), cursor
		}
		y := body.Y + row
		terminal.Fill(screen, core.Rect{X: body.X, Y: y, W: body.W, H: 1}.Intersect(clip), style)
		if it.Branch {
			glyph := gutter.closed
			if treeExpanded(c, it) || p.filterOpen(index) {
				glyph = gutter.open
			}
			terminal.Put(screen, body.X+it.Depth*gutter.indent, y, glyph, style, clip)
		}
		if gutter.icons {
			m, _ := it.Value.(map[string]any)
			if glyph, ok := m["icon"].(string); ok && glyph != "" {
				prefix += glyph + " "
			}
		}
		terminal.Put(screen, body.X+gutter.width(it.Depth), y, prefix+it.Text, style, clip)
	}
}

type treeGutterSpec struct {
	open, closed string
	indent, gap  int
	icons        bool
}

func treeGutter(n *widgets.Node) treeGutterSpec {
	open, closed := widgets.Str(n, "open_char", "▾"), widgets.Str(n, "close_char", "▸")
	return treeGutterSpec{open: open, closed: closed, indent: max(0, int(widgets.Num(n, "branch_indent", 2))),
		gap: max(text.TextWidth(open), text.TextWidth(closed)) + 1, icons: Option(n, "show_icons", true)}
}

func (g treeGutterSpec) width(depth int) int {
	return depth*g.indent + g.gap
}
