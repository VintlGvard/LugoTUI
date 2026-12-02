package collections

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func HandleKey(ctx *widgets.Context, n *widgets.Node, e *tcell.EventKey) (bool, error) {
	if !IsCollection(n) {
		return false, nil
	}
	if widgets.Flag(n, "disabled") {
		return true, nil
	}
	s, c := State(ctx, n)
	items := Items(ctx, n, c)
	body := Body(n, widgets.ContentRect(n))
	page := VisiblePage(n, body, Stride(n, items))
	if c.Editing && (n.Type == "list" || n.Type == "filepicker") {
		old := c.Query
		switch e.Key() {
		case tcell.KeyEscape, tcell.KeyEnter:
			c.Editing = false
		case tcell.KeyCtrlU:
			c.Query = ""
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			g := text.Graphemes(c.Query)
			if len(g) > 0 {
				c.Query = strings.Join(g[:len(g)-1], "")
			}
		case tcell.KeyRune:
			if len(c.Query)+len(string(e.Rune())) > core.MaxText {
				return true, fmt.Errorf("query exceeds 1 MiB")
			}
			c.Query += string(e.Rune())
		default:
			return true, nil
		}
		if old != c.Query {
			oldSelected, oldScroll := s.Selected, s.Scroll
			s.Selected = 0
			s.Scroll = 0
			if changeAction := widgets.Str(n, "on_change", ""); changeAction != "" {
				err := ctx.Dispatch(core.OriginWidget, n.ID, changeAction, map[string]any{"id": n.ID, "value": c.Query, "query": c.Query})
				if err != nil {
					c.Query = old
					s.Selected = oldSelected
					s.Scroll = oldScroll
				}
				return true, err
			}
		}
		return true, nil
	}
	if (n.Type == "list" || n.Type == "filepicker") && e.Key() == tcell.KeyRune && e.Rune() == '/' {
		c.Editing = true
		return true, nil
	}
	if n.Type == "viewport" {
		txt := ctx.Text(n)
		_, contentW := ViewportGutter(txt, body.W, widgets.Flag(n, "show_line_numbers"))
		lines := CachedViewportLines(c, txt, contentW, widgets.Flag(n, "soft_wrap"))
		switch e.Key() {
		case tcell.KeyUp:
			s.Scroll--
		case tcell.KeyDown:
			s.Scroll++
		case tcell.KeyPgUp:
			s.Scroll -= page
		case tcell.KeyPgDn:
			s.Scroll += page
		case tcell.KeyHome:
			s.Scroll = 0
			c.X = 0
		case tcell.KeyEnd:
			s.Scroll = len(lines) - body.H
		case tcell.KeyLeft:
			c.X = max(0, c.X-1)
		case tcell.KeyRight:
			if !widgets.Flag(n, "soft_wrap") {
				c.X++
			}
		case tcell.KeyCtrlD:
			s.Scroll += max(1, page/2)
		case tcell.KeyCtrlU:
			s.Scroll -= max(1, page/2)
		case tcell.KeyRune:
			switch e.Rune() {
			case 'k':
				s.Scroll--
			case 'j':
				s.Scroll++
			case 'h':
				c.X = max(0, c.X-1)
			case 'l':
				if !widgets.Flag(n, "soft_wrap") {
					c.X++
				}
			case 'g':
				s.Scroll = 0
				c.X = 0
			case 'G':
				s.Scroll = len(lines) - body.H
			case 'd':
				s.Scroll += max(1, page/2)
			case 'u':
				s.Scroll -= max(1, page/2)
			default:
				return false, nil
			}
		default:
			return false, nil
		}
		s.Scroll = max(0, min(s.Scroll, max(0, len(lines)-body.H)))
		return true, nil
	}
	Clamp(s, len(items))
	oldSelected := s.Selected
	switch e.Key() {
	case tcell.KeyUp:
		s.Selected--
	case tcell.KeyDown:
		s.Selected++
	case tcell.KeyHome:
		s.Selected = 0
	case tcell.KeyEnd:
		s.Selected = len(items) - 1
	case tcell.KeyPgUp:
		s.Selected -= page
	case tcell.KeyPgDn:
		s.Selected += page
	case tcell.KeyCtrlD:
		s.Selected += page
	case tcell.KeyCtrlU:
		s.Selected -= page
	case tcell.KeyRune:
		switch e.Rune() {
		case 'k':
			s.Selected--
		case 'j':
			s.Selected++
		case 'g':
			s.Selected = 0
		case 'G':
			s.Selected = len(items) - 1
		case 'h':
			if n.Type == "tree" && len(items) > 0 {
				it := items[s.Selected]
				if it.Branch && Expanded(c, it) {
					c.SetExpanded(it.ID, false)
					return true, nil
				}
			}
			return false, nil
		case 'l':
			if n.Type == "tree" && len(items) > 0 {
				it := items[s.Selected]
				if it.Branch && !Expanded(c, it) {
					c.SetExpanded(it.ID, true)
					return true, nil
				}
			}
			return false, nil
		case ' ':
			if n.Type == "tree" && len(items) > 0 {
				it := items[s.Selected]
				if it.Branch {
					c.SetExpanded(it.ID, !Expanded(c, it))
					return true, nil
				}
			}
			return false, nil
		default:
			return false, nil
		}
	case tcell.KeyEnter:
		if n.Type == "filepicker" && e.Modifiers()&tcell.ModCtrl != 0 && len(items) > 0 {
			it := items[s.Selected]
			if FileAllowed(n, it) {
				return true, ctx.Dispatch(core.OriginWidget, n.ID, widgets.Str(n, "on_select", ""), EventPayload(n, it.Index, it.Value))
			}
			return true, nil
		}
		return true, Activate(ctx, n, s, items)
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if n.Type == "filepicker" {
			dir := widgets.Str(n, "current_dir", widgets.Str(n, "path", "."))
			parent := filepath.Dir(dir)
			if strings.Contains(dir, "/") && !strings.Contains(dir, "\\") {
				parent = path.Dir(dir)
			}
			return true, ctx.Dispatch(core.OriginWidget, n.ID, widgets.Str(n, "on_navigate", ""), map[string]any{"id": n.ID, "path": parent})
		}
	case tcell.KeyLeft, tcell.KeyRight:
		if n.Type == "table" {
			maxX := max(0, TableTotalWidth(n)-body.W)
			if e.Key() == tcell.KeyRight {
				c.X = min(maxX, c.X+1)
			} else {
				c.X = max(0, c.X-1)
			}
		}
		if n.Type == "tree" && len(items) > 0 {
			it := items[s.Selected]
			expanded := Expanded(c, it)
			if e.Key() == tcell.KeyRight {
				if it.Branch {
					if expanded {
						if s.Selected+1 < len(items) {
							s.Selected++
						}
					} else {
						c.SetExpanded(it.ID, true)
					}
				}
			} else {
				if it.Branch && expanded {
					c.SetExpanded(it.ID, false)
				} else {
					for i := s.Selected - 1; i >= 0; i-- {
						if items[i].Depth < it.Depth {
							s.Selected = i
							break
						}
					}
				}
			}
		}
	}
	items = Items(ctx, n, c)
	Clamp(s, len(items))
	if s.Selected != oldSelected {
		if changeAction := widgets.Str(n, "on_change", ""); changeAction != "" {
			if s.Selected >= 0 && s.Selected < len(items) {
				it := items[s.Selected]
				err := ctx.Dispatch(core.OriginWidget, n.ID, changeAction, EventPayload(n, it.Index, it.Value))
				if err != nil {
					s.Selected = oldSelected
				}
				return true, err
			}
		}
	}
	return true, nil
}

func HandleMouse(ctx *widgets.Context, n *widgets.Node, e *tcell.EventMouse) (bool, error) {
	if !IsCollection(n) {
		return false, nil
	}
	if widgets.Flag(n, "disabled") {
		return true, nil
	}
	s, c := State(ctx, n)
	x, y := e.Position()
	body := Body(n, widgets.ContentRect(n))
	buttons := e.Buttons()
	if buttons&tcell.WheelUp != 0 {
		return HandleKey(ctx, n, tcell.NewEventKey(tcell.KeyUp, 0, 0))
	}
	if buttons&tcell.WheelDown != 0 {
		return HandleKey(ctx, n, tcell.NewEventKey(tcell.KeyDown, 0, 0))
	}
	if buttons&tcell.WheelLeft != 0 {
		return HandleKey(ctx, n, tcell.NewEventKey(tcell.KeyLeft, 0, 0))
	}
	if buttons&tcell.WheelRight != 0 {
		return HandleKey(ctx, n, tcell.NewEventKey(tcell.KeyRight, 0, 0))
	}
	if buttons&tcell.Button1 == 0 {
		return true, nil
	}
	if x < body.X || x >= body.X+body.W || y < body.Y || y >= body.Y+body.H {
		return true, nil
	}
	if n.Type == "viewport" {
		return true, nil
	}
	items := Items(ctx, n, c)
	stride := Stride(n, items)
	page := VisiblePage(n, body, stride)
	row := (y - body.Y) / stride
	index := s.Scroll + row
	if row < 0 || row >= page || row*stride >= body.H || index >= len(items) {
		return true, nil
	}
	oldSelected := s.Selected
	s.Selected = index
	if n.Type == "tree" {
		it := items[index]
		indent := max(0, int(widgets.Num(n, "branch_indent", 2)))
		if it.Branch && x < body.X+it.Depth*indent+2 {
			c.SetExpanded(it.ID, !Expanded(c, it))
			return true, nil
		}
	}
	if s.Selected != oldSelected {
		if changeAction := widgets.Str(n, "on_change", ""); changeAction != "" {
			if s.Selected >= 0 && s.Selected < len(items) {
				it := items[s.Selected]
				if err := ctx.Dispatch(core.OriginWidget, n.ID, changeAction, EventPayload(n, it.Index, it.Value)); err != nil {
					s.Selected = oldSelected
					return true, err
				}
			}
		}
	}
	return true, Activate(ctx, n, s, items)
}
