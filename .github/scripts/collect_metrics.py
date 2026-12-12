#!/usr/bin/env python3
import argparse
import datetime as dt
import json
import os
import subprocess
import urllib.error
import urllib.request
import xml.etree.ElementTree as ET
from pathlib import Path

REPO = "VintlGvard/LugoTUI"
SITE_SITEMAP = "https://vintlgvard.github.io/LugoTUI/sitemap.xml"
PKG_GO_DEV = "https://pkg.go.dev/github.com/VintlGvard/LugoTUI"
SKILLS_SH = "https://www.skills.sh/vintlgvard/lugotui/lugotui"


def api_get(endpoint: str, token: str | None) -> tuple[int, object]:
    url = f"https://api.github.com/{endpoint.lstrip('/')}"
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "lugotui-metrics/1.0",
    }
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(url, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as exc:
        return exc.code, {"error": exc.reason}


def check_url(url: str) -> tuple[int, str]:
    req = urllib.request.Request(url, headers={"User-Agent": "lugotui-metrics/1.0"})
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            return resp.status, resp.read().decode("utf-8", errors="replace")
    except urllib.error.HTTPError as exc:
        return exc.code, ""
    except urllib.error.URLError:
        return 0, ""


def resolve_token() -> str | None:
    token = os.environ.get("GH_METRICS_TOKEN") or os.environ.get("GITHUB_TOKEN")
    if token:
        return token
    try:
        return subprocess.check_output(["gh", "auth", "token"], text=True, timeout=5).strip() or None
    except Exception:
        return None


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--json-out", type=Path)
    parser.add_argument("--md-out", type=Path)
    args = parser.parse_args()

    token = resolve_token()
    _, repo_data = api_get(f"repos/{REPO}", token)
    _, releases_data = api_get(f"repos/{REPO}/releases?per_page=100", token)

    release_summary = []
    total_downloads = 0
    if isinstance(releases_data, list):
        for rel in releases_data:
            assets = rel.get("assets", [])
            dl = sum(int(a.get("download_count", 0)) for a in assets)
            total_downloads += dl
            release_summary.append({
                "tag": rel.get("tag_name"),
                "published_at": rel.get("published_at"),
                "downloads": dl,
            })

    views_status, views_data = api_get(f"repos/{REPO}/traffic/views", token)
    clones_status, clones_data = api_get(f"repos/{REPO}/traffic/clones", token)
    ref_status, ref_data = api_get(f"repos/{REPO}/traffic/popular/referrers", token)

    sitemap_status, sitemap_body = check_url(SITE_SITEMAP)
    sitemap_urls = 0
    if sitemap_status == 200 and sitemap_body:
        root = ET.fromstring(sitemap_body)
        sitemap_urls = len(root.findall("{http://www.sitemaps.org/schemas/sitemap/0.9}url"))

    pkg_status, _ = check_url(PKG_GO_DEV)
    skills_status, skills_body = check_url(SKILLS_SH)
    skills_indexed = skills_status == 200 and "lugotui" in skills_body.lower() and "NEXT_HTTP_ERROR_FALLBACK" not in skills_body

    metrics = {
        "collected_at": dt.datetime.now(dt.timezone.utc).isoformat(),
        "repository": REPO,
        "stars": repo_data.get("stargazers_count") if isinstance(repo_data, dict) else None,
        "forks": repo_data.get("forks_count") if isinstance(repo_data, dict) else None,
        "watchers": repo_data.get("subscribers_count") if isinstance(repo_data, dict) else None,
        "open_issues": repo_data.get("open_issues_count") if isinstance(repo_data, dict) else None,
        "release_downloads_total": total_downloads,
        "latest_release": release_summary[0] if release_summary else None,
        "traffic": {
            "views_14d": views_data if views_status == 200 else {"unavailable_status": views_status},
            "clones_14d": clones_data if clones_status == 200 else {"unavailable_status": clones_status},
            "referrers_14d": ref_data if ref_status == 200 else {"unavailable_status": ref_status},
        },
        "discoverability": {
            "site_sitemap_status": sitemap_status,
            "site_sitemap_urls": sitemap_urls,
            "pkg_go_dev_status": pkg_status,
            "skills_sh_indexed": skills_indexed,
        },
    }

    md_lines = [
        f"# LugoTUI Metrics Snapshot ({metrics['collected_at']})",
        "",
        "| Metric | Value |",
        "| --- | ---: |",
        f"| Stars | {metrics['stars']} |",
        f"| Forks | {metrics['forks']} |",
        f"| Watchers | {metrics['watchers']} |",
        f"| Total Release Downloads (all tags) | {total_downloads} |",
        f"| Latest Release (`{release_summary[0]['tag'] if release_summary else 'n/a'}`) Downloads | {release_summary[0]['downloads'] if release_summary else 0} |",
        f"| Views (14d count / uniques) | {views_data.get('count', 'n/a')} / {views_data.get('uniques', 'n/a')} |" if views_status == 200 and isinstance(views_data, dict) else f"| Views (14d) | unavailable (HTTP {views_status}) |",
        f"| Clones (14d count / uniques) | {clones_data.get('count', 'n/a')} / {clones_data.get('uniques', 'n/a')} |" if clones_status == 200 and isinstance(clones_data, dict) else f"| Clones (14d) | unavailable (HTTP {clones_status}) |",
        f"| Sitemap URLs (`{SITE_SITEMAP}`) | {sitemap_urls} (HTTP {sitemap_status}) |",
        f"| `pkg.go.dev` Status | HTTP {pkg_status} |",
        f"| `skills.sh` Indexed | {skills_indexed} (HTTP {skills_status}) |",
    ]
    md = "\n".join(md_lines) + "\n"

    if args.json_out:
        args.json_out.parent.mkdir(parents=True, exist_ok=True)
        args.json_out.write_text(json.dumps(metrics, indent=2) + "\n", encoding="utf-8")
    if args.md_out:
        args.md_out.parent.mkdir(parents=True, exist_ok=True)
        args.md_out.write_text(md, encoding="utf-8")

    print(md)


if __name__ == "__main__":
    main()
