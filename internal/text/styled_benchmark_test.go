package text

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func BenchmarkWrapStyledLines(b *testing.B) {
	for _, value := range []struct{ name, text string }{
		{"ASCII", strings.Repeat("Lorem ipsum dolor sit amet. ", 5)},
		{"Unicode", strings.Repeat("event 界 é 👩‍💻\t", 5)},
	} {
		b.Run(value.name, func(b *testing.B) {
			var builder core.StyledBuilder
			style := core.NewStyle().FG("9").Bold(true)
			for range 1000 {
				builder.Append(value.text, style)
				builder.Append("end\n", core.Style{})
			}
			doc := builder.Document(0)
			b.ReportAllocs()
			b.SetBytes(int64(len(doc.PlainText())))
			for b.Loop() {
				_ = WrapStyledLines(doc, 40)
			}
		})
	}
}
