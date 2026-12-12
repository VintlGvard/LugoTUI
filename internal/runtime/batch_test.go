package runtime

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestBatchSingleCommitObserversAndNoIntermediateValues(t *testing.T) {
	viewCalls := 0
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		viewCalls++
		return widgets.Column(
			widgets.Input("").SetID("first").Bind("a"),
			widgets.Input("").SetID("second").Bind("b"),
			widgets.Text(rt.String("c")).SetID("lbl"),
		).SetID("root")
	}, map[string]any{"a": "init", "b": 0, "c": "start"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	type obsRec struct {
		key    string
		oldVal any
		newVal any
		rev    uint64
		inAct  bool
	}
	var observed []obsRec
	r.StateObservers = append(r.StateObservers, func(key string, oldVal, newVal any) {
		observed = append(observed, obsRec{
			key:    key,
			oldVal: oldVal,
			newVal: newVal,
			rev:    r.Revision,
			inAct:  r.inAction,
		})
	})

	viewCalls = 0
	revBefore := r.Revision
	err = r.Batch(func() error {
		if err := r.Set("a", "temp"); err != nil {
			return err
		}
		if err := r.Set("a", "final"); err != nil {
			return err
		}
		if err := r.Set("b", 1); err != nil {
			return err
		}
		if err := r.Set("b", 0); err != nil {
			return err
		}
		if err := r.Set("c", "done"); err != nil {
			return err
		}
		return r.SetFocus("second")
	})
	if err != nil {
		t.Fatalf("Batch failed: %v", err)
	}

	if viewCalls != 1 {
		t.Fatalf("ViewFunc called %d times, want 1", viewCalls)
	}
	if r.Revision != revBefore+1 {
		t.Fatalf("Revision = %d, want %d", r.Revision, revBefore+1)
	}
	if r.Focus != "second" {
		t.Fatalf("Focus = %q, want second", r.Focus)
	}
	if r.String("a") != "final" || r.Int("b") != 0 || r.String("c") != "done" {
		t.Fatalf("unexpected model after Batch: %+v", r.Data)
	}
	if len(observed) != 2 {
		t.Fatalf("expected 2 observer notifications (a, c; not transient b), got %+v", observed)
	}
	seenKeys := map[string]obsRec{}
	for _, rec := range observed {
		if rec.inAct {
			t.Fatalf("observer ran inside uncommitted transaction: %+v", rec)
		}
		if rec.rev != revBefore+1 {
			t.Fatalf("observer saw rev=%d, want committed %d", rec.rev, revBefore+1)
		}
		seenKeys[rec.key] = rec
	}
	if rec, ok := seenKeys["a"]; !ok || rec.oldVal != "init" || rec.newVal != "final" {
		t.Fatalf("unexpected observer for a: %+v", rec)
	}
	if rec, ok := seenKeys["c"]; !ok || rec.oldVal != "start" || rec.newVal != "done" {
		t.Fatalf("unexpected observer for c: %+v", rec)
	}
}

func TestBatchRollbackOnErrorAndPanic(t *testing.T) {
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Column(
			widgets.Input("").SetID("inp").Bind("name"),
			widgets.Text(rt.String("name")).SetID("lbl"),
		).SetID("root")
	}, map[string]any{"name": "alice"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	observerCalls := 0
	r.StateObservers = append(r.StateObservers, func(string, any, any) {
		observerCalls++
	})
	r.SetTitleState("Base")
	revBefore := r.Revision

	err = r.Batch(func() error {
		if err := r.Set("name", "bob"); err != nil {
			return err
		}
		r.SetTitle("Mutated")
		return errors.New("abort batch")
	})
	if err == nil || !strings.Contains(err.Error(), "abort batch") {
		t.Fatalf("expected abort batch error, got %v", err)
	}
	if r.String("name") != "alice" || r.State["inp"].Value != "alice" || r.Title() != "Base" || r.Revision != revBefore || observerCalls != 0 {
		t.Fatalf("error rollback leaked: name=%q state=%q title=%q rev=%d obs=%d",
			r.String("name"), r.State["inp"].Value, r.Title(), r.Revision, observerCalls)
	}

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = r.Batch(func() error {
			_ = r.Set("name", "charlie")
			r.SetTitle("Panicked")
			panic("batch boom")
		})
	}()
	if recovered != "batch boom" {
		t.Fatalf("expected panic to propagate, got %v", recovered)
	}
	if r.String("name") != "alice" || r.State["inp"].Value != "alice" || r.Title() != "Base" || r.Revision != revBefore || observerCalls != 0 || r.inAction {
		t.Fatalf("panic rollback leaked: name=%q state=%q title=%q rev=%d obs=%d inAction=%v",
			r.String("name"), r.State["inp"].Value, r.Title(), r.Revision, observerCalls, r.inAction)
	}
}

func TestRecoveredNestedBatchPanicAbortsOuterCommit(t *testing.T) {
	r, err := LoadNode(widgets.Input("name").SetID("edit"), map[string]any{"name": "initial"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	rev := r.Revision
	err = r.Batch(func() error {
		defer func() {
			if recover() != "inner" {
				t.Fatal("nested panic did not propagate")
			}
		}()
		return r.Batch(func() error {
			if err := r.Set("name", "partial"); err != nil {
				t.Fatal(err)
			}
			panic("inner")
		})
	})
	if err == nil || r.Revision != rev || r.String("name") != "initial" || r.State["edit"].Value != "initial" {
		t.Fatalf("recovered nested panic committed partial state: rev=%d name=%q err=%v", r.Revision, r.String("name"), err)
	}
	if err := r.Batch(func() error { return r.Set("name", "retry") }); err != nil || r.String("name") != "retry" {
		t.Fatalf("retry failed: %v", err)
	}
}

func TestBatchFlatteningNestedActionsAndObserverDepth(t *testing.T) {
	viewCalls := 0
	var nestedActionErr error
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		viewCalls++
		return widgets.Text(rt.String("v", "0")).SetID("lbl")
	}, map[string]any{"v": "0", "n": 0}, map[string]GoActionFunc{
		"noop": func(*Runtime, map[string]any) error { return nil },
		"act_with_batch": func(rt *Runtime, _ map[string]any) error {
			if err := rt.Set("v", "outer"); err != nil {
				return err
			}
			return rt.Batch(func() error {
				if err := rt.Set("v", "inner"); err != nil {
					return err
				}
				return rt.Set("n", 7)
			})
		},
		"act_with_ignored_failed_batch": func(rt *Runtime, _ map[string]any) error {
			_ = rt.Set("v", "dirty")
			_ = rt.Batch(func() error {
				_ = rt.Set("n", 99)
				return errors.New("inner batch error")
			})
			return nil
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	viewCalls = 0
	revBefore := r.Revision
	if err := r.Action("act_with_batch", nil); err != nil {
		t.Fatalf("act_with_batch failed: %v", err)
	}
	if viewCalls != 1 || r.Revision != revBefore+1 || r.String("v") != "inner" || r.Int("n") != 7 {
		t.Fatalf("nested Batch in Action did not flatten cleanly: views=%d rev=%d/%d v=%q n=%d",
			viewCalls, r.Revision, revBefore+1, r.String("v"), r.Int("n"))
	}

	revBefore = r.Revision
	if err := r.Action("act_with_ignored_failed_batch", nil); err == nil || !strings.Contains(err.Error(), "inner batch error") {
		t.Fatalf("expected ignored inner batch error to roll back outer action, got %v", err)
	}
	if r.Revision != revBefore || r.String("v") != "inner" || r.Int("n") != 7 {
		t.Fatalf("ignored inner batch failure leaked state: rev=%d/%d v=%q n=%d", r.Revision, revBefore, r.String("v"), r.Int("n"))
	}

	err = r.Batch(func() error {
		nestedActionErr = r.Action("noop", nil)
		return nestedActionErr
	})
	if err == nil || !strings.Contains(err.Error(), "nested action is not allowed") {
		t.Fatalf("expected nested action error inside Batch, got %v", err)
	}

	var depthErr error
	reentryCount := 0
	r.StateObservers = append(r.StateObservers, func(key string, _, newVal any) {
		if key != "depth" {
			return
		}
		reentryCount++
		if err := r.Batch(func() error {
			return r.Set("depth", r.Int("depth")+1)
		}); err != nil && depthErr == nil {
			depthErr = err
		}
	})
	if err := r.Batch(func() error { return r.Set("depth", 1) }); err != nil {
		t.Fatalf("initial observer reentry batch failed: %v", err)
	}
	if !errors.Is(depthErr, ErrObserverReentry) {
		t.Fatalf("expected ErrObserverReentry at depth limit, got %v (count=%d)", depthErr, reentryCount)
	}
	if reentryCount != maxObserverReentryDepth+1 {
		t.Fatalf("reentryCount = %d, want %d", reentryCount, maxObserverReentryDepth+1)
	}
}

func TestBatchStageEffectOrderAndRollback(t *testing.T) {
	var started atomic.Int32
	var order []string
	r, err := LoadViewFunc(func(rt *Runtime) *widgets.Node {
		return widgets.Text(rt.String("step", "0")).SetID("lbl")
	}, map[string]any{"step": "0"}, map[string]GoActionFunc{
		"done": func(*Runtime, map[string]any) error { return nil },
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	r.StateObservers = append(r.StateObservers, func(key string, _, _ any) {
		if key == "step" {
			order = append(order, "observer")
			if started.Load() != 0 {
				t.Errorf("effect started before observer ran")
			}
		}
	})

	err = r.Batch(func() error {
		if err := r.Set("step", "fail"); err != nil {
			return err
		}
		if err := r.StageEffect(Effect{
			Action: "done",
			Work: func(context.Context) (map[string]any, error) {
				started.Add(1)
				return nil, nil
			},
		}); err != nil {
			return err
		}
		return errors.New("fail batch")
	})
	if err == nil {
		t.Fatal("expected failed batch")
	}
	if started.Load() != 0 {
		t.Fatalf("effect started on failed Batch: %d", started.Load())
	}

	doneCh := make(chan struct{}, 1)
	err = r.Batch(func() error {
		if err := r.Set("step", "ok"); err != nil {
			return err
		}
		return r.StageEffect(Effect{
			Action: "done",
			Work: func(context.Context) (map[string]any, error) {
				started.Add(1)
				doneCh <- struct{}{}
				return map[string]any{"ok": true}, nil
			},
		})
	})
	if err != nil {
		t.Fatalf("successful Batch failed: %v", err)
	}
	<-doneCh
	if started.Load() != 1 {
		t.Fatalf("effect started %d times, want 1", started.Load())
	}
	if len(order) != 1 || order[0] != "observer" {
		t.Fatalf("unexpected observer order: %v", order)
	}
}
