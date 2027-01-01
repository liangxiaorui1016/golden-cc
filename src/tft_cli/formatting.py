from __future__ import annotations

import re
import unicodedata
from typing import Any, Iterable, Sequence


def display_width(text: str) -> int:
    width = 0
    for ch in str(text):
        width += 2 if unicodedata.east_asian_width(ch) in ("W", "F") else 1
    return width


def pad(text: Any, width: int) -> str:
    s = str(text)
    return s + " " * max(0, width - display_width(s))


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
        return f"{float(value) * 100:.{digits}f}%"
    except (TypeError, ValueError):
        return str(value)


def short_text(text: Any, limit: int = 80) -> str:
    s = re.sub(r"\s+", " ", "" if text is None else str(text)).strip()
    return s if len(s) <= limit else s[: limit - 1] + "…"


def strip_tags(text: Any) -> str:
    return re.sub(r"<[^>]+>", " ", "" if text is None else str(text))
