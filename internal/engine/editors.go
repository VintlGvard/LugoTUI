package engine

import (
	"github.com/VintlGvard/LugoTUI/internal/widgets/editors"
	"github.com/gdamore/tcell/v2"
)

func validateEditor(n *Node) error { return editors.Validate(n) }

func editorValidation(n *Node, value string) string { return editors.Validation(n, value) }

func editorGraphemes(n *Node, s *WidgetState) []string { return editors.Graphemes(n, s) }

func editorDisplay(n *Node, s *WidgetState) string { return editors.Display(n, s) }

func editorPrompt(n *Node) string { return editors.Prompt(n) }

func editorSuggestions(n *Node, s *WidgetState) []string { return editors.Suggestions(n, s) }

func editorSuggestion(n *Node, s *WidgetState) string { return editors.Suggestion(n, s) }

func editorInsert(n *Node, s *WidgetState, text string) (bool, error) {
	return editors.Insert(n, s, text)
}

func editorWord(g []string, cursor, direction int) int { return editors.Word(g, cursor, direction) }

func (r *Runtime) editorKey(n *Node, e *tcell.EventKey) (bool, error) {
	ctx := r.widgetContext()
	handled, err := editors.HandleKey(ctx, n, e)
	r.syncWidgetContext(ctx)
	return handled, err
}

func editorLinePrefix(n *Node, value string, line int) string {
	return editors.LinePrefix(n, value, line)
}

func editorPrefixWidth(n *Node, value string) int { return editors.PrefixWidth(n, value) }

func editorRect(n *Node, s *WidgetState) Rect { return editors.Rect(n, s) }

func editorIndex(n *Node, s *WidgetState, width int) ([]string, [][2]int) {
	return editors.Index(n, s, width)
}
