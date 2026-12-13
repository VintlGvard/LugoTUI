package tui

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestRequestRenderCoalescedFloodDuringPaintAndIdleWake(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(40, 6)

	var draws atomic.Int32
	drawnCh := make(chan int32, 32)
	var p *Program
	p = NewProgram(
		WithView(Text("idle-wake-test").SetID("lbl")),
		WithScreen(sim),
		WithFPS(120),
		WithRendererFunc(func(screen tcell.Screen, rt *Runtime, diagnostic string) {
			n := draws.Add(1)
			rt.Draw(screen, diagnostic)
			if n == 1 {
				_ = p.RequestRender()
			}
			select {
			case drawnCh <- n:
			default:
			}
		}),
	)

	errCh := make(chan error, 1)
	go func() { errCh <- p.Run() }()
	defer func() {
		p.Quit()
		<-errCh
	}()

	waitDrawAtLeast := func(want int32) {
		t.Helper()
		timeout := time.NewTimer(2 * time.Second)
		defer timeout.Stop()
		for draws.Load() < want {
			select {
			case <-drawnCh:
			case <-timeout.C:
				t.Fatalf("timed out waiting for draw #%d (got %d)", want, draws.Load())
			}
		}
	}

	waitDrawAtLeast(2)

	beforeFlood := draws.Load()
	for i := 0; i < 40; i++ {
		if err := p.PostSet("k", i); err != nil {
			break
		}
	}

	var wg sync.WaitGroup
	var errCount atomic.Int32
	for g := 0; g < 64; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if err := p.RequestRender(); err != nil {
					errCount.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	if errCount.Load() != 0 {
		t.Fatalf("RequestRender must never fail or overflow control queue while running, errs=%d", errCount.Load())
	}
	waitDrawAtLeast(beforeFlood + 1)

	// The first draw can precede the last PostSet or render wake. Flush both
	// queues before counting redraws that occur while the program is idle.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := p.SyncContext(ctx); err != nil {
		t.Fatalf("sync after render flood: %v", err)
	}
	settled := draws.Load()
	idleTimer := time.NewTimer(80 * time.Millisecond)
	defer idleTimer.Stop()
	<-idleTimer.C
	afterIdle := draws.Load()
	if afterIdle > settled+1 {
		t.Fatalf("unexpected spurious idle redraws: settled=%d afterIdle=%d", settled, afterIdle)
	}

	if err := p.RequestRender(); err != nil {
		t.Fatal(err)
	}
	waitDrawAtLeast(afterIdle + 1)
}
