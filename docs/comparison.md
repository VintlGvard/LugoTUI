# Choosing a terminal UI framework

Start with the change you expect to make most often. These are workflow differences, not a speed ranking. The LugoTUI examples target the v0.5.0 API; the upstream links track their projects.

## When Go owns the application

**LugoTUI** fits a Go tool whose layout changes independently of its logic. Mount a Go editor with `WithSlot`, place it in a Lua layout with `ui.slot`, and edit that file without rebuilding the host. A successful reload creates new callbacks and restores compatible widget state by ID and type. A rejected edit leaves the previous app running. [Try the trace example](../examples/README.md#request-trace).

There is a cost. A mixed app crosses a language boundary and needs stable IDs. The embedded VM is not a security boundary. [Process isolation](sandbox.md) excludes custom Go slots. Pure Go avoids Lua authoring but has no file hot reload. [Compare the two APIs](go-lua-parity.md).

**[Bubble Tea](https://github.com/charmbracelet/bubbletea)** suits a team that wants Go messages, `Update` and `View` as the application boundary. [Bubbles](https://github.com/charmbracelet/bubbles) supplies components, [Lip Gloss](https://github.com/charmbracelet/lipgloss) supplies styling, and [Wish](https://github.com/charmbracelet/wish) is a separate choice for SSH. If your application already has a message loop and Charm components, start there.

**[tview](https://github.com/rivo/tview)** is a direct route to a Go form, table or tree with imperative widget methods on `tcell`. If the job is to update a few existing controls in response to callbacks, a separate layout language may add little.

## When language or deployment decides

**[OpenTUI](https://github.com/anomalyco/opentui)** offers a Zig core with a C API, TypeScript, React, Solid and Rust options. Look at its packages for SSH, media and browser use. If you already use JSX, compare a real component there before adopting Go and Lua.

**[Textual](https://textual.textualize.io/)** is a natural starting point for Python teams with CSS-style layouts. Its [Pilot](https://textual.textualize.io/guide/testing/) also drives headless tests. In LugoTUI, [Pilot](https://pkg.go.dev/github.com/VintlGvard/LugoTUI/tuitest) runs inside `go test` with a virtual clock.

**[Ratatui](https://ratatui.rs/)** is worth trying for Rust applications that want immediate-mode drawing and explicit control of the event loop. Its [examples](https://ratatui.rs/examples/) show the frame and widget code together.

## A useful evaluation exercise

Build a long scrolling view with an editor. Resize it mid-draft, open and dismiss a dialog, and check where focus returns. Then automate that sequence. For LugoTUI, start with the [Harbor Log tests](../examples/reference/main_test.go), inspect the tree with [DevTools](dev-tools.md), and enable [IPC](socket-protocol.md) only if a trusted external client needs control.
