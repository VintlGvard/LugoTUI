package tuitest

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
)

var updateGolden = flag.Bool("update-golden", false, "update tuitest golden files")

type GoldenOptions struct {
	Dir    string
	Styled bool
}

func (p *Pilot) AssertContains(substr string) {
	p.t.Helper()
	text := p.Text()
	if !strings.Contains(text, substr) {
		p.t.Fatalf("tuitest: expected screen to contain %q\nactual screen:\n%s", substr, text)
	}
}

func (p *Pilot) AssertNotContains(substr string) {
	p.t.Helper()
	text := p.Text()
	if strings.Contains(text, substr) {
		p.t.Fatalf("tuitest: expected screen NOT to contain %q\nactual screen:\n%s", substr, text)
	}
}

func (p *Pilot) AssertFocus(id string) {
	p.t.Helper()
	if got := p.Focus(); got != id {
		p.t.Fatalf("tuitest: focus = %q, want %q", got, id)
	}
}

func (p *Pilot) AssertVisible(id string) {
	p.t.Helper()
	if !p.Visible(id) {
		p.t.Fatalf("tuitest: expected node %q to be visible", id)
	}
}

func (p *Pilot) AssertHidden(id string) {
	p.t.Helper()
	if p.Visible(id) {
		p.t.Fatalf("tuitest: expected node %q to be hidden", id)
	}
}

func (p *Pilot) AssertGolden(name string) {
	p.t.Helper()
	p.AssertGoldenWithOptions(name, GoldenOptions{})
}

func (p *Pilot) AssertGoldenStyled(name string) {
	p.t.Helper()
	p.AssertGoldenWithOptions(name, GoldenOptions{Styled: true})
}

func (p *Pilot) AssertGoldenWithOptions(name string, opts GoldenOptions) {
	p.t.Helper()
	dir := opts.Dir
	if dir == "" {
		dir = "testdata"
	}
	filename := name
	if !strings.HasSuffix(filename, ".golden") {
		if opts.Styled {
			filename += ".styled.golden"
		} else {
			filename += ".golden"
		}
	}
	path := filepath.Join(dir, filename)
	actual := p.Text()
	if opts.Styled {
		actual = p.StyledText()
	}
	actualNorm := normalizeLineEndings(actual)
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			p.t.Fatalf("tuitest: create golden dir: %v", err)
		}
		content := actualNorm
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			p.t.Fatalf("tuitest: write golden %s: %v", path, err)
		}
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			p.t.Fatalf("tuitest: golden %s does not exist (re-run with -update-golden)", path)
		}
		p.t.Fatalf("tuitest: read golden %s: %v", path, err)
	}
	expectedNorm := normalizeLineEndings(string(raw))
	if msg := compareGoldenText(path, expectedNorm, actualNorm); msg != "" {
		p.t.Fatal(msg)
	}
}

func (p *Pilot) StyledText() string {
	p.snapshotMu.RLock()
	snap := p.snapshot
	p.snapshotMu.RUnlock()
	var b strings.Builder
	fmt.Fprintf(&b, "# size %dx%d\n--- text ---\n", snap.width, snap.height)
	for y := 0; y < snap.height; y++ {
		b.WriteString(formatSnapshotLine(snap, y))
		b.WriteByte('\n')
	}
	b.WriteString("--- style ---\n")
	for y := 0; y < snap.height; y++ {
		var runs []string
		x := 0
		for x < snap.width {
			idx := y*snap.width + x
			if idx >= len(snap.cells) {
				break
			}
			c := snap.cells[idx]
			sig := cellStyleSignature(c)
			if sig == "" {
				x++
				continue
			}
			endX := x + 1
			for endX < snap.width {
				nextIdx := y*snap.width + endX
				if nextIdx >= len(snap.cells) || cellStyleSignature(snap.cells[nextIdx]) != sig {
					break
				}
				endX++
			}
			if endX-1 == x {
				runs = append(runs, fmt.Sprintf("[%d:%s]", x, sig))
			} else {
				runs = append(runs, fmt.Sprintf("[%d..%d:%s]", x, endX-1, sig))
			}
			x = endX
		}
		if len(runs) > 0 {
			fmt.Fprintf(&b, "r%02d: %s\n", y, strings.Join(runs, " "))
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func cellStyleSignature(c CellSnapshot) string {
	var parts []string
	if c.Width == 2 {
		parts = append(parts, "w=2")
	} else if c.Width == 0 {
		parts = append(parts, "w=0")
	}
	if c.CombText != "" {
		parts = append(parts, fmt.Sprintf("comb=%d", len([]rune(c.CombText))))
	}
	if c.FG != tcell.ColorDefault {
		parts = append(parts, "fg="+formatColor(c.FG))
	}
	if c.BG != tcell.ColorDefault {
		parts = append(parts, "bg="+formatColor(c.BG))
	}
	if attrs := formatAttrs(c.Attrs); attrs != "" {
		parts = append(parts, "a="+attrs)
	}
	return strings.Join(parts, ",")
}

func formatColor(c tcell.Color) string {
	if r, g, b := c.RGB(); r >= 0 {
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	if name := c.Name(); name != "" {
		return name
	}
	return fmt.Sprintf("%d", c)
}

func formatAttrs(a tcell.AttrMask) string {
	if a == 0 {
		return ""
	}
	var b strings.Builder
	flags := []struct {
		mask tcell.AttrMask
		code byte
	}{
		{tcell.AttrBold, 'B'},
		{tcell.AttrDim, 'D'},
		{tcell.AttrItalic, 'I'},
		{tcell.AttrUnderline, 'U'},
		{tcell.AttrBlink, 'K'},
		{tcell.AttrReverse, 'R'},
		{tcell.AttrStrikeThrough, 'S'},
	}
	for _, f := range flags {
		if a&f.mask != 0 {
			b.WriteByte(f.code)
		}
	}
	return b.String()
}

func normalizeLineEndings(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.TrimRight(s, "\n")
}

func compareGoldenText(path, expected, actual string) string {
	if expected == actual {
		return ""
	}
	expLines := strings.Split(expected, "\n")
	actLines := strings.Split(actual, "\n")
	limit := max(len(expLines), len(actLines))
	for i := 0; i < limit; i++ {
		var el, al string
		if i < len(expLines) {
			el = expLines[i]
		}
		if i < len(actLines) {
			al = actLines[i]
		}
		if el != al {
			col := firstDiffRuneColumn(el, al)
			return fmt.Sprintf(
				"tuitest: golden %q mismatch at line %d, column %d (expected %d lines, actual %d lines; re-run with -update-golden to update):\n  expected: %q\n  actual:   %q",
				path, i+1, col, len(expLines), len(actLines), el, al,
			)
		}
	}
	return ""
}

func firstDiffRuneColumn(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	limit := min(len(ra), len(rb))
	for i := 0; i < limit; i++ {
		if ra[i] != rb[i] {
			return i + 1
		}
	}
	return limit + 1
}
