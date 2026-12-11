package tuitest

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

const sampleDiff = "diff --git a/log b/log\n--- a/log\n+++ b/log\n@@ -10,3 +20,3 @@ sample\n first\n-old 界\n+new é\n last\n\\ No newline at end of file"

func TestPilotDiffViewGoLua(t *testing.T) {
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.DiffView(sampleDiff).SetID("diff"))},
		{"Lua", WithSource(`return {view=ui.diff_view{id="diff", text=[=[` + sampleDiff + `]=]}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clip := &fakeTestClipboard{}
			p := New(t, tc.view, WithSize(88, 12), WithClock(tui.NewVirtualClock(time.Time{})),
				WithClipboard(clip), WithReservedKeys(tui.AppReservedKeys()))
			wide := strings.Split(p.Text(), "\n")
			if len(wide) < 8 || !strings.Contains(wide[5], "11 -old 界") || !strings.Contains(wide[5], "21 +new é") {
				t.Fatalf("side-by-side changed row or numbers missing:\n%s", p.Text())
			}
			p.AssertContains("No newline at end of file")
			p.Drag(47, 5, 51, 5)
			p.Press("Ctrl+C")
			if got, err := clip.Read(); err != nil || got != "+new" {
				t.Fatalf("right pane selection = %q, %v", got, err)
			}
			p.Resize(48, 12)
			p.Advance(20 * time.Millisecond)
			narrow := strings.Split(p.Text(), "\n")
			if len(narrow) < 9 || !strings.Contains(narrow[5], "-old 界") || !strings.Contains(narrow[6], "+new é") || strings.Contains(narrow[5], "+new") {
				t.Fatalf("unified fallback missing:\n%s", p.Text())
			}
			p.Press("c")
			if got, err := clip.Read(); err != nil || got != sampleDiff {
				t.Fatalf("copy = %q, %v", got, err)
			}
		})
	}
}

func TestPilotDiffViewBinaryAndMalformedFallback(t *testing.T) {
	raw := "diff --git a/b b/b\nGIT binary patch\nliteral 48\nopaque-payload\nIndex: log\n@@ broken\n+plain\n\x1b]52;c;ignored\a"
	p := New(t, WithView(tui.DiffView(raw).SetID("diff").DiffMode("side_by_side")), WithSize(48, 10))
	p.AssertContains("GIT binary patch")
	p.AssertContains("@@ broken")
	p.AssertContains("+plain")
	if strings.Contains(p.Text(), "opaque-payload") || strings.Contains(p.Text(), "ignored") {
		t.Fatalf("untrusted payload was rendered: %q", p.Text())
	}
}
