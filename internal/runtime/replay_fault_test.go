package runtime

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type traceStep struct {
	kind   string
	target string
	value  any
}

type redactedTraceEntry struct {
	Kind         string
	Op           string
	Revision     uint64
	ModelRev     uint64
	StructureRev uint64
	Generation   uint64
	Focus        string
	OK           bool
}

const maxTraceEntries = 64

func runTraceSession(t *testing.T, source string, steps []traceStep) (string, []byte, []redactedTraceEntry, state.Clocks) {
	t.Helper()
	r, err := Load(source)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { r.Close() }()

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(30, 6)

	var trace []redactedTraceEntry
	record := func(kind, op string, ok bool) {
		if len(trace) >= maxTraceEntries {
			trace = trace[1:]
		}
		cl := r.Clocks()
		trace = append(trace, redactedTraceEntry{
			Kind:         kind,
			Op:           op,
			Revision:     cl.Revision,
			ModelRev:     cl.ModelRev,
			StructureRev: cl.StructureRev,
			Generation:   cl.Generation,
			Focus:        r.Focus,
			OK:           ok,
		})
	}

	for _, st := range steps {
		switch st.kind {
		case "set":
			err = r.Set(st.target, st.value)
			record("set", st.target, err == nil)
		case "key":
			err = r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
			record("key", "enter", err == nil)
		case "action":
			err = r.Action(st.target, nil)
			record("action", st.target, err == nil)
		case "reload":
			next, rErr := r.Reload(st.target)
			if rErr == nil {
				r.Close()
				r = next
			}
			record("reload", "source", rErr == nil)
		}
	}
	r.Draw(sim, "")
	snap, err := r.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	var cells bytes.Buffer
	for y := 0; y < 6; y++ {
		for x := 0; x < 30; x++ {
			ch, _, _, _ := sim.GetContent(x, y)
			if ch == 0 {
				ch = ' '
			}
			cells.WriteRune(ch)
		}
		cells.WriteByte('\n')
	}
	return cells.String(), snap, trace, r.Clocks()
}

func TestDeterministicReplayClocksAndTraceRedaction(t *testing.T) {
	src := `
local ui = require('ui')
return {
  view = ui.column {
    id = 'root',
    ui.text { id = 'lbl', text = 'v0' },
    ui.button { id = 'btn', text = 'Bump', on_click = 'bump' },
  },
  actions = {
    bump = function()
      local n = (ui.get('count') or 0) + 1
      ui.set('count', n)
      ui.patch('lbl', { text = 'v' .. tostring(n) })
    end,
    bad = function()
      ui.set('secret_token', 'SHOULD_ROLLBACK')
      error('boom')
    end,
  }
}`
	reloadSrc := `
local ui = require('ui')
return {
  view = ui.column {
    id = 'root',
    ui.text { id = 'lbl', text = 'reloaded' },
    ui.button { id = 'btn', text = 'Bump', on_click = 'bump' },
  },
  actions = {
    bump = function()
      local n = (ui.get('count') or 0) + 1
      ui.set('count', n)
      ui.patch('lbl', { text = 'v' .. tostring(n) })
    end,
  }
}`
	steps := []traceStep{
		{kind: "set", target: "secret_token", value: "top_secret_value"},
		{kind: "key"},
		{kind: "action", target: "bad"},
		{kind: "reload", target: reloadSrc},
		{kind: "key"},
	}

	c1, s1, t1, cl1 := runTraceSession(t, src, steps)
	c2, s2, t2, cl2 := runTraceSession(t, src, steps)

	if c1 != c2 || string(s1) != string(s2) || cl1 != cl2 || len(t1) != len(t2) {
		t.Fatalf("non-deterministic replay:\ncl1=%+v cl2=%+v\ns1=%s\ns2=%s", cl1, cl2, s1, s2)
	}
	for i := range t1 {
		if t1[i] != t2[i] {
			t.Fatalf("trace[%d] diverged: %+v vs %+v", i, t1[i], t2[i])
		}
		if strings.Contains(fmt.Sprintf("%+v", t1[i]), "top_secret_value") {
			t.Fatalf("redacted trace leaked raw model secret: %+v", t1[i])
		}
	}
	if cl1.Generation != 1 || cl1.StructureRev == 0 || cl1.ModelRev == 0 || !cl1.LayoutValid {
		t.Fatalf("unexpected separated clocks after replay: %+v", cl1)
	}
}

func TestFaultInjectionReloadCommitTaskAndClose(t *testing.T) {
	r, err := Load(`
local ui = require('ui')
local state_tbl = { n = 1 }
return {
  view = ui.column {
    id = 'root',
    ui.text { id = 'lbl', text = 'ok' },
    ui.button { id = 'btn', text = 'Go', on_click = 'inc' },
  },
  actions = {
    inc = function()
      state_tbl.n = state_tbl.n + 1
      ui.set('n', state_tbl.n)
    end,
    fail_late = function()
      state_tbl.n = 999
      ui.set('n', 999)
      error('injected failure')
    end,
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if _, err := r.Reload(`local broken = (`); err == nil {
		t.Fatal("expected broken reload syntax error")
	}
	if _, err := r.Reload(`return { view = { type = 'unknown_widget' } }`); err == nil {
		t.Fatal("expected invalid widget reload error")
	}
	if err := r.Action("fail_late", nil); err == nil {
		t.Fatal("expected fail_late action error")
	}
	if err := r.Action("inc", nil); err != nil {
		t.Fatalf("last-good runtime broken after faults: %v", err)
	}
	if got := r.Int("n"); got != 2 {
		t.Fatalf("upvalue/model corrupted after rollback: n=%d, want 2", got)
	}

	r.RegisterAction("bg", func(rt *Runtime, payload map[string]any) error {
		return rt.Set("bg", payload["v"])
	})
	id, err := r.StartTask("bg", func(ctx context.Context) (map[string]any, error) {
		<-ctx.Done()
		return map[string]any{"v": "stale"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	r.CancelTask(id)
	if err := r.HandleTask(TaskResult{ID: id, Action: "bg", Payload: map[string]any{"v": "stale"}}); err != nil {
		t.Fatal(err)
	}
	if r.String("bg") != "" || r.tasks.ActiveCount() != 0 {
		t.Fatalf("cancelled task leaked state/count: bg=%q active=%d", r.String("bg"), r.tasks.ActiveCount())
	}

	if _, err := LoadNode(&widgets.Node{Type: "unknown_widget"}, nil, nil, false); err == nil {
		t.Fatal("expected unknown widget validation failure")
	}
	if err := r.Patch("missing", map[string]any{"text": "x"}); err == nil {
		t.Fatal("expected Patch failure")
	}
	if got := widgets.Str(r.Nodes["lbl"], "text", ""); got != "ok" {
		t.Fatalf("failed Commit mutated tree: %q", got)
	}

	r.Close()
	if err := r.Set("after_close", 1); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("expected closed error after Close(), got %v", err)
	}
}
