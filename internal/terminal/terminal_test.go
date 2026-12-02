package terminal

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/gdamore/tcell/v2"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestOSC52ClipboardAndThemeStyle(t *testing.T) {
	var buf bytes.Buffer
	cb := NewOSC52Clipboard(&buf)
	if err := cb.Write("hello"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "\x1b]52;c;aGVsbG8=\x07") {
		t.Fatalf("unexpected OSC52 sequence: %q", buf.String())
	}
	got, err := cb.Read()
	if err != nil || got != "hello" {
		t.Fatalf("Read = (%q, %v), want (hello, nil)", got, err)
	}

	failCB := NewOSC52Clipboard(nil)
	if err := failCB.Write("initial"); err != nil {
		t.Fatal(err)
	}
	failCB.out = failingWriter{}
	if err := failCB.Write("broken"); err == nil {
		t.Fatal("expected write error")
	}
	if got, _ := failCB.Read(); got != "initial" {
		t.Fatalf("failed write should preserve cached text %q, got %q", "initial", got)
	}

	st := ResolveThemeStyle(core.Theme{}, "red", "", true, true)
	fg, bg, attrs := st.Decompose()
	if fg != tcell.GetColor("red") || bg != tcell.GetColor(core.DefaultTheme().Background) || attrs&tcell.AttrBold == 0 {
		t.Fatalf("unexpected resolved style: fg=%v bg=%v attrs=%v", fg, bg, attrs)
	}

	tokens := ResolveThemeTokens(core.TokyoNightTheme())
	if tokens.BorderForeground != core.TokyoNightTheme().Foreground || tokens.AccentForeground != core.TokyoNightTheme().FocusForeground {
		t.Fatalf("unexpected resolved theme tokens: %+v", tokens)
	}
}

func TestCapabilitiesAndSessionLedgerRestore(t *testing.T) {
	if unk := UnknownCapabilities(); unk.Known || !unk.UTF8 {
		t.Fatalf("unexpected unknown profile: %+v", unk)
	}
	if def := DefaultCapabilities(); !def.Known || !def.OSC52 || def.Colors != 256 {
		t.Fatalf("unexpected default profile: %+v", def)
	}
	if nilCap := DetectCapabilities(nil); nilCap.Known {
		t.Fatalf("expected nil screen capabilities unknown: %+v", nilCap)
	}

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	prof := DetectCapabilities(sim)
	if !prof.Known || !prof.UTF8 {
		t.Fatalf("unexpected simulation capabilities: %+v", prof)
	}

	var ledger SessionLedger
	ledger.Start(sim, true, true, true)
	if !ledger.MouseEnabled || !ledger.PasteEnabled || !ledger.AltScreen {
		t.Fatalf("session ledger start state wrong: %+v", ledger)
	}
	ledger.Restore(sim)
	ledger.Restore(sim)
	if !ledger.Restored || ledger.RestoreCalls != 1 {
		t.Fatalf("expected idempotent single Restore, got %+v", ledger)
	}
}
