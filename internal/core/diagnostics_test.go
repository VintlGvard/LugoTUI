package core

import (
	"strings"
	"testing"
)

func TestPropertySuggestionsAreBoundedAndDoNotEchoUnknownNames(t *testing.T) {
	for _, tc := range []struct{ unknown, suggestion string }{
		{"placeholdr", "placeholder"}, {"widht", "width"}, {"widxx", "width"},
		{"unrelated-private-field", ""}, {"wi\x1bdth", ""}, {strings.Repeat("x", 100_000), ""},
	} {
		root := &Node{Type: "input", ID: "input", Props: map[string]any{tc.unknown: "private-value"}}
		_, err := ValidateTree(root)
		if err == nil {
			t.Fatal("unknown property accepted")
		}
		message := err.Error()
		if strings.Contains(message, tc.unknown) || strings.Contains(message, "private-value") || len(message) > 256 {
			t.Fatalf("unrecognized data exposed: %q", message)
		}
		if tc.suggestion == "" && strings.Contains(message, "did you mean") {
			t.Fatalf("unexpected suggestion: %q", message)
		}
		if tc.suggestion != "" && !strings.Contains(message, `did you mean "`+tc.suggestion+`"`) {
			t.Fatalf("expected suggestion %q: %q", tc.suggestion, message)
		}
	}
}
