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

type ViewportLine struct {
	Glyphs      []string
	LogicalLine int
}

func ViewportGutter(txt string, width int, showLineNumbers bool) (int, int) {
	if !showLineNumbers {
		return 0, width
	}
	linesTotal := strings.Count(txt, "\n") + 1
	gutterW := len(fmt.Sprintf("%d", linesTotal)) + 2
	return gutterW, max(1, width-gutterW)
}

func TableTotalWidth(n *widgets.Node) int {
	columns, _ := Array(n.Props["columns"])
	total, count := 0, 0
	for _, v := range columns {
		m, ok := v.(map[string]any)
		if !ok {
			continue
		}
		width, ok := Number(m["width"])
		if !ok {
			continue
		}
		total += width
		count++
	}
	if count > 1 {
		total += count - 1
	}
	return total
}

type viewportLinesCache struct {
	text  string
	width int
	wrap  bool
	lines []ViewportLine
}

func CachedViewportLines(c *state.CollectionState, txt string, width int, wrap bool) []ViewportLine {
	if c != nil {
		if cache, ok := c.ViewportCache.(*viewportLinesCache); ok && cache.text == txt && cache.width == width && cache.wrap == wrap {
			return cache.lines
		}
	}
	lines := ViewportLines(txt, width, wrap)
	if c != nil {
		c.ViewportCache = &viewportLinesCache{text: txt, width: width, wrap: wrap, lines: lines}
	}
	return lines
}

func ViewportLines(txt string, width int, wrap bool) []ViewportLine {
	lines := []ViewportLine{{LogicalLine: 1}}
	logical := 1
	x := 0
	for _, g := range text.Graphemes(txt) {
		if g == "\n" || g == "\r\n" {
			logical++
			lines = append(lines, ViewportLine{LogicalLine: logical})
			x = 0
			continue
		}
		w := text.TextWidth(g)
		if wrap && x > 0 && x+w > max(1, width) {
			lines = append(lines, ViewportLine{})
			x = 0
		}
		lines[len(lines)-1].Glyphs = append(lines[len(lines)-1].Glyphs, g)
		x += w
	}
	return lines
}

func paintTableRow(screen tcell.Screen, n *widgets.Node, value any, header bool, x, y int, st tcell.Style, clip core.Rect, offset int) {
	columns, _ := Array(n.Props["columns"])
	cells, _ := Array(value)
	x -= offset
	for i, v := range columns {
		m, ok := v.(map[string]any)
		if !ok {
			continue
		}
		width, ok := Number(m["width"])
		if !ok {
			continue
		}
		txt := ""
		cellStyle := st
		align, _ := m["align"].(string)
		if align == "" {
			align = "left"
		}
		if header {
			txt, _ = m["title"].(string)
		} else if i < len(cells) {
			if s, ok := cells[i].(string); ok {
				txt = s
			} else if cm, ok := cells[i].(map[string]any); ok {
				txt, _ = cm["text"].(string)
				if a, ok := cm["align"].(string); ok && a != "" {
					align = a
				}
				if fg, ok := cm["fg"].(string); ok && fg != "" {
					cellStyle = cellStyle.Foreground(tcell.GetColor(fg))
				}
				if bg, ok := cm["bg"].(string); ok && bg != "" {
					cellStyle = cellStyle.Background(tcell.GetColor(bg))
				}
				if bold, ok := cm["bold"].(bool); ok && bold {
					cellStyle = cellStyle.Bold(true)
				}
			}
		}
		drawX := x
		if align != "left" {
			if tw := text.TextWidth(txt); tw < width {
				if align == "right" {
					drawX = x + (width - tw)
				} else if align == "center" {
					drawX = x + (width-tw)/2
				}
			}
		}
		terminal.Put(screen, drawX, y, txt, cellStyle, clip.Intersect(core.Rect{X: x, Y: y, W: width, H: 1}))
		x += width + 1
	}
}

func paintViewport(ctx *widgets.Context, screen tcell.Screen, n *widgets.Node, s *state.WidgetState, c *state.CollectionState, st tcell.Style, cr, clip core.Rect) {
	txt := ctx.Text(n)
	gutterW, contentW := ViewportGutter(txt, cr.W, widgets.Flag(n, "show_line_numbers"))
	lines := CachedViewportLines(c, txt, contentW, widgets.Flag(n, "soft_wrap"))
	s.Scroll = max(0, min(s.Scroll, max(0, len(lines)-cr.H)))
	maxWidth := 0
	for _, line := range lines {
		maxWidth = max(maxWidth, text.TextWidth(strings.Join(line.Glyphs, "")))
	}
	if widgets.Flag(n, "soft_wrap") {
		c.X = 0
	} else {
		c.X = max(0, min(c.X, max(0, maxWidth-contentW)))
	}
	if gutterW > 0 {
		gutterClip := clip.Intersect(core.Rect{X: cr.X, Y: cr.Y, W: min(cr.W, gutterW), H: cr.H})
		for row := 0; row < cr.H && s.Scroll+row < len(lines); row++ {
			ln := lines[s.Scroll+row].LogicalLine
			if ln > 0 {
				numStr := fmt.Sprintf("%*d ", gutterW-1, ln)
				terminal.Put(screen, cr.X, cr.Y+row, numStr, st.Dim(true), gutterClip)
			}
		}
	}
	textClip := clip.Intersect(core.Rect{X: cr.X + gutterW, Y: cr.Y, W: max(0, cr.W-gutterW), H: cr.H})
	highlights, _ := Array(n.Props["highlights"])
	gs := text.Graphemes(txt)
	x, y := 0, 0
	for i, g := range gs {
		if g == "\n" || g == "\r\n" {
			x = 0
			y++
			continue
		}
		w := text.TextWidth(g)
		if widgets.Flag(n, "soft_wrap") && x > 0 && x+w > max(1, contentW) {
			x = 0
			y++
		}
		if y >= s.Scroll+cr.H {
			break
		}
		if y >= s.Scroll {
			style := st
			for _, v := range highlights {
				m, ok := v.(map[string]any)
				if !ok {
					continue
				}
				a, ok := Number(m["start"])
				b, ok2 := Number(m["end"])
				if ok && ok2 && i+1 >= a && i+1 <= b {
					style = style.Reverse(true)
					break
				}
			}
			terminal.Put(screen, cr.X+gutterW+x-c.X, cr.Y+y-s.Scroll, g, style, textClip)
		}
		x += w
	}
}

func Paint(ctx *widgets.Context, screen tcell.Screen, n *widgets.Node, st tcell.Style, cr, clip core.Rect) bool {
	if !IsCollection(n) {
		return false
	}
	s, c := State(ctx, n)
	if n.Type == "viewport" {
		paintViewport(ctx, screen, n, s, c, st, cr, clip)
		return true
	}
	items := Items(ctx, n, c)
	body := Body(n, cr)
	stride := Stride(n, items)
	page := VisiblePage(n, body, stride)
	Reveal(s, len(items), page)
	if n.Type == "table" {
		c.X = max(0, min(c.X, max(0, TableTotalWidth(n)-body.W)))
		if Option(n, "show_header", true) {
			paintTableRow(screen, n, nil, true, cr.X, cr.Y, st.Bold(true), clip, c.X)
		}
	}
	if n.Type == "list" || n.Type == "filepicker" {
		y := cr.Y
		if Option(n, "show_title", true) && widgets.Str(n, "title", "") != "" {
			terminal.Put(screen, cr.X, y, widgets.Str(n, "title", ""), st.Bold(true), clip)
			y++
		}
		if widgets.Flag(n, "filterable") || n.Type == "filepicker" {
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
		cursorPrefix := widgets.Str(n, "cursor_prefix", "")
		if cursorPrefix == "" && widgets.Flag(n, "show_cursor") {
			cursorPrefix = "❯ "
		}
		if s.Scroll+row == s.Selected {
			style = style.Reverse(true)
			if sfg := widgets.Str(n, "selected_fg", ""); sfg != "" {
				style = style.Foreground(tcell.GetColor(sfg)).Reverse(false)
			}
			if sbg := widgets.Str(n, "selected_bg", ""); sbg != "" {
				style = style.Background(tcell.GetColor(sbg)).Reverse(false)
			}
			if widgets.Flag(n, "selected_bold") {
				style = style.Bold(true)
			}
		}
		if n.Type == "filepicker" && !FileAllowed(n, it) {
			style = style.Dim(true)
		}
		terminal.Fill(screen, core.Rect{X: body.X, Y: y, W: body.W, H: min(stride, body.Y+body.H-y)}.Intersect(clip), style)
		if n.Type == "table" {
			paintTableRow(screen, n, it.Value, false, body.X, y, style, body.Intersect(clip), c.X)
			continue
		}
		label := it.Text
		if cursorPrefix != "" {
			if s.Scroll+row == s.Selected {
				label = cursorPrefix + label
			} else {
				label = strings.Repeat(" ", text.TextWidth(cursorPrefix)) + label
			}
		}
		if n.Type == "tree" {
			prefix := "  "
			if it.Branch {
				openChar := widgets.Str(n, "open_char", "▾")
				closeChar := widgets.Str(n, "close_char", "▸")
				if Expanded(c, it) {
					prefix = openChar + " "
				} else {
					prefix = closeChar + " "
				}
			}
			indent := max(0, int(widgets.Num(n, "branch_indent", 2)))
			label = strings.Repeat(" ", indent*it.Depth) + prefix + label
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
