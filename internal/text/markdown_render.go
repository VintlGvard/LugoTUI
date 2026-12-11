package text

import (
	"strconv"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/yuin/goldmark/ast"
	ext "github.com/yuin/goldmark/extension/ast"
)

type markdownRenderer struct {
	out     *markdownOutput
	source  []byte
	width   int
	palette SyntaxPalette
}

func (r markdownRenderer) blocks(parent ast.Node, prefix string, depth int) {
	if depth > markdownMaxDepth {
		panic(ErrMarkdownLimit)
	}
	first := true
	for node := parent.FirstChild(); node != nil; node = node.NextSibling() {
		switch node.(type) {
		case *ast.HTMLBlock, *ast.LinkReferenceDefinition:
			continue
		}
		var out markdownOutput
		block := r
		block.out = &out
		block.block(node, prefix, depth)
		if out.size == 0 {
			continue
		}
		if !first {
			r.out.append("\n"+prefix+"\n", core.Style{})
		}
		r.out.append(prefix, core.Style{})
		r.out.appendDocument(out.document(0))
		first = false
	}
}

func (r markdownRenderer) block(node ast.Node, prefix string, depth int) {
	if depth > markdownMaxDepth {
		panic(ErrMarkdownLimit)
	}
	switch n := node.(type) {
	case *ast.Heading:
		r.inlines(n, core.NewStyle().Bold(true).Underline(n.Level <= 2), prefix, 0)
	case *ast.Blockquote:
		nested := prefix + "│ "
		if children := n.FirstChild(); children != nil {
			r.out.append("│ ", core.Style{})
			r.block(children, nested, depth+1)
			for child := children.NextSibling(); child != nil; child = child.NextSibling() {
				r.out.append("\n"+nested+"\n"+nested, core.Style{})
				r.block(child, nested, depth+1)
			}
		}
	case *ast.List:
		r.list(n, prefix, depth+1)
	case *ast.ThematicBreak:
		r.out.append("───", core.NewStyle().Dim(true))
	case *ast.FencedCodeBlock:
		r.code(n, string(n.Language(r.source)), prefix)
	case *ast.CodeBlock:
		r.code(n, "", prefix)
	case *ext.Table:
		r.table(n, prefix)
	default:
		r.inlines(n, core.Style{}, prefix, 0)
	}
}

func (r markdownRenderer) list(n *ast.List, prefix string, depth int) {
	if depth > markdownMaxDepth {
		panic(ErrMarkdownLimit)
	}
	number := n.Start
	for item := n.FirstChild(); item != nil; item = item.NextSibling() {
		if item != n.FirstChild() {
			r.out.append("\n"+prefix, core.Style{})
		}
		marker := "• "
		if n.IsOrdered() {
			marker = strconv.Itoa(number) + ". "
			number++
		}
		r.out.append(marker, core.NewStyle().Dim(true))
		indent := prefix + strings.Repeat(" ", TextWidth(marker))
		for child := item.FirstChild(); child != nil; child = child.NextSibling() {
			if child != item.FirstChild() {
				r.out.append("\n"+indent, core.Style{})
			}
			r.block(child, indent, depth)
		}
	}
}

func (r markdownRenderer) code(n ast.Node, language, prefix string) {
	var raw strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		segment := n.Lines().At(i)
		raw.Write(segment.Value(r.source))
	}
	source := strings.TrimSuffix(markdownPlain(raw.String()), "\n")
	tokens := CompileSyntax(source, language)
	for start := 0; start < len(source); {
		kind, end := tokens.At(start, len(source))
		part := source[start:end]
		if prefix != "" {
			part = strings.ReplaceAll(part, "\n", "\n"+prefix)
		}
		r.out.append(part, r.palette[kind])
		start = end
	}
}

func (r markdownRenderer) inlines(parent ast.Node, style core.Style, prefix string, depth int) {
	if depth > markdownMaxDepth {
		panic(ErrMarkdownLimit)
	}
	for node := parent.FirstChild(); node != nil; node = node.NextSibling() {
		r.inline(node, style, prefix, depth)
	}
}

func (r markdownRenderer) inline(node ast.Node, style core.Style, prefix string, depth int) {
	switch n := node.(type) {
	case *ast.Text:
		r.out.append(markdownLiteral(n.Value(r.source), n.IsRaw()), style)
		if n.HardLineBreak() {
			r.out.append("\n"+prefix, style)
		} else if n.SoftLineBreak() {
			r.out.append(" ", style)
		}
	case *ast.String:
		r.out.append(markdownLiteral(n.Value, n.IsCode() || n.IsRaw()), style)
	case *ast.Emphasis:
		if n.Level == 1 {
			style = style.Italic(true)
		} else {
			style = style.Bold(true)
		}
		r.inlines(n, style, prefix, depth+1)
	case *ext.Strikethrough:
		r.inlines(n, style.StrikeThrough(true), prefix, depth+1)
	case *ast.CodeSpan:
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			segment := child.(*ast.Text).Segment
			value := string(segment.Value(r.source))
			v := strings.TrimSuffix(value, "\n")
			r.out.append(markdownPlain(v), style.Dim(true))
			if len(v) != len(value) {
				r.out.append(" ", style.Dim(true))
			}
		}
	case *ast.Link:
		r.inlines(n, markdownLink(style, markdownDecode(string(n.Destination))), prefix, depth+1)
	case *ast.AutoLink:
		r.out.append(markdownPlain(string(n.Label(r.source))), markdownLink(style, string(n.URL(r.source))))
	case *ast.Image:
		r.out.append("[image", style)
		if n.HasChildren() {
			r.out.append(": ", style)
			r.inlines(n, style, prefix, depth+1)
		}
		r.out.append("]", style)
	case *ext.TaskCheckBox:
		if n.IsChecked {
			r.out.append("[x] ", style)
		} else {
			r.out.append("[ ] ", style)
		}
	case *ast.RawHTML:
	default:
		r.inlines(n, style, prefix, depth+1)
	}
}

func markdownLink(style core.Style, url string) core.Style {
	style = style.Underline(true)
	if core.SafeHyperlink(url) {
		return style.URL(url)
	}
	return style
}
