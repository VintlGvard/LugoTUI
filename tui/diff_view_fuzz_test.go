package tui_test

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/tui"
	"github.com/gdamore/tcell/v2"
)

func FuzzDiffView(f *testing.F) {
	f.Add("diff --git a/x b/x\n@@ -1,3 +1,3 @@ hdr\n ctx\n-old 界\n+new é\n", uint8(80), uint8(24), uint8(0), []byte{0, 1, 2, 3, 4, 5, 6})
	f.Add("GIT binary patch\nliteral 12\nopaque\n@@ -2147483647,2 +1 @@\n-!\n+👩‍💻\x1b]52;c;bad\a", uint8(48), uint8(10), uint8(7), []byte{4, 5, 2, 1, 7})
	f.Add("", uint8(1), uint8(1), uint8(3), []byte{0, 2, 4, 6})

	modes := []string{"auto", "unified", "side_by_side"}
	keys := []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'p', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'z', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, ']', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'c', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyHome, 0, tcell.ModNone),
	}

	f.Fuzz(func(t *testing.T, source string, vw, vh, flags uint8, ops []byte) {
		if len(source) > 64<<10 || len(ops) > 64 {
			return
		}
		w := max(1, int(vw)%140)
		h := max(1, int(vh)%40)
		mode := modes[int(flags)%len(modes)]

		node := tui.DiffView(source).
			SetID("diff").
			DiffMode(mode).
			SoftWrap(flags&4 != 0).
			ShowLineNumbers(flags&8 != 0).
			CollapseContext(flags&16 != 0)

		r, err := tui.LoadView(tui.Column(node).SetID("root"))
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()

		s := tcell.NewSimulationScreen("UTF-8")
		if err := s.Init(); err != nil {
			t.Fatal(err)
		}
		defer s.Fini()

		s.SetSize(w, h)
		r.Draw(s, "")
		for i, op := range ops {
			if i >= 24 {
				break
			}
			switch op % 12 {
			case 9:
				w = max(1, (w+int(op)*7)%140)
				h = max(1, (h+int(op)*3)%40)
				s.SetSize(w, h)
			case 10:
				_ = r.Mouse(tcell.NewEventMouse(int(op)%w, int(op)%h, tcell.WheelDown, tcell.ModNone))
			case 11:
				_ = r.Patch("diff", map[string]any{
					"diff_mode":        modes[int(op)%len(modes)],
					"collapse_context": op&1 != 0,
				})
			default:
				_ = r.Key(keys[int(op)%len(keys)])
			}
			r.Draw(s, "")
		}
		sw, sh := s.Size()
		if sw != w || sh != h {
			t.Fatalf("screen size changed: got %dx%d want %dx%d", sw, sh, w, h)
		}
	})
}
