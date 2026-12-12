package lua

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	glua "github.com/yuin/gopher-lua"
)

type LoadedScript struct {
	L          *glua.LState
	Root       *widgets.Node
	Actions    *glua.LTable
	Keymap     map[string]string
	SpatialNav *bool
	HasSlots   bool
	Theme      core.Theme
	Styles     map[string]core.Style
	Watch      Watchers
	Render     *Render
}

var strippedGlobals = []string{
	"dofile", "loadfile", "load", "loadstring", "collectgarbage", "print", "module",
}

func wrapError(err error) error {
	if err == nil {
		return nil
	}
	var luaErr *glua.ApiError
	if errors.As(err, &luaErr) {
		return protocol.Wrap(protocol.CodeLuaError, err)
	}
	return err
}

func LoadScript(source, chunkName string, host Host, readModule ModuleReader) (*LoadedScript, error) {
	if len(source) > core.MaxText {
		return nil, errors.New("script exceeds 1 MiB")
	}
	L := glua.NewState(glua.Options{
		SkipOpenLibs:        true,
		CallStackSize:       128,
		RegistrySize:        1024,
		RegistryMaxSize:     8192,
		MinimizeStackMemory: true,
	})
	success := false
	defer func() {
		if !success {
			L.Close()
		}
	}()
	for _, open := range []glua.LGFunction{glua.OpenBase, glua.OpenTable, glua.OpenString, glua.OpenMath} {
		open(L)
	}
	for _, name := range strippedGlobals {
		L.SetGlobal(name, glua.LNil)
	}
	bridge := &renderBridge{}
	registerBindings(L, host, bridge)
	modules := registerRequire(L, readModule, len(source))

	ctx, cancel := context.WithTimeout(context.Background(), LoadBudget)
	defer cancel()
	L.SetContext(ctx)
	fn, err := L.Load(strings.NewReader(source), chunkName)
	if err != nil {
		return nil, wrapError(err)
	}
	if err = L.CallByParam(glua.P{Fn: fn, NRet: 1, Protect: true}); err != nil {
		return nil, wrapError(err)
	}
	spec, ok := L.Get(-1).(*glua.LTable)
	if !ok {
		return nil, errors.New("script must return table")
	}
	L.Pop(1)
	if version := spec.RawGetString("api_version"); version != glua.LNil && version != glua.LNumber(1) {
		return nil, errors.New("unsupported api_version")
	}
	view := spec.RawGetString("view")
	var render *Render
	if raw := spec.RawGetString("render"); raw != glua.LNil {
		fn, ok := raw.(*glua.LFunction)
		if !ok || view != glua.LNil {
			return nil, errors.New("render must be a function and cannot be combined with view")
		}
		render = &Render{fn: fn, bridge: bridge}
	}
	if f, ok := view.(*glua.LFunction); ok {
		if err = L.CallByParam(glua.P{Fn: f, NRet: 1, Protect: true}); err != nil {
			return nil, wrapError(err)
		}
		view = L.Get(-1)
		L.Pop(1)
	}
	if modules != nil {
		if modules.err != nil {
			return nil, protocol.Wrap(protocol.CodeLuaError, modules.err)
		}
		modules.read, modules.stack = nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, protocol.Wrap(protocol.CodeLuaError, err)
	}
	theme, styles, err := loadAppearance(spec)
	if err != nil {
		return nil, err
	}
	watch, err := loadWatchers(L, spec.RawGetString("watch"))
	if err != nil {
		return nil, err
	}
	budget := Budget{Styles: styles, ResolveStyles: true}
	var root *widgets.Node
	if render == nil {
		t, ok := view.(*glua.LTable)
		if !ok {
			return nil, errors.New("view must be table or function returning table")
		}
		root, err = ParseNodeBudget(t, 0, &budget)
		if err != nil {
			return nil, err
		}
	}
	actions, _ := spec.RawGetString("actions").(*glua.LTable)
	keymap := map[string]string{}
	if keys, ok := spec.RawGetString("keymap").(*glua.LTable); ok {
		var keyErr error
		keys.ForEach(func(k, v glua.LValue) {
			ks, kok := k.(glua.LString)
			vs, vok := v.(glua.LString)
			if !kok || !vok {
				keyErr = errors.New("keymap requires string keys and actions")
				return
			}
			keymap[string(ks)] = string(vs)
		})
		if keyErr != nil {
			return nil, keyErr
		}
	}
	var spatialNav *bool
	if sn := spec.RawGetString("spatial_nav"); sn.Type() == glua.LTBool {
		v := bool(sn.(glua.LBool))
		spatialNav = &v
	}
	L.RemoveContext()
	success = true
	return &LoadedScript{
		L:          L,
		Root:       root,
		Actions:    actions,
		Keymap:     keymap,
		SpatialNav: spatialNav,
		HasSlots:   budget.Slots != 0,
		Theme:      theme,
		Styles:     styles,
		Watch:      watch,
		Render:     render,
	}, nil
}

func HasAction(actions *glua.LTable, name string) bool {
	return actions != nil && actions.RawGetString(name).Type() == glua.LTFunction
}

func CallAction(L *glua.LState, actions *glua.LTable, name string, event map[string]any) error {
	f := actions.RawGetString(name).(*glua.LFunction)
	payload, err := ToLua(L, event, "payload")
	if err != nil {
		return err
	}
	return WithinActionBudget(L, func() error {
		return wrapError(L.CallByParam(glua.P{Fn: f, Protect: true}, payload))
	})
}

const (
	LoadBudget   = 250 * time.Millisecond
	ActionBudget = 50 * time.Millisecond
)

func WithinBudget(L *glua.LState, timeout time.Duration, run func() error) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	L.SetContext(ctx)
	defer L.RemoveContext()
	if err := run(); err != nil {
		return err
	}
	return protocol.Wrap(protocol.CodeLuaError, ctx.Err())
}

func WithinActionBudget(L *glua.LState, run func() error) error {
	return WithinBudget(L, ActionBudget, run)
}
