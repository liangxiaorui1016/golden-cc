"""dataj.cc（金铲铲大数据）数据源。"""

from __future__ import annotations

import json
import re
from typing import Any

from ..cache import Cache, cached
from ..config import DATAJ_API, DATAJ_SITE
from ..errors import UpstreamError
from ..http import build_url, request, request_json

STATS_KINDS = ("hero", "equip", "hex", "trait")
PIECES = ("heroes", "hexes", "equips", "battle-builds")


def extract_initial_rows(html_text: str) -> list[dict[str, Any]]:
    """从 dataj SSR 页面（Next.js RSC payload）里取出 initialRows。"""
    chunks: list[str] = []
    for match in re.finditer(r"self\.__next_f\.push\((\[.*?\])\)</script>", html_text, re.S):
        try:
            arr = json.loads(match.group(1))
        except (json.JSONDecodeError, ValueError):
            continue
        if len(arr) >= 2 and isinstance(arr[1], str):
            chunks.append(arr[1])
    joined = "".join(chunks)
    marker = '"initialRows"'
    idx = joined.find(marker)
    if idx < 0:
        raise UpstreamError("dataj 页面响应里没有 initialRows，页面结构可能已变")
    pos = joined.find(":", idx) + 1
    while pos < len(joined) and joined[pos] in " \t\r\n":
        pos += 1
    try:
        rows, _ = json.JSONDecoder().raw_decode(joined, pos)
    except json.JSONDecodeError as exc:
        raise UpstreamError(f"dataj initialRows 解析失败: {exc}") from exc
    if not isinstance(rows, list):
        raise UpstreamError("dataj initialRows 不是数组")
    return rows


class DataJ:
    def __init__(self, cache: Cache | None = None) -> None:
        self.cache = cache

    def _get(self, path: str, params: dict[str, Any] | None = None, ttl: int | None = None) -> Any:
        url = build_url(DATAJ_API + path, params or {})

        def fetch() -> Any:
            payload = request_json(url, headers={"Accept": "application/json"})
            if not isinstance(payload, dict):
                raise UpstreamError(f"dataj 返回非对象: {url}")
            if payload.get("code") != 200:
                raise UpstreamError(
                    f"dataj 业务错误 code={payload.get('code')}: {payload.get('message')} ({url})"
                )
            return payload.get("data")

        return cached(self.cache, "GET " + url, fetch, ttl)

    def _post(self, path: str, payload: dict[str, Any], ttl: int | None = None) -> Any:
        url = DATAJ_API + path
        key = "POST " + url + " " + json.dumps(payload, ensure_ascii=False, sort_keys=True)

        def fetch() -> Any:
            data = request_json(url, method="POST", json_body=payload, headers={"Accept": "application/json"})
            if not isinstance(data, dict) or data.get("code") != 200:
                message = data.get("message") if isinstance(data, dict) else data
                raise UpstreamError(f"dataj 业务错误: {message} ({url})")
            return data.get("data")

        return cached(self.cache, key, fetch, ttl)

    # ---- 版本 / 目录 ----
    def versions(self, set_id: int) -> list[dict[str, Any]]:
        return self._get("/gamedata/gameVersion", {"setId": set_id}) or []

    def resolve_version(self, set_id: int, version: str | None = None) -> str:
        if version:
            return version
        versions = self.versions(set_id)
        if not versions:
            raise UpstreamError(f"dataj 没有 setId={set_id} 的版本信息")
        newest = max(versions, key=lambda v: str(v.get("startTime") or ""))
        return str(newest.get("gameVersion"))

    def gamedata(self, set_id: int) -> dict[str, Any]:
        return self._get("/gamedata", {"setId": set_id}) or {}

    def recommended(self, set_id: int) -> list[dict[str, Any]]:
        return self._get("/comp/recommended", {"setId": set_id}) or []

    # ---- 阵容 ----
    def comp_rank(self, set_id: int, version: str) -> list[dict[str, Any]]:
        return self._get("/comp/rank", {"setId": set_id, "gameVersion": version}) or []

    def comp(self, comp_id: str, set_id: int, version: str) -> dict[str, Any]:
        return self._get(f"/comp/{comp_id}", {"setId": set_id, "gameVersion": version}) or {}

    def comp_piece(self, comp_id: str, piece: str, set_id: int, version: str) -> Any:
        if piece not in PIECES:
            raise ValueError(f"unknown piece: {piece}")
        return self._get(f"/comp/{comp_id}/{piece}", {"setId": set_id, "gameVersion": version})

    def comp_trend(self, comp_id: str) -> dict[str, Any]:
        return self._get(f"/comp/{comp_id}/trend") or {}

    # ---- 统计页（SSR） ----
    def stats(self, kind: str, set_id: int, version: str) -> list[dict[str, Any]]:
        if kind not in STATS_KINDS:
            raise ValueError(f"unknown stats kind: {kind}")
        url = build_url(f"{DATAJ_SITE}/{kind}", {"setId": set_id, "gameVersion": version})

        def fetch() -> list[dict[str, Any]]:
            resp = request(url, headers={"Accept": "text/html"})
            return extract_initial_rows(resp.text)

        return cached(self.cache, "GET " + url, fetch) or []

    # ---- 检索器 ----
    def explorer(self, set_id: int, version: str, filter_obj: dict[str, Any] | None) -> dict[str, Any]:
        payload = {"setId": set_id, "version": version, "filter": filter_obj}
        return self._post("/explorer/query", payload) or {}
