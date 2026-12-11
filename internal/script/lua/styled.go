package lua

import (
	"errors"
	"fmt"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
	glua "github.com/yuin/gopher-lua"
)

func luaCodeBlock(L *glua.LState) int {
	t := L.CheckTable(1)
	if t.RawGetString("language") == glua.LNil {
		t.RawSetString("language", glua.LString(""))
	}
	t.RawSetString("type", glua.LString("viewport"))
	L.Push(t)
	return 1
}

func luaDiffView(L *glua.LState) int {
	t := L.CheckTable(1)
	if t.RawGetString("diff_mode") == glua.LNil {
		t.RawSetString("diff_mode", glua.LString("auto"))
	}
	for _, key := range [...]string{"show_line_numbers", "soft_wrap"} {
		if t.RawGetString(key) == glua.LNil {
			t.RawSetString(key, glua.LBool(true))
		}
	}
	t.RawSetString("type", glua.LString("viewport"))
	L.Push(t)
	return 1
}

func luaParseANSI(L *glua.LState) int {
	doc, err := text.ParseANSI(L.CheckString(1))
	return pushStyledDocument(L, doc, err)
}

func luaParseMarkdown(L *glua.LState) int {
	doc, err := text.ParseMarkdown(L.CheckString(1), checkMarkdownOptions(L, 2))
	return pushStyledDocument(L, doc, err)
}

func checkMarkdownOptions(L *glua.LState, index int) text.MarkdownOptions {
	value := L.Get(index)
	if value == glua.LNil {
		return text.MarkdownOptions{}
	}
	if _, ok := value.(glua.LNumber); ok {
		return text.MarkdownOptions{Width: checkScrollOffset(L, index)}
	}
	options := L.CheckTable(index)
	var out text.MarkdownOptions
	for key, val := options.Next(glua.LNil); key != glua.LNil; key, val = options.Next(key) {
		switch key {
		case glua.LString("width"):
			width, ok := val.(glua.LNumber)
			if !ok || width != glua.LNumber(int(width)) {
				L.ArgError(index, "Markdown width must be an integer")
			}
			out.Width = int(width)
		case glua.LString("theme"):
			theme, err := readTheme(val, &Budget{})
			if err != nil {
				L.ArgError(index, err.Error())
			}
			out.Theme = theme
		default:
			L.ArgError(index, "unknown Markdown option")
		}
	}
	return out
}

func luaPlainText(L *glua.LState) int {
	doc, err := readStyledDocument(L.Get(1), &Budget{})
	if err != nil {
		L.ArgError(1, err.Error())
	}
	L.Push(glua.LString(doc.PlainText()))
	return 1
}

func luaStyledDocument(L *glua.LState) int {
	value, err := LuaPlain(L.CheckTable(1), 0)
	if err != nil {
		return pushStyledDocument(L, core.StyledDocument{}, err)
	}
	doc, err := styledDocumentFromValue(value)
	return pushStyledDocument(L, doc, err)
}

func pushStyledDocument(L *glua.LState, doc core.StyledDocument, err error) int {
	if err != nil {
		L.RaiseError("styled document: %s", err)
	}
	value := L.NewUserData()
	value.Value = doc
	L.Push(value)
	return 1
}

func readStyledDocument(value glua.LValue, budget *Budget) (core.StyledDocument, error) {
	if opaque, ok := value.(*glua.LUserData); ok {
		if doc, ok := opaque.Value.(core.StyledDocument); ok {
			if err := budget.take(value); err != nil {
				return core.StyledDocument{}, err
			}
			return doc, budget.takeText(doc.ByteSize())
		}
	}
	return core.StyledDocument{}, errors.New("document must come from ui.styled_document, ui.parse_ansi or ui.parse_markdown")
}

func styledDocumentFromValue(value any) (core.StyledDocument, error) {
	values, ok := styledArray(value)
	if !ok {
		return core.StyledDocument{}, errors.New("expected an array of styled lines")
	}
	lines := make([]core.StyledLine, len(values))
	for i, value := range values {
		line, err := styledLineFromValue(value)
		if err != nil {
			return core.StyledDocument{}, fmt.Errorf("line %d: %w", i+1, err)
		}
		lines[i] = line
	}
	return core.NewStyledDocument(lines...)
}

func styledLineFromValue(value any) (core.StyledLine, error) {
	line, ok := value.(map[string]any)
	if !ok || len(line) != 1 {
		return core.StyledLine{}, errors.New("expected a styled line with spans")
	}
	values, ok := styledArray(line["spans"])
	if !ok {
		return core.StyledLine{}, errors.New("spans must be an array")
	}
	if err := core.ValidateProp("", "spans", values, nil); err != nil {
		return core.StyledLine{}, err
	}
	spans := make([]core.StyledSpan, len(values))
	for i, value := range values {
		props := value.(map[string]any)
		s, ok := props["text"].(string)
		if !ok {
			return core.StyledLine{}, fmt.Errorf("span %d: text is required", i+1)
		}
		spans[i] = core.StyledSpan{Text: s, Style: core.StyleFromProps(props)}
	}
	return core.StyledLine{Spans: spans}, nil
}

func styledArray(value any) ([]any, bool) {
	if arr, ok := value.([]any); ok {
		return arr, true
	}
	obj, ok := value.(map[string]any)
	return nil, ok && len(obj) == 0
}
