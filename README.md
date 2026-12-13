# LugoTUI

**English** · [Русский](https://github.com/VintlGvard/LugoTUI/blob/main/README.ru.md) · [简体中文](https://github.com/VintlGvard/LugoTUI/blob/main/README.zh-CN.md)

**Build terminal UIs in Go and Lua.**

Write the whole app in Go or Lua, or let Lua arrange Go widgets while Go owns the state.

[Try Orbit](https://vintlgvard.github.io/LugoTUI/#orbit) · [Quickstart](https://vintlgvard.github.io/LugoTUI/quickstart.html) · [Examples](https://vintlgvard.github.io/LugoTUI/examples/README.html) · [Go API](https://pkg.go.dev/github.com/VintlGvard/LugoTUI)

[![Orbit: Lua layout beside a terminal rendering of Saturn](https://raw.githubusercontent.com/VintlGvard/LugoTUI/main/docs/assets/orbit.png)](https://vintlgvard.github.io/LugoTUI/#orbit)

Select **Run in browser** and type `Aλ`. Choose **Signal**, then **Break slot**. Type `x` without clicking the input again. The layout change fails, but the log reads `Aλx`.

## Run the widget catalog

With Go 1.24+ and a terminal:

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

Press **Tab** to move focus and **Ctrl+C** to quit. [Download the CLI](https://github.com/VintlGvard/LugoTUI/releases/latest)

[Build a Go counter](https://vintlgvard.github.io/LugoTUI/quickstart.html#go-library) · [Run a Lua app](https://vintlgvard.github.io/LugoTUI/quickstart.html#run-a-lua-app) · [Mix Go and Lua](https://vintlgvard.github.io/LugoTUI/quickstart.html#try-both-languages)

## See a full app

[Harbor Log](https://vintlgvard.github.io/LugoTUI/examples/reference/README.html) streams a report beside a code diff. Press **F4** to start the replay and **F2** to open the command palette.

[Testing](https://vintlgvard.github.io/LugoTUI/quickstart.html#test-a-keypress) · [Agent guide](https://vintlgvard.github.io/LugoTUI/ai-agents.html) · [Benchmarks](https://vintlgvard.github.io/LugoTUI/docs/benchmarks.html) · [Contributing](https://github.com/VintlGvard/LugoTUI/blob/main/CONTRIBUTING.md) · [MPL-2.0](https://github.com/VintlGvard/LugoTUI/blob/main/LICENSE)
