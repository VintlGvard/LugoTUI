package tui_test

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
)

func BenchmarkCodeBlock5000(b *testing.B) {
	source := strings.Repeat("var answer = calculate(42, `output`) // a line of source code\n", 5000)
	b.Run("plain", func(b *testing.B) { benchmarkViewportDraw(b, tui.Viewport(source)) })
	b.Run("syntax", func(b *testing.B) { benchmarkViewportDraw(b, tui.CodeBlock(source, "go")) })
	b.Run("numbered", func(b *testing.B) {
		benchmarkViewportDraw(b, tui.CodeBlock(source, "go").ShowLineNumbers(true).HighlightLines(2, 19))
	})
}
