package text

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func TestSanitizeSourcePreservesSafeBytes(t *testing.T) {
	const clean = "界\t👩‍💻\r\né\n"
	for _, input := range []string{clean, "\x1b[31m" + clean + "\r\xff\x1b]8;;https://example.org\x07\x1bPprivate\x1b\\"} {
		if doc := SanitizeSource(input); doc.PlainText() != clean || doc.HasStyles() {
			t.Fatalf("sanitized source = %q, styled=%t", doc.PlainText(), doc.HasStyles())
		}
	}
}

func FuzzSanitizeSource(f *testing.F) {
	f.Add("a\t\r\nb\x1b[31mc\x1b]52;;opaque\x07\xff")
	f.Add("👩‍💻\x1bPnested\x1b]8;;hidden\x07\x1b\\é")
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > core.MaxText {
			return
		}
		doc := SanitizeSource(input)
		plain := doc.PlainText()
		if doc.HasStyles() || !utf8.ValidString(plain) || len(plain) > len(input) || SanitizeSource(plain).PlainText() != plain {
			t.Fatalf("invalid sanitized source: %q", plain)
		}
		for _, r := range strings.ReplaceAll(plain, "\r\n", "\n") {
			if core.IsTerminalControl(r) && r != '\n' && r != '\t' {
				t.Fatalf("control character in source: %U", r)
			}
		}
	})
}
