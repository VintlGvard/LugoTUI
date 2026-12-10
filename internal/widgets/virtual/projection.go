package virtual

import (
	"reflect"
	"strconv"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

type config struct {
	count, width, estimate, fixedHeight, version int
	renderer                                     any
}

type anchor struct {
	id          string
	index, cell int
}

type projection struct {
	config
	items       []any
	ids         map[string]int
	index       heightIndex
	dataErr     string
	inputErr    string
	entries     map[int]*entry
	frame       Frame
	clip        core.Rect
	top         anchor
	offset      int
	overscan    int
	ready       bool
	frameNumber uint64
	material    Budget
	capacity    Budget
	limited     bool
	autoRail    bool
}

func sameSource(a, b []any) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

func newProjection(old *projection, cfg config, items []any, inputErr string) *projection {
	p := &projection{config: cfg, items: items, inputErr: inputErr, dataErr: inputErr}
	same := old != nil && sameSource(old.items, items) && old.inputErr == inputErr
	if same {
		p.ids, p.dataErr = old.ids, old.dataErr
	} else if inputErr == "" {
		ids, err := widgets.IndexVirtualIDs(items)
		if err != nil {
			p.dataErr = err.Error()
		} else {
			p.ids = ids
		}
	}
	if p.dataErr != "" {
		return p
	}
	estimate := cfg.estimate
	if cfg.fixedHeight > 0 {
		estimate = cfg.fixedHeight
	}
	p.index = newHeightIndex(cfg.count, estimate, cfg.fixedHeight > 0)
	if old == nil || old.width != p.width || old.renderer != p.renderer || old.version != p.version || old.fixedHeight != p.fixedHeight {
		return p
	}
	if p.index.heights != nil {
		for i, height := range old.index.heights {
			if height != 0 {
				if j := p.reusableIndex(old, i, same); j >= 0 {
					p.index.heights[j] = height
				}
			}
		}
		p.index.rebuild()
	}
	for i, row := range old.entries {
		if j := p.reusableIndex(old, i, same); j >= 0 {
			if p.entries == nil {
				p.entries = make(map[int]*entry, len(old.entries))
			}
			copy := *row
			copy.frameNumber = 0
			p.entries[j] = &copy
		}
	}
	return p
}

func (p *projection) reusableIndex(old *projection, i int, same bool) int {
	j := i
	if id := old.id(i); id != "" {
		var ok bool
		if j, ok = p.ids[id]; !ok {
			return -1
		}
	}
	if j >= p.index.count {
		return -1
	}
	if p.renderer != nil {
		if i != j || !same && !reflect.DeepEqual(old.item(i), p.item(j)) {
			return -1
		}
	} else if !same && old.label(i) != p.label(j) {
		return -1
	}
	return j
}

func (p *projection) item(i int) any {
	if i >= 0 && i < len(p.items) {
		return p.items[i]
	}
	return nil
}

func (p *projection) id(i int) string {
	m, _ := p.item(i).(map[string]any)
	id, _ := m["id"].(string)
	return id
}

func (p *projection) label(i int) string {
	switch v := p.item(i).(type) {
	case string:
		return v
	case map[string]any:
		label, _ := v["text"].(string)
		return label
	default:
		return strconv.Itoa(i + 1)
	}
}

func (p *projection) anchorAt(offset int) anchor {
	i, start := p.index.locate(offset)
	if i < 0 {
		return p.top
	}
	return anchor{id: p.id(i), index: i, cell: max(0, offset-start)}
}

func (p *projection) restoreAnchor(a anchor) anchor {
	if a.id != "" {
		if i, ok := p.ids[a.id]; ok {
			a.index = i
		} else {
			a.id, a.cell = "", 0
		}
	}
	a.index = min(p.index.count-1, max(0, a.index))
	return a
}

func (p *projection) reconcileSelection(n *widgets.Node, s *state.WidgetState) {
	if id := s.Collection.ChoiceID; s.Collection.HasChoice && id != "" {
		index, found := p.ids[id]
		if !found {
			s.Selected = -1
			return
		}
		s.Selected = index
		return
	}
	if p.index.count == 0 {
		s.Selected = -1
		return
	}
	if s.Selected < 0 {
		s.Selected = int(widgets.Num(n, "selected", 0))
	}
	s.Selected = min(p.index.count-1, s.Selected)
	p.choose(s, s.Selected)
}

func (p *projection) choose(s *state.WidgetState, i int) {
	s.Selected = i
	s.Collection.HasChoice, s.Collection.ChoiceID = true, p.id(i)
}
