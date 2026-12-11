# CLI installation

Use [latest release assets](https://github.com/VintlGvard/LugoTUI/releases/latest). Choose `linux`, `macos` or `windows`, then `amd64` (x86-64) or `arm64` (ARM64). Unix archives are `lugotui_<version>_<os>_<arch>.tar.gz`; Windows archives are `lugotui_<version>_windows_<arch>.zip`. Also download `SHA256SUMS.txt`.

## Verify before running

Compare your archive's hash with its exact filename entry in `SHA256SUMS.txt`:

```sh
# Linux
sha256sum lugotui_*_linux_amd64.tar.gz
# macOS
shasum -a 256 lugotui_*_macos_arm64.tar.gz
```

```powershell
Get-FileHash .\lugotui_*_windows_amd64.zip -Algorithm SHA256
```

A matching hash detects corruption; a checksum downloaded from the same release is not an independent signature or proof of publisher identity. Do not execute a mismatching archive.

## Linux

From the directory containing the downloaded archive:

```sh
mkdir -p lugotui-bin
tar -xzf lugotui_*_linux_amd64.tar.gz --strip-components=1 -C lugotui-bin
mkdir -p "$HOME/.local/bin"
install -m 755 ./lugotui-bin/lugotui "$HOME/.local/bin/lugotui"
export PATH="$HOME/.local/bin:$PATH"
```

Persist that `PATH` setting in your shell profile if needed. Substitute `arm64` for ARM64 machines.

## macOS

```sh
mkdir -p lugotui-bin
tar -xzf lugotui_*_macos_arm64.tar.gz --strip-components=1 -C lugotui-bin
mkdir -p "$HOME/.local/bin"
install -m 755 ./lugotui-bin/lugotui "$HOME/.local/bin/lugotui"
export PATH="$HOME/.local/bin:$PATH"
```

Persist `PATH` in your shell profile (for example `~/.zprofile` with zsh). Intel Macs need the `amd64` archive. These binaries are not signed/notarized; Gatekeeper may block downloaded executables. Verify the source and checksum first, then use macOS's per-app approval flow if you trust the binary. Do not disable Gatekeeper globally. Building from source is an alternative.

## Windows PowerShell

```powershell
Expand-Archive .\lugotui_*_windows_amd64.zip -DestinationPath .\lugotui-bin
$bin = Join-Path $env:LOCALAPPDATA 'LugoTUI\bin'
New-Item -ItemType Directory -Force $bin | Out-Null
Copy-Item (Get-ChildItem -Path .\lugotui-bin -Filter 'lugotui.exe' -Recurse).FullName (Join-Path $bin 'lugotui.exe')
$env:Path = "$bin;$env:Path"
```

Add `%LOCALAPPDATA%\LugoTUI\bin` to your **user** `Path` in Windows Environment Variables for future terminals. The assignment above changes only this PowerShell session. ARM64 machines need the `arm64` archive.

## Verify PATH independently of the download directory

Open a new terminal after persisting `PATH`. From another directory, with no repository checkout required:

```sh
lugotui --help
lugotui --version
lugotui --check
lugotui --app /absolute/path/to/app.lua
```

`--help` and `--version` report usage and version information.

PowerShell accepts `lugotui --app C:\path\to\app.lua`. A relative `--app` path is resolved from the current working directory. Without `--app`, the CLI uses the bundled demo (a repository checkout may select its demo file for live editing). `--check` runs headlessly; normal launch requires an interactive terminal. Default quit keys are `Ctrl+Q` and `Ctrl+C`; `F5` reloads.

## CLI usage

The flags below describe this source tree. Run `lugotui --help` to check what your installed version supports.

| Command | Purpose |
| --- | --- |
| `lugotui --app app.lua --check` | Load, validate and draw one headless frame. Does not test input or start the watcher. |
| `lugotui --app app.lua --snapshot` | Print a semantic IPC v1 snapshot as JSON; implies `--check`. |
| `lugotui --lua-root ./scene --app app.lua` | Allow local Lua imports inside `scene`. The entry path is root-relative; see [module rules](lua-apps.md). |
| `lugotui --app app.lua --hot-reload-interval=0` | Disable polling; F5 still requests reload. The default for host files is 150 ms. |
| `lugotui --app app.lua --dev-tools` | Enable the local F12 [inspector](dev-tools.md). |
| `lugotui --app app.lua --socket /path/to/private-dir/app.sock` | Enable [local JSON Lines IPC](socket-protocol.md). Debug metrics require `--debug-ipc` as a separate opt-in. |
| `lugotui --sandbox --app app.lua --check` | Check one Lua file in the [Linux process sandbox](sandbox.md). Do not combine it with a module root, socket or inspector. |

## Install from Go source instead

Requires Go 1.24.0+:

```sh
go install github.com/VintlGvard/LugoTUI/cmd/lugotui@latest
go env GOBIN GOPATH
```

Add `GOBIN` to `PATH`, or the `bin` subdirectory of `GOPATH` when `GOBIN` is empty. This installs the Lua runner; custom Go callbacks require your own Go host. See [README](../README.md#1-go-library) and [IPC](socket-protocol.md) for those paths.

To try the checked-out version instead of the latest release, build from the repository root:

```sh
CGO_ENABLED=0 go build -o ./lugotui ./cmd/lugotui
./lugotui --check
```

In PowerShell, set `$env:CGO_ENABLED = '0'`, build with `-o lugotui.exe`, and run `./lugotui.exe --check`. A `CGO_ENABLED=0` build does not make the optional Linux sandbox or system clipboard helpers available on every installation.

## Verification scope

Archive availability, headless checks and cross-compilation do not verify native terminal behavior. Test input, resize and terminal restoration on the target backend; see [terminal fallbacks](terminal.md). On macOS or Windows, the separate Linux process sandbox is not available. Run only trusted scripts there or supply isolation outside LugoTUI.
