package engine

import (
	"errors"

	scriptlua "github.com/VintlGvard/LugoTUI/internal/script/lua"
	lua "github.com/yuin/gopher-lua"
)

func (r *Runtime) luaHost() scriptlua.Host {
	return scriptlua.Host{
		StagedCount: func() int { return len(r.Staged) },
		StagePatch: func(id string, props map[string]any) error {
			r.Staged = append(r.Staged, Operation{ID: id, Props: props})
			if len(r.Staged) > maxNodes {
				return errors.New("too many operations")
			}
			return nil
		},
		StageReplace: func(id string, tree *Node) error {
			r.Staged = append(r.Staged, Operation{ID: id, Tree: tree, Replace: true})
			if len(r.Staged) > maxNodes {
				return errors.New("too many operations")
			}
			return nil
		},
		SetFocus: func(id string) { r.stagedFocus = &id },
		Focused: func() string {
			if r.stagedFocus != nil {
				return *r.stagedFocus
			}
			return r.Focus
		},
		FocusDirection: func(dir string) string {
			nr := r.navRuntime()
			nr.ReconcileFocus()
			curr := nr.Nodes[nr.Focus]
			if r.stagedFocus != nil {
				curr = nr.Nodes[*r.stagedFocus]
			}
			if curr == nil {
				return ""
			}
			target := nr.findDirectionNode(curr, dir)
			if target != nil {
				r.stagedFocus = &target.ID
				return target.ID
			}
			return ""
		},
		FocusNext: func() string {
			nr := r.navRuntime()
			target := nr.nextFocusable(false)
			if target != "" {
				r.stagedFocus = &target
			}
			return target
		},
		FocusPrev: func() string {
			nr := r.navRuntime()
			target := nr.nextFocusable(true)
			if target != "" {
				r.stagedFocus = &target
			}
			return target
		},
		Dispatch: func(action string, payload any, replace bool) error {
			if replace {
				for i := len(r.Events) - 1; i >= 0; i-- {
					if r.Events[i].Action == action {
						r.Events[i].Payload = payload
						return nil
					}
				}
			}
			if len(r.Events) >= maxHostEvents {
				return errors.New("host event queue full")
			}
			r.Events = append(r.Events, HostEvent{Action: action, Payload: payload})
			return nil
		},
		GetData: func(key string) any { return r.Data[key] },
		SetData: func(key string, val any) {
			if val == nil {
				delete(r.Data, key)
			} else {
				r.Data[key] = val
			}
		},
		ClipboardGet: func() (string, error) { return r.ClipboardAdapter().Read() },
		ClipboardSet: func(text string) error { return r.ClipboardAdapter().Write(text) },
		EnterAltScreen: func() {
			r.AltScreen = true
			r.Inline = false
			if len(r.Events) < maxHostEvents {
				r.Events = append(r.Events, HostEvent{Action: "__alt_screen", Payload: true})
			}
		},
		ExitAltScreen: func() {
			r.AltScreen = false
			r.Inline = true
			if len(r.Events) < maxHostEvents {
				r.Events = append(r.Events, HostEvent{Action: "__alt_screen", Payload: false})
			}
		},
	}
}

func loadRuntime(source, chunkName string, old *Runtime) (*Runtime, error) {
	if chunkName == "" {
		if old != nil && old.ChunkName != "" {
			chunkName = old.ChunkName
		} else {
			chunkName = "<string>"
		}
	}
	r := &Runtime{Nodes: map[string]*Node{}, State: map[string]*WidgetState{}, Data: map[string]any{}, ChunkName: chunkName, AltScreen: true}
	if old != nil {
		r.Data = cloneData(old.Data)
		r.Revision = old.Revision + 1
		r.Theme = old.Theme
		r.Clipboard = old.Clipboard
		r.StateObservers = old.StateObservers
		r.Inline = old.Inline
		r.InlineHeight = old.InlineHeight
		r.AltScreen = old.AltScreen
		r.GoActions = cloneGoActions(old.GoActions)
		for k := range old.inlineActionKeys {
			delete(r.GoActions, k)
		}
		r.AllowHostActions = old.AllowHostActions
		r.ViewFunc = old.ViewFunc
	}
	loaded, err := scriptlua.LoadScript(source, chunkName, r.luaHost())
	if err != nil {
		return nil, err
	}
	r.L = loaded.L
	success := false
	defer func() {
		if !success && r.L != nil {
			r.L.Close()
		}
	}()
	r.Root = loaded.Root
	r.Nodes, err = validateTree(r.Root)
	if err != nil {
		return nil, err
	}
	r.actions = loaded.Actions
	r.keymap = loaded.Keymap
	if err = r.validateActions(); err != nil {
		return nil, err
	}
	if old != nil {
		r.modalID = old.modalID
		r.PreviousFocus = old.PreviousFocus
		r.spatialNav = old.spatialNav
	}
	if loaded.SpatialNav != nil {
		r.spatialNav = *loaded.SpatialNav
	}
	if len(r.Staged) > 0 || r.stagedFocus != nil {
		return nil, errors.New("UI mutation during initialization forbidden")
	}
	if old != nil {
		r.Events = append([]HostEvent(nil), old.Events...)
	} else {
		r.Events = nil
	}
	r.restore(old)
	if err = ValidateModel(r.Data); err != nil {
		return nil, err
	}
	success = true
	return r, nil
}

const maxLuaValues = scriptlua.MaxValues

type luaBudget = scriptlua.Budget

func luaPlain(v lua.LValue, depth int) (any, error) {
	return scriptlua.LuaPlain(v, depth)
}

func luaPlainBudget(v lua.LValue, depth int, budget *luaBudget) (any, error) {
	return scriptlua.LuaPlainBudget(v, depth, budget)
}

func parseNode(t *lua.LTable, depth int) (*Node, error) {
	return scriptlua.ParseNode(t, depth)
}

func parseNodeBudget(t *lua.LTable, depth int, budget *luaBudget) (*Node, error) {
	return scriptlua.ParseNodeBudget(t, depth, budget)
}

func toLua(L *lua.LState, v any, path string) (lua.LValue, error) {
	return scriptlua.ToLua(L, v, path)
}
