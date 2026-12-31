"""腾讯金铲铲之战官方公开资料源。"""

from __future__ import annotations

import hashlib
import json
import re
import time
from typing import Any

from ..cache import Cache, cached
from ..config import (
    BASIC_CONFIG_URL,
    GTIMG_JS_BASE,
    JCC_SITE,
    NEWS_DETAIL_URL,
    NEWS_LIST_URL,
    VERSION_CONFIG_URL,
)
from ..errors import NotFoundError, UpstreamError
from ..formatting import html_to_text
from ..http import build_url, request, request_json

SEASON_FIELDS = {
    "champions": "herourl",
    "items": "equipurl",
    "augments": "hexurl",
    "traits": "traiturl",
}
DATA_FILE_KINDS = {
    "chess": "champions",
    "equip": "items",
    "hex": "augments",
    "trait": "traits",
}


def news_sign(timestamp: int) -> str:
    """官方公告正文签名：md5("JK_gw" + "JK_gw" + "283" + unix_ts)。"""
    raw = f"JK_gwJK_gw283{int(timestamp)}".encode("utf-8")
    return hashlib.md5(raw).hexdigest()


def parse_basic_config(text: str) -> dict[str, Any]:
    def _var(name: str) -> str:
        match = re.search(r"var\s+%s\s*=\s*['\"]([^'\"]+)" % re.escape(name), text)
        return match.group(1).strip() if match else ""

    lineup_urls = dict(re.findall(r"'([^']+)'\s*:\s*`([^`]*lineupJson[^`]*)`", text))
    return {
        "mode": _var("mode"),
        "season": _var("season"),
        "id": _var("id"),
        "channel": _var("channel"),
        "lineup_urls": lineup_urls,
    }


def _version_key(version: Any) -> tuple[int, ...]:
    parts = [int(p) for p in re.findall(r"\d+", str(version or ""))]
    return tuple(parts)


def _parse_detail(raw: Any) -> dict[str, Any]:
    if isinstance(raw, dict):
        return raw
    if not isinstance(raw, str) or not raw.strip():
        return {}
    try:
        parsed = json.loads(raw)
    except json.JSONDecodeError:
        return {}
    return parsed if isinstance(parsed, dict) else {}


class Official:
    def __init__(self, cache: Cache | None = None) -> None:
        self.cache = cache

    def _text(self, url: str, *, headers: dict[str, str] | None = None, key: str | None = None) -> str:
        cache_key = key or ("GET official " + url)

        def fetch() -> str:
            return request(url, headers=headers).text

        return cached(self.cache, cache_key, fetch)

    def basic_config(self) -> dict[str, Any]:
        text = self._text(BASIC_CONFIG_URL)
        return parse_basic_config(text)

    def version_config(self) -> list[dict[str, Any]]:
        text = self._text(VERSION_CONFIG_URL)
        try:
            data = json.loads(text)
        except json.JSONDecodeError as exc:
            raise UpstreamError(f"版本配置解析失败: {exc}") from exc
        return data if isinstance(data, list) else []

    def latest_version(self, mode: str | None = None) -> dict[str, Any]:
        cfg = self.basic_config()
        target_mode = str(mode or cfg.get("mode") or "")
        entries = [e for e in self.version_config() if str(e.get("mode")) == target_mode]
        if not entries:
            raise UpstreamError(f"版本配置里没有 mode={target_mode} 的条目")
        newest = [e for e in entries if str(e.get("is_newest_version")) == "1"]
        if newest:
            return newest[0]
        return max(entries, key=lambda e: _version_key(e.get("version")))

    def current_versions(self) -> list[dict[str, Any]]:
        """当前模式、当前赛季的版本列表，按生效日与版本号升序。"""
        cfg = self.basic_config()
        mode = str(cfg.get("mode") or "")
        season = str(cfg.get("season") or "")
        entries = [
            e
            for e in self.version_config()
            if str(e.get("mode")) == mode and (not season or str(e.get("season")) == season)
        ]
        entries.sort(
            key=lambda e: (
                str(e.get("version_start_time") or ""),
                _version_key(e.get("version")),
            )
        )
        return entries

    def version_entry(self, version: str) -> dict[str, Any]:
        entries = self.current_versions()
        for entry in entries:
            if str(entry.get("version")) == str(version):
                return entry
        available = ", ".join(str(e.get("version")) for e in entries) or "-"
        raise NotFoundError(f"未找到当前赛季版本: {version}（可选 {available}）")

    def version_data(self, entry: dict[str, Any], kind: str) -> dict[str, Any]:
        """按版本配置条目读取一个官方数据文件，返回 id -> 原始行。"""
        field_kind = DATA_FILE_KINDS.get(kind, kind)
        if field_kind not in SEASON_FIELDS:
            raise ValueError(f"unknown season data kind: {kind}")
        rel = entry.get(SEASON_FIELDS[field_kind])
        if not rel:
            raise UpstreamError(f"版本 {entry.get('version')} 缺少 {kind} 的地址")
        url = GTIMG_JS_BASE + str(rel)

        def fetch() -> dict[str, Any]:
            payload = request_json(url)
            return payload if isinstance(payload, dict) else {}

        payload = cached(self.cache, "GET official " + url, fetch) or {}
        raw = payload.get("data")
        rows: dict[str, Any] = {}
        if isinstance(raw, dict):
            rows = {str(k): v for k, v in raw.items()}
        elif isinstance(raw, list):
            for index, row in enumerate(raw):
                if isinstance(row, dict):
                    rows[str(row.get("id", index))] = row
        return {
            "kind": kind,
            "version": payload.get("version") or entry.get("version"),
            "season": payload.get("season") or entry.get("season"),
            "time": payload.get("time"),
            "url": url,
            "rows": rows,
        }

    def season_data(self, kind: str) -> dict[str, Any]:
        if kind not in SEASON_FIELDS:
            raise ValueError(f"unknown season data kind: {kind}")
        entry = self.latest_version()
        payload = self.version_data(entry, kind)
        items = list(payload["rows"].values())
        return {
            "kind": kind,
            "officialVersion": payload.get("version") or entry.get("version"),
            "season": payload.get("season") or entry.get("season"),
            "time": payload.get("time"),
            "url": payload["url"],
            "count": len(items),
            "items": items,
        }

    def lineups(self) -> dict[str, Any]:
        cfg = self.basic_config()
        key = f"Mode{cfg.get('mode')}_{cfg.get('season')}"
        template = (cfg.get("lineup_urls") or {}).get(key)
        if not template:
            raise UpstreamError(f"basicConfig 里找不到 {key} 的阵容地址")
        url = template.replace("${channel}", str(cfg.get("channel") or ""))

        def fetch() -> dict[str, Any]:
            payload = request_json(url)
            return payload if isinstance(payload, dict) else {}

        payload = cached(self.cache, "GET official " + url, fetch) or {}
        items: list[dict[str, Any]] = []
        for raw in payload.get("lineup_list") or []:
            detail = _parse_detail(raw.get("detail"))
            items.append(
                {
                    "id": str(raw.get("id")),
                    "name": detail.get("line_name") or raw.get("line_name") or "",
                    "author": raw.get("author"),
                    "rel_time": raw.get("rel_time"),
                    "like": raw.get("like"),
                    "mode_type": raw.get("mode_type"),
                    "channel": raw.get("channel"),
                    "shareCode": detail.get("shareCode") or "",
                    "detail": detail,
                }
            )
        return {
            "time": payload.get("time"),
            "url": url,
            "count": len(items),
            "items": items,
        }

    def news(self, start: int = 0, limit: int = 10) -> dict[str, Any]:
        params = {
            "serviceId": 283,
            "source": "JK_gw",
            "tagids": 116054,
            "typeids": "1,2",
            "logic": "and",
            "start": start,
            "limit": limit,
        }
        url = build_url(NEWS_LIST_URL, params)

        def fetch() -> dict[str, Any]:
            payload = request_json(url, headers={"Referer": JCC_SITE + "/"})
            return payload if isinstance(payload, dict) else {}

        payload = cached(self.cache, "GET official news " + url, fetch) or {}
        data = payload.get("data") or {}
        items = []
        for it in data.get("items") or []:
            items.append(
                {
                    "id": str(it.get("iDocID")),
                    "title": it.get("sTitle") or "",
                    "author": it.get("sAuthor") or "",
                    "created": it.get("sCreated") or "",
                    "publishTime": it.get("sIdxTime") or "",
                }
            )
        return {
            "total": data.get("total"),
            "start": start,
            "limit": limit,
            "items": items,
        }

    def news_detail(self, doc_id: str) -> dict[str, Any]:
        key = f"official:news_detail:{doc_id}"

        def fetch() -> dict[str, Any]:
            ts = int(time.time())
            params = {
                "sign": news_sign(ts),
                "ibiz": 283,
                "source": "JK_gw",
                "subBiz": 0,
                "t": ts,
                "id": doc_id,
                "detailFlag": 1,
            }
            url = build_url(NEWS_DETAIL_URL, params)
            payload = request_json(url, headers={"Referer": JCC_SITE + "/", "Origin": JCC_SITE})
            arr = payload.get("data") if isinstance(payload, dict) else None
            if not arr:
                raise NotFoundError(f"公告不存在: {doc_id}")
            it = arr[0] if isinstance(arr, list) else arr
            content = it.get("sContent") or ""
            return {
                "id": str(doc_id),
                "title": it.get("sTitle") or "",
                "author": it.get("sAuthor") or "",
                "created": it.get("sCreated") or "",
                "publishTime": it.get("sIdxTime") or "",
                "html": content,
                "text": html_to_text(content),
            }

        return cached(self.cache, key, fetch)
