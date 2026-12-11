# Linux Process Sandbox

LugoTUI offers optional Linux process isolation for Lua applications. It uses kernel namespaces, read-only bind mounts and resource limits, not a VM or a guarantee against kernel vulnerabilities.

In-process Lua has a restricted standard library, source and conversion bounds, and execution deadlines. It has no `os`, `io`, `debug`, `package` or native loader. Without an explicit Go filesystem capability, only `require("ui")` is supported. Those controls do not put a hard memory cap on the VM or isolate trusted Go hooks. For scripts you do not trust, run the stock static CLI in the separate process described below. On non-Linux platforms `--sandbox` is unsupported; it does not fall back to in-process execution.

---

## 1. Sandbox Architecture & Prerequisites

The sandbox isolates the **entire UI process** at the operating system level rather than relying solely on language-level interpreter restrictions.

### System Prerequisites
- **Linux kernel** with user namespace support enabled (`CONFIG_USER_NS=y`).
- **`bubblewrap`** (`bwrap`) executable available on `$PATH`.
- **`prlimit`** executable (from `util-linux`) available on `$PATH`.
- **Static Binary:** The application must be compiled statically (`CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' ...` or `make build`).

### CLI Usage

```sh
# Run interactive UI in an isolated Linux sandbox
./lugotui --sandbox

# Validate an untrusted Lua script inside the sandbox headlessly
./lugotui --sandbox --app untrusted.lua --check
```

---

## 2. Isolation Guarantees

When `--sandbox` is activated, LugoTUI executes a new isolated instance using Linux namespaces and `prlimit` (not cgroups):

- **Filesystem isolation:** A `tmpfs` root has private `/proc` and `/dev`. No host directory or home is mounted. Only the following host files are bound read-only:
  1. The compiled `lugotui` executable itself.
  2. The regular `.lua` file (at most 1 MiB) selected with `--app`, if present.
- **Network Isolation:** Runs in an unshared, isolated network namespace (`--unshare-net`) with loopback unconfigured. No host network interfaces are exposed.
- **IPC & Process Isolation:** Runs in isolated PID and IPC namespaces (`--unshare-pid`, `--unshare-ipc`). The sandboxed process cannot inspect or signal any host processes.
- **Environment:** The child gets `TERM` from the caller and fixed `LANG=C.UTF-8`, `LUGOTUI_SANDBOXED=1` and `GOMEMLIMIT=512MiB`. The Go memory target is soft, not an RSS cap. Host credentials in environment variables are not forwarded.
- **Unavailable capabilities:** `--socket`, `--debug-ipc`, `--dev-tools`, and `--lua-root` cannot be combined with `--sandbox`. External clipboard backends and OSC 52 output are disabled. Do not paste secrets into an untrusted app; terminal paste is still user input.
- **Fail-Closed Security:** If namespace creation, mounting, or resource limits fail, the process aborts immediately. It **never** falls back to unconfined execution.

---

## 3. Resource Limits (via `prlimit`)

The sandboxed process is subjected to strict kernel resource caps:

| Resource Limit | Value | Description |
| --- | --- | --- |
| Address Space (`RLIMIT_AS`) | 4 GiB | Virtual address space limit per process, inherited by children. |
| CPU Time (`RLIMIT_CPU`) | 120 seconds | CPU time limit per process before SIGXCPU; inherited by children. |
| Open File Descriptors (`RLIMIT_NOFILE`) | 64 | Maximum number of open file descriptors. |

*Note:* Address space caps apply to virtual allocations and do not represent target resident set sizes (RSS).

---

## 4. Operational Considerations & Limitations

- **Terminal I/O:** Standard input and output (`stdin`/`stdout`) remain attached to the user's terminal emulator for interactive TUI rendering. This is process isolation, not a defense against vulnerabilities in terminal emulator escape sequence parsers.
- **Programmatic options:** Go callbacks, custom clipboard/render/terminal policy, Lua filesystem options, slots, inline source, initial host state and the managed `Program` control channel cannot cross the subprocess boundary. Use one Lua file or the embedded demo; a Lua `theme` declaration inside that file does not need a Go theme option.
- **Live Hot-Reload in Sandbox:** Editing an external Lua file bound read-only via `--app` may require restarting the sandbox if the editor replaces inodes during atomic saves.
- **In-Process vs. Subprocess:** `tui.Load(...)` in Go is trusted in-process execution. Restricted Lua libraries and deadlines do **not** impose a hard VM heap limit or constitute a security boundary. `--sandbox` requests OS process isolation subject to the requirements above.

### Re-execution and embedded Go hosts

`--sandbox` starts `prlimit`, then `bwrap`, then **the current executable** resolved through symlinks. Inside the sandbox that executable is `/app`; the optional Lua file is `/ui.lua`. The child receives `--app /ui.lua` if applicable, an explicitly set `--hot-reload-interval`, and requested `--check` or `--snapshot` flags. It does not receive `--sandbox`. With no `--app`, the child uses the embedded demo.

The stock `lugotui` CLI implements this child command-line contract. A custom executable calling `tui.RunOptions` with `Sandbox: true` is supported only if its entry point also accepts those flags and invokes the runner **before** unrelated host initialization. Arbitrary Go hosts are not automatically supported: flags, services, credentials, callbacks and application state are not serialized or recreated. A host that always enables `Sandbox` can recurse; one that ignores child flags can start the wrong program. Prefer invoking the stock static CLI as a separate process for untrusted Lua.

The child root contains no dynamic linker, shared libraries, terminal database or host configuration. Use a static build and a terminal type supported by the compiled-in terminal descriptions. Containers, security policies, or disabled unprivileged user namespaces can prevent bubblewrap from starting even when both tools are installed. Such failures return a nonzero CLI exit status; they never trigger an unisolated fallback.

### Verification scope

Both `--sandbox --check` and an interactive Linux PTY smoke were verified with a `CGO_ENABLED=0` binary, `bwrap` and `prlimit`. The isolated session has no controlling `/dev/tty`; the sandbox screen uses the existing stdin/stdout terminal without changing isolation or exposing host devices. To repeat the interactive check, run `python3 .github/scripts/pty_smoke.py /path/to/lugotui --sandbox`. It verifies first paint, Ctrl+Q, and exact restoration of terminal attributes. Sandbox resize and other terminal profiles are not covered by this smoke test.
