from __future__ import annotations

import json
import os
import tempfile
import time
from datetime import date as date_cls
from pathlib import Path
from typing import Any, Callable

from . import __version__, config, stat
from .cache import Cache, cached, default_cache_dir
from .errors import NotFoundError, ParamError, TftError, UpstreamError
from .static import StaticIndex

VERSION_TTL = 600
GROUP_TTL = 1800
STATIC_KINDS = ("champions", "equips", "hexes", "traits")
AUGMENT_TTL = 86400
AUGMENT_PROGRESS_EVERY = 20
AUGMENT_PERSIST_EVERY = 20
AUGMENT_STATE_DIR = "augment"


def index(cache: Cache | None = None) -> StaticIndex:
    return StaticIndex(cache)


def infos() -> dict[str, Any]:
    return {
        "name": "tft-cli",
        "version": __version__,
        "queueId": config.QUEUE_ID,
        "tierParts": dict(config.TIER_LABELS),
        "cacheDir": str(default_cache_dir()),
        "defaultTtl": config.DEFAULT_TTL,
        "minInterval": config.min_interval(),
        "sources": [
            {"id": "mlol", "kind": "stat", "host": "mlol.qt.qq.com", "detail": "掌上英雄联盟统计代理，免登录"},
            {"id": "gtimg", "kind": "static", "host": "game.gtimg.cn", "detail": "腾讯官方云顶静态素材，免鉴权"},
        ],
    }


def versions(cache: Cache | None) -> dict[str, Any]:
    data = cached(
        cache,
        "mlol:versions",
        lambda: stat.proxy(stat.ALIAS_RECENT_VERSIONS, stat.recent_versions_params()),
        ttl=VERSION_TTL,
    )
    rows = stat.normalize_versions(data)
    return {
        "source": "mlol",
        "alias": stat.ALIAS_RECENT_VERSIONS,
        "today": date_cls.today().isoformat(),
        "count": len(rows),
        "latest": rows[0]["version"] if rows else None,
        "versions": rows,
    }


def status(cache: Cache | None) -> dict[str, Any]:
    sources: list[dict[str, Any]] = []
    try:
        listing = versions(cache)
        sources.append(
            {
                "source": "mlol",
                "ok": True,
                "version": listing["latest"],
                "detail": f"{listing['count']} 个统计版本，今天 {listing['today']}",
            }
        )
    except TftError as exc:
        sources.append({"source": "mlol", "ok": False, "version": None, "detail": str(exc)})
    try:
        seasons = index(cache).version_config()
        latest_season = seasons[0] if seasons else {}
        sources.append(
            {
                "source": "gtimg",
                "ok": True,
                "version": ",".join(str(v) for v in latest_season.get("versions") or []),
                "detail": f"{latest_season.get('name', '')} {latest_season.get('season', '')}，共 {len(seasons)} 个赛季",
            }
        )
    except TftError as exc:
        sources.append({"source": "gtimg", "ok": False, "version": None, "detail": str(exc)})
    return {"ok": all(s["ok"] for s in sources), "sources": sources}


def resolve_window(cache: Cache | None, *, version: str | None = None, day: str | None = None) -> dict[str, Any]:
    listing = versions(cache)["versions"]
    if not listing:
        raise UpstreamError("统计版本列表为空，无法确定版本")
    target_day = stat.norm_date(day)
    wanted = (version or "").strip()
    if wanted:
        entry = next((v for v in listing if v["version"] == wanted), None)
        if entry is None:
            available = ", ".join(v["version"] for v in listing)
            raise ParamError(f"未知版本 {wanted}；可用版本: {available}")
        if not stat.version_covers(entry, target_day):
            raise ParamError(
                f"日期 {target_day} 不在版本 {wanted} 的统计区间 {entry['startDate']}~{entry['endDate']} 内"
            )
        return {
            "version": entry["version"],
            "date": target_day,
            "startDate": entry["startDate"],
            "endDate": entry["endDate"],
            "note": None,
        }
    if day:
        entry = next((v for v in listing if stat.version_covers(v, target_day)), None)
        if entry is None:
            ranges = "；".join(f"{v['version']} {v['startDate']}~{v['endDate']}" for v in listing)
            raise ParamError(f"日期 {target_day} 不在任何版本统计区间内：{ranges}")
        return {
            "version": entry["version"],
            "date": target_day,
            "startDate": entry["startDate"],
            "endDate": entry["endDate"],
            "note": None,
        }
    entry = next((v for v in listing if stat.version_covers(v, target_day)), None)
    note = None
    if entry is None:
        entry = listing[0]
        fallback_day = entry["endDate"]
        note = (
            f"今天 {target_day} 不在任何统计版本区间内，已回退到 {fallback_day}"
            f"（版本 {entry['version']} 区间 {entry['startDate']}~{entry['endDate']}）"
        )
        target_day = fallback_day
    return {
        "version": entry["version"],
        "date": target_day,
        "startDate": entry["startDate"],
        "endDate": entry["endDate"],
        "note": note,
    }


def _windowed(payload: dict[str, Any], win: dict[str, Any]) -> dict[str, Any]:
    note = win.get("note")
    if note:
        payload["note"] = note
    return payload


def b_tier(tier: str | None) -> str:
    raw = "" if tier is None else str(tier).strip().lower()
    if raw in ("", "all", "255", "全部"):
        return ""
    raise ParamError(
        "掌盟 B 组统计接口的 tier 参数实测只接受空值（等于全部段位），不支持按段位过滤；"
        "段位过滤请用 tft groups --tier 或 tft comp --tier（tier_part 枚举 255/0/1/2/3）"
    )


def tier_part(tier: str | None) -> str:
    raw = "" if tier is None else str(tier).strip().lower()
    if raw in ("", "all"):
        return "255"
    code = config.TIER_PARTS.get(raw)
    if code is None:
        raise ParamError(f"未知 tier_part：{tier}；可用 255(全部)/0(大师+)/1(钻石+)/2(黄金铂金翡翠)/3(黄金以下)")
    return code


def _slice(rows: list[Any], limit: int | None) -> list[Any]:
    if limit is None or limit <= 0:
        return rows
    return rows[:limit]


def _text_match(values: list[Any], needle: str) -> bool:
    target = needle.lower()
    for value in values:
        if value is None:
            continue
        if target in str(value).lower():
            return True
    return False


def _filter_rows(rows: list[dict[str, Any]], search: str | None) -> list[dict[str, Any]]:
    needle = (search or "").strip()
    if not needle:
        return rows
    tokens = [t for t in needle.replace("，", ",").split(",") if t.strip()]
    out = []
    for row in rows:
        values = [
            row.get("id"),
            row.get("name"),
            row.get("contentId"),
            row.get("traitId"),
            row.get("type"),
        ]
        if all(_text_match(values, token.strip()) for token in tokens):
            out.append(row)
    return out


def overview(
    cache: Cache | None,
    *,
    version: str | None = None,
    day: str | None = None,
    tier: str | None = None,
) -> dict[str, Any]:
    win = resolve_window(cache, version=version, day=day)
    tier_value = b_tier(tier)
    key = f"mlol:overview:{win['version']}:{win['date']}:{tier_value}"
    data = cached(
        cache,
        key,
        lambda: stat.proxy(
            stat.ALIAS_MATCH_OVERVIEW,
            stat.overview_params(win["version"], win["date"], win["date"], tier_value),
        ),
    )
    row = stat.normalize_overview(data)
    if not row.get("totalGames"):
        raise NotFoundError(f"版本 {win['version']} 日期 {win['date']} 无对局统计（totalGames=0）")
    return _windowed(
        {
            "source": "mlol",
            "alias": stat.ALIAS_MATCH_OVERVIEW,
            "version": win["version"],
            "date": win["date"],
            "tier": tier_value,
            "overview": row,
        },
        win,
    )


def comps(
    cache: Cache | None,
    *,
    version: str | None = None,
    day: str | None = None,
    tier: str | None = None,
    limit: int | None = None,
    min_sample: int = 10,
) -> dict[str, Any]:
    win = resolve_window(cache, version=version, day=day)
    tier_value = b_tier(tier)
    sample = int(min_sample)
    key = f"mlol:comps:{win['version']}:{win['date']}:{tier_value}:{sample}"
    data = cached(
        cache,
        key,
        lambda: stat.proxy(
            stat.ALIAS_LINEUP_RANK,
            stat.lineup_rank_params(win["version"], win["date"], win["date"], tier_value, limit=100, min_sample=sample),
        ),
    )
    rows = stat.normalize_comps(data, index(cache))
    shown = _slice(rows, limit)
    return _windowed(
        {
            "source": "mlol",
            "alias": stat.ALIAS_LINEUP_RANK,
            "version": win["version"],
            "date": win["date"],
            "tier": tier_value,
            "minSampleSize": sample,
            "total": len(rows),
            "count": len(shown),
            "comps": shown,
        },
        win,
    )


def groups(
    cache: Cache | None,
    *,
    tier: str | None = None,
    limit: int | None = None,
    full: bool = False,
) -> dict[str, Any]:
    code = tier_part(tier)
    key = f"mlol:groups:{config.QUEUE_ID}:{code}"
    data = cached(
        cache,
        key,
        lambda: stat.proxy(
            stat.ALIAS_GROUP_LIST,
            stat.group_list_params(config.QUEUE_ID, code),
            version_id=stat.VERSION_GROUP,
        ),
        ttl=GROUP_TTL,
    )
    normalized = stat.normalize_group_list(data, index(cache))
    rows = normalized["groups"]
    cap = None if full else (limit if (limit or 0) > 0 else config.GROUP_LIMIT)
    shown = rows if cap is None else rows[:cap]
    payload: dict[str, Any] = {
        "source": "mlol",
        "alias": stat.ALIAS_GROUP_LIST,
        "tierPart": code,
        "tierLabel": config.TIER_LABELS.get(code, code),
        "dtstatdate": normalized["dtstatdate"],
        "period": normalized["period"],
        "full": bool(full),
        "totalGroups": len(rows),
        "count": len(shown),
        "truncated": len(shown) < len(rows),
        "groups": shown,
    }
    if full:
        payload["transfer"] = normalized["transfer"]
    return payload


def comp_detail(
    cache: Cache | None,
    *,
    champions: str | None = None,
    main_traits: str | None = None,
    carry: str | None = None,
    minors: str | None = None,
    tier: str | None = None,
    with_position: bool = False,
    queue: str | None = None,
) -> dict[str, Any]:
    provided = {
        "--champions (champion_content_id)": champions,
        "--traits (main_traits_id)": main_traits,
        "--carry (mc_champion_id)": carry,
        "--minors (minor_traits_id)": minors,
    }
    missing = [label for label, value in provided.items() if not str(value or "").strip()]
    if missing:
        raise ParamError(
            "缺少阵容详情必要参数: "
            + "、".join(missing)
            + "；可从 tft comps / tft groups 输出的 params 字段直接取这四项"
        )
    code = tier_part(tier)
    queue_id = str(queue or config.QUEUE_ID)
    params = stat.detail_params(
        champion_content_id=str(champions).strip(),
        main_traits_id=str(main_traits).strip(),
        mc_champion_id=str(carry).strip(),
        minor_traits_id=str(minors).strip(),
        queue=queue_id,
        tier_part=code,
    )
    key = "mlol:detail:" + "|".join(f"{k}={v}" for k, v in sorted(params.items()))
    data = cached(cache, key, lambda: stat.proxy(stat.ALIAS_ALL_DETAIL, params))
    idx = index(cache)
    detail = stat.normalize_detail(data, idx)
    found = bool(detail.get("id"))
    payload: dict[str, Any] = {
        "source": "mlol",
        "alias": stat.ALIAS_ALL_DETAIL,
        "params": params,
        "tierPart": code,
        "found": found,
        "detail": detail,
        "position": None,
    }
    if not found:
        payload["hint"] = "该参数组合在所选段位无统计样本；请核对四项参数与 --tier 是否与 tft comps 输出一致"
        return payload
    if with_position:
        pos_key = "mlol:position:" + "|".join(f"{k}={v}" for k, v in sorted(params.items()))
        pos_data = cached(cache, pos_key, lambda: stat.proxy(stat.ALIAS_POSITION, params))
        payload["position"] = stat.normalize_position(pos_data, idx)
    return payload


def _rank_key(prefix: str, win: dict[str, Any], tier_value: str) -> str:
    return f"mlol:{prefix}:{win['version']}:{win['date']}:{tier_value}"


def hero_stats(
    cache: Cache | None,
    *,
    version: str | None = None,
    day: str | None = None,
    tier: str | None = None,
    search: str | None = None,
    limit: int | None = None,
    with_trend: bool = True,
) -> dict[str, Any]:
    win = resolve_window(cache, version=version, day=day)
    tier_value = b_tier(tier)
    idx = index(cache)
    data = cached(
        cache,
        _rank_key("hero_rank", win, tier_value),
        lambda: stat.proxy(
            stat.ALIAS_HERO_RANK,
            stat.hero_rank_params(win["version"], win["date"], win["date"], tier_value, limit=100),
        ),
    )
    rows = stat.normalize_hero_rank(data, idx)
    matched = _filter_rows(rows, search)
    shown = _slice(matched, limit)
    payload: dict[str, Any] = _windowed(
        {
            "source": "mlol",
            "alias": stat.ALIAS_HERO_RANK,
            "version": win["version"],
            "date": win["date"],
            "tier": tier_value,
            "total": len(rows),
            "matched": len(matched),
            "count": len(shown),
            "rows": shown,
            "trend": None,
        },
        win,
    )
    if with_trend and search and len(matched) == 1:
        trend_id = str(matched[0].get("id") or "")
        payload["trend"] = _hero_trend(cache, trend_id, "255")
    return payload


def _hero_trend(cache: Cache | None, hero_id: str, code: str) -> dict[str, Any] | None:
    if not hero_id:
        return None
    key = f"mlol:hero_ranking:{code}"
    data = cached(
        cache,
        key,
        lambda: stat.proxy(stat.ALIAS_HERO_RANKING, stat.hero_ranking_params(tier_part=code)),
    )
    details = (data or {}).get("details") if isinstance(data, dict) else None
    for item in details or []:
        if not isinstance(item, dict):
            continue
        if str(item.get("hero_id") or "").upper() == hero_id.upper():
            return {
                "alias": stat.ALIAS_HERO_RANKING,
                "tierPart": code,
                "dtstatdate": (data or {}).get("dtstatdate"),
                "series": stat.normalize_hero_trend(item.get("list")),
            }
    return None


def equip_stats(
    cache: Cache | None,
    *,
    version: str | None = None,
    day: str | None = None,
    tier: str | None = None,
    search: str | None = None,
    limit: int | None = None,
    with_trend: bool = True,
) -> dict[str, Any]:
    win = resolve_window(cache, version=version, day=day)
    tier_value = b_tier(tier)
    idx = index(cache)
    data = cached(
        cache,
        _rank_key("equip_rank", win, tier_value),
        lambda: stat.proxy(
            stat.ALIAS_EQUIP_RANK,
            stat.equip_rank_params(win["version"], win["date"], win["date"], tier_value, limit=100),
        ),
    )
    rows = stat.normalize_equip_rank(data, idx)
    matched = _filter_rows(rows, search)
    shown = _slice(matched, limit)
    payload: dict[str, Any] = _windowed(
        {
            "source": "mlol",
            "alias": stat.ALIAS_EQUIP_RANK,
            "version": win["version"],
            "date": win["date"],
            "tier": tier_value,
            "total": len(rows),
            "matched": len(matched),
            "count": len(shown),
            "rows": shown,
            "trend": None,
        },
        win,
    )
    if with_trend and search and len(matched) == 1:
        payload["trend"] = _equip_trend(cache, str(matched[0].get("id") or ""), "255")
    return payload


def _equip_trend(cache: Cache | None, equip_id: str, code: str) -> dict[str, Any] | None:
    if not equip_id:
        return None
    key = f"mlol:equip_ranking:{code}"
    data = cached(
        cache,
        key,
        lambda: stat.proxy(stat.ALIAS_EQUIP_RANKING, stat.equip_ranking_params(tier_part=code)),
    )
    details = (data or {}).get("details") if isinstance(data, dict) else None
    for item in details or []:
        if not isinstance(item, dict):
            continue
        if str(item.get("equip_id") or "").upper() == equip_id.upper():
            return {
                "alias": stat.ALIAS_EQUIP_RANKING,
                "tierPart": code,
                "dtstatdate": (data or {}).get("dtstatdate"),
                "series": stat.normalize_equip_trend(item.get("list")),
            }
    return None


def trait_stats(
    cache: Cache | None,
    *,
    version: str | None = None,
    day: str | None = None,
    tier: str | None = None,
    search: str | None = None,
    limit: int | None = None,
) -> dict[str, Any]:
    win = resolve_window(cache, version=version, day=day)
    tier_value = b_tier(tier)
    idx = index(cache)
    data = cached(
        cache,
        _rank_key("trait_rank", win, tier_value),
        lambda: stat.proxy(
            stat.ALIAS_TRAIT_RANK,
            stat.trait_rank_params(win["version"], win["date"], win["date"], tier_value, limit=100),
        ),
    )
    rows = stat.normalize_trait_rank(data, idx)
    matched = _filter_rows(rows, search)
    shown = _slice(matched, limit)
    return _windowed(
        {
            "source": "mlol",
            "alias": stat.ALIAS_TRAIT_RANK,
            "version": win["version"],
            "date": win["date"],
            "tier": tier_value,
            "total": len(rows),
            "matched": len(matched),
            "count": len(shown),
            "rows": shown,
        },
        win,
    )


def augment_stats(
    cache: Cache | None,
    *,
    version: str | None = None,
    day: str | None = None,
    tier: str | None = None,
    limit: int | None = None,
) -> dict[str, Any]:
    win = resolve_window(cache, version=version, day=day)
    tier_value = b_tier(tier)
    data = cached(
        cache,
        _rank_key("augment_rank", win, tier_value),
        lambda: stat.proxy(
            stat.ALIAS_AUGMENT_RANK,
            stat.augment_rank_params(win["version"], win["date"], win["date"], tier_value, limit=100),
        ),
    )
    rows = _slice(data if isinstance(data, list) else [], limit)
    return _windowed(
        {
            "source": "mlol",
            "alias": stat.ALIAS_AUGMENT_RANK,
            "version": win["version"],
            "date": win["date"],
            "tier": tier_value,
            "rows": rows,
        },
        win,
    )


def _augment_state_path(base: Any, version: str, at: str) -> Path:
    text = f"{version}-{at}"
    safe = "".join(ch if (ch.isalnum() or ch in "-_.") else "_" for ch in text)
    return Path(base) / AUGMENT_STATE_DIR / f"{safe}.json"


def _augment_state_load(cache: Cache | None, version: str, at: str, *, refresh: bool) -> dict[str, Any]:
    fresh: dict[str, Any] = {"version": version, "date": at, "totalGames": None, "rows": {}, "updatedAt": 0.0}
    if cache is None or not cache.enabled or refresh:
        return fresh
    try:
        entry = json.loads(_augment_state_path(cache.dir, version, at).read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return fresh
    if not isinstance(entry, dict):
        return fresh
    try:
        age = time.time() - float(entry.get("updatedAt") or 0.0)
    except (TypeError, ValueError):
        return fresh
    if age < 0 or age > AUGMENT_TTL:
        return fresh
    rows = entry.get("rows")
    if not isinstance(rows, dict):
        return fresh
    baseline = entry.get("totalGames")
    return {
        "version": version,
        "date": at,
        "totalGames": baseline if isinstance(baseline, int) else None,
        "rows": {str(key): value for key, value in rows.items() if isinstance(value, dict)},
        "updatedAt": float(entry.get("updatedAt") or 0.0),
    }


def _augment_state_save(cache: Cache | None, state: dict[str, Any]) -> None:
    if cache is None or not cache.enabled:
        return
    path = _augment_state_path(cache.dir, state["version"], state["date"])
    tmp: Path | None = None
    try:
        path.parent.mkdir(parents=True, exist_ok=True)
        fd, name = tempfile.mkstemp(prefix=path.name + ".", suffix=".tmp", dir=str(path.parent))
        tmp = Path(name)
        state["updatedAt"] = time.time()
        with os.fdopen(fd, "w", encoding="utf-8") as handle:
            handle.write(json.dumps(state, ensure_ascii=False))
        os.replace(tmp, path)
    except OSError:
        if tmp is not None:
            try:
                tmp.unlink()
            except OSError:
                pass


def _augment_sort_key(row: dict[str, Any]) -> tuple[Any, ...]:
    rank = row.get("avg_rank")
    return (
        rank is None,
        float(rank) if rank is not None else 0.0,
        -(row.get("aug_s") or 0),
        str(row.get("augment_id") or ""),
    )


def augment_rank(
    cache: Cache | None,
    *,
    version: str | None = None,
    day: str | None = None,
    limit: int | None = None,
    refresh: bool = False,
    build: bool = True,
    progress: Callable[[int, int], None] | None = None,
) -> dict[str, Any]:
    win = resolve_window(cache, version=version, day=day)
    want_refresh = bool(refresh) or bool(cache is not None and cache.refresh)
    state = _augment_state_load(cache, win["version"], win["date"], refresh=want_refresh)
    augments = index(cache).augments()
    total = len(augments)
    if not total:
        raise NotFoundError("官方静态表里没有取到强化符文列表，无法自算强化符文排行")
    rows_by_key: dict[str, Any] = state["rows"]
    pending = [item for item in augments if item["key"] not in rows_by_key]
    resumed = total - len(pending)
    baseline = state.get("totalGames")
    if not build and (pending or not baseline):
        raise NotFoundError(
            f"强化符文排行尚未构建（已完成 {resumed}/{total}）："
            "请先在终端运行 tft augment 构建，首次约 9 分钟，带断点续跑；构建完成后本工具直接读缓存"
        )
    if not baseline:
        data = stat.proxy(
            stat.ALIAS_MATCH_OVERVIEW,
            stat.overview_params(win["version"], win["date"], win["date"], ""),
        )
        baseline = stat.normalize_overview(data).get("totalGames") or 0
        state["totalGames"] = baseline
    if not baseline:
        raise NotFoundError(f"版本 {win['version']} 日期 {win['date']} 无对局统计（totalGames=0）")
    if pending and progress is not None:
        progress(0, total)
    done = resumed
    try:
        for item in pending:
            key = item["key"]
            data = stat.proxy(
                stat.ALIAS_MATCH_OVERVIEW,
                stat.augment_overview_params(win["version"], win["date"], win["date"], key),
            )
            row = stat.normalize_overview(data)
            rows_by_key[key] = {
                "aug_s": int(row.get("totalGames") or 0),
                "top4Count": row.get("top4Count"),
                "top1Count": row.get("top1Count"),
                "avg_rank": row.get("avgRank"),
            }
            done += 1
            if progress is not None and (done % AUGMENT_PROGRESS_EVERY == 0 or done == total):
                progress(done, total)
            if done % AUGMENT_PERSIST_EVERY == 0:
                _augment_state_save(cache, state)
    finally:
        if pending and len(rows_by_key) > resumed:
            _augment_state_save(cache, state)
    rows: list[dict[str, Any]] = []
    for item in augments:
        raw = rows_by_key.get(item["key"])
        if not isinstance(raw, dict):
            continue
        aug_s = int(raw.get("aug_s") or 0)
        if aug_s <= 0:
            continue
        rows.append(
            {
                "augment_id": item["key"],
                "name": item.get("name") or item["key"],
                "rarity": item.get("rarity"),
                "icon": item.get("icon") or "",
                "aug_s": aug_s,
                "top4_rate": stat.rate(raw.get("top4Count"), aug_s),
                "top1_rate": stat.rate(raw.get("top1Count"), aug_s),
                "avg_rank": raw.get("avg_rank"),
                "aug_rate": stat.rate(aug_s, baseline),
            }
        )
    rows.sort(key=_augment_sort_key)
    shown = _slice(rows, limit)
    return _windowed(
        {
            "source": "mlol",
            "alias": stat.ALIAS_MATCH_OVERVIEW,
            "selfComputed": True,
            "kind": "augment",
            "version": win["version"],
            "date": win["date"],
            "totalGames": baseline,
            "scanned": total,
            "resumed": resumed,
            "total": len(rows),
            "count": len(shown),
            "rows": shown,
        },
        win,
    )


def static_list(
    cache: Cache | None,
    kind: str,
    *,
    search: str | None = None,
    limit: int | None = None,
) -> dict[str, Any]:
    name = (kind or "").strip().lower()
    if name not in STATIC_KINDS:
        raise ParamError(f"未知静态类别：{kind}；可选 {', '.join(STATIC_KINDS)}")
    idx = index(cache)
    fetch = {
        "champions": idx.champions,
        "equips": idx.equips,
        "hexes": idx.hexes,
        "traits": idx.traits,
    }[name]
    rows = fetch()
    matched = _filter_rows(rows, search)
    shown = _slice(matched, limit)
    return {
        "source": "gtimg",
        "kind": name,
        "total": len(rows),
        "matched": len(matched),
        "count": len(shown),
        "rows": shown,
    }
