package lua

import (
	"context"
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	glua "github.com/yuin/gopher-lua"
)

func CallItemTemplate(ctx context.Context, L *glua.LState, fn *glua.LFunction, index, width int, item any, styles map[string]core.Style) (*widgets.Node, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if L == nil {
		return nil, errors.New("virtual list template requires a Lua runtime")
	}
	value, err := ToLua(L, item, "item")
	if err != nil {
		return nil, err
	}
	snapshot, err := Snapshot(L, nil, fn)
	if err != nil {
		return nil, err
	}
	defer Restore(L, snapshot)
	L.SetContext(ctx)
	defer L.RemoveContext()
	if err := L.CallByParam(glua.P{Fn: fn, NRet: 1, Protect: true}, glua.LNumber(index), glua.LNumber(width), value); err != nil {
		return nil, wrapError(err)
	}
	table, ok := L.Get(-1).(*glua.LTable)
	L.Pop(1)
	if !ok {
		return nil, errors.New("virtual list template must return a node table")
	}
	return ParseNodeBudget(table, 0, &Budget{Styles: styles, ResolveStyles: true})
}
