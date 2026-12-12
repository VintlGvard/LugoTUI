package tuitest

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

type barrierEvent struct {
	tcell.EventTime
	done chan struct{}
}

type nodeSnapshot struct {
	rect    tui.Rect
	clip    tui.Rect
	visible bool
}

type CellSnapshot struct {
	Rune     rune
	Comb     []rune
	CombText string
	Style    tcell.Style
	FG       tcell.Color
	BG       tcell.Color
	Attrs    tcell.AttrMask
	Width    int
}

type frameSnapshot struct {
	width        int
	height       int
	cells        []CellSnapshot
	focus        string
	hovered      string
	pendingChord string
	title        string
	revision     uint64
	selection    tui.SelectionState
	nodes        map[string]nodeSnapshot
}

type Pilot struct {
	t          testing.TB
	sim        tcell.SimulationScreen
	clock      *tui.VirtualClock
	program    *tui.Program
	leaderKey  string
	runErr     error
	errCh      chan error
	waitOnce   sync.Once
	closeOnce  sync.Once
	drawCount  atomic.Int64
	snapshotMu sync.RWMutex
	snapshot   frameSnapshot
}

func New(t testing.TB, opts ...Option) *Pilot {
	t.Helper()
	cfg := config{
		width:  80,
		height: 24,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.width <= 0 {
		cfg.width = 80
	}
	if cfg.height <= 0 {
		cfg.height = 24
	}
	clk := cfg.clock
	if clk == nil {
		clk = tui.NewVirtualClock(time.Time{})
	}

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatalf("tuitest: SimulationScreen.Init: %v", err)
	}
	sim.SetSize(cfg.width, cfg.height)

	p := &Pilot{
		t:         t,
		sim:       sim,
		clock:     clk,
		leaderKey: cfg.leaderKey,
		errCh:     make(chan error, 1),
	}

	var userOpts tui.Options
	for _, po := range cfg.programOpts {
		if po != nil {
			po(&userOpts)
		}
	}
	userInputFilter := userOpts.InputFilter
	userRenderer := userOpts.Renderer
	userOnReady := userOpts.OnReady

	harnessOpts := make([]tui.Option, 0, 24)
	if cfg.view != nil {
		harnessOpts = append(harnessOpts, tui.WithView(cfg.view))
	}
	if cfg.viewFunc != nil {
		harnessOpts = append(harnessOpts, tui.WithViewFunc(cfg.viewFunc))
	}
	if cfg.source != "" {
		harnessOpts = append(harnessOpts, tui.WithSource(cfg.source))
	}
	if cfg.appFile != "" {
		harnessOpts = append(harnessOpts, tui.WithAppFile(cfg.appFile))
	}
	if len(cfg.initialData) > 0 {
		harnessOpts = append(harnessOpts, tui.WithInitialData(cfg.initialData))
	}
	if len(cfg.actions) > 0 {
		harnessOpts = append(harnessOpts, tui.WithHandlers(cfg.actions))
	}
	if cfg.onEvent != nil {
		harnessOpts = append(harnessOpts, tui.WithOnEvent(cfg.onEvent))
	}
	if cfg.theme != (tui.Theme{}) {
		harnessOpts = append(harnessOpts, tui.WithTheme(cfg.theme))
	}
	if cfg.clipboard != nil {
		harnessOpts = append(harnessOpts, tui.WithClipboard(cfg.clipboard))
	}
	if cfg.leaderKey != "" || cfg.leaderTimeout > 0 {
		harnessOpts = append(harnessOpts, tui.WithLeader(cfg.leaderKey, cfg.leaderTimeout))
	}
	if len(cfg.keyBindings) > 0 {
		harnessOpts = append(harnessOpts, tui.WithKeyBindings(cfg.keyBindings...))
	}
	if cfg.reservedKeys != nil {
		harnessOpts = append(harnessOpts, tui.WithReservedKeys(*cfg.reservedKeys))
	}
	if cfg.copyOnSelect != nil {
		harnessOpts = append(harnessOpts, tui.WithCopyOnSelect(*cfg.copyOnSelect))
	}
	if cfg.title != "" {
		harnessOpts = append(harnessOpts, tui.WithTitle(cfg.title))
	}
	if cfg.fps > 0 {
		harnessOpts = append(harnessOpts, tui.WithFPS(cfg.fps))
	}
	if cfg.mouse != nil {
		harnessOpts = append(harnessOpts, tui.WithMouse(*cfg.mouse))
	}
	if cfg.paste != nil {
		harnessOpts = append(harnessOpts, tui.WithPaste(*cfg.paste))
	}
	if cfg.altScreen != nil {
		harnessOpts = append(harnessOpts, tui.WithAltScreen(*cfg.altScreen))
	}
	if cfg.inline {
		harnessOpts = append(harnessOpts, tui.WithInline(cfg.inlineHeight))
	}
	harnessOpts = append(harnessOpts, cfg.programOpts...)

	readyCh := make(chan struct{})
	firstDrawCh := make(chan struct{})
	var readyOnce, drawOnce sync.Once

	harnessOpts = append(harnessOpts,
		tui.WithScreen(pilotScreen{sim}),
		tui.WithClock(clk),
		tui.WithInputFilter(func(ev tcell.Event) tcell.Event {
			if b, ok := ev.(*barrierEvent); ok {
				close(b.done)
				return nil
			}
			if userInputFilter != nil {
				return userInputFilter(ev)
			}
			return ev
		}),
		tui.WithRendererFunc(func(screen tcell.Screen, rt *tui.Runtime, diagnostic string) {
			if userRenderer != nil {
				userRenderer.Draw(screen, rt, diagnostic)
			} else {
				rt.Draw(screen, diagnostic)
			}
			p.captureFrame(screen, rt)
			p.drawCount.Add(1)
			drawOnce.Do(func() { close(firstDrawCh) })
		}),
		tui.WithOnReady(func(rt *tui.Runtime) {
			if userOnReady != nil {
				userOnReady(rt)
			}
			readyOnce.Do(func() { close(readyCh) })
		}),
	)

	if cfg.programFactory != nil {
		p.program = cfg.programFactory(harnessOpts...)
	} else {
		p.program = tui.NewProgram(harnessOpts...)
	}

	go func() {
		err := p.program.Run()
		p.errCh <- err
	}()

	waitInitial := func(ch <-chan struct{}, label string) {
		t.Helper()
		select {
		case <-ch:
		case err := <-p.errCh:
			p.errCh <- err
			sim.Fini()
			t.Fatalf("tuitest: Program.Run exited before %s: %v", label, err)
		case <-time.After(5 * time.Second):
			p.Close()
			t.Fatalf("tuitest: timed out waiting for %s", label)
		}
	}

	waitInitial(readyCh, "ready")
	waitInitial(firstDrawCh, "initial draw")
	p.Drain()

	t.Cleanup(p.Close)
	return p
}

func (p *Pilot) captureFrame(screen tcell.Screen, rt *tui.Runtime) {
	sim, ok := screen.(tcell.SimulationScreen)
	if !ok {
		sim = p.sim
	}
	simCells, w, h := sim.GetContents()
	cells := make([]CellSnapshot, len(simCells))
	for i, c := range simCells {
		var ch rune
		var comb []rune
		if len(c.Runes) > 0 {
			ch = c.Runes[0]
			if len(c.Runes) > 1 {
				comb = append([]rune(nil), c.Runes[1:]...)
			}
		}
		fg, bg, attrs := c.Style.Decompose()
		width := 1
		if ch != 0 {
			width = uniseg.StringWidth(string(c.Runes))
			if width <= 0 {
				width = 1
			}
		}
		cells[i] = CellSnapshot{
			Rune:     ch,
			Comb:     comb,
			CombText: string(comb),
			Style:    c.Style,
			FG:       fg,
			BG:       bg,
			Attrs:    attrs,
			Width:    width,
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if idx >= len(cells) {
				continue
			}
			if cells[idx].Width == 2 && x+1 < w {
				nextIdx := idx + 1
				if nextIdx >= len(cells) {
					continue
				}
				if cells[nextIdx].Rune != 0 && cells[nextIdx].Rune != ' ' {
					lead := cells[idx]
					cells[nextIdx] = CellSnapshot{Style: lead.Style, FG: lead.FG, BG: lead.BG, Attrs: lead.Attrs}
				}
				cells[nextIdx].Width = 0
				x++
			}
		}
	}

	nodes := map[string]nodeSnapshot{}
	if root := rt.Root(); root != nil {
		var walk func(n *tui.Node, ancestorHidden bool)
		walk = func(n *tui.Node, ancestorHidden bool) {
			if n == nil {
				return
			}
			hidden, _ := n.Props["hidden"].(bool)
			curHidden := ancestorHidden || hidden
			if n.ID != "" {
				nodes[n.ID] = nodeSnapshot{
					rect:    n.Rect,
					clip:    n.Clip,
					visible: !curHidden && n.Clip.W > 0 && n.Clip.H > 0,
				}
			}
			for _, child := range n.Children {
				walk(child, curHidden)
			}
		}
		walk(root, false)
	}

	snap := frameSnapshot{
		width:        w,
		height:       h,
		cells:        cells,
		focus:        rt.Focus(),
		hovered:      rt.HoveredID(),
		pendingChord: rt.PendingChord(),
		title:        rt.Title(),
		revision:     rt.Revision(),
		selection:    rt.Selection(),
		nodes:        nodes,
	}

	p.snapshotMu.Lock()
	p.snapshot = snap
	p.snapshotMu.Unlock()
}

func (p *Pilot) Program() *tui.Program          { return p.program }
func (p *Pilot) Clock() *tui.VirtualClock       { return p.clock }
func (p *Pilot) Screen() tcell.SimulationScreen { return p.sim }
func (p *Pilot) DrawCount() int64               { return p.drawCount.Load() }

func (p *Pilot) Drain() {
	p.t.Helper()
	if p == nil || p.program == nil {
		return
	}
	select {
	case <-p.program.Done():
		return
	default:
	}
	b := &barrierEvent{done: make(chan struct{})}
	if err := p.sim.PostEvent(b); err != nil {
		select {
		case <-p.program.Done():
			return
		default:
			p.t.Fatalf("tuitest: enqueue barrier: %v", err)
		}
	}
	select {
	case <-b.done:
	case <-p.program.Done():
		return
	case <-time.After(5 * time.Second):
		p.t.Fatalf("tuitest: timed out waiting for event pump barrier")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.program.SyncContext(ctx); err != nil {
		select {
		case <-p.program.Done():
			return
		default:
			p.t.Fatalf("tuitest: Sync failed: %v", err)
		}
	}
}

func (p *Pilot) Wait() error {
	p.waitOnce.Do(func() {
		if p.program != nil {
			<-p.program.Done()
		}
		select {
		case p.runErr = <-p.errCh:
		default:
		}
	})
	return p.runErr
}

func (p *Pilot) Close() {
	if p == nil {
		return
	}
	p.closeOnce.Do(func() {
		if p.program != nil {
			p.program.Quit()
			select {
			case <-p.program.Done():
			case <-time.After(5 * time.Second):
				p.t.Errorf("tuitest: timed out waiting for Program shutdown")
			}
			_ = p.Wait()
		}
	})
}
