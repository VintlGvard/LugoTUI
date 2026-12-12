package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	lugo "github.com/VintlGvard/LugoTUI"
)

var chatTheme = lugo.Theme{
	Foreground:         "#e2e8f0",
	Background:         "#0f172a",
	PanelBackground:    "#162033",
	ElevatedBackground: "#1e293b",
	BorderForeground:   "#475569",
	FocusForeground:    "#38bdf8",
	AccentForeground:   "#38bdf8",
	MutedForeground:    "#94a3b8",
	SuccessForeground:  "#34d399",
	WarningForeground:  "#fbbf24",
}

const initialTranscript = "# LugoTUI Offline Chat\n\n" +
	"No network or API keys required. Send any prompt to preview **MarkdownStream**, " +
	"fenced code highlighting, sticky scrolling, and a multiline composer.\n\n" +
	"Try asking for a `reactive` counter, `layout`, or `ipc` example.\n"

func buildReplyChunks(prompt string) []string {
	lower := strings.ToLower(prompt)
	title := "Reactive View Pattern"
	summary := "LugoTUI derives the UI tree from model state with `WithViewFunc` and `Runtime.Batch`."
	code := "```go\nlugo.QuickViewFunc(func(rt *lugo.Runtime) *lugo.Node {\n" +
		"\treturn lugo.Column(\n" +
		"\t\tlugo.Textf(\"Count: %d\", rt.Int(\"count\")).Bold(true),\n" +
		"\t\tlugo.Button(\"Increment\").OnClickErr(func() error {\n" +
		"\t\t\treturn rt.AddInt(\"count\", 1)\n" +
		"\t\t}),\n" +
		"\t)\n" +
		"}, nil)\n```\n"
	if strings.Contains(lower, "ipc") || strings.Contains(lower, "socket") {
		title = "Local Agent IPC"
		summary = "Enable `--socket` for local JSON Lines snapshots, actions, and read-only metrics."
		code = "```json\n{\"method\":\"snapshot\"}\n{\"method\":\"message\",\"action\":\"send\",\"payload\":{\"text\":\"hello\"}}\n```\n"
	} else if strings.Contains(lower, "layout") || strings.Contains(lower, "grid") {
		title = "Flex & Grid Layout"
		summary = "Combine `Row`, `Column`, `Grid`, and `Split` in the same declarative tree."
		code = "```go\nlugo.Grid(\n" +
			"\tlugo.Panel(\"Left\", lugo.Text(\"Navigation\")),\n" +
			"\tlugo.Panel(\"Right\", lugo.Text(\"Content\")),\n" +
			").GridColumns(24, \"1fr\").Gap(1)\n```\n"
	}
	return []string{
		fmt.Sprintf("### %s\n\n", title),
		summary + "\n\n",
		"- Streams chunks incrementally via `MarkdownStream.Append`\n",
		"- Highlights fenced code blocks with zero network calls\n\n",
		code,
	}
}

type chatController struct {
	transcript strings.Builder
	stream     lugo.MarkdownStream
	chunks     []string
	step       int
	streaming  bool
	doc        lugo.StyledDocument
}

func newChatController() (*chatController, error) {
	c := &chatController{}
	if err := c.resetDoc(initialTranscript); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *chatController) resetDoc(text string) error {
	c.transcript.Reset()
	c.transcript.WriteString(text)
	c.chunks = nil
	c.step = 0
	c.streaming = false
	if err := c.stream.SetText(c.transcript.String()); err != nil {
		return err
	}
	if err := c.stream.Finalize(); err != nil {
		return err
	}
	doc, err := c.stream.Document(lugo.MarkdownOptions{Theme: chatTheme})
	if err != nil {
		return err
	}
	c.doc = doc
	return nil
}

func (c *chatController) send(rt *lugo.Runtime, _ any) error {
	if c.streaming {
		return rt.Set("status", "Wait for current response to finish")
	}
	prompt := strings.TrimSpace(rt.String("draft"))
	if prompt == "" {
		return rt.Set("status", "Enter a prompt first")
	}
	if err := rt.Set("draft", ""); err != nil {
		return err
	}
	c.transcript.WriteString("\n---\n\n**You:** " + prompt + "\n\n")
	if err := c.stream.SetText(c.transcript.String()); err != nil {
		return err
	}
	doc, err := c.stream.Document(lugo.MarkdownOptions{Theme: chatTheme})
	if err != nil {
		return err
	}
	c.doc = doc
	c.chunks = buildReplyChunks(prompt)
	c.step = 0
	c.streaming = true
	if err := rt.Set("streaming", true); err != nil {
		return err
	}
	if err := rt.Set("stream_step", 0); err != nil {
		return err
	}
	if err := rt.ScrollToBottom("transcript"); err != nil {
		return err
	}
	return rt.Set("status", "Streaming local response…")
}

func (c *chatController) tick(rt *lugo.Runtime, _ any) error {
	if !c.streaming || c.step >= len(c.chunks) {
		return nil
	}
	chunk := c.chunks[c.step]
	c.transcript.WriteString(chunk)
	if err := c.stream.Append(chunk); err != nil {
		return err
	}
	c.step++
	done := c.step >= len(c.chunks)
	if done {
		if err := c.stream.Finalize(); err != nil {
			return err
		}
		c.streaming = false
		if err := rt.Set("streaming", false); err != nil {
			return err
		}
		if err := rt.Set("status", "Ready"); err != nil {
			return err
		}
	}
	doc, err := c.stream.Document(lugo.MarkdownOptions{Theme: chatTheme})
	if err != nil {
		return err
	}
	c.doc = doc
	return rt.Set("stream_step", c.step)
}

func (c *chatController) clear(rt *lugo.Runtime, _ any) error {
	if err := c.resetDoc(initialTranscript); err != nil {
		return err
	}
	if err := rt.Set("streaming", false); err != nil {
		return err
	}
	if err := rt.Set("stream_step", 0); err != nil {
		return err
	}
	if err := rt.ScrollToBottom("transcript"); err != nil {
		return err
	}
	return rt.Set("status", "Transcript cleared")
}

func newChatProgram(extra ...lugo.Option) (*lugo.Program, error) {
	chat, err := newChatController()
	if err != nil {
		return nil, err
	}
	opts := []lugo.Option{
		lugo.WithTheme(chatTheme),
		lugo.WithTitle("LugoTUI AI Chat (Offline)"),
		lugo.WithMouse(true),
		lugo.WithPaste(true),
		lugo.WithReservedKeys(lugo.AppReservedKeys()),
		lugo.WithKeyBindings(
			lugo.NewKeyBinding([]string{"Ctrl+L"}, "clear_chat", "Clear transcript"),
		),
		lugo.WithInitialData(map[string]any{
			"status":      "Ready",
			"streaming":   false,
			"stream_step": 0,
		}),
		lugo.WithHandlers(map[string]lugo.ActionHandler{
			"send":        chat.send,
			"stream_tick": chat.tick,
			"clear_chat":  chat.clear,
		}),
		lugo.WithViewFunc(func(rt *lugo.Runtime) *lugo.Node {
			streaming := rt.Bool("streaming")
			step := rt.Int("stream_step")
			badgeText := "IDLE"
			badgeKind := "info"
			if streaming {
				badgeText = "STREAMING"
				badgeKind = "warn"
			}
			header := lugo.Row(
				lugo.Text("LUGOTUI AI CHAT").Bold(true).FG("#38bdf8").Grow(1),
				lugo.Badge("OFFLINE", "success"),
				lugo.Badge(badgeText, badgeKind),
			).Height(1).Gap(1).BG("#162033")

			transcript := lugo.Panel("Conversation",
				lugo.RichView(chat.doc).SetID("transcript").Grow(1).
					SoftWrap(true).StickyBottom(true).ShowScrollbar(true),
			).BorderStyle("rounded").Grow(1)

			composer := lugo.Panel("Composer",
				lugo.Textarea("draft", "Ask anything (offline simulated stream)…").
					SetID("draft").AutoFocus().WordWrap(true).
					SubmitOnEnter(true).OnSubmit("send").
					AutoHeight(true).MinHeight(1).MaxHeight(4).
					BG("#162033"),
			).BorderStyle("rounded")

			footer := lugo.Row(
				lugo.Text(rt.String("status", "Ready")).SetID("status").Grow(1).Wrap(false).FG("#94a3b8"),
				lugo.If(streaming, lugo.Timer(75, "stream_tick").
					SetID(fmt.Sprintf("stream-timer-%d", step)).
					Prop("format", "compact").Interval(75).Width(5).FG("#fbbf24")),
				lugo.Text("Enter Send · Ctrl+J Newline · Ctrl+L Clear · Ctrl+Q Quit").FG("#64748b"),
			).Height(1).Gap(2)

			return lugo.Column(header, transcript, composer, footer).SetID("chat-root").Padding(1).Gap(1)
		}),
	}
	return lugo.NewProgram(append(opts, extra...)...), nil
}

func main() {
	check := flag.Bool("check", false, "validate without a terminal")
	flag.Parse()
	var extra []lugo.Option
	if *check {
		extra = append(extra, lugo.WithCheck())
	}
	program, err := newChatProgram(extra...)
	if err != nil {
		log.Fatal(err)
	}
	if err := program.Run(); err != nil {
		log.Fatal(err)
	}
}
