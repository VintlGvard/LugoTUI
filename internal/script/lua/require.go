package lua

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	glua "github.com/yuin/gopher-lua"
)

const (
	moduleCacheKey = "lugotui.module-cache"
	maxModules     = 64
	maxModuleDepth = 16
)

type ModuleReader func(ctx context.Context, path string, remainingBytes int) (string, error)

type moduleLoader struct {
	read      ModuleReader
	cache     *glua.LTable
	stack     []string
	remaining int
	count     int
	err       error
}

func modulePath(name string) (string, bool) {
	if len(name) == 0 || len(name) > 128 {
		return "", false
	}
	hasPart := false
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', c == '_', c == '-':
			hasPart = true
		case c == '.' && hasPart:
			hasPart = false
		default:
			return "", false
		}
	}
	if !hasPart {
		return "", false
	}
	return strings.ReplaceAll(name, ".", "/") + ".lua", true
}

func registerRequire(L *glua.LState, read ModuleReader, sourceBytes int) *moduleLoader {
	ui := L.GetGlobal("ui")
	var loader *moduleLoader
	if read != nil {
		loader = &moduleLoader{read: read, cache: L.NewTable(), remaining: core.MaxText - sourceBytes}
		L.G.Registry.RawSetString(moduleCacheKey, loader.cache)
	}
	L.SetGlobal("require", L.NewFunction(func(L *glua.LState) int {
		name := L.CheckString(1)
		if name == "ui" {
			L.Push(ui)
			return 1
		}
		if loader == nil {
			L.RaiseError("only embedded ui module available")
			return 0
		}
		value, err := loader.require(L, name)
		if err != nil {
			if loader.read != nil && loader.err == nil {
				loader.err = err
			}
			L.RaiseError("%s", err)
			return 0
		}
		L.Push(value)
		return 1
	}))
	return loader
}

func (m *moduleLoader) require(L *glua.LState, name string) (glua.LValue, error) {
	if len(name) == 0 || len(name) > 128 {
		return nil, errors.New("invalid Lua module name")
	}
	if value := m.cache.RawGetString(name); value != glua.LNil {
		return value, nil
	}
	if m.read == nil {
		return nil, errors.New("new modules may only be required during initialization")
	}
	if m.err != nil {
		return nil, m.err
	}
	path, ok := modulePath(name)
	if !ok {
		return nil, errors.New("invalid Lua module name")
	}
	if slices.Contains(m.stack, name) {
		return nil, fmt.Errorf("cyclic Lua require: %s -> %s", strings.Join(m.stack, " -> "), name)
	}
	if len(m.stack) >= maxModuleDepth {
		return nil, fmt.Errorf("Lua require depth exceeds %d", maxModuleDepth)
	}
	if m.count >= maxModules {
		return nil, fmt.Errorf("Lua module count exceeds %d", maxModules)
	}
	m.count++
	m.stack = append(m.stack, name)
	defer func() { m.stack = m.stack[:len(m.stack)-1] }()
	ctx := L.Context()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	source, err := m.read(ctx, path, m.remaining)
	if err != nil {
		return nil, fmt.Errorf("require %q: %w", name, err)
	}
	if len(source) > m.remaining {
		return nil, errors.New("combined Lua source exceeds 1 MiB")
	}
	m.remaining -= len(source)
	fn, err := L.Load(strings.NewReader(source), path)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := L.CallByParam(glua.P{Fn: fn, NRet: 1, Protect: true}, glua.LString(name)); err != nil {
		return nil, err
	}
	value := L.Get(-1)
	L.Pop(1)
	if value == glua.LNil {
		value = glua.LTrue
	}
	m.cache.RawSetString(name, value)
	return value, nil
}
