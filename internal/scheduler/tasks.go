package scheduler

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
)

const MaxConcurrentTasks = 32

type TaskResult struct {
	ID      uint64
	Action  string
	Payload map[string]any
	Err     error
	owner   *Manager
}

type Manager struct {
	clock   core.TimerClock
	next    uint64
	active  map[uint64]context.CancelFunc
	timers  map[uint64]core.Timer
	named   map[string]uint64
	results chan TaskResult
	done    chan struct{}
	closed  bool
	running atomic.Int32
}

func NewManager() *Manager {
	return NewManagerWithClock(nil)
}

func NewManagerWithClock(clk core.Clock) *Manager {
	return &Manager{
		clock:   core.ResolveTimerClock(clk),
		active:  map[uint64]context.CancelFunc{},
		timers:  map[uint64]core.Timer{},
		named:   map[string]uint64{},
		results: make(chan TaskResult, MaxConcurrentTasks),
		done:    make(chan struct{}),
	}
}

func (m *Manager) SetClock(clk core.Clock) {
	if m != nil {
		m.clock = core.ResolveTimerClock(clk)
	}
}

func (m *Manager) Start(action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	return m.startAfter(action, 0, work)
}

func (m *Manager) StartNamed(name, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if m == nil || m.closed {
		return 0, errors.New("runtime closed")
	}
	if work == nil {
		return 0, protocol.Wrap(protocol.CodeValidationError, errors.New("nil task"))
	}
	if name != "" {
		if prevID, ok := m.named[name]; ok {
			m.Cancel(prevID)
		}
	}
	id, err := m.Start(action, work)
	if err == nil && name != "" {
		m.named[name] = id
	}
	return id, err
}

func (m *Manager) startAfter(action string, delay time.Duration, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if m == nil || m.closed {
		return 0, errors.New("runtime closed")
	}
	if work == nil {
		return 0, protocol.Wrap(protocol.CodeValidationError, errors.New("nil task"))
	}
	if len(m.active) >= MaxConcurrentTasks || m.running.Load() >= MaxConcurrentTasks {
		return 0, protocol.Wrap(protocol.CodeTaskLimitExceeded, errors.New("32 task limit reached"))
	}
	m.next++
	id := m.next
	ctx, cancel := context.WithCancel(context.Background())
	m.active[id] = cancel
	run := func() {
		defer cancel()
		result := TaskResult{ID: id, Action: action, owner: m}
		func() {
			defer func() {
				if p := recover(); p != nil {
					result.Err = fmt.Errorf("task panic: %v", p)
				}
			}()
			result.Payload, result.Err = work(ctx)
		}()
		m.running.Add(-1)
		if ctx.Err() != nil {
			return
		}
		select {
		case m.results <- result:
		case <-ctx.Done():
		case <-m.done:
		}
	}
	if delay > 0 {
		m.scheduleDelayed(id, delay, ctx, run)
	} else {
		m.running.Add(1)
		go run()
	}
	return id, nil
}

func (m *Manager) Results() <-chan TaskResult {
	if m == nil {
		return nil
	}
	return m.results
}

func (m *Manager) Take(result TaskResult) bool {
	if m == nil || m.closed || result.owner != m || m.active[result.ID] == nil {
		return false
	}
	m.Cancel(result.ID)
	return true
}

func (m *Manager) ActiveCount() int {
	if m == nil {
		return 0
	}
	return len(m.active)
}
