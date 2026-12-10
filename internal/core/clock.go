package core

import (
	"container/heap"
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
}

type Timer interface {
	C() <-chan time.Time
	Stop() bool
	Reset(d time.Duration) bool
}

type Ticker interface {
	C() <-chan time.Time
	Stop()
	Reset(d time.Duration)
}

type TimerClock interface {
	Clock
	NewTimer(d time.Duration) Timer
	NewTicker(d time.Duration) Ticker
	AfterFunc(d time.Duration, fn func()) Timer
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now() }

func (RealClock) NewTimer(d time.Duration) Timer {
	return &realTimer{timer: time.NewTimer(d)}
}

func (RealClock) NewTicker(d time.Duration) Ticker {
	return &realTicker{ticker: time.NewTicker(d)}
}

func (RealClock) AfterFunc(d time.Duration, fn func()) Timer {
	return &realTimer{timer: time.AfterFunc(d, fn)}
}

type realTimer struct {
	timer *time.Timer
}

func (t *realTimer) C() <-chan time.Time        { return t.timer.C }
func (t *realTimer) Stop() bool                 { return t.timer.Stop() }
func (t *realTimer) Reset(d time.Duration) bool { return t.timer.Reset(d) }

type realTicker struct {
	ticker *time.Ticker
}

func (t *realTicker) C() <-chan time.Time   { return t.ticker.C }
func (t *realTicker) Stop()                 { t.ticker.Stop() }
func (t *realTicker) Reset(d time.Duration) { t.ticker.Reset(d) }

func ResolveTimerClock(c Clock) TimerClock {
	if tc, ok := c.(TimerClock); ok && tc != nil {
		return tc
	}
	return RealClock{}
}

type VirtualClock struct {
	mu      sync.Mutex
	now     time.Time
	nextSeq uint64
	timers  virtualTimerHeap
}

func NewVirtualClock(start time.Time) *VirtualClock {
	if start.IsZero() {
		start = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return &VirtualClock{now: start}
}

func (c *VirtualClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *VirtualClock) Set(t time.Time) {
	if t.IsZero() {
		return
	}
	c.mu.Lock()
	if len(c.timers) == 0 || t.Before(c.timers[0].deadline) {
		c.now = t
		c.mu.Unlock()
		return
	}
	delta := t.Sub(c.now)
	c.mu.Unlock()
	if delta > 0 {
		c.Advance(delta)
	} else {
		c.mu.Lock()
		c.now = t
		c.mu.Unlock()
	}
}

func (c *VirtualClock) PendingCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.timers)
}

func (c *VirtualClock) NextDeadline() (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.timers) == 0 {
		return time.Time{}, false
	}
	return c.timers[0].deadline, true
}

func (c *VirtualClock) NextOneShotDeadline() (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var best time.Time
	found := false
	for _, t := range c.timers {
		if t.ticker {
			continue
		}
		if !found || t.deadline.Before(best) {
			best = t.deadline
			found = true
		}
	}
	return best, found
}

func (c *VirtualClock) NewTimer(d time.Duration) Timer {
	if d < 0 {
		d = 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &virtualTimer{
		clock: c,
		ch:    make(chan time.Time, 1),
		index: -1,
	}
	c.scheduleLocked(t, c.now.Add(d))
	return t
}

func (c *VirtualClock) AfterFunc(d time.Duration, fn func()) Timer {
	if d < 0 {
		d = 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &virtualTimer{
		clock: c,
		fn:    fn,
		index: -1,
	}
	c.scheduleLocked(t, c.now.Add(d))
	return t
}

func (c *VirtualClock) NewTicker(d time.Duration) Ticker {
	if d <= 0 {
		panic("non-positive interval for NewTicker")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &virtualTimer{
		clock:  c,
		ch:     make(chan time.Time, 1),
		period: d,
		ticker: true,
		index:  -1,
	}
	c.scheduleLocked(t, c.now.Add(d))
	return &virtualTicker{timer: t}
}

func (c *VirtualClock) scheduleLocked(t *virtualTimer, deadline time.Time) {
	c.nextSeq++
	t.seq = c.nextSeq
	t.deadline = deadline
	t.active = true
	if t.index >= 0 {
		heap.Fix(&c.timers, t.index)
	} else {
		heap.Push(&c.timers, t)
	}
}

func (c *VirtualClock) Advance(d time.Duration) {
	if d < 0 {
		d = 0
	}
	c.mu.Lock()
	target := c.now.Add(d)
	for len(c.timers) > 0 {
		next := c.timers[0]
		if next.deadline.After(target) {
			break
		}
		popped := heap.Pop(&c.timers).(*virtualTimer)
		fireAt := popped.deadline
		if fireAt.After(c.now) {
			c.now = fireAt
		}
		if popped.ticker {
			nextDL := fireAt.Add(popped.period)
			c.scheduleLocked(popped, nextDL)
			deliverVirtualTick(popped.ch, fireAt)
			continue
		}
		popped.active = false
		if popped.fn != nil {
			fn := popped.fn
			c.mu.Unlock()
			fn()
			c.mu.Lock()
		} else if popped.ch != nil {
			deliverVirtualTick(popped.ch, fireAt)
		}
	}
	if target.After(c.now) {
		c.now = target
	}
	c.mu.Unlock()
}

func deliverVirtualTick(ch chan time.Time, t time.Time) {
	if ch == nil {
		return
	}
	select {
	case <-ch:
	default:
	}
	select {
	case ch <- t:
	default:
	}
}

type virtualTimer struct {
	clock    *VirtualClock
	ch       chan time.Time
	fn       func()
	deadline time.Time
	period   time.Duration
	seq      uint64
	index    int
	active   bool
	ticker   bool
}

func (t *virtualTimer) C() <-chan time.Time {
	return t.ch
}

func (t *virtualTimer) Stop() bool {
	c := t.clock
	c.mu.Lock()
	defer c.mu.Unlock()
	wasActive := t.active
	if t.index >= 0 {
		heap.Remove(&c.timers, t.index)
	}
	t.active = false
	return wasActive
}

func (t *virtualTimer) Reset(d time.Duration) bool {
	if d < 0 {
		d = 0
	}
	c := t.clock
	c.mu.Lock()
	defer c.mu.Unlock()
	wasActive := t.active
	if t.ch != nil {
		select {
		case <-t.ch:
		default:
		}
	}
	if t.ticker {
		if d <= 0 {
			panic("non-positive interval for Ticker.Reset")
		}
		t.period = d
	}
	c.scheduleLocked(t, c.now.Add(d))
	return wasActive
}

type virtualTicker struct {
	timer *virtualTimer
}

func (t *virtualTicker) C() <-chan time.Time   { return t.timer.C() }
func (t *virtualTicker) Stop()                 { t.timer.Stop() }
func (t *virtualTicker) Reset(d time.Duration) { t.timer.Reset(d) }

var _ Ticker = (*virtualTicker)(nil)

type virtualTimerHeap []*virtualTimer

func (h virtualTimerHeap) Len() int { return len(h) }

func (h virtualTimerHeap) Less(i, j int) bool {
	if !h[i].deadline.Equal(h[j].deadline) {
		return h[i].deadline.Before(h[j].deadline)
	}
	return h[i].seq < h[j].seq
}

func (h virtualTimerHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *virtualTimerHeap) Push(x any) {
	t := x.(*virtualTimer)
	t.index = len(*h)
	*h = append(*h, t)
}

func (h *virtualTimerHeap) Pop() any {
	old := *h
	n := len(old)
	t := old[n-1]
	old[n-1] = nil
	t.index = -1
	*h = old[:n-1]
	return t
}
