package lua

import (
	"math"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	glua "github.com/yuin/gopher-lua"
)

func TestLuaPlainAndBudgetLimits(t *testing.T) {
	L := glua.NewState()
	defer L.Close()

	tbl := L.NewTable()
	tbl.RawSetString("title", glua.LString("LugoTUI"))
	tbl.RawSetString("count", glua.LNumber(42))
	tbl.RawSetString("ok", glua.LBool(true))
	arr := L.NewTable()
	arr.Append(glua.LString("a"))
	arr.Append(glua.LString("b"))
	tbl.RawSetString("items", arr)

	plain, err := LuaPlain(tbl, 0)
	if err != nil {
		t.Fatalf("LuaPlain valid table: %v", err)
	}
	m, ok := plain.(map[string]any)
	if !ok || m["title"] != "LugoTUI" || m["count"] != float64(42) || m["ok"] != true {
		t.Fatalf("unexpected decoded map: %#v", plain)
	}

	if _, err := LuaPlain(glua.LNumber(math.NaN()), 0); err == nil {
		t.Fatal("expected error for NaN")
	}
	if _, err := LuaPlain(glua.LNumber(math.Inf(1)), 0); err == nil {
		t.Fatal("expected error for +Inf")
	}

	mixed := L.NewTable()
	mixed.Append(glua.LString("one"))
	mixed.RawSetString("extra", glua.LString("two"))
	if _, err := LuaPlain(mixed, 0); err == nil {
		t.Fatal("expected error for mixed array/map table")
	}

	numKeyed := L.NewTable()
	numKeyed.RawSet(glua.LNumber(7), glua.LString("seven"))
	if _, err := LuaPlain(numKeyed, 0); err == nil {
		t.Fatal("expected error for non-string key")
	}

	deep := glua.LValue(glua.LString("leaf"))
	for range 34 {
		wrap := L.NewTable()
		wrap.RawSetString("next", deep)
		deep = wrap
	}
	if _, err := LuaPlain(deep, 0); err == nil {
		t.Fatal("expected depth limit error")
	}

	oversized := glua.LString(strings.Repeat("x", core.MaxText+1))
	if _, err := LuaPlain(oversized, 0); err == nil {
		t.Fatal("expected 1 MiB text budget error")
	}
}

func TestParseNodeAndSnapshotRestore(t *testing.T) {
	L := glua.NewState()
	defer L.Close()

	if err := L.DoString(`
		state = { count = 1, nested = { tag = "v1" } }
		local secret = "init"
		actions = {
			bump = function()
				secret = "mutated"
				state.count = 99
				state.nested.tag = "broken"
			end,
			read_secret = function()
				return secret
			end
		}
		tree = {
			type = "box",
			id = "root",
			props = { padding = 1 },
			children = {
				{ type = "text", id = "lbl", props = { text = "ok" } }
			}
		}
	`); err != nil {
		t.Fatal(err)
	}

	treeTbl, ok := L.GetGlobal("tree").(*glua.LTable)
	if !ok {
		t.Fatal("missing tree table")
	}
	node, err := ParseNode(treeTbl, 0)
	if err != nil {
		t.Fatalf("ParseNode: %v", err)
	}
	if node.ID != "root" || len(node.Children) != 1 || node.Children[0].ID != "lbl" {
		t.Fatalf("unexpected parsed node tree: %+v", node)
	}

	actionsTbl := L.GetGlobal("actions").(*glua.LTable)
	snap, err := Snapshot(L, actionsTbl)
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}

	if err := L.CallByParam(glua.P{Fn: actionsTbl.RawGetString("bump"), NRet: 0, Protect: true}); err != nil {
		t.Fatal(err)
	}
	L.SetGlobal("transient", glua.LString("temp"))

	Restore(L, snap)

	if err := L.CallByParam(glua.P{Fn: actionsTbl.RawGetString("read_secret"), NRet: 1, Protect: true}); err != nil {
		t.Fatal(err)
	}
	if got := L.Get(-1).String(); got != "init" {
		t.Fatalf("expected restored upvalue \"init\", got %q", got)
	}
	L.Pop(1)
	if L.GetGlobal("transient") != glua.LNil {
		t.Fatal("expected transient global cleared on Restore")
	}
	restoredState := L.GetGlobal("state").(*glua.LTable)
	if restoredState.RawGetString("count") != glua.LNumber(1) {
		t.Fatalf("expected state.count=1 after Restore, got %v", restoredState.RawGetString("count"))
	}
	restoredNested := restoredState.RawGetString("nested").(*glua.LTable)
	if restoredNested.RawGetString("tag") != glua.LString("v1") {
		t.Fatalf("expected nested.tag=v1 after Restore, got %v", restoredNested.RawGetString("tag"))
	}
}

func FuzzLuaPlainConversion(f *testing.F) {
	f.Add("hello", 1.5, true)
	f.Add("", 0.0, false)
	f.Add("nested\nline", -42.25, true)

	f.Fuzz(func(t *testing.T, s string, num float64, flag bool) {
		L := glua.NewState()
		defer L.Close()

		tbl := L.NewTable()
		tbl.RawSetString("s", glua.LString(s))
		tbl.RawSetString("n", glua.LNumber(num))
		tbl.RawSetString("b", glua.LBool(flag))

		plain, err := LuaPlain(tbl, 0)
		if math.IsNaN(num) || math.IsInf(num, 0) || len(s) > core.MaxText {
			if err == nil {
				t.Fatalf("expected rejection for sLen=%d num=%v", len(s), num)
			}
			return
		}
		if err != nil {
			t.Fatalf("unexpected LuaPlain error: %v", err)
		}
		m := plain.(map[string]any)
		if m["s"] != s || m["b"] != flag {
			t.Fatalf("roundtrip mismatch: got %#v", m)
		}
	})
}
