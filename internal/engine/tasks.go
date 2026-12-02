package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/scheduler"
)

type TaskResult = scheduler.TaskResult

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

func (r *Runtime) ensureTasks() *scheduler.Manager {
	if r.tasks == nil {
		r.tasks = scheduler.NewManager()
	}
	return r.tasks
}

func (r *Runtime) startTaskAfter(action string, delay time.Duration, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	m := r.ensureTasks()
	if delay > 0 {
		return m.StartDebounced("", delay, action, work)
	}
	return m.Start(action, work)
}

func (r *Runtime) CancelTask(id uint64) {
	if r.tasks != nil {
		r.tasks.Cancel(id)
	}
}

func (r *Runtime) StartTaskNamed(name, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	return r.ensureTasks().StartNamed(name, action, work)
}

func (r *Runtime) StartTaskDebounced(name string, delay time.Duration, action string, work func(context.Context) (map[string]any, error)) (uint64, error) {
	if err := r.validateTaskStart(action, work); err != nil {
		return 0, err
	}
	return r.ensureTasks().StartDebounced(name, delay, action, work)
}

func (r *Runtime) CancelTaskNamed(name string) {
	if r.tasks != nil {
		r.tasks.CancelNamed(name)
	}
}

func (r *Runtime) TaskResults() <-chan TaskResult {
	if r.tasks == nil {
		return nil
	}
	return r.tasks.Results()
}

func (r *Runtime) HandleTask(result TaskResult) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.tasks == nil || !r.tasks.Take(result) {
		return nil
	}
	if result.Err != nil {
		return result.Err
	}
	return r.Action(result.Action, result.Payload)
}
