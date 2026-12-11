package lua

import (
	"fmt"
	"slices"

	"github.com/VintlGvard/LugoTUI/internal/core"
	glua "github.com/yuin/gopher-lua"
)

type Watchers struct {
	Functions *glua.LTable
	Keys      []string
}

func loadWatchers(L *glua.LState, value glua.LValue) (Watchers, error) {
	if value == glua.LNil {
		return Watchers{}, nil
	}
	table, ok := value.(*glua.LTable)
	if !ok {
		return Watchers{}, fmt.Errorf("watch must be a table of model keys and functions")
	}
	var keys []string
	for k, v := table.Next(glua.LNil); k != glua.LNil; k, v = table.Next(k) {
		key, ok := k.(glua.LString)
		if !ok || key == "" || len(key) > core.MaxIDBytes || v.Type() != glua.LTFunction {
			return Watchers{}, fmt.Errorf("watch requires non-empty string keys of at most 128 bytes and functions")
		}
		if len(keys) >= core.MaxModelKeys {
			return Watchers{}, fmt.Errorf("too many watched model keys")
		}
		keys = append(keys, string(key))
	}
	if len(keys) == 0 {
		return Watchers{}, nil
	}
	slices.Sort(keys)
	functions := L.NewTable()
	for _, key := range keys {
		functions.RawSetString(key, table.RawGetString(key))
	}
	return Watchers{Functions: functions, Keys: keys}, nil
}

func (w Watchers) Call(L *glua.LState, key string, oldValue, newValue any) error {
	before, err := ToLua(L, oldValue, "watch.old")
	if err != nil {
		return err
	}
	after, err := ToLua(L, newValue, "watch.new")
	if err != nil {
		return err
	}
	return wrapError(L.CallByParam(glua.P{Fn: w.Functions.RawGetString(key), Protect: true}, before, after))
}
