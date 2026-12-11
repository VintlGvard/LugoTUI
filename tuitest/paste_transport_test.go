package tuitest

import (
	"strings"
	"sync/atomic"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestPilotPastePreservesBracketedInputOverQueueCapacity(t *testing.T) {
	var submitted atomic.Pointer[string]
	p := New(t, WithView(tui.Textarea("draft").SetID("draft").SubmitOnEnter(true).OnSubmit("record")),
		WithAction("record", func(_ *tui.Runtime, event any) error {
			value := event.(map[string]any)["value"].(string)
			submitted.Store(&value)
			return nil
		}))
	want := strings.Repeat("é界\n", 64) + "end"
	p.Paste(want)
	p.Press("Enter")
	value := submitted.Load()
	if value == nil {
		t.Fatal("Enter did not submit after bracketed paste")
	}
	if *value != want {
		t.Fatalf("submitted %d bytes, want %d with all graphemes and newlines preserved", len(*value), len(want))
	}
}
