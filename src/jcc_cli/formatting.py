"""终端表格、数字与 HTML 文本处理。"""

from __future__ import annotations

import html as html_lib
import re
import unicodedata
from html.parser import HTMLParser
from typing import Any, Iterable, Sequence


def display_width(text: str) -> int:
    width = 0
    for ch in str(text):
        width += 2 if unicodedata.east_asian_width(ch) in ("W", "F") else 1
    return width


def pad(text: Any, width: int) -> str:
    s = str(text)
    fill = max(0, width - display_width(s))
    return s + " " * fill


def render_table(headers: Sequence[str], rows: Iterable[Sequence[Any]]) -> str:
    str_rows = [[("" if c is None else str(c)) for c in row] for row in rows]
    widths = [display_width(h) for h in headers]
    for row in str_rows:
        for i, cell in enumerate(row[: len(widths)]):
            widths[i] = max(widths[i], display_width(cell))
    lines = ["  ".join(pad(h, widths[i]) for i, h in enumerate(headers)).rstrip()]
    lines.append("  ".join("-" * w for w in widths))
    for row in str_rows:
        cells = list(row) + [""] * (len(widths) - len(row))
        lines.append("  ".join(pad(cells[i], widths[i]) for i in range(len(widths))).rstrip())
    return "\n".join(lines)


def fnum(value: Any, digits: int = 2) -> str:
    if value is None or value == "":
        return "-"
    try:
        return f"{float(value):.{digits}f}"
    except (TypeError, ValueError):
        return str(value)


def fpct(value: Any, digits: int = 1) -> str:
    if value is None or value == "":
        return "-"
    try:
        return f"{float(value):.{digits}f}%"
    except (TypeError, ValueError):
        return str(value)


def short_text(text: Any, limit: int = 80) -> str:
    s = re.sub(r"\s+", " ", "" if text is None else str(text)).strip()
    return s if len(s) <= limit else s[: limit - 1] + "…"


_SKIP_TAGS = {"script", "style", "nav", "header", "footer", "aside", "noscript", "svg"}
_BLOCK_TAGS = {
    "p", "div", "br", "li", "ul", "ol", "tr", "td", "th", "section",
    "article", "h1", "h2", "h3", "h4", "h5", "h6", "table", "blockquote", "pre",
}


class _TextExtractor(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.parts: list[str] = []
        self.skip_depth = 0

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        if tag in _SKIP_TAGS:
            self.skip_depth += 1
        elif self.skip_depth == 0 and tag in _BLOCK_TAGS:
            self.parts.append("\n")

    def handle_endtag(self, tag: str) -> None:
        if tag in _SKIP_TAGS and self.skip_depth:
            self.skip_depth -= 1
        elif self.skip_depth == 0 and tag in _BLOCK_TAGS:
            self.parts.append("\n")

    def handle_data(self, data: str) -> None:
        if self.skip_depth == 0:
            self.parts.append(data)


def html_to_text(raw: str) -> str:
    parser = _TextExtractor()
    try:
        parser.feed(raw or "")
        parser.close()
    except Exception:  # noqa: BLE001 - 解析失败时退回正则去标签
        return short_text(re.sub(r"<[^>]+>", " ", html_lib.unescape(raw or "")), 100000)
    text = "".join(parser.parts)
    text = html_lib.unescape(text)
    lines = [re.sub(r"[ \t\u3000]+", " ", line).strip() for line in text.splitlines()]
    return "\n".join(line for line in lines if line)
