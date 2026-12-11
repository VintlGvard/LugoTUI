package text

import (
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func (s *MarkdownStream) BlockCount() int {
	if s.tail.end > s.tail.start {
		return len(s.blocks) + 1
	}
	return len(s.blocks)
}

func (s *MarkdownStream) Block(index int, options ...MarkdownOptions) (block MarkdownBlock, err error) {
	defer markdownLimitError(&err)
	s.resume()
	if index < 0 || index >= s.BlockCount() {
		return MarkdownBlock{}, fmt.Errorf("Markdown block %d is out of range", index)
	}
	s.useOptions(markdownOptions(options))
	fragment := s.fragment(index)
	return MarkdownBlock{ID: fragment.start, Stable: index < len(s.blocks) || s.final, Document: fragment.document}, nil
}

func (s *MarkdownStream) Document(options ...MarkdownOptions) (doc core.StyledDocument, err error) {
	defer markdownLimitError(&err)
	s.resume()
	s.useOptions(markdownOptions(options))
	if s.hasSnapshot {
		return s.documentBudget(s.snapshot), nil
	}
	for s.built < len(s.blocks) {
		s.prefix = core.JoinStyledBlocks(s.prefix, s.fragment(s.built).document)
		s.built++
	}
	doc = s.prefix
	if s.tail.root != nil {
		doc = core.JoinStyledBlocks(doc, s.fragment(len(s.blocks)).document)
	}
	if doc.ByteSize() > core.MaxText {
		return core.StyledDocument{}, ErrMarkdownLimit
	}
	s.snapshot, s.hasSnapshot = doc, true
	return s.documentBudget(doc), nil
}

func (s *MarkdownStream) documentBudget(doc core.StyledDocument) core.StyledDocument {
	doc = doc.WithMinimumByteSize(len(s.source))
	s.snapshot = doc
	return doc
}

func (s *MarkdownStream) useOptions(options MarkdownOptions) {
	if s.options == options {
		return
	}
	s.options = options
	s.prefix, s.built, s.hasSnapshot = core.StyledDocument{}, 0, false
	for i := range s.blocks {
		s.blocks[i].document, s.blocks[i].rendered = core.StyledDocument{}, false
	}
	s.tail.document, s.tail.rendered = core.StyledDocument{}, false
}

func (s *MarkdownStream) fragment(index int) *markdownFragment {
	fragment := &s.tail
	if index < len(s.blocks) {
		fragment = &s.blocks[index]
	}
	if fragment.rendered {
		return fragment
	}
	source := s.source[fragment.start:fragment.end:fragment.end]
	if fragment.root == nil {
		root, ctx := scanMarkdown(source, s.references, s.provisional, false)
		for label := range fragment.labels {
			delete(s.dependents[label], index)
			if len(s.dependents[label]) == 0 {
				delete(s.dependents, label)
			}
		}
		fragment.root, fragment.labels = root, ctx.depends
		s.indexLabels(index, fragment.labels)
	}
	fragment.document = renderMarkdown(source, fragment.root, s.options, 0)
	fragment.rendered = true
	if index < len(s.blocks) {
		fragment.root = nil
	}
	return fragment
}
