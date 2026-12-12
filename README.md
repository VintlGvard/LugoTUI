# LugoTUI

[![Go Reference](https://pkg.go.dev/badge/github.com/VintlGvard/LugoTUI.svg)](https://pkg.go.dev/github.com/VintlGvard/LugoTUI)
[![License: MPL 2.0](https://img.shields.io/badge/License-MPL%202.0-blue.svg)](LICENSE)
[![GitHub Release](https://img.shields.io/github/v/release/VintlGvard/LugoTUI)](https://github.com/VintlGvard/LugoTUI/releases/latest)
[![CI](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml/badge.svg)](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/endpoint?url=https://vintlgvard.github.io/LugoTUI/coverage.json)](https://vintlgvard.github.io/LugoTUI/coverage.html)

**Build rich terminal applications in Go and Lua.**

LugoTUI is a declarative terminal UI (TUI) framework for Go 1.24+ with reactive rendering, hot-reloadable Lua views, native Go widgets, and zero CGO. It is designed for interactive CLI tools, dashboards, and AI-agent interfaces.

[Documentation](https://vintlgvard.github.io/LugoTUI/) · [Quickstart](#quickstart) · [Widget Gallery](docs/widget-gallery.md) · [Comparison](docs/comparison.md) · [Benchmarks](#performance) · [Examples](examples/README.md) · [Latest release](https://github.com/VintlGvard/LugoTUI/releases/latest)

![LugoTUI Demo](docs/assets/demo.gif)

---

## What comes with it

- Flex and grid layout, anchored popups, stacked dialogs with focus restoration, and configurable key chords.
- A multiline composer, virtual lists, draggable splits, Markdown streaming, code blocks and unified diffs. Draw custom Go widgets with `Canvas`.
- Pure Go, retained or reactive Lua, and hybrid Go/Lua views in the same rendering, focus and state tree.
- Transactional model and view updates. File-backed Lua reloads keep the last valid app on failure and migrate compatible widget state on success.
- Deterministic keyboard, mouse and clock tests with `tuitest.Pilot`. Opt-in DevTools and local JSON Lines IPC for inspection and automation.

---

## Performance

Selected v0.5.0 benchmark measurements on Linux amd64 (Intel Core i5-12450H), compared with v0.4.1 using matched fixtures:

| Benchmark | v0.4.1 | v0.5.0 pre-audit |
| --- | ---: | ---: |
| Viewport, 5,000 lines | 66.621 ms | 0.124 ms |
| Sparse patch, 4,000 leaves (median) | 12.479 ms | 0.611 ms |

The final audit measured an 8.04 MiB stripped Linux/amd64 CLI binary and a maximum 15.91 MiB idle RSS across the four tested modes in the final Linux PTY series. These measurements are specific to the documented workloads and environment, not general performance guarantees. See [the full benchmark report](docs/benchmarks.md) for methodology, allocations, latency percentiles, and trade-offs.

---

## Quickstart

Try the bundled interactive demo without cloning the repository:

```sh
go install github.com/VintlGvard/LugoTUI/cmd/lugotui@latest
lugotui
```

Or download a [prebuilt release](https://github.com/VintlGvard/LugoTUI/releases/latest) for Linux, macOS, or Windows (amd64 and arm64). See the [installation guide](docs/install.md) for PATH and checksum verification.

### 1. Go library

`@latest` installs the published release. Examples and development features documented here follow this checkout; build from source to try them before they are published.

```sh
go get github.com/VintlGvard/LugoTUI@latest
```

```go
package main

import (
	"log"

	lugo "github.com/VintlGvard/LugoTUI"
)

func main() {
	err := lugo.QuickViewFunc(func(rt *lugo.Runtime) *lugo.Node {
		return lugo.Column(
			lugo.Panel("Service Monitor",
				lugo.Textf("Filter: %s | Polls: %d", rt.String("query"), rt.Int("polls")).Bold(true).FG("cyan"),
				lugo.Input("query").Placeholder("Filter services..."),
				lugo.Row(
					lugo.Button("Refresh").Chevrons().OnClickErr(func() error { return rt.AddInt("polls", 1) }),
					lugo.Button("Quit").Plain().OnClickErr(rt.Quit),
				).Gap(1),
			).BorderStyle("rounded").BorderFG("cyan").Grow(1).Padding(1).Gap(1),
		).Padding(1)
	}, nil, lugo.WithState("polls", 1))
	if err != nil {
		log.Fatal(err)
	}
}
```

### 2. Lua view with Go actions

Save the retained view as `app.lua`. The file-backed runner polls every 150 ms by default; a reload can take more than one poll.

```lua
local ui = require('ui')

return {
  api_version = 1,
  view = function()
    return ui.column {
      padding = 1, gap = 1,
      ui.text { bind = "status", fg = "green", height = 1 },
      ui.input { id = "name_in", bind = "name", placeholder = "Type your name...", on_submit = "greet", height = 1 },
      ui.button { id = "btn", text = "Greet", on_click = "greet", height = 1 }
    }
  end,
}
```

Run from `main.go` with Go action handlers:

```go
package main

import (
	"log"

	lugo "github.com/VintlGvard/LugoTUI"
)

func main() {
	p := lugo.NewProgram(
		lugo.WithAppFile("app.lua"),
		lugo.WithState("status", "Ready"),
		lugo.WithAction("greet", func(rt *lugo.Runtime, _ any) error {
			return rt.Set("status", "Hello, "+rt.String("name")+"!")
		}),
	)
	if err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Use `ui.slot("name", layout)` and `WithSlot("name", builder)` when the Lua layout needs a native Go widget, not just a Go action. The widget lives in the same rendering, focus, and state tree. Run `go run ./examples/hybrid_slot` or see [Go/Lua slots](docs/hybrid-slots.md).

Use `WithLuaRoot(dir)` or `--lua-root dir` to load local Lua modules. Hot reload tracks nested imports and keeps the last working app if a change fails. See [multi-file Lua applications](docs/lua-apps.md).

For a view derived from state, use Go `WithViewFunc` or Lua `render(state)` instead of imperative tree patches. See the [v0.4.1 → v0.5.0 migration guide](docs/migrate-0.5.0.md) for both versions of the same example.

### 3. Standalone CLI

The CLI runs Lua apps that don't depend on Go callbacks or slots. Save a separate `standalone.lua` (the `app.lua` above needs the `greet` handler in its Go host):

```lua
local ui = require("ui")
return {view = ui.text {id = "hello", text = "Hello from Lua"}}
```

```sh
go install github.com/VintlGvard/LugoTUI/cmd/lugotui@latest

lugotui --app standalone.lua          # Run UI
lugotui --app standalone.lua --check  # Headless validation
lugotui --app standalone.lua --snapshot
```

See [installation and CLI usage](docs/install.md) for release binaries, source builds and platform notes. The Lua runtime does not expose arbitrary filesystem, network or process APIs, but it is not a process isolation boundary. Use the [Linux sandbox](docs/sandbox.md) for untrusted scripts.

---

## Examples and reference

Try [Harbor Log](examples/reference/README.md) (Pure Go and multi-file Lua with a Go slot) or the minimal [Offline AI Chat](examples/ai_chat/README.md):

```sh
go run ./examples/reference
go run ./examples/reference -hybrid
go run ./examples/ai_chat
```

- [Official documentation website](https://vintlgvard.github.io/LugoTUI/) and [Widget Gallery](docs/widget-gallery.md)
- [Framework Comparison: LugoTUI vs Bubble Tea, OpenTUI, and tview](docs/comparison.md)
- [More runnable examples](examples/README.md) and [widgets, layout and input](docs/widgets.md)
- [Component schema](docs/component-schema.md), [JSON Schema](docs/component-schema.json), [LuaLS setup](docs/lua-apps.md#lua-language-server) and [Go/Lua parity](docs/go-lua-parity.md)
- [Architecture, transactions and ownership](docs/architecture.md) and [benchmark measurements](docs/benchmarks.md)
- [DevTools](docs/dev-tools.md), [IPC v1](docs/socket-protocol.md), and [package manager manifests](packaging/README.md)

### Coding Agent Skill

Install the bundled [LugoTUI skill](skills/lugotui/SKILL.md) for compatible coding agents:

```sh
npx skills add VintlGvard/LugoTUI
```

---

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) for full setup and PR guidelines.

```sh
make run      # Run the demo app
make test     # Run test suite with race detector
make cover    # Run race-enabled coverage report
make check    # Headless parse/layout/render validation
```

---

## License

Distributed under the **[Mozilla Public License 2.0 (MPL-2.0)](LICENSE)**.
