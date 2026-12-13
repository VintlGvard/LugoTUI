#!/usr/bin/env python3
import json
import pathlib
import re
import sys
import xml.etree.ElementTree as ET
from html.parser import HTMLParser
from urllib.parse import unquote, urljoin, urlsplit

ROOT = pathlib.Path(__file__).resolve().parents[2]
DIST = ROOT / "site/.vitepress/dist"
BASE = "https://vintlgvard.github.io/LugoTUI/"

REQUIRED_FILES = [
    "index.html",
    "quickstart.html",
    "pure-go.html",
    "ai-agents.html",
    "api-reference.html",
    "changelog.html",
    "contributing.html",
    "docs/install.html",
    "docs/lua-apps.html",
    "docs/hybrid-slots.html",
    "docs/go-lua-parity.html",
    "docs/widget-gallery.html",
    "docs/widgets.html",
    "docs/benchmarks.html",
    "docs/architecture.html",
    "docs/comparison.html",
    "docs/dev-tools.html",
    "docs/socket-protocol.html",
    "docs/sandbox.html",
    "docs/terminal.html",
    "docs/migrate-0.5.0.html",
    "docs/component-schema.html",
    "examples/README.html",
    "examples/reference/README.html",
    "examples/ai_chat/README.html",
    "examples/worker/README.html",
    "skills/lugotui/SKILL.html",
    "sitemap.xml",
    "robots.txt",
    "llms.txt",
    "social-preview.png",
    "favicon.svg",
]


class PageParser(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.links: list[str] = []
        self.imgs: list[str] = []
        self.jsonld: list[str] = []
        self.canon: str | None = None
        self.meta_desc: str | None = None
        self.og_title: str | None = None
        self.og_desc: str | None = None
        self._in_jsonld = False
        self.ids: set[str] = set()
        self.h1 = 0
        self.og_url = None
        self.og_image = None

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        d = dict(attrs)
        if element_id := d.get("id"):
            self.ids.add(element_id)
        if tag == "h1":
            self.h1 += 1
        if tag == "meta" and d.get("property") == "og:url":
            self.og_url = d.get("content")
        if tag == "meta" and d.get("property") == "og:image":
            self.og_image = d.get("content")
        if tag == "a" and d.get("href"):
            self.links.append(d["href"])  # type: ignore[arg-type]
        elif tag == "img" and d.get("src"):
            self.imgs.append(d["src"])  # type: ignore[arg-type]
        elif tag == "link" and d.get("rel") == "canonical":
            self.canon = d.get("href")
        elif tag == "meta" and d.get("name") == "description":
            self.meta_desc = d.get("content")
        elif tag == "meta" and d.get("property") == "og:title":
            self.og_title = d.get("content")
        elif tag == "meta" and d.get("property") == "og:description":
            self.og_desc = d.get("content")
        elif tag == "script" and d.get("type") == "application/ld+json":
            self._in_jsonld = True

    def handle_endtag(self, tag: str) -> None:
        if tag == "script":
            self._in_jsonld = False

    def handle_data(self, data: str) -> None:
        if self._in_jsonld:
            self.jsonld.append(data)


def main() -> None:
    if not DIST.is_dir():
        raise SystemExit(f"Missing build directory: {DIST}")

    missing = [f for f in REQUIRED_FILES if not (DIST / f).is_file()]
    if missing:
        raise SystemExit(f"Missing required build files: {missing}")

    titles: dict[str, list[str]] = {}
    descs: dict[str, list[str]] = {}
    meta_descs: dict[str, list[str]] = {}
    issues: list[tuple[str, str]] = []
    pages = {}
    links = []

    catalog = "go run github.com/VintlGvard/LugoTUI/cmd/lugotui@"
    command = next(line for line in (ROOT / "site/quickstart.md").read_text().splitlines()
                   if line.startswith(catalog) and " --app" not in line)
    for name in ("README.md", "README.ru.md", "README.zh-CN.md"):
        readme = (ROOT / name).read_text(encoding="utf-8")
        if command not in readme.splitlines():
            issues.append((name, "catalog command differs from Quickstart"))
        links.extend((name, url) for url in re.findall(r"\]\((https://[^)]+)\)", readme) if url.startswith(BASE))

    html_files = sorted(DIST.rglob("*.html"))
    for hf in html_files:
        if hf.name in ("404.html", "coverage.html"):
            continue
        rel = hf.relative_to(DIST).as_posix()
        parser = PageParser()
        parser.feed(hf.read_text(encoding="utf-8"))

        url = BASE if rel == "index.html" else BASE + rel
        pages[url] = parser.ids
        if parser.canon != url or parser.og_url != url:
            issues.append((rel, "canonical or og:url mismatch"))
        if parser.og_image != BASE + "social-preview.png":
            issues.append((rel, "unexpected og:image"))
        if parser.h1 != 1:
            issues.append((rel, f"expected one h1, got {parser.h1}"))
        if not parser.meta_desc:
            issues.append((rel, "missing meta description"))
        if not parser.og_title or not parser.og_desc:
            issues.append((rel, "missing og:title or og:description"))
        if parser.og_title:
            titles.setdefault(parser.og_title, []).append(rel)
        if parser.og_desc:
            descs.setdefault(parser.og_desc, []).append(rel)
        if parser.meta_desc:
            meta_descs.setdefault(parser.meta_desc, []).append(rel)

        if rel == "quickstart.html" and "QuickViewFunc" not in hf.read_text(encoding="utf-8"):
            issues.append((rel, "missing QuickViewFunc include content"))
        if rel == "pure-go.html" and "WithState" not in hf.read_text(encoding="utf-8"):
            issues.append((rel, "missing Pure Go include content"))

        if rel == "index.html":
            if len(parser.jsonld) != 1:
                issues.append((rel, "missing SoftwareApplication JSON-LD"))
            else:
                ld = json.loads(parser.jsonld[0])
                if ld.get("@type") != "SoftwareApplication":
                    issues.append((rel, f"unexpected JSON-LD @type: {ld.get('@type')}"))

        links.extend((rel, urljoin(url, attr)) for attr in parser.links + parser.imgs)

    sitemap = ET.parse(DIST / "sitemap.xml")
    locations = sitemap.findall(".//{http://www.sitemaps.org/schemas/sitemap/0.9}loc")
    if len(locations) != len(pages) or {loc.text for loc in locations} != set(pages):
        issues.append(("sitemap.xml", "expected every canonical page exactly once"))
    if f"Sitemap: {BASE}sitemap.xml" not in (DIST / "robots.txt").read_text():
        issues.append(("robots.txt", "incorrect sitemap URL"))
    llms = (DIST / "llms.txt").read_text()
    links.extend(("llms.txt", urljoin(BASE, attr)) for attr in re.findall(r"\]\(([^)]+)\)", llms))
    for rel, link in links:
        parts = urlsplit(link)
        if parts.netloc != urlsplit(BASE).netloc:
            continue
        url = parts._replace(query="", fragment="").geturl()
        if not url.startswith(BASE):
            issues.append((rel, f"outside Pages base: {url}"))
        elif url in pages:
            if parts.fragment and unquote(parts.fragment) not in pages[url]:
                issues.append((rel, f"unknown anchor: {link}"))
        elif not (DIST / unquote(url.removeprefix(BASE))).is_file():
            issues.append((rel, f"broken reference: {link}"))

    dup_titles = {k: v for k, v in titles.items() if len(v) > 1}
    dup_descs = {k: v for k, v in descs.items() if len(v) > 1}
    dup_meta_descs = {k: v for k, v in meta_descs.items() if len(v) > 1}
    if dup_titles or dup_descs or dup_meta_descs or issues:
        if dup_titles:
            print("Duplicate titles:", dup_titles, file=sys.stderr)
        if dup_descs:
            print("Duplicate og:descriptions:", dup_descs, file=sys.stderr)
        if dup_meta_descs:
            print("Duplicate meta descriptions:", dup_meta_descs, file=sys.stderr)
        if issues:
            print("Issues:", issues, file=sys.stderr)
        raise SystemExit(1)

    print(f"Site check passed: {len(html_files)} HTML pages, 0 broken links, unique SEO metadata")


if __name__ == "__main__":
    main()
