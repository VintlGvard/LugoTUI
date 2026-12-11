package input

import (
	"slices"
	"strings"
	"time"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

const DefaultChordTimeout = time.Second

type ChordStatus int

const (
	ChordNone ChordStatus = iota
	ChordPending
	ChordMatched
	ChordCancelled
	ChordMismatch
)

type ChordState struct {
	Clock     core.Clock
	Leader    string
	Timeout   time.Duration
	history   []*tcell.EventKey
	tokens    []string
	deadline  time.Time
	diffOwner string
}

func (s *ChordState) now() time.Time {
	if s != nil && s.Clock != nil {
		return s.Clock.Now()
	}
	return time.Now()
}

func (s *ChordState) effectiveTimeout() time.Duration {
	if s != nil && s.Timeout > 0 {
		return s.Timeout
	}
	return DefaultChordTimeout
}

func (s ChordState) Clone() ChordState {
	s.history = slices.Clone(s.history)
	s.tokens = slices.Clone(s.tokens)
	return s
}

func (s *ChordState) Active() bool {
	return s != nil && len(s.history) > 0
}

func (s *ChordState) Pending() string {
	if s == nil || len(s.tokens) == 0 {
		return ""
	}
	return strings.Join(s.tokens, " ")
}

func (s *ChordState) Deadline() time.Time {
	if !s.Active() {
		return time.Time{}
	}
	return s.deadline
}

func (s *ChordState) Reset() {
	if s == nil {
		return
	}
	for i := range s.history {
		s.history[i] = nil
	}
	s.history = s.history[:0]
	s.tokens = s.tokens[:0]
	s.deadline = time.Time{}
	s.diffOwner = ""
}

func (s *ChordState) Expire(now time.Time) bool {
	if !s.Active() || s.deadline.IsZero() || now.Before(s.deadline) {
		return false
	}
	s.Reset()
	return true
}

func splitChordTokens(pattern string) []string {
	var tokens []string
	start := -1
	bracketDepth := 0
	for i := 0; i < len(pattern); i++ {
		ch := pattern[i]
		if ch == '[' {
			bracketDepth++
		} else if ch == ']' && bracketDepth > 0 {
			bracketDepth--
		}
		if bracketDepth == 0 && (ch == ' ' || ch == '\t') {
			if start >= 0 {
				tokens = append(tokens, pattern[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		tokens = append(tokens, pattern[start:])
	}
	return tokens
}

func parseChordSteps(pattern, leader string) ([]terminal.KeySpec, bool) {
	rawTokens := splitChordTokens(strings.TrimSpace(pattern))
	if len(rawTokens) == 0 {
		return nil, false
	}
	expanded := make([]string, 0, len(rawTokens))
	for i, tok := range rawTokens {
		if i == 0 && strings.EqualFold(tok, "leader") {
			if leader == "" {
				return nil, false
			}
			leaderTokens := splitChordTokens(strings.TrimSpace(leader))
			if len(leaderTokens) == 0 {
				return nil, false
			}
			expanded = append(expanded, leaderTokens...)
			continue
		}
		expanded = append(expanded, tok)
	}
	steps := make([]terminal.KeySpec, len(expanded))
	for i, tok := range expanded {
		spec := terminal.ParseKeySpec(tok)
		if !spec.Valid() {
			return nil, false
		}
		steps[i] = spec
	}
	return steps, true
}
