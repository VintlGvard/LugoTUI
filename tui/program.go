package tui

import (
	"context"
	"errors"
	"os/exec"
	"sync"
	"sync/atomic"

	"github.com/VintlGvard/LugoTUI/internal/runner"
)

const (
	programIdle int32 = iota
	programRunning
	programStopped
)

type Program struct {
	options    Options
	control    chan runner.ControlMsg
	renderWake chan struct{}
	done       chan struct{}
	once       sync.Once
	state      atomic.Int32
	ownerGID   atomic.Int64
}

func NewProgram(opts ...Option) *Program {
	var o Options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return &Program{
		options:    o,
		control:    make(chan runner.ControlMsg, 32),
		renderWake: make(chan struct{}, 1),
		done:       make(chan struct{}),
	}
}

func (p *Program) Run() error {
	if !p.state.CompareAndSwap(programIdle, programRunning) {
		return errors.New("program already started")
	}
	defer func() {
		p.state.Store(programStopped)
		p.once.Do(func() { close(p.done) })
	}()
	return runner.RunOptions(toRunnerOptions(p.options, p.control, p.renderWake, &p.ownerGID))
}

func (p *Program) sendControl(ctx context.Context, msg runner.ControlMsg) error {
	select {
	case <-p.done:
		return errors.New("program stopped")
	default:
	}
	if ctx == nil {
		ctx = context.Background()
	}
	msg.Reply = make(chan error, 1)
	select {
	case <-p.done:
		return errors.New("program stopped")
	case <-ctx.Done():
		return ctx.Err()
	case p.control <- msg:
	}
	select {
	case <-p.done:
		return errors.New("program stopped")
	case <-ctx.Done():
		return ctx.Err()
	case err := <-msg.Reply:
		return err
	}
}

func (p *Program) postControl(msg runner.ControlMsg) error {
	select {
	case <-p.done:
		return errors.New("program stopped")
	default:
	}
	select {
	case <-p.done:
		return errors.New("program stopped")
	case p.control <- msg:
		return nil
	default:
		return errors.New("program control queue full")
	}
}

func (p *Program) Send(action string, payload map[string]any) error {
	return p.SendContext(context.Background(), action, payload)
}

func (p *Program) SendContext(ctx context.Context, action string, payload map[string]any) error {
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlAction, Action: action, Payload: payload})
}

func (p *Program) Post(action string, payload map[string]any) error {
	return p.postControl(runner.ControlMsg{Kind: runner.ControlAction, Action: action, Payload: payload})
}

func (p *Program) Set(key string, value any) error {
	return p.SetContext(context.Background(), key, value)
}

func (p *Program) SetContext(ctx context.Context, key string, value any) error {
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlSet, Key: key, Value: value})
}

func (p *Program) PostSet(key string, value any) error {
	return p.postControl(runner.ControlMsg{Kind: runner.ControlSet, Key: key, Value: value})
}

func (p *Program) Patch(id string, props map[string]any) error {
	return p.PatchContext(context.Background(), id, props)
}

func (p *Program) PatchContext(ctx context.Context, id string, props map[string]any) error {
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlPatch, ID: id, Props: props})
}

func (p *Program) PostPatch(id string, props map[string]any) error {
	return p.postControl(runner.ControlMsg{Kind: runner.ControlPatch, ID: id, Props: props})
}

func (p *Program) Reload() error {
	return p.ReloadContext(context.Background())
}

func (p *Program) ReloadContext(ctx context.Context) error {
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlReload})
}

func (p *Program) PostReload() error {
	return p.postControl(runner.ControlMsg{Kind: runner.ControlReload})
}

func (p *Program) Sync() error {
	return p.SyncContext(context.Background())
}

func (p *Program) SyncContext(ctx context.Context) error {
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlSync})
}

func (p *Program) Done() <-chan struct{} {
	return p.done
}

func (p *Program) RequestRender() error {
	select {
	case <-p.done:
		return errors.New("program stopped")
	default:
	}
	select {
	case <-p.done:
		return errors.New("program stopped")
	case p.renderWake <- struct{}{}:
		return nil
	default:
		return nil
	}
}

func (p *Program) EnterAltScreen() error {
	return p.sendControl(context.Background(), runner.ControlMsg{Kind: runner.ControlAltScreen, AltScreen: true})
}

func (p *Program) ExitAltScreen() error {
	return p.sendControl(context.Background(), runner.ControlMsg{Kind: runner.ControlAltScreen, AltScreen: false})
}

func (p *Program) SetMouse(enabled bool) error {
	return p.SetMouseContext(context.Background(), enabled)
}

func (p *Program) SetMouseContext(ctx context.Context, enabled bool) error {
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlSetMouse, MouseEnabled: enabled})
}

func (p *Program) SetTitle(title string) error {
	return p.SetTitleContext(context.Background(), title)
}

func (p *Program) SetTitleContext(ctx context.Context, title string) error {
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlSetTitle, Title: title})
}

func (p *Program) isOwnerGoroutine() bool {
	gid := p.ownerGID.Load()
	return gid != 0 && gid == runner.CurrentGoroutineID()
}

func (p *Program) Suspend(fn func() error) error {
	return p.SuspendContext(context.Background(), fn)
}

func (p *Program) SuspendContext(ctx context.Context, fn func() error) error {
	if p.isOwnerGoroutine() {
		return ErrCallFromOwner
	}
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlSuspend, SuspendFn: fn, Ctx: ctx})
}

func (p *Program) PostSuspend(fn func() error, onDone func(error)) error {
	return p.PostSuspendContext(context.Background(), fn, onDone)
}

func (p *Program) PostSuspendContext(ctx context.Context, fn func() error, onDone func(error)) error {
	return p.postControl(runner.ControlMsg{Kind: runner.ControlSuspend, SuspendFn: fn, ExecDone: onDone, Ctx: ctx})
}

func (p *Program) Exec(cmd *exec.Cmd, onDone func(error)) error {
	return p.ExecContext(context.Background(), cmd, onDone)
}

func (p *Program) ExecContext(ctx context.Context, cmd *exec.Cmd, onDone func(error)) error {
	if p.isOwnerGoroutine() {
		return ErrCallFromOwner
	}
	return p.sendControl(ctx, runner.ControlMsg{Kind: runner.ControlExec, ExecCmd: cmd, ExecDone: onDone, Ctx: ctx})
}

func (p *Program) PostExec(cmd *exec.Cmd, onDone func(error)) error {
	return p.PostExecContext(context.Background(), cmd, onDone)
}

func (p *Program) PostExecContext(ctx context.Context, cmd *exec.Cmd, onDone func(error)) error {
	return p.postControl(runner.ControlMsg{Kind: runner.ControlExec, ExecCmd: cmd, ExecDone: onDone, Ctx: ctx})
}

func (p *Program) Quit() {
	select {
	case <-p.done:
	case p.control <- runner.ControlMsg{Kind: runner.ControlQuit}:
	}
}

func RunApp(appFile string, opts ...Option) error {
	all := make([]Option, 0, len(opts)+1)
	all = append(all, WithAppFile(appFile))
	all = append(all, opts...)
	return NewProgram(all...).Run()
}

func RunSource(luaSource string, opts ...Option) error {
	all := make([]Option, 0, len(opts)+1)
	all = append(all, WithSource(luaSource))
	all = append(all, opts...)
	return NewProgram(all...).Run()
}

func QuickRun(luaSource string, handlers map[string]ActionHandler, opts ...Option) error {
	all := make([]Option, 0, len(opts)+2)
	all = append(all, WithSource(luaSource), WithHandlers(handlers))
	all = append(all, opts...)
	return NewProgram(all...).Run()
}

func QuickView(root *Node, handlers map[string]ActionHandler, opts ...Option) error {
	all := make([]Option, 0, len(opts)+2)
	all = append(all, WithView(root), WithHandlers(handlers))
	all = append(all, opts...)
	return NewProgram(all...).Run()
}

func QuickViewFunc(fn ViewFunc, handlers map[string]ActionHandler, opts ...Option) error {
	all := make([]Option, 0, len(opts)+2)
	all = append(all, WithViewFunc(fn), WithHandlers(handlers))
	all = append(all, opts...)
	return NewProgram(all...).Run()
}
