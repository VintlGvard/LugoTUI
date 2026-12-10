package input

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func BenchmarkMatchKeymap(b *testing.B) {
	kmStr := map[string]string{
		"ctrl+c": "quit",
		"ctrl+q": "quit",
		"ctrl+p": "palette",
		"ctrl+k": "clear",
		"ctrl+l": "redraw",
		"ctrl+n": "next",
		"ctrl+b": "sidebar",
		"alt+1":  "tab1",
		"alt+2":  "tab2",
		"f1":     "help",
		"enter":  "submit",
		"esc":    "cancel",
	}
	kmAny := make(map[string]any, len(kmStr))
	for k, v := range kmStr {
		kmAny[k] = v
	}
	ev := tcell.NewEventKey(tcell.KeyCtrlP, 0, tcell.ModCtrl)

	compiled := CompileKeymapString(kmStr)

	b.Run("string", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if got := MatchKeymapString(kmStr, ev); got != "palette" {
				b.Fatalf("unexpected match: %q", got)
			}
		}
	})

	b.Run("any", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if got := MatchKeymapAny(kmAny, ev); got != "palette" {
				b.Fatalf("unexpected match: %q", got)
			}
		}
	})

	b.Run("compiled", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if got := compiled.Match(ev); got != "palette" {
				b.Fatalf("unexpected match: %q", got)
			}
		}
	})
}
