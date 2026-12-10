package core

import (
	"errors"
	"fmt"
	"math"
)

type EditorSpan struct {
	Start  int    `json:"start"`
	End    int    `json:"end"`
	FG     string `json:"fg,omitempty"`
	BG     string `json:"bg,omitempty"`
	Bold   bool   `json:"bold,omitempty"`
	Italic bool   `json:"italic,omitempty"`
	Atomic bool   `json:"atomic,omitempty"`
	Tag    string `json:"tag,omitempty"`
}

const maxEditorSpans = 256

func ParseEditorSpans(raw any) ([]EditorSpan, error) {
	var spans []EditorSpan
	switch value := raw.(type) {
	case nil:
		return nil, nil
	case []EditorSpan:
		spans = value
	case []any:
		if len(value) > maxEditorSpans {
			return nil, errors.New("editor_spans exceeds 256 entries")
		}
		spans = make([]EditorSpan, len(value))
		for i, entry := range value {
			span, err := parseEditorSpan(entry)
			if err != nil {
				return nil, fmt.Errorf("editor_spans[%d]: %w", i, err)
			}
			spans[i] = span
		}
	default:
		return nil, errors.New("editor_spans must be an array")
	}
	if len(spans) > maxEditorSpans {
		return nil, errors.New("editor_spans exceeds 256 entries")
	}
	for i, span := range spans {
		if span.Start < 0 || span.Start >= span.End || span.End > MaxText {
			return nil, fmt.Errorf("editor_spans[%d] must satisfy 0 <= start < end <= %d", i, MaxText)
		}
	}
	return spans, nil
}

func parseEditorSpan(entry any) (EditorSpan, error) {
	var span EditorSpan
	fields, ok := entry.(map[string]any)
	if !ok {
		return span, errors.New("span must be an object")
	}
	if _, ok := fields["start"]; !ok {
		return span, errors.New("span requires start")
	}
	for key, value := range fields {
		switch key {
		case "start", "end":
			offset, ok := FloatVal(value)
			if !ok || !Finite(offset) || offset < 0 || offset > MaxText || math.Trunc(offset) != offset {
				return span, fmt.Errorf("%s must be a non-negative integer byte offset", key)
			}
			if key == "start" {
				span.Start = int(offset)
			} else {
				span.End = int(offset)
			}
		case "fg", "bg", "tag":
			s, ok := value.(string)
			if !ok {
				return span, fmt.Errorf("%s must be a string", key)
			}
			switch key {
			case "fg":
				span.FG = s
			case "bg":
				span.BG = s
			case "tag":
				span.Tag = s
			}
		case "bold", "italic", "atomic":
			b, ok := value.(bool)
			if !ok {
				return span, fmt.Errorf("%s must be boolean", key)
			}
			switch key {
			case "bold":
				span.Bold = b
			case "italic":
				span.Italic = b
			case "atomic":
				span.Atomic = b
			}
		default:
			return span, errors.New("unknown editor span property")
		}
	}
	return span, nil
}
