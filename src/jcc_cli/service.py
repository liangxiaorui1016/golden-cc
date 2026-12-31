"""服务层：CLI 与 MCP 共用的业务函数（全部返回可 JSON 化的 dict）。"""

from __future__ import annotations

from typing import Any, Iterable

from .cache import Cache
from .config import GTIMG_JS_BASE, default_set_id
from .errors import NotFoundError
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
