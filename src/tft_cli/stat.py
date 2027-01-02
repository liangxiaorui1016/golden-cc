from __future__ import annotations

import json
from datetime import date, datetime
from typing import Any

from . import config
from .errors import AccessRestrictedError, ParamError, UpstreamError
from .http import request_json

ALIAS_RECENT_VERSIONS = "tft_recent_versions"
ALIAS_MATCH_OVERVIEW = "tft_match_overview"
ALIAS_LINEUP_RANK = "tft_lineup_rank"
ALIAS_HERO_RANK = "tft_hero_rank"
ALIAS_EQUIP_RANK = "tft_equip_rank"
ALIAS_TRAIT_RANK = "tft_trait_rank"
ALIAS_AUGMENT_RANK = "tft_augment_rank"
ALIAS_HERO_RANKING = "tft_hero_ranking"
ALIAS_EQUIP_RANKING = "tft_equip_ranking"
ALIAS_GROUP_LIST = "tft_lineup_group_list"
ALIAS_ALL_DETAIL = "tft_lineup_all_detail"
ALIAS_POSITION = "tft_lineup_position"
ALIAS_KEY_EQUIP = "tft_key_equip_recommend_chess"

VERSION_V1 = "v1"
VERSION_GROUP = "dgroup_v5"
RESULT_OK = 0
RESULT_BAD_PARAM = 100
RESULT_RESTRICTED = 101

TIME_TYPE_DAY = "d"
TIME_TYPE_GROUP = "d_grouping_v5"
TIME_TYPE_DETAIL = "d_grouping_v3"


def proxy(alias: str, req_params: dict[str, Any], version_id: str = VERSION_V1) -> Any:
    body = {
        "req_alias": alias,
        "is_return_source": 0,
        "version_id": version_id,
        "req_params": req_params,
    }
    payload = request_json(
        config.MLOL_PROXY_URL,
        method="POST",
        json_body=body,
        headers={
            "Accept": "application/json, text/plain, */*",
            "Origin": config.MLOL_ORIGIN,
            "Referer": config.MLOL_REFERER,
        },
    )
    if not isinstance(payload, dict):
        raise UpstreamError("掌盟统计接口响应格式异常")
    result = payload.get("result")
    if result == RESULT_OK:
        return payload.get("data")
    detail = str(payload.get("err_msg") or payload.get("msg") or "").strip()
    if result == RESULT_RESTRICTED:
        raise AccessRestrictedError(f"{alias} 访问受限（result=101）：{detail or '白名单未放开'}")
    if result == RESULT_BAD_PARAM:
        raise ParamError(f"{alias} 参数错误（result=100）：{detail or '请求参数无效'}")
    raise UpstreamError(f"{alias} 调用失败 result={result}：{detail}")


def norm_date(value: str | None) -> str:
    if value is None or str(value).strip() == "":
        return date.today().isoformat()
    text = str(value).strip()
    for fmt in ("%Y-%m-%d", "%Y%m%d"):
        try:
            return datetime.strptime(text, fmt).date().isoformat()
        except ValueError:
            continue
    raise ParamError(f"日期格式应为 YYYY-MM-DD：{value}")


def version_covers(entry: dict[str, Any], day: str) -> bool:
    compact = str(day).replace("-", "")
    start = str(entry.get("start_time") or entry.get("startTime") or "")[:8]
    end = str(entry.get("end_time") or entry.get("endTime") or "")[:8]
    if not start or not end:
        return False
    return start <= compact <= end


def recent_versions_params() -> dict[str, str]:
    return {"env": "0"}


def cube_params(
    version: str,
    stime: str,
    etime: str,
    tier: str = "",
    **extra: Any,
) -> dict[str, str]:
    params = {
        "queueId": config.QUEUE_DEFAULT,
        "version": version,
        "stime": stime,
        "etime": etime,
        "tier": tier,
        "level": "",
        "threeStarCount": "",
        "artifactCount": "",
        "emblemCount": "",
        "radiantCount": "",
        "filterOptions": "",
    }
    for key, value in extra.items():
        if value is not None:
            params[key] = str(value)
    return params


def overview_params(version: str, stime: str, etime: str, tier: str = "") -> dict[str, str]:
    return cube_params(version, stime, etime, tier)


def lineup_rank_params(
    version: str,
    stime: str,
    etime: str,
    tier: str = "",
    limit: int = 100,
    min_sample: int = 10,
) -> dict[str, str]:
    return cube_params(version, stime, etime, tier, minSampleSize=min_sample, limit=limit)


def hero_rank_params(version: str, stime: str, etime: str, tier: str = "", limit: int = 100) -> dict[str, str]:
    return cube_params(version, stime, etime, tier, limit=limit)


def equip_rank_params(version: str, stime: str, etime: str, tier: str = "", limit: int = 100) -> dict[str, str]:
    return cube_params(version, stime, etime, tier, limit=limit)


def trait_rank_params(version: str, stime: str, etime: str, tier: str = "", limit: int = 100) -> dict[str, str]:
    return cube_params(version, stime, etime, tier, limit=limit)


def augment_rank_params(version: str, stime: str, etime: str, tier: str = "", limit: int = 100) -> dict[str, str]:
    return cube_params(version, stime, etime, tier, limit=limit)


def augment_filter_options(augment_id: str) -> str:
    return json.dumps([{"type": "augment", "key": str(augment_id)}], ensure_ascii=False, separators=(",", ":"))


def augment_overview_params(
    version: str,
    stime: str,
    etime: str,
    augment_id: str,
    tier: str = "",
) -> dict[str, str]:
    params = cube_params(version, stime, etime, tier)
    params["filterOptions"] = augment_filter_options(augment_id)
    return params


def hero_ranking_params(tier_part: str = "255", base_price: str = "255", queue: str = config.QUEUE_ID, time_type: str = TIME_TYPE_DAY) -> dict[str, str]:
    return {
        "tier_part": str(tier_part),
        "base_price": str(base_price),
        "iqueue_id": str(queue),
        "time_type": time_type,
    }


def equip_ranking_params(tier_part: str = "255", itemtype: str = "-1", queue: str = config.QUEUE_ID, time_type: str = TIME_TYPE_DAY) -> dict[str, str]:
    return {
        "tier_part": str(tier_part),
        "itemtype": str(itemtype),
        "iqueue_id": str(queue),
        "time_type": time_type,
    }


def group_list_params(queue: str = config.QUEUE_ID, tier_part: str = "255", time_type: str = TIME_TYPE_GROUP) -> dict[str, str]:
    return {
        "queue_id": str(queue),
        "tier_part": str(tier_part),
        "time_type": time_type,
    }


def detail_params(
    champion_content_id: str,
    main_traits_id: str,
    mc_champion_id: str,
    minor_traits_id: str,
    queue: str = config.QUEUE_ID,
    tier_part: str = "255",
    time_type: str = TIME_TYPE_DETAIL,
) -> dict[str, str]:
    return {
        "champion_content_id": str(champion_content_id),
        "main_traits_id": str(main_traits_id),
        "mc_champion_id": str(mc_champion_id),
        "minor_traits_id": str(minor_traits_id),
        "queue_id": str(queue),
        "tier_part": str(tier_part),
        "time_type": time_type,
    }


def _f(value: Any, digits: int | None = None) -> float | None:
    if value is None or value == "":
        return None
    try:
        num = float(value)
    except (TypeError, ValueError):
        return None
    return round(num, digits) if digits is not None else num


def _i(value: Any) -> int | None:
    if value is None or value == "":
        return None
    try:
        return int(float(value))
    except (TypeError, ValueError):
        return None


def rate(count: Any, total: Any) -> float | None:
    c = _f(count)
    t = _f(total)
    if c is None or t is None or t <= 0:
        return None
    return round(c / t, 4)


def parse_dist(raw: Any) -> list[dict[str, Any]]:
    if not raw:
        return []
    items: Any = raw
    if isinstance(raw, str):
        try:
            items = json.loads(raw)
        except json.JSONDecodeError:
            return []
    if not isinstance(items, list):
        return []
    out: list[dict[str, Any]] = []
    for item in items:
        parts = str(item).split(",")
        if len(parts) < 2:
            continue
        key: Any = parts[0]
        if str(key).lstrip("-").isdigit():
            key = int(key)
        out.append({"key": key, "count": _i(parts[1]) or 0})
    return out


def _trait_param(items: Any) -> str:
    parts: list[str] = []
    for item in items or []:
        if isinstance(item, dict):
            tid = str(item.get("trait_id") or "").strip()
            num = str(item.get("chess_num") or "").strip()
            if tid:
                parts.append(f"{tid},{num}" if num else tid)
        else:
            text = str(item).strip()
            if text:
                parts.append(text)
    return ";".join(parts)


def build_detail_params(
    *,
    champions: Any,
    main_traits: Any,
    minor_traits: Any,
    carry: Any,
) -> dict[str, str]:
    return {
        "champion_content_id": ",".join(str(c) for c in (champions or [])),
        "main_traits_id": _trait_param(main_traits),
        "mc_champion_id": str(carry or ""),
        "minor_traits_id": _trait_param(minor_traits),
    }


def hero_ref(hero_id: Any, index: Any = None) -> dict[str, Any]:
    raw = str(hero_id or "")
    info = index.hero(raw) if index is not None else None
    if info is None:
        return {"id": raw, "name": raw, "cost": None, "contentId": None}
    return {
        "id": raw,
        "name": info.get("name") or raw,
        "cost": info.get("cost"),
        "contentId": info.get("contentId"),
    }


def equip_ref(equip_id: Any, index: Any = None) -> dict[str, Any]:
    raw = str(equip_id or "")
    info = index.equip(raw) if index is not None else None
    if info is None:
        return {"id": raw, "name": raw}
    return {"id": raw, "name": info.get("name") or raw}


def trait_ref(item: Any, index: Any = None) -> dict[str, Any]:
    if isinstance(item, dict):
        raw = str(item.get("trait_id") or "")
        count = _i(item.get("chess_num"))
    else:
        raw = str(item or "")
        count = None
    info = index.trait(raw) if index is not None else None
    name = (info or {}).get("name") or raw
    out: dict[str, Any] = {"id": raw, "name": name}
    if count is not None:
        out["count"] = count
    if info:
        out["traitId"] = info.get("traitId")
        out["kind"] = info.get("kind")
    return out


def augment_ref(augment_id: Any, index: Any = None) -> dict[str, Any]:
    raw = str(augment_id or "")
    info = index.augment(raw) if index is not None else None
    if info is None:
        return {"id": raw, "name": raw}
    return {"id": raw, "name": info.get("name") or raw, "tier": info.get("tier")}


def emblem_ref(emblem_id: Any, index: Any = None) -> dict[str, Any]:
    raw = str(emblem_id or "")
    base = raw[: -len("_Emblem")] if raw.endswith("_Emblem") else ""
    info = index.trait(base) if (index is not None and base) else None
    if info is None:
        return {"id": raw, "name": raw}
    return {"id": raw, "name": info.get("name") or raw, "emblem": True}


def normalize_versions(data: Any) -> list[dict[str, Any]]:
    items = []
    if isinstance(data, dict):
        items = data.get("list") or []
    rows: list[dict[str, Any]] = []
    for item in items or []:
        if not isinstance(item, dict):
            continue
        start = str(item.get("start_time") or "")
        end = str(item.get("end_time") or "")
        rows.append(
            {
                "version": str(item.get("version_id") or ""),
                "startTime": start,
                "endTime": end,
                "startDate": _date_from_stamp(start),
                "endDate": _date_from_stamp(end),
            }
        )
    rows.sort(key=lambda r: (r["startTime"], r["version"]), reverse=True)
    return rows


def _date_from_stamp(stamp: str) -> str:
    text = str(stamp or "")
    if len(text) >= 8 and text[:8].isdigit():
        return f"{text[0:4]}-{text[4:6]}-{text[6:8]}"
    return ""


def normalize_overview(data: Any) -> dict[str, Any]:
    row: dict[str, Any] = {}
    if isinstance(data, list) and data and isinstance(data[0], dict):
        row = data[0]
    elif isinstance(data, dict):
        row = data
    total = _i(row.get("total_games")) or 0
    return {
        "totalGames": total,
        "top4Count": _i(row.get("top4_cnt")),
        "top1Count": _i(row.get("top1_cnt")),
        "top4Rate": rate(row.get("top4_cnt"), total),
        "top1Rate": rate(row.get("top1_cnt"), total),
        "avgRank": _f(row.get("avg_rank"), 3),
        "avgLevel": _f(row.get("avg_level"), 3),
        "rankDist": parse_dist(row.get("rank_dist")),
        "levelDist": parse_dist(row.get("level_dist")),
    }


def normalize_comps(rows: Any, index: Any = None) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    for row in rows or []:
        if not isinstance(row, dict):
            continue
        lineup = row.get("lineup") or {}
        total = _i(row.get("total"))
        sample = _i(row.get("comp_s"))
        params = build_detail_params(
            champions=row.get("champion_content_id_num"),
            main_traits=row.get("main_traits_num"),
            minor_traits=row.get("minor_traits_num"),
            carry=row.get("mc_champion_id_num"),
        )
        out.append(
            {
                "id": row.get("id"),
                "tier": row.get("tier"),
                "avgRank": _f(row.get("avg_rank"), 3),
                "avgRankDelta": _f(row.get("avg_rank_delta"), 3),
                "top4Rate": rate(row.get("top4_cnt"), sample),
                "top1Rate": rate(row.get("top1_cnt"), sample),
                "pickRate": _f(row.get("comp_rate"), 4),
                "sampleCount": sample,
                "total": total,
                "top4Count": _i(row.get("top4_cnt")),
                "top1Count": _i(row.get("top1_cnt")),
                "score": _f(row.get("score"), 4),
                "finalLevel": _i(row.get("final_level")),
                "tag": row.get("lineup_tag") or "",
                "lineup": {
                    "champions": [hero_ref(c, index) for c in lineup.get("chess_ids") or []],
                    "mainCarry": hero_ref(lineup.get("main_c_chess_id"), index),
                    "assist": hero_ref(lineup.get("assist_chess_id"), index),
                    "secondAssist": hero_ref(lineup.get("second_assist_chess_id"), index),
                    "traits": [trait_ref(t, index) for t in lineup.get("traits") or []],
                    "mainTraits": [trait_ref(t, index) for t in row.get("main_traits") or []],
                    "minorTraits": [trait_ref(t, index) for t in row.get("minor_traits") or []],
                    "emblems": lineup.get("emblems") or [],
                },
                "equips": {
                    "carry": [equip_ref(e, index) for e in row.get("main_c_chess_equip") or []],
                    "assist": [equip_ref(e, index) for e in row.get("assist_chess_equip") or []],
                    "secondAssist": [equip_ref(e, index) for e in row.get("second_assist_chess_equip") or []],
                },
                "params": params,
            }
        )
    return out


def normalize_hero_rank(rows: Any, index: Any = None) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    for row in rows or []:
        if not isinstance(row, dict):
            continue
        raw_id = str(row.get("unit_id") or "")
        info = index.hero(raw_id) if index is not None else None
        total = _i(row.get("total"))
        sample = _i(row.get("unit_s"))
        out.append(
            {
                "id": raw_id,
                "name": (info or {}).get("name") or raw_id,
                "cost": (info or {}).get("cost"),
                "traits": (info or {}).get("traits") or [],
                "contentId": (info or {}).get("contentId"),
                "tier": row.get("tier"),
                "avgRank": _f(row.get("avg_rank"), 3),
                "avgRankDelta": _f(row.get("avg_rank_delta"), 3),
                "useRate": _f(row.get("unit_rate"), 4),
                "top4Rate": rate(row.get("top4_cnt"), sample),
                "top1Rate": rate(row.get("top1_cnt"), sample),
                "sampleCount": sample,
                "total": total,
                "top4Count": _i(row.get("top4_cnt")),
                "top1Count": _i(row.get("top1_cnt")),
            }
        )
    return out


def normalize_equip_rank(rows: Any, index: Any = None) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    for row in rows or []:
        if not isinstance(row, dict):
            continue
        raw_id = str(row.get("item_id") or "")
        info = index.equip(raw_id) if index is not None else None
        total = _i(row.get("total"))
        sample = _i(row.get("build_s"))
        out.append(
            {
                "id": raw_id,
                "name": (info or {}).get("name") or raw_id,
                "type": (info or {}).get("type"),
                "tier": row.get("tier"),
                "avgRank": _f(row.get("avg_rank"), 3),
                "avgRankDelta": _f(row.get("avg_rank_delta"), 3),
                "useRate": _f(row.get("build_rate"), 4),
                "top4Rate": rate(row.get("top4_cnt"), sample),
                "top1Rate": rate(row.get("top1_cnt"), sample),
                "sampleCount": sample,
                "total": total,
                "top4Count": _i(row.get("top4_cnt")),
                "top1Count": _i(row.get("top1_cnt")),
            }
        )
    return out


def normalize_trait_rank(rows: Any, index: Any = None) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    for row in rows or []:
        if not isinstance(row, dict):
            continue
        raw_id = str(row.get("trait_id") or "")
        parts = raw_id.split(",")
        core = parts[0]
        count = _i(parts[1]) if len(parts) > 1 else None
        info = index.trait(core) if index is not None else None
        total = _i(row.get("total"))
        sample = _i(row.get("trait_s"))
        out.append(
            {
                "id": raw_id,
                "traitId": core,
                "name": (info or {}).get("name") or core,
                "numericId": (info or {}).get("traitId"),
                "kind": (info or {}).get("kind"),
                "count": count,
                "tier": row.get("tier"),
                "avgRank": _f(row.get("avg_rank"), 3),
                "avgRankDelta": _f(row.get("avg_rank_delta"), 3),
                "useRate": _f(row.get("trait_rate"), 4),
                "top4Rate": rate(row.get("top4_cnt"), sample),
                "top1Rate": rate(row.get("top1_cnt"), sample),
                "sampleCount": sample,
                "total": total,
                "top4Count": _i(row.get("top4_cnt")),
                "top1Count": _i(row.get("top1_cnt")),
            }
        )
    return out


def normalize_hero_trend(rows: Any) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    for row in rows or []:
        if not isinstance(row, dict):
            continue
        out.append(
            {
                "cycle": str(row.get("cycle") or ""),
                "avgRank": _f(row.get("avg_rank"), 3),
                "top4Rate": _f(row.get("top_4_rate"), 4),
                "top1Rate": _f(row.get("top_1_rate"), 4),
                "useRate": _f(row.get("use_rate"), 4),
            }
        )
    return out


def normalize_equip_trend(rows: Any) -> list[dict[str, Any]]:
    out: list[dict[str, Any]] = []
    for row in rows or []:
        if not isinstance(row, dict):
            continue
        data = row.get("data") if isinstance(row.get("data"), dict) else row
        top_hero = data.get("top_1_hero_id")
        version = data.get("top_1_hero_version")
        out.append(
            {
                "cycle": str(data.get("cycle") or ""),
                "avgRank": _f(data.get("avg_rank"), 3),
                "top4Rate": _f(data.get("top_4_rate"), 4),
                "top1Rate": _f(data.get("top_1_rate"), 4),
                "useRate": _f(data.get("use_rate"), 4),
                "topHero": f"{version}_{top_hero}" if version and top_hero else (top_hero or None),
                "heroList": [
                    str(h.get("hero_id2") or h.get("hero_id") or "")
                    for h in (row.get("hero_list") or [])
                    if isinstance(h, dict)
                ],
            }
        )
    return out


def normalize_group_unit(unit: Any, index: Any = None) -> dict[str, Any]:
    unit = unit if isinstance(unit, dict) else {}
    lineup = unit.get("lineup") or []
    return {
        "unitId": unit.get("unit_id"),
        "rank": _i(unit.get("lineup_rank")),
        "avgRank": _f(unit.get("avg_rank"), 3),
        "avgRankDelta": _f(unit.get("avg_rank_diff"), 3),
        "top4Rate": _f(unit.get("top_4_rate"), 4),
        "top1Rate": _f(unit.get("top_1_rate"), 4),
        "useRate": _f(unit.get("use_rate"), 4),
        "useCount": _i(unit.get("use_num")),
        "population": _i(unit.get("num")),
        "unpopular": str(unit.get("unpopular_lineup") or "") == "1",
        "champions": [hero_ref(c, index) for c in lineup],
        "coreChampions": [hero_ref(c, index) for c in unit.get("core_chess") or []],
        "freeChampions": [hero_ref(c, index) for c in unit.get("free_chess") or []],
        "mainCarry": hero_ref(unit.get("main_c_chess"), index),
        "assist": [hero_ref(c, index) for c in unit.get("assist_chess") or []],
        "secondAssist": hero_ref(unit.get("second_assist_chess"), index),
        "equips": {
            "carry": [equip_ref(e, index) for e in unit.get("main_c_chess_equip") or []],
            "assist": [equip_ref(e, index) for e in unit.get("assist_chess_equip") or []],
            "secondAssist": [equip_ref(e, index) for e in unit.get("second_assist_chess_equip") or []],
        },
        "mainTraits": [trait_ref(t, index) for t in unit.get("main_trait_list") or []],
        "minorTraits": [trait_ref(t, index) for t in unit.get("sub_trait_list") or []],
        "augments": [augment_ref(a, index) for a in unit.get("rune_id_group") or []],
        "starDist": [
            {
                "id": str(s.get("chess_id") or ""),
                "oneStar": _f(s.get("1_star_percent"), 4),
                "twoStar": _f(s.get("2_star_percent"), 4),
                "threeStar": _f(s.get("3_star_percent"), 4),
            }
            for s in unit.get("star_dist_data") or []
            if isinstance(s, dict)
        ],
        "designateEquips": [
            {
                "equipId": d.get("equip_name"),
                "name": emblem_ref(str(d.get("equip_name") or ""), index).get("name"),
                "equipRank": _f(d.get("equip_rank"), 2),
                "useCount": _i(d.get("use_num")),
                "topChess": str(d.get("top_1_chess") or ""),
            }
            for d in unit.get("designate_equip_data") or []
            if isinstance(d, dict)
        ],
        "params": build_detail_params(
            champions=lineup,
            main_traits=unit.get("main_trait_list"),
            minor_traits=unit.get("sub_trait_list"),
            carry=unit.get("main_c_chess"),
        ),
    }


def normalize_group_list(data: Any, index: Any = None) -> dict[str, Any]:
    data = data if isinstance(data, dict) else {}
    groups: list[dict[str, Any]] = []
    for entry in data.get("main_traits_data") or []:
        if not isinstance(entry, dict):
            continue
        info = entry.get("info") or {}
        groups.append(
            {
                "groupId": entry.get("group_id"),
                "id": entry.get("id"),
                "score": _f(entry.get("score"), 4),
                "mainTraitIds": entry.get("main_trait_list") or [],
                "mainCarry": hero_ref(info.get("main_c_chess_id"), index),
                "units": [normalize_group_unit(u, index) for u in info.get("list") or []],
            }
        )
    transfer: list[dict[str, Any]] = []
    for entry in data.get("transfer_traits_data") or []:
        if not isinstance(entry, dict):
            continue
        payload = entry.get("data") or {}
        transfer.append(
            {
                "mainTraitIds": entry.get("main_trait") or [],
                "mainCarry": str(payload.get("main_c_chess") or ""),
                "rows": [
                    {
                        "rank": _i(r.get("lineup_rank")),
                        "champions": [hero_ref(c, index) for c in r.get("chess_lineup") or []],
                        "mainTraits": [trait_ref(t, index) for t in r.get("main_trait_list") or []],
                        "minorTraits": [trait_ref(t, index) for t in r.get("sub_trait_list") or []],
                        "unpopular": str(r.get("unpopular_lineup") or "") == "1",
                        "params": build_detail_params(
                            champions=r.get("chess_lineup"),
                            main_traits=r.get("main_trait_list"),
                            minor_traits=r.get("sub_trait_list"),
                            carry=payload.get("main_c_chess"),
                        ),
                    }
                    for r in payload.get("list") or []
                    if isinstance(r, dict)
                ],
            }
        )
    return {
        "dtstatdate": data.get("dtstatdate"),
        "period": data.get("period"),
        "groups": groups,
        "transfer": transfer,
    }


def normalize_detail(data: Any, index: Any = None) -> dict[str, Any]:
    data = data if isinstance(data, dict) else {}
    lineup = data.get("lineup_data") if isinstance(data.get("lineup_data"), dict) else {}
    return {
        "id": data.get("id") or "",
        "dtstatdate": data.get("dtstatdate") or "",
        "period": data.get("period") or "",
        "lineup": {
            "population": _i(lineup.get("lineup_population")),
            "avgRank": _f(lineup.get("avg_rank"), 3),
            "avgRankDelta": _f(lineup.get("avg_rank_diff"), 3),
            "top4Rate": _f(lineup.get("top_4_rate"), 4),
            "top4RateDelta": _f(lineup.get("top_4_rate_diff"), 4),
            "top1Rate": _f(lineup.get("top_1_rate"), 4),
            "top1RateDelta": _f(lineup.get("top_1_rate_diff"), 4),
            "useRate": _f(lineup.get("use_rate"), 4),
            "useRateDelta": _f(lineup.get("use_rate_diff"), 4),
            "useCount": _i(lineup.get("use_num")),
            "coreChampions": [hero_ref(c, index) for c in lineup.get("core_chess") or []],
            "freeChampions": [hero_ref(c, index) for c in lineup.get("free_chess") or []],
            "mainCarry": hero_ref(lineup.get("main_c_chess"), index) if lineup.get("main_c_chess") else None,
            "assist": [hero_ref(c, index) for c in lineup.get("assist_chess") or []],
            "secondAssist": hero_ref(lineup.get("second_assist_chess"), index)
            if lineup.get("second_assist_chess")
            else None,
            "equips": {
                "carry": [equip_ref(e, index) for e in lineup.get("main_c_chess_equip") or []],
                "assist": [equip_ref(e, index) for e in lineup.get("assist_chess_equip") or []],
                "secondAssist": [equip_ref(e, index) for e in lineup.get("second_assist_chess_equip") or []],
            },
        },
        "levels": [
            {
                "level": _i(item.get("degree")),
                "avgRank": _f((item.get("info") or {}).get("avg_rank"), 3),
                "useCount": _i((item.get("info") or {}).get("use_num")),
                "useRate": _f((item.get("info") or {}).get("use_num_percent"), 4),
            }
            for item in data.get("level_data") or []
            if isinstance(item, dict)
        ],
        "augments": [
            {
                "id": str(item.get("rune_id") or ""),
                "name": augment_ref(str(item.get("rune_id") or ""), index).get("name"),
                "rank": _i((item.get("info") or {}).get("rune_id_rank")),
                "avgRank": _f((item.get("info") or {}).get("avg_rank"), 3),
                "useRate": _f((item.get("info") or {}).get("use_rate"), 4),
                "useCount": _i((item.get("info") or {}).get("use_num")),
                "avgRankByStreak": {
                    "1": _f((item.get("info") or {}).get("1_avg_rank"), 3),
                    "2": _f((item.get("info") or {}).get("2_avg_rank"), 3),
                    "3": _f((item.get("info") or {}).get("3_avg_rank"), 3),
                },
            }
            for item in data.get("augment_data") or []
            if isinstance(item, dict)
        ],
        "keyChampions": [
            {
                "id": str(item.get("chess_id") or ""),
                "champion": hero_ref(str(item.get("chess_id") or ""), index),
                "rank": _i((item.get("info") or {}).get("chess_rank")),
                "avgRank": _f((item.get("info") or {}).get("avg_rank"), 3),
                "top4Rate": _f((item.get("info") or {}).get("top_4_rate"), 4),
                "top1Rate": _f((item.get("info") or {}).get("top_1_rate"), 4),
                "useRate": _f((item.get("info") or {}).get("use_rate"), 4),
                "equipCount": _f((item.get("info") or {}).get("equip_num"), 2),
                "oneStar": _f((item.get("info") or {}).get("1_star_percent"), 4),
                "twoStar": _f((item.get("info") or {}).get("2_star_percent"), 4),
                "threeStar": _f((item.get("info") or {}).get("3_star_percent"), 4),
            }
            for item in data.get("key_champion_data") or []
            if isinstance(item, dict)
        ],
        "keyChampionEquips": [
            {
                "id": str(item.get("chess_id") or ""),
                "champion": hero_ref(str(item.get("chess_id") or ""), index),
                "equips": [
                    {
                        "id": str(e.get("equip_id") or ""),
                        "name": equip_ref(str(e.get("equip_id") or ""), index).get("name"),
                        "rank": _i(e.get("equip_rank")),
                        "avgRank": _f(e.get("avg_rank"), 3),
                        "useRate": _f(e.get("use_rate"), 4),
                        "useCount": _i(e.get("use_num")),
                    }
                    for e in item.get("equip_list") or []
                    if isinstance(e, dict)
                ],
            }
            for item in data.get("key_champion_units_data") or []
            if isinstance(item, dict)
        ],
        "equipSets": [
            {
                "type": str(group.get("equip_type") or ""),
                "items": [
                    {
                        "id": str((sub.get("info") or {}).get("equip_id") or ""),
                        "name": equip_ref(str((sub.get("info") or {}).get("equip_id") or ""), index).get("name"),
                        "rank": _i((sub.get("info") or {}).get("equip_rank")),
                        "champions": [
                            {
                                "id": str(c.get("chess_id") or ""),
                                "champion": hero_ref(str(c.get("chess_id") or ""), index),
                                "rank": _i(c.get("chess_rank")),
                                "avgRank": _f(c.get("avg_rank"), 3),
                                "top4Rate": _f(c.get("top_4_rate"), 4),
                                "top1Rate": _f(c.get("top_1_rate"), 4),
                                "useRate": _f(c.get("use_rate"), 4),
                                "useCount": _i(c.get("use_num")),
                            }
                            for c in sub.get("list") or []
                            if isinstance(c, dict)
                        ],
                    }
                    for sub in group.get("list") or []
                    if isinstance(sub, dict)
                ],
            }
            for group in data.get("equip_data") or []
            if isinstance(group, dict)
        ],
        "designateEquips": [
            {
                "equipId": item.get("equip_name"),
                "name": emblem_ref(str(item.get("equip_name") or ""), index).get("name"),
                "equipRank": _f(item.get("equip_rank"), 2),
                "useCount": _i(item.get("use_num")),
                "topChess": str(item.get("top_1_chess") or ""),
            }
            for item in data.get("designate_equip_data") or []
            if isinstance(item, dict)
        ],
        "levelChangeLineups": [
            {
                "level": _i(entry.get("level")),
                "avgRank": _f(entry.get("avg_rank"), 3),
                "rows": [
                    {
                        "rank": _i(row.get("rank")),
                        "champions": [hero_ref(c, index) for c in row.get("lineup") or []],
                        "mainTraits": [trait_ref(t, index) for t in row.get("main_trait_list") or []],
                        "minorTraits": [trait_ref(t, index) for t in row.get("sub_trait_list") or []],
                        "avgRank": _f(row.get("avg_rank"), 3),
                        "top4Rate": _f(row.get("top_4_rate"), 4),
                        "top1Rate": _f(row.get("top_1_rate"), 4),
                        "useRate": _f(row.get("use_rate"), 4),
                        "useCount": _i(row.get("use_num")),
                        "params": build_detail_params(
                            champions=row.get("lineup"),
                            main_traits=row.get("main_trait_list"),
                            minor_traits=row.get("sub_trait_list"),
                            carry=row.get("main_c_chess"),
                        ),
                    }
                    for row in entry.get("list") or []
                    if isinstance(row, dict)
                ],
            }
            for entry in data.get("level_change_lineup_data") or []
            if isinstance(entry, dict)
        ],
    }


def normalize_position(data: Any, index: Any = None) -> dict[str, Any]:
    data = data if isinstance(data, dict) else {}
    return {
        "positions": [
            {
                "id": str(item.get("chess_id") or ""),
                "champion": hero_ref(str(item.get("chess_id") or ""), index),
                "spots": [
                    {
                        "rank": _i(spot.get("rank")),
                        "x": _i((spot.get("position") or {}).get("x")),
                        "y": _i((spot.get("position") or {}).get("y")),
                        "useRate": _f(spot.get("use_rate"), 4),
                        "winRate": _f(spot.get("win_rate"), 4),
                        "score": _f(spot.get("score"), 4),
                    }
                    for spot in item.get("position_data") or []
                    if isinstance(spot, dict)
                ],
            }
            for item in data.get("content_pos_data") or []
            if isinstance(item, dict)
        ],
        "finalPositions": [
            {
                "id": str(item.get("chess_id") or ""),
                "champion": hero_ref(str(item.get("chess_id") or ""), index),
                "rank": _i(item.get("rank")),
                "x": _i(item.get("x")),
                "y": _i(item.get("y")),
                "score": _f(item.get("score"), 4),
            }
            for item in data.get("final_pos_data") or []
            if isinstance(item, dict)
        ],
        "excessive": [
            {
                "degree": _i(item.get("degree")),
                "champions": [hero_ref(c, index) for c in item.get("lineup") or []],
                "useRate": _f(item.get("use_rate"), 4),
                "winRate": _f(item.get("win_rate"), 4),
            }
            for item in data.get("excessive_content_data") or []
            if isinstance(item, dict)
        ],
    }
