import argparse
import errno
import fcntl
import os
import pty
import selectors
import struct
import subprocess
import termios
import time
from pathlib import Path
from tempfile import TemporaryDirectory


def run(binary, source, sandbox):
    master, slave = pty.openpty()
    before = termios.tcgetattr(slave)

    def window(rows, cols):
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", rows, cols, 0, 0))

    def update_source(text):
        pending = source.with_suffix(".pending")
        pending.write_text(text, encoding="utf-8")
        pending.replace(source)

    window(24, 80)
    update_source('return {view=ui.text{id="status",text="first-frame"}}\n')
    argv = [binary, "--app", source]
    if sandbox:
        argv.append("--sandbox")

    def child_setup():
        os.setsid()
        fcntl.ioctl(0, termios.TIOCSCTTY, 0)

    process = subprocess.Popen(argv, stdin=slave, stdout=slave, stderr=slave,
                               preexec_fn=child_setup, env={**os.environ, "TERM": "xterm-256color"})
    observed = bytearray()
    selector = selectors.DefaultSelector()
    selector.register(master, selectors.EVENT_READ)

    def collect(marker):
        deadline = time.monotonic() + 6
        start = len(observed)
        while marker is None or marker not in observed[start:]:
            if process.poll() is not None:
                break
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise TimeoutError(f"{marker!r}: {observed[-2048:]!r}")
            if selector.select(min(0.15, remaining)):
                try:
                    observed.extend(os.read(master, 65536))
                except OSError as err:
                    if err.errno != errno.EIO:
                        raise
                    break
        if marker is not None and marker not in observed[start:]:
            raise RuntimeError(f"missing {marker!r}: {observed[-2048:]!r}")

    try:
        collect(b"first-frame")
        if not sandbox:
            window(26, 100)
            update_source("invalid Lua !!!\n")
            collect(b"parse error")
            update_source('return {view=ui.text{id="status",text="restored-frame"}}\n')
            collect(b"restored-frame")
        os.write(master, b"\x11")
        collect(None)
        if process.wait(timeout=2) != 0:
            raise RuntimeError(f"exit {process.returncode}: {observed[-2048:]!r}")
        if termios.tcgetattr(slave) != before:
            raise RuntimeError("terminal mode was not restored")
        print(f"sandbox={sandbox} exact termios restore, {len(observed)} PTY bytes", flush=True)
    finally:
        if process.poll() is None:
            process.kill()
            process.wait()
        selector.close()
        os.close(master)
        os.close(slave)


def main():
    parser = argparse.ArgumentParser(description="Exercise the LugoTUI CLI in a controlling PTY on Linux.")
    parser.add_argument("binary", type=Path)
    parser.add_argument("--sandbox", action="store_true")
    args = parser.parse_args()
    with TemporaryDirectory(prefix="lugotui-pty-") as directory:
        run(args.binary.resolve(), Path(directory) / "smoke.lua", args.sandbox)


if __name__ == "__main__":
    main()
