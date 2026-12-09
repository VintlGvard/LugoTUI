package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

type mockSyncTty struct {
	buf bytes.Buffer
}

func (m *mockSyncTty) Start() error        { return nil }
func (m *mockSyncTty) Stop() error         { return nil }
func (m *mockSyncTty) Drain() error        { return nil }
func (m *mockSyncTty) NotifyResize(func()) {}
func (m *mockSyncTty) WindowSize() (tcell.WindowSize, error) {
	return tcell.WindowSize{Width: 20, Height: 4}, nil
}
func (m *mockSyncTty) Read([]byte) (int, error) { return 0, nil }
func (m *mockSyncTty) Write(p []byte) (int, error) {
	return m.buf.Write(p)
}
func (m *mockSyncTty) Close() error { return nil }

type mockSyncScreen struct {
	tcell.Screen
	tty       *mockSyncTty
	shows     int
	panicShow bool
}

func newMockSyncScreen(t *testing.T) (*mockSyncScreen, *mockSyncTty) {
	t.Helper()
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(20, 4)
	t.Cleanup(sim.Fini)
	tty := &mockSyncTty{}
	return &mockSyncScreen{Screen: sim, tty: tty}, tty
}

func (s *mockSyncScreen) Tty() (tcell.Tty, bool) {
	return s.tty, s.tty != nil
}

func (s *mockSyncScreen) Show() {
	s.tty.buf.WriteString("|SHOW|")
	s.shows++
	if s.panicShow {
		panic("boom during show")
	}
	s.Screen.Show()
}

func TestSynchronizedOutputDECGatingAndPanicSafety(t *testing.T) {
	scr, tty := newMockSyncScreen(t)
	var cb CellBuffer

	curX := 0
	customCur := widgets.Custom(func(c terminal.Canvas) {
		c.Print(0, 0, "fixed")
		if cc, ok := c.(terminal.CursorCanvas); ok {
			cc.SetCursor(curX, 0)
		}
	}).SetID("cur").Focusable(true).Size(10, 1)

	root := widgets.Column(
		widgets.Text("hello").SetID("lbl"),
		customCur,
	).SetID("root")
	layout.Layout(root, 20, 4)
	ctx := widgets.Context{
		Root:  root,
		Focus: "cur",
		Theme: core.DefaultTheme(),
		Capabilities: terminal.CapabilityProfile{
			Known:      true,
			Colors:     256,
			SyncOutput: true,
		},
	}

	Draw(&ctx, &cb, scr, 20, 4, "")
	want := terminal.SyncOutputBegin + "|SHOW|" + terminal.SyncOutputEnd
	if tty.buf.String() != want {
		t.Fatalf("frame 1 tty output = %q, want %q", tty.buf.String(), want)
	}

	tty.buf.Reset()
	Draw(&ctx, &cb, scr, 20, 4, "")
	if tty.buf.Len() != 0 || scr.shows != 1 {
		t.Fatalf("identical frame should emit nothing and skip Show: buf=%q shows=%d", tty.buf.String(), scr.shows)
	}

	tty.buf.Reset()
	curX = 3
	Draw(&ctx, &cb, scr, 20, 4, "")
	if strings.Contains(tty.buf.String(), terminal.SyncOutputBegin) || strings.Contains(tty.buf.String(), terminal.SyncOutputEnd) {
		t.Fatalf("cursor-only change without cell diff must not emit DEC 2026: %q", tty.buf.String())
	}
	if scr.shows != 2 {
		t.Fatalf("expected Show on cursor change, got shows=%d", scr.shows)
	}

	tty.buf.Reset()
	ctx.Inline = true
	widgets.FindNode(root, "lbl").Text("inline-change")
	Draw(&ctx, &cb, scr, 20, 4, "")
	if strings.Contains(tty.buf.String(), terminal.SyncOutputBegin) {
		t.Fatalf("inline mode must not emit DEC 2026: %q", tty.buf.String())
	}

	tty.buf.Reset()
	ctx.Inline = false
	ctx.Capabilities.SyncOutput = false
	widgets.FindNode(root, "lbl").Text("unsupported-cap")
	Draw(&ctx, &cb, scr, 20, 4, "")
	if strings.Contains(tty.buf.String(), terminal.SyncOutputBegin) {
		t.Fatalf("unsupported SyncOutput must not emit DEC 2026: %q", tty.buf.String())
	}

	tty.buf.Reset()
	ctx.Capabilities.SyncOutput = true
	scr.panicShow = true
	widgets.FindNode(root, "lbl").Text("panic-frame")
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic from Show")
			}
		}()
		Draw(&ctx, &cb, scr, 20, 4, "")
	}()
	if !strings.HasSuffix(tty.buf.String(), terminal.SyncOutputEnd) {
		t.Fatalf("expected closing DEC 2026 end sequence on panic, got %q", tty.buf.String())
	}

	tty.buf.Reset()
	scr.panicShow = false
	ledger := terminal.SessionLedger{SyncOutputEnabled: true}
	ledger.Restore(scr)
	if !strings.Contains(tty.buf.String(), terminal.SyncOutputEnd) {
		t.Fatalf("SessionLedger.Restore must emit closing DEC 2026 sequence, got %q", tty.buf.String())
	}
}
