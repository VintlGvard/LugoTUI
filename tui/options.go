package tui

import (
	"io/fs"
	"sync/atomic"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/runner"
	"github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type Options struct {
	Theme                Theme
	View                 *Node
	ViewFunc             ViewFunc
	InitialData          map[string]any
	Actions              map[string]ActionHandler
	AllowHostActions     bool
	OnEvent              func(*Runtime, HostEvent) error
	Middlewares          []EventMiddleware
	InputFilter          InputFilter
	StateObservers       []StateObserver
	CommandGuard         CommandGuard
	Renderer             Renderer
	Clipboard            Clipboard
	Screen               tcell.Screen
	ReservedKeys         *ReservedKeys
	LeaderKey            string
	LeaderTimeout        time.Duration
	Clock                Clock
	KeyBindings          []KeyBinding
	AppFile              string
	Source               string
	LuaFS                fs.FS
	LuaRoot              *string
	HotReloadInterval    *time.Duration
	SocketPath           string
	IPCDebug             bool
	Check                bool
	Snapshot             bool
	Sandbox              bool
	Inline               bool
	InlineHeight         int
	AltScreen            *bool
	Mouse                *bool
	BracketedPaste       *bool
	FocusEvents          *bool
	Title                string
	CopyOnSelect         bool
	FPS                  int
	DisablePanicRecovery bool
	OnReady              func(*Runtime)
	OnFocus              func(*Runtime, bool) error
	Slots                map[string]ViewFunc
	DevTools             bool
	DevToolsKey          string
	DevToolsModelPaths   [][]string
}

type Option func(*Options)

func WithAppFile(path string) Option {
	return func(o *Options) { o.AppFile = path }
}

func WithSource(luaSource string) Option {
	return func(o *Options) { o.Source = luaSource }
}

func WithLuaFS(fsys fs.FS) Option {
	return func(o *Options) { o.LuaFS = fsys }
}

func WithLuaRoot(directory string) Option {
	return func(o *Options) { o.LuaRoot = &directory }
}

func WithHotReloadInterval(interval time.Duration) Option {
	return func(o *Options) { o.HotReloadInterval = &interval }
}

func WithView(root *Node) Option {
	return func(o *Options) { o.View = root }
}

func WithViewFunc(fn ViewFunc) Option {
	return func(o *Options) { o.ViewFunc = fn }
}

func WithSlot(name string, fn ViewFunc) Option {
	return func(o *Options) {
		if o.Slots == nil {
			o.Slots = make(map[string]ViewFunc)
		}
		o.Slots[name] = fn
	}
}

func WithInitialData(data map[string]any) Option {
	return func(o *Options) {
		if o.InitialData == nil {
			o.InitialData = make(map[string]any, len(data))
		}
		for k, v := range data {
			o.InitialData[k] = v
		}
	}
}

func WithState(key string, val any) Option {
	return func(o *Options) {
		if o.InitialData == nil {
			o.InitialData = map[string]any{}
		}
		o.InitialData[key] = val
	}
}

func WithTheme(theme Theme) Option {
	return func(o *Options) { o.Theme = theme }
}

func WithOnEvent(fn EventHandler) Option {
	return func(o *Options) {
		o.AllowHostActions = true
		if fn == nil {
			return
		}
		prev := o.OnEvent
		if prev == nil {
			o.OnEvent = fn
			return
		}
		o.OnEvent = func(r *Runtime, ev HostEvent) error {
			if err := prev(r, ev); err != nil {
				return err
			}
			return fn(r, ev)
		}
	}
}

func WithAction(name string, fn ActionHandler) Option {
	if name == "" || fn == nil {
		return func(*Options) {}
	}
	return WithHandlers(map[string]ActionHandler{name: fn})
}

func WithHandlers(handlers map[string]ActionHandler) Option {
	snapshot := make(map[string]ActionHandler, len(handlers))
	for k, v := range handlers {
		if v != nil {
			snapshot[k] = v
		}
	}
	return func(o *Options) {
		if o.Actions == nil {
			o.Actions = make(map[string]ActionHandler, len(snapshot))
		}
		for k, v := range snapshot {
			o.Actions[k] = v
		}
		o.AllowHostActions = true
		prev := o.OnEvent
		o.OnEvent = func(r *Runtime, ev HostEvent) error {
			if h, ok := snapshot[ev.Action]; ok && h != nil {
				if err := h(r, ev.Payload); err != nil {
					return err
				}
			}
			if prev != nil {
				return prev(r, ev)
			}
			return nil
		}
	}
}

func WithMiddleware(mw ...EventMiddleware) Option {
	return func(o *Options) {
		o.Middlewares = append(o.Middlewares, mw...)
	}
}

func WithInputFilter(filter InputFilter) Option {
	return func(o *Options) { o.InputFilter = filter }
}

func WithStateObserver(obs ...StateObserver) Option {
	return func(o *Options) {
		o.StateObservers = append(o.StateObservers, obs...)
	}
}

func WithCommandGuard(guard CommandGuard) Option {
	return func(o *Options) { o.CommandGuard = guard }
}

func WithRenderer(renderer Renderer) Option {
	return func(o *Options) { o.Renderer = renderer }
}

func WithRendererFunc(fn func(screen tcell.Screen, rt *Runtime, diagnostic string)) Option {
	return func(o *Options) { o.Renderer = RendererFunc(fn) }
}

func WithClipboard(clipboard Clipboard) Option {
	return func(o *Options) { o.Clipboard = clipboard }
}

func WithScreen(screen tcell.Screen) Option {
	return func(o *Options) { o.Screen = screen }
}

func WithReservedKeys(keys ReservedKeys) Option {
	return func(o *Options) { o.ReservedKeys = &keys }
}

func WithSocket(path string) Option {
	return func(o *Options) { o.SocketPath = path }
}

func WithIPCDebug(enabled bool) Option {
	return func(o *Options) { o.IPCDebug = enabled }
}

func WithDevTools() Option {
	return func(o *Options) { o.DevTools = true }
}

func WithDevToolsKey(key string) Option {
	return func(o *Options) {
		o.DevTools = true
		o.DevToolsKey = key
	}
}

func WithDevToolsModelPaths(paths ...[]string) Option {
	owned := make([][]string, len(paths))
	for i, path := range paths {
		owned[i] = append([]string(nil), path...)
	}
	return func(o *Options) { o.DevToolsModelPaths = owned }
}

func WithCheck() Option {
	return func(o *Options) { o.Check = true }
}

func WithSnapshot() Option {
	return func(o *Options) { o.Snapshot = true }
}

func WithSandbox() Option {
	return func(o *Options) { o.Sandbox = true }
}

func WithAltScreen(enabled bool) Option {
	return func(o *Options) {
		v := enabled
		o.AltScreen = &v
		if enabled {
			o.Inline = false
		}
	}
}

func WithInline(height int) Option {
	return func(o *Options) {
		o.Inline = true
		o.InlineHeight = height
		v := false
		o.AltScreen = &v
	}
}

func WithMouse(enabled bool) Option {
	return func(o *Options) {
		v := enabled
		o.Mouse = &v
	}
}

func WithPaste(enabled bool) Option {
	return func(o *Options) {
		v := enabled
		o.BracketedPaste = &v
	}
}

func WithFPS(fps int) Option {
	return func(o *Options) { o.FPS = fps }
}

func WithoutPanicRecovery() Option {
	return func(o *Options) { o.DisablePanicRecovery = true }
}

func WithOnReady(fn func(*Runtime)) Option {
	return func(o *Options) { o.OnReady = fn }
}

func WithTitle(title string) Option {
	return func(o *Options) { o.Title = title }
}

func WithFocusEvents(enabled bool) Option {
	return func(o *Options) {
		v := enabled
		o.FocusEvents = &v
	}
}

func WithOnFocus(fn func(*Runtime, bool) error) Option {
	return func(o *Options) { o.OnFocus = fn }
}

func WithLeader(key string, timeout time.Duration) Option {
	return func(o *Options) {
		o.LeaderKey = key
		o.LeaderTimeout = timeout
	}
}

func WithClock(clock Clock) Option {
	return func(o *Options) { o.Clock = clock }
}

func WithKeyBindings(bindings ...KeyBinding) Option {
	return func(o *Options) {
		for _, b := range bindings {
			o.KeyBindings = append(o.KeyBindings, b.Clone())
		}
	}
}

func WithCopyOnSelect(enabled bool) Option {
	return func(o *Options) { o.CopyOnSelect = enabled }
}

func applyOptionsToRuntime(rt *Runtime, o Options) {
	if o.Clock != nil {
		rt.SetClock(o.Clock)
	}
	if o.CopyOnSelect {
		rt.SetCopyOnSelect(true)
	}
	if o.LeaderKey != "" || o.LeaderTimeout > 0 {
		rt.SetLeader(o.LeaderKey, o.LeaderTimeout)
	}
	if len(o.KeyBindings) > 0 {
		rt.RegisterKeyBindings(o.KeyBindings...)
	}
	if o.Theme != (Theme{}) {
		rt.runtime.SetBaseTheme(o.Theme)
	}
	if o.Clipboard != nil {
		rt.SetClipboard(o.Clipboard)
	}
	for _, obs := range o.StateObservers {
		rt.AddStateObserver(obs)
	}
	if o.CommandGuard != nil {
		rt.SetCommandGuard(o.CommandGuard)
	}
	if o.Inline {
		rt.SetInline(true, o.InlineHeight)
	} else if o.AltScreen != nil {
		rt.SetAltScreen(*o.AltScreen)
	}
}

func toRunnerOptions(options Options, control <-chan runner.ControlMsg, renderWake <-chan struct{}, ownerGID *atomic.Int64) runner.Options {
	var wrapped *Runtime
	wrapRuntime := func(r *runtime.Runtime) *Runtime {
		if wrapped == nil || wrapped.runtime != r {
			wrapped = &Runtime{runtime: r}
		}
		return wrapped
	}
	opts := runner.Options{
		Theme:                options.Theme,
		View:                 options.View,
		InitialData:          options.InitialData,
		AllowHostActions:     options.AllowHostActions || options.OnEvent != nil || len(options.Actions) > 0 || options.View != nil || options.ViewFunc != nil,
		InputFilter:          options.InputFilter,
		StateObservers:       options.StateObservers,
		CommandGuard:         options.CommandGuard,
		Clipboard:            options.Clipboard,
		Screen:               options.Screen,
		ReservedKeys:         options.ReservedKeys,
		AppFile:              options.AppFile,
		Source:               options.Source,
		LuaFS:                options.LuaFS,
		LuaRoot:              options.LuaRoot,
		HotReloadInterval:    options.HotReloadInterval,
		SocketPath:           options.SocketPath,
		IPCDebug:             options.IPCDebug,
		DevTools:             options.DevTools,
		DevToolsKey:          options.DevToolsKey,
		DevToolsModelPaths:   options.DevToolsModelPaths,
		Check:                options.Check,
		Snapshot:             options.Snapshot,
		Sandbox:              options.Sandbox,
		Inline:               options.Inline,
		InlineHeight:         options.InlineHeight,
		AltScreen:            options.AltScreen,
		Mouse:                options.Mouse,
		BracketedPaste:       options.BracketedPaste,
		FocusEvents:          options.FocusEvents,
		Title:                options.Title,
		CopyOnSelect:         options.CopyOnSelect,
		FPS:                  options.FPS,
		DisablePanicRecovery: options.DisablePanicRecovery,
		LeaderKey:            options.LeaderKey,
		LeaderTimeout:        options.LeaderTimeout,
		Clock:                options.Clock,
		KeyBindings:          options.KeyBindings,
		Control:              control,
		RenderWake:           renderWake,
		OwnerGID:             ownerGID,
	}
	if len(options.Actions) > 0 {
		opts.GoActions = wrapGoActions(options.Actions, wrapRuntime)
	}
	if options.ViewFunc != nil {
		opts.ViewFunc = func(er *runtime.Runtime) *widgets.Node {
			return options.ViewFunc(wrapRuntime(er))
		}
	}
	if len(options.Slots) > 0 {
		opts.Slots = make(map[string]func(*runtime.Runtime) *widgets.Node, len(options.Slots))
		for name, build := range options.Slots {
			if build == nil {
				opts.Slots[name] = nil
				continue
			}
			opts.Slots[name] = func(er *runtime.Runtime) *widgets.Node { return build(&Runtime{runtime: er}) }
		}
	}
	if options.OnEvent != nil {
		opts.OnEvent = func(r *runtime.Runtime, event runtime.HostEvent) error {
			return options.OnEvent(wrapRuntime(r), event)
		}
	}
	if len(options.Middlewares) > 0 {
		opts.Middlewares = make([]runner.EventMiddleware, 0, len(options.Middlewares))
		for _, mw := range options.Middlewares {
			if mw == nil {
				continue
			}
			mwCopy := mw
			opts.Middlewares = append(opts.Middlewares, func(next runner.EventHandler) runner.EventHandler {
				wrappedNext := func(rt *Runtime, ev HostEvent) error {
					return next(rt.runtime, ev)
				}
				chained := mwCopy(wrappedNext)
				return func(er *runtime.Runtime, ev runtime.HostEvent) error {
					return chained(wrapRuntime(er), ev)
				}
			})
		}
	}
	if options.Renderer != nil {
		opts.Renderer = runtime.RendererFunc(func(screen tcell.Screen, er *runtime.Runtime, diagnostic string) {
			options.Renderer.Draw(screen, wrapRuntime(er), diagnostic)
		})
	}
	if options.OnReady != nil {
		opts.OnReady = func(er *runtime.Runtime) {
			options.OnReady(wrapRuntime(er))
		}
	}
	if options.OnFocus != nil {
		opts.OnFocus = func(er *runtime.Runtime, focused bool) error {
			return options.OnFocus(wrapRuntime(er), focused)
		}
	}
	return opts
}

func Run(args []string) error { return runner.Run(args) }

func RunOptions(options Options) error {
	return runner.RunOptions(toRunnerOptions(options, nil, nil, nil))
}
