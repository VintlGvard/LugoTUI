package widgets

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

func TestBadgeMonochromeStillDistinguishesSeverity(t *testing.T) {
	theme := core.DefaultTheme()
	mono := terminal.CapabilityProfile{Known: true}
	screen := tcell.NewSimulationScreen("")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	cell := core.Rect{W: 1, H: 1}
	for _, tc := range []struct {
		severity string
		mark     rune
	}{{"neutral", '-'}, {"info", 'i'}, {"success", '+'}, {"warn", '!'}, {"error", 'x'}} {
		badge := Badge("界", tc.severity)
		paintBadge(screen, badge, "", BadgeStyle(badge, &theme, tcell.StyleDefault, mono), cell, cell)
		ch, _, style, width := screen.GetContent(0, 0)
		fg, _, _ := style.Decompose()
		if ch != tc.mark || width != 1 || fg != tcell.ColorDefault {
			t.Fatalf("%s: mark=%q width=%d fg=%v", tc.severity, ch, width, fg)
		}
	}
}

func BenchmarkDecorationLabels(b *testing.B) {
	for _, retained := range []bool{true, false} {
		name := "cold"
		if retained {
			name = "retained"
		}
		b.Run(name, func(b *testing.B) {
			badge, divider := Badge("Состояние 🚦", "info"), Divider("Заголовок é界")
			measureBadge(badge)
			measureDivider(divider)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if !retained {
					badge.Cache.LinesCacheData, divider.Cache.LinesCacheData = nil, nil
				}
				measureBadge(badge)
				measureDivider(divider)
			}
		})
	}
}
