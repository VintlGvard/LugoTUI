package tuitest

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

const markdownGateSource = "# Status\n\nRead **界** and [docs][ref].\n\nname | value\n:--- | ---:\nα | 42\n\n" +
	"```go\nvar answer = 42\n```\n\n[ref]: https://example.org\n\nWaiting"

func TestPilotMarkdownGateGoLua(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	for _, mode := range []string{"Go", "Lua"} {
		t.Run(mode, func(t *testing.T) {
			clock := tui.NewVirtualClock(time.Time{})
			clip := &fakeTestClipboard{}
			options := []Option{WithSize(36, 7), WithClock(clock), WithClipboard(clip),
				WithReservedKeys(tui.AppReservedKeys())}
			options = append(options, markdownGateOptions(t, mode)...)
			p := New(t, options...)
			p.AssertContains("Waiting")
			p.Press("Home")
			p.AssertGoldenStyled("markdown_stream")
			p.Drag(0, 0, 6, 0)
			before := p.Selection()
			if before.Empty() {
				t.Fatal("markdown heading was not selected")
			}
			for i := range 60 {
				chunk := fmt.Sprintf("\n\n### event-%02d\n", i)
				if err := p.Program().Send("chunk", map[string]any{"text": chunk}); err != nil {
					t.Fatal(err)
				}
				p.Advance(time.Second / time.Duration(30+(i%2)*30))
				switch i {
				case 8:
					p.Resize(30, 8)
				case 16:
					if p.Selection().Range != before.Range || p.Selection().Empty() {
						t.Fatalf("stream/resize moved selection: %+v", p.Selection())
					}
					p.Press("Ctrl+C")
					if got, err := clip.Read(); err != nil || got != "Status" {
						t.Fatalf("selected copy = %q, %v", got, err)
					}
					p.Press("F2")
					p.AssertFocus("dialog_ok")
				case 24:
					p.Resize(40, 8)
					p.Press("Esc")
					p.AssertFocus("md")
				}
			}
			if !strings.HasPrefix(p.Line(0), "Status") {
				t.Fatalf("backlog shifted reading position: %s", p.Text())
			}
			p.Press("End")
			p.AssertContains("event-59")
			if err := p.Program().Send("chunk", map[string]any{"text": "\n\n**Latest**\n"}); err != nil {
				t.Fatal(err)
			}
			p.Advance(time.Second / 60)
			p.AssertContains("Latest")
			p.Press("F4")
			p.AssertContains("Latest")
		})
	}
}

func markdownGateOptions(t *testing.T, mode string) []Option {
	t.Helper()
	if mode == "Lua" {
		return []Option{WithSource(`local stream = ui.markdown_stream(` + luaLong(markdownGateSource) + `)
return {view=ui.column {
  ui.viewport{id="md", document=stream:document(), grow=1, soft_wrap=true, sticky_bottom=true,
    auto_focus=true, keymap={F2="open",F4="finish"}},
  ui.panel{id="dialog", title="Stream", modal=true, position="absolute", left=2, top=1, width=17, height=4,
    layer="dialog", hidden=true, on_close="close", ui.button{id="dialog_ok", text="OK", auto_focus=true}}
}, actions={
  chunk=function(event) stream:append(event.text); ui.patch("md", {document=stream:document()}) end,
  open=function() ui.patch("dialog", {hidden=false}) end,
  close=function() ui.patch("dialog", {hidden=true}) end,
  finish=function() stream:finalize(); ui.patch("md", {document=stream:document()}) end
}}`)}
	}
	var stream tui.MarkdownStream
	if err := stream.SetText(markdownGateSource); err != nil {
		t.Fatal(err)
	}
	doc, err := stream.Document()
	if err != nil {
		t.Fatal(err)
	}
	publish := func(rt *tui.Runtime) error {
		doc, err := stream.Document()
		if err != nil {
			return err
		}
		return rt.Patch("md", map[string]any{"document": doc})
	}
	return []Option{WithView(tui.Column(
		tui.RichView(doc).SetID("md").Grow(1).SoftWrap(true).StickyBottom(true).AutoFocus().Key("F2", "open").Key("F4", "finish"),
		tui.Modal("dialog", "Stream", tui.Button("OK").SetID("dialog_ok").AutoFocus()).Absolute(2, 1).
			Size(17, 4).Layer(tui.LayerDialog).Hidden(true).OnClose("close"),
	)), WithHandlers(map[string]tui.ActionHandler{
		"open":  func(rt *tui.Runtime, _ any) error { return rt.Patch("dialog", map[string]any{"hidden": false}) },
		"close": func(rt *tui.Runtime, _ any) error { return rt.Patch("dialog", map[string]any{"hidden": true}) },
		"chunk": func(rt *tui.Runtime, event any) error {
			if err := stream.Append(event.(map[string]any)["text"].(string)); err != nil {
				return err
			}
			return publish(rt)
		},
		"finish": func(rt *tui.Runtime, _ any) error {
			if err := stream.Finalize(); err != nil {
				return err
			}
			return publish(rt)
		},
	})}
}

func luaLong(value string) string { return "[=[" + value + "]=]" }

func TestPilotMarkdownBlocksInVirtualList(t *testing.T) {
	var stream tui.MarkdownStream
	if err := stream.SetText("# row-01\n\n# row-02\n\n# row-03\n\n# row-04\n\n# row-05\n"); err != nil {
		t.Fatal(err)
	}
	list := tui.VirtualList(stream.BlockCount()-1, func(index, width int) *tui.Node {
		block, err := stream.Block(index, tui.MarkdownOptions{Width: width})
		if err != nil {
			return tui.Text(err.Error())
		}
		return tui.Text(block.Document.PlainText()).Height(1)
	}).SetID("rows").ItemHeight(1).StickyBottom(true).Key("F1", "grow")
	next := 6
	p := New(t, WithSize(19, 3), WithClock(tui.NewVirtualClock(time.Time{})), WithView(list),
		WithAction("grow", func(rt *tui.Runtime, _ any) error {
			if err := stream.Append(fmt.Sprintf("\n# row-%02d\n", next)); err != nil {
				return err
			}
			next++
			return rt.Patch("rows", map[string]any{"count": stream.BlockCount() - 1})
		}))
	p.AssertContains("row-04")
	p.ScrollAt(0, 0, -1)
	p.Press("F1")
	if !strings.HasPrefix(p.Line(0), "row-01") {
		t.Fatalf("append shifted the visible virtual anchor: %s", p.Text())
	}
	p.Resize(15, 3)
	p.Press("End", "F1")
	p.AssertContains("row-06")
}
