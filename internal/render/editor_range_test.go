package render

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/text"
)

func TestVisibleEditorRangeMatchesLinearReference(t *testing.T) {
	for _, source := range []string{"", "a", "split\n\nline", "a界 café e\u0301\n👩‍💻 " + strings.Repeat("x", 20)} {
		for _, width := range []int{1, 2, 8, 80} {
			positions := make([][2]int, 0)
			row, col := 0, 0
			for _, g := range text.Graphemes(source) {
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
					wantStart, wantEnd := 0, 0
					if len(positions) > 1 && height > 0 {
						for _, p := range positions[:len(positions)-1] {
							if p[1] < scroll {
								wantStart++
							}
							if p[1] < scroll+height {
								wantEnd++
							}
						}
					}
					if start, end := visibleEditorRange(positions, scroll, height); start != wantStart || end != wantEnd {
						t.Fatalf("width=%d scroll=%d height=%d: got [%d,%d), want [%d,%d)", width, scroll, height, start, end, wantStart, wantEnd)
					}
				}
			}
		}
	}
}
