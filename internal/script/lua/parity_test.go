package lua

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func TestLuaPortableValueHelpers(t *testing.T) {
	script, err := LoadScript(`
local ui = require("ui")
assert(ui.scoped_id("row", "界") == "row.界")
local options = { width = 32, theme = { syntax_keyword = "#102030" } }
local doc = ui.parse_markdown("**Hello**", options)
assert(ui.plain_text(doc) == "Hello")
local stream = ui.markdown_stream("**Hello**")
stream:finalize()
assert(ui.plain_text(stream:document(options)) == ui.plain_text(doc))
assert(not pcall(ui.parse_markdown, "text", { theme = { typo = "red" } }))
return { view = ui.panel{ border_glyphs = {
  top_left = "+", top = "-", top_right = "+",
  left = "|", right = "|", bottom_left = "+", bottom = "-", bottom_right = "+" } } }`,
		"parity.lua", Host{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer script.L.Close()
	if script.Root.Props["border_glyphs"] != core.ASCIIBorder {
		t.Fatalf("border glyphs = %#v", script.Root.Props["border_glyphs"])
	}
}
