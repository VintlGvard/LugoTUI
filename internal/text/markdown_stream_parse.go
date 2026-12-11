package text

import (
	"bytes"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	gmtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type markdownRefs map[string]parser.Reference

type markdownStreamContext struct {
	markdownContext
	base, overlay, defined markdownRefs
	depends                map[string]struct{}
	cuts                   []int
	lastRoot               ast.Node
	complete               int
	source                 []byte
}

func (c *markdownStreamContext) AddReference(ref parser.Reference) {
	label := util.ToLinkReference(ref.Label())
	if c.base[label] != nil || c.defined[label] != nil {
		return
	}
	if c.defined == nil {
		c.defined = make(markdownRefs)
	}
	c.defined[label] = parser.NewReference(bytes.Clone(ref.Label()), bytes.Clone(ref.Destination()), bytes.Clone(ref.Title()))
}

func (c *markdownStreamContext) Reference(label string) (parser.Reference, bool) {
	if c.depends == nil {
		c.depends = make(map[string]struct{})
	}
	c.depends[label] = struct{}{}
	ref := markdownRef(label, c.base, c.overlay, c.defined)
	return ref, ref != nil
}

func markdownRef(label string, sets ...markdownRefs) parser.Reference {
	for _, set := range sets {
		if ref := set[label]; ref != nil {
			return ref
		}
	}
	return nil
}

func (c *markdownStreamContext) SetOpenedBlocks(blocks []parser.Block) {
	c.markdownContext.SetOpenedBlocks(blocks)
	if c.complete == 0 || len(blocks) == 0 || blocks[0].Node == c.lastRoot {
		return
	}
	c.lastRoot = blocks[0].Node
	if c.lastRoot.Parent() == nil || c.lastRoot.Parent().Type() != ast.TypeDocument {
		return
	}
	pos := c.lastRoot.Pos()
	if pos <= 0 || pos >= c.complete {
		return
	}
	line := bytes.LastIndexByte(c.source[:pos], '\n') + 1
	if line < 2 {
		return
	}
	previous := bytes.LastIndexByte(c.source[:line-1], '\n') + 1
	if len(bytes.Trim(c.source[previous:line-1], " \t\r")) == 0 {
		if len(c.cuts) == 0 || line > c.cuts[len(c.cuts)-1] {
			c.cuts = append(c.cuts, line)
		}
	}
}

func scanMarkdown(source []byte, base, overlay markdownRefs, boundaries bool) (ast.Node, *markdownStreamContext) {
	source = source[:len(source):len(source)]
	ctx := &markdownStreamContext{
		markdownContext: markdownContext{Context: parser.NewContext()},
		base:            base,
		overlay:         overlay,
	}
	if boundaries {
		ctx.complete = bytes.LastIndexByte(source, '\n') + 1
		ctx.source = source
	}
	return markdownParser.Parse(gmtext.NewReader(source), parser.WithContext(ctx)), ctx
}

func markdownCompleteUTF8(p []byte) []byte {
	for i := len(p) - 1; i >= max(0, len(p)-utf8.UTFMax+1); i-- {
		if utf8.RuneStart(p[i]) {
			if !utf8.FullRune(p[i:]) {
				return p[:i]
			}
			break
		}
	}
	return p
}

func markdownSameRef(a, b parser.Reference) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return bytes.Equal(a.Destination(), b.Destination())
}
