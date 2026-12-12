package tuitest

import (
	"bytes"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func TestLugoCapabilitiesPoC(t *testing.T) {
	clock := tui.NewVirtualClock(time.Time{})
	clip := &fakeTestClipboard{}
	var customClicks atomic.Int32
	var execCalls atomic.Int32
	var stream tui.MarkdownStream
	_ = stream.Append("## PoC\nReady with **LUGO-01..11**.")
	doc, err := stream.Document(tui.MarkdownOptions{Width: 40})
	if err != nil {
		t.Fatal(err)
	}

	bindings := []tui.KeyBinding{
		tui.NewKeyBinding([]string{"F2"}, "open_palette", "Open palette"),
		tui.NewKeyBinding([]string{"F3 o"}, "open_modal", "Open modal"),
		tui.NewKeyBinding([]string{"F4"}, "run_exec", "Run child"),
	}

	p := New(
		t,
		WithSize(96, 26),
		WithClock(clock),
		WithClipboard(clip),
		WithReservedKeys(tui.AppReservedKeys()),
		WithKeyBindings(bindings...),
		WithViewFunc(func(rt *tui.Runtime) *tui.Node {
			surface := rt.Memo("poc-surface", func() *tui.Node {
				return tui.Column(
					tui.Text("LUGO-01..11 PoC").Style(tui.NewStyle().Bold(true).FG("#90d6c9")),
					tui.RichView(doc).SetID("md").Height(3),
					tui.DiffView("--- a/f\n+++ b/f\n@@ -1 +1 @@\n-old\n+new\n").SetID("diff").Height(5),
				).Border(true).BorderTop().BorderBottom()
			})
			canvasNode := tui.Custom(func(c tui.Canvas) {
				c.Print(0, 0, "custom-canvas", tcell.StyleDefault)
				if cur, ok := c.(tui.CursorCanvas); ok {
					cur.SetCursor(6, 0)
					cur.SetCursorStyle(tui.CursorBar)
				}
			}).SetID("custom").Focusable(true).Size(16, 1).HoverBG("#204254").
				OnMouse("custom_mouse")

			children := []*tui.Node{
				surface,
				canvasNode,
				tui.Textarea("draft", "Write...").SetID("composer").WordWrap(true).AutoHeight(true).MinHeight(1).MaxHeight(3),
				tui.CommandPalette("palette", bindings...).OnClose("close_palette").CloseOnBackdrop(true).Hidden(!rt.Bool("palette_open")),
			}
			if rt.Bool("modal_open") {
				var inner []*tui.Node
				inner = append(inner, tui.Button("Confirm", "open_confirm").SetID("m1_btn").AutoFocus())
				if rt.Bool("confirm_open") {
					inner = append(inner, tui.ConfirmDialog("confirm", "Confirm", "Proceed?", "close_confirm", "close_confirm").
						AnchorTo("m1_btn", tui.AnchorBelow).Backdrop("scrim").CloseOnBackdrop(true).ZIndex(1))
				}
				children = append(children, tui.Dialog("m1", "Primary", tui.Column(inner...)).OnClose("close_modal").CloseOnBackdrop(true))
			}
			return tui.Column(children...).SetID("root")
		}),
		WithAction("open_palette", func(rt *tui.Runtime, _ any) error { return rt.Set("palette_open", true) }),
		WithAction("close_palette", func(rt *tui.Runtime, _ any) error { return rt.Set("palette_open", false) }),
		WithAction("open_modal", func(rt *tui.Runtime, _ any) error { return rt.Set("modal_open", true) }),
		WithAction("close_modal", func(rt *tui.Runtime, _ any) error {
			return rt.Batch(func() error {
				_ = rt.Set("confirm_open", false)
				return rt.Set("modal_open", false)
			})
		}),
		WithAction("open_confirm", func(rt *tui.Runtime, _ any) error { return rt.Set("confirm_open", true) }),
		WithAction("close_confirm", func(rt *tui.Runtime, _ any) error { return rt.Set("confirm_open", false) }),
		WithAction("custom_mouse", func(_ *tui.Runtime, ev any) error {
			if m, ok := ev.(map[string]any); ok && m["action"] == "press" {
				customClicks.Add(1)
			}
			return nil
		}),
		WithAction("run_exec", func(rt *tui.Runtime, _ any) error {
			var out bytes.Buffer
			cmd := exec.Command("true")
			cmd.Stdout, cmd.Stderr = &out, &out
			return rt.Exec(cmd, func(err error) {
				if err == nil {
					execCalls.Add(1)
				}
			})
		}),
	)

	p.AssertContains("LUGO-01..11 PoC")
	p.AssertContains("custom-canvas")
	p.Hover("custom")
	p.Click("custom")
	p.AssertFocus("custom")
	if customClicks.Load() != 1 {
		t.Fatalf("custom mouse clicks = %d, want 1", customClicks.Load())
	}

	p.Click("composer")
	p.Paste("hello-clipboard")
	p.Press("Ctrl+A", "Ctrl+C")
	if got, err := clip.Read(); err != nil || got != "hello-clipboard" {
		t.Fatalf("clipboard copy = %q (%v)", got, err)
	}

	p.Press("F2")
	p.AssertVisible("palette")
	p.Press("Escape")
	p.AssertHidden("palette")
	p.AssertFocus("composer")

	p.Press("F3")
	if got := p.PendingChord(); got != "f3" {
		t.Fatalf("pending chord = %q, want f3", got)
	}
	p.Press("o")
	p.AssertVisible("m1")
	p.AssertFocus("m1_btn")
	p.Press("Enter")
	p.AssertVisible("confirm")
	p.Press("Escape")
	p.AssertHidden("confirm")
	p.AssertFocus("m1_btn")
	p.Press("Escape")
	p.AssertHidden("m1")
	p.AssertFocus("composer")

	if err := p.Screen().PostEvent(tcell.NewEventKey(tcell.KeyF4, 0, tcell.ModNone)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for execCalls.Load() == 0 && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if execCalls.Load() != 1 {
		t.Fatalf("execCalls = %d, want 1", execCalls.Load())
	}
	if !strings.Contains(p.Text(), "new") {
		t.Fatal("diff output missing")
	}
}
