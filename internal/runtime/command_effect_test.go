package runtime

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func TestUnifiedCommandGuardAcrossAllOrigins(t *testing.T) {
	var seen []core.Command
	denySave := false
	root := widgets.Column(
		widgets.Button("Save", "save").SetID("btn"),
		widgets.Help(widgets.HelpBinding{Keys: []string{"F2"}, Description: "save", Action: "save"}).SetID("help"),
	).SetID("root").Key("x", "save")

	r, err := LoadNode(root, map[string]any{"count": 0}, map[string]GoActionFunc{
		"save": func(rt *Runtime, _ map[string]any) error {
			return rt.AddInt("count", 1)
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	r.SetCommandGuard(func(cmd core.Command) error {
		seen = append(seen, cmd)
		if denySave && cmd.ID == "save" {
			return errors.New("policy denied")
		}
		return nil
	})

	if err := r.SetFocus("btn"); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyRune, 'x', 0)); err != nil {
		t.Fatal(err)
	}
	if err := r.Key(tcell.NewEventKey(tcell.KeyF2, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if reply := r.AgentReply([]byte(`{"method":"message","action":"save"}`)); !strings.Contains(string(reply), `"ok":true`) {
		t.Fatalf("unexpected IPC reply: %s", reply)
	}
	if got := r.Int("count"); got != 4 {
		t.Fatalf("count = %d, want 4", got)
	}

	wantOrigins := []string{core.OriginWidget, core.OriginKeymap, core.OriginHelp, core.OriginIPC}
	if len(seen) != len(wantOrigins) {
		t.Fatalf("seen=%+v, want %d commands", seen, len(wantOrigins))
	}
	for i, want := range wantOrigins {
		if seen[i].Origin != want || seen[i].ID != "save" {
			t.Fatalf("cmd[%d] = %+v, want origin=%q id=save", i, seen[i], want)
		}
	}

	denySave = true
	revBefore := r.Revision
	if err := r.Key(tcell.NewEventKey(tcell.KeyEnter, 0, 0)); err == nil || !strings.Contains(err.Error(), "policy denied") {
		t.Fatalf("expected guard denial on button, got %v", err)
	}
	if reply := r.AgentReply([]byte(`{"method":"message","action":"save"}`)); !strings.Contains(string(reply), `"ok":false`) {
		t.Fatalf("expected IPC denial, got %s", reply)
	}
	if r.Int("count") != 4 || r.Revision != revBefore {
		t.Fatalf("denied command mutated runtime: count=%d rev=%d/%d", r.Int("count"), r.Revision, revBefore)
	}
}

func TestCommitBeforeEffectAndSequentialEffects(t *testing.T) {
	var started atomic.Int32
	root := widgets.Text("init").SetID("status")
	r, err := LoadNode(root, map[string]any{"done": ""}, map[string]GoActionFunc{
		"fail_commit": func(rt *Runtime, _ map[string]any) error {
			if err := rt.StageEffect(Effect{
				Action: "finish",
				Work: func(context.Context) (map[string]any, error) {
					started.Add(1)
					return nil, nil
				},
			}); err != nil {
				return err
			}
			_ = rt.Patch("missing_node", map[string]any{"text": "x"})
			return nil
		},
		"run_seq": func(rt *Runtime, _ map[string]any) error {
			return rt.StageEffect(Effect{
				Name:   "pipeline",
				Action: "finish",
				Sequence: []Effect{
					{
						Work: func(context.Context) (map[string]any, error) {
							started.Add(1)
							return map[string]any{"step": 1}, nil
						},
					},
					{
						Work: func(context.Context) (map[string]any, error) {
							started.Add(1)
							return map[string]any{"val": "ok"}, nil
						},
					},
				},
			})
		},
		"finish": func(rt *Runtime, payload map[string]any) error {
			return rt.Set("done", payload["val"])
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	if err := r.Action("fail_commit", nil); err == nil {
		t.Fatal("expected fail_commit error")
	}
	if started.Load() != 0 || r.tasks != nil {
		t.Fatalf("failed transaction started effect: count=%d tasks=%v", started.Load(), r.tasks)
	}

	if err := r.Action("run_seq", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case res := <-r.TaskResults():
		if err := r.HandleTask(res); err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for sequential effect")
	}
	if started.Load() != 2 || r.String("done") != "ok" {
		t.Fatalf("sequential effect state: started=%d done=%q", started.Load(), r.String("done"))
	}
}
