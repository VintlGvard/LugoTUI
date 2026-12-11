package runtime

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

const (
	devModelLimit   = 24
	devPathDepth    = 8
	devSegmentBytes = 64
	devStringBytes  = 96
)

type devModelField struct {
	path      []string
	label     string
	sensitive bool
}

func newDevModelField(path []string) devModelField {
	labels := slices.Clone(path)
	for i, key := range labels {
		if strings.ContainsAny(key, ".[]\"") {
			labels[i] = strconv.Quote(key)
		}
	}
	return devModelField{path: slices.Clone(path), label: strings.Join(labels, ".")}
}

func ValidateDevModelPaths(paths [][]string) error {
	if len(paths) > devModelLimit {
		return errors.New("DevTools model policy has too many paths (max 24)")
	}
	for _, path := range paths {
		if len(path) == 0 || len(path) > devPathDepth {
			return errors.New("DevTools model path must have 1 to 8 key segments")
		}
		for _, key := range path {
			if key == "" || len(key) > devSegmentBytes || !utf8.ValidString(key) || strings.ContainsFunc(key, unsafeDevRune) {
				return errors.New("invalid DevTools model key segment")
			}
		}
	}
	return nil
}

func unsafeDevRune(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }

func (r *Runtime) markDevBindings() {
	if r.devTools == nil || len(r.devTools.model) == 0 {
		return
	}
	for _, n := range r.Nodes {
		if (n.Type != "input" && n.Type != "textarea") || !widgets.IsSensitiveNode(n) {
			continue
		}
		bind := widgets.Str(n, "bind", "")
		for i := range r.devTools.model {
			field := &r.devTools.model[i]
			if field.path[0] == bind {
				field.sensitive = true
			}
		}
	}
}

func (r *Runtime) devModelLines() []string {
	fields := r.devTools.model
	if len(fields) == 0 {
		return []string{"No model fields allowlisted"}
	}
	lines := make([]string, 0, len(fields))
	for _, field := range fields {
		value := "[redacted]"
		if !field.sensitive {
			value = devModelValue(r.Data, field.path)
		}
		lines = append(lines, field.label+": "+value)
	}
	return lines
}

func devModelValue(data map[string]any, path []string) string {
	for i, key := range path {
		value, ok := data[key]
		if !ok {
			return "[missing]"
		}
		if i+1 == len(path) {
			return devScalar(value)
		}
		data, ok = value.(map[string]any)
		if !ok {
			return "[redacted]"
		}
	}
	return "[missing]"
}

func devScalar(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(v)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(v)
	case float32:
		return devFloat(float64(v), 32)
	case float64:
		return devFloat(v, 64)
	case string:
		prefix := v[:min(len(v), devStringBytes)]
		clean := strings.Map(func(r rune) rune {
			if unsafeDevRune(r) {
				return -1
			}
			return r
		}, terminal.SanitizeTitle(prefix))
		if len(prefix) < len(v) {
			clean += "…"
		}
		return strconv.Quote(clean)
	default:
		return "[redacted]"
	}
}

func devFloat(v float64, bits int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "[redacted]"
	}
	return strconv.FormatFloat(v, 'g', -1, bits)
}
