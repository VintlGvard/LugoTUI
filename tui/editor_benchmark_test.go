package tui_test

import (
	"strings"
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkEditorHotPaths(b *testing.B) {
	document := strings.Repeat("alpha Мир 界 é 👩‍💻\n", 2048)
	start := tcell.NewEventKey(tcell.KeyHome, 0, tcell.ModCtrl)
	selectAll := tcell.NewEventKey(tcell.KeyCtrlA, 0, tcell.ModNone)
	left := tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModNone)
	right := tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone)
	up := tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
	down := tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
	insert := tcell.NewEventKey(tcell.KeyRune, 'я', tcell.ModNone)
	backspace := tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModNone)
	key := func(tb testing.TB, r *tui.Runtime, e *tcell.EventKey) {
		tb.Helper()
		if err := r.Key(e); err != nil {
			tb.Fatal(err)
		}
	}
	for _, name := range []string{"LongPaste", "LocalEdit", "Horizontal", "Vertical"} {
		b.Run(name, func(b *testing.B) {
			r, err := tui.Load(`return {view=ui.textarea{id='edit'}}`)
			if err != nil {
				b.Fatal(err)
			}
			defer r.Close()
			if err := r.Paste(document); err != nil {
				b.Fatal(err)
			}
			key(b, r, start)
			if name == "LocalEdit" {
				key(b, r, tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModCtrl))
			}
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				b.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(80, 20)
			r.Draw(screen, "")
			payloads := [2]string{document + "x", document + "y"}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				switch name {
				case "LongPaste":
					key(b, r, selectAll)
					if err := r.Paste(payloads[i%2]); err != nil {
						b.Fatal(err)
					}
				case "LocalEdit":
					key(b, r, insert)
					key(b, r, backspace)
				case "Horizontal":
					key(b, r, right)
					key(b, r, left)
				case "Vertical":
					key(b, r, down)
					key(b, r, up)
				}
			}
			b.StopTimer()
			if name != "LongPaste" && r.State("edit").Value != document {
				b.Fatal("unexpected benchmark edit")
			}
		})
	}
}
