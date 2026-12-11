package lua

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	glua "github.com/yuin/gopher-lua"
)

const MaxValues = core.MaxNodes * 64

type Budget struct {
	memoNodes                  map[*glua.LTable]*widgets.Node
	Styles                     map[string]core.Style
	ResolveStyles              bool
	Nodes, Values, Text, Slots int
}

func NewBudget() *Budget { return &Budget{} }

func (b *Budget) take(v glua.LValue) error {
	if b.Values >= MaxValues {
		return errors.New("expanded values exceed limit")
	}
	b.Values++
	if s, ok := v.(glua.LString); ok {
		return b.takeText(len(s))
	}
	return nil
}

func (b *Budget) takeText(bytes int) error {
	if bytes > core.MaxText-b.Text {
		return errors.New("text exceeds 1 MiB")
	}
	b.Text += bytes
	return nil
}

func LuaPlain(v glua.LValue, depth int) (any, error) {
	return LuaPlainBudget(v, depth, &Budget{})
}

func LuaPlainBudget(v glua.LValue, depth int, budget *Budget) (any, error) {
	return plainValue(v, depth, budget, core.MaxNodes, false)
}

func plainValue(v glua.LValue, depth int, budget *Budget, arrayLimit int, patch bool) (any, error) {
	if err := budget.take(v); err != nil {
		return nil, err
	}
	if depth > 32 {
		return nil, errors.New("value nesting exceeds 32")
	}
	switch x := v.(type) {
	case *glua.LNilType:
		return nil, nil
	case glua.LBool:
		return bool(x), nil
	case glua.LString:
		return string(x), nil
	case glua.LNumber:
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return nil, errors.New("nonfinite number")
		}
		return float64(x), nil
	case *glua.LTable:
		if x.Len() > arrayLimit {
			return nil, errors.New("table too large")
		}
		if x.Len() > 0 {
			count := 0
			var err error
			x.ForEach(func(k, _ glua.LValue) {
				if err == nil {
					err = budget.take(k)
				}
				count++
			})
			if err != nil {
				return nil, err
			}
			if count != x.Len() {
				return nil, errors.New("mixed or sparse table")
			}
			if x.Len() > MaxValues-budget.Values {
				return nil, errors.New("expanded values exceed limit")
			}
			a := make([]any, x.Len())
			for i := range a {
				v, e := LuaPlainBudget(x.RawGetInt(i+1), depth+1, budget)
				if e != nil {
					return nil, e
				}
				a[i] = v
			}
			return a, nil
		}
		m := map[string]any{}
		var err error
		x.ForEach(func(k, v glua.LValue) {
			if err != nil {
				return
			}
			s, ok := k.(glua.LString)
			if !ok {
				err = errors.New("string keys required")
				return
			}
			if len(m) >= core.MaxNodes {
				err = errors.New("table too large")
				return
			}
			if err = budget.take(k); err != nil {
				return
			}
			var value any
			switch {
			case patch && s == "items":
				value, err = plainValue(v, depth+1, budget, core.MaxVirtualItems, false)
			case patch && s == "document":
				value, err = readStyledDocument(v, budget)
			case patch && s == "border_glyphs":
				value, err = readBorderGlyphs(v, depth+1, budget)
			default:
				value, err = LuaPlainBudget(v, depth+1, budget)
			}
			if err == nil {
				m[string(s)] = value
			}
		})
		return m, err
	default:
		return nil, fmt.Errorf("unsupported value %s", v.Type())
	}
}

func ParseNode(t *glua.LTable, depth int) (*widgets.Node, error) {
	return ParseNodeBudget(t, depth, &Budget{})
}

func ParseNodeBudget(t *glua.LTable, depth int, budget *Budget) (*widgets.Node, error) {
	if depth > 64 {
		return nil, errors.New("tree depth exceeds 64")
	}
	if budget.Nodes >= core.MaxNodes {
		return nil, errors.New("tree exceeds 4096 nodes")
	}
	budget.Nodes++
	if err := budget.take(t); err != nil {
		return nil, err
	}
	if marker := budget.memoNodes[t]; marker != nil {
		if key, _ := t.Next(glua.LNil); key != glua.LNil {
			return nil, errors.New("configure the memo node inside its builder")
		}
		return marker, nil
	}
	kind, ok := t.RawGetString("type").(glua.LString)
	if !ok {
		return nil, fmt.Errorf("node id=%q: type must be string", t.RawGetString("id"))
	}
	if err := budget.take(kind); err != nil {
		return nil, err
	}
	if kind == core.SlotType {
		return parseSlot(t, budget)
	}
	n := &widgets.Node{Type: string(kind), Props: map[string]any{}}
	if id := t.RawGetString("id"); id != glua.LNil {
		s, ok := id.(glua.LString)
		if !ok {
			return nil, fmt.Errorf("node type=%q: id must be string", n.Type)
		}
		if err := budget.take(s); err != nil {
			return nil, err
		}
		n.ID = string(s)
	}
	var err error
	t.ForEach(func(k, v glua.LValue) {
		if err != nil {
			return
		}
		if err = budget.take(k); err != nil {
			return
		}
		key, ok := k.(glua.LString)
		if !ok {
			return
		}
		switch string(key) {
		case "type", "id", "children":
		case widgets.RenderItemKey:
			fn, ok := v.(*glua.LFunction)
			if n.Type != "virtual_list" || !ok {
				err = errors.New("render_item requires a virtual list function")
				return
			}
			n.InlineActions = map[string]any{widgets.RenderItemKey: fn}
		default:
			if slices.Contains(arrayPropKeys, string(key)) {
				if table, ok := v.(*glua.LTable); ok && table.Len() == 0 {
					empty := true
					table.ForEach(func(glua.LValue, glua.LValue) { empty = false })
					if empty {
						if err = budget.take(table); err == nil {
							n.Props[string(key)] = []any{}
						}
						return
					}
				}
			}
			switch {
			case key == "document":
				n.Props[string(key)], err = readStyledDocument(v, budget)
			case key == "border_glyphs":
				n.Props[string(key)], err = readBorderGlyphs(v, 0, budget)
			case n.Type == "virtual_list" && key == "items":
				n.Props[string(key)], err = plainValue(v, 0, budget, core.MaxVirtualItems, false)
			default:
				n.Props[string(key)], err = LuaPlainBudget(v, 0, budget)
			}
			if err != nil {
				err = fmt.Errorf("node id=%q type=%q property %q: %w", n.ID, n.Type, key, err)
			}
		}
	})
	if err != nil {
		return nil, err
	}
	if budget.ResolveStyles {
		if err := ResolveStyleName(n.Props, budget.Styles); err != nil {
			return nil, fmt.Errorf("node id=%q type=%q: %w", n.ID, n.Type, err)
		}
	}
	children := t
	if value := t.RawGetString("children"); value != glua.LNil {
		c, ok := value.(*glua.LTable)
		if !ok {
			return nil, fmt.Errorf("node id=%q type=%q property children: must be table", n.ID, n.Type)
		}
		if err = budget.take(c); err != nil {
			return nil, err
		}
		children = c
		c.ForEach(func(key, _ glua.LValue) {
			if err != nil {
				return
			}
			if err = budget.take(key); err != nil {
				return
			}
			i, ok := key.(glua.LNumber)
			if !ok || i < 1 || i > glua.LNumber(c.Len()) || math.Trunc(float64(i)) != float64(i) {
				err = fmt.Errorf("node id=%q type=%q property children: expected dense array, invalid key %s", n.ID, n.Type, key)
			}
		})
		if err != nil {
			return nil, err
		}
	}
	if children.Len() > core.MaxNodes {
		return nil, fmt.Errorf("node id=%q type=%q: too many children", n.ID, n.Type)
	}
	if children.Len() > core.MaxNodes-budget.Nodes {
		return nil, errors.New("tree exceeds 4096 nodes")
	}
	for i := 1; i <= children.Len(); i++ {
		c, ok := children.RawGetInt(i).(*glua.LTable)
		if !ok {
			return nil, fmt.Errorf("node id=%q type=%q children[%d]: child must be node table", n.ID, n.Type, i)
		}
		node, e := ParseNodeBudget(c, depth+1, budget)
		if e != nil {
			return nil, fmt.Errorf("node id=%q type=%q children[%d]: %w", n.ID, n.Type, i, e)
		}
		n.Children = append(n.Children, node)
	}
	widgets.CompleteSelect(n)
	return n, nil
}

func ToLua(L *glua.LState, v any, path string) (glua.LValue, error) {
	return toLuaDepth(L, v, path, 0)
}

func toLuaDepth(L *glua.LState, v any, path string, depth int) (glua.LValue, error) {
	if depth > 32 {
		return nil, fmt.Errorf("%s: value nesting exceeds 32", path)
	}
	switch x := v.(type) {
	case nil:
		return glua.LNil, nil
	case string:
		return glua.LString(x), nil
	case bool:
		return glua.LBool(x), nil
	case int:
		return toLuaDepth(L, int64(x), path, depth)
	case int64:
		if x < -(1<<53) || x > 1<<53 {
			return nil, fmt.Errorf("%s: integer exceeds exact Lua range", path)
		}
		return glua.LNumber(x), nil
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, fmt.Errorf("%s: nonfinite number", path)
		}
		return glua.LNumber(x), nil
	case map[string]any:
		t := L.NewTable()
		for k, val := range x {
			value, err := toLuaDepth(L, val, path+"."+k, depth+1)
			if err != nil {
				return nil, err
			}
			t.RawSetString(k, value)
		}
		return t, nil
	case []any:
		t := L.NewTable()
		for i, val := range x {
			value, err := toLuaDepth(L, val, fmt.Sprintf("%s[%d]", path, i+1), depth+1)
			if err != nil {
				return nil, err
			}
			t.RawSetInt(i+1, value)
		}
		return t, nil
	case []string:
		t := L.NewTable()
		for i, val := range x {
			t.RawSetInt(i+1, glua.LString(val))
		}
		return t, nil
	case []core.EditorSpan:
		return editorSpansToLua(L, x), nil
	default:
		return nil, fmt.Errorf("%s: unsupported Go type %T", path, v)
	}
}

func editorSpansToLua(L *glua.LState, spans []core.EditorSpan) *glua.LTable {
	list := L.NewTable()
	for i, span := range spans {
		entry := L.NewTable()
		entry.RawSetString("start", glua.LNumber(span.Start))
		entry.RawSetString("end", glua.LNumber(span.End))
		entry.RawSetString("fg", glua.LString(span.FG))
		entry.RawSetString("bg", glua.LString(span.BG))
		entry.RawSetString("bold", glua.LBool(span.Bold))
		entry.RawSetString("italic", glua.LBool(span.Italic))
		entry.RawSetString("atomic", glua.LBool(span.Atomic))
		entry.RawSetString("tag", glua.LString(span.Tag))
		list.RawSetInt(i+1, entry)
	}
	return list
}
