package scheduler

import (
	"context"
	"errors"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
)

func (m *Manager) StartDebounced(name string, delay time.Duration, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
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
	id, err := m.startAfter(action, delay, work)
	if err == nil && name != "" {
		m.named[name] = id
	}
	return id, err
}

func (m *Manager) scheduleDelayed(id uint64, delay time.Duration, ctx context.Context, run func()) {
	tc := core.ResolveTimerClock(m.clock)
	m.timers[id] = tc.AfterFunc(delay, func() {
		go func() {
			if ctx.Err() != nil {
				return
			}
			m.running.Add(1)
			run()
		}()
	})
}
