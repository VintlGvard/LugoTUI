package runtime

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestLuaMarkdownStreamRollback(t *testing.T) {
	r, err := Load(`
local stream = ui.markdown_stream("# Initial\n\nBody")
local alias = stream
return {
  view=ui.viewport{id="vp", document=stream:document()},
  actions={
    fail=function()
      alias:append("\n\n[bad]: https://example.org")
      alias:finalize()
      ui.patch("vp", {document=alias:document()})
      error("reject stream update")
    end,
    fail_replace=function()
      alias:set_text("different")
      error("reject replacement")
    end,
    next=function()
      assert(stream:source() == "# Initial\n\nBody")
      stream:append("\n\n**next**\n")
      ui.patch("vp", {document=stream:document()})
    end
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	for _, action := range []string{"fail", "fail_replace"} {
		if err := r.Action(action, nil); err == nil || !strings.Contains(err.Error(), "reject") {
			t.Fatalf("%s: %v", action, err)
		}
		doc, ok := widgets.RichViewportDocument(r.Nodes["vp"])
		if !ok || doc.PlainText() != "Initial\n\nBody" {
			t.Fatalf("failed action published document %q", doc.PlainText())
		}
	}
	if err := r.Action("next", nil); err != nil {
		t.Fatal(err)
	}
	doc, _ := widgets.RichViewportDocument(r.Nodes["vp"])
	if doc.PlainText() != "Initial\n\nBody\n\nnext" {
		t.Fatalf("successful action: %q", doc.PlainText())
	}
}
