package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestFailedLuaActionRestoresDispatchTable(t *testing.T) {
	r, err := Load(`
		local actions = {}
		actions.read = function() ui.set("value", "original") end
		actions.fail = function()
			actions.read = function() ui.set("value", "mutated") end
			error("rollback")
		end
		return { view = ui.text { text = "test" }, actions = actions }
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Action("fail", nil); err == nil {
		t.Fatal("expected Lua error")
	}
	if err := r.Action("read", nil); err != nil {
		t.Fatal(err)
	}
	if got := r.String("value"); got != "original" {
		t.Fatalf("dispatch table after rollback: %q", got)
	}
}

func TestFailedLuaActionRestoresFunctionEnvironment(t *testing.T) {
	r, err := Load(`
		local read = function() ui.set("value", "original") end
		return { view = ui.text { text = "test" }, actions = {
			read = read,
			fail = function()
				setfenv(read, { ui = { set = function() end } })
				error("rollback")
			end
		} }
	`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Action("fail", nil); err == nil {
		t.Fatal("expected Lua error")
	}
	if err := r.Action("read", nil); err != nil {
		t.Fatal(err)
	}
	if got := r.String("value"); got != "original" {
		t.Fatalf("function environment after rollback: %q", got)
	}
}

func TestNestedEffectSequenceRunsAllLeaves(t *testing.T) {
	r, err := LoadNode(widgets.Text("test"), nil, map[string]GoActionFunc{
		"finish": func(*Runtime, map[string]any) error { return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var order []int
	leaf := func(n int) Effect {
		return Effect{Work: func(context.Context) (map[string]any, error) {
			order = append(order, n)
			return map[string]any{"last": n}, nil
		}}
	}
	if err := r.StageEffect(Effect{
		Action:   "finish",
		Sequence: []Effect{leaf(1), {Sequence: []Effect{leaf(2), leaf(3)}}},
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-r.TaskResults():
		if result.Err != nil || !reflect.DeepEqual(order, []int{1, 2, 3}) || result.Payload["last"] != 3 {
			t.Fatalf("result=%+v order=%v", result, order)
		}
	case <-time.After(time.Second):
		t.Fatal("effect didn't complete")
	}
}

func TestStageEffectDetachesSequenceBeforeCommit(t *testing.T) {
	expected := errors.New("original work")
	r, err := LoadNode(widgets.Text("test"), nil, map[string]GoActionFunc{
		"run": func(r *Runtime, _ map[string]any) error {
			sequence := []Effect{{Work: func(context.Context) (map[string]any, error) { return nil, expected }}}
			if err := r.StageEffect(Effect{Action: "finish", Sequence: sequence}); err != nil {
				return err
			}
			sequence[0].Work = func(context.Context) (map[string]any, error) { return nil, nil }
			return nil
		},
		"finish": func(*Runtime, map[string]any) error { return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Action("run", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case result := <-r.TaskResults():
		if !errors.Is(result.Err, expected) {
			t.Fatalf("staged work changed before commit: %v", result.Err)
		}
	case <-time.After(time.Second):
		t.Fatal("effect didn't complete")
	}
}

func TestLuaClipboardWritesOnlyAfterCommit(t *testing.T) {
	r, err := Load(`return {view=ui.text{text="test"}, actions={
		fail=function() ui.clipboard_set("bad"); error("rollback") end,
		ok=function() ui.clipboard_set("new"); ui.set("value", ui.clipboard_get()) end
	}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	clipboard := terminal.NewOSC52Clipboard(nil)
	if err := clipboard.Write("old"); err != nil {
		t.Fatal(err)
	}
	r.Clipboard = clipboard
	if err := r.Action("fail", nil); err == nil {
		t.Fatal("expected Lua error")
	}
	if got, err := clipboard.Read(); err != nil || got != "old" {
		t.Errorf("failed action wrote clipboard: %q, %v", got, err)
	}
	next, err := r.Reload(`ui.clipboard_set("bad reload"); return {view=false}`)
	if next != nil || err == nil {
		t.Fatalf("invalid reload: runtime=%v, err=%v", next, err)
	}
	if got, err := clipboard.Read(); err != nil || got != "old" {
		t.Errorf("failed reload wrote clipboard: %q, %v", got, err)
	}
	if err := r.Action("ok", nil); err != nil {
		t.Fatal(err)
	}
	if got, err := clipboard.Read(); err != nil || got != "new" || r.String("value") != got {
		t.Fatalf("committed clipboard=%q model=%q error=%v", got, r.String("value"), err)
	}
}

func TestReloadInitializationDoesNotChangeTerminalMode(t *testing.T) {
	rt, err := Load(`return {view=ui.text{text="previous"}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	next, err := rt.Reload(`ui.exit_alt_screen(); return {view=ui.text{text="candidate"}, actions={leave=function() ui.exit_alt_screen() end}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if next.AltScreen != rt.AltScreen || next.Inline != rt.Inline || len(next.Events) != 0 {
		t.Fatal("initializer changed the committed terminal mode")
	}
	if err := next.Action("leave", nil); err != nil || next.AltScreen || !next.Inline || len(next.Events) != 1 {
		t.Fatalf("committed action could not change terminal mode: %v", err)
	}
}

func TestLuaModuleCacheRollsBackUncapturedTablesAndUpvalues(t *testing.T) {
	rt, err := LoadWithModules(`require('counter')
		return {view=ui.text{}, actions={
			fail=function() require('counter').bump(); error('rollback') end,
			read=function()
				local state=require('counter')
				ui.set('field',state.value)
				ui.set('count',state.count())
			end
		}}`, "", nil, nil, false, nil, func(_ context.Context, path string, _ int) (string, error) {
		if path != "counter.lua" {
			return "", fmt.Errorf("unexpected module %q", path)
		}
		return `local n=0
			local m={value=0}
			m.bump=function() n=n+1; m.value=m.value+1 end
			m.count=function() return n end
			return m`, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Action("fail", nil); err == nil {
		t.Fatal("expected Lua error")
	}
	if err := rt.Action("read", nil); err != nil || rt.Data["field"] != float64(0) || rt.Data["count"] != float64(0) {
		t.Fatalf("failed action changed cached Lua state: %v (%v)", rt.Data, err)
	}
	rt.Close()
	if rt.L != nil || rt.Root != nil || rt.actions != nil || rt.Nodes != nil {
		t.Fatal("closed runtime retains generation-owned Lua references")
	}
}

type rejectingClipboard struct {
	err    error
	writes []string
}

func (c *rejectingClipboard) Read() (string, error) { return "before", nil }

func (c *rejectingClipboard) Write(text string) error {
	c.writes = append(c.writes, text)
	return c.err
}

func TestLuaClipboardPostCommitFailurePreservesModel(t *testing.T) {
	r, err := Load(`return {view=ui.text{text="test"}, actions={
		update=function()
			ui.clipboard_set("first")
			ui.clipboard_set("last")
			ui.set("readback", ui.clipboard_get())
		end
	}}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	clipboard := &rejectingClipboard{err: errors.New("clipboard unavailable")}
	r.Clipboard = clipboard
	revision := r.Revision
	if err := r.Action("update", nil); !errors.Is(err, clipboard.err) {
		t.Fatalf("clipboard error = %v", err)
	}
	if r.Revision != revision+1 || r.String("readback") != "last" || !reflect.DeepEqual(clipboard.writes, []string{"last"}) {
		t.Fatalf("revision=%d readback=%q writes=%v", r.Revision, r.String("readback"), clipboard.writes)
	}
	if _, err := r.Reload(`ui.clipboard_set("init"); return {view=ui.text{text="valid"}}`); err == nil {
		t.Fatal("clipboard writes must fail during candidate initialization")
	}
	if len(clipboard.writes) != 1 {
		t.Fatalf("reload wrote to the clipboard: %v", clipboard.writes)
	}
}

func TestEditorChangeCommandOrigin(t *testing.T) {
	r, err := LoadNode(widgets.Input("name").SetID("editor").OnChange("change"), nil, map[string]GoActionFunc{
		"change": func(*Runtime, map[string]any) error { return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var got core.Command
	r.SetCommandGuard(func(cmd core.Command) error {
		got = cmd
		return nil
	})
	if err := r.Paste("edited"); err != nil {
		t.Fatal(err)
	}
	if got.Origin != core.OriginWidget || got.NodeID != "editor" {
		t.Fatalf("editor change command: %+v", got)
	}
}

func TestRejectedIPCApplyPreservesClearedFocus(t *testing.T) {
	r, err := LoadNode(widgets.Input("").SetID("editor"), nil, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.SetFocus(""); err != nil {
		t.Fatal(err)
	}
	r.AgentReply([]byte(`{"method":"apply","packet":{"revision":99,"operations":[]}}`))
	if r.Focus != "" {
		t.Fatalf("failed apply changed focus: %q", r.Focus)
	}
}

func TestNestedApplyCannotDiscardStagedPatch(t *testing.T) {
	r, err := LoadNode(widgets.Text("initial").SetID("status"), nil, map[string]GoActionFunc{
		"run": func(r *Runtime, _ map[string]any) error {
			if err := r.Patch("status", map[string]any{"text": "committed"}); err != nil {
				return err
			}
			if err := r.ApplyJSON([]byte(`{"revision":0,"operations":[]}`)); err == nil {
				t.Error("nested apply accepted")
			}
			return nil
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Action("run", nil); err != nil {
		t.Fatal(err)
	}
	if got := widgets.Str(r.Nodes["status"], "text", ""); got != "committed" {
		t.Fatalf("nested apply discarded staged patch: %q", got)
	}
}

func TestNestedAgentRequestCannotDrainUncommittedEvents(t *testing.T) {
	r, err := LoadNode(widgets.Text("initial"), nil, map[string]GoActionFunc{
		"run": func(r *Runtime, _ map[string]any) error {
			r.Emit("staged", "value")
			var reply struct {
				OK bool `json:"ok"`
			}
			if err := json.Unmarshal(r.AgentReply([]byte(`{"method":"events"}`)), &reply); err != nil {
				return err
			}
			if reply.OK {
				t.Error("nested events request returned uncommitted data")
			}
			return nil
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Action("run", nil); err != nil {
		t.Fatal(err)
	}
	if events := r.DrainEvents(); len(events) != 1 || events[0].Action != "staged" {
		t.Fatalf("unexpected committed events: %+v", events)
	}
}
