package text

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

const maxANSISequence = 4096

var ErrANSITooLong = errors.New("ANSI input exceeds 1 MiB")

func ParseANSI(input string) (core.StyledDocument, error) {
	if len(input) > core.MaxText {
		return core.StyledDocument{}, ErrANSITooLong
	}
	var parser ansiParser
	parser.parse(input)
	return parser.output.Document(len(input)), nil
}

func SanitizeSource(input string) core.StyledDocument {
	parser := ansiParser{plain: true}
	parser.parse(input)
	return parser.output.Document(len(input))
}

type ansiParser struct {
	output  core.StyledBuilder
	style   core.Style
	lastURL string
	sgr     [8]sgrTransition
	plain   bool
}

type sgrTransition struct {
	sequence      string
	before, after core.Style
}

func (p *ansiParser) selectGraphicRendition(sequence string) {
	entry := &p.sgr[len(sequence)%len(p.sgr)]
	if entry.sequence != sequence || entry.before != p.style {
		*entry = sgrTransition{sequence, p.style, applySGR(p.style, sequence[:len(sequence)-1])}
	}
	p.style = entry.after
}

func (p *ansiParser) parse(input string) {
	for len(input) > 0 {
		if size := ansiLiteralLen(input, p.plain); size > 0 {
			p.output.Append(input[:size], p.style)
			input = input[size:]
			continue
		}
		r, size := ansiRune(input)
		tail := input[size:]
		switch r {
		case 0x1b:
			size += p.escape(tail)
		case 0x9b:
			size += p.csi(tail)
		case 0x9d:
			size += p.controlString(tail, true)
		case 0x90, 0x98, 0x9e, 0x9f:
			size += p.controlString(tail, false)
		}
		input = input[size:]
	}
}

func ansiLiteralLen(input string, preserveCRLF bool) int {
	i := 0
	for i < len(input) {
		b := input[i]
		if b >= 0x20 && b < 0x7f || b == '\t' || b == '\n' {
			i++
			continue
		}
		if preserveCRLF && b == '\r' && i+1 < len(input) && input[i+1] == '\n' {
			i += 2
			continue
		}
		if b < utf8.RuneSelf {
			break
		}
		r, size := utf8.DecodeRuneInString(input[i:])
		if size == 1 || core.IsTerminalControl(r) {
			break
		}
		i += size
	}
	return i
}

func ansiRune(input string) (rune, int) {
	r, size := utf8.DecodeRuneInString(input)
	if size == 1 && input[0] >= 0x80 && input[0] <= 0x9f {
		return rune(input[0]), 1
	}
	return r, size
}

func (p *ansiParser) escape(input string) int {
	if len(input) == 0 {
		return 0
	}
	switch input[0] {
	case '[':
		return 1 + p.csi(input[1:])
	case ']':
		return 1 + p.controlString(input[1:], true)
	case 'P', 'X', '^', '_':
		return 1 + p.controlString(input[1:], false)
	}
	for i := 0; i < len(input); i++ {
		b := input[i]
		if b >= 0x30 && b <= 0x7e {
			return i + 1
		}
		if b < 0x20 || b > 0x2f {
			return i
		}
	}
	return len(input)
}

func (p *ansiParser) csi(input string) int {
	valid := true
	for i := 0; i < len(input); {
		b := input[i]
		if b >= 0x40 && b <= 0x7e {
			if !p.plain && b == 'm' && valid && i <= maxANSISequence {
				p.selectGraphicRendition(input[:i+1])
			}
			return i + 1
		}
		if b >= '0' && b <= '9' || b == ';' || b == ':' {
			i++
			continue
		}
		r, size := ansiRune(input[i:])
		switch r {
		case 0x1b, 0x90, 0x98, 0x9b, 0x9d, 0x9e, 0x9f:
			return i
		}
		valid = false
		i += size
	}
	return len(input)
}

func (p *ansiParser) controlString(input string, osc bool) int {
	clean := true
	for i := 0; i < len(input); {
		b := input[i]
		if b >= 0x20 && b < 0x7f {
			i++
			continue
		}
		r, size := ansiRune(input[i:])
		end := r == 0x9c || osc && r == 0x07
		if r == 0x1b && i+1 < len(input) && input[i+1] == '\\' {
			end, size = true, 2
		}
		if end {
			if !p.plain && osc && i <= maxANSISequence {
				p.oscLink(input[:i], clean)
			}
			return i + size
		}
		if core.IsTerminalControl(r) || r == utf8.RuneError && size == 1 {
			clean = false
		}
		i += size
	}
	return len(input)
}

func (p *ansiParser) oscLink(payload string, clean bool) {
	body, ok := strings.CutPrefix(payload, "8;")
	if !ok {
		return
	}
	_, target, ok := strings.Cut(body, ";")
	if !ok || !clean || target == "" {
		p.style = p.style.ResetURL()
		return
	}
	if target != p.lastURL {
		if !core.SafeHyperlink(target) {
			p.style = p.style.ResetURL()
			return
		}
		p.lastURL = strings.Clone(target)
	}
	p.style = p.style.URL(p.lastURL)
}
