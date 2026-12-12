package lua

import (
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/text"
	glua "github.com/yuin/gopher-lua"
)

const maxSnapshotEntries = 262144

type tableEntry struct {
	key, value glua.LValue
}

type tableSnapshot struct {
	table     *glua.LTable
	metatable glua.LValue
	start     int
	end       int
}

type StateSnapshot struct {
	env       *glua.LTable
	tables    []tableSnapshot
	entries   []tableEntry
	functions map[*glua.LFunction]*glua.LTable
	upvalues  map[*glua.Upvalue]glua.LValue
	streams   map[*text.MarkdownStream]func()
}

func Snapshot(L *glua.LState, actions *glua.LTable, extra ...glua.LValue) (StateSnapshot, error) {
	if L == nil || L.G == nil || L.G.Global == nil {
		return StateSnapshot{}, nil
	}
	snap := StateSnapshot{
		env:       L.Env,
		tables:    make([]tableSnapshot, 0, 64),
		entries:   make([]tableEntry, 0, 256),
		functions: make(map[*glua.LFunction]*glua.LTable, 16),
		upvalues:  make(map[*glua.Upvalue]glua.LValue, 16),
	}
	seenTables := make(map[*glua.LTable]bool, 64)
	pending := make([]glua.LValue, 0, 64)
	count := 0
	visit := func(v glua.LValue) {
		switch val := v.(type) {
		case *glua.LTable:
			if val == nil || seenTables[val] {
				return
			}
			seenTables[val] = true
		case *glua.LFunction:
			if val == nil || val.IsG {
				return
			}
			if _, seen := snap.functions[val]; seen {
				return
			}
			snap.functions[val] = val.Env
		case *glua.LUserData:
			if stream, ok := val.Value.(*text.MarkdownStream); ok {
				if snap.streams == nil {
					snap.streams = make(map[*text.MarkdownStream]func())
				}
				if snap.streams[stream] == nil {
					snap.streams[stream] = text.CaptureMarkdownStream(stream)
					count++
				}
			}
			return
		default:
			return
		}
		count++
		pending = append(pending, v)
	}
	visit(L.G.Global)
	visit(L.Env)
	visit(actions)
	visit(L.G.Registry.RawGetString(moduleCacheKey))
	for _, value := range extra {
		visit(value)
	}
	for len(pending) > 0 && count <= maxSnapshotEntries {
		last := len(pending) - 1
		value := pending[last]
		pending[last] = nil
		pending = pending[:last]
		switch v := value.(type) {
		case *glua.LTable:
			visit(v.Metatable)
			start := len(snap.entries)
			for key, val := v.Next(glua.LNil); key != glua.LNil; key, val = v.Next(key) {
				count++
				if count > maxSnapshotEntries {
					break
				}
				snap.entries = append(snap.entries, tableEntry{key: key, value: val})
				visit(key)
				visit(val)
			}
			snap.tables = append(snap.tables, tableSnapshot{table: v, metatable: v.Metatable, start: start, end: len(snap.entries)})
		case *glua.LFunction:
			visit(v.Env)
			for _, upvalue := range v.Upvalues {
				if upvalue == nil {
					continue
				}
				if _, seen := snap.upvalues[upvalue]; seen {
					continue
				}
				count++
				if count > maxSnapshotEntries {
					break
				}
				val := upvalue.Value()
				snap.upvalues[upvalue] = val
				visit(val)
			}
		}
	}
	if count > maxSnapshotEntries {
		return StateSnapshot{}, errors.New("lua state exceeds snapshot limit")
	}
	return snap, nil
}

func Restore(L *glua.LState, snap StateSnapshot) {
	if L == nil || len(snap.tables) == 0 {
		return
	}
	for _, saved := range snap.tables {
		*saved.table = glua.LTable{Metatable: saved.metatable}
		for _, entry := range snap.entries[saved.start:saved.end] {
			saved.table.RawSet(entry.key, entry.value)
		}
	}
	for fn, env := range snap.functions {
		fn.Env = env
	}
	for upvalue, value := range snap.upvalues {
		upvalue.SetValue(value)
	}
	for _, restore := range snap.streams {
		restore()
	}
	L.Env = snap.env
}
