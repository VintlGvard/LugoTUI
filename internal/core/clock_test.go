package core

import (
	"sync"
	"testing"
	"time"
)

func TestVirtualClockTimersTickersStopResetAndFIFO(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	clk := NewVirtualClock(start)

	var order []string
	clk.AfterFunc(50*time.Millisecond, func() {
		order = append(order, "a")
	})
	clk.AfterFunc(50*time.Millisecond, func() {
		order = append(order, "b")
	})
	canceled := clk.AfterFunc(25*time.Millisecond, func() {
		order = append(order, "canceled")
	})
	if !canceled.Stop() || canceled.Stop() {
		t.Fatalf("unexpected Stop return values")
	}

	chTimer := clk.NewTimer(30 * time.Millisecond)
	chTimer.Reset(60 * time.Millisecond)

	tick := clk.NewTicker(40 * time.Millisecond)

	clk.Advance(45 * time.Millisecond)
	select {
	case fired := <-tick.C():
		if !fired.Equal(start.Add(40 * time.Millisecond)) {
			t.Fatalf("ticker fired at %v, want +40ms", fired)
		}
	default:
		t.Fatal("expected ticker tick at 40ms")
	}
	select {
	case <-chTimer.C():
		t.Fatal("reset timer should not fire at 45ms")
	default:
	}

	clk.Advance(20 * time.Millisecond)
	if len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Fatalf("expected FIFO tie order [a b], got %v", order)
	}
	select {
	case fired := <-chTimer.C():
		if !fired.Equal(start.Add(60 * time.Millisecond)) {
			t.Fatalf("timer fired at %v, want +60ms", fired)
		}
	default:
		t.Fatal("expected reset timer to fire at 60ms")
	}

	tick.Stop()
	if clk.PendingCount() != 0 {
		t.Fatalf("expected PendingCount=0 after stop/fire, got %d", clk.PendingCount())
	}
}

func TestVirtualClockAdvanceTriggersChainedTimersAndRaceSafety(t *testing.T) {
	clk := NewVirtualClock(time.Time{})
	var mu sync.Mutex
	var steps []time.Duration
	epoch := clk.Now()

	clk.AfterFunc(10*time.Millisecond, func() {
		mu.Lock()
		steps = append(steps, clk.Now().Sub(epoch))
		mu.Unlock()
		clk.AfterFunc(15*time.Millisecond, func() {
			mu.Lock()
			steps = append(steps, clk.Now().Sub(epoch))
			mu.Unlock()
		})
	})

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = clk.Now()
			_ = clk.PendingCount()
			_, _ = clk.NextOneShotDeadline()
		}()
	}
	clk.Advance(30 * time.Millisecond)
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	if len(steps) != 2 || steps[0] != 10*time.Millisecond || steps[1] != 25*time.Millisecond {
		t.Fatalf("unexpected chained callback times: %v", steps)
	}
}
