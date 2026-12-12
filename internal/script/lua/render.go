package lua

import (
	"errors"
	"fmt"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	glua "github.com/yuin/gopher-lua"
)

type Render struct {
	fn     *glua.LFunction
	bridge *renderBridge
}

type renderBridge struct {
	active *renderConversion
}

type MemoBuilder func(string, func() *widgets.Node) (*widgets.Node, error)

type renderConversion struct {
	memo   MemoBuilder
	slots  func(*widgets.Node) error
	budget Budget
}

func (r *Render) SnapshotRoot() glua.LValue { return r.fn }

func (r *Render) Call(L *glua.LState, data map[string]any, styles map[string]core.Style, memo MemoBuilder, slots func(*widgets.Node) error) (*widgets.Node, error) {
	return r.CallWithBudget(L, ActionBudget, data, styles, memo, slots)
}

func (r *Render) CallWithBudget(L *glua.LState, timeout time.Duration, data map[string]any, styles map[string]core.Style, memo MemoBuilder, slots func(*widgets.Node) error) (*widgets.Node, error) {
	snapshot, err := ToLua(L, data, "state")
	if err != nil {
		return nil, err
	}
	conversion := renderConversion{memo: memo, slots: slots, budget: Budget{Styles: styles, ResolveStyles: true}}
	var root *widgets.Node
	err = WithinBudget(L, timeout, func() error {
		r.bridge.active = &conversion
		defer func() { r.bridge.active = nil }()
		if err := L.CallByParam(glua.P{Fn: r.fn, NRet: 1, Protect: true}, snapshot); err != nil {
			return wrapError(err)
		}
		value := L.Get(-1)
		L.Pop(1)
		root, err = conversion.parse(value)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}
	return root, nil
}

func (r *renderConversion) parse(value glua.LValue) (*widgets.Node, error) {
	table, ok := value.(*glua.LTable)
	if !ok {
		return nil, errors.New("expected a node table")
	}
	slots := r.budget.Slots
	node, err := ParseNodeBudget(table, 0, &r.budget)
	if err == nil && r.budget.Slots != slots {
		err = r.slots(node)
	}
	return node, err
}

func (r *renderConversion) pushMemo(L *glua.LState, key string, build *glua.LFunction) int {
	var buildErr error
	marker, err := r.memo(key, func() *widgets.Node {
		if buildErr = L.CallByParam(glua.P{Fn: build, NRet: 1, Protect: true}); buildErr != nil {
			return nil
		}
		value := L.Get(-1)
		L.Pop(1)
		var node *widgets.Node
		node, buildErr = r.parse(value)
		return node
	})
	if buildErr != nil {
		err = buildErr
	}
	if err != nil {
		L.RaiseError("ui.memo %q: %s", key, err)
	}
	if r.budget.memoNodes == nil {
		r.budget.memoNodes = make(map[*glua.LTable]*widgets.Node)
	}
	table := L.NewTable()
	r.budget.memoNodes[table] = marker
	L.Push(table)
	return 1
}
