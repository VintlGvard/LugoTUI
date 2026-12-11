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
	text     string
	runs     []styledRun
	styles   []Style
	byteSize int
	lines    int
	tree     *styledTree
}

type styledRun struct {
	end, style int32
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
	return b.Document(0), nil
}

func (d StyledDocument) PlainText() string {
	if d.data == nil {
		return ""
	}
	if tree := d.data.tree; tree != nil {
		return tree.plainText()
	}
	return d.data.text
}

func (d StyledDocument) ByteSize() int {
	if d.data == nil {
		return 0
	}
	return d.data.byteSize
}

func (d StyledDocument) WithMinimumByteSize(size int) StyledDocument {
	if size <= d.ByteSize() {
		return d
	}
	if d.data == nil {
		return StyledDocument{&styledData{byteSize: size, lines: 1}}
	}
	data := *d.data
	data.byteSize = size
	return StyledDocument{&data}
}

func (d StyledDocument) HasStyles() bool {
	return d.data != nil && (len(d.data.runs) != 0 || d.data.tree != nil && d.data.tree.styled)
}

func (d StyledDocument) SpanAt(offset int) (Style, int) {
	if d.data != nil && d.data.tree != nil {
		return d.data.tree.spanAt(offset)
	}
	if !d.HasStyles() {
		return Style{}, len(d.PlainText())
	}
	i := sort.Search(len(d.data.runs), func(i int) bool { return int(d.data.runs[i].end) > offset })
	if i == len(d.data.runs) {
		return Style{}, len(d.data.text)
	}
	run := d.data.runs[i]
	if run.style == 0 {
		return Style{}, int(run.end)
	}
	return d.data.styles[run.style-1], int(run.end)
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
	styles     []Style
	styleIndex map[Style]int32
	styleBytes int
}

func (b *StyledBuilder) size() int { return len(b.first) + b.text.Len() + b.styleBytes }

func (b *StyledBuilder) Size() int { return b.size() }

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
	if url, _ := span.Style.GetURL(); url != "" && !SafeHyperlink(url) {
		span.Style = span.Style.ResetURL()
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
	end := int32(start + len(text))
	id := b.styleID(style)
	if last := len(b.runs) - 1; last >= 0 {
		if b.runs[last].style == id {
			b.runs[last].end = end
			return
		}
	} else {
		if id == 0 {
			return
		}
		if start > 0 {
			b.runs = append(b.runs, styledRun{end: int32(start)})
		}
	}
	b.runs = append(b.runs, styledRun{end: end, style: id})
	b.styleBytes += len(style.fg) + len(style.bg) + len(style.underlineColor) + len(style.url)
}

func (b *StyledBuilder) styleID(style Style) int32 {
	if style.IsZero() {
		return 0
	}
	if b.styleIndex != nil {
		if id := b.styleIndex[style]; id != 0 {
			return id
		}
	} else {
		for i, known := range b.styles {
			if known == style {
				return int32(i + 1)
			}
		}
		if len(b.styles) == 8 {
			b.styleIndex = make(map[Style]int32, 16)
			for i, known := range b.styles {
				b.styleIndex[known] = int32(i + 1)
			}
		}
	}
	b.styles = append(b.styles, style)
	id := int32(len(b.styles))
	if b.styleIndex != nil {
		b.styleIndex[style] = id
	}
	return id
}

func (b *StyledBuilder) Document(inputBytes int) StyledDocument {
	plain := b.text.String()
	if b.first != "" {
		plain = b.first
		if len(plain) < inputBytes/2 {
			plain = strings.Clone(plain)
		}
	}
	if plain == "" {
		return StyledDocument{}
	}
	byteSize := inputBytes
	if byteSize == 0 {
		byteSize = len(plain) + b.styleBytes
	}
	doc := StyledDocument{&styledData{text: plain, runs: b.runs, styles: b.styles, byteSize: byteSize, lines: strings.Count(plain, "\n") + 1}}
	*b = StyledBuilder{}
	return doc
}
