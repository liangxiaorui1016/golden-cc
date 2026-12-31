"""服务层：CLI 与 MCP 共用的业务函数（全部返回可 JSON 化的 dict）。"""

from __future__ import annotations

from typing import Any, Iterable

from .cache import Cache
from .config import GTIMG_JS_BASE, default_set_id
from .errors import JccError, NotFoundError, UpstreamError
from .sources.dataj import STATS_KINDS, DataJ
from .sources.maomi import Maomi
from .sources.official import SEASON_FIELDS, Official

EXPLORER_KINDS: dict[str, dict[str, str]] = {
    "hero": {"idField": "heroId", "label": "英雄", "type": "hero"},
    "equip": {"idField": "equipId", "label": "装备", "type": "equip"},
    "trait": {"idField": "traitTierId", "label": "羁绊", "type": "trait"},
    "hex": {"idField": "hexId", "label": "海克斯", "type": "hex"},
}


def _as_list(value: Any) -> list[str]:
    if value is None or value == "":
        return []
    if isinstance(value, (list, tuple, set)):
        return [str(v) for v in value if v not in (None, "")]
    return [str(value)]


def _dataj_context(cache: Cache | None, set_id: int | None, version: str | None) -> tuple[DataJ, int, str]:
    dj = DataJ(cache)
    sid = int(set_id) if set_id is not None else default_set_id()
    ver = dj.resolve_version(sid, version)
    return dj, sid, ver


def status(cache: Cache | None = None) -> dict[str, Any]:
    sources: list[dict[str, Any]] = []
    try:
        dj = DataJ(cache)
        sid = default_set_id()
        versions = dj.versions(sid)
        newest = max(versions, key=lambda v: str(v.get("startTime") or "")) if versions else {}
        sources.append(
            {
                "source": "dataj",
                "ok": True,
                "setId": sid,
                "gameVersion": newest.get("gameVersion"),
                "battleCount": newest.get("battleCount"),
                "detail": f"{len(versions)} 个版本",
            }
        )
    except Exception as exc:  # noqa: BLE001 - 状态汇总，不让单源失败中断
        sources.append({"source": "dataj", "ok": False, "error": str(exc)})
    try:
        off = Official(cache)
        cfg = off.basic_config()
        latest = off.latest_version()
        sources.append(
            {
                "source": "official",
                "ok": True,
                "mode": cfg.get("mode"),
                "season": cfg.get("season"),
                "officialVersion": latest.get("version"),
                "seasonName": latest.get("name"),
                "detail": f"channel={cfg.get('channel')}",
            }
        )
    except Exception as exc:  # noqa: BLE001
        sources.append({"source": "official", "ok": False, "error": str(exc)})
    try:
        comps = Maomi(cache).comps()
        sources.append(
            {
                "source": "maomi",
                "ok": True,
                "detail": f"静态阵容页 {len(comps)} 套",
            }
        )
    except Exception as exc:  # noqa: BLE001
        sources.append({"source": "maomi", "ok": False, "error": str(exc)})
    return {"sources": sources}


def infos() -> dict[str, Any]:
    from . import __version__

    return {
        "name": "jcc-cli",
        "version": __version__,
        "defaultSet": default_set_id(),
        "sources": ["dataj.cc", "腾讯官方公开源", "maomitft.com/jcc 静态页"],
        "commands": ["jcc", "jcc-mcp"],
    }


def comps(
    cache: Cache | None,
    set_id: int | None = None,
    version: str | None = None,
    tier: str | None = None,
    limit: int | None = None,
) -> dict[str, Any]:
    dj, sid, ver = _dataj_context(cache, set_id, version)
    rows = dj.comp_rank(sid, ver)
    total = len(rows)
    if tier:
        target = str(tier).upper()
        rows = [r for r in rows if str(r.get("tier") or "").upper() == target]
    count = len(rows)
    if limit is not None:
        rows = rows[: max(0, int(limit))]
    return {
        "source": "dataj",
        "setId": sid,
        "gameVersion": ver,
        "total": total,
        "count": len(rows),
        "matched": count,
        "comps": rows,
    }


def comp(
    cache: Cache | None,
    comp_id: str,
    set_id: int | None = None,
    version: str | None = None,
    full: bool = False,
) -> dict[str, Any]:
    dj, sid, ver = _dataj_context(cache, set_id, version)
    detail = dj.comp(str(comp_id), sid, ver)
    result: dict[str, Any] = {
        "source": "dataj",
        "setId": sid,
        "gameVersion": ver,
        "comp": detail,
    }
    if full:
        result["heroStats"] = _piece_list(
            dj.comp_piece(str(comp_id), "heroes", sid, ver), "heroes"
        )
        result["hexStats"] = _piece_list(
            dj.comp_piece(str(comp_id), "hexes", sid, ver), "hexes"
        )
        result["equipStats"] = _piece_list(
            dj.comp_piece(str(comp_id), "equips", sid, ver), "equips"
        )
        result["battleBuilds"] = _piece_list(
            dj.comp_piece(str(comp_id), "battle-builds", sid, ver), "builds"
        )
        result["trend"] = dj.comp_trend(str(comp_id)) or {}
    return result


def _piece_list(payload: Any, key: str) -> list[Any]:
    """把 dataj 各 piece 接口的返回统一成数组。"""
    if isinstance(payload, list):
        return payload
    if isinstance(payload, dict):
        value = payload.get(key)
        if isinstance(value, list):
            return value
        for candidate in ("heroes", "hexes", "equips", "builds", "list", "rows"):
            if isinstance(payload.get(candidate), list):
                return payload[candidate]
    return []


def stats(
    cache: Cache | None,
    kind: str,
    set_id: int | None = None,
    version: str | None = None,
    search: str | None = None,
    sort: str | None = None,
    limit: int | None = None,
) -> dict[str, Any]:
    if kind not in STATS_KINDS:
        raise NotFoundError(f"未知统计类型: {kind}（可选 {', '.join(STATS_KINDS)}）")
    dj, sid, ver = _dataj_context(cache, set_id, version)
    rows = list(dj.stats(kind, sid, ver))
    total = len(rows)
    if search:
        query = str(search).casefold()
        rows = [r for r in rows if query in str(r.get("name") or "").casefold()]
    sort_key = sort or "avgPlacement"
    if sort_key == "name":
        rows.sort(key=lambda r: str(r.get("name") or ""))
    elif sort_key == "avgPlacement":
        rows.sort(key=lambda r: (r.get("avgPlacement") is None, r.get("avgPlacement") or 0))
    else:
        rows.sort(key=lambda r: (r.get(sort_key) is None, -(r.get(sort_key) or 0)))
    if limit is not None:
        rows = rows[: max(0, int(limit))]
    return {
        "source": "dataj",
        "kind": kind,
        "setId": sid,
        "gameVersion": ver,
        "total": total,
        "count": len(rows),
        "rows": rows,
    }


def _make_rule(rtype: str, target_id: str, target_name: str) -> dict[str, Any]:
    return {
        "type": rtype,
        "targetId": str(target_id),
        "targetName": target_name,
        "starCount": "",
        "equipCount": "",
        "hexRound": "",
        "equipCarry": "",
        "nameMatch": False,
        "enable": True,
        "exclude": False,
    }


def _resolve_target(dj: DataJ, kind: str, value: str, set_id: int, version: str) -> tuple[str, str]:
    text = str(value).strip()
    if text.isdigit():
        return text, ""
    info = EXPLORER_KINDS[kind]
    rows = dj.stats(kind, set_id, version)
    matches = [r for r in rows if str(r.get("name") or "") == text]
    if not matches:
        matches = [r for r in rows if text.casefold() in str(r.get("name") or "").casefold()]
    if not matches:
        raise NotFoundError(f"未找到{info['label']}: {value}")
    best = max(matches, key=lambda r: r.get("sampleCount") or 0)
    target_id = str(best.get(info["idField"]) or "")
    if not target_id:
        raise NotFoundError(f"{info['label']}缺少 ID 字段: {value}")
    return target_id, str(best.get("name") or text)


def explorer(
    cache: Cache | None,
    set_id: int | None = None,
    version: str | None = None,
    heroes: Iterable[str] | None = None,
    equips: Iterable[str] | None = None,
    traits: Iterable[str] | None = None,
    hexes: Iterable[str] | None = None,
) -> dict[str, Any]:
    dj, sid, ver = _dataj_context(cache, set_id, version)
    rules: list[dict[str, Any]] = []
    groups = (
        ("hero", heroes),
        ("equip", equips),
        ("trait", traits),
        ("hex", hexes),
    )
    for kind, values in groups:
        for value in _as_list(values):
            target_id, target_name = _resolve_target(dj, kind, value, sid, ver)
            rules.append(_make_rule(kind, target_id, target_name))
    filter_obj: dict[str, Any] | None = (
        {"combinator": "and", "rules": rules} if rules else None
    )
    data = dj.explorer(sid, ver, filter_obj)
    result: dict[str, Any] = {
        "source": "dataj",
        "setId": sid,
        "gameVersion": ver,
        "filter": filter_obj,
        "overview": data.get("overview") or {},
    }
    for key in ("comps", "heroes", "traits", "equips", "hexes", "heroEquips", "hero2Equips", "hero3Equips"):
        result[key] = data.get(key) or []
    return result


# ---------------- 官方公开源 ----------------

def official_season(cache: Cache | None = None) -> dict[str, Any]:
    off = Official(cache)
    cfg = off.basic_config()
    latest = off.latest_version()
    key = f"Mode{cfg.get('mode')}_{cfg.get('season')}"
    lineup_url = (cfg.get("lineup_urls") or {}).get(key, "").replace(
        "${channel}", str(cfg.get("channel") or "")
    )
    urls = {
        kind: GTIMG_JS_BASE + str(latest.get(field))
        for kind, field in SEASON_FIELDS.items()
        if latest.get(field)
    }
    return {
        "source": "official",
        "mode": cfg.get("mode"),
        "season": cfg.get("season"),
        "id": cfg.get("id"),
        "channel": cfg.get("channel"),
        "officialVersion": latest.get("version"),
        "seasonName": latest.get("name"),
        "version_start_time": latest.get("version_start_time"),
        "lineupUrl": lineup_url,
        "urls": urls,
    }


def official_lineups(
    cache: Cache | None = None,
    search: str | None = None,
    share_code_only: bool = False,
    limit: int | None = None,
) -> dict[str, Any]:
    data = Official(cache).lineups()
    items = data["items"]
    total = len(items)
    if share_code_only:
        items = [i for i in items if i.get("shareCode")]
    if search:
        query = str(search).casefold()
        items = [i for i in items if query in str(i.get("name") or "").casefold()]
    matched = len(items)
    if limit is not None:
        items = items[: max(0, int(limit))]
    summaries = [
        {
            "id": i.get("id"),
            "name": i.get("name"),
            "author": i.get("author"),
            "rel_time": i.get("rel_time"),
            "like": i.get("like"),
            "mode_type": i.get("mode_type"),
            "channel": i.get("channel"),
            "shareCode": i.get("shareCode"),
        }
        for i in items
    ]
    return {
        "source": "official",
        "time": data["time"],
        "total": total,
        "matched": matched,
        "count": len(summaries),
        "items": summaries,
    }


def official_lineup(cache: Cache | None, lineup_id: str) -> dict[str, Any]:
    data = Official(cache).lineups()
    for item in data["items"]:
        if str(item.get("id")) == str(lineup_id):
            return {"source": "official", "time": data["time"], "lineup": item}
    raise NotFoundError(f"未找到官方阵容 id={lineup_id}")


def official_news(cache: Cache | None, start: int = 0, limit: int = 10) -> dict[str, Any]:
    data = Official(cache).news(start=int(start), limit=int(limit))
    data["source"] = "official"
    return data


def official_news_detail(cache: Cache | None, doc_id: str) -> dict[str, Any]:
    data = Official(cache).news_detail(str(doc_id))
    data["source"] = "official"
    return data


def official_data(
    cache: Cache | None,
    kind: str,
    search: str | None = None,
    limit: int | None = None,
) -> dict[str, Any]:
    if kind not in SEASON_FIELDS:
        raise NotFoundError(f"未知官方资料类型: {kind}（可选 {', '.join(SEASON_FIELDS)}）")
    data = Official(cache).season_data(kind)
    items = data["items"]
    total = len(items)
    if search:
        query = str(search).casefold()
        items = [i for i in items if query in str(i.get("name") or "").casefold()]
    matched = len(items)
    if limit is not None:
        items = items[: max(0, int(limit))]
    return {
        "source": "official",
        "kind": kind,
        "officialVersion": data.get("officialVersion"),
        "season": data.get("season"),
        "total": total,
        "matched": matched,
        "count": len(items),
        "items": items,
    }


def changes(
    cache: Cache | None,
    from_version: str | None = None,
    to_version: str | None = None,
    categories: Iterable[str] | None = None,
    keyword: str | None = None,
    only: str | None = None,
) -> dict[str, Any]:
    """两个官方版本之间的结构化变动（官方版本数据 + 更新公告调整条目）。"""
    from . import changes as change_parser

    selected_categories: list[str] = []
    for category in _as_list(categories):
        if category not in change_parser.CATEGORY_LABELS:
            raise JccError(
                f"未知类别: {category}（可选 {', '.join(change_parser.CATEGORY_LABELS)}）"
            )
        selected_categories.append(category)
    if only not in (None, "", "buff", "nerf"):
        raise JccError("only 只能是 buff 或 nerf")
    only_value = only or None

    off = Official(cache)
    entries = off.current_versions()
    if not entries:
        raise UpstreamError("当前赛季没有可用的官方版本配置")
    news_items = off.news(start=0, limit=80).get("items") or []

    def resolve(token: str) -> dict[str, Any]:
        text = str(token or "").strip()
        for entry in entries:
            if str(entry.get("version")) == text:
                return entry
        for entry in entries:
            announcement = change_parser.match_announcement(entry, news_items)
            if (
                announcement
                and change_parser.announcement_label(str(announcement.get("title") or "")).casefold()
                == text.casefold()
            ):
                return entry
        available = ", ".join(str(e.get("version")) for e in entries)
        raise NotFoundError(f"未找到当前赛季版本: {text}（可选 {available}）")

    to_entry = resolve(to_version) if to_version else entries[-1]
    to_index = entries.index(to_entry)
    if from_version:
        from_entry = resolve(from_version)
        from_index = entries.index(from_entry)
    else:
        if to_index == 0:
            raise JccError(f"版本 {to_entry.get('version')} 没有上一版本")
        from_entry = entries[to_index - 1]
        from_index = to_index - 1
    if from_index == to_index:
        raise JccError("from 与 to 不能是同一个版本")
    if from_index > to_index:
        raise JccError(
            f"from 必须早于 to：{from_entry.get('version')} 晚于 {to_entry.get('version')}"
        )

    to_announcement = change_parser.match_announcement(to_entry, news_items)
    from_announcement = change_parser.match_announcement(from_entry, news_items)
    warnings: list[str] = []
    merged_items: list[dict[str, Any]] = []

    announcement_items: list[dict[str, Any]] = []
    if not to_announcement:
        warnings.append(
            f"未找到版本 {to_entry.get('version')} 对应的官方更新公告，仅比较官方版本数据"
        )
    else:
        doc_id = str(to_announcement.get("id") or "")
        try:
            detail = off.news_detail(doc_id)
        except JccError as exc:
            warnings.append(f"官方公告 {doc_id} 正文读取失败，仅比较官方版本数据：{exc}")
        else:
            parsed = change_parser.parse_announcement(str(detail.get("text") or ""))
            warnings.extend(str(w) for w in parsed.get("warnings") or [])
            published = str(
                to_announcement.get("publishTime") or to_announcement.get("created") or ""
            )[:10]
            source = {
                "kind": "announcement",
                "announcementId": doc_id,
                "title": str(to_announcement.get("title") or ""),
                "version": str(to_entry.get("version") or ""),
                "versionLabel": change_parser.announcement_label(
                    str(to_announcement.get("title") or "")
                ),
                "date": published or str(to_entry.get("version_start_time") or "")[:10],
            }
            for item in parsed.get("items") or []:
                item["sources"] = [dict(source)]
            announcement_items = list(parsed.get("items") or [])

    data_items: list[dict[str, Any]] = []
    data_failed = 0
    for kind in change_parser.DATA_KINDS:
        try:
            old_payload = off.version_data(from_entry, kind)
            new_payload = off.version_data(to_entry, kind)
        except JccError as exc:
            data_failed += 1
            warnings.append(f"官方版本数据 {kind}.js 读取失败，该类仅保留公告条目：{exc}")
            continue
        kind_items = change_parser.diff_version_data(
            kind, old_payload.get("rows") or {}, new_payload.get("rows") or {}
        )
        source = {
            "kind": "versionData",
            "file": f"{kind}.js",
            "version": str(to_entry.get("version") or ""),
            "date": str(to_entry.get("version_start_time") or "")[:10],
            "url": str(new_payload.get("url") or ""),
            "title": f"官方版本数据 {kind}.js",
        }
        for item in kind_items:
            item["sources"] = [dict(source)]
        data_items.extend(kind_items)

    if data_failed == len(change_parser.DATA_KINDS) and not announcement_items:
        raise UpstreamError("版本变动解析失败：官方版本数据与更新公告均不可用")

    merged_items = change_parser.merge_change_items([*announcement_items, *data_items])
    seen: dict[str, int] = {}
    for item in merged_items:
        base = f"{item['category']}:{item['change']}:{item['name']}"
        seen[base] = seen.get(base, 0) + 1
        item["id"] = base if seen[base] == 1 else f"{base}#{seen[base]}"

    filtered = change_parser.filter_items(
        merged_items,
        categories=selected_categories,
        keyword=keyword,
        only=only_value,
    )
    summary = {
        "total": len(filtered),
        "added": sum(1 for item in filtered if item["change"] == "added"),
        "removed": sum(1 for item in filtered if item["change"] == "removed"),
        "adjusted": sum(1 for item in filtered if item["change"] == "adjusted"),
        "pending": sum(1 for item in filtered if item["confidence"] == "pending"),
        "directionPending": sum(
            1
            for item in filtered
            if item["change"] == "adjusted" and item["direction"] == "unknown"
        ),
    }
    return {
        "source": "official",
        "from": change_parser.version_info(from_entry, from_announcement),
        "to": change_parser.version_info(to_entry, to_announcement),
        "groups": change_parser.build_groups(filtered),
        "items": filtered,
        "summary": summary,
        "warnings": warnings,
        "filters": {
            "categories": selected_categories,
            "keyword": keyword,
            "only": only_value,
        },
        "notes": [
            "只列官方版本数据与更新公告中的新增/移除/调整条目，不生成解读、摘要或玩法建议。",
            "增强/削弱按属性语义与数值方向判定；无法判定的标为「方向待确认」，不影响条目来源。",
            "未具名或无法结构化解析的公告条目标为「待确认」。",
        ],
    }


# ---------------- maomitft 静态页 ----------------

def maomi_comps(
    cache: Cache | None = None,
    tier: str | None = None,
    search: str | None = None,
    limit: int | None = None,
) -> dict[str, Any]:
    rows = Maomi(cache).comps()
    total = len(rows)
    if tier:
        target = str(tier).upper()
        rows = [r for r in rows if str(r.get("tier") or "").upper() == target]
    if search:
        query = str(search).casefold()
        rows = [r for r in rows if query in str(r.get("name") or "").casefold()]
    matched = len(rows)
    if limit is not None:
        rows = rows[: max(0, int(limit))]
    return {
        "source": "maomi",
        "total": total,
        "matched": matched,
        "count": len(rows),
        "comps": rows,
    }


def maomi_updates(cache: Cache | None = None) -> dict[str, Any]:
    items = Maomi(cache).updates()
    return {"source": "maomi", "count": len(items), "items": items}


def maomi_update(cache: Cache | None, slug: str) -> dict[str, Any]:
    data = Maomi(cache).update(str(slug))
    data["source"] = "maomi"
    return data


def odds(
    cache: Cache | None,
    level: int,
    targets: Iterable[Any],
    *,
    pool_base: dict[int, int] | None = None,
    hero_counts: dict[int, int] | None = None,
    pool_removed: dict[int, int] | None = None,
    level_odds: dict[int, tuple[int, int, int, int, int]] | None = None,
    shop_size: int = 5,
    roll_cost: int = 2,
    rolls: int = 1,
    gold: int | None = None,
) -> dict[str, Any]:
    """抽卡概率计算器（纯数学，不读取游戏）。cache 参数与其他 service 函数保持一致。"""
    from .odds import compute_odds

    return compute_odds(
        level,
        targets,
        pool_base=pool_base,
        hero_counts=hero_counts,
        pool_removed=pool_removed,
        level_odds=level_odds,
        shop_size=shop_size,
        roll_cost=roll_cost,
        rolls=rolls,
        gold=gold,
    )
