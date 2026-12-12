package tuitest

import (
	"strings"
	"testing"
)

func TestLongInputAndKeySequences(t *testing.T) {
	p := New(t, WithSource(`return {view=ui.input{id="note",bind="text"}}`), WithSize(100, 4))
	word := strings.Repeat("λgo", 16)
	p.Type(word)
	p.AssertContains(word)
	p.Press(strings.Repeat("left ", 24) + "x")
	p.AssertContains(strings.Repeat("λgo", 8) + "x" + strings.Repeat("λgo", 8))
}
