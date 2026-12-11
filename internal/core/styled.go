package core

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

type StyledSpan struct {
	Text  string
	Style Style
}

type StyledLine struct {
	Spans []StyledSpan
	Width int
}

type StyledDocument struct{ data *styledData }

type styledData struct {
	text       string
	runs       []styledRun
	styleBytes int
}

type styledRun struct {
	end   int
	style Style
}

func NewStyledDocument(lines ...StyledLine) (StyledDocument, error) {
	var b StyledBuilder
	for i, line := range lines {
		if i > 0 {
			b.Append("\n", Style{})
		}
		for j, span := range line.Spans {
			if err := b.appendLiteralSpan(span); err != nil {
				return StyledDocument{}, fmt.Errorf("line %d span %d: %w", i+1, j+1, err)
			}
		}
		if b.size() > MaxText {
			return StyledDocument{}, errors.New("styled document exceeds 1 MiB")
		}
	}
	return b.Document(), nil
}

func (d StyledDocument) PlainText() string {
	if d.data == nil {
		return ""
	}
	return d.data.text
}

func (d StyledDocument) ByteSize() int {
	if d.data == nil {
		return 0
	}
	return len(d.data.text) + d.data.styleBytes
}

func (d StyledDocument) HasStyles() bool { return d.data != nil && len(d.data.runs) != 0 }

func (d StyledDocument) SpanAt(offset int) (Style, int) {
	if !d.HasStyles() {
		return Style{}, len(d.PlainText())
	}
	i := sort.Search(len(d.data.runs), func(i int) bool { return d.data.runs[i].end > offset })
	if i == len(d.data.runs) {
		return Style{}, len(d.data.text)
	}
	return d.data.runs[i].style, d.data.runs[i].end
}

func IsTerminalControl(r rune) bool { return r < 0x20 || r >= 0x7f && r <= 0x9f }

func validStyledSpanText(s string) bool {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 || IsTerminalControl(r) && r != '\t' {
			return false
		}
		i += size
	}
	return true
}

type StyledBuilder struct {
	first      string
	text       strings.Builder
	runs       []styledRun
	styleBytes int
}

func (b *StyledBuilder) size() int { return len(b.first) + b.text.Len() + b.styleBytes }

func (b *StyledBuilder) appendLiteralSpan(span StyledSpan) error {
	if len(span.Text) > MaxText-b.size() {
		return errors.New("styled document exceeds 1 MiB")
	}
	if !validStyledSpanText(span.Text) {
		return errors.New("expected one line of valid UTF-8 without terminal controls (tab allowed)")
	}
	if err := span.Style.Validate(); err != nil {
		return err
	}
	b.Append(span.Text, span.Style)
	if b.size() > MaxText {
		return errors.New("styled document exceeds 1 MiB")
	}
	return nil
}

func (b *StyledBuilder) Append(text string, style Style) {
	if text == "" {
		return
	}
	start := len(b.first) + b.text.Len()
	if start == 0 {
		b.first = text
	} else {
		if b.first != "" {
			b.text.Grow(len(b.first) + len(text))
			b.text.WriteString(b.first)
			b.first = ""
		}
		b.text.WriteString(text)
	}
	end := start + len(text)
	if last := len(b.runs) - 1; last >= 0 {
		if b.runs[last].style == style {
			b.runs[last].end = end
			return
		}
	} else {
		if style.IsZero() {
			return
		}
		if start > 0 {
			b.runs = append(b.runs, styledRun{end: start})
		}
	}
	b.runs = append(b.runs, styledRun{end: end, style: style})
	b.styleBytes += len(style.fg) + len(style.bg) + len(style.underlineColor) + len(style.url)
}

func (b *StyledBuilder) Document() StyledDocument {
	plain := b.text.String()
	if b.first != "" {
		plain = b.first
	}
	if plain == "" {
		return StyledDocument{}
	}
	doc := StyledDocument{&styledData{text: plain, runs: b.runs, styleBytes: b.styleBytes}}
	*b = StyledBuilder{}
	return doc
}
