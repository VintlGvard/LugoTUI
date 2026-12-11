package runtime

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestRichViewportRejectsInvalidDocumentsAndRollsBack(t *testing.T) {
	r, err := Load(`
return {
  view=ui.viewport{id="vp", document=ui.parse_ansi("initial")},
  actions={
    invalid=function()
      ui.patch("vp", {document=ui.parse_ansi("not committed")})
      ui.patch("vp", {document={"not a document"}})
    end,
    bad_span=function()
      ui.patch("vp", {document=ui.styled_document {{spans={{text="bad", style={bold="yes"}}}}}})
    end,
    too_large=function()
      ui.patch("vp", {document=ui.parse_ansi(string.rep("x", 530000)), text=string.rep("y", 530000)})
    end
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	r.Layout(12, 4)
	before := widgets.CachedViewport(r.State["vp"])
	revision := r.Revision
	for _, tc := range []struct{ action, message string }{
		{"invalid", "document must come from"},
		{"bad_span", "style.bold must be boolean"},
		{"too_large", "text exceeds 1 MiB"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			if err := r.Action(tc.action, nil); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("action %s error = %v, want %q", tc.action, err, tc.message)
			}
			assertRichViewportUnchanged(t, r, before, revision)
		})
	}
	large := strings.Repeat("a", core.MaxText/2+1)
	doc, err := text.ParseANSI(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Patch("vp", map[string]any{"document": doc, "text": large}); err == nil || !strings.Contains(err.Error(), "text exceeds") {
		t.Fatalf("Go patch did not enforce the aggregate document budget: %v", err)
	}
	assertRichViewportUnchanged(t, r, before, revision)
}

func assertRichViewportUnchanged(t *testing.T, r *Runtime, before *widgets.ViewportProjection, revision uint64) {
	t.Helper()
	doc, ok := widgets.RichViewportDocument(r.Nodes["vp"])
	if !ok || doc.PlainText() != "initial" || r.Revision != revision || widgets.CachedViewport(r.State["vp"]) != before {
		t.Fatalf("invalid document mutated committed state: doc=%q rev=%d", doc.PlainText(), r.Revision)
	}
}
