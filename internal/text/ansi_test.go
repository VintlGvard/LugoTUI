package text

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

func TestParseANSIStyles(t *testing.T) {
	base := core.NewStyle()
	for _, tc := range []struct {
		name, escape string
		style        core.Style
	}{
		{"normal", "\x1b[30;47m", base.FG("0").BG("7")},
		{"bright", "\x1b[97;100m", base.FG("15").BG("8")},
		{"indexed", "\x1b[38;5;255;48:5:42m", base.FG("255").BG("42")},
		{"rgb", "\x1b[38:2::1:13:255;48;2;254;0;16m", base.FG("#010dff").BG("#fe0010")},
		{"attributes", "\x1b[1;2;3;4;7;9m", base.Bold(true).Dim(true).Italic(true).UnderlineStyle(core.UnderlineSolid).Reverse(true).StrikeThrough(true)},
		{"clear attributes", "\x1b[1;2;3;4;7;9;31;45m\x1b[22;23;24;27;29;39;49m", base.Bold(false).Dim(false).Italic(false).Underline(false).Reverse(false).StrikeThrough(false).ResetFG().ResetBG()},
		{"underline restored", "\x1b[4;24;4m", base.UnderlineStyle(core.UnderlineSolid)},
		{"reset", "\x1b[31;1m\x1b[m", base.Reset()},
		{"empty parameter", "\x1b[31;;3m", base.Reset().Italic(true)},
		{"unsupported", "\x1b[5;8;53m\x1b[?4m\x1b[31 m", base},
		{"invalid color group", "\x1b[38;2;256;1;4;32m\x1b[48;2;255;1m\x1b[38:5:3:4m", base.FG("2")},
		{"C1 CSI", "\x9b31m\u009b4m", base.FG("1").UnderlineStyle(core.UnderlineSolid)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := ParseANSI(tc.escape + "X")
			if err != nil {
				t.Fatal(err)
			}
			if style, end := doc.SpanAt(0); doc.PlainText() != "X" || style != tc.style || end != 1 {
				t.Fatalf("text = %q, span = %+v to %d, want %+v", doc.PlainText(), style, end, tc.style)
			}
		})
	}
	for i := range 8 {
		input := "\x1b[" + strconv.Itoa(30+i) + ";" + strconv.Itoa(40+i) + "mA\x1b[" + strconv.Itoa(90+i) + ";" + strconv.Itoa(100+i) + "mB"
		doc, err := ParseANSI(input)
		if err != nil {
			t.Fatal(err)
		}
		for offset, color := range []string{strconv.Itoa(i), strconv.Itoa(i + 8)} {
			if got, _ := doc.SpanAt(offset); got != base.FG(color).BG(color) {
				t.Fatalf("palette %q: %+v", color, got)
			}
		}
	}
}

func TestParseANSILinksAreData(t *testing.T) {
	const link = "https://example.com/路径?q=0;test"
	const second = "http://example.org/a"
	input := "\x1b]8;id=drop;" + link + "\x07a\x1b[0mb\x1b]8;;\x1b\\c" +
		"\x9d8;;" + second + "\u009cd\u009d8;;file:///tmp/a\x9ce" +
		"\x1b]8;;" + link + "\x1b\\f\x1b]8;;https://example.org/\x00tainted\x07g"
	doc, err := ParseANSI(input)
	if err != nil || doc.PlainText() != "abcdefg" {
		t.Fatalf("parsed %q: %v", doc.PlainText(), err)
	}
	for offset, want := range []string{link, link, "", second, "", link, ""} {
		style, _ := doc.SpanAt(offset)
		if got, set := style.GetURL(); !set || got != want {
			t.Errorf("URL at %d = %q/%v, want %q", offset, got, set, want)
		}
		if offset == 1 && !style.IsReset() {
			t.Error("SGR reset did not take effect inside OSC8")
		}
	}
}

func TestParseANSIDistinctStylesKeepLinkState(t *testing.T) {
	const link = "https://example.org/path"
	var input strings.Builder
	input.WriteString("\x1b]8;;" + link + "\x07")
	for i := range 40 {
		fmt.Fprintf(&input, "\x1b[38;2;%d;0;255mX\x1b[0m", i%20)
	}
	input.WriteString("\x1b]8;;\x07\x1b[38;2;0;0;255mX")
	doc, err := ParseANSI(input.String())
	if err != nil || doc.PlainText() != strings.Repeat("X", 41) || doc.ByteSize() != input.Len() {
		t.Fatalf("text = %q, size = %d, err = %v", doc.PlainText(), doc.ByteSize(), err)
	}
	for i := range 41 {
		style, end := doc.SpanAt(i)
		color, _ := style.Foreground()
		url, set := style.GetURL()
		wantURL := link
		if i == 40 {
			wantURL = ""
		}
		if color != fmt.Sprintf("#%02x00ff", i%20) || url != wantURL || !set || end != i+1 {
			t.Fatalf("offset %d: color %q, URL %q/%v, end %d", i, color, url, set, end)
		}
	}
}

func TestParseANSIDropsControlsAndIncompleteSequences(t *testing.T) {
	for _, tc := range []struct{ input, plain string }{
		{"a\x1b[2J\x1b[?1049h\x1b[0Gb", "ab"},
		{"a\x1b]52;c;QUJD\x07\x1b]2;title\x1b\\b", "ab"},
		{"a\x1bPbad\x07\x1b[31m\n\x1b\\b", "ab"},
		{"a\x1b_ignored\x98payload\x1b\\b\x1b^hidden\x9cc\u0098discard\x1b\\d", "abcd"},
		{"a\x1b]52;\xe4\xb8\x9cignored\x07b", "ab"},
		{"a\x00\x07\x08\x0b\x0c\r\x7f\u0085\xff\tb\r\nc\nd", "a\tb\nc\nd"},
		{"\x1b(Ba\x1b#8b\x1b\\c\x1b(d\x1b", "abc"},
		{"a\x1b[38;5;", "a"},
		{"a\x1b]8;;https://example.com", "a"},
		{"a\x1bPdata\nnot output", "a"},
		{"a\u009d52;still not output", "a"},
		{"a\x1b[31\x00mX", "aX"},
		{"a\x1b[" + strings.Repeat("0;", 3000) + "31mX", "aX"},
		{"a\x1b]8;" + strings.Repeat("i", 4096) + ";https://example.com\x07X", "aX"},
	} {
		doc, err := ParseANSI(tc.input)
		if err != nil || doc.PlainText() != tc.plain {
			t.Errorf("input %q (length %d): got %q, %v; want %q", tc.input[:min(32, len(tc.input))], len(tc.input), doc.PlainText(), err, tc.plain)
		}
		if style, _ := doc.SpanAt(len(tc.plain) - 1); !style.IsZero() {
			t.Errorf("ignored control applied style %+v", style)
		}
	}
	if _, err := ParseANSI(strings.Repeat("a", core.MaxText)); err != nil {
		t.Fatalf("accepted bound: %v", err)
	}
	if doc, err := ParseANSI(strings.Repeat("a", core.MaxText+1)); err == nil || doc.PlainText() != "" {
		t.Fatal("over-limit input produced a partial document")
	}
}

func TestRichHyperlinkPolicy(t *testing.T) {
	for _, url := range []string{"javascript:alert(1)", "file:///tmp/a", "data:text/plain,x", "//example.com", "https:/path", "https://", "https://user@example.com", "https://example.com/\u009c", "https://example.com/a b", "https://example.com/a\u202e", "https://example.com\\bad", "https://example.com/" + strings.Repeat("a", 2048)} {
		if core.SafeHyperlink(url) {
			t.Errorf("accepted %q", url[:min(64, len(url))])
		}
		doc, err := core.NewStyledDocument(core.StyledLine{Spans: []core.StyledSpan{{Text: "visible", Style: core.NewStyle().URL(url)}}})
		if err == nil {
			if style, _ := doc.SpanAt(0); style != core.NewStyle().ResetURL() || doc.PlainText() != "visible" {
				t.Errorf("expected safe text fallback for %q, got %+v", url, style)
			}
		}
	}
}

func FuzzParseANSI(f *testing.F) {
	for _, seed := range []string{"", "a界👩‍💻\t\n", "\x1b[38:2::1:2:255mRGB", "\x1b]8;;https://example.org/a\x1b\\link", "\xff\x80\u009b22m", "\x1bP\x1b[31m\rZ\x9c", "\x1b[38;5;-1m", "\x1b]52;;QUJD\x07", "\x1b[" + strings.Repeat("0;", 2300) + "1m"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		doc, err := ParseANSI(input)
		if len(input) > core.MaxText {
			if err == nil {
				t.Fatal("accepted oversized input")
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		plain := doc.PlainText()
		if len(plain) > len(input) || !utf8.ValidString(plain) {
			t.Fatalf("invalid plain document %q", plain)
		}
		for _, r := range plain {
			if core.IsTerminalControl(r) && r != '\n' && r != '\t' {
				t.Fatalf("control %#U in plain document", r)
			}
		}
		for i := 0; i < len(plain); {
			style, end := doc.SpanAt(i)
			if url, set := style.GetURL(); set && url != "" && !core.SafeHyperlink(url) {
				t.Fatalf("unsafe URL %q", url)
			}
			if end <= i || end > len(plain) || end < len(plain) && !utf8.RuneStart(plain[end]) {
				t.Fatalf("invalid run %d:%d in %q", i, end, plain)
			}
			i = end
		}
		if again, err := ParseANSI(plain); err != nil || again.PlainText() != plain || again.HasStyles() {
			t.Fatalf("plain pass is not idempotent: %v", err)
		}
	})
}

func FuzzParseANSIOpaqueStrings(f *testing.F) {
	f.Add(true, "52;;ABCD\x1b[31m\n\xff")
	f.Add(false, "payload\x1b]8;;https://example.com\x07")
	f.Fuzz(func(t *testing.T, osc bool, payload string) {
		if len(payload) > core.MaxText-9 || strings.Contains(payload, "\x1b\\") || strings.Contains(payload, "\x9c") || osc && strings.Contains(payload, "\x07") {
			return
		}
		intro := "\x1bP"
		if osc {
			intro = "\x1b]52;"
		}
		doc, err := ParseANSI("a" + intro + payload + "\x1b\\z")
		if err != nil || doc.PlainText() != "az" || doc.HasStyles() {
			t.Fatalf("opaque payload escaped containment: %q, %v", doc.PlainText(), err)
		}
	})
}
