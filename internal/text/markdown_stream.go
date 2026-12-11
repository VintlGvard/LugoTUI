package text

import (
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/yuin/goldmark/ast"
)

var ErrMarkdownFinalized = errors.New("Markdown stream is finalized; use SetText to replace it")

type MarkdownStream struct {
	source      []byte
	blocks      []markdownFragment
	tail        markdownFragment
	references  markdownRefs
	provisional markdownRefs
	dependents  map[string]map[int]struct{}
	nextScan    int
	final       bool
	options     MarkdownOptions
	prefix      core.StyledDocument
	built       int
	snapshot    core.StyledDocument
	hasSnapshot bool
}

type markdownFragment struct {
	start, end int
	root       ast.Node
	labels     map[string]struct{}
	document   core.StyledDocument
	rendered   bool
}

type MarkdownBlock struct {
	ID       int
	Stable   bool
	Document core.StyledDocument
}

func (s *MarkdownStream) Append(chunk string) (err error) {
	defer markdownLimitError(&err)
	if len(chunk) == 0 {
		return nil
	}
	if s.final {
		return ErrMarkdownFinalized
	}
	if len(chunk) > core.MaxText-len(s.source) {
		return ErrMarkdownLimit
	}
	source := append(s.source, chunk...)
	if len(source) >= s.nextScan {
		s.scan(source, false)
	}
	s.source = source
	return nil
}

func (s *MarkdownStream) SetText(full string) (err error) {
	defer markdownLimitError(&err)
	if len(full) > core.MaxText {
		return ErrMarkdownLimit
	}
	var next MarkdownStream
	next.source = []byte(full)
	next.scan(next.source, false)
	*s = next
	return nil
}

func (s *MarkdownStream) Finalize() (err error) {
	defer markdownLimitError(&err)
	if s.final {
		return nil
	}
	s.scan(s.source, true)
	s.final = true
	return nil
}

func (s *MarkdownStream) Source() string { return string(s.source) }

func (s *MarkdownStream) scan(raw []byte, final bool) {
	source := raw
	if !final {
		source = markdownCompleteUTF8(raw)
	}
	start := s.tail.start
	root, context := scanMarkdown(source[start:], s.references, nil, true)
	tail := markdownFragment{start: start, end: len(source), root: root}
	sealed := make([]markdownFragment, 0, len(context.cuts))
	var newReferences markdownRefs
	for _, cut := range context.cuts {
		end := start + cut
		begin := tail.start
		block, pc := scanMarkdown(source[begin:end], s.references, context.defined, false)
		sealed = append(sealed, markdownFragment{start: begin, end: end, root: block, labels: pc.depends})
		for label, ref := range pc.defined {
			if newReferences == nil {
				newReferences = make(markdownRefs)
			}
			if newReferences[label] == nil {
				newReferences[label] = ref
			}
		}
		tail.start = end
	}
	if tail.start != start {
		tail.root, _ = scanMarkdown(source[tail.start:], s.references, context.defined, false)
	}
	s.invalidateReferences(context.defined)
	for label, ref := range newReferences {
		if s.references == nil {
			s.references = make(markdownRefs)
		}
		s.references[label] = ref
		delete(context.defined, label)
	}
	s.provisional = context.defined
	for _, block := range sealed {
		s.indexLabels(len(s.blocks), block.labels)
		s.blocks = append(s.blocks, block)
	}
	s.tail = tail
	s.hasSnapshot = false
	active := len(source) - tail.start
	s.nextScan = len(raw)
	if active > 2048 {
		s.nextScan += max(1, active/4)
	}
}

func (s *MarkdownStream) invalidateReferences(next markdownRefs) {
	for label, old := range s.provisional {
		if !markdownSameRef(old, next[label]) {
			s.invalidateLabel(label)
		}
	}
	for label := range next {
		if s.provisional[label] == nil {
			s.invalidateLabel(label)
		}
	}
}

func (s *MarkdownStream) invalidateLabel(label string) {
	for index := range s.dependents[label] {
		s.blocks[index].root = nil
		s.blocks[index].document = core.StyledDocument{}
		s.blocks[index].rendered = false
		if index < s.built {
			s.prefix = core.StyledDocument{}
			s.built = 0
		}
	}
}

func (s *MarkdownStream) indexLabels(index int, labels map[string]struct{}) {
	for label := range labels {
		if s.dependents == nil {
			s.dependents = make(map[string]map[int]struct{})
		}
		if s.dependents[label] == nil {
			s.dependents[label] = make(map[int]struct{})
		}
		s.dependents[label][index] = struct{}{}
	}
}
