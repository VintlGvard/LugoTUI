package runner

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/protocol"
	"github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/transport"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

var (
	ErrPanicRecovered   = errors.New("lugotui: panic recovered")
	ErrAlreadySuspended = errors.New("lugotui: program already suspended")
	ErrExecSandbox      = errors.New("lugotui: exec forbidden in sandbox")
	ErrCallFromOwner    = errors.New("lugotui: blocking Program.Exec/Suspend cannot be called synchronously from an owner callback; use Runtime.Exec/Suspend or Program.PostExec/PostSuspend")
	ErrNoProgram        = runtime.ErrNoProgram
)

type ReservedKeys struct {
	Quit   []string
	Reload []string
}

func DefaultReservedKeys() ReservedKeys {
	return ReservedKeys{Quit: []string{"Ctrl-Q", "Ctrl-C"}, Reload: []string{"F5"}}
}

func AppReservedKeys() ReservedKeys {
	return ReservedKeys{Quit: []string{"Ctrl-Q"}, Reload: []string{"F5"}}
}

type EventHandler func(*runtime.Runtime, runtime.HostEvent) error

type EventMiddleware func(EventHandler) EventHandler

type ControlKind int

const (
	ControlAction ControlKind = iota
	ControlSet
	ControlPatch
	ControlReload
	ControlQuit
	ControlAltScreen
	ControlRender
	ControlSuspend
	ControlExec
	ControlSetMouse
	ControlSetTitle
	ControlSync
)

type ControlMsg struct {
	Kind         ControlKind
	Action       string
	Payload      map[string]any
	Key          string
	Value        any
	ID           string
	Props        map[string]any
	AltScreen    bool
	MouseEnabled bool
	Title        string
	SuspendFn    func() error
	ExecCmd      *exec.Cmd
	ExecDone     func(error)
	Ctx          context.Context
	Reply        chan error
}

type Options struct {
	Theme                core.Theme
	OnEvent              func(*runtime.Runtime, runtime.HostEvent) error
	Middlewares          []EventMiddleware
	InputFilter          func(tcell.Event) tcell.Event
	StateObservers       []state.Observer
	CommandGuard         core.CommandGuard
	Renderer             runtime.Renderer
	Clipboard            terminal.Clipboard
	Screen               tcell.Screen
	ReservedKeys         *ReservedKeys
	View                 *widgets.Node
	ViewFunc             func(*runtime.Runtime) *widgets.Node
	Slots                map[string]func(*runtime.Runtime) *widgets.Node
	InitialData          map[string]any
	GoActions            map[string]func(*runtime.Runtime, map[string]any) error
	AllowHostActions     bool
	AppFile              string
	Source               string
	LuaFS                fs.FS
	LuaRoot              *string
	HotReloadInterval    *time.Duration
	SocketPath           string
	IPCDebug             bool
	DevTools             bool
	DevToolsKey          string
	DevToolsModelPaths   [][]string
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
	LeaderKey            string
	LeaderTimeout        time.Duration
	Clock                core.Clock
	KeyBindings          []core.KeyBinding
	Control              <-chan ControlMsg
	RenderWake           <-chan struct{}
	OwnerGID             *atomic.Int64
	OnReady              func(*runtime.Runtime)
	OnFocus              func(*runtime.Runtime, bool) error
}

func Run(args []string) error {
	return RunCLI(args, "")
}

func RunCLI(args []string, buildVersion string) error {
	flags := flag.NewFlagSet("lugotui", flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: lugotui [flags]")
		flags.PrintDefaults()
		fmt.Fprintln(flags.Output(), "\nExamples:\n  lugotui --app app.lua\n  lugotui --app app.lua --check\n  lugotui --app app.lua --snapshot\n  lugotui --sandbox --app app.lua --check")
	}
	version := flags.Bool("version", false, "print version, commit, and Go version and exit")
	file := flags.String("app", "", "Lua application file (default: embedded demo)")
	luaRoot := flags.String("lua-root", "", "confine Lua entry and modules to this directory")
	reloadInterval := flags.Duration("hot-reload-interval", defaultHotReloadInterval, "Lua file polling interval (0 disables)")
	check := flags.Bool("check", false, "validate and render without terminal")
	socket := flags.String("socket", "", "local agent Unix socket path (permissions 0600)")
	debugIPC := flags.Bool("debug-ipc", false, "enable read-only inspect_metrics on the local socket")
	devTools := flags.Bool("dev-tools", false, "enable the local DevTools inspector")
	devToolsKey := flags.String("dev-tools-key", "F12", "inspector toggle when --dev-tools is enabled")
	sandbox := flags.Bool("sandbox", false, "Linux process isolation via bubblewrap; no network or host filesystem")
	snapshot := flags.Bool("snapshot", false, "print semantic JSON snapshot (implies check)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if *version {
		if buildVersion == "" {
			buildVersion = "lugotui dev"
		}
		fmt.Fprintf(os.Stdout, "%s\n", buildVersion)
		return nil
	}
	options := Options{AppFile: *file, SocketPath: *socket, IPCDebug: *debugIPC, Check: *check, Snapshot: *snapshot, Sandbox: *sandbox, DevTools: *devTools, DevToolsKey: *devToolsKey}
	flags.Visit(func(flag *flag.Flag) {
		switch flag.Name {
		case "lua-root":
			options.LuaRoot = luaRoot
		case "hot-reload-interval":
			options.HotReloadInterval = reloadInterval
		}
	})
	return RunOptions(options)
}

func applyRuntimeOptions(r *runtime.Runtime, options Options) {
	r.SetBaseTheme(options.Theme)
	if options.Clipboard != nil {
		r.Clipboard = options.Clipboard
	} else if os.Getenv("LUGOTUI_SANDBOXED") == "1" {
		r.Clipboard = terminal.NewOSC52Clipboard(nil)
	} else if r.Clipboard == nil {
		r.Clipboard = terminal.NewOSC52Clipboard(os.Stderr)
	}
	if len(options.StateObservers) > 0 {
		r.StateObservers = append([]state.Observer(nil), options.StateObservers...)
	}
	if options.CommandGuard != nil {
		r.CommandGuard = options.CommandGuard
	}
	r.Inline = options.Inline
	r.InlineHeight = options.InlineHeight
	if options.AltScreen != nil {
		r.AltScreen = *options.AltScreen
	} else {
		r.AltScreen = !options.Inline
	}
	if options.Clock != nil {
		r.SetClock(options.Clock)
	}
	if options.LeaderKey != "" || options.LeaderTimeout > 0 {
		r.SetLeader(options.LeaderKey, options.LeaderTimeout)
	}
	if len(options.KeyBindings) > 0 {
		r.RegisterKeyBindings(options.KeyBindings...)
	}
	if options.CopyOnSelect {
		r.SetCopyOnSelect(true)
	}
}

func drawRuntime(options Options, screen tcell.Screen, r *runtime.Runtime, diagnostic string) {
	if options.Renderer != nil {
		options.Renderer.Draw(screen, r, diagnostic)
		return
	}
	r.Draw(screen, diagnostic)
}

func countViewSources(options Options) int {
	count := 0
	if options.ViewFunc != nil {
		count++
	}
	if options.View != nil {
		count++
	}
	if options.Source != "" {
		count++
	}
	if options.AppFile != "" {
		count++
	}
	return count
}

func openRunScreen(options Options) (tcell.Screen, bool, error) {
	if options.Check || options.Snapshot {
		screen := tcell.NewSimulationScreen("UTF-8")
		if err := screen.Init(); err != nil {
			return nil, false, err
		}
		screen.SetSize(100, 30)
		return screen, true, nil
	}
	if options.Screen != nil {
		return options.Screen, false, nil
	}
	screen, err := newPlatformScreen()
	if err != nil {
		return nil, false, err
	}
	if err := screen.Init(); err != nil {
		return nil, false, err
	}
	return screen, true, nil
}

func RunOptions(options Options) (runErr error) {
	if options.OwnerGID != nil {
		options.OwnerGID.Store(CurrentGoroutineID())
		defer options.OwnerGID.Store(0)
	}
	if !options.DisablePanicRecovery {
		defer func() {
			if rec := recover(); rec != nil {
				runErr = fmt.Errorf("%w: %v", ErrPanicRecovered, rec)
			}
		}()
	}
	if countViewSources(options) > 1 {
		return errors.New("conflicting view sources: specify at most one of ViewFunc, View, Source, or AppFile")
	}
	if len(options.Slots) != 0 && (options.View != nil || options.ViewFunc != nil) {
		return errors.New("WithSlot requires a Lua view source")
	}
	bindings, err := reservedKeys(options.ReservedKeys)
	if err != nil {
		return err
	}
	if _, err := parseDevToolsKey(options, bindings); err != nil {
		return err
	}
	if options.Sandbox {
		return Sandbox(options)
	}
	if options.IPCDebug {
		if err := validateDebugIPC(options); err != nil {
			return err
		}
	}
	luaEnv, err := openLuaEnvironment(options)
	if err != nil {
		return err
	}
	defer func() { runErr = errors.Join(runErr, luaEnv.close()) }()
	screen, ownsScreen, err := openRunScreen(options)
	if err != nil {
		return err
	}
	defer func() {
		if ownsScreen {
			screen.Fini()
		}
	}()
	w, h := screen.Size()
	viewport := runtime.Viewport{Width: w, Height: h, Inline: options.Inline, InlineHeight: options.InlineHeight}
	allowHost := options.AllowHostActions || options.OnEvent != nil || len(options.Middlewares) > 0
	var (
		r          *runtime.Runtime
		loadSource func(luaSourceBatch) (string, error)
		watcher    *luaWatcher
	)
	switch {
	case options.ViewFunc != nil:
		r, err = runtime.LoadViewFunc(options.ViewFunc, options.InitialData, options.GoActions, allowHost, viewport)
	case options.View != nil:
		r, err = runtime.LoadNode(options.View, options.InitialData, options.GoActions, allowHost, viewport)
	default:
		loadSource = func(batch luaSourceBatch) (string, error) { return batch.entry(options) }
		batch := newLuaSourceBatch(options, luaEnv)
		var source string
		source, err = loadSource(batch)
		if err != nil {
			return err
		}
		r, err = runtime.LoadWithModules(source, options.AppFile, options.InitialData, options.GoActions, allowHost, options.Slots, batch.modules(), viewport)
		if err == nil {
			if err = batch.verify(); err != nil {
				r.Close()
				return err
			}
			if hotReloadInterval(options) > 0 {
				watcher = &luaWatcher{env: luaEnv}
				watcher.record(batch.files, true)
			}
		}
	}
	if err != nil {
		return err
	}
	if options.Check || options.Snapshot {
		defer r.Close()
		applyRuntimeOptions(r, options)
		drawRuntime(options, screen, r, "")
		if options.Snapshot {
			b, e := r.Snapshot()
			if e != nil {
				return e
			}
			fmt.Fprintf(os.Stdout, "%s\n", string(b))
		} else {
			fmt.Printf("OK: %d named nodes, 100x30 layout\n", len(r.Nodes))
		}
		return nil
	}
	ownsScreen = false
	return runScreenWithWatcher(options, screen, r, loadSource, luaEnv, watcher)
}

func buildEventHandler(options Options) EventHandler {
	base := options.OnEvent
	if base == nil {
		base = func(*runtime.Runtime, runtime.HostEvent) error { return nil }
	}
	h := EventHandler(base)
	for i := len(options.Middlewares) - 1; i >= 0; i-- {
		if mw := options.Middlewares[i]; mw != nil {
			h = mw(h)
		}
	}
	return h
}

type asyncPasteResult struct {
	seq     uint64
	gen     uint64
	focusID string
	modalID string
	text    string
	err     error
}

func runScreenWithWatcher(options Options, screen tcell.Screen, r *runtime.Runtime, readSource func(luaSourceBatch) (string, error), luaEnv *luaEnvironment, watcher *luaWatcher) (runErr error) {
	var session terminal.SessionLedger
	defer func() {
		session.Restore(screen)
	}()
	defer func() { r.Close() }()
	if !options.DisablePanicRecovery {
		defer func() {
			if rec := recover(); rec != nil {
				runErr = fmt.Errorf("%w: %v", ErrPanicRecovered, rec)
			}
		}()
	}
	bindings, err := reservedKeys(options.ReservedKeys)
	if err != nil {
		return err
	}
	key, err := parseDevToolsKey(options, bindings)
	if err != nil {
		return err
	}
	if key.Valid() {
		r.EnableDevTools(key, options.DevToolsModelPaths)
	}
	if options.IPCDebug {
		r.EnableIPCDebug()
	}
	applyRuntimeOptions(r, options)
	var pasteWG sync.WaitGroup
	loopCtx, loopCancel := context.WithCancel(context.Background())
	defer func() {
		loopCancel()
		pasteWG.Wait()
	}()
	pasteCh := make(chan asyncPasteResult, 1)
	var pasteSeq uint64
	var pasteCancel context.CancelFunc
	cancelPendingPaste := func() {
		pasteSeq++
		if pasteCancel != nil {
			pasteCancel()
			pasteCancel = nil
		}
		select {
		case <-pasteCh:
		default:
		}
	}
	var ownerSuspends []ControlMsg
	attachRuntimeHandlers := func(target *runtime.Runtime) {
		if target == nil {
			return
		}
		target.RequestPasteFn = func(targetID string) error {
			cancelPendingPaste()
			seq := pasteSeq
			gen := target.Generation()
			focusID := target.Focus
			if focusID == "" {
				focusID = targetID
			}
			modalID := target.ActiveModalID()
			clip := target.ClipboardAdapter()
			readCtx, cancel := context.WithTimeout(loopCtx, terminal.DefaultClipboardTimeout)
			pasteCancel = cancel
			pasteWG.Add(1)
			go func() {
				defer pasteWG.Done()
				defer cancel()
				var text string
				var readErr error
				if cc, ok := clip.(terminal.ContextClipboard); ok {
					text, readErr = cc.ReadContext(readCtx)
				} else {
					type readRes struct {
						text string
						err  error
					}
					ch := make(chan readRes, 1)
					go func() {
						t, e := clip.Read()
						ch <- readRes{text: t, err: e}
					}()
					select {
					case <-readCtx.Done():
						return
					case res := <-ch:
						text, readErr = res.text, res.err
					}
				}
				if readCtx.Err() != nil && errors.Is(readCtx.Err(), context.Canceled) {
					return
				}
				select {
				case pasteCh <- asyncPasteResult{
					seq:     seq,
					gen:     gen,
					focusID: focusID,
					modalID: modalID,
					text:    text,
					err:     readErr,
				}:
				case <-readCtx.Done():
				}
			}()
			return nil
		}
		target.RequestExecFn = func(ctx context.Context, cmd *exec.Cmd, onDone func(error)) error {
			if os.Getenv("LUGOTUI_SANDBOXED") == "1" {
				return ErrExecSandbox
			}
			ownerSuspends = append(ownerSuspends, ControlMsg{
				Kind:     ControlExec,
				ExecCmd:  cmd,
				ExecDone: onDone,
				Ctx:      ctx,
			})
			return nil
		}
		target.RequestSuspendFn = func(ctx context.Context, fn func() error, onDone func(error)) error {
			ownerSuspends = append(ownerSuspends, ControlMsg{
				Kind:      ControlSuspend,
				SuspendFn: fn,
				ExecDone:  onDone,
				Ctx:       ctx,
			})
			return nil
		}
	}
	attachRuntimeHandlers(r)
	mouseEnabled := options.Mouse == nil || *options.Mouse
	session.Start(screen, mouseEnabled, options.BracketedPaste == nil || *options.BracketedPaste, r.AltScreen)
	session.SetFocusReporting(screen, options.FocusEvents == nil || *options.FocusEvents)
	if options.Title != "" {
		clean := terminal.SanitizeTitle(options.Title)
		r.SetTitleState(clean)
		session.SetTitle(screen, clean)
	}
	session.SetMouseMode(screen, mouseEnabled, r.NeedsMouseMotion())
	r.LayoutAnchors(screen.Size())
	if options.OnReady != nil {
		options.OnReady(r)
	}
	done := make(chan struct{})
	requests := make(chan transport.AgentRequest, 4)
	var stop func()
	if options.SocketPath != "" {
		stop, err = transport.ServeAgent(options.SocketPath, requests, done)
		if err != nil {
			return err
		}
	}
	var (
		events   chan tcell.Event
		pumpQuit chan struct{}
		pumpDone chan struct{}
	)
	startPump := func() {
		if events != nil {
			return
		}
		evCh := make(chan tcell.Event, 32)
		qCh := make(chan struct{})
		dCh := make(chan struct{})
		events = evCh
		pumpQuit = qCh
		pumpDone = dCh
		go func() {
			defer close(dCh)
			screen.ChannelEvents(evCh, qCh)
		}()
	}
	stopPump := func() {
		if events == nil {
			return
		}
		close(pumpQuit)
		<-pumpDone
		events = nil
		pumpQuit = nil
		pumpDone = nil
	}
	defer func() {
		stopPump()
		close(done)
		if stop != nil {
			stop()
		}
	}()
	paste := false
	var pasted strings.Builder
	startPump()
	signals := make(chan os.Signal, 1)
	notifySignals(signals)
	defer signal.Stop(signals)
	diagnostic := ""
	pending := make(chan struct{}, 1)
	doReload := func() error {
		batch := newLuaSourceBatch(options, luaEnv)
		var source string
		if r.L != nil {
			if readSource == nil {
				return nil
			}
			var sourceErr error
			source, sourceErr = readSource(batch)
			if sourceErr != nil {
				if watcher != nil {
					watcher.record(batch.files, false)
				}
				return sourceErr
			}
		}
		candidate, loadErr := r.ReloadWithModules(source, "", batch.modules())
		committed := false
		defer func() {
			if !committed && candidate != nil {
				candidate.Close()
			}
		}()
		if loadErr == nil {
			candidate.LayoutAnchors(screen.Size())
			loadErr = batch.verify()
		}
		if watcher != nil {
			watcher.record(batch.files, loadErr == nil)
		}
		if loadErr != nil {
			return loadErr
		}
		previous := r
		cancelPendingPaste()
		attachRuntimeHandlers(candidate)
		candidate.TakeDevTools(r)
		r, committed = candidate, true
		previous.Close()
		diagnostic = ""
		if focusErr := r.FlushFocusEvents(); focusErr != nil {
			return fmt.Errorf("reload committed; focus callback: %w", focusErr)
		}
		return nil
	}
	hasEventHandler := options.OnEvent != nil || len(options.Middlewares) > 0
	eventHandler := buildEventHandler(options)
	shouldQuit := false
	dispatch := func() bool {
		altChanged := false
		if len(r.Events) > 0 {
			filtered := r.Events[:0]
			for _, event := range r.Events {
				switch event.Action {
				case "__alt_screen":
					if enter, ok := event.Payload.(bool); ok {
						r.AltScreen = enter
						r.Inline = !enter
						r.InvalidateScreen()
						screen.Sync()
						altChanged = true
					}
					continue
				case "__mouse_mode":
					if enabled, ok := event.Payload.(bool); ok {
						mouseEnabled = enabled
						r.SetMouseState(enabled)
						session.SetMouseMode(screen, mouseEnabled, r.NeedsMouseMotion())
						altChanged = true
					}
					continue
				case "__title":
					if title, ok := event.Payload.(string); ok {
						clean := terminal.SanitizeTitle(title)
						r.SetTitleState(clean)
						session.SetTitle(screen, clean)
						altChanged = true
					}
					continue
				}
				filtered = append(filtered, event)
			}
			r.Events = filtered
		}
		if !hasEventHandler {
			if options.SocketPath == "" {
				r.DrainEvents()
			}
			return altChanged
		}
		batch := r.DrainEvents()
		for _, event := range batch {
			if e := eventHandler(r, event); e != nil {
				if errors.Is(e, runtime.ErrQuit) {
					shouldQuit = true
				} else {
					diagnostic = e.Error()
				}
			}
		}
		if len(r.Events) != 0 {
			select {
			case pending <- struct{}{}:
			default:
			}
		}
		return altChanged || len(batch) != 0
	}
	if focusErr := r.FlushFocusEvents(); focusErr != nil {
		if errors.Is(focusErr, runtime.ErrQuit) {
			return nil
		}
		diagnostic = focusErr.Error()
	}
	dispatch()
	clk := core.ResolveTimerClock(options.Clock)
	var fileTicks <-chan time.Time
	if watcher != nil {
		fileTicker := clk.NewTicker(hotReloadInterval(options))
		defer fileTicker.Stop()
		fileTicks = fileTicker.C()
	}
	pollReload := func() bool {
		if !watcher.poll() {
			return false
		}
		reloadErr := doReload()
		if errors.Is(reloadErr, runtime.ErrQuit) {
			shouldQuit = true
		} else if reloadErr != nil {
			diagnostic = reloadErr.Error()
		}
		return true
	}
	if r.NeedsTick() {
		_ = r.Tick(clk.Now())
	}
	drawRuntime(options, screen, r, diagnostic)
	lastDraw := clk.Now()
	tickInterval := 16 * time.Millisecond
	if options.FPS > 0 && options.FPS <= 240 {
		tickInterval = time.Second / time.Duration(options.FPS)
	}
	var ticker core.Ticker
	var ticks <-chan time.Time
	defer func() {
		if ticker != nil {
			ticker.Stop()
		}
	}()
	pendingDraw := false
	var drawTimer core.Timer
	var drawTicks <-chan time.Time
	clearDrawTimer := func() {
		pendingDraw = false
		if drawTimer != nil {
			if !drawTimer.Stop() {
				select {
				case <-drawTimer.C():
				default:
				}
			}
			drawTimer = nil
			drawTicks = nil
		}
	}
	defer clearDrawTimer()
	var chordTimer core.Timer
	var chordTicks <-chan time.Time
	var chordScheduledDeadline time.Time
	clearChordTimer := func() {
		chordScheduledDeadline = time.Time{}
		if chordTimer != nil {
			if !chordTimer.Stop() {
				select {
				case <-chordTimer.C():
				default:
				}
			}
			chordTimer = nil
			chordTicks = nil
		}
	}
	defer clearChordTimer()
	syncChordTimer := func() bool {
		dl := r.ChordDeadline()
		if dl.IsZero() {
			clearChordTimer()
			return false
		}
		if d := dl.Sub(clk.Now()); d <= 0 {
			clearChordTimer()
			return r.ExpireChord(clk.Now())
		} else if !dl.Equal(chordScheduledDeadline) || chordTimer == nil {
			clearChordTimer()
			chordScheduledDeadline = dl
			chordTimer = clk.NewTimer(d)
			chordTicks = chordTimer.C()
		}
		return false
	}
	applyControl := func(msg ControlMsg) (quit bool, immediate bool, coalesced bool, ctrlErr error) {
		switch msg.Kind {
		case ControlQuit:
			if msg.Reply != nil {
				msg.Reply <- nil
			}
			return true, false, false, nil
		case ControlReload:
			ctrlErr = doReload()
			immediate = true
		case ControlAction:
			ctrlErr = r.Action(msg.Action, msg.Payload)
			if errors.Is(ctrlErr, runtime.ErrQuit) {
				shouldQuit = true
				ctrlErr = nil
			}
			if ctrlErr == nil {
				diagnostic = ""
			}
			immediate = true
		case ControlSet, ControlPatch:
			if msg.Kind == ControlSet {
				ctrlErr = r.Set(msg.Key, msg.Value)
			} else {
				ctrlErr = r.Patch(msg.ID, msg.Props)
			}
			if ctrlErr == nil {
				diagnostic = ""
				coalesced = true
			} else {
				immediate = true
			}
		case ControlAltScreen:
			r.AltScreen = msg.AltScreen
			r.Inline = !msg.AltScreen
			r.InvalidateScreen()
			screen.Sync()
			immediate = true
		case ControlSetMouse:
			mouseEnabled = msg.MouseEnabled
			r.SetMouseState(msg.MouseEnabled)
			session.SetMouseMode(screen, mouseEnabled, r.NeedsMouseMotion())
			immediate = true
		case ControlSetTitle:
			clean := terminal.SanitizeTitle(msg.Title)
			r.SetTitleState(clean)
			session.SetTitle(screen, clean)
			immediate = true
		case ControlRender:
			coalesced = true
		case ControlSync:
			select {
			case <-fileTicks:
				immediate = pollReload()
			default:
			}
			for drained := 0; drained < 32; drained++ {
				taskCh := r.TaskResults()
				if taskCh == nil {
					break
				}
				var gotTask bool
				select {
				case res := <-taskCh:
					gotTask = true
					if tErr := r.HandleTask(res); tErr != nil {
						if errors.Is(tErr, runtime.ErrQuit) {
							shouldQuit = true
						} else {
							diagnostic = tErr.Error()
							if ctrlErr == nil {
								ctrlErr = tErr
							}
						}
					}
					immediate = true
				default:
				}
				if !gotTask {
					break
				}
			}
			if ticks != nil {
				select {
				case <-ticks:
					if r.NeedsTick() {
						before := r.AnimationRevision
						if tErr := r.Tick(clk.Now()); tErr != nil {
							if ctrlErr == nil {
								ctrlErr = tErr
							}
						} else if before != r.AnimationRevision {
							immediate = true
						}
					}
				default:
				}
			}
			select {
			case res := <-pasteCh:
				if res.seq == pasteSeq {
					if pasteCancel != nil {
						pasteCancel()
						pasteCancel = nil
					}
					if res.err != nil {
						if !errors.Is(res.err, context.Canceled) {
							diagnostic = res.err.Error()
							if ctrlErr == nil {
								ctrlErr = res.err
							}
						}
					} else {
						var applied bool
						applied, err = r.ApplyGuardedPaste(res.gen, res.focusID, res.modalID, res.text)
						if applied && err == nil {
							diagnostic = ""
						}
						if applied || err != nil {
							immediate = true
						}
					}
				}
			default:
			}
			if syncChordTimer() {
				immediate = true
			}
			if dispatch() {
				immediate = true
			}
			if options.RenderWake != nil {
				select {
				case <-options.RenderWake:
					immediate = true
				default:
				}
			}
			if pendingDraw || immediate || coalesced {
				clearDrawTimer()
				session.SetMouseMode(screen, mouseEnabled, r.NeedsMouseMotion())
				drawRuntime(options, screen, r, diagnostic)
				lastDraw = clk.Now()
				immediate = false
				coalesced = false
			}
		}
		if msg.Reply != nil {
			msg.Reply <- ctrlErr
		}
		return false, immediate, coalesced, ctrlErr
	}
	scheduleCoalescedDraw := func() bool {
		elapsed := clk.Now().Sub(lastDraw)
		if elapsed >= tickInterval {
			return true
		}
		pendingDraw = true
		if drawTimer == nil {
			drawTimer = clk.NewTimer(tickInterval - elapsed)
			drawTicks = drawTimer.C()
		}
		return false
	}
	runSuspended := func(msg ControlMsg) (quit bool, deferred []ControlMsg, suspErr error) {
		finishErr := func(e error) {
			if msg.ExecDone != nil {
				msg.ExecDone(e)
			}
			if msg.Reply != nil {
				msg.Reply <- e
			}
		}
		if msg.Kind == ControlExec {
			if os.Getenv("LUGOTUI_SANDBOXED") == "1" {
				finishErr(ErrExecSandbox)
				return false, nil, ErrExecSandbox
			}
			if msg.ExecCmd == nil {
				errNil := errors.New("lugotui: nil exec command")
				finishErr(errNil)
				return false, nil, errNil
			}
		} else if msg.SuspendFn == nil {
			errNil := errors.New("lugotui: nil suspend function")
			finishErr(errNil)
			return false, nil, errNil
		}
		if msg.Ctx != nil && msg.Ctx.Err() != nil {
			ctxErr := msg.Ctx.Err()
			finishErr(ctxErr)
			return false, nil, ctxErr
		}
		if ticker != nil {
			ticker.Stop()
			ticker, ticks = nil, nil
		}
		clearDrawTimer()
		clearChordTimer()
		cancelPendingPaste()
		r.ResetChord()
		paste = false
		pasted.Reset()
		stopPump()

		if err := session.Suspend(screen); err != nil {
			_ = session.Resume(screen)
			r.InvalidateScreen()
			screen.Sync()
			startPump()
			finishErr(err)
			return false, nil, err
		}

		suspendCtx, cancelSuspend := context.WithCancel(loopCtx)
		var stopWatch func() bool
		if msg.Ctx != nil {
			stopWatch = context.AfterFunc(msg.Ctx, cancelSuspend)
		}

		type suspendResult struct {
			err error
		}
		resCh := make(chan suspendResult, 1)
		go func() {
			var workErr error
			defer func() {
				if rec := recover(); rec != nil {
					workErr = fmt.Errorf("%w: %v", ErrPanicRecovered, rec)
				}
				resCh <- suspendResult{err: workErr}
			}()
			if msg.Kind == ControlSuspend {
				workErr = msg.SuspendFn()
				return
			}
			cmd := msg.ExecCmd
			if cmd.Stdin == nil {
				cmd.Stdin = os.Stdin
			}
			if cmd.Stdout == nil {
				cmd.Stdout = os.Stdout
			}
			if cmd.Stderr == nil {
				cmd.Stderr = os.Stderr
			}
			if err := cmd.Start(); err != nil {
				workErr = err
				return
			}
			stopKill := context.AfterFunc(suspendCtx, func() {
				if cmd.Process != nil {
					_ = cmd.Process.Kill()
				}
			})
			workErr = cmd.Wait()
			stopKill()
		}()

		quitAfterResume := false
		var res suspendResult
	waitSuspend:
		for {
			select {
			case res = <-resCh:
				break waitSuspend
			case sig := <-signals:
				if !isResizeSignal(sig) {
					quitAfterResume = true
					cancelSuspend()
				}
			case extra := <-options.Control:
				switch extra.Kind {
				case ControlQuit:
					quitAfterResume = true
					cancelSuspend()
					if extra.Reply != nil {
						extra.Reply <- nil
					}
				case ControlSuspend, ControlExec:
					if extra.ExecDone != nil {
						extra.ExecDone(ErrAlreadySuspended)
					}
					if extra.Reply != nil {
						extra.Reply <- ErrAlreadySuspended
					}
				default:
					deferred = append(deferred, extra)
				}
			}
		}

		cancelSuspend()
		if stopWatch != nil {
			stopWatch()
		}

		resumeErr := session.Resume(screen)
		r.InvalidateScreen()
		screen.Sync()
		if resumeErr == nil && !quitAfterResume {
			if resizeErr := r.Resize(screen.Size()); resizeErr != nil {
				if errors.Is(resizeErr, runtime.ErrQuit) {
					quitAfterResume = true
				} else {
					diagnostic = resizeErr.Error()
				}
			}
		}
		startPump()

		finalErr := res.err
		if finalErr == nil && resumeErr != nil {
			finalErr = resumeErr
		}
		if msg.Ctx != nil && errors.Is(msg.Ctx.Err(), context.Canceled) && finalErr != nil {
			finalErr = msg.Ctx.Err()
		}
		finishErr(finalErr)
		return quitAfterResume, deferred, finalErr
	}
	drainOwnerSuspends := func() (quit bool, ran bool) {
		for len(ownerSuspends) > 0 {
			next := ownerSuspends[0]
			copy(ownerSuspends, ownerSuspends[1:])
			ownerSuspends[len(ownerSuspends)-1] = ControlMsg{}
			ownerSuspends = ownerSuspends[:len(ownerSuspends)-1]
			ran = true
			q, deferred, ctrlErr := runSuspended(next)
			if ctrlErr != nil && !errors.Is(ctrlErr, runtime.ErrQuit) {
				diagnostic = ctrlErr.Error()
			}
			if q {
				return true, ran
			}
			for _, d := range deferred {
				dq, _, _, derr := applyControl(d)
				if derr != nil {
					if errors.Is(derr, runtime.ErrQuit) {
						shouldQuit = true
					} else {
						diagnostic = derr.Error()
					}
				}
				if dq {
					return true, ran
				}
			}
			dispatch()
			if shouldQuit {
				return true, ran
			}
		}
		return false, ran
	}
	if q, ranSusp := drainOwnerSuspends(); q {
		return nil
	} else if ranSusp {
		drawRuntime(options, screen, r, diagnostic)
		lastDraw = clk.Now()
	}
	for {
		if r.NeedsTick() {
			if ticker == nil {
				ticker = clk.NewTicker(tickInterval)
				ticks = ticker.C()
			}
		} else if ticker != nil {
			ticker.Stop()
			ticker, ticks = nil, nil
		}
		if syncChordTimer() {
			drawRuntime(options, screen, r, diagnostic)
			lastDraw = r.Now()
		}
		session.SetMouseMode(screen, mouseEnabled, r.NeedsMouseMotion())
		revision, focus, hovered, previousDiagnostic := r.Revision, r.Focus, r.HoveredID(), diagnostic
		redraw := false
		err = nil
		select {
		case sig := <-signals:
			if isResizeSignal(sig) {
				r.InvalidateScreen()
				screen.Sync()
				err = r.Resize(screen.Size())
				redraw = true
			} else {
				return nil
			}
		case <-fileTicks:
			redraw = pollReload()
		case <-ticks:
			if r.NeedsTick() {
				before := r.AnimationRevision
				err = r.Tick(clk.Now())
				redraw = before != r.AnimationRevision
			}
		case <-drawTicks:
			drawTimer = nil
			drawTicks = nil
			if pendingDraw {
				redraw = true
			}
		case <-chordTicks:
			chordTimer = nil
			chordTicks = nil
			chordScheduledDeadline = time.Time{}
			if r.ExpireChord(r.Now()) {
				redraw = true
			}
		case <-pending:
		case <-options.RenderWake:
			if scheduleCoalescedDraw() {
				redraw = true
			}
		case res := <-pasteCh:
			if res.seq == pasteSeq {
				if pasteCancel != nil {
					pasteCancel()
					pasteCancel = nil
				}
				if res.err != nil {
					if !errors.Is(res.err, context.Canceled) {
						diagnostic = res.err.Error()
					}
				} else {
					var applied bool
					applied, err = r.ApplyGuardedPaste(res.gen, res.focusID, res.modalID, res.text)
					if applied && err == nil {
						diagnostic = ""
					}
					if applied || err != nil {
						redraw = true
					}
				}
			}
		case result := <-r.TaskResults():
			err = r.HandleTask(result)
		case msg := <-options.Control:
			const maxControlBatch = 32
			var immediate, coalesced bool
		drainLoop:
			for processed := 0; processed < maxControlBatch; processed++ {
				if msg.Kind == ControlSuspend || msg.Kind == ControlExec {
					q, deferred, ctrlErr := runSuspended(msg)
					if ctrlErr != nil {
						err = ctrlErr
					}
					if q {
						return nil
					}
					for _, d := range deferred {
						dq, dimm, dcoal, derr := applyControl(d)
						if derr != nil {
							err = derr
						}
						immediate = immediate || dimm
						coalesced = coalesced || dcoal
						if dq {
							return nil
						}
					}
					immediate = true
					break drainLoop
				}
				q, imm, coal, ctrlErr := applyControl(msg)
				if ctrlErr != nil {
					err = ctrlErr
				}
				immediate = immediate || imm
				coalesced = coalesced || coal
				if q {
					if pendingDraw || immediate || coalesced {
						clearDrawTimer()
						drawRuntime(options, screen, r, diagnostic)
					}
					return nil
				}
				if msg.Kind == ControlAction || len(ownerSuspends) > 0 {
					break drainLoop
				}
				if processed+1 >= maxControlBatch {
					break drainLoop
				}
				select {
				case msg = <-options.Control:
				default:
					break drainLoop
				}
			}
			if immediate {
				redraw = true
			} else if coalesced {
				if scheduleCoalescedDraw() {
					redraw = true
				}
			}
		case request := <-requests:
			var queued []runtime.HostEvent
			if hasEventHandler {
				queued, r.Events = r.Events, nil
			}
			reply := r.AgentReply(request.Data)
			if hasEventHandler {
				if batch := r.DrainEvents(); len(batch) > 0 {
					var reqErr error
					for _, ev := range batch {
						if e := eventHandler(r, ev); e != nil {
							if errors.Is(e, runtime.ErrQuit) {
								shouldQuit = true
							} else {
								diagnostic = e.Error()
								if reqErr == nil {
									reqErr = e
								}
							}
						}
					}
					if reqErr != nil {
						reply = protocol.ReplyError(reqErr)
					} else {
						reply = protocol.ReplyRevision(r.Revision)
					}
					redraw = true
				}
				r.Events = append(queued, r.Events...)
			}
			request.Reply <- reply
		case event := <-events:
			if event == nil {
				return nil
			}
			err = nil
			userAction := false
			if e, ok := event.(*tcell.EventPaste); ok {
				if e.Start() {
					cancelPendingPaste()
					paste = true
					pasted.Reset()
					continue
				}
				paste = false
				text := pasted.String()
				pasted.Reset()
				if r.DevToolsOpen() || options.InputFilter != nil && options.InputFilter(event) == nil {
					continue
				}
				userAction = true
				err = r.Paste(text)
			} else {
				if !paste && options.InputFilter != nil && !r.DevToolsCaptures(event) {
					event = options.InputFilter(event)
					if event == nil {
						continue
					}
				}
				switch e := event.(type) {
				case *tcell.EventKey:
					if paste {
						if !r.DevToolsOpen() && pasted.Len() < 1<<20 {
							switch e.Key() {
							case tcell.KeyRune:
								pasted.WriteRune(e.Rune())
							case tcell.KeyEnter:
								pasted.WriteByte('\n')
							case tcell.KeyTab:
								pasted.WriteByte('\t')
							}
						}
						continue
					}
					if bindings[normalizeKey(e.Name())] == "quit" {
						return nil
					}
					if bindings[normalizeKey(e.Name())] == "reload" {
						err = doReload()
					} else {
						wasInspecting := r.DevToolsOpen()
						err = r.Key(e)
						isInspecting := r.DevToolsOpen()
						if isInspecting && !wasInspecting {
							cancelPendingPaste()
						}
						userAction = !wasInspecting && !isInspecting
					}
				case *tcell.EventMouse:
					if paste {
						continue
					}
					if r.BlockDevToolsMouse(e) {
						continue
					}
					userAction = true
					err = r.Mouse(e)
				case *tcell.EventResize:
					r.InvalidateScreen()
					screen.Sync()
					err = r.Resize(screen.Size())
				case *tcell.EventFocus:
					focused := e.Focused
					r.SetWindowFocused(focused)
					if options.OnFocus != nil {
						err = options.OnFocus(r, focused)
					}
					act := "window_focus"
					if !focused {
						act = "window_blur"
					}
					if err == nil && r.HasAction(act) {
						err = r.Action(act, map[string]any{"focused": focused})
					}
				}
			}
			if userAction && err == nil {
				diagnostic = ""
			}
			redraw = true
		}
		if err != nil {
			if errors.Is(err, runtime.ErrQuit) {
				shouldQuit = true
			} else {
				diagnostic = err.Error()
			}
		}
		called := dispatch()
		if shouldQuit {
			return nil
		}
		if q, ranSusp := drainOwnerSuspends(); q {
			return nil
		} else if ranSusp {
			redraw = true
		}
		if redraw || called || (!pendingDraw && (revision != r.Revision || focus != r.Focus || hovered != r.HoveredID())) || previousDiagnostic != diagnostic {
			clearDrawTimer()
			session.SetMouseMode(screen, mouseEnabled, r.NeedsMouseMotion())
			drawRuntime(options, screen, r, diagnostic)
			lastDraw = clk.Now()
		}
	}
}

func normalizeKey(name string) string {
	if start := strings.Index(name, "Rune["); start >= 0 {
		return strings.ReplaceAll(name[:start], "-", "+") + name[start:]
	}
	return strings.ReplaceAll(name, "-", "+")
}

func parseDevToolsKey(options Options, reserved map[string]string) (terminal.KeySpec, error) {
	if !options.DevTools {
		return terminal.KeySpec{}, nil
	}
	if err := runtime.ValidateDevModelPaths(options.DevToolsModelPaths); err != nil {
		return terminal.KeySpec{}, err
	}
	name := options.DevToolsKey
	if name == "" {
		name = "F12"
	}
	key := terminal.ParseKeySpec(name)
	label := key.Canonical()
	if label == "" {
		return terminal.KeySpec{}, errors.New("DevTools requires a single valid toggle key")
	}
	for other := range reserved {
		if terminal.ParseKeySpec(other).Canonical() == label {
			return terminal.KeySpec{}, errors.New("DevTools toggle conflicts with a reserved key")
		}
	}
	return key, nil
}

func reservedKeys(keys *ReservedKeys) (map[string]string, error) {
	if keys == nil {
		d := DefaultReservedKeys()
		keys = &d
	}
	bindings := make(map[string]string)
	for _, group := range []struct {
		action string
		names  []string
	}{{"quit", keys.Quit}, {"reload", keys.Reload}} {
		for _, name := range group.names {
			normalized := normalizeKey(name)
			if !validKeyName(name) {
				return nil, fmt.Errorf("unknown reserved key %q", name)
			}
			if previous := bindings[normalized]; previous != "" {
				return nil, fmt.Errorf("duplicate reserved key %q (%s/%s)", name, previous, group.action)
			}
			bindings[normalized] = group.action
		}
	}
	return bindings, nil
}

var knownKeyNames = sync.OnceValue(func() map[string]bool {
	mods := []tcell.ModMask{tcell.ModShift, tcell.ModCtrl, tcell.ModAlt, tcell.ModMeta, tcell.ModHyper}
	combos := 1 << len(mods)
	set := make(map[string]bool, combos*len(tcell.KeyNames))
	for bits := 0; bits < combos; bits++ {
		var modifiers tcell.ModMask
		for i, flag := range mods {
			if bits&(1<<i) != 0 {
				modifiers |= flag
			}
		}
		for key := range tcell.KeyNames {
			set[normalizeKey(tcell.NewEventKey(key, 0, modifiers).Name())] = true
		}
	}
	return set
})

func validKeyName(name string) bool {
	name = normalizeKey(name)
	name = strings.ReplaceAll(name, "Super+", "Meta+")
	if knownKeyNames()[name] {
		return true
	}
	if start := strings.Index(name, "Rune["); start >= 0 && strings.HasSuffix(name, "]") {
		runes := []rune(name[start+5 : len(name)-1])
		if len(runes) == 1 {
			mods := []tcell.ModMask{tcell.ModShift, tcell.ModCtrl, tcell.ModAlt, tcell.ModMeta, tcell.ModHyper}
			combos := 1 << len(mods)
			for bits := 0; bits < combos; bits++ {
				var modifiers tcell.ModMask
				for i, flag := range mods {
					if bits&(1<<i) != 0 {
						modifiers |= flag
					}
				}
				if normalizeKey(tcell.NewEventKey(tcell.KeyRune, runes[0], modifiers).Name()) == name {
					return true
				}
			}
		}
	}
	return false
}
