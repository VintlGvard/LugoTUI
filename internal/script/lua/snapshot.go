package lua

import (
	"errors"

	glua "github.com/yuin/gopher-lua"
)

const maxSnapshotEntries = 262144

type StateSnapshot struct {
	globals  map[glua.LValue]glua.LValue
	upvalues map[*glua.Upvalue]glua.LValue
}

func Snapshot(L *glua.LState, actions *glua.LTable) (StateSnapshot, error) {
	if L == nil || L.G == nil || L.G.Global == nil {
		return StateSnapshot{}, nil
	}
	cloned := make(map[*glua.LTable]*glua.LTable)
	var pending []*glua.LTable
	entries := 0
	snap := StateSnapshot{
		globals:  make(map[glua.LValue]glua.LValue),
		upvalues: make(map[*glua.Upvalue]glua.LValue),
	}
	var cloneErr error
	cloneVal := func(v glua.LValue) glua.LValue {
		if cloneErr != nil {
			return v
		}
		t, ok := v.(*glua.LTable)
		if !ok || t == nil || t == L.G.Global {
			return v
		}
		if existing, ok := cloned[t]; ok {
			return existing
		}
		entries++
		if entries > maxSnapshotEntries {
			cloneErr = errors.New("lua state exceeds snapshot limit")
			return v
		}
		copyTbl := L.NewTable()
		cloned[t] = copyTbl
		pending = append(pending, t)
		return copyTbl
	}
	drainPending := func() error {
		for len(pending) > 0 {
			if cloneErr != nil {
				return cloneErr
			}
			src := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			dst := cloned[src]
			if src.Metatable != nil && src.Metatable != glua.LNil {
				dst.Metatable = cloneVal(src.Metatable)
				if cloneErr != nil {
					return cloneErr
				}
			}
			src.ForEach(func(k, val glua.LValue) {
				if cloneErr != nil {
					return
				}
				entries++
				if entries > maxSnapshotEntries {
					cloneErr = errors.New("lua state exceeds snapshot limit")
					return
				}
				ck := cloneVal(k)
				cv := cloneVal(val)
				if cloneErr != nil {
					return
				}
				dst.RawSet(ck, cv)
			})
		}
		return cloneErr
	}
	L.G.Global.ForEach(func(k, v glua.LValue) {
		if cloneErr != nil {
			return
		}
		ck := cloneVal(k)
		cv := cloneVal(v)
		if cloneErr == nil {
			snap.globals[ck] = cv
		}
	})
	if err := drainPending(); err != nil {
		return StateSnapshot{}, err
	}
	visitedTables := make(map[*glua.LTable]struct{})
	visitedFuncs := make(map[*glua.LFunction]struct{})
	var queue []glua.LValue
	enqueue := func(v glua.LValue) {
		if v != nil && v != glua.LNil {
			queue = append(queue, v)
		}
	}
	if actions != nil {
		enqueue(actions)
	}
	enqueue(L.G.Global)
	for len(queue) > 0 {
		v := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		switch x := v.(type) {
		case *glua.LFunction:
			if x == nil || x.IsG {
				continue
			}
			if _, ok := visitedFuncs[x]; ok {
				continue
			}
			visitedFuncs[x] = struct{}{}
			for _, uv := range x.Upvalues {
				if uv == nil {
					continue
				}
				if _, ok := snap.upvalues[uv]; ok {
					continue
				}
				val := uv.Value()
				snap.upvalues[uv] = cloneVal(val)
				if err := drainPending(); err != nil {
					return StateSnapshot{}, err
				}
				enqueue(val)
			}
		case *glua.LTable:
			if x == nil {
				continue
			}
			if _, ok := visitedTables[x]; ok {
				continue
			}
			visitedTables[x] = struct{}{}
			if x.Metatable != nil && x.Metatable != glua.LNil {
				enqueue(x.Metatable)
			}
			x.ForEach(func(k, val glua.LValue) {
				enqueue(k)
				enqueue(val)
			})
		}
	}
	return snap, nil
}

func Restore(L *glua.LState, snap StateSnapshot) {
	if L == nil || L.G == nil || L.G.Global == nil {
		return
	}
	if snap.globals != nil {
		var toDelete []glua.LValue
		L.G.Global.ForEach(func(k, _ glua.LValue) {
			if _, ok := snap.globals[k]; !ok {
				toDelete = append(toDelete, k)
			}
		})
		for _, k := range toDelete {
			L.G.Global.RawSet(k, glua.LNil)
		}
		for k, v := range snap.globals {
			L.G.Global.RawSet(k, v)
		}
	}
	for uv, val := range snap.upvalues {
		uv.SetValue(val)
	}
}
