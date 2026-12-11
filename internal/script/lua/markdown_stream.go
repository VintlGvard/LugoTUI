package lua

import (
	"github.com/VintlGvard/LugoTUI/internal/text"
	glua "github.com/yuin/gopher-lua"
)

const markdownStreamType = "lugotui.markdown_stream"

func registerMarkdownStream(L *glua.LState, ui *glua.LTable) {
	methods := map[string]glua.LGFunction{
		"append": func(L *glua.LState) int {
			return markdownStreamResult(L, checkMarkdownStream(L).Append(L.CheckString(2)))
		},
		"set_text": func(L *glua.LState) int {
			return markdownStreamResult(L, checkMarkdownStream(L).SetText(L.CheckString(2)))
		},
		"finalize": func(L *glua.LState) int {
			return markdownStreamResult(L, checkMarkdownStream(L).Finalize())
		},
		"source": func(L *glua.LState) int {
			L.Push(glua.LString(checkMarkdownStream(L).Source()))
			return 1
		},
		"document": func(L *glua.LState) int {
			doc, err := checkMarkdownStream(L).Document(text.MarkdownOptions{Width: L.OptInt(2, 0)})
			return pushStyledDocument(L, doc, err)
		},
	}
	table := L.NewTypeMetatable(markdownStreamType)
	L.SetField(table, "__index", L.SetFuncs(L.NewTable(), methods))
	L.SetField(table, "__metatable", glua.LString(markdownStreamType))
	L.SetField(ui, "markdown_stream", L.NewFunction(luaMarkdownStream))
}

func luaMarkdownStream(L *glua.LState) int {
	stream := &text.MarkdownStream{}
	if source := L.OptString(1, ""); source != "" {
		if err := stream.SetText(source); err != nil {
			return markdownStreamResult(L, err)
		}
	}
	value := L.NewUserData()
	value.Value = stream
	L.SetMetatable(value, L.GetTypeMetatable(markdownStreamType))
	L.Push(value)
	return 1
}

func checkMarkdownStream(L *glua.LState) *text.MarkdownStream {
	if stream, ok := L.CheckUserData(1).Value.(*text.MarkdownStream); ok {
		return stream
	}
	L.ArgError(1, "Markdown stream expected")
	return nil
}

func markdownStreamResult(L *glua.LState, err error) int {
	if err != nil {
		L.RaiseError("Markdown stream: %s", err)
	}
	return 0
}
