#!/usr/bin/env python3
import argparse
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
REPO = "VintlGvard/LugoTUI"
HOMEPAGE = "https://vintlgvard.github.io/LugoTUI/"
DESC = "Declarative TUI framework for Go and Lua with reactive rendering, hot reload, rich widgets, AI-agent tooling and zero CGO"

EXPECTED_ASSETS = (
    "linux_amd64.tar.gz",
    "linux_arm64.tar.gz",
    "macos_amd64.tar.gz",
    "macos_arm64.tar.gz",
    "windows_amd64.zip",
    "windows_arm64.zip",
)


def parse_version(raw: str) -> tuple[str, str]:
    clean = raw.lstrip("v")
    if not re.fullmatch(r"\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?", clean):
        raise ValueError(f"Invalid version: {raw}")
    return f"v{clean}", clean


def parse_checksums(path: Path, tag: str) -> dict[str, str]:
    sums: dict[str, str] = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        line = line.strip()
        if not line:
            continue
        parts = line.split()
        if len(parts) != 2:
            raise ValueError(f"Malformed checksum line: {line}")
        digest, name = parts
        if not re.fullmatch(r"[0-9a-f]{64}", digest):
            raise ValueError(f"Invalid SHA256 digest for {name}: {digest}")
        sums[name] = digest

    by_target: dict[str, str] = {}
    for target in EXPECTED_ASSETS:
        filename = f"lugotui_{tag}_{target}"
        if filename not in sums:
            raise KeyError(f"Missing checksum for {filename}")
        by_target[target] = sums[filename]
    return by_target


def render_homebrew(tag: str, ver: str, sums: dict[str, str]) -> str:
    base = f"https://github.com/{REPO}/releases/download/{tag}"
    return f"""class Lugotui < Formula
  desc "{DESC}"
  homepage "{HOMEPAGE}"
  version "{ver}"
  license "MPL-2.0"

  on_macos do
    if Hardware::CPU.arm?
      url "{base}/lugotui_{tag}_macos_arm64.tar.gz"
      sha256 "{sums["macos_arm64.tar.gz"]}"
    else
      url "{base}/lugotui_{tag}_macos_amd64.tar.gz"
      sha256 "{sums["macos_amd64.tar.gz"]}"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "{base}/lugotui_{tag}_linux_arm64.tar.gz"
      sha256 "{sums["linux_arm64.tar.gz"]}"
    else
      url "{base}/lugotui_{tag}_linux_amd64.tar.gz"
      sha256 "{sums["linux_amd64.tar.gz"]}"
    end
  end

  def install
    bin.install "lugotui"
    pkgshare.install "demo.lua", "LICENSE", "NOTICE", "README.md"
  end

  test do
    assert_match "lugotui {tag}", shell_output("#{{bin}}/lugotui --version")
    system "#{{bin}}/lugotui", "--check"
    system "#{{bin}}/lugotui", "--app", "#{{pkgshare}}/demo.lua", "--check"
  end
end
"""


def render_pkgbuild(tag: str, ver: str, sums: dict[str, str]) -> str:
    aur_ver = ver.replace("-", "_")
    base = f"https://github.com/{REPO}/releases/download/{tag}"
    return f"""pkgname=lugotui-bin
pkgver={aur_ver}
_tag={tag}
pkgrel=1
pkgdesc="{DESC}"
arch=('x86_64' 'aarch64')
url="https://github.com/{REPO}"
license=('MPL-2.0')
provides=('lugotui')
conflicts=('lugotui')
source_x86_64=("lugotui_${{_tag}}_linux_amd64.tar.gz::{base}/lugotui_${{_tag}}_linux_amd64.tar.gz")
source_aarch64=("lugotui_${{_tag}}_linux_arm64.tar.gz::{base}/lugotui_${{_tag}}_linux_arm64.tar.gz")
sha256sums_x86_64=('{sums["linux_amd64.tar.gz"]}')
sha256sums_aarch64=('{sums["linux_arm64.tar.gz"]}')

package() {{
  local _arch_dir="lugotui_${{_tag}}_linux_amd64"
  if [ "$CARCH" = "aarch64" ]; then
    _arch_dir="lugotui_${{_tag}}_linux_arm64"
  fi
  install -Dm755 "${{srcdir}}/${{_arch_dir}}/lugotui" "${{pkgdir}}/usr/bin/lugotui"
  install -Dm644 "${{srcdir}}/${{_arch_dir}}/demo.lua" "${{pkgdir}}/usr/share/lugotui/demo.lua"
  install -Dm644 "${{srcdir}}/${{_arch_dir}}/LICENSE" "${{pkgdir}}/usr/share/licenses/${{pkgname}}/LICENSE"
  install -Dm644 "${{srcdir}}/${{_arch_dir}}/NOTICE" "${{pkgdir}}/usr/share/licenses/${{pkgname}}/NOTICE"
}}
"""


def render_srcinfo(tag: str, ver: str, sums: dict[str, str]) -> str:
    aur_ver = ver.replace("-", "_")
    base = f"https://github.com/{REPO}/releases/download/{tag}"
    return f"""pkgbase = lugotui-bin
\tpkgdesc = {DESC}
\tpkgver = {aur_ver}
\tpkgrel = 1
\turl = https://github.com/{REPO}
\tarch = x86_64
\tarch = aarch64
\tlicense = MPL-2.0
\tprovides = lugotui
\tconflicts = lugotui
\tsource_x86_64 = lugotui_{tag}_linux_amd64.tar.gz::{base}/lugotui_{tag}_linux_amd64.tar.gz
\tsha256sums_x86_64 = {sums["linux_amd64.tar.gz"]}
\tsource_aarch64 = lugotui_{tag}_linux_arm64.tar.gz::{base}/lugotui_{tag}_linux_arm64.tar.gz
\tsha256sums_aarch64 = {sums["linux_arm64.tar.gz"]}

pkgname = lugotui-bin
"""


def render_scoop(tag: str, ver: str, sums: dict[str, str]) -> str:
    base = f"https://github.com/{REPO}/releases/download/{tag}"
    manifest = {
        "version": ver,
        "description": DESC,
        "homepage": HOMEPAGE,
        "license": "MPL-2.0",
        "architecture": {
            "64bit": {
                "url": f"{base}/lugotui_{tag}_windows_amd64.zip",
                "hash": sums["windows_amd64.zip"],
                "extract_dir": f"lugotui_{tag}_windows_amd64",
            },
            "arm64": {
                "url": f"{base}/lugotui_{tag}_windows_arm64.zip",
                "hash": sums["windows_arm64.zip"],
                "extract_dir": f"lugotui_{tag}_windows_arm64",
            },
        },
        "bin": "lugotui.exe",
        "checkver": {
            "github": f"https://github.com/{REPO}",
        },
        "autoupdate": {
            "architecture": {
                "64bit": {
                    "url": f"https://github.com/{REPO}/releases/download/v$version/lugotui_v$version_windows_amd64.zip",
                    "extract_dir": "lugotui_v$version_windows_amd64",
                },
                "arm64": {
                    "url": f"https://github.com/{REPO}/releases/download/v$version/lugotui_v$version_windows_arm64.zip",
                    "extract_dir": "lugotui_v$version_windows_arm64",
                },
            },
            "hash": {
                "url": "$baseurl/SHA256SUMS.txt",
            },
        },
    }
    return json.dumps(manifest, indent=2) + "\n"


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--version", required=True)
    parser.add_argument("--checksums", type=Path, required=True)
    parser.add_argument("--verify", action="store_true")
    args = parser.parse_args()

    tag, ver = parse_version(args.version)
    sums = parse_checksums(args.checksums, tag)

    outputs = {
        ROOT / "packaging/homebrew/Formula/lugotui.rb": render_homebrew(tag, ver, sums),
        ROOT / "packaging/aur/lugotui-bin/PKGBUILD": render_pkgbuild(tag, ver, sums),
        ROOT / "packaging/aur/lugotui-bin/.SRCINFO": render_srcinfo(tag, ver, sums),
        ROOT / "packaging/scoop/lugotui.json": render_scoop(tag, ver, sums),
    }

    if args.verify:
        for path, expected in outputs.items():
            actual = path.read_text(encoding="utf-8") if path.exists() else ""
            if actual != expected:
                raise SystemExit(f"Packaging manifest out of date: {path}")
        print(f"Verified packaging manifests for {tag}")
        return

    for path, content in outputs.items():
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")
    print(f"Updated packaging manifests for {tag}")


if __name__ == "__main__":
    main()
