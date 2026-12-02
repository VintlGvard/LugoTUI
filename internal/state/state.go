package state

import (
	"reflect"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
)

type Observer func(key string, oldValue, newValue any)

type CollectionState struct {
	Query         string
	Editing       bool
	X             int
	Expanded      map[string]bool
	ExpandedVer   uint64
	ItemsCache    any
	ViewportCache any
}

func (c *CollectionState) SetExpanded(id string, expanded bool) {
	if c == nil {
		return
	}
	if c.Expanded == nil {
		c.Expanded = map[string]bool{}
	}
	if prev, ok := c.Expanded[id]; ok && prev == expanded {
		return
	}
	c.Expanded[id] = expanded
	c.ExpandedVer++
}

func CloneCollectionState(s *CollectionState) *CollectionState {
	if s == nil {
		return nil
	}
	c := *s
	c.ItemsCache = nil
	c.ViewportCache = nil
	c.Expanded = make(map[string]bool, len(s.Expanded))
	for k, v := range s.Expanded {
		c.Expanded[k] = v
	}
	return &c
}

type PrimitiveState struct {
	Initialized                    bool
	Last                           time.Time
	Elapsed                        time.Duration
	Duration, ResetKey             float64
	Running, RunningProp, TimedOut bool
	Frame                          int
	FrameElapsed                   time.Duration
	Percent, From, Target          float64
	ProgressElapsed                time.Duration
	Page                           int
	PageProp                       float64
	Full, FullProp                 bool
	CursorBlinked                  bool
	CursorElapsed                  time.Duration
}

func ClonePrimitiveState(s *PrimitiveState) *PrimitiveState {
	if s == nil {
		return nil
	}
	cp := *s
	return &cp
}

type WidgetState struct {
	Value                            string
	Cursor, Anchor, Scroll, Selected int
	Undo, Redo                       []string
	Collection                       *CollectionState
	Primitive                        *PrimitiveState
	IndexedValue                     string
	IndexedWidth                     int
	IndexedMultiline                 bool
	Indexed                          bool
	Clusters                         []string
	Positions                        [][2]int
}

func CloneWidgetState(s *WidgetState) *WidgetState {
	if s == nil {
		return nil
	}
	cp := *s
	cp.Undo = append([]string(nil), s.Undo...)
	cp.Redo = append([]string(nil), s.Redo...)
	cp.Collection = CloneCollectionState(s.Collection)
	cp.Primitive = ClonePrimitiveState(s.Primitive)
	cp.Clusters = nil
	cp.Positions = nil
	cp.Indexed = false
	return &cp
}

func EditorPositions(g []string, width int, multiline bool) [][2]int {
	p := make([][2]int, len(g)+1)
	x, y := 0, 0
	for i, s := range g {
		if multiline && s != "\n" && x+text.TextWidth(s) > width && x > 0 {
			x = 0
			y++
		}
		p[i] = [2]int{x, y}
		if s == "\n" && multiline {
			x = 0
			y++
		} else {
			x += text.TextWidth(s)
		}
	}
	p[len(g)] = [2]int{x, y}
	return p
}

func (s *WidgetState) EditorIndex(width int, multiline bool) ([]string, [][2]int) {
	if !s.Indexed || s.IndexedValue != s.Value {
		s.Clusters = text.Graphemes(s.Value)
		s.Positions = nil
		s.IndexedValue = s.Value
	}
	if s.Positions == nil || s.IndexedWidth != width || s.IndexedMultiline != multiline {
		s.Positions = EditorPositions(s.Clusters, width, multiline)
		s.IndexedWidth = width
		s.IndexedMultiline = multiline
	}
	s.Indexed = true
	return s.Clusters, s.Positions
}

func CloneData(src map[string]any) map[string]any {
	out := make(map[string]any, len(src))
	for k, v := range src {
		if cloned, err := core.CloneValue(v); err == nil {
			out[k] = cloned
		} else {
			out[k] = v
		}
	}
	return out
}

func CloneStateMap(src map[string]*WidgetState) map[string]*WidgetState {
	out := make(map[string]*WidgetState, len(src))
	for id, s := range src {
		out[id] = CloneWidgetState(s)
	}
	return out
}

func EqualValue(a, b any) bool {
	switch av := a.(type) {
	case nil:
		return b == nil
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case float64:
		bv, ok := b.(float64)
		return ok && av == bv
	case int:
		bv, ok := b.(int)
		return ok && av == bv
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	default:
		return reflect.DeepEqual(a, b)
	}
}

func Notify(observers []Observer, key string, oldVal, newVal any) {
	if len(observers) == 0 {
		return
	}
	if cloned, err := core.CloneValue(oldVal); err == nil {
		oldVal = cloned
	}
	if cloned, err := core.CloneValue(newVal); err == nil {
		newVal = cloned
	}
	for _, fn := range observers {
		if fn != nil {
			fn(key, oldVal, newVal)
		}
	}
}
