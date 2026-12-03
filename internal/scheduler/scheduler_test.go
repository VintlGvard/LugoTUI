package scheduler

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/protocol"
)

func TestCompletionReleasesRunningSlotWhenResultsQueueIsFull(t *testing.T) {
	m := NewManager()
	defer m.Close()
	for range MaxConcurrentTasks {
		m.results <- TaskResult{}
	}
	returning := make(chan struct{})
	if _, err := m.Start("done", func(context.Context) (map[string]any, error) {
		close(returning)
		return nil, nil
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-returning:
	case <-time.After(time.Second):
		t.Fatal("worker did not return")
	}
	deadline := time.Now().Add(time.Second)
	for m.running.Load() != 0 && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if count := m.running.Load(); count != 0 {
		t.Fatalf("%d callbacks counted as running while result publication is blocked", count)
	}
	if count := m.ActiveCount(); count != 1 {
		t.Fatalf("pending tasks = %d, want 1", count)
	}
}

func TestManagerTaskPanicLimitAndDebounce(t *testing.T) {
	m := NewManager()
	defer m.Close()

	id, err := m.Start("done", func(context.Context) (map[string]any, error) {
		panic("boom")
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case res := <-m.Results():
		if res.ID != id || res.Err == nil || !strings.Contains(res.Err.Error(), "task panic: boom") {
			t.Fatalf("unexpected result: %+v", res)
		}
		if !m.Take(res) {
			t.Fatal("expected Take to claim active result")
		}
		if m.Take(res) {
			t.Fatal("expected duplicate Take to return false")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for panic result")
	}

	if _, err := m.StartDebounced("d", 10*time.Millisecond, "done", func(context.Context) (map[string]any, error) {
		return map[string]any{"n": 1}, nil
	}); err != nil {
		t.Fatal(err)
	}
	m.CancelNamed("d")
	if m.ActiveCount() != 0 {
		t.Fatalf("expected 0 active tasks after CancelNamed, got %d", m.ActiveCount())
	}

	for i := 0; i < MaxConcurrentTasks; i++ {
		if _, err := m.Start("hold", func(ctx context.Context) (map[string]any, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.Start("extra", func(context.Context) (map[string]any, error) {
		return nil, nil
	}); protocol.ErrorCode(err) != protocol.CodeTaskLimitExceeded {
		t.Fatalf("expected %s, got %v", protocol.CodeTaskLimitExceeded, err)
	}
}
