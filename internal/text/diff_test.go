package text

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseDiffLineNumbersAndFallback(t *testing.T) {
	source := "diff --git a/one b/one\r\n--- a/one\r\n+++ b/one\r\n@@ -7,3 +9,3 @@ method\r\n both\r\n--- old content\r\n+++ new content\r\n last\r\n\\ No newline at end of file\r\n+outside\n@@ -2147483647,2 +1 @@\n-extra\ndiff --git a/two b/two\nGIT binary patch\nliteral 42\nopaque\nIndex: three\n@@ -0,0 +34 @@\n+added"
	d := ParseDiff(source)
	if len(d.Lines) != 19 || d.MaxNumber != 34 || len(d.Hunks) != 2 || d.Hunks[0] != (DiffHunk{Start: 3, End: 9}) {
		t.Fatalf("unexpected record counts: %+v", d)
	}
	for _, tc := range []struct {
		at, old, new int
		kind         SyntaxKind
		isHidden     bool
	}{
		{3, 0, 0, SyntaxDiffHunk, false}, {4, 7, 9, SyntaxDiffContext, false},
		{5, 8, 0, SyntaxDiffRemove, false}, {6, 0, 10, SyntaxDiffAdd, false},
		{8, 0, 0, SyntaxComment, false}, {9, 0, 0, SyntaxPlain, false},
		{10, 0, 0, SyntaxPlain, false}, {14, 0, 0, SyntaxPlain, true},
		{15, 0, 0, SyntaxPlain, true}, {16, 0, 0, SyntaxDiffHeader, false},
		{18, 0, 34, SyntaxDiffAdd, false},
	} {
		got := d.Lines[tc.at]
		if int(got.Old) != tc.old || int(got.New) != tc.new || got.Kind != tc.kind || got.Hidden != tc.isHidden {
			t.Fatalf("line %d: %+v, want %+v", tc.at, got, tc)
		}
	}
	if got := d.LineText(5); got != "--- old content" || d.Source != source {
		t.Fatalf("line %q changed the original source", got)
	}
}

func FuzzParseDiff(f *testing.F) {
	for _, seed := range []string{"", "@@ -0,0 +1 @@\n+👩‍💻", "@@ -2147483647,2 +3 @@\n-!", "GIT binary patch\n\x1b[1mdata\nIndex: a", "@@ -2,3 +8,3 @@\n é\n-old\n+new"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 64<<10 {
			t.Skip()
		}
		source := SanitizeSource(raw).PlainText()
		doc := ParseDiff(source)
		if doc.Source != source || len(doc.Lines) != strings.Count(source, "\n")+1 {
			t.Fatalf("source or line count changed")
		}
		for i, line := range doc.Lines {
			plain := doc.LineText(i)
			if strings.Contains(plain, "\n") || int(line.Old) > doc.MaxNumber || int(line.New) > doc.MaxNumber {
				t.Fatalf("bad line %d: %+v", i, line)
			}
			end := line.Offset + 1
			for _, span := range doc.Intraline(i) {
				if span.Start < end || span.Start >= span.End || span.End > line.Offset+uint32(len(plain)) ||
					!utf8.RuneStart(source[span.Start]) || span.End < uint32(len(source)) && !utf8.RuneStart(source[span.End]) {
					t.Fatalf("invalid intraline range in line %d: %+v", i, span)
				}
				end = span.End
			}
		}
		end := 0
		for _, hunk := range doc.Hunks {
			if hunk.Start < end || hunk.End <= hunk.Start || hunk.End > len(doc.Lines) || doc.Lines[hunk.Start].Kind != SyntaxDiffHunk {
				t.Fatalf("bad hunk %+v", hunk)
			}
			end = hunk.End
		}
	})
}

func TestDiffIntralineMarksSeparateWordsAndBounds(t *testing.T) {
	long := strings.Repeat("component + ", 300)
	source := "@@ -1,2 +1,2 @@\n-constant(old) + keep + timeout\n+constant(new) + keep + deadline\n-" + long + "a\n+" + long + "b"
	d := ParseDiff(source)
	for _, tc := range []struct {
		line int
		want string
	}{{1, "old|timeout"}, {2, "new|deadline"}, {3, ""}, {4, ""}} {
		var changes []string
		for _, span := range d.Intraline(tc.line) {
			changes = append(changes, source[span.Start:span.End])
		}
		if got := strings.Join(changes, "|"); got != tc.want {
			t.Fatalf("changed tokens on line %d = %q, want %q", tc.line, got, tc.want)
		}
	}
}

func BenchmarkParseDiff5000(b *testing.B) {
	source := "diff --git a/sample.go b/sample.go\n@@ -1,3332 +1,3332 @@ sample\n" +
		strings.Repeat(" const limit = defaults.Limit\n-old := longRequest(retry, wait, limit, strategy)\n+new := longRequest(retry, wait2, limit, policy)\n", 1666)
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	for b.Loop() {
		_ = ParseDiff(source)
	}
}
