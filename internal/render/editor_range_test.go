package render

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/text"
)

func TestVisibleEditorRangeMatchesLinearReference(t *testing.T) {
	for _, source := range []string{"", "a", "split\n\nline", "a界 café e\u0301\n👩‍💻 " + strings.Repeat("x", 20)} {
		for _, width := range []int{1, 2, 8, 80} {
			clusters := text.Graphemes(source)
			layout := text.WrapEditorLines(clusters, width, true, text.CharEditorWrap, nil)
			positions := make([][2]int, 0)
			row, col := 0, 0
			for _, g := range clusters {
				w := text.TextWidth(g)
				if g != "\n" && col > 0 && col+w > width {
					row, col = row+1, 0
				}
				positions = append(positions, [2]int{col, row})
				if g == "\n" {
					row, col = row+1, 0
				} else {
					col += w
				}
			}
			positions = append(positions, [2]int{col, row})
			for scroll := -1; scroll <= row+2; scroll++ {
				for height := 0; height <= 4; height++ {
					var got, want strings.Builder
					for i, p := range positions[:len(positions)-1] {
						if p[1] >= scroll && p[1] < scroll+height && clusters[i] != "\n" {
							want.WriteString(clusters[i])
						}
					}
					start, end := layout.RowRange(scroll, height)
					for _, line := range layout.Rows[start:end] {
						got.WriteString(strings.Join(clusters[line.Start:line.End], ""))
					}
					if got.String() != want.String() {
						t.Fatalf("width=%d scroll=%d height=%d: got %q, want %q", width, scroll, height, got.String(), want.String())
					}
				}
			}
		}
	}
}
