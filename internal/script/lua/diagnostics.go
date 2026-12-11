package lua

import (
	"path"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	glua "github.com/yuin/gopher-lua"
)

func luaCallsite(L *glua.LState) core.SourceLocation {
	for level := 1; level <= 8; level++ {
		frame, ok := L.GetStack(level)
		if !ok {
			break
		}
		if _, err := L.GetInfo("Sl", frame, glua.LNil); err != nil || frame.CurrentLine <= 0 {
			continue
		}
		name := strings.TrimPrefix(frame.Source, "@")
		if name == "" || strings.HasPrefix(name, "<") || strings.HasPrefix(name, "=") {
			break
		}
		file := path.Base(strings.ReplaceAll(name, `\`, "/"))
		return core.SourceLocation{File: core.DiagnosticLabel(file), Line: frame.CurrentLine}
	}
	return core.SourceLocation{}
}
