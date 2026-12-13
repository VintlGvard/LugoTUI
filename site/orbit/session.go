package main

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/examples/orbit/scene"
	"github.com/VintlGvard/LugoTUI/internal/runtime"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

const (
	slot  = `ui\.slot\s*\(\s*"[a-z]{1,16}"\s*(?:,\s*\{\s*grow\s*=\s*[1-3]\s*\}\s*)?\)`
	label = `ui\.text\s*\{\s*text\s*=\s*"[^"\\\p{C}]{0,36}"\s*\}`
	child = `(?:` + slot + `|` + label + `)`
)

var column = regexp.MustCompile(`^\s*ui\.column\s*\{\s*` + child + `(?:\s*,\s*` + child + `){1,4}\s*,?\s*\}\s*$`)
var logSlot = regexp.MustCompile(`ui\.slot\s*\(\s*"log"`)

func allowed(view string) bool {
	return len(view) <= 512 && column.MatchString(view) && len(logSlot.FindAllStringIndex(view, 2)) == 1
}

type session struct {
	rt     *runtime.Runtime
	screen tcell.SimulationScreen
}

func start(source string) (*session, error) {
	slots := map[string]func(*runtime.Runtime) *widgets.Node{
		"planet": func(*runtime.Runtime) *widgets.Node {
			return widgets.Custom(func(c terminal.Canvas) { scene.Planet(c) }).Grow(1)
		},
		"signal": func(rt *runtime.Runtime) *widgets.Node {
			return widgets.Custom(func(c terminal.Canvas) { scene.Signal(c, rt.String("draft")) }).Grow(1)
		},
		"log": func(*runtime.Runtime) *widgets.Node {
			input := widgets.Input("draft", "Type a flight note").SetID("draft").AutoFocus()
			return widgets.Panel(" Flight log ", input).Padding(0).Height(3)
		},
	}
	rt, err := runtime.LoadWithSlots(source, "relay.lua", nil, nil, false, slots)
	if err != nil {
		return nil, err
	}
	s := &session{rt, tcell.NewSimulationScreen("UTF-8")}
	if err := s.screen.Init(); err != nil {
		rt.Close()
		return nil, err
	}
	if err := s.resize(88); err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}

func (s *session) close() {
	s.rt.Close()
	s.screen.Fini()
}

func (s *session) resize(cols int) error {
	cols = min(max(cols, 40), 88)
	rows := cols/4 + 5
	s.screen.SetSize(cols, rows)
	return s.rt.Resize(cols, rows)
}

func sourceFor(view string) string {
	return `local ui = require("ui")
return {api_version = 1, view = ` + view + `}`
}

func (s *session) reload(view string) error {
	if !allowed(view) {
		return errors.New("Use ui.column, one log slot, and up to four slots or text labels (36 characters, no escapes).")
	}
	next, err := s.rt.Reload(sourceFor(view))
	if err != nil {
		return err
	}
	s.rt.Close()
	s.rt = next
	return nil
}

func (s *session) typeLog(text string) error {
	if len(text) > 256 || strings.ContainsAny(text, "\n\r\t") {
		return errors.New("Use a single short line.")
	}
	current := s.rt.String("draft")
	if suffix, ok := strings.CutPrefix(text, current); ok && utf8.RuneCountInString(suffix) == 1 {
		r, _ := utf8.DecodeRuneInString(suffix)
		return s.rt.Key(tcell.NewEventKey(tcell.KeyRune, r, 0))
	}
	if err := s.rt.Set("draft", text); err != nil {
		return err
	}
	return s.rt.Key(tcell.NewEventKey(tcell.KeyEnd, 0, 0))
}

type frame struct {
	Text         string `json:"-"`
	Focus, Draft string
	Colors       [][]string
	Y            int
}

func (s *session) frame() frame {
	s.rt.Draw(s.screen, "")
	_, y, _ := s.screen.GetCursor()
	w, h := s.screen.Size()
	f := frame{Focus: s.rt.Focus, Draft: s.rt.String("draft"), Y: y}
	var text strings.Builder
	for row := range h {
		var spans []string
		var last tcell.Color
		for x := 0; x < w; {
			r, comb, st, width := s.screen.GetContent(x, row)
			fg, _, _ := st.Decompose()
			if x == 0 || fg != last && r != ' ' {
				spans = append(spans, fg.CSS(), "")
				last = fg
			}
			cell := string(r) + string(comb)
			text.WriteString(cell)
			spans[len(spans)-1] += cell
			x += max(1, width)
		}
		text.WriteByte('\n')
		f.Colors = append(f.Colors, spans)
	}
	f.Text = text.String()
	return f
}
