---
title: Quickstart
description: Run the LugoTUI catalog, hot reload a Lua file, then build and test a Go counter from an empty directory.
---

# Quickstart

[Go counter](#go-library) · [Lua app](#run-a-lua-app) · [Go + Lua](#try-both-languages)

With Go 1.24+, run the widget catalog from any directory. Press Tab to move focus and Ctrl+C to exit.

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0
```

Prefer a [prebuilt CLI](/docs/install)? Start it with `lugotui`. For a Go project, [skip to the counter](#go-library).

## Run a Lua app

Save this as `app.lua`. The CLI embeds Lua, so no separate interpreter is needed.

<<< @/examples/quickstart/app.lua

```sh
go run github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0 --app app.lua
```

Type a note. Change `Draft` to `Review` in the file and save. The label changes and your note stays. Try a syntax error, then undo it. F5 requests a reload; Ctrl+C quits. The default 150 ms is a polling interval, not a latency guarantee.

For repeated runs, install `go install github.com/VintlGvard/LugoTUI/cmd/lugotui@v0.5.0` and put `GOBIN` (default: `GOPATH/bin`) on `PATH`. Use `lugotui --app app.lua --check` without a terminal. Run only trusted files in the normal CLI.

<!-- #region go -->
## Go library

Start in an empty directory with Go 1.24 or newer:

```sh
go mod init example.com/counter
go get github.com/VintlGvard/LugoTUI@v0.5.0
```

Save as `main.go`:

<<< @/examples/quickstart/main.go

Run `go run .` and press Enter. `AddInt` updates the model and LugoTUI calls `counter` again. Ctrl+C quits.

### Test a keypress

Save as `main_test.go` next to `main.go`, then run `go test .`. Pilot drives the same view in memory.

<<< @/examples/quickstart/main_test.go

<!-- #endregion go -->

## Try both languages

From the `main` branch (not the standalone CLI):

```sh
git clone https://github.com/VintlGvard/LugoTUI.git
cd LugoTUI
go run ./examples/trace
```

Type a note, then change `details` to `true` in `examples/trace/trace.lua`. The chart changes around the Go input. [Reproduce the rollback test](/examples/README#request-trace).

## Next steps

- [CLI Installation & Checksums](/docs/install)
- [Pure Go Guide](/pure-go)
- [Multi-file Lua Apps & Hot Reload](/docs/lua-apps)
- [Hybrid Go/Lua Slots](/docs/hybrid-slots)
- [Runnable Examples](/examples/README)
