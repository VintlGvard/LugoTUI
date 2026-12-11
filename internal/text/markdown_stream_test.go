package text

import (
	"errors"
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func assertMarkdownDocument(t *testing.T, got, want core.StyledDocument) {
	t.Helper()
	if got.PlainText() != want.PlainText() {
		t.Fatalf("stream:\n%q\none-shot:\n%q", got.PlainText(), want.PlainText())
	}
	for i := range got.PlainText() {
		a, _ := got.SpanAt(i)
		b, _ := want.SpanAt(i)
		if a != b {
			t.Fatalf("style at %d: %+v != %+v", i, a, b)
		}
	}
}

func TestMarkdownStreamEquivalence(t *testing.T) {
	for _, source := range []string{
		"[first][late]\r\n\r\n## Title\r\n\r\nitem\n---\n\n- first\n\n  continuation\n- next\n\n" +
			"名 | Head\n:--- | ---:\n👩‍💻 | é\n\n```go\nfunc main() {}\n\n```\n\n[late]: https://example.org\n",
		"~~~go\r\n```\r\n\r\nvar unicode = \"👩‍💻é\"\n",
		"> outer\n> > inner\n> >\n> > paragraph\n\n    indented\n\n    block\n\n[label]\n\n[label]: <https://example.org> 'title'",
		"[a]\n\n# safe\n\n[a]: https://example.com/first\n\n[a]: https://example.com/second\n\n[a]",
		"Intro\n\n<script>\n\n# still raw\n</script>\n\n---\n\n[a](javascript:bad) [unfinished",
	} {
		for _, chunkSize := range []int{1, 2, 7, 37, 4096} {
			var stream MarkdownStream
			for i := 0; i < len(source); i += chunkSize {
				if err := stream.Append(source[i:min(i+chunkSize, len(source))]); err != nil {
					t.Fatal(err)
				}
			}
			if err := stream.Finalize(); err != nil {
				t.Fatal(err)
			}
			for _, width := range []int{0, 17} {
				options := MarkdownOptions{Width: width}
				got, err := stream.Document(options)
				if err != nil {
					t.Fatal(err)
				}
				want, err := ParseMarkdown(source, options)
				if err != nil {
					t.Fatal(err)
				}
				assertMarkdownDocument(t, got, want)
				if err := stream.Finalize(); err != nil {
					t.Fatal(err)
				}
				again, err := stream.Document(options)
				if err != nil || again != got || stream.Source() != source {
					t.Fatal("Finalize did not retain the exact document and source")
				}
			}
		}
	}
}

func TestMarkdownStreamInvalidatesOnlyDependentBlocks(t *testing.T) {
	var s MarkdownStream
	if err := s.SetText("[a]\n\nstable **block**\n\n# end\n"); err != nil {
		t.Fatal(err)
	}
	old, err := s.Document()
	if err != nil {
		t.Fatal(err)
	}
	block, err := s.Block(1)
	if err != nil || block.Document.PlainText() != "stable block" {
		t.Fatalf("block: %+v, %v", block, err)
	}
	stable := block.Document
	for _, chunk := range []string{"\n[a]: https://example.o", "rg\n", "\n# following\n"} {
		if err := s.Append(chunk); err != nil {
			t.Fatal(err)
		}
		got, err := s.Document()
		if err != nil {
			t.Fatal(err)
		}
		want, err := ParseMarkdown(s.Source())
		if err != nil {
			t.Fatal(err)
		}
		assertMarkdownDocument(t, got, want)
	}
	block, err = s.Block(1)
	if err != nil || block.Document != stable || old.PlainText() != "[a]\n\nstable block\n\nend" {
		t.Fatal("unrelated block cache or immutable snapshot changed")
	}
	if err := s.Append(strings.Repeat("x", core.MaxText)); !errors.Is(err, ErrMarkdownLimit) ||
		!strings.HasSuffix(s.Source(), "# following\n") {
		t.Fatalf("oversize append was not atomic: %v", err)
	}
	if err := s.SetText("new"); err != nil || s.Source() != "new" {
		t.Fatalf("replacement: %q, %v", s.Source(), err)
	}
}

func TestMarkdownStreamLargeActiveTail(t *testing.T) {
	const fence = "# Initial\n\n```go\n"
	var s MarkdownStream
	if err := s.SetText(fence); err != nil {
		t.Fatal(err)
	}
	var scanned int
	for range 2000 {
		before := s.lastScan
		if err := s.Append("var x = 1\n"); err != nil {
			t.Fatal(err)
		}
		if s.lastScan != before && s.tail.end-s.tail.start > 2048 {
			scanned += s.lastScan - s.tail.start
		}
		doc, err := s.Document()
		if err != nil || doc.ByteSize() < len(s.source) {
			t.Fatalf("snapshot exceeded input budget: %v", err)
		}
	}
	if scanned > 7*len(s.source) {
		t.Fatalf("active-tail scans read %d bytes for %d bytes of input", scanned, len(s.source))
	}
	if err := s.Append("```\n\n# Complete"); err != nil {
		t.Fatal(err)
	}
	if err := s.Finalize(); err != nil {
		t.Fatal(err)
	}
	want, err := ParseMarkdown(s.Source())
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Document()
	if err != nil {
		t.Fatal(err)
	}
	assertMarkdownDocument(t, got, want)
}

func TestMarkdownStreamRollbackKeepsBlockCount(t *testing.T) {
	var s MarkdownStream
	if err := s.SetText("# First\n\n# Last\n"); err != nil {
		t.Fatal(err)
	}
	count := s.BlockCount()
	restore := CaptureMarkdownStream(&s)
	if err := s.SetText(""); err != nil {
		t.Fatal(err)
	}
	restore()
	if got := s.BlockCount(); got != count || got == 0 {
		t.Fatalf("restored block count = %d, want %d", got, count)
	}
	block, err := s.Block(count - 1)
	if err != nil || block.Document.PlainText() != "Last" {
		t.Fatalf("restored tail = %+v, %v", block, err)
	}
}

func TestMarkdownStreamWidthAndThemeRebuildSameBlock(t *testing.T) {
	const source = "```go\nvar answer = 42\n```\n\nname | value\n:--- | ---:\nlong value | 42\n\n# tail\n"
	var s MarkdownStream
	if err := s.SetText(source); err != nil {
		t.Fatal(err)
	}
	before, err := s.Block(0)
	if err != nil {
		t.Fatal(err)
	}
	options := MarkdownOptions{Width: 12, Theme: core.Theme{SyntaxKeyword: "#990099"}}
	after, err := s.Block(0, options)
	if err != nil || before.ID != after.ID || !after.Stable || before.Document == after.Document {
		t.Fatalf("block identity or theme cache: %+v -> %+v, %v", before, after, err)
	}
	want, err := ParseMarkdown(source, options)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Document(options)
	if err != nil {
		t.Fatal(err)
	}
	assertMarkdownDocument(t, got, want)
}

func FuzzMarkdownStream(f *testing.F) {
	for _, seed := range []string{
		"[a]\n\nT\n===\n\n[a]: /local\n",
		"- a\n\n  b\n\n- c\n\n| a | b |\n| :- | -: |\n| 👩‍💻 | é |\n",
		"```go\r\nvar n = 1\r\n```\n\n[ok][x]\n[x]: https://example.org\n",
		">\x1b]8;;https://x\ahello\xff&#x9b;\n\n<pre>\n\n# raw\n</pre>\n\n# title",
	} {
		f.Add(seed, uint8(1), uint8(19))
	}
	f.Fuzz(func(t *testing.T, source string, chunk, width uint8) {
		if len(source) > 8192 {
			t.Skip()
		}
		options := MarkdownOptions{Width: int(width)}
		want, err := ParseMarkdown(source, options)
		if errors.Is(err, ErrMarkdownLimit) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		var s MarkdownStream
		step := int(chunk) + 1
		for i := 0; i < len(source); i += step {
			if err := s.Append(source[i:min(i+step, len(source))]); err != nil {
				if errors.Is(err, ErrMarkdownLimit) {
					return
				}
				t.Fatal(err)
			}
		}
		if err := s.Finalize(); err != nil {
			t.Fatal(err)
		}
		if s.Source() != source {
			t.Fatalf("source changed: %q != %q", s.Source(), source)
		}
		got, err := s.Document(options)
		if err != nil {
			t.Fatal(err)
		}
		assertMarkdownDocument(t, got, want)
	})
}
