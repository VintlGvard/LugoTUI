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
}
