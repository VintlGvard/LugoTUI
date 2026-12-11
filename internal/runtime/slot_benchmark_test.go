package runtime

import (
	"testing"

	"github.com/VintlGvard/LugoTUI/internal/widgets"
	"github.com/gdamore/tcell/v2"
)

func BenchmarkSlot(b *testing.B) {
	const luaSlot = `ui.column{id="slot.native", ui.button{id="add", text="+", on_click="add"}}`
	const nativeSlot = `ui.slot("native")`
	const value = `ui.text{id="value", bind="count"}`
	luaView := func(slot string) string {
		return `return {
  view=ui.column{id="root", ` + slot + `, ` + value + `},
  actions={
    add=function() ui.set("count", (tonumber(ui.get("count")) or 0)+1) end,
    move=function()
      ui.replace("root", ui.column{id="root", ` + value + `, ` + slot + `})
    end
  }
}`
	}
	goTree := func(action string) *widgets.Node {
		return widgets.NewNode("column",
			widgets.NewNode("column", widgets.NewNode("button").SetID("add").Text("+").OnClick(action)).SetID("slot.native"),
			widgets.NewNode("text").SetID("value").Bind("count"),
		).SetID("root")
	}
	goAdd := func(rt *Runtime, _ map[string]any) error {
		count, _ := rt.Data["count"].(float64)
		return rt.Set("count", count+1)
	}
	builds := 0
	slots := map[string]func(*Runtime) *widgets.Node{
		"native": func(rt *Runtime) *widgets.Node {
			builds++
			return widgets.NewNode("button").SetID("add").Text("+").OnClickErr(func() error { return goAdd(rt, nil) })
		},
	}
	for _, mode := range []string{"go", "lua", "hybrid"} {
		source, action := luaView(luaSlot), "add"
		if mode == "hybrid" {
			source, action = luaView(nativeSlot), "__inline:add:on_click"
		}
		load := func(b *testing.B) *Runtime {
			b.Helper()
			var rt *Runtime
			var err error
			switch mode {
			case "go":
				rt, err = LoadNode(goTree(action), nil, map[string]GoActionFunc{"add": goAdd}, false)
			case "lua":
				rt, err = Load(source)
			case "hybrid":
				rt, err = LoadWithSlots(source, "", nil, nil, false, slots)
			}
			if err != nil {
				b.Fatal(err)
			}
			return rt
		}
		b.Run(mode+"/load", func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				load(b).Close()
			}
		})
		b.Run(mode+"/render", func(b *testing.B) {
			rt := load(b)
			defer rt.Close()
			s := tcell.NewSimulationScreen("UTF-8")
			if err := s.Init(); err != nil {
				b.Fatal(err)
			}
			defer s.Fini()
			s.SetSize(80, 24)
			rt.Draw(s, "")
			before := builds
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				rt.Draw(s, "")
			}
			if builds != before {
				b.Fatal("factory ran on draw")
			}
		})
		b.Run(mode+"/action", func(b *testing.B) {
			rt := load(b)
			defer rt.Close()
			before := builds
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if err := rt.Action(action, nil); err != nil {
					b.Fatal(err)
				}
			}
			if builds != before || rt.Data["count"] != float64(b.N) {
				b.Fatalf("action did not commit or ran factory: %v", rt.Data)
			}
		})
		b.Run(mode+"/reload", func(b *testing.B) {
			rt := load(b)
			defer func() { rt.Close() }()
			reloadSource := source
			if mode == "go" {
				reloadSource = ""
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				next, err := rt.Reload(reloadSource)
				if err != nil {
					b.Fatal(err)
				}
				rt.Close()
				rt = next
			}
		})
		if mode != "go" {
			b.Run(mode+"/replace", func(b *testing.B) {
				rt := load(b)
				defer rt.Close()
				before := builds
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if err := rt.Action("move", nil); err != nil {
						b.Fatal(err)
					}
				}
				if builds != before {
					b.Fatal("factory ran on replace")
				}
				b.ReportMetric(0, "factory/op")
			})
		}
	}
}
