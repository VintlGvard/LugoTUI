package text

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func TestMarkdownCommonMarkGFM(t *testing.T) {
	source := "# Title\n\nHello *world*, **bold**, ~~old~~, `x &amp;`, &amp;.\n\n" +
		"> A quote\n\n3. One\n4. Two\n\n- [x] Done\n- [ ] Next\n\n" +
		"a | bb\n:-- | --:\nwide | 界\n\n---\n\n~~~go\nfunc main() {}\n~~~\n\n" +
		"[good][ref] ![alt](https://example.org/a.png)\n\n[ref]: https://example.org\n"
	doc, err := ParseMarkdown(source)
	if err != nil {
		t.Fatal(err)
	}
	plain := doc.PlainText()
	for _, want := range []string{"Title", "Hello world, bold, old, x &amp;, &.", "│ A quote", "3. One\n4. Two",
		"• [x] Done\n• [ ] Next", "a    │ bb", "wide │ 界", "───", "func main() {}", "good [image: alt]"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing %q in %q", want, plain)
		}
	}
	style, _ := doc.SpanAt(strings.Index(plain, "good"))
	if url, _ := style.GetURL(); url != "https://example.org" {
		t.Errorf("reference URL = %q", url)
	}
	style, _ = doc.SpanAt(strings.Index(plain, "func"))
	if style != NewSyntaxPalette(core.Theme{})[SyntaxKeyword] {
		t.Errorf("code keyword style = %+v", style)
	}
}

func TestMarkdownUntrusted(t *testing.T) {
	doc, err := ParseMarkdown("<script>not visible</script>\n\n<b>label</b> [bad](javascript&#58;alert%281%29) " +
		"[relative](/test) &#27;[31m \x1b]8;;https://evil.example\aLINK\x1b]8;;\a \xff ![safe](file:///etc/passwd)")
	if err != nil {
		t.Fatal(err)
	}
	plain := doc.PlainText()
	if strings.Contains(plain, "not visible") || strings.Contains(plain, "<b>") ||
		strings.Contains(plain, "evil.example") || !strings.Contains(plain, "label bad relative") {
		t.Fatalf("unsafe or lost text: %q", plain)
	}
	for i, r := range plain {
		if core.IsTerminalControl(r) && r != '\n' && r != '\t' {
			t.Fatalf("terminal control at %d: %U", i, r)
		}
		style, _ := doc.SpanAt(i)
		if url, _ := style.GetURL(); url != "" {
			t.Fatalf("unexpected URL %q", url)
		}
	}
}

func TestMarkdownLimits(t *testing.T) {
	for _, source := range []string{
		strings.Repeat("x", core.MaxText+1),
		strings.Repeat("> ", 80) + "nested",
		strings.Repeat("a | ", 40) + "a\n" + strings.Repeat("--- | ", 40) + "---",
	} {
		if _, err := ParseMarkdown(source); err == nil {
			t.Errorf("accepted over-limit source (%d bytes)", len(source))
		}
	}
}
