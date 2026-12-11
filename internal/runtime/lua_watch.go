package runtime

import (
	"fmt"

	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	"github.com/VintlGvard/LugoTUI/internal/state"
)

func (r *Runtime) luaWatchChanges(previous map[string]any) []stateChange {
	var changes []stateChange
	for _, key := range r.luaWatch.Keys {
		before, after := previous[key], r.Data[key]
		if !state.EqualValue(before, after) {
			changes = append(changes, stateChange{key: key, oldVal: before, newVal: after})
		}
	}
	return changes
}

func (r *Runtime) runLuaWatch(changes []stateChange) error {
	if len(changes) == 0 {
		return nil
	}
	r.inWatch = true
	defer func() { r.inWatch = false }()
	err := r.transact(func() error {
		return scriptlua.WithinActionBudget(r.L, func() error {
			for _, change := range changes {
				if err := r.luaWatch.Call(r.L, change.key, change.oldVal, change.newVal); err != nil {
					return fmt.Errorf("%q: %w", change.key, err)
				}
			}
			return nil
		})
	}, nil)
	if err != nil {
		return fmt.Errorf("action committed; watch: %w", err)
	}
	return nil
}
