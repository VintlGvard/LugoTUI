package tuitest

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

type fakeTestClipboard struct {
	mu   sync.Mutex
	text string
}

func (c *fakeTestClipboard) Read() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.text, nil
}

func (c *fakeTestClipboard) Write(text string) error {
	c.mu.Lock()
	c.text = text
	c.mu.Unlock()
	return nil
}

func waitUntil(t *testing.T, p *Pilot, msg string, cond func() bool) {
	t.Helper()
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for !cond() {
		select {
		case <-deadline.C:
			t.Fatal(msg)
		default:
			runtime.Gosched()
			p.Drain()
		}
	}
}

func TestPilotVirtualClockTimerSpinnerDebounceIdleAndChords(t *testing.T) {
	var timeouts atomic.Int32
	var firedChords atomic.Int32
	var debouncedCount atomic.Int32

	clk := tui.NewVirtualClock(time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC))
	pilot := New(t,
		WithSize(50, 10),
		WithClock(clk),
		WithLeader("ctrl+x", 400*time.Millisecond),
		WithFPS(50),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			return tui.Column(
				tui.Textf("Debounced=%s Timeout=%d", rt.String("debounced", "none"), timeouts.Load()).SetID("status"),
				tui.Spinner().Preset("line").Interval(100).Running(rt.Bool("spin", true)).SetID("spin"),
				tui.Timer(300).Interval(100).OnTimeout("timed_out").Running(true).SetID("tm"),
				tui.Button("Trigger", "trigger").SetID("btn"),
			).SetID("root").Key("leader k", "chord_hit")
		}),
		WithInitialData(map[string]any{"spin": true}),
		WithAction("timed_out", func(rt *tui.Runtime, _ any) error {
			timeouts.Add(1)
			return rt.Set("spin", false)
		}),
		WithAction("chord_hit", func(_ *tui.Runtime, _ any) error {
			firedChords.Add(1)
			return nil
		}),
		WithAction("trigger", func(rt *tui.Runtime, _ any) error {
			return rt.StageEffect(tui.Effect{
				Name:   "search",
				Action: "search_done",
				Delay:  250 * time.Millisecond,
				Work: func(ctx context.Context) (map[string]any, error) {
					return map[string]any{"q": "ok"}, nil
				},
			})
		}),
		WithAction("search_done", func(rt *tui.Runtime, payload any) error {
			debouncedCount.Add(1)
			m, _ := payload.(map[string]any)
			q, _ := m["q"].(string)
			return rt.Set("debounced", q)
		}),
	)

	pilot.AssertFocus("tm")
	pilot.AssertVisible("btn")

	pilot.Press("leader")
	if got := pilot.PendingChord(); got == "" {
		t.Fatal("expected PendingChord after leader key")
	}
	pilot.Advance(500 * time.Millisecond)
	if got := pilot.PendingChord(); got != "" {
		t.Fatalf("expected chord expired after Advance, got %q", got)
	}
	if firedChords.Load() != 0 {
		t.Fatalf("expected timed-out chord not to fire, got %d", firedChords.Load())
	}

	pilot.Press("ctrl+x k")
	if firedChords.Load() != 1 {
		t.Fatalf("expected chord count=1, got %d", firedChords.Load())
	}

	if timeouts.Load() != 1 {
		t.Fatalf("expected timer timeout after 500ms, got %d", timeouts.Load())
	}
	pilot.AssertContains("Timeout=1")

	pilot.Click("btn")
	pilot.Advance(100 * time.Millisecond)
	if debouncedCount.Load() != 0 {
		t.Fatalf("debounced task fired too early at 100ms")
	}
	pilot.Advance(200 * time.Millisecond)
	waitUntil(t, pilot, "expected debounced task fired after total 300ms", func() bool {
		return debouncedCount.Load() == 1
	})
	pilot.Drain()
	pilot.AssertContains("Debounced=ok")

	idleDraws := pilot.DrawCount()
	pilot.Advance(5 * time.Second)
	if got := pilot.DrawCount(); got != idleDraws {
		t.Fatalf("expected zero draws during idle Advance, before=%d after=%d", idleDraws, got)
	}
}

func TestPilotPasteResizeHoverScrollSelectionAndFocusBlur(t *testing.T) {
	clip := &fakeTestClipboard{text: "async-📋"}
	var hoveredLog []string
	var mu sync.Mutex
	var lastFocused atomic.Bool
	lastFocused.Store(true)

	pilot := New(t,
		WithSize(44, 8),
		WithClipboard(clip),
		WithCopyOnSelect(true),
		WithTitle("Gate\x1b]0;bad\x07App"),
		WithView(tui.Column(
			tui.Text("Copy Мир 🌍").SetID("sel").Selectable(true).CopyOnSelect(true),
			tui.Input("").SetID("inp").Prop("cursor_style", tui.CursorBar).Prop("cursor_mode", "blink"),
			tui.Button("HoverMe", "noop").SetID("btn").HoverBG("#224466").OnHoverFunc(func() {
				mu.Lock()
				hoveredLog = append(hoveredLog, "hover")
				mu.Unlock()
			}).OnLeaveFunc(func() {
				mu.Lock()
				hoveredLog = append(hoveredLog, "leave")
				mu.Unlock()
			}),
			tui.List("a", "b", "c", "d", "e").SetID("lst").Height(2),
		).SetID("root")),
		WithOnEvent(func(_ *tui.Runtime, ev tui.HostEvent) error {
			return nil
		}),
		WithAction("window_blur", func(_ *tui.Runtime, _ any) error {
			lastFocused.Store(false)
			return nil
		}),
		WithAction("window_focus", func(_ *tui.Runtime, _ any) error {
			lastFocused.Store(true)
			return nil
		}),
	)

	if pilot.Title() != "GateApp" {
		t.Fatalf("expected sanitized title GateApp, got %q", pilot.Title())
	}
	pilot.AssertFocus("inp")

	pilot.Paste("Привет 🌍")
	pilot.AssertContains("Привет 🌍")

	pilot.Press("ctrl+v")
	waitUntil(t, pilot, "async paste did not land in input", func() bool {
		return strings.Contains(pilot.Text(), "Привет 🌍async-📋")
	})

	pilot.Hover("btn")
	if pilot.Hovered() != "btn" {
		t.Fatalf("expected Hovered=btn, got %q", pilot.Hovered())
	}
	pilot.HoverAt(0, 0)
	mu.Lock()
	gotHover := append([]string(nil), hoveredLog...)
	mu.Unlock()
	if len(gotHover) != 2 || gotHover[0] != "hover" || gotHover[1] != "leave" {
		t.Fatalf("unexpected hover log: %v", gotHover)
	}

	bSel, ok := pilot.Bounds("sel")
	if !ok || !pilot.Visible("sel") {
		t.Fatalf("expected sel bounds")
	}
	pilot.Drag(bSel.X+5, bSel.Y, bSel.X+11, bSel.Y)
	copied, _ := clip.Read()
	if copied != "Мир 🌍" {
		t.Fatalf("expected drag CopyOnSelect %q, got %q", "Мир 🌍", copied)
	}

	pilot.Scroll("lst", 2)
	pilot.AssertContains("c")

	pilot.Resize(60, 12)
	w, h := pilot.Size()
	if w != 60 || h != 12 {
		t.Fatalf("expected resized 60x12, got %dx%d", w, h)
	}

	pilot.FocusWindow(false)
	if lastFocused.Load() {
		t.Fatal("expected window_blur")
	}
	drawsAtBlur := pilot.DrawCount()
	pilot.Advance(2 * time.Second)
	if pilot.DrawCount() != drawsAtBlur {
		t.Fatalf("expected paused cursor blink (no ticks) while blurred, draws %d -> %d", drawsAtBlur, pilot.DrawCount())
	}
	pilot.FocusWindow(true)
	if !lastFocused.Load() {
		t.Fatal("expected window_focus")
	}
}

func TestPilotIntegrationModesAndExamples(t *testing.T) {
	t.Run("retained", func(t *testing.T) {
		p := New(t,
			WithSize(30, 5),
			WithView(tui.Column(
				tui.Text("Retained").SetID("lbl"),
				tui.Button("OK", "hit").SetID("btn"),
			).SetID("root")),
			WithAction("hit", func(rt *tui.Runtime, _ any) error {
				return rt.Patch("lbl", map[string]any{"text": "Clicked"})
			}),
		)
		p.Click("btn")
		p.AssertContains("Clicked")
	})

	t.Run("view_func", func(t *testing.T) {
		p := New(t,
			WithSize(30, 5),
			WithState("n", 1),
			WithViewFunc(func(rt *tui.Runtime) *tui.Node {
				return tui.Column(
					tui.Textf("Count=%d", rt.Int("n")).SetID("cnt"),
					tui.Button("Add", "add").SetID("add"),
				).SetID("root")
			}),
			WithAction("add", func(rt *tui.Runtime, _ any) error {
				return rt.AddInt("n", 1)
			}),
		)
		p.Click("add")
		p.AssertContains("Count=2")
	})

	t.Run("lua_source", func(t *testing.T) {
		luaSrc := `local ui = require('ui')
return {
			view = ui.column{id="root", ui.text{id="t", text="LuaInit"}, ui.button{id="b", text="Go", on_click="go"}},
			actions = { go = function() ui.patch("t", {text = "LuaUpdated"}) end }
		}`
		p := New(t, WithSize(30, 5), WithSource(luaSrc))
		p.AssertContains("LuaInit")
		p.Click("b")
		p.AssertContains("LuaUpdated")
	})

	t.Run("lua_app_file", func(t *testing.T) {
		appPath := filepath.Join(t.TempDir(), "app.lua")
		luaSrc := `local ui = require('ui')
return {
			view = ui.column{id="root", ui.text{id="t", text="FileReady"}, ui.button{id="b", text="Next", on_click="next"}},
			actions = { next = function() ui.patch("t", {text = "FileDone"}) end }
		}`
		if err := os.WriteFile(appPath, []byte(luaSrc), 0o600); err != nil {
			t.Fatal(err)
		}
		p := New(t, WithSize(30, 5), WithAppFile(appPath))
		p.AssertContains("FileReady")
		p.Click("b")
		p.AssertContains("FileDone")
	})

	t.Run("new_program_factory", func(t *testing.T) {
		p := New(t,
			WithSize(30, 5),
			WithProgramFactory(func(harnessOpts ...tui.Option) *tui.Program {
				opts := append([]tui.Option{
					tui.WithView(tui.Column(
						tui.Text("Factory").SetID("lbl"),
						tui.Button("Quit", "exit").SetID("q"),
					).SetID("root")),
					tui.WithAction("exit", func(_ *tui.Runtime, _ any) error {
						return tui.ErrQuit
					}),
				}, harnessOpts...)
				return tui.NewProgram(opts...)
			}),
		)
		p.AssertContains("Factory")
		p.Click("q")
		if err := p.Wait(); err != nil {
			t.Fatalf("expected clean ErrQuit exit, got %v", err)
		}
	})
}

func TestPilotGoldenPlainStyledCRLFNormalizationAndDiagnostics(t *testing.T) {
	p := New(t,
		WithSize(24, 4),
		WithTheme(tui.TokyoNightTheme()),
		WithView(tui.Column(
			tui.Text("Привет 🌍").SetID("hi").Bold(true).Underline(true).FG("#7aa2f7"),
			tui.Text("Status: OK").SetID("st").BG("#1f2335").FG("#9ece6a"),
		).SetID("root")),
	)

	c, ok := p.Cell(0, 0)
	if !ok || c.Rune != 'П' || c.Attrs&tcell.AttrBold == 0 || c.Attrs&tcell.AttrUnderline == 0 {
		t.Fatalf("unexpected cell (0,0): %+v ok=%v", c, ok)
	}
	wide, ok := p.Cell(7, 0)
	if !ok || wide.Rune != '🌍' || wide.Width != 2 {
		t.Fatalf("expected wide emoji at (7,0), got %+v ok=%v", wide, ok)
	}

	p.AssertGolden("pilot_sample")
	p.AssertGoldenStyled("pilot_sample")

	crlfDir := t.TempDir()
	crlfContent := strings.ReplaceAll(p.Text(), "\n", "\r\n") + "\r\n"
	if err := os.WriteFile(filepath.Join(crlfDir, "crlf.golden"), []byte(crlfContent), 0o600); err != nil {
		t.Fatal(err)
	}
	p.AssertGoldenWithOptions("crlf", GoldenOptions{Dir: crlfDir})

	diag := compareGoldenText("sample.golden", "alpha\nbeta gamma\nomega", "alpha\nbeta delta\nomega")
	if !strings.Contains(diag, "line 2, column 6") || !strings.Contains(diag, "-update-golden") {
		t.Fatalf("expected diagnostic with line/column and flag hint, got:\n%s", diag)
	}
}
