#!/usr/bin/env python3
import argparse
import json
import re
import subprocess
from pathlib import Path


def pick_color(pct: float) -> str:
    if pct >= 80:
        return "brightgreen"
    if pct >= 65:
        return "green"
    if pct >= 50:
        return "yellowgreen"
    if pct >= 35:
        return "yellow"
    return "orange"


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--profile", type=Path, required=True)
    parser.add_argument("--out-dir", type=Path, required=True)
    args = parser.parse_args()

    func_out = subprocess.check_output(
        ["go", "tool", "cover", f"-func={args.profile}"], text=True
    )
    match = re.search(r"total:\s+\(statements\)\s+([0-9.]+)%", func_out)
    if not match:
        raise SystemExit("Could not parse total coverage from go tool cover output")

    pct = float(match.group(1))
    args.out_dir.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        ["go", "tool", "cover", f"-html={args.profile}", "-o", str(args.out_dir / "coverage.html")],
        check=True,
    )

    badge = {
        "schemaVersion": 1,
        "label": "coverage",
        "message": f"{pct:.1f}%",
        "color": pick_color(pct),
    }
    (args.out_dir / "coverage.json").write_text(json.dumps(badge, indent=2) + "\n", encoding="utf-8")
    print(f"Generated coverage.html and coverage.json ({pct:.1f}%)")


if __name__ == "__main__":
    main()
