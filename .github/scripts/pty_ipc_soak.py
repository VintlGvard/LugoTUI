import argparse
import collections
import fcntl
import json
import os
import pty
import select
import socket
import statistics
import struct
import subprocess
import termios
import time
from pathlib import Path
from tempfile import TemporaryDirectory


SOURCE = """
return {
  view=ui.column{id="root",
    ui.text{id="status", text="soak-ready"},
    ui.textarea{id="editor", bind="draft", height=5, char_limit=256},
    ui.scroll{id="scroll", height=6,
      ui.text{text=string.rep("line 界\\n", 120)}
    },
  },
  actions={
    stream=function(e) ui.patch("status",{text=e.text}) end,
  },
}
"""


def run(binary, directory, seconds):
    source = directory / "app.lua"
    address = directory / "socket"
    source.write_text(SOURCE, encoding="utf-8")
    master, slave = pty.openpty()
    before = termios.tcgetattr(slave)

    def resize(rows, columns):
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", rows, columns, 0, 0))

    def control_terminal():
        os.setsid()
        fcntl.ioctl(0, termios.TIOCSCTTY, 0)

    resize(24, 80)
    with subprocess.Popen([binary, "--app", source, "--socket", address], stdin=slave, stdout=slave,
                          stderr=slave, preexec_fn=control_terminal,
                          env={**os.environ, "GOMAXPROCS": "2", "TERM": "xterm-256color"}) as process:
        output = bytearray()
        total_bytes = 0

        def drain(wait=0):
            nonlocal total_bytes
            while select.select([master], [], [], wait)[0]:
                data = os.read(master, 65536)
                total_bytes += len(data)
                output.extend(data)
                del output[:-8192]
                wait = 0

        try:
            ready = time.monotonic() + 8
            while not address.exists() or b"soak-ready" not in output:
                if process.poll() is not None or time.monotonic() >= ready:
                    raise RuntimeError(f"startup: {output!r}")
                drain(0.05)

            with socket.socket(socket.AF_UNIX) as client:
                client.settimeout(3)
                client.connect(str(address))
                with client.makefile("rwb") as stream:
                    def request(payload):
                        stream.write(json.dumps(payload).encode() + b"\n")
                        stream.flush()
                        reply = json.loads(stream.readline())
                        if not reply.get("ok"):
                            raise RuntimeError(f"{payload}: {reply}")
                        return reply.get("result")

                    started = time.monotonic()
                    next_sample = started
                    latencies = collections.deque(maxlen=65536)
                    count = reloads = resizes = 0
                    while time.monotonic() - started < seconds:
                        cycle = time.monotonic()
                        request({"method": "message", "action": "stream", "payload": {"text": f"stream-{count}"}})
                        latencies.append(time.monotonic() - cycle)
                        if count % 5 == 0:
                            os.write(master, b"\x1b[200~alpha\rbravo\x1b[201~\x1b[6~")
                            snap = request({"method": "snapshot"})
                            if snap["Focus"] != "editor" or not snap["Nodes"]:
                                raise RuntimeError(f"unexpected snapshot: {snap}")
                        if count % 40 == 39:
                            resize(26 + count % 3, 92 + count % 7)
                            resizes += 1
                        if count % 100 == 99:
                            pending = source.with_suffix(".pending")
                            pending.write_text(SOURCE.replace("soak-ready", f"reloaded-{count}"), encoding="utf-8")
                            pending.replace(source)
                            os.write(master, b"\x1b[15~")
                            marker = f"reloaded-{count}".encode()
                            deadline = time.monotonic() + 3
                            while marker not in output:
                                drain(0.03)
                                if time.monotonic() >= deadline:
                                    raise RuntimeError(f"reload {count} not observed")
                            reloads += 1
                        now = time.monotonic()
                        if now >= next_sample:
                            status = (Path("/proc") / str(process.pid) / "status").read_text()
                            print(f"elapsed={now-started:.1f} messages={count} pty_bytes={total_bytes}",
                                  *(line.strip() for line in status.splitlines()
                                    if line.startswith(("VmRSS:", "RssAnon:", "Threads:"))), flush=True)
                            next_sample = now + 30
                        count += 1
                        while (remaining := cycle + 0.05 - time.monotonic()) > 0:
                            drain(remaining)

                    ordered = sorted(latencies)
                    percentile = ordered[(len(ordered) * 95 + 99) // 100 - 1]
                    print(f"messages={count} reloads={reloads} resizes={resizes} "
                          f"p50_ms={statistics.median(ordered)*1000:.3f} p95_ms={percentile*1000:.3f}", flush=True)
            os.write(master, b"\x11")
            deadline = time.monotonic() + 5
            while process.poll() is None and time.monotonic() < deadline:
                drain(0.05)
            if process.poll() != 0 or address.exists() or termios.tcgetattr(slave) != before:
                raise RuntimeError("shutdown failed to restore terminal or remove socket")
            print("PASS: Ctrl+Q, socket removal, exact termios restore", flush=True)
        finally:
            if process.poll() is None:
                process.kill()
                process.wait()
            os.close(master)
            os.close(slave)


def main():
    parser = argparse.ArgumentParser(description="Exercise the CLI in a Linux PTY with local IPC traffic.")
    parser.add_argument("binary", type=Path)
    parser.add_argument("--seconds", type=int, default=900, choices=range(1, 1801), metavar="N")
    args = parser.parse_args()
    with TemporaryDirectory(prefix="lugotui-soak-") as directory:
        run(args.binary.resolve(), Path(directory), args.seconds)


if __name__ == "__main__":
    main()
