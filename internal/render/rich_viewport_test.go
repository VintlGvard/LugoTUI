package render

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/layout"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/VintlGvard/LugoTUI/internal/text"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func TestRichViewportAppliesLinkCapabilityAndClipsStyledTabs(t *testing.T) {
	const link = "https://example.org/docs"
	doc, err := text.ParseANSI("\x1b[44m\t\x1b[49m\x1b]8;;" + link + "\x07\x1b[1mA\x1b]8;;file:///tmp/local\x07B")
	if err != nil {
		t.Fatal(err)
	}
	n := widgets.Viewport("").SetID("vp").SoftWrap(true).Prop("document", doc).Prop("url", "file:///tmp/legacy")
	nodes := map[string]*state.WidgetState{"vp": {}}
	if err := layout.PlaceFrame(n, nodes, 2, 3, false, nil); err != nil {
		t.Fatal(err)
	}
	screen := newCursorSpy(t, 2, 3)
	var cb CellBuffer
	cap := terminal.DefaultCapabilities()
	ctx := widgets.Context{Root: n, State: nodes, Theme: core.DefaultTheme(), Capabilities: cap}
	for _, supports := range []bool{true, false} {
		ctx.Capabilities.Hyperlinks = supports
		Draw(&ctx, &cb, screen, 2, 3, "")
		wantTab := terminal.ApplyStyle(ThemeStyleWithCapabilities(ctx.Theme, n, false, ctx.Capabilities), core.NewStyle().BG("4"), ctx.Capabilities)
		for x := range 2 {
			r, _, s, w := screen.GetContent(x, 0)
			if r != ' ' || w != 1 || s != wantTab || s != s.Url("") {
				t.Fatalf("cell %d of clipped tab: %q width %d style %+v", x, r, w, s)
			}
		}
		wantURL := ""
		if supports {
			wantURL = link
		}
		r, _, a, _ := screen.GetContent(0, 1)
		if r != 'A' || a != a.Bold(true).Url(wantURL) {
			t.Fatalf("link with capability %t: %q %+v", supports, r, a)
		}
		r, _, b, _ := screen.GetContent(1, 1)
		if r != 'B' || b != b.Bold(true).Url("") {
			t.Fatalf("unsafe link should leave styled text, got %q %+v", r, b)
		}
	}
}
