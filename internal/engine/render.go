package engine

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
	utext "github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type Theme = core.Theme

func DefaultTheme() Theme    { return core.DefaultTheme() }
func TokyoNightTheme() Theme { return core.TokyoNightTheme() }
func CatppuccinTheme() Theme { return core.CatppuccinTheme() }
func DraculaTheme() Theme    { return core.DraculaTheme() }
func NordTheme() Theme       { return core.NordTheme() }

func themeStyle(theme Theme, n *Node, focused bool) tcell.Style {
	defaults := DefaultTheme()
	if theme.Foreground == "" {
		theme.Foreground = defaults.Foreground
	}
	if theme.Background == "" {
		theme.Background = defaults.Background
	}
	if theme.FocusForeground == "" {
		theme.FocusForeground = defaults.FocusForeground
	}
	fg := theme.Foreground
	if focused {
		fg = theme.FocusForeground
	}
	return tcell.StyleDefault.Foreground(tcell.GetColor(str(n, "fg", fg))).Background(tcell.GetColor(str(n, "bg", theme.Background))).Bold(flag(n, "bold"))
}

type diffCell struct {
	mainc        rune
	comb         string
	width        int
	continuation bool
	style        tcell.Style
}

type cellBuffer struct {
	tcell.Screen
	w, h           int
	front          []diffCell
	back           []diffCell
	lastScreen     tcell.Screen
	forceAll       bool
	hasCursorState bool
	cursorVisible  bool
	cursorX        int
	cursorY        int
}

func (cb *cellBuffer) begin(s tcell.Screen, w, h int) {
	cb.Screen = s
	w, h = max(0, w), max(0, h)
	size := w * h
	needReset := cb.forceAll || cb.lastScreen != s || cb.w != w || cb.h != h || len(cb.front) != size
	if !needReset && size > 0 {
		mc0, _, st0, _ := s.GetContent(0, 0)
		mcN, _, stN, _ := s.GetContent(w-1, h-1)
		if mc0 != cb.front[0].mainc || st0 != cb.front[0].style || (!cb.front[size-1].continuation && (mcN != cb.front[size-1].mainc || stN != cb.front[size-1].style)) {
			needReset = true
		}
	}
	if needReset {
		cb.lastScreen = s
		cb.w, cb.h = w, h
		if cap(cb.front) < size {
			cb.front = make([]diffCell, size)
		} else {
			cb.front = cb.front[:size]
		}
		if cap(cb.back) < size {
			cb.back = make([]diffCell, size)
		} else {
			cb.back = cb.back[:size]
		}
		cb.forceAll = true
		cb.hasCursorState = false
		s.Clear()
	} else {
		cb.forceAll = false
	}
	empty := diffCell{mainc: ' ', width: 1, style: tcell.StyleDefault}
	for i := range cb.back {
		cb.back[i] = empty
	}
}

func (cb *cellBuffer) putCellWidth(x, y int, mainc rune, comb string, w int, st tcell.Style) {
	if x < 0 || x >= cb.w || y < 0 || y >= cb.h {
		return
	}
	if w < 1 {
		w = 1
	}
	idx := y*cb.w + x
	if cb.back[idx].continuation && x > 0 {
		cb.back[idx-1] = diffCell{mainc: ' ', width: 1, style: cb.back[idx-1].style}
	}
	if cb.back[idx].width > 1 && x+1 < cb.w && cb.back[idx+1].continuation {
		cb.back[idx+1] = diffCell{mainc: ' ', width: 1, style: cb.back[idx+1].style}
	}
	if w > 1 && x+1 < cb.w {
		if cb.back[idx+1].width > 1 && x+2 < cb.w && cb.back[idx+2].continuation {
			cb.back[idx+2] = diffCell{mainc: ' ', width: 1, style: cb.back[idx+2].style}
		}
		cb.back[idx+1] = diffCell{continuation: true, style: st}
	}
	cb.back[idx] = diffCell{mainc: mainc, comb: comb, width: w, style: st}
}

func (cb *cellBuffer) SetContent(x, y int, mainc rune, combc []rune, style tcell.Style) {
	var comb string
	if len(combc) > 0 {
		comb = string(combc)
	}
	w := uniseg.StringWidth(string(mainc) + comb)
	cb.putCellWidth(x, y, mainc, comb, max(1, w), style)
}

func (cb *cellBuffer) flush(s tcell.Screen) bool {
	if cb.w <= 0 || cb.h <= 0 {
		return cb.forceAll
	}
	changed := cb.forceAll
	for i, c := range cb.back {
		if cb.forceAll || c != cb.front[i] {
			cb.front[i] = c
			if c.continuation {
				continue
			}
			changed = true
			x, y := i%cb.w, i/cb.w
			var comb []rune
			if c.comb != "" {
				comb = []rune(c.comb)
			}
			s.SetContent(x, y, c.mainc, comb, c.style)
		}
	}
	cb.forceAll = false
	return changed
}

func put(s tcell.Screen, x, y int, text string, st tcell.Style, clip Rect) {
	if y < clip.Y || y >= clip.Y+clip.H {
		return
	}
	cb, isBuf := s.(*cellBuffer)
	if utext.IsASCII(text) {
		for i := 0; i < len(text); i++ {
			if x >= clip.X && x < clip.X+clip.W {
				if isBuf {
					cb.putCellWidth(x, y, rune(text[i]), "", 1, st)
				} else {
					s.SetContent(x, y, rune(text[i]), nil, st)
				}
			}
			x++
			if x >= clip.X+clip.W {
				break
			}
		}
		return
	}
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		w := g.Width()
		if w == 0 {
			continue
		}
		if x >= clip.X && x+w <= clip.X+clip.W {
			cluster := g.Str()
			first, size := utf8.DecodeRuneInString(cluster)
			if isBuf {
				comb := ""
				if len(cluster) > size {
					comb = cluster[size:]
				}
				cb.putCellWidth(x, y, first, comb, w, st)
			} else {
				var comb []rune
				if len(cluster) > size {
					comb = []rune(cluster[size:])
				}
				s.SetContent(x, y, first, comb, st)
			}
		}
		x += w
		if x >= clip.X+clip.W {
			break
		}
	}
}

func putRune(s tcell.Screen, x, y int, r rune, st tcell.Style, clip Rect) {
	if x >= clip.X && x < clip.X+clip.W && y >= clip.Y && y < clip.Y+clip.H {
		if cb, ok := s.(*cellBuffer); ok {
			cb.putCellWidth(x, y, r, "", 1, st)
		} else {
			s.SetContent(x, y, r, nil, st)
		}
	}
}

func fill(s tcell.Screen, r Rect, st tcell.Style) {
	if cb, ok := s.(*cellBuffer); ok {
		x0, y0 := max(0, r.X), max(0, r.Y)
		x1, y1 := min(cb.w, r.X+r.W), min(cb.h, r.Y+r.H)
		if x0 >= x1 || y0 >= y1 {
			return
		}
		cell := diffCell{mainc: ' ', width: 1, style: st}
		for y := y0; y < y1; y++ {
			row := y * cb.w
			if x0 > 0 && cb.back[row+x0].continuation {
				cb.back[row+x0-1] = diffCell{mainc: ' ', width: 1, style: cb.back[row+x0-1].style}
			}
			if x1 < cb.w && cb.back[row+x1].continuation {
				cb.back[row+x1] = diffCell{mainc: ' ', width: 1, style: cb.back[row+x1].style}
			}
			for x := x0; x < x1; x++ {
				cb.back[row+x] = cell
			}
		}
		return
	}
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			s.SetContent(x, y, ' ', nil, st)
		}
	}
}

func (r *Runtime) text(n *Node) string {
	if key := str(n, "bind", ""); key != "" {
		if v, ok := r.Data[key].(string); ok {
			return v
		}
	}
	return str(n, "text", "")
}

func (r *Runtime) Items(n *Node) []any {
	if key := str(n, "source", ""); key != "" {
		if a, ok := r.Data[key].([]any); ok {
			return a
		}
	}
	a, _ := n.Props["items"].([]any)
	return a
}

func (r *Runtime) items(n *Node) []any { return r.Items(n) }

func contentRect(n *Node) Rect {
	insets := nodeInsets(n)
	return Rect{X: n.Rect.X + insets.Left, Y: n.Rect.Y + insets.Top, W: max(0, n.Rect.W-insets.Horizontal()), H: max(0, n.Rect.H-insets.Vertical())}
}

func (r *Runtime) scrollDigest() uint64 {
	var h uint64 = 14695981039346656037
	for n := range ordered(r.Root) {
		if n.Type == "scroll" {
			if st := r.State[n.ID]; st != nil {
				for i := 0; i < len(n.ID); i++ {
					h ^= uint64(n.ID[i])
					h *= 1099511628211
				}
				h ^= uint64(st.Scroll) + 0x9e3779b97f4a7c15
				h *= 1099511628211
			}
		}
	}
	return h
}

func borderGlyphsFor(n *Node) (bool, BorderGlyphs) {
	if !core.NodeBorderSides(n).Any() {
		return false, BorderGlyphs{}
	}
	if bg, ok := n.Props["border_glyphs"].(BorderGlyphs); ok {
		return true, bg
	}
	bVal := n.Props["border"]
	styleName := str(n, "border_style", "")
	if s, ok := bVal.(string); ok && s != "" && s != "false" {
		styleName = s
	}
	switch strings.ToLower(styleName) {
	case "rounded":
		return true, BorderRounded
	case "double":
		return true, BorderDouble
	case "thick", "heavy":
		return true, BorderThick
	case "ascii":
		return true, BorderASCII
	default:
		return true, BorderSingle
	}
}

type canvasImpl struct {
	screen  tcell.Screen
	cr      Rect
	clip    Rect
	focused bool
	baseSt  tcell.Style
}

func (c *canvasImpl) Width() int      { return c.cr.W }
func (c *canvasImpl) Height() int     { return c.cr.H }
func (c *canvasImpl) Bounds() Rect    { return Rect{X: 0, Y: 0, W: c.cr.W, H: c.cr.H} }
func (c *canvasImpl) IsFocused() bool { return c.focused }

func (c *canvasImpl) SetCell(x, y int, r rune, st ...tcell.Style) {
	if x < 0 || x >= c.cr.W || y < 0 || y >= c.cr.H {
		return
	}
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	putRune(c.screen, c.cr.X+x, c.cr.Y+y, r, s, c.clip)
}

func (c *canvasImpl) Print(x, y int, text string, st ...tcell.Style) {
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	curX := x
	for _, g := range graphemes(text) {
		gw := textWidth(g)
		if curX >= 0 && curX < c.cr.W && y >= 0 && y < c.cr.H {
			put(c.screen, c.cr.X+curX, c.cr.Y+y, g, s, c.clip)
		}
		curX += gw
	}
}

func (c *canvasImpl) Printf(x, y int, st tcell.Style, format string, args ...any) {
	c.Print(x, y, fmt.Sprintf(format, args...), st)
}

func (c *canvasImpl) Fill(r Rect, ch rune, st ...tcell.Style) {
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			c.SetCell(x, y, ch, s)
		}
	}
}

func (c *canvasImpl) LineH(x, y, w int, ch rune, st ...tcell.Style) {
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	for i := 0; i < w; i++ {
		c.SetCell(x+i, y, ch, s)
	}
}

func (c *canvasImpl) LineV(x, y, h int, ch rune, st ...tcell.Style) {
	s := c.baseSt
	if len(st) > 0 {
		s = st[0]
	}
	for i := 0; i < h; i++ {
		c.SetCell(x, y+i, ch, s)
	}
}

func (r *Runtime) InvalidateScreen() {
	if r != nil && r.cellBuf != nil {
		r.cellBuf.forceAll = true
		r.cellBuf.hasCursorState = false
	}
}

func (r *Runtime) syncLayoutText() bool {
	textChanged := false
	var bindText func(*Node)
	bindText = func(n *Node) {
		if n == nil {
			return
		}
		var bound string
		var isBound bool
		if n.Type == "text" || n.Type == "button" {
			if key := str(n, "bind", ""); key != "" {
				bound, isBound = r.Data[key].(string)
			}
		}
		curText := str(n, "text", "")
		if n.LayoutText != bound || n.LayoutBound != isBound || n.LastPropText != curText {
			n.LayoutText, n.LayoutBound, n.LastPropText = bound, isBound, curText
			textChanged = true
		}
		for _, child := range n.Children {
			bindText(child)
		}
	}
	bindText(r.Root)
	return textChanged
}

func (r *Runtime) Layout(w, h int) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	w, h = max(0, w), max(0, h)
	r.syncLayoutText()
	Layout(r.Root, w, h)
	r.applyScroll(r.Root)
	r.layoutValid = true
	r.lastLayoutW = w
	r.lastLayoutH = h
	r.lastLayoutRev = r.Revision
	r.lastScrollDigest = r.scrollDigest()
	return nil
}

func (r *Runtime) Draw(s tcell.Screen, diagnostic string) {
	w, h := s.Size()
	if r.Inline && r.InlineHeight > 0 && r.InlineHeight < h {
		h = r.InlineHeight
	}
	sd := r.scrollDigest()
	textChanged := r.syncLayoutText()
	if textChanged || !r.layoutValid || r.lastLayoutW != w || r.lastLayoutH != h || r.lastLayoutRev != r.Revision || r.lastScrollDigest != sd {
		_ = r.Layout(w, h)
	}
	r.ReconcileFocus()
	if r.cellBuf == nil {
		r.cellBuf = &cellBuffer{}
	}
	r.cellBuf.begin(s, w, h)
	target := tcell.Screen(r.cellBuf)
	cursorVisible := false
	cursorX, cursorY := -1, -1
	var paint func(*Node, tcell.Style)
	paint = func(n *Node, bgStyle tcell.Style) {
		if flag(n, "hidden") || n.Clip.W == 0 || n.Clip.H == 0 {
			return
		}
		st := themeStyle(r.Theme, n, r.Focus == n.ID)
		forceFill := str(n, "position", "") == "absolute" || num(n, "z_index", 0) != 0 || flag(n, "modal")
		if forceFill || st != bgStyle {
			fill(target, n.Clip, st)
		}
		rect := n.Rect
		sides := core.NodeBorderSides(n)
		if hasB, bg := borderGlyphsFor(n); hasB && rect.W >= 1 && rect.H >= 1 {
			borderSt := st
			if bfg := str(n, "border_fg", str(n, "border_color", "")); bfg != "" {
				borderSt = borderSt.Foreground(tcell.GetColor(bfg))
			}
			if bbg := str(n, "border_bg", ""); bbg != "" {
				borderSt = borderSt.Background(tcell.GetColor(bbg))
			}
			x0, x1 := rect.X, rect.X+rect.W-1
			y0, y1 := rect.Y, rect.Y+rect.H-1
			if sides.Top {
				for x := x0; x <= x1; x++ {
					putRune(target, x, y0, bg.Top, borderSt, n.Clip)
				}
			}
			if sides.Bottom && (!sides.Top || rect.H >= 2) {
				for x := x0; x <= x1; x++ {
					putRune(target, x, y1, bg.Bottom, borderSt, n.Clip)
				}
			}
			if sides.Left {
				for y := y0; y <= y1; y++ {
					putRune(target, x0, y, bg.Left, borderSt, n.Clip)
				}
			}
			if sides.Right && (!sides.Left || rect.W >= 2) {
				for y := y0; y <= y1; y++ {
					putRune(target, x1, y, bg.Right, borderSt, n.Clip)
				}
			}
			if rect.W >= 2 && rect.H >= 2 {
				if sides.Top && sides.Left {
					putRune(target, x0, y0, bg.TopLeft, borderSt, n.Clip)
				}
				if sides.Top && sides.Right {
					putRune(target, x1, y0, bg.TopRight, borderSt, n.Clip)
				}
				if sides.Bottom && sides.Left {
					putRune(target, x0, y1, bg.BottomLeft, borderSt, n.Clip)
				}
				if sides.Bottom && sides.Right {
					putRune(target, x1, y1, bg.BottomRight, borderSt, n.Clip)
				}
			}
			title := str(n, "title", "")
			if title != "" && sides.Top && rect.W >= 3 {
				titleSt := borderSt
				if tfg := str(n, "title_fg", ""); tfg != "" {
					titleSt = titleSt.Foreground(tcell.GetColor(tfg))
				}
				put(target, rect.X+2, rect.Y, title, titleSt, intersect(n.Clip, Rect{X: rect.X + 1, Y: rect.Y, W: max(0, rect.W-2), H: 1}))
			}
		}
		cr := contentRect(n)
		clip := intersect(cr, n.Clip)
		state := r.State[n.ID]
		if n.CustomPaint != nil {
			cv := &canvasImpl{
				screen:  target,
				cr:      cr,
				clip:    clip,
				focused: r.Focus == n.ID,
				baseSt:  st,
			}
			n.CustomPaint(cv)
			for _, c := range sortedChildren(n) {
				paint(c, st)
			}
			return
		}
		if r.paintCollection(target, n, st, cr, clip) || r.paintPrimitive(target, n, st, cr, clip) {
			for _, c := range sortedChildren(n) {
				paint(c, st)
			}
			return
		}
		switch n.Type {
		case "custom":
		case "text", "button":
			text := r.text(n)
			if n.Type == "button" {
				prefix, suffix := buttonAffixes(n)
				reqW := textWidth(text) + textWidth(prefix) + textWidth(suffix)
				compact := strings.TrimSpace(prefix) + strings.TrimSpace(suffix)
				if cr.W > 0 {
					if cr.W >= reqW {
						text = prefix + text + suffix
					} else if cr.W >= textWidth(prefix)+textWidth(suffix) {
						avail := cr.W - textWidth(prefix) - textWidth(suffix)
						text = prefix + utext.Truncate(text, avail) + suffix
					} else if compact != "" && cr.W >= textWidth(compact) {
						text = compact
					} else if compact != "" {
						text = string([]rune(compact)[:1])
					} else {
						text = ""
					}
				} else {
					text = prefix + text + suffix
				}
			}
			paintText(target, n, text, st, cr, clip)
		case "list":
			if state != nil {
				items := r.items(n)
				state.Selected = max(0, min(state.Selected, len(items)-1))
				if state.Selected < state.Scroll {
					state.Scroll = state.Selected
				}
				if state.Selected >= state.Scroll+cr.H {
					state.Scroll = max(0, state.Selected-cr.H+1)
				}
				cursorPrefix := str(n, "cursor_prefix", "")
				if cursorPrefix == "" && flag(n, "show_cursor") {
					cursorPrefix = "❯ "
				}
				for y := 0; y < cr.H && y+state.Scroll < len(items); y++ {
					index := y + state.Scroll
					ls := st
					if index == state.Selected {
						ls = ls.Reverse(true)
						if sfg := str(n, "selected_fg", ""); sfg != "" {
							ls = ls.Foreground(tcell.GetColor(sfg)).Reverse(false)
						}
						if sbg := str(n, "selected_bg", ""); sbg != "" {
							ls = ls.Background(tcell.GetColor(sbg)).Reverse(false)
						}
						if flag(n, "selected_bold") {
							ls = ls.Bold(true)
						}
					}
					fill(target, intersect(Rect{X: cr.X, Y: cr.Y + y, W: cr.W, H: 1}, clip), ls)
					itemText, _ := collectionLabel(items[index])
					if _, isStr := items[index].(string); !isStr {
						if _, isMap := items[index].(map[string]any); !isMap {
							itemText = fmt.Sprint(items[index])
						}
					}
					if cursorPrefix != "" {
						if index == state.Selected {
							itemText = cursorPrefix + itemText
						} else {
							itemText = strings.Repeat(" ", textWidth(cursorPrefix)) + itemText
						}
					}
					put(target, cr.X, cr.Y+y, itemText, ls, clip)
				}
			}
		case "input", "textarea":
			if state != nil {
				outer := cr
				cr = editorRect(n, state)
				clip = intersect(cr, n.Clip)
				gs, positions := editorIndex(n, state, cr.W)
				state.Cursor = max(0, min(state.Cursor, len(gs)))
				pos := positions[state.Cursor]
				if n.Type == "input" {
					if pos[0] < state.Scroll {
						state.Scroll = pos[0]
					}
					if pos[0] >= state.Scroll+cr.W {
						state.Scroll = max(0, pos[0]-cr.W+1)
					}
				} else {
					if pos[1] < state.Scroll {
						state.Scroll = pos[1]
					}
					if pos[1] >= state.Scroll+cr.H {
						state.Scroll = max(0, pos[1]-cr.H+1)
					}
				}
				prefixClip := intersect(outer, n.Clip)
				line, previousRow := 1, -1
				for i, p := range positions {
					if cr.X == outer.X {
						break
					}
					if p[1] != previousRow {
						logical := 0
						if i == 0 || gs[i-1] == "\n" {
							logical = line
						}
						y := outer.Y + p[1]
						if n.Type == "textarea" {
							y -= state.Scroll
						}
						put(target, outer.X, y, editorLinePrefix(n, state.Value, logical), st, prefixClip)
						previousRow = p[1]
					}
					if i < len(gs) && gs[i] == "\n" {
						line++
					}
				}
				if state.Value == "" {
					paintText(target, n, editorDisplay(n, state), st.Dim(true), cr, clip)
				}
				start, end := 0, len(gs)
				if n.Type == "textarea" {
					start, end = visibleEditorRange(positions, state.Scroll, cr.H)
				}
				for i := start; i < end; i++ {
					g := gs[i]
					if g == "\n" {
						continue
					}
					p := positions[i]
					x, y := cr.X+p[0], cr.Y+p[1]
					if n.Type == "input" {
						x -= state.Scroll
					} else {
						y -= state.Scroll
					}
					is := st
					if state.Anchor >= 0 && i >= min(state.Anchor, state.Cursor) && i < max(state.Anchor, state.Cursor) {
						is = is.Reverse(true)
					}
					put(target, x, y, g, is, clip)
				}
				if suffix := editorSuggestion(n, state); suffix != "" && r.Focus == n.ID {
					p := positions[len(gs)]
					x, y := cr.X+p[0], cr.Y+p[1]
					if n.Type == "input" {
						x -= state.Scroll
					} else {
						y -= state.Scroll
					}
					put(target, x, y, suffix, st.Dim(true), clip)
				}
				if r.Focus == n.ID {
					x, y := cr.X+pos[0], cr.Y+pos[1]
					if n.Type == "input" {
						x -= state.Scroll
					} else {
						y -= state.Scroll
					}
					if x >= clip.X && x < clip.X+clip.W && y >= clip.Y && y < clip.Y+clip.H {
						mode := str(n, "cursor_mode", "blink")
						if mode != "hidden" && mode != "hide" {
							p := r.primitive(n)
							if mode != "blink" || !p.CursorBlinked {
								cursorVisible = true
								cursorX, cursorY = x, y
								if cch := str(n, "cursor_char", ""); cch != "" {
									put(target, x, y, cch, st.Reverse(true), clip)
								}
							}
						}
					}
				}
			}
		}
		for _, c := range sortedChildren(n) {
			paint(c, st)
		}
	}
	paint(r.Root, tcell.StyleDefault)
	if diagnostic != "" && h > 0 {
		st := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorMaroon)
		fill(target, Rect{X: 0, Y: h - 1, W: w, H: 1}, st)
		put(target, 0, h-1, diagnostic, st, Rect{X: 0, Y: h - 1, W: w, H: 1})
		if cursorY == h-1 {
			cursorVisible = false
			cursorX, cursorY = -1, -1
		}
	}
	cellsChanged := r.cellBuf.flush(s)
	cursorChanged := !r.cellBuf.hasCursorState ||
		r.cellBuf.cursorVisible != cursorVisible ||
		(cursorVisible && (r.cellBuf.cursorX != cursorX || r.cellBuf.cursorY != cursorY))
	if cursorChanged {
		if cursorVisible {
			s.ShowCursor(cursorX, cursorY)
		} else {
			s.HideCursor()
		}
		r.cellBuf.hasCursorState = true
		r.cellBuf.cursorVisible = cursorVisible
		r.cellBuf.cursorX = cursorX
		r.cellBuf.cursorY = cursorY
	}
	if cellsChanged || cursorChanged {
		s.Show()
	}
}

func (r *Runtime) applyScroll(n *Node) {
	if n == nil {
		return
	}
	if n.Type == "scroll" && r.State[n.ID] != nil {
		cr := contentRect(n)
		state := r.State[n.ID]
		state.Scroll = max(0, min(state.Scroll, max(0, n.ScrollExtent-cr.H)))
		if state.Scroll > 0 {
			viewportClip := intersect(cr, n.Clip)
			var translate func(*Node, Rect)
			translate = func(c *Node, parentClip Rect) {
				c.Rect.Y -= state.Scroll
				c.Clip = intersect(c.Rect, parentClip)
				childClip := intersect(contentRect(c), c.Clip)
				for _, ch := range c.Children {
					translate(ch, childClip)
				}
			}
			for _, c := range n.Children {
				translate(c, viewportClip)
			}
		}
	}
	for _, c := range n.Children {
		r.applyScroll(c)
	}
}

func plainText(n *Node) string {
	if spans, ok := n.Props["spans"].([]any); ok {
		var b strings.Builder
		for _, v := range spans {
			m, _ := v.(map[string]any)
			s, _ := m["text"].(string)
			b.WriteString(s)
		}
		return b.String()
	}
	return str(n, "text", str(n, "title", ""))
}

func cachedLineSpans(n *Node, text string, width int, wrap bool, limit int) []utext.WrappedLine {
	if n != nil && n.LinesCacheValid && n.LinesCacheText == text && n.LinesCacheWidth == width && n.LinesCacheWrap == wrap && n.LinesCacheLimit == limit {
		return n.LinesCache
	}
	lines := utext.WrapLines(text, width, wrap, limit)
	if n != nil {
		n.LinesCacheText = text
		n.LinesCacheWidth = width
		n.LinesCacheWrap = wrap
		n.LinesCacheLimit = limit
		n.LinesCache = lines
		n.LinesCacheValid = true
	}
	return lines
}

func paintText(screen tcell.Screen, n *Node, text string, base tcell.Style, cr, clip Rect) {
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
		text = plainText(n)
	}
	spanIndex := 0
	for y, wl := range cachedLineSpans(n, text, cr.W, str(n, "wrap", "") != "none", max(0, clip.Y+clip.H-cr.Y)) {
		if y >= cr.H {
			break
		}
		if len(styles) == 0 {
			put(screen, cr.X, cr.Y+y, wl.Text, base, clip)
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
				if cb, isBuf := screen.(*cellBuffer); isBuf {
					comb := ""
					if len(cluster) > size {
						comb = cluster[size:]
					}
					cb.putCellWidth(x, cr.Y+y, first, comb, w, st)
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

func TextWidth(s string) int                           { return utext.TextWidth(s) }
func textWidth(s string) int                           { return utext.TextWidth(s) }
func graphemes(s string) []string                      { return utext.Graphemes(s) }
func Lines(text string, width int, wrap bool) []string { return utext.Lines(text, width, wrap) }
func LimitedLines(text string, width int, wrap bool, limit int) []string {
	return utext.LimitedLines(text, width, wrap, limit)
}
