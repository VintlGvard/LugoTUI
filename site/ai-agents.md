---
title: AI Agent Integration
description: Integrate coding agents and automation with LugoTUI via local JSON Lines IPC, F12 DevTools, Linux bubblewrap sandboxing, and the LugoTUI Agent Skill.
---

# AI Agent Integration

LugoTUI is designed to be inspectable, testable, and automatable by coding agents without fragile screen scraping.

## Install the LugoTUI Agent Skill

Install the bundled `lugotui` skill directly from GitHub for compatible coding agents:

```sh
npx skills add VintlGvard/LugoTUI --skill lugotui
```

Or read the canonical skill specification: [skills/lugotui/SKILL.md](/skills/lugotui/SKILL).

## Tooling surface

| Capability | Purpose | Guide |
| --- | --- | --- |
| **Local JSON Lines IPC (`--socket`)** | Semantic `snapshot`, revision-checked `apply`, action `message`, host `events`, and opt-in read-only `inspect_metrics`. | [Agent IPC Socket Protocol](/docs/socket-protocol) |
| **F12 DevTools Inspector (`--dev-tools`)** | Live node tree, `Rect`/`Clip` outlines, frame timing metrics (`layoutUs`, `paintUs`, `flushUs`), event categories, and allowlisted model paths. | [DevTools & Diagnostics](/docs/dev-tools) |
| **Headless CLI Checks** | Validate parse, layout, and paint (`--check`) or dump semantic JSON (`--snapshot`) without a controlling terminal. | [CLI Installation & Flags](/docs/install) |
| **Linux Process Sandbox (`--sandbox`)** | Run untrusted standalone Lua scripts under bubblewrap (`bwrap`) without host filesystem, network, or socket access. | [Linux Sandbox](/docs/sandbox) |

## Minimal IPC session example

For a one-off check, run `lugotui --app app.lua --snapshot` on the [Quickstart file](/quickstart#run-a-lua-app). Expect `LayoutValid: true` and `Focus: "note"`. No socket is needed.

For a live session on Unix, run this from a checkout in the first terminal. Only connect trusted clients: they can change the UI and invoke actions.

```sh
session=$(mktemp -d) || exit 1
echo "$session/app.sock"
go run ./cmd/lugotui --app examples/workbench/app.lua --socket "$session/app.sock"
rmdir "$session"
```

Copy the printed path into a second terminal and request a snapshot:

```sh
python3 - /path/from/first/terminal/app.sock <<'PY'
import json, socket, sys

with socket.socket(socket.AF_UNIX) as client:
    client.settimeout(3)
    client.connect(sys.argv[1])
    client.sendall(b'{"method":"snapshot"}\n')
    with client.makefile() as stream:
        reply = json.loads(stream.readline())
    if not reply["ok"]:
        raise SystemExit(reply)
    state = reply["result"]
    print(state["Revision"], state["Focus"], len(state["Nodes"]))
PY
```

For an agent task, ask it to add a named input, validate `--check`, inspect its bounds with `--snapshot`, then exercise a real keypress with [Pilot](/quickstart#test-a-keypress). Use the socket only when a running session matters. Quit the session with Ctrl+C.

Read the full wire specification and security boundaries in the [Agent IPC Socket Protocol](/docs/socket-protocol).
