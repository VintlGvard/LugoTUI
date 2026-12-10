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

type fakeCapScreen struct {
	tcell.Screen
	colors int
	chars  string
	hasTty bool
}

func (f fakeCapScreen) Colors() int          { return f.colors }
func (f fakeCapScreen) CharacterSet() string { return f.chars }
func (f fakeCapScreen) Tty() (tcell.Tty, bool) {
	return nil, f.hasTty
}

func envLookup(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestCapabilitiesEnvAndColorDegradation(t *testing.T) {
	kitty := DetectCapabilitiesWithEnv(fakeCapScreen{colors: 1 << 24, chars: "UTF-8", hasTty: true}, envLookup(map[string]string{
		"TERM":      "xterm-kitty",
		"COLORTERM": "truecolor",
	}))
	if !kitty.TrueColor || !kitty.SyncOutput || !kitty.UnderlineStyle || !kitty.Hyperlinks || !kitty.CursorStyle || kitty.NoColor {
		t.Fatalf("unexpected kitty capabilities: %+v", kitty)
	}

	tmuxed := DetectCapabilitiesWithEnv(fakeCapScreen{colors: 256, chars: "UTF-8", hasTty: true}, envLookup(map[string]string{
		"TERM": "xterm-kitty",
		"TMUX": "/tmp/tmux-1000/default,1,0",
	}))
	if tmuxed.SyncOutput {
		t.Fatalf("expected SyncOutput conservative false inside tmux, got %+v", tmuxed)
	}

	dumb := DetectCapabilitiesWithEnv(fakeCapScreen{colors: 8, chars: "US-ASCII", hasTty: true}, envLookup(map[string]string{
		"TERM": "dumb",
	}))
	if dumb.SyncOutput || dumb.UnderlineStyle || dumb.Hyperlinks || dumb.CursorStyle || dumb.Colors != 0 || dumb.UTF8 {
		t.Fatalf("unexpected dumb terminal capabilities: %+v", dumb)
	}

	noColorProf := DetectCapabilitiesWithEnv(fakeCapScreen{colors: 1 << 24, chars: "UTF-8", hasTty: true}, envLookup(map[string]string{
		"TERM":     "xterm-256color",
		"NO_COLOR": "1",
	}))
	if !noColorProf.NoColor || noColorProf.TrueColor || noColorProf.Colors != 0 {
		t.Fatalf("unexpected NO_COLOR profile: %+v", noColorProf)
	}

	if c := ResolveColor("#123456", noColorProf); c != tcell.ColorDefault {
		t.Fatalf("NO_COLOR ResolveColor = %v, want ColorDefault", c)
	}
	if c := ResolveColor("reset", DefaultCapabilities()); c != tcell.ColorReset {
		t.Fatalf("reset ResolveColor = %v, want ColorReset", c)
	}

	tcProf := CapabilityProfile{Known: true, Colors: 1 << 24, TrueColor: true, UnderlineStyle: true, Hyperlinks: true}
	if c := ResolveColor("#f80", tcProf); c != tcell.NewRGBColor(0xff, 0x88, 0x00) {
		t.Fatalf("truecolor #f80 = %v, want #ff8800", c)
	}
	if c := ResolveColor("rgb(10, 20, 30)", tcProf); c != tcell.NewRGBColor(10, 20, 30) {
		t.Fatalf("truecolor rgb(...) = %v", c)
	}

	p256 := CapabilityProfile{Known: true, Colors: 256}
	c256 := ResolveColor("#ff8800", p256)
	if c256.IsRGB() || !c256.Valid() {
		t.Fatalf("expected 256-palette quantized color, got %v", c256)
	}

	p16 := CapabilityProfile{Known: true, Colors: 16}
	c16 := ResolveColor("#ff0000", p16)
	if c16.IsRGB() || c16 != tcell.PaletteColor(9) {
		t.Fatalf("expected 16-color red palette(9), got %v", c16)
	}

	cUnk := ResolveColor("#00ff00", UnknownCapabilities())
	if cUnk.IsRGB() || cUnk != tcell.PaletteColor(10) {
		t.Fatalf("unknown capability should degrade to 16-color green palette(10), got %v", cUnk)
	}

	st := core.NewStyle().FG("#ff8800").UnderlineStyle(core.UnderlineCurly).UnderlineColor("#00ff00").URL("https://example.com")
	degraded := ApplyStyle(tcell.StyleDefault, st, CapabilityProfile{Known: true, Colors: 16})
	_, _, attrs := degraded.Decompose()
	if attrs&tcell.AttrUnderline == 0 || degraded.GetUnderlineStyle() != tcell.UnderlineStyleSolid {
		t.Fatalf("expected curly underline fallback to solid when UnderlineStyle=false, got style=%v attrs=%v", degraded.GetUnderlineStyle(), attrs)
	}
	if degraded.GetUnderlineColor() != tcell.ColorDefault {
		t.Fatalf("expected underline color stripped when UnderlineStyle=false, got %v", degraded.GetUnderlineColor())
	}
}

type titleFocusSpyScreen struct {
	tcell.SimulationScreen
	titles      []string
	focusStates []bool
}

func (s *titleFocusSpyScreen) SetTitle(title string) {
	s.titles = append(s.titles, title)
	s.SimulationScreen.SetTitle(title)
}

func (s *titleFocusSpyScreen) EnableFocus() {
	s.focusStates = append(s.focusStates, true)
	s.SimulationScreen.EnableFocus()
}

func (s *titleFocusSpyScreen) DisableFocus() {
	s.focusStates = append(s.focusStates, false)
	s.SimulationScreen.DisableFocus()
}

func TestSanitizeTitleAndFocusTitleLedger(t *testing.T) {
	if got := SanitizeTitle("Hello\x1b]0;injected\x07\x1b[31m\n\r\t\x7f World"); got != "Hello World" {
		t.Fatalf("SanitizeTitle = %q, want %q", got, "Hello World")
	}
	if got := SanitizeTitle(string([]byte{'A', 0xff, 'B', 0xc2, 0x9b, 'C'})); got != "ABC" {
		t.Fatalf("SanitizeTitle invalid utf8/C1 = %q, want %q", got, "ABC")
	}
	long := strings.Repeat("я", 200)
	trimmed := SanitizeTitle(long)
	if len(trimmed) > maxTitleBytes || !strings.HasPrefix(long, trimmed) {
		t.Fatalf("unexpected truncated len=%d", len(trimmed))
	}
	if strings.ContainsRune(trimmed, '\ufffd') {
		t.Fatalf("truncated title split multi-byte rune: %q", trimmed)
	}

	spy := &titleFocusSpyScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
	if err := spy.Init(); err != nil {
		t.Fatal(err)
	}
	var ledger SessionLedger
	ledger.Start(spy, true, true, true)
	ledger.SetFocusReporting(spy, true)
	ledger.SetTitle(spy, "App\x1b[2J Title")
	if ledger.Title != "App Title" || !ledger.FocusEnabled {
		t.Fatalf("unexpected ledger after Start/SetTitle: %+v", ledger)
	}
	if err := ledger.Suspend(spy); err != nil {
		t.Fatal(err)
	}
	if err := ledger.Resume(spy); err != nil {
		t.Fatal(err)
	}
	ledger.Restore(spy)
	if len(spy.focusStates) != 4 || !spy.focusStates[0] || spy.focusStates[1] || !spy.focusStates[2] || spy.focusStates[3] {
		t.Fatalf("unexpected focus state transitions: %v", spy.focusStates)
	}
	if len(spy.titles) != 2 || spy.titles[0] != "App Title" || spy.titles[1] != "App Title" {
		t.Fatalf("unexpected titles across suspend/resume: %v", spy.titles)
	}
}
