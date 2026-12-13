# LugoTUI

**English** · [Русский](https://github.com/VintlGvard/LugoTUI/blob/main/README.ru.md) · [简体中文](https://github.com/VintlGvard/LugoTUI/blob/main/README.zh-CN.md)\
[![CI](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml/badge.svg)](https://github.com/VintlGvard/LugoTUI/actions/workflows/ci.yml) ![Coverage](https://img.shields.io/endpoint?url=https://vintlgvard.github.io/LugoTUI/coverage.json)

**Declarative terminal UIs for Go and Lua.**

Build a reactive terminal app in Go or Lua. In a hybrid app, Go owns the state and widgets, while Lua controls the layout.\
Pure Go · No CGO required · Lua 5.1 · Linux / macOS / Windows

[Try Orbit](https://vintlgvard.github.io/LugoTUI/#orbit) · [Quickstart](https://vintlgvard.github.io/LugoTUI/quickstart.html) · [Examples](https://vintlgvard.github.io/LugoTUI/examples/README.html) · [Go API](https://pkg.go.dev/github.com/VintlGvard/LugoTUI)

[![Orbit: Lua layout beside a terminal rendering of Saturn](https://raw.githubusercontent.com/VintlGvard/LugoTUI/main/docs/assets/orbit.png)](https://vintlgvard.github.io/LugoTUI/#orbit)

Select **Run in browser** and type `Aλ`. Choose **Signal**, then **Break slot**. Type `x` without clicking the input again. The layout change fails, but the log reads `Aλx`.

## Features

- Compose reactive views with Flexbox and Grid.
- Reload Lua layouts without restarting the app. A failed edit leaves the last working view in place.
- Combine editors, virtual lists, dialogs, Markdown, diffs and custom canvases.
- Test keyboard interactions with Pilot and inspect the widget tree with DevTools.
- Let local tools and AI agents inspect the UI through opt-in JSON Lines IPC.

## Quickstart

Run the widget catalog with Go 1.24+:

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

Press **Tab** to move focus and **Ctrl+C** to quit. [Download the CLI](https://github.com/VintlGvard/LugoTUI/releases/latest)

Or add LugoTUI to an existing Go module:

```sh
go get github.com/VintlGvard/LugoTUI@v0.5.0
```

[Build a Go counter](https://vintlgvard.github.io/LugoTUI/quickstart.html#go-library) · [Run a Lua app](https://vintlgvard.github.io/LugoTUI/quickstart.html#run-a-lua-app) · [Mix Go and Lua](https://vintlgvard.github.io/LugoTUI/quickstart.html#try-both-languages)

## A minimal Lua view

Save as `app.lua`:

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

Type a note. Change `Draft` to `Review` in the file and save. The label updates while your note stays in the field.

## See a full app

[Harbor Log](https://vintlgvard.github.io/LugoTUI/examples/reference/README.html) streams a report beside a code diff. Press **F4** to start the replay and **F2** to open the command palette.

[Widget gallery](https://vintlgvard.github.io/LugoTUI/docs/widget-gallery.html) · [Compare frameworks](https://vintlgvard.github.io/LugoTUI/docs/comparison.html) · [Changelog](https://vintlgvard.github.io/LugoTUI/changelog.html)

[Testing](https://vintlgvard.github.io/LugoTUI/quickstart.html#test-a-keypress) · [Agent guide](https://vintlgvard.github.io/LugoTUI/ai-agents.html) · [Benchmarks](https://vintlgvard.github.io/LugoTUI/docs/benchmarks.html) · [Contributing](https://github.com/VintlGvard/LugoTUI/blob/main/CONTRIBUTING.md) · [MPL-2.0](https://github.com/VintlGvard/LugoTUI/blob/main/LICENSE)
