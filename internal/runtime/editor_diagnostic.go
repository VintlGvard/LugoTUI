package runtime

import "github.com/VintlGvard/LugoTUI/internal/widgets"

type maskedEditorError struct{ cause error }

func (e maskedEditorError) Error() string { return "masked editor: operation failed" }

func (e maskedEditorError) Unwrap() error { return e.cause }

func maskEditorError(n *widgets.Node, err error) error {
	if err != nil && n != nil && (n.Type == "input" || n.Type == "textarea") && widgets.IsSensitiveNode(n) {
		return maskedEditorError{cause: err}
	}
	return err
}
