# LugoTUI

**Build terminal UIs in Go. Reload Lua layouts without losing focus.**

Write the whole app in Go, run a standalone Lua script, or let Lua arrange Go widgets while Go owns the state.

**[Try Orbit in your browser](https://vintlgvard.github.io/LugoTUI/#orbit)** · [Quickstart](#quickstart) · [Documentation](https://vintlgvard.github.io/LugoTUI/quickstart.html) · [Go reference](https://pkg.go.dev/github.com/VintlGvard/LugoTUI) · [Agent Skill](skills/lugotui/SKILL.md)

[![Orbit running in Go/WASM: a Lua column, a terminal rendering of Saturn and a focused flight log](docs/assets/orbit.png)](https://vintlgvard.github.io/LugoTUI/#orbit)

1. Select **Run in browser** and type `Aλ` in the flight log.
2. Press **F2** or tap **Signal**. The input moves to the top, and Saturn gives way to the UTF-8 bytes `41 CE BB`.
3. Select **Break slot** and keep typing. LugoTUI rejects the edit and keeps the last working layout, your text and keyboard focus.

Orbit loads Go/WASM on demand. The browser editor accepts a limited Lua layout expression. To edit the full Lua file, [run Orbit locally](#mix-go-and-lua).

## Quickstart

With Go 1.24+, run the widget catalog from any directory or [download the CLI](https://github.com/VintlGvard/LugoTUI/releases/latest).

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

Press **Tab** to move focus and **Ctrl+C** to quit.

The [Lua app](#run-a-lua-app) and [Go counter](#go-library) below use the stable release **v0.5.0**. [Orbit and Request Trace](#mix-go-and-lua) run from **main**.

<!-- #region start -->
### Run a Lua app

Save this as `app.lua`. The CLI embeds Lua, so no separate interpreter is needed.

```lua
local ui = require("ui")
return {
  api_version = 1,
  view = ui.column {
    ui.text { text = "Draft" },
    ui.input { id = "note", bind = "note", placeholder = "Type here" },
  },
}
```

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0 --app app.lua
```

Type a note. Change `Draft` to `Review` in the file and save. The label changes and your note stays. Try a syntax error, then undo it. F5 requests a reload; Ctrl+C quits. The default 150 ms is a polling interval, not a latency guarantee.

For repeated runs, install `go install github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0` and put `GOBIN` (default: `GOPATH/bin`) on `PATH`. Use `lugotui --app app.lua --check` without a terminal. Run only trusted files in the normal CLI.

<!-- #endregion start -->
<!-- #region go -->
### Go library

Start in an empty directory with Go 1.24 or newer:

```sh
go mod init example.com/counter
go get github.com/VintlGvard/LugoTUI@v0.5.0
```

Save as `main.go`:

```go
package main

import (
	"log"

	lugo "github.com/VintlGvard/LugoTUI"
)

func counter(rt *lugo.Runtime) *lugo.Node {
	return lugo.Column(
		lugo.Textf("Count: %d", rt.Int("count")),
		lugo.Button("Add").SetID("add").AutoFocus().OnClickErr(func() error {
			return rt.AddInt("count", 1)
		}),
	)
}

func main() {
	if err := lugo.QuickViewFunc(counter, nil, lugo.WithState("count", 0)); err != nil {
		log.Fatal(err)
	}
}
```

Run `go run .` and press Enter. `AddInt` updates the model and LugoTUI calls `counter` again. Ctrl+C quits.

### Test a keypress

Save as `main_test.go` next to `main.go`, then run `go test .`. Pilot drives the same view in memory.

```go
package main

import (
	"testing"

	lugo "github.com/VintlGvard/LugoTUI"
	"github.com/VintlGvard/LugoTUI/tuitest"
)

func TestCounter(t *testing.T) {
	p := tuitest.New(t, tuitest.WithProgramOption(
		lugo.WithViewFunc(counter), lugo.WithState("count", 0),
	))
	p.AssertFocus("add")
	p.Press("enter")
	p.AssertContains("Count: 1")
}
```
<!-- #endregion go -->

### Mix Go and Lua

Go registers widgets with `WithSlot`. Lua places them with `ui.slot`. Both examples need their Go host, so run them from a checkout of `main` rather than the standalone CLI.

**Orbit** — switch from Saturn to a live byte inspector:

```sh
git clone https://github.com/VintlGvard/LugoTUI.git
cd LugoTUI
go run ./examples/orbit
```

Type a note. In [relay.lua](examples/orbit/relay.lua), replace `"planet"` with `"signal"` and save. The canvas now shows the bytes of your note. Try `"missing"` to see a rejected reload, then restore `"planet"`. Press **Ctrl+C** to quit.

**Request Trace** — change a latency chart while editing a note. From the same repository root:

```sh
go run ./examples/trace
```

Set `details = true` in [trace.lua](examples/trace/trace.lua) and save. Lua swaps the sparkline for a breakdown while the Go input keeps your draft. Run `go test ./examples/trace` to replay the [reload and rollback test](examples/trace/main_test.go).

## Where to go next

- [Harbor Log](examples/reference/README.md): explore a Go workspace with an optional Lua layout, [watch the terminal recording](docs/assets/demo.gif) or [browse the widget gallery](docs/widget-gallery.md).
- [More examples](examples/README.md): offline Markdown streaming, a worker with cancellation and a standalone Lua workbench.
- [Widgets](docs/widgets.md): flex, grid, virtual lists, stacked dialogs, a multiline composer, diffs and custom Go canvases.
- [Lua modules](docs/lua-apps.md), [hybrid slots](docs/hybrid-slots.md), [Go/Lua parity](docs/go-lua-parity.md), [schema](docs/component-schema.md) and [migration](docs/migrate-0.5.0.md).
- [Architecture](docs/architecture.md): state ownership and transaction boundaries. [Linux sandbox](docs/sandbox.md) for untrusted scripts.
- [CLI installation and checksums](docs/install.md), [package manifests](packaging/README.md) and [framework comparison](docs/comparison.md).
- [Agent guide](https://vintlgvard.github.io/LugoTUI/ai-agents.html): install with `npx skills add VintlGvard/LugoTUI --skill lugotui`. Inspect with [DevTools](docs/dev-tools.md) or opt in to [local IPC](docs/socket-protocol.md).

## Performance

The v0.5.0 audit measured an 8.04 MiB stripped Linux/amd64 CLI and up to 15.91 MiB idle RSS in the final four-mode PTY series. The [benchmark report](docs/benchmarks.md) includes the earlier budget overshoot, workloads, allocations and latency trade-offs. Build with `CGO_ENABLED=0` for a pure Go binary.

## Development

[Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md) · [MPL-2.0](LICENSE)

[![CI](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml/badge.svg)](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/endpoint?url=https://vintlgvard.github.io/LugoTUI/coverage.json)](https://vintlgvard.github.io/LugoTUI/coverage.html)
