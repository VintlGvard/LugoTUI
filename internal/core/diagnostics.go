package core

import (
	"errors"
	"fmt"
	"strings"
)

const maxDiagnosticLabel = 128

func DiagnosticLabel(label string) string {
	if len(label) > maxDiagnosticLabel {
		return "[redacted]"
	}
	for _, c := range label {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("_.-/:@", c) {
			continue
		}
		return "[redacted]"
	}
	return label
}

type SourceLocation struct {
	File string
	Line int
}

func (s SourceLocation) String() string {
	return fmt.Sprintf("%s:%d", DiagnosticLabel(s.File), s.Line)
}

type diagnosticCause struct {
	message string
	cause   error
}

func WithDiagnosticMessage(cause error, message string) error {
	return diagnosticCause{message: message, cause: cause}
}

func (e diagnosticCause) Error() string { return e.message }
func (e diagnosticCause) Unwrap() error { return e.cause }

type unknownPropertyError struct{ name string }

func (e unknownPropertyError) Error() string { return "unknown property" }

func propertySuggestion(kind, unknown string) string {
	if unknown == "" || DiagnosticLabel(unknown) != unknown {
		return ""
	}
	schema, ok := LookupComponentSchema(kind)
	if !ok {
		return ""
	}
	best, distance, prefix := "", 2, -1
	for _, name := range schema.PropertyNames() {
		if len(unknown)-len(name) > distance || len(name)-len(unknown) > distance {
			continue
		}
		d := editDistance(unknown, name)
		if d > distance {
			continue
		}
		start := commonPrefixLength(unknown, name)
		if d < distance || start > prefix {
			best, distance, prefix = name, d, start
		}
	}
	return best
}

func commonPrefixLength(a, b string) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}

func editDistance(a, b string) int {
	var prev, next [maxDiagnosticLabel + 1]int
	for j := range len(b) + 1 {
		prev[j] = j
	}
	for i := range len(a) {
		next[0] = i + 1
		for j := range len(b) {
			cost := 0
			if a[i] != b[j] {
				cost = 1
			}
			next[j+1] = min(prev[j]+cost, prev[j+1]+1, next[j]+1)
		}
		prev, next = next, prev
	}
	return prev[len(b)]
}

func nodeReason(kind string, err error) (message string, unknown bool) {
	var property unknownPropertyError
	if !errors.As(err, &property) {
		return err.Error(), false
	}
	message = property.Error()
	if suggestion := propertySuggestion(kind, property.name); suggestion != "" {
		message += fmt.Sprintf("; did you mean %q?", suggestion)
	}
	return message, true
}

func FormatNodePath[T any](root, target *T, children func(*T) []*T, identity func(*T) (kind, id string)) string {
	if target == nil {
		return ""
	}
	var path [MaxDepth + 2]*T
	remaining := MaxNodes + 1
	var find func(*T, int) int
	find = func(n *T, depth int) int {
		if n == nil || depth >= len(path) || remaining == 0 {
			return 0
		}
		remaining--
		path[depth] = n
		if n == target {
			return depth + 1
		}
		for _, child := range children(n) {
			if depth := find(child, depth+1); depth != 0 {
				return depth
			}
			if remaining == 0 {
				break
			}
		}
		return 0
	}
	depth := find(root, 0)
	if depth == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString("root")
	for _, node := range path[1:depth] {
		kind, id := identity(node)
		if kind != "modal" && !IsKnownComponentType(kind) {
			kind = "unknown"
		}
		out.WriteString(" > " + kind)
		if id != "" {
			out.WriteString("#" + DiagnosticLabel(id))
		}
	}
	return out.String()
}
