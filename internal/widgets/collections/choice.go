package collections

import (
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type choices struct {
	items      []Item
	byID       map[string]int
	hasEnabled bool
}

func indexChoices(items []Item, idCapacity int) choices {
	p := choices{items: items}
	for i, it := range items {
		p.hasEnabled = p.hasEnabled || !it.Header && !it.Disabled
		if it.ID == "" || it.Header {
			continue
		}
		if p.byID == nil {
			p.byID = make(map[string]int, idCapacity)
		}
		if _, repeated := p.byID[it.ID]; repeated {
			p.byID[it.ID] = -1
		} else {
			p.byID[it.ID] = i
		}
	}
	return p
}

func (p choices) selectable(i int) bool {
	return i >= 0 && i < len(p.items) && !p.items[i].Header && !p.items[i].Disabled
}

func (p choices) indexOf(id string) int {
	if i, ok := p.byID[id]; ok && p.selectable(i) {
		return i
	}
	return -1
}

func (p choices) nearest(i, step int) int {
	if !p.hasEnabled {
		return -1
	}
	i = max(0, min(i, len(p.items)-1))
	for j := i; j >= 0 && j < len(p.items); j += step {
		if p.selectable(j) {
			return j
		}
	}
	for j := i - step; j >= 0 && j < len(p.items); j -= step {
		if p.selectable(j) {
			return j
		}
	}
	return -1
}

func (p choices) choose(s *state.WidgetState, c *state.CollectionState, i int) {
	s.Selected, c.ChoiceID, c.HasChoice = i, "", p.selectable(i)
	if c.HasChoice {
		if id := p.items[i].ID; id != "" && p.indexOf(id) == i {
			c.ChoiceID = id
		}
	}
}

func (p choices) restore(s *state.WidgetState, c *state.CollectionState) {
	if c.ChoiceID != "" {
		s.Selected = p.indexOf(c.ChoiceID)
		return
	}
	if c.HasChoice && p.selectable(s.Selected) {
		return
	}
	if len(p.items) != 0 {
		p.choose(s, c, p.nearest(s.Selected, 1))
	}
}

func matchOrFirst(p choices, id string) int {
	if i := p.indexOf(id); i >= 0 {
		return i
	}
	return p.nearest(0, 1)
}

func revealChoice(s *state.WidgetState, count, page int) {
	if s.Selected < 0 {
		s.Scroll = max(0, min(s.Scroll, count-page))
		return
	}
	Reveal(s, count, page)
}

func sameArray(a, b []any) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

func moveChoice(e *tcell.EventKey, current, count, page int, vi bool) (int, int, bool) {
	switch e.Key() {
	case tcell.KeyHome:
		return 0, 1, true
	case tcell.KeyEnd:
		return count - 1, -1, true
	case tcell.KeyUp:
		if current < 0 {
			return count - 1, -1, true
		}
		return current - 1, -1, true
	case tcell.KeyDown:
		return current + 1, 1, true
	case tcell.KeyPgUp:
		return current - page, -1, true
	case tcell.KeyPgDn:
		return current + page, 1, true
	}
	if vi {
		switch e.Key() {
		case tcell.KeyCtrlU:
			return current - page, -1, true
		case tcell.KeyCtrlD:
			return current + page, 1, true
		case tcell.KeyRune:
			switch e.Rune() {
			case 'k':
				return current - 1, -1, true
			case 'j':
				return current + 1, 1, true
			case 'g':
				return 0, 1, true
			case 'G':
				return count - 1, -1, true
			}
		}
	}
	return 0, 0, false
}

func choicePayload(n *widgets.Node, item Item, value any) map[string]any {
	payload := EventPayload(n, item.Index, value)
	if item.ID != "" {
		payload["item_id"] = item.ID
	}
	return payload
}

type savedChoice struct {
	selected, scroll int
	id, query        string
	hasChoice        bool
}

func saveChoice(s *state.WidgetState, c *state.CollectionState) savedChoice {
	return savedChoice{s.Selected, s.Scroll, c.ChoiceID, c.Query, c.HasChoice}
}

func (p savedChoice) restore(ctx *widgets.Context, id string) {
	if s := ctx.State[id]; s != nil && s.Collection != nil {
		s.Selected, s.Scroll = p.selected, p.scroll
		s.Collection.ChoiceID, s.Collection.HasChoice, s.Collection.Query = p.id, p.hasChoice, p.query
	}
}

func liveChoiceNode(ctx *widgets.Context, id, kind string) *widgets.Node {
	n := ctx.Nodes[id]
	if n != nil && n.Type == kind && ctx.Focus == id && !widgets.Flag(n, "disabled") && !widgets.Flag(n, "hidden") {
		return n
	}
	return nil
}
