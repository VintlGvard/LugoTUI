# Contributing to LugoTUI

Thank you for contributing to LugoTUI. All contributions are welcome, from bug reports and documentation fixes to new examples, tests, and runtime improvements.

## Development setup

- **Go 1.24.0+** (see `go.mod`)
- **Zero CGO** by default for builds (`CGO_ENABLED=0`), plus a C toolchain when running `go test -race ./...`
- Optional tools: `golangci-lint`, `task` (see `Taskfile.yml`), `vhs` (for terminal recordings), and Node.js 20+ (for the VitePress documentation site)

## Verification commands

Run the standard checks from the repository root before opening a pull request:

```sh
test -z "$(gofmt -l .)"
go build ./...
go test -race ./...
go vet ./...
go run ./cmd/lugotui --check
go run ./cmd/lugotui --app internal/assets/demo.lua --check
go run ./examples/reference -hybrid -check
```

Or use `Makefile` / `Taskfile.yml`:

```sh
make test     # gofmt check, race tests, go vet
make cover    # race-enabled coverage report
make lint     # gofmt, go vet, golangci-lint (if installed)
make check    # build static binary and run --check
```

## Schema and LuaLS generated references

`internal/core` is the canonical source of truth for component metadata and Lua constructors. Do not hand-edit `docs/component-schema.md`, `docs/component-schema.json`, or `docs/lugotui.d.lua`.

When component metadata or Lua signatures change, regenerate and verify drift tests:

```sh
go test ./internal/core -run '^TestComponentSchemaReference$' -update-schema-reference
go test ./internal/script/lua -run '^TestLuaLSReference$' -update-luals
```

## Writing tests

- Prefer deterministic in-memory tests using `tuitest.Pilot` (`tuitest.New`, virtual clock `Advance`, keyboard/mouse/paste helpers, bounds and clipping assertions) rather than wall-clock sleeps.
- Preserve `CGO_ENABLED=0` compatibility across all production packages and examples.
- Maintain `api_version = 1` and IPC `protocol_version = 1` backward compatibility.

## Documentation and examples

- Existing markdown files under `docs/`, `README.md`, `CHANGELOG.md`, and `examples/` are the single source of truth for the documentation website.
- Avoid duplicating documentation across multiple markdown copies.
- Run the site link and build checks if you touch documentation pages (see `.github/workflows/ci.yml`).
- In `site/`, run `npm ci` and `npm run dev` or `npm run build` with Go 1.24+ on `PATH`. Both scripts capture Orbit at two terminal sizes, compile its Go/WASM worker and include the matching `wasm_exec.js`. Restart the dev server after changing the Go scene or worker. Generated files stay out of Git.
- Test Orbit with `go test ./site/orbit`. Browser edits must pass the closed grammar in `site/orbit/session.go` before reaching Lua. A worker keeps the page responsive but does not impose a hard memory limit. Keep new constructs bounded and test rejected input as well as successful reloads.

## Pull request guidelines

- Keep commits small, focused, and logically scoped.
- Describe the problem solved, trade-offs, and the verification commands you ran.
- Do not include unrelated changes or temporary artifacts.

## License

By contributing, you agree that your contributions will be licensed under the [Mozilla Public License 2.0 (MPL-2.0)](LICENSE).
