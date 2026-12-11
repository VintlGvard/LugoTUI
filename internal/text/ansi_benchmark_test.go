package text

import (
	"strings"
	"testing"
)

func BenchmarkParseANSI(b *testing.B) {
	for _, fixture := range []struct{ name, line string }{
		{"plain", "A longer ASCII line from a model with no terminal escapes.\n"},
		{"sgr", "\x1b[1;38;5;220m  model\x1b[0m: Unicode 界 👩‍💻\t\x1b[3;38;2;3;7;255m explanation\x1b[0m\n"},
		{"osc8", "\x1b]8;;https://example.com/path?q=1\x1b\\read more\x1b]8;;\x1b\\\n"},
		{"opaque", "\x1bP" + strings.Repeat("X\n\x1b[31m", 100) + "\x1b\\X\n"},
	} {
		b.Run(fixture.name, func(b *testing.B) {
			input := strings.Repeat(fixture.line, min(5000, (1<<20)/len(fixture.line)))
			b.ReportAllocs()
			b.SetBytes(int64(len(input)))
			for b.Loop() {
				if _, err := ParseANSI(input); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
