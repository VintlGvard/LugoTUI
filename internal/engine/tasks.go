package engine

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

type TaskResult struct {
	ID      uint64
	Action  string
	Payload map[string]any
	Err     error
	owner   *taskState
}

type taskState struct {
	next    uint64
	active  map[uint64]context.CancelFunc
	timers  map[uint64]*time.Timer
	named   map[string]uint64
	results chan TaskResult
	done    chan struct{}
	running atomic.Int32
}

func (r *Runtime) StartTask(action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	return r.startTaskAfter(action, 0, work)
}

func (r *Runtime) validateTaskStart(action string, work func(context.Context) (map[string]any, error)) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if work == nil {
		return protocolError(CodeValidationError, errors.New("nil task"))
	}
	if !r.hasAction(action) {
		return protocolError(CodeValidationError, fmt.Errorf("unknown action %s", action))
	}
	return nil
}

func (r *Runtime) startTaskAfter(action string, delay time.Duration, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	if r.tasks == nil {
		r.tasks = &taskState{active: map[uint64]context.CancelFunc{}, timers: map[uint64]*time.Timer{}, named: map[string]uint64{}, results: make(chan TaskResult, 32), done: make(chan struct{})}
	}
	t := r.tasks
	if len(t.active) >= 32 || t.running.Load() >= 32 {
		return 0, protocolError(CodeTaskLimitExceeded, errors.New("32 task limit reached"))
	}
	t.next++
	id := t.next
	ctx, cancel := context.WithCancel(context.Background())
	t.active[id] = cancel
	run := func() {
		defer t.running.Add(-1)
		defer cancel()
		result := TaskResult{ID: id, Action: action, owner: t}
		func() {
			defer func() {
				if p := recover(); p != nil {
					result.Err = fmt.Errorf("task panic: %v", p)
				}
			}()
			result.Payload, result.Err = work(ctx)
		}()
		if ctx.Err() != nil {
			return
		}
		select {
		case t.results <- result:
		case <-ctx.Done():
		case <-t.done:
		}
	}
	if delay > 0 {
		t.timers[id] = time.AfterFunc(delay, func() {
			if ctx.Err() != nil {
				return
			}
			t.running.Add(1)
			run()
		})
	} else {
		t.running.Add(1)
		go run()
	}
	return id, nil
}

func (r *Runtime) CancelTask(id uint64) {
	if r.tasks != nil {
		if timer := r.tasks.timers[id]; timer != nil {
			timer.Stop()
			delete(r.tasks.timers, id)
		}
		if cancel := r.tasks.active[id]; cancel != nil {
			cancel()
			delete(r.tasks.active, id)
		}
		for name, namedID := range r.tasks.named {
			if namedID == id {
				delete(r.tasks.named, name)
				break
			}
		}
	}
}

func (r *Runtime) StartTaskNamed(name, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	if r.tasks != nil && name != "" {
		if prevID, ok := r.tasks.named[name]; ok {
			r.CancelTask(prevID)
		}
	}
	id, err := r.StartTask(action, work)
	if err == nil && r.tasks != nil && name != "" {
		r.tasks.named[name] = id
	}
	return id, err
}

func (r *Runtime) StartTaskDebounced(name string, delay time.Duration, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	if r.tasks != nil && name != "" {
		if prevID, ok := r.tasks.named[name]; ok {
			r.CancelTask(prevID)
		}
	}
	id, err := r.startTaskAfter(action, delay, work)
	if err == nil && r.tasks != nil && name != "" {
		r.tasks.named[name] = id
	}
	return id, err
}

func (r *Runtime) CancelTaskNamed(name string) {
	if r.tasks != nil && name != "" {
		if id, ok := r.tasks.named[name]; ok {
			r.CancelTask(id)
		}
	}
}

func (r *Runtime) TaskResults() <-chan TaskResult {
	if r.tasks == nil {
		return nil
	}
	return r.tasks.results
}

func (r *Runtime) HandleTask(result TaskResult) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.tasks == nil || result.owner != r.tasks || r.tasks.active[result.ID] == nil {
		return nil
	}
	r.CancelTask(result.ID)
	if result.Err != nil {
		return result.Err
	}
	return r.Action(result.Action, result.Payload)
}
