package lua

import (
	"errors"
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	glua "github.com/yuin/gopher-lua"
)

func luaSlot(L *glua.LState) int {
	name, ok := L.Get(1).(glua.LString)
	if !ok {
		L.RaiseError("ui.slot: name must be a string")
	}
	if _, err := core.SlotID(string(name)); err != nil {
		L.RaiseError("ui.slot: %s", err)
	}
	t := L.NewTable()
	if L.Get(2) != glua.LNil {
		L.CheckTable(2).ForEach(func(k, v glua.LValue) {
			key, ok := k.(glua.LString)
			if !ok || !core.IsSlotLayoutProp(string(key)) {
				L.RaiseError("ui.slot: expected a layout property, got %q", k)
			}
			t.RawSetString(string(key), v)
		})
	}
	t.RawSetString("type", glua.LString(core.SlotType))
	t.RawSetString("name", name)
	L.Push(t)
	return 1
}

func parseSlot(t *glua.LTable, budget *Budget) (*widgets.Node, error) {
	name, ok := t.RawGetString("name").(glua.LString)
	if !ok {
		return nil, errors.New("slot name must be a string")
	}
	id, err := core.SlotID(string(name))
	if err != nil {
		return nil, err
	}
	if err := budget.take(name); err != nil {
		return nil, err
	}
	n := &widgets.Node{Type: core.SlotType, ID: id, Props: make(map[string]any)}
	t.ForEach(func(k, v glua.LValue) {
		if err != nil {
			return
		}
		key, ok := k.(glua.LString)
		if !ok {
			err = errors.New("slot does not accept children or numeric properties")
			return
		}
		if err = budget.take(key); err != nil {
			return
		}
		switch string(key) {
		case "name", "type":
			return
		default:
			if !core.IsSlotLayoutProp(string(key)) {
				err = fmt.Errorf("slot does not accept property %q", key)
				return
			}
		}
		n.Props[string(key)], err = LuaPlainBudget(v, 0, budget)
	})
	if err != nil {
		return nil, fmt.Errorf("slot %q: %w", name, err)
	}
	budget.Slots++
	return n, nil
}
