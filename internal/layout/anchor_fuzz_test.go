package layout

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/state"
	"github.com/VintlGvard/LugoTUI/internal/widgets"
)

func FuzzAnchorLayout(f *testing.F) {
	f.Add(uint8(80), uint8(24), uint8(0), int8(0), int8(0), uint8(0), []byte{40, 12, 10, 3, 1, 2, 0})
	f.Add(uint8(10), uint8(6), uint8(3), int8(-4), int8(2), uint8(7), []byte{0, 0, 20, 8, 1, 1, 4})
	f.Add(uint8(1), uint8(1), uint8(4), int8(10), int8(-10), uint8(15), []byte{80, 24, 5, 2, 0, 3, 1})
	f.Add(uint8(0), uint8(0), uint8(1), int8(0), int8(0), uint8(2), []byte{5, 5, 5, 5})

	placements := []string{
		core.AnchorAbove, core.AnchorBelow, core.AnchorLeft, core.AnchorRight, core.AnchorCursor, "unknown",
	}

	f.Fuzz(func(t *testing.T, vw, vh, mode uint8, offX, offY int8, flags uint8, ops []byte) {
		w := int(vw)%160 + int(vw&1)
		h := int(vh)%60 + int(vh&1)
		if vw == 0 {
			w = 0
		}
		if vh == 0 {
			h = 0
		}
		placement := placements[int(mode)%len(placements)]
		flip := flags&1 != 0
		clamp := flags&2 != 0
		hideTarget := flags&4 != 0
		useCustomCursor := flags&8 != 0
		cycle := flags&16 != 0

		var target *widgets.Node
		if useCustomCursor {
			target = widgets.Custom(nil).SetID("target").Absolute(int(vw)%40, int(vh)%20).Size(6, 2)
			target.Cache.CustomCursorSet = true
			target.Cache.CustomCursorX = 2
			target.Cache.CustomCursorY = 1
		} else {
			target = widgets.Button("anchor-target").SetID("target").Absolute(int(vw)%40, int(vh)%20).Size(8, 2)
		}
		if hideTarget {
			target.Hidden(true)
		}

		popup := widgets.Box(widgets.Text("anchored content")).SetID("popup").
			Size(max(1, int(flags)%18+2), max(1, int(mode)%6+1)).
			Anchor(core.AnchorSpec{
				TargetID:  "target",
				Placement: placement,
				OffsetX:   int(offX),
				OffsetY:   int(offY),
				Flip:      flip,
				Clamp:     clamp,
			})
		if cycle {
			popup.Props["anchor"] = map[string]any{"target": "popup", "placement": placement}
		}

		tip := widgets.Tooltip("tip", "target", "hint")
		states := map[string]*state.WidgetState{
			"tip": {Primitive: &state.PrimitiveState{Tooltip: &state.TooltipState{
				Target:  "target",
				Shown:   flags&32 != 0,
				DelayMS: 350,
			}}},
		}
		root := widgets.Box(target, popup, tip).SetID("root")

		checkPass := func(pw, ph int) {
			viewport := core.Rect{W: max(0, pw), H: max(0, ph)}
			if err := Layout(root, pw, ph); err != nil {
				t.Fatalf("Layout(%d,%d) failed: %v", pw, ph, err)
			}
			ApplyScroll(root, states)
			err := ResolveAnchors(root, states, viewport)
			if cycle || placement == "unknown" {
				if err == nil {
					t.Fatal("expected error in ResolveAnchors for invalid anchor spec")
				}
				if !popup.Cache.AnchorUnresolved || popup.Clip != (core.Rect{}) || popup.Rect != (core.Rect{}) {
					t.Fatalf("invalid anchor did not hide popup: unresolved=%v rect=%+v clip=%+v", popup.Cache.AnchorUnresolved, popup.Rect, popup.Clip)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected ResolveAnchors error: %v", err)
			}
			if hideTarget || target.Clip.W <= 0 || target.Clip.H <= 0 || viewport.W == 0 || viewport.H == 0 {
				if !popup.Cache.AnchorUnresolved || popup.Clip.W != 0 || popup.Clip.H != 0 {
					t.Fatalf("unresolved target did not hide popup: unresolved=%v clip=%+v", popup.Cache.AnchorUnresolved, popup.Clip)
				}
				return
			}
			if !popup.Cache.AnchorUnresolved {
				if popup.Clip != popup.Clip.Intersect(viewport) || popup.Clip.W <= 0 || popup.Clip.H <= 0 {
					t.Fatalf("resolved popup clip %+v outside viewport %+v", popup.Clip, viewport)
				}
				if clamp && popup.Rect.W <= viewport.W && popup.Rect.H <= viewport.H {
					if popup.Rect.X < viewport.X || popup.Rect.Y < viewport.Y ||
						popup.Rect.X+popup.Rect.W > viewport.X+viewport.W ||
						popup.Rect.Y+popup.Rect.H > viewport.Y+viewport.H {
						t.Fatalf("clamped popup %+v escaped viewport %+v", popup.Rect, viewport)
					}
				}
			}
		}

		checkPass(w, h)
		for i := 0; i+1 < len(ops) && i < 16; i += 2 {
			rw := int(ops[i]) % 140
			rh := int(ops[i+1]) % 50
			checkPass(rw, rh)
		}
	})
}
