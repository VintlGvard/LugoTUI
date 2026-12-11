package text

import (
	"bytes"
	"errors"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const (
	markdownMaxDepth   = 32
	markdownMaxColumns = 32
	markdownMaxRows    = 1024
)

var ErrMarkdownLimit = errors.New("Markdown exceeds limits for bytes, nesting or table dimensions")

type MarkdownOptions struct {
	Width int
	Theme core.Theme
}

var markdownParser = goldmark.New(
	goldmark.WithExtensions(extension.Linkify, extension.Strikethrough, extension.TaskList),
	goldmark.WithParserOptions(
		parser.WithParagraphTransformers(util.Prioritized(boundedMarkdownTable{extension.NewTableParagraphTransformer()}, 200)),
		parser.WithASTTransformers(util.Prioritized(extension.NewTableASTTransformer(), 0)),
	),
).Parser()

type boundedMarkdownTable struct{ parser.ParagraphTransformer }

func (t boundedMarkdownTable) Transform(node *ast.Paragraph, reader gmtext.Reader, ctx parser.Context) {
	lines := node.Lines()
	for i := 1; i < lines.Len(); i++ {
		segment := lines.At(i)
		line := bytes.TrimSpace(segment.Value(reader.Source()))
		pipes := bytes.Count(line, []byte("|"))
		if pipes < markdownMaxColumns && lines.Len()-i <= markdownMaxRows {
			continue
		}
		if len(line) != 0 && bytes.IndexFunc(line, func(r rune) bool {
			return r != '|' && r != ':' && r != '-' && r != ' ' && r != '\t'
		}) < 0 {
			columns := pipes + 1
			if line[0] == '|' {
				columns--
			}
			if line[len(line)-1] == '|' {
				columns--
			}
			if columns > markdownMaxColumns || lines.Len()-i > markdownMaxRows {
				panic(ErrMarkdownLimit)
			}
		}
	}
	t.ParagraphTransformer.Transform(node, reader, ctx)
}

type markdownContext struct {
	parser.Context
}

func (c *markdownContext) SetOpenedBlocks(blocks []parser.Block) {
	if len(blocks) > markdownMaxDepth {
		panic(ErrMarkdownLimit)
	}
	c.Context.SetOpenedBlocks(blocks)
}

func markdownLimitError(err *error) {
	if value := recover(); value != nil {
		if value != ErrMarkdownLimit {
			panic(value)
		}
		*err = ErrMarkdownLimit
	}
}

func ParseMarkdown(input string, options ...MarkdownOptions) (doc core.StyledDocument, err error) {
	defer markdownLimitError(&err)
	if len(input) > core.MaxText {
		return core.StyledDocument{}, ErrMarkdownLimit
	}
	source := []byte(input)
	ctx := &markdownContext{Context: parser.NewContext()}
	root := markdownParser.Parse(gmtext.NewReader(source), parser.WithContext(ctx))
	return renderMarkdown(source, root, markdownOptions(options), len(input)), nil
}

func markdownOptions(options []MarkdownOptions) MarkdownOptions {
	if len(options) == 0 {
		return MarkdownOptions{}
	}
	return options[0]
}

type markdownOutput struct {
	core.StyledBuilder
	size int
}

func (o *markdownOutput) append(s string, style core.Style) {
	o.size += len(s)
	if o.size > core.MaxText {
		panic(ErrMarkdownLimit)
	}
	o.Append(s, style)
}

func (o *markdownOutput) appendDocument(doc core.StyledDocument) {
	plain := doc.PlainText()
	for start := 0; start < len(plain); {
		style, end := doc.SpanAt(start)
		o.append(plain[start:end], style)
		start = end
	}
}

func (o *markdownOutput) document(inputBytes int) core.StyledDocument {
	size := max(o.Size(), inputBytes)
	if size > core.MaxText {
		panic(ErrMarkdownLimit)
	}
	return o.Document(size)
}

func renderMarkdown(source []byte, root ast.Node, options MarkdownOptions, inputBytes int) core.StyledDocument {
	out := markdownOutput{}
	r := markdownRenderer{out: &out, source: source, width: options.Width, palette: NewSyntaxPalette(options.Theme)}
	r.blocks(root, "", 0)
	return out.document(inputBytes)
}

func markdownPlain(s string) string {
	s = strings.ToValidUTF8(s, "\uFFFD")
	s = SanitizeSource(s).PlainText()
	return strings.Map(func(r rune) rune {
		if r == '\r' {
			return -1
		}
		return r
	}, s)
}
