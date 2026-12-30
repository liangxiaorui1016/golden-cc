"""maomitft.com 的公开静态资料页（仅 /jcc/ 路径，遵守 robots）。"""

from __future__ import annotations

import html as html_lib
import re
from typing import Any

from ..cache import Cache, cached
from ..config import MAOMI_SITE
from ..errors import JccError, NotFoundError
from ..formatting import html_to_text
from ..http import request

BROWSER_HEADERS = {
    "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
    "Referer": MAOMI_SITE + "/jcc/",
}


def _strip_tags(fragment: str) -> str:
    return html_lib.unescape(re.sub(r"<[^>]+>", "", fragment or "")).strip()


def _to_float(fragment: str) -> float | None:
    text = _strip_tags(fragment).replace("%", "").strip()
    try:
        return float(text)
    except ValueError:
        return None


def parse_comp_index(html_text: str) -> list[dict[str, Any]]:
    """解析 /jcc/comp/index.html 的阵容表格。"""
    table = re.search(r"<table[^>]*>(.*?)</table>", html_text, re.S | re.I)
    if not table:
        return []
    rows: list[dict[str, Any]] = []
    for tr in re.findall(r"<tr[^>]*>(.*?)</tr>", table.group(1), re.S | re.I):
        cells = re.findall(r"<t[dh][^>]*>(.*?)</t[dh]>", tr, re.S | re.I)
        if len(cells) < 7:
            continue
        tier = _strip_tags(cells[0])
        if tier in ("梯队", "Tier"):
            continue
        name = _strip_tags(cells[1])
        link = re.search(r'href="([^"]+)"', cells[1])
        slug = ""
        if link:
            m = re.search(r"/jcc/comp/([^/\"'#?]+)", link.group(1))
            if m:
                slug = m.group(1)
                if slug.endswith(".html"):
                    slug = slug[:-5]
        rows.append(
            {
                "tier": tier,
                "name": name,
                "slug": slug,
                "avgPlacement": _to_float(cells[2]),
                "top4Rate": _to_float(cells[3]),
                "topRate": _to_float(cells[4]),
                "pickRate": _to_float(cells[5]),
                "core": _strip_tags(cells[6]),
            }
        )
    return rows


def parse_updates_index(html_text: str) -> list[dict[str, str]]:
    items: list[dict[str, str]] = []
    seen: set[str] = set()
    for m in re.finditer(
        r'<a[^>]+href="(https://maomitft\.com/jcc/updates/([a-z0-9-]+)\.html)"[^>]*>(.*?)</a>',
        html_text,
        re.S | re.I,
    ):
        url, slug, title = m.group(1), m.group(2), _strip_tags(m.group(3))
        if slug == "index" or slug in seen:
            continue
        seen.add(slug)
        items.append({"slug": slug, "url": url, "title": title})
    return items


class Maomi:
    def __init__(self, cache: Cache | None = None) -> None:
        self.cache = cache

    def _page(self, path: str) -> str:
        if not path.startswith("/jcc/"):
            raise JccError("maomi 只允许访问 /jcc/ 静态页")
        url = MAOMI_SITE + path

        def fetch() -> str:
            return request(url, headers=BROWSER_HEADERS).text

        return cached(self.cache, "GET maomi " + url, fetch)

    def comps(self) -> list[dict[str, Any]]:
        return parse_comp_index(self._page("/jcc/comp/index.html"))

    def updates(self) -> list[dict[str, str]]:
        return parse_updates_index(self._page("/jcc/updates/index.html"))

    def update(self, slug: str) -> dict[str, Any]:
        if not re.fullmatch(r"[a-z0-9-]+", slug):
            raise NotFoundError(f"非法的公告 slug: {slug}")
        html_text = self._page(f"/jcc/updates/{slug}.html")
        title_match = re.search(r"<title>(.*?)</title>", html_text, re.S | re.I)
        title = _strip_tags(title_match.group(1)) if title_match else slug
        return {
            "slug": slug,
            "url": f"{MAOMI_SITE}/jcc/updates/{slug}.html",
            "title": title,
            "text": html_to_text(html_text),
        }
