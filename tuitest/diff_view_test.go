package tuitest

import (
	"strings"
	"testing"
	"time"

	"github.com/VintlGvard/LugoTUI/tui"
)

const sampleDiff = "diff --git a/log b/log\n--- a/log\n+++ b/log\n@@ -10,3 +20,3 @@ sample\n first\n-old 界\n+new é\n last\n\\ No newline at end of file"

func TestPilotDiffViewGoLua(t *testing.T) {
	t.Setenv("NO_COLOR", "")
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
			p.AssertGoldenStyled("diff_view")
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

func TestPilotDiffInteractionsGoLua(t *testing.T) {
	source := "diff --git a/log b/log\n@@ -1,12 +1,12 @@ first\n-stable old 👩‍💻\n+stable new 👩‍🚀\n" +
		strings.Repeat(" unchanged\n", 11) + "@@ -30,7 +30,7 @@ middle\n-one\n+two\n" +
		strings.Repeat(" other context\n", 6) + "@@ -60,7 +60,7 @@ last\n-before\n+after\n" + strings.Repeat(" tail context\n", 6)
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.DiffView(source).SetID("diff"))},
		{"Lua", WithSource(`return {view=ui.diff_view{id="diff", text=[=[` + source + `]=]}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := tui.NewVirtualClock(time.Time{})
			clip := &fakeTestClipboard{}
			p := New(t, tc.view, WithSize(64, 6), WithClock(clock), WithClipboard(clip), WithReservedKeys(tui.AppReservedKeys()))
			assertTop := func(want string) {
				t.Helper()
				if line, _, _ := strings.Cut(p.Text(), "\n"); !strings.Contains(line, want) {
					t.Fatalf("top line %q does not contain %q", line, want)
				}
			}
			p.Press("n")
			assertTop("@@ first")
			changed, _ := p.Cell(14, 2)
			unchanged, _ := p.Cell(8, 2)
			emoji, _ := p.Cell(18, 2)
			if changed.Rune != 'n' || changed.Style != changed.Style.Bold(true) || unchanged.Style == changed.Style ||
				emoji.Rune != '👩' || emoji.Style != emoji.Style.Bold(true) || emoji.CombText != "‍🚀" {
				t.Fatalf("intraline styles split or missing: changed=%+v unchanged=%+v emoji=%+v", changed, unchanged, emoji)
			}
			p.Press("z")
			p.AssertContains("7 unchanged lines")
			p.Press("Space")
			p.AssertContains("13 hunk lines hidden")
			p.Press("]", "c")
			assertTop("@@ middle")
			p.Press("[", "c")
			assertTop("@@ first")
			p.AssertContains("13 hunk lines hidden")
			p.Press("Space")
			p.AssertContains("+stable new")
			p.Press("n")
			assertTop("@@ middle")
			p.Press("[", "Escape", "c")
			assertTop("@@ middle")
			p.Press("[")
			p.Advance(2 * time.Second)
			p.Press("c")
			assertTop("@@ middle")
			if got, err := clip.Read(); err != nil || got != source {
				t.Fatalf("copy while folded changed source: %q, %v", got, err)
			}
			p.Press("p")
			assertTop("@@ first")
		})
	}
}

func TestPilotDiffView5000LinesGoLua(t *testing.T) {
	source := "@@ -1,5001 +1,5001 @@ bulk\n" + strings.Repeat(" context row 界\n", 5000) + "-old tail\n+new tail-token"
	for _, tc := range []struct {
		name string
		view Option
	}{
		{"Go", WithView(tui.DiffView(source).SetID("diff").CollapseContext(true))},
		{"Lua", WithSource(`return {view=ui.diff_view{id="diff",collapse_context=true,text=[=[` + source + `]=]}}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clip := &fakeTestClipboard{}
			p := New(t, tc.view, WithSize(88, 10), WithClipboard(clip), WithClock(tui.NewVirtualClock(time.Time{})))
			p.AssertContains("4996 unchanged lines")
			p.AssertContains("+new tail-token")
			p.Press("z")
			if strings.Contains(p.Text(), "tail-token") {
				t.Fatalf("view did not expand the context")
			}
			p.Press("End")
			p.AssertContains("+new tail-token")
			p.Resize(32, 8)
			p.Press("End", "c")
			p.AssertContains("+new tail-token")
			if got, err := clip.Read(); err != nil || got != source {
				t.Fatalf("large diff was truncated: copied %d of %d bytes, error %v", len(got), len(source), err)
			}
		})
	}
}

func TestPilotDiffJumpSelectsHunkWhenScrollIsClamped(t *testing.T) {
	source := "diff --git a/log b/log\n@@ -1 +1 @@ first\n-old1\n+new1\n@@ -10 +10 @@ second\n-old2\n+new2"
	p := New(t, WithView(tui.DiffView(source).SetID("diff")), WithSize(60, 12))
	p.Press("n", "n", "Space")
	p.AssertContains("+new1")
	p.AssertContains("2 hunk lines hidden")
	p.AssertNotContains("+new2")
	p.Press("p", "Space")
	p.AssertNotContains("+new1")
	p.AssertNotContains("+new2")
}
