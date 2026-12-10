package collections

import (
	"fmt"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func Paint(ctx *widgets.Context, screen tcell.Screen, n *widgets.Node, st tcell.Style, cr, clip core.Rect) bool {
	if !IsCollection(n) || n.Type == "viewport" {
		return false
	}
	s, c := State(ctx, n)
	switch n.Type {
	case "list":
		paintList(ctx, screen, n, s, c, st, cr, clip)
		return true
	case "table":
		paintTable(ctx, screen, n, s, c, st, cr, clip)
		return true
	case "tree":
		paintTree(ctx, screen, n, s, c, st, cr, clip)
		return true
	}
	items := Items(ctx, n, c)
	body := Body(n, cr)
	stride := Stride(n, items)
	page := VisiblePage(n, body, stride)
	Reveal(s, len(items), page)
	if n.Type == "filepicker" {
		y := cr.Y
		if Option(n, "show_title", true) && widgets.Str(n, "title", "") != "" {
			terminal.Put(screen, cr.X, y, widgets.Str(n, "title", ""), st.Bold(true), clip)
			y++
		}
		{
			prefix := "/ "
			if c.Editing {
				prefix = "Filter: "
			}
			terminal.Put(screen, cr.X, y, prefix+c.Query, st, clip)
		}
		y = body.Y + body.H
		if Option(n, "show_status", true) {
			terminal.Put(screen, cr.X, y, fmt.Sprintf("%d items", len(items)), st, clip)
			y++
		}
		if Option(n, "show_help", true) {
			terminal.Put(screen, cr.X, y, "↑/↓ select • enter open • / filter", st, clip)
			y++
		}
		if Option(n, "show_pagination", true) {
			terminal.Put(screen, cr.X, y, fmt.Sprintf("%d / %d", s.Selected/page+1, max(1, (len(items)+page-1)/page)), st, clip)
		}
	}
	for row := 0; row < page && row*stride < body.H && s.Scroll+row < len(items); row++ {
		it := items[s.Scroll+row]
		y := body.Y + row*stride
		style := st
		cursorPrefix := cursorPrefix(n)
		if s.Scroll+row == s.Selected {
			style = selectedStyle(ctx, n, style)
		}
		if n.Type == "filepicker" && !FileAllowed(n, it) {
			style = style.Dim(true)
		}
		terminal.Fill(screen, core.Rect{X: body.X, Y: y, W: body.W, H: min(stride, body.Y+body.H-y)}.Intersect(clip), style)
		label := it.Text
		if cursorPrefix != "" {
			if s.Scroll+row == s.Selected {
				label = cursorPrefix + label
			} else {
				label = strings.Repeat(" ", text.TextWidth(cursorPrefix)) + label
			}
		}
		if n.Type == "filepicker" {
			if it.Dir {
				label += "/"
			}
			details := []string{}
			if widgets.Flag(n, "show_permissions") && it.Permissions != "" {
				details = append(details, it.Permissions)
			}
			if widgets.Flag(n, "show_size") && it.Size != "" {
				details = append(details, it.Size)
			}
			if len(details) > 0 {
				detailStr := strings.Join(details, " ")
				detailW := text.TextWidth(detailStr)
				detailX := max(body.X+text.TextWidth(label)+1, body.X+body.W-detailW)
				terminal.Put(screen, detailX, y, detailStr, style.Dim(true), body.Intersect(clip))
			}
		}
		terminal.Put(screen, body.X, y, label, style, body.Intersect(clip))
		if stride == 2 && y+1 < body.Y+body.H {
			terminal.Put(screen, body.X+2, y+1, it.Description, style.Dim(true), body.Intersect(clip))
		}
	}
	return true
}
