package state

import (
	"maps"
	"reflect"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type Observer func(key string, oldValue, newValue any)

type CollectionState struct {
	Query              string
	Editing            bool
	X                  int
	Expanded           map[string]bool
	ExpandedVer        uint64
	ItemsCache         any
	ViewportCache      any
	DiffFolds          *DiffFolds
	DiffTarget         int
	ChoiceID           string
	HasChoice          bool
	DeclaredQuery      string
	Projection         any
	Table              *TableState
	TreeBeforeFilterID string
}

type DiffFolds struct {
	Source                   string
	DeclaredContext, Context bool
	Hunks                    map[int]struct{}
}

type TableOrder struct {
	Column int
	Desc   bool
}

type TableMark struct {
	ID    string
	Index int
}

type TableState struct {
	Declared, Order TableOrder
	Marks           map[TableMark]bool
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
	c.Expanded = make(map[string]bool, len(s.Expanded))
	for k, v := range s.Expanded {
		c.Expanded[k] = v
	}
	if s.Table != nil {
		table := *s.Table
		table.Marks = maps.Clone(table.Marks)
		c.Table = &table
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
	editorMarks                    *EditorMarks
	Control                        *ControlValue
	PopupOpen                      bool
	Split                          *SplitState
	Form                           *FormState
	Tooltip                        *TooltipState
}

type TooltipState struct {
	Target           string
	Bounds           core.Rect
	Width, Height    int
	DelayMS, TTLMS   int
	Started          time.Time
	Shown, Dismissed bool
}

type SplitSpec struct {
	Vertical, Fixed bool
	Initial         float64
}

type SplitState struct {
	Spec            SplitSpec
	Position, Start float64
	Dragging        bool
}

type ControlValue struct {
	Property        string
	Declared, Value any
}

func ClonePrimitiveState(s *PrimitiveState) *PrimitiveState {
	if s == nil {
		return nil
	}
	cp := *s
	if s.Split != nil {
		split := *s.Split
		cp.Split = &split
	}
	return &cp
}

type ScrollIntent struct {
	X, Y         int
	SetX, Bottom bool
	ItemIndex    int
}

type ScrollState struct {
	MaxX, MaxY int
	PropX      int
	Measured   bool
	Following  bool
	Pending    *ScrollIntent
}

type WidgetState struct {
	Value                            string
	Cursor, Anchor, Scroll, Selected int
	ScrollX                          int
	ScrollBox                        *ScrollState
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
	if s.ScrollBox != nil {
		scroll := *s.ScrollBox
		if scroll.Pending != nil {
			intent := *scroll.Pending
			scroll.Pending = &intent
		}
		cp.ScrollBox = &scroll
	}
	cp.Undo = append([]string(nil), s.Undo...)
	cp.Redo = append([]string(nil), s.Redo...)
	cp.Collection = CloneCollectionState(s.Collection)
	cp.Primitive = ClonePrimitiveState(s.Primitive)
	return &cp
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
