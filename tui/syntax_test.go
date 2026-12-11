package tui_test

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/tui"
)

func TestBuiltinSyntaxLanguages(t *testing.T) {
	for _, tc := range []struct {
		lang, source string
		want         []string
	}{
		{"Go", "package main\nvar x = `a\nb` /* one\ntwo */\nprintln(0x2a)", []string{"package:1", "var:1", "`a\nb`:2", "/* one\ntwo */:3", "println:6", "0x2a:4"}},
		{"lua", "local x = [==[a\nb]==] --[=[c\nd]=]\nreturn 42", []string{"local:1", "[==[a\nb]==]:2", "--[=[c\nd]=]:3", "return:1", "42:4"}},
		{"json", `{"x": [-1.5e-2, false, null]}`, []string{`"x":2`, "-1.5e-2:4", "false:1", "null:1"}},
		{"yml", "answer: true # note\nlabel: 'it''s text'", []string{"answer:5", "true:1", "# note:3", "label:5", "'it''s text':2"}},
		{"yaml", "body: |\n  literal: # letters\n  more\nend: no", []string{"body:5", "|\n  literal: # letters\n  more:2", "end:5", "no:1"}},
		{"bash", "if true; then echo 'line\nother'; fi # note", []string{"if:1", "true:1", "then:1", "echo:6", "'line\nother':2", "fi:1", "# note:3"}},
		{"py", "def f():\n    return \"\"\"a\nb\"\"\" # note", []string{"def:1", "f:6", "return:1", "\"\"\"a\nb\"\"\":2", "# note:3"}},
		{"javascript", "const π = `a\nb`; // note\nrun(2)", []string{"const:1", "`a\nb`:2", "// note:3", "run:6", "2:4"}},
		{"TypeScript", "interface T { value: string }", []string{"interface:1", "string:5"}},
		{"SQL", "SeLeCt 'isn''t', 12 FROM t -- note", []string{"SeLeCt:1", "'isn''t':2", "12:4", "FROM:1", "-- note:3"}},
		{"diff", "--- a\n+++ b\n@@ -1 +1 @@\n-old\n+new", []string{"--- a:10", "+++ b:10", "@@ -1 +1 @@:11", "-old:8", "+new:7"}},
		{"made-up", "return 1 /* text */", nil},
		{"go", "\"unclosed\nreturn 界var\n/* rest", []string{"\"unclosed:2", "return:1", "/* rest:3"}},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			var got []string
			tui.NewSyntaxHighlighter(tc.lang).Highlight(tc.source, func(token tui.SyntaxToken) bool {
				got = append(got, fmt.Sprintf("%s:%d", tc.source[token.Start:token.End], token.Kind))
				return true
			})
			if strings.Join(got, "\x00") != strings.Join(tc.want, "\x00") {
				t.Fatalf("tokens = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSyntaxStylesAndEarlyStop(t *testing.T) {
	theme := tui.DefaultTheme()
	theme.SyntaxKeyword = "#123456"
	if color, ok := tui.SyntaxKeyword.Style(theme).Foreground(); !ok || color != theme.SyntaxKeyword {
		t.Fatalf("keyword color = %q, %v", color, ok)
	}
	n := 0
	tui.NewSyntaxHighlighter("go").Highlight("var a = 1; var b = 2", func(token tui.SyntaxToken) bool {
		n++
		if token.Kind != tui.SyntaxKeyword || token.Start != 0 || token.End != 3 {
			t.Fatalf("first token: %+v", token)
		}
		return false
	})
	if n != 1 {
		t.Fatalf("lexer made %d calls after early stop", n)
	}
}

func FuzzSyntaxHighlighter(f *testing.F) {
	f.Add("lua", "--[=[α\n界]=]\nreturn 2")
	f.Add("go", "race👩‍💻\n/*\x00\xff*/\nvar x = `test\n`")
	f.Add("python", "\"\"\"a\n'xx'\x1b[31m")
	f.Add("diff", "diff --git a b\n@@ -1 +1 @@\n-α\n+β\n")
	f.Add("sql", "SELECT 'it''s here'\nFROM table WHERE n>=-12.42e+2")
	f.Add("yaml", "name: |\n  data\n  here\nother: no")
	f.Fuzz(func(t *testing.T, language, source string) {
		if len(source) > 1<<20 || len(language) > 1024 {
			return
		}
		previous := 0
		validUTF8 := utf8.ValidString(source)
		tui.NewSyntaxHighlighter(language).Highlight(source, func(token tui.SyntaxToken) bool {
			if token.Start < previous || token.End <= token.Start || token.End > len(source) ||
				token.Kind <= tui.SyntaxPlain || token.Kind > tui.SyntaxDiffHunk {
				t.Fatalf("invalid token %+v after offset %d (source length %d)", token, previous, len(source))
			}
			if validUTF8 && (!utf8.RuneStart(source[token.Start]) || token.End < len(source) && !utf8.RuneStart(source[token.End])) {
				t.Fatalf("token splits UTF-8: %+v", token)
			}
			previous = token.End
			return true
		})
	})
}

func BenchmarkSyntaxHighlighter5000(b *testing.B) {
	for _, tc := range []struct{ language, line string }{
		{"go", "var π = parse(123) // Unicode: 界👩‍💻\n"},
		{"typescript", "const value: string = get(`Unicode: 界👩‍💻`);\n"},
		{"json", "{\"value\":123,\"name\":\"Unicode: 界👩‍💻\",\"ok\":true}\n"},
		{"sql", "SELECT f(123), 'Unicode: 界👩‍💻' FROM t;\n"},
	} {
		b.Run(tc.language, func(b *testing.B) {
			source := strings.Repeat(tc.line, 5000)
			highlighter := tui.NewSyntaxHighlighter(tc.language)
			b.SetBytes(int64(len(source)))
			b.ReportAllocs()
			for b.Loop() {
				highlighter.Highlight(source, func(tui.SyntaxToken) bool { return true })
			}
		})
	}
}
