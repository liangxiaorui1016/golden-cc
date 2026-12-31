"""jcc 命令行入口（Click）。"""

from __future__ import annotations

import functools
import json
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Callable

import click

from . import __version__, drawlog, service
from .cache import Cache
from .errors import JccError
from .formatting import fnum, fpct, render_table, short_text


@dataclass
class State:
    as_json: bool
    cache: Cache


def guard(fn):
    """把可预期错误转成统一输出与退出码 1。"""

    @functools.wraps(fn)
    def wrapper(*args: Any, **kwargs: Any):
        ctx = click.get_current_context()
        state: State = ctx.find_object(State)
        try:
            return fn(*args, **kwargs)
        except JccError as exc:
            if state.as_json:
                click.echo(json.dumps({"ok": False, "error": str(exc)}, ensure_ascii=False))
            else:
                click.echo(f"错误: {exc}", err=True)
            ctx.exit(1)

    return wrapper


def _emit(state: State, data: dict[str, Any], render: Callable[[dict[str, Any]], str]) -> None:
    if state.as_json:
        payload = {"ok": True}
        payload.update(data)
        click.echo(json.dumps(payload, ensure_ascii=False, indent=2))
    else:
        click.echo(render(data))


@click.group(
    context_settings={"help_option_names": ["-h", "--help"]},
    no_args_is_help=True,
)
@click.option("--json", "as_json", is_flag=True, help="以 JSON 输出（机器可读，全局选项放在子命令前）")
@click.option("--no-cache", is_flag=True, help="本次不读写本地缓存")
@click.option("--refresh", is_flag=True, help="忽略已有缓存，强制重新请求")
@click.option("--cache-ttl", type=int, default=3600, show_default=True, help="缓存有效期（秒）")
@click.version_option(__version__, "--version", prog_name="jcc")
@click.pass_context
def cli(ctx: click.Context, as_json: bool, no_cache: bool, refresh: bool, cache_ttl: int) -> None:
    """金铲铲之战（国服）数据 CLI / MCP：dataj 统计 + 腾讯官方公开源 + maomi 静态页。

    示例:
      jcc status
      jcc comps --limit 5
      jcc comp 150 --full
      jcc hero 娑娜 --limit 5
      jcc --json official lineups --limit 5
      jcc maomi comps --limit 5
    """
    ctx.obj = State(
        as_json=as_json,
        cache=Cache(ttl=cache_ttl, enabled=not no_cache, refresh=refresh),
    )


def _set_option(fn):
    return click.option(
        "--set",
        "set_id",
        type=int,
        default=None,
        metavar="N",
        help="赛季 setId（默认取环境变量 JCC_SET，否则 19）",
    )(fn)


# ---------------- status / info ----------------

def _render_status(data: dict[str, Any]) -> str:
    rows = []
    for s in data.get("sources", []):
        name = s.get("source")
        ok = "OK" if s.get("ok") else "失败"
        if name == "dataj":
            version = s.get("gameVersion") or "-"
            note = (
                f"{s.get('battleCount', '-')} 场 | {s.get('detail', '')}"
                if s.get("ok")
                else s.get("error", "")
            )
        elif name == "official":
            version = s.get("officialVersion") or "-"
            note = (
                f"{s.get('seasonName', '')} | {s.get('detail', '')}".strip(" |")
                if s.get("ok")
                else s.get("error", "")
            )
        else:
            version = "-"
            note = s.get("detail", "") if s.get("ok") else s.get("error", "")
        rows.append([name, ok, version, short_text(note, 70)])
    return render_table(["数据源", "状态", "版本", "说明"], rows)


@cli.command("status", help="探测三个数据源可用性与最新版本")
@click.pass_obj
@guard
def status_cmd(state: State) -> None:
    _emit(state, service.status(state.cache), _render_status)


@cli.command("info", help="显示工具版本与内置信息（不联网）")
@click.pass_obj
@guard
def info_cmd(state: State) -> None:
    _emit(state, service.infos(), lambda d: json.dumps(d, ensure_ascii=False, indent=2))


# ---------------- dataj: comps / comp ----------------

def _render_comps(data: dict[str, Any]) -> str:
    rows = []
    for c in data.get("comps", []):
        heroes = c.get("heroes") or []
        core = [
            h.get("heroName") or h.get("name") or ""
            for h in heroes
            if h.get("isCarry") or h.get("isCore")
        ]
        if not core:
            core = [h.get("heroName") or h.get("name") or "" for h in heroes[:3]]
        rows.append(
            [
                c.get("compId"),
                c.get("tier"),
                c.get("name"),
                ", ".join(x for x in core if x),
                fnum(c.get("avgPlacement")),
                fpct(c.get("top4Rate")),
                fpct(c.get("topRate")),
                fpct(c.get("pickRate")),
                c.get("sampleCount"),
            ]
        )
    header = (
        f"版本 {data.get('gameVersion')} | 共 {data.get('total')} 套，"
        f"匹配 {data.get('matched')}，显示 {data.get('count')} 套"
    )
    return header + "\n" + render_table(
        ["ID", "梯队", "阵容", "核心", "均排", "前四%", "登顶%", "出场%", "样本"], rows
    )


@cli.command("comps", help="阵容梯队（dataj /comp/rank）")
@_set_option
@click.option("--version", default=None, help="游戏版本（默认自动取最新）")
@click.option("--tier", default=None, help="按梯队过滤，如 S / A")
@click.option("--limit", type=int, default=20, show_default=True, help="最多显示条数")
@click.pass_obj
@guard
def comps_cmd(state: State, set_id: int | None, version: str | None, tier: str | None, limit: int) -> None:
    data = service.comps(state.cache, set_id=set_id, version=version, tier=tier, limit=limit)
    _emit(state, data, _render_comps)


def _fmt_value(value: Any) -> str:
    if isinstance(value, str):
        return value
    return json.dumps(value, ensure_ascii=False)


def _render_comp(data: dict[str, Any]) -> str:
    c = data.get("comp") or {}
    lines = [
        f"{c.get('name')}  (compId={c.get('compId')}, 梯队={c.get('tier') or '-'})",
        f"均排 {fnum(c.get('avgPlacement'))} | 前四 {fpct(c.get('top4Rate'))} | "
        f"登顶 {fpct(c.get('topRate'))} | 出场 {fpct(c.get('pickRate'))} | 样本 {c.get('sampleCount')}",
        f"阵容码: {c.get('gameCode') or '-'}",
        "",
        "英雄:",
    ]
    hero_name = {}
    for h in c.get("heroes") or []:
        hero_name[str(h.get("heroId"))] = h.get("heroName")
        role = ""
        if h.get("isCarry"):
            role = "主C"
        elif h.get("isSubCarry"):
            role = "副C"
        elif h.get("isCore"):
            role = "核心"
        lines.append(
            f"  - {h.get('heroName')}  {h.get('price')}费 {role}  站位 {h.get('position') or '-'}".rstrip()
        )
    traits = ", ".join(t.get("name", "") for t in (c.get("traits") or []))
    lines.append(f"羁绊: {traits or '-'}")
    equip_names = {
        str(e.get("equipId")): e.get("name", "") for e in (data.get("equipStats") or [])
    }
    by_hero: dict[str, list[str]] = {}
    for e in c.get("equips") or []:
        by_hero.setdefault(str(e.get("heroId")), []).append(str(e.get("equipId")))
    if by_hero:
        lines.append("装备:")
        for hid, ids in by_hero.items():
            names = [equip_names.get(i) or f"#{i}" for i in ids]
            lines.append(f"  - {hero_name.get(hid, hid)}: {', '.join(names)}")
    if c.get("conditions"):
        lines.append("条件: " + "; ".join(_fmt_value(x) for x in c["conditions"]))
    if data.get("hexStats"):
        lines.append("")
        lines.append("强化符文 (按出场率 Top 10):")
        hexes = sorted(data["hexStats"], key=lambda x: x.get("playRate") or 0, reverse=True)[:10]
        rows = [
            [
                h.get("name"),
                fnum(h.get("avgPlacement")),
                fpct(h.get("top4Rate")),
                fpct(h.get("topRate")),
                fpct(h.get("playRate")),
                h.get("sampleCount"),
                ",".join(h.get("rounds") or []),
            ]
            for h in hexes
        ]
        lines.append(render_table(["海克斯", "均排", "前四%", "登顶%", "出场%", "样本", "阶段"], rows))
    if data.get("equipStats"):
        lines.append("")
        lines.append("装备 (按出场率 Top 10):")
        equips = sorted(data["equipStats"], key=lambda x: x.get("playRate") or 0, reverse=True)[:10]
        rows = [
            [
                e.get("name"),
                e.get("type") or "-",
                fnum(e.get("avgPlacement")),
                fpct(e.get("top4Rate")),
                fpct(e.get("topRate")),
                fpct(e.get("playRate")),
                e.get("sampleCount"),
            ]
            for e in equips
        ]
        lines.append(render_table(["装备", "类型", "均排", "前四%", "登顶%", "出场%", "样本"], rows))
    if data.get("heroStats"):
        lines.append("")
        lines.append("阵容内英雄统计 (按出场率 Top 10):")
        heroes = sorted(data["heroStats"], key=lambda x: x.get("playRate") or 0, reverse=True)[:10]
        rows = [
            [
                h.get("heroName"),
                h.get("price"),
                fnum(h.get("avgPlacement")),
                fpct(h.get("top4Rate")),
                fpct(h.get("topRate")),
                fpct(h.get("playRate")),
                h.get("sampleCount"),
            ]
            for h in heroes
        ]
        lines.append(render_table(["英雄", "费用", "均排", "前四%", "登顶%", "出场%", "样本"], rows))
    trend = (data.get("trend") or {}).get("trend") or []
    if trend:
        last = trend[-1]
        lines.append("")
        lines.append(
            f"最新趋势 ({last.get('date')}): 均排 {fnum(last.get('avgPlacement'))} | "
            f"前四 {fpct(last.get('top4Rate'))} | 出场 {fpct(last.get('playRate'))} | 样本 {last.get('sampleCount')}"
        )
    builds = data.get("battleBuilds") or []
    if builds:
        lines.append("")
        lines.append("人口构筑 (battle-builds):")
        rows = []
        for group in builds[:6]:
            items = group.get("builds") or []
            top = items[0] if items else {}
            rows.append(
                [
                    group.get("peopleNum"),
                    len(items),
                    top.get("sampleCount"),
                    fpct(top.get("winRate")),
                    top.get("buildKey"),
                ]
            )
        lines.append(render_table(["人口", "构筑数", "最大样本", "胜率", "buildKey"], rows))
    return "\n".join(lines)


@cli.command("comp", help="单套阵容详情（加 --full 拉取统计明细/走势/构筑）")
@click.argument("comp_id")
@_set_option
@click.option("--version", default=None, help="游戏版本（默认自动取最新）")
@click.option("--full", is_flag=True, help="附带英雄/海克斯/装备统计、走势、人口构筑")
@click.pass_obj
@guard
def comp_cmd(
    state: State, comp_id: str, set_id: int | None, version: str | None, full: bool
) -> None:
    data = service.comp(state.cache, comp_id, set_id=set_id, version=version, full=full)
    _emit(state, data, _render_comp)


# ---------------- dataj: 统计页 ----------------

def _render_stats(data: dict[str, Any]) -> str:
    kind = data.get("kind")
    rows = []
    for r in data.get("rows", []):
        if kind == "hero":
            equips = ", ".join(e.get("name", "") for e in (r.get("recommendedEquips") or [])[:3])
            note = f"{r.get('price')}费" + (f" | {equips}" if equips else "")
        elif kind == "equip":
            note = ", ".join(h.get("name", "") for h in (r.get("recommendedHeroes") or [])[:3])
        elif kind == "hex":
            note = "阶段: " + ",".join(r.get("rounds") or [])
        else:
            note = f"traitId={r.get('traitId')}" if r.get("traitId") else ""
        rows.append(
            [
                r.get("name"),
                fnum(r.get("avgPlacement")),
                fpct(r.get("top4Rate")),
                fpct(r.get("topRate")),
                fpct(r.get("playRate")),
                r.get("sampleCount"),
                note,
            ]
        )
    header = (
        f"{kind} 统计 | 版本 {data.get('gameVersion')} | 共 {data.get('total')} 条，"
        f"显示 {data.get('count')} 条"
    )
    return header + "\n" + render_table(
        ["名称", "均排", "前四%", "登顶%", "出场%", "样本", "备注"], rows
    )


def _stats_command(kind: str, label: str):
    @cli.command(kind, help=f"{label}统计（dataj /{kind}）")
    @click.argument("query", required=False)
    @_set_option
    @click.option("--version", default=None, help="游戏版本（默认自动取最新）")
    @click.option(
        "--sort",
        default=None,
        help="排序字段：avgPlacement(默认)/top4Rate/topRate/playRate/sampleCount/name",
    )
    @click.option("--limit", type=int, default=20, show_default=True, help="最多显示条数")
    @click.pass_obj
    @guard
    def _cmd(
        state: State,
        query: str | None,
        set_id: int | None,
        version: str | None,
        sort: str | None,
        limit: int,
    ) -> None:
        data = service.stats(
            state.cache,
            kind,
            set_id=set_id,
            version=version,
            search=query,
            sort=sort,
            limit=limit,
        )
        _emit(state, data, _render_stats)

    return _cmd


_stats_command("hero", "英雄")
_stats_command("equip", "装备")
_stats_command("hex", "海克斯/强化符文")
_stats_command("trait", "羁绊")


# ---------------- dataj: 检索器 ----------------

def _render_explorer(data: dict[str, Any]) -> str:
    ov = data.get("overview") or {}
    lines = [
        f"样本 {ov.get('battleCount', '-')} | 均排 {fnum(ov.get('avgPlacement'))} | "
        f"前四 {fpct(ov.get('top4Rate'))} | 登顶 {fpct(ov.get('topRate'))}",
        f"阵容 {len(data.get('comps') or [])} | 英雄 {len(data.get('heroes') or [])} | "
        f"羁绊 {len(data.get('traits') or [])} | 装备 {len(data.get('equips') or [])} | "
        f"海克斯 {len(data.get('hexes') or [])}",
        "",
    ]
    comps = sorted(
        data.get("comps") or [],
        key=lambda c: (c.get("avgPlacement") is None, c.get("avgPlacement") or 99),
    )[:10]
    rows = [
        [
            c.get("compId"),
            c.get("tier"),
            c.get("name"),
            fnum(c.get("avgPlacement")),
            fpct(c.get("top4Rate")),
            fpct(c.get("topRate")),
            fpct(c.get("pickRate")),
            c.get("sampleCount"),
        ]
        for c in comps
    ]
    lines.append(render_table(["ID", "梯队", "阵容", "均排", "前四%", "登顶%", "出场%", "样本"], rows))
    return "\n".join(lines)


@cli.command("explorer", help="数据检索器：按英雄/装备/羁绊/海克斯组合过滤")
@click.option("--hero", "heroes", multiple=True, help="英雄名或 ID，可重复")
@click.option("--equip", "equips", multiple=True, help="装备名或 ID，可重复")
@click.option("--trait", "traits", multiple=True, help="羁绊名或 ID，可重复")
@click.option("--hex", "hexes", multiple=True, help="海克斯名或 ID，可重复")
@_set_option
@click.option("--version", default=None, help="游戏版本（默认自动取最新）")
@click.pass_obj
@guard
def explorer_cmd(
    state: State,
    heroes: tuple[str, ...],
    equips: tuple[str, ...],
    traits: tuple[str, ...],
    hexes: tuple[str, ...],
    set_id: int | None,
    version: str | None,
) -> None:
    data = service.explorer(
        state.cache,
        set_id=set_id,
        version=version,
        heroes=heroes,
        equips=equips,
        traits=traits,
        hexes=hexes,
    )
    _emit(state, data, _render_explorer)


# ---------------- 官方公开源 ----------------

@cli.group("official", help="腾讯官方公开源：赛季/阵容库/公告/资料")
def official_group() -> None:
    pass


def _render_official_season(data: dict[str, Any]) -> str:
    rows = [
        ["模式 mode", data.get("mode")],
        ["赛季 season", data.get("season")],
        ["资料 id", data.get("id")],
        ["渠道 channel", data.get("channel")],
        ["最新官方版本", data.get("officialVersion")],
        ["赛季名", data.get("seasonName")],
        ["版本生效日", data.get("version_start_time")],
        ["官方阵容库", data.get("lineupUrl")],
    ]
    for kind, url in (data.get("urls") or {}).items():
        rows.append([f"{kind} 数据", url])
    return render_table(["字段", "值"], rows)


@official_group.command("season", help="当前赛季/最新官方版本/数据地址")
@click.pass_obj
@guard
def official_season_cmd(state: State) -> None:
    _emit(state, service.official_season(state.cache), _render_official_season)


def _render_official_lineups(data: dict[str, Any]) -> str:
    rows = [
        [
            i.get("id"),
            short_text(i.get("name"), 36),
            i.get("author"),
            i.get("rel_time"),
            i.get("shareCode") or "-",
        ]
        for i in data.get("items", [])
    ]
    header = (
        f"共 {data.get('total')} 套（匹配 {data.get('matched')}，显示 {data.get('count')}） | "
        f"更新 {data.get('time')}"
    )
    return header + "\n" + render_table(["ID", "阵容", "作者", "发布时间", "阵容码"], rows)


@official_group.command("lineups", help="官方阵容库列表")
@click.option("--search", default=None, help="按名称包含过滤")
@click.option("--share-code-only", is_flag=True, help="只要带掌盟 shareCode 的")
@click.option("--limit", type=int, default=20, show_default=True, help="最多显示条数")
@click.pass_obj
@guard
def official_lineups_cmd(
    state: State, search: str | None, share_code_only: bool, limit: int
) -> None:
    data = service.official_lineups(
        state.cache, search=search, share_code_only=share_code_only, limit=limit
    )
    _emit(state, data, _render_official_lineups)


def _render_official_lineup(data: dict[str, Any]) -> str:
    it = data.get("lineup") or {}
    d = it.get("detail") or {}
    lines = [
        f"#{it.get('id')} {it.get('name')}",
        f"作者ID {it.get('author')} | 发布 {it.get('rel_time')} | 点赞 {it.get('like')} | "
        f"shareCode {it.get('shareCode') or '-'}",
    ]
    for key, label in (
        ("early_info", "前期"),
        ("d_time", "D牌时机"),
        ("location_info", "站位"),
        ("equipment_info", "装备"),
        ("hex_info", "海克斯"),
        ("enemy_info", "对位"),
    ):
        if d.get(key):
            lines.append(f"{label}: {d.get(key)}")
    for key in (
        "hero_location",
        "hero_replace",
        "levelMap",
        "hexbuff",
        "task_list",
        "card_list",
    ):
        if d.get(key) not in (None, "", [], {}):
            lines.append(f"{key}: {_fmt_value(d[key])}")
    return "\n".join(lines)


@official_group.command("lineup", help="官方阵容详情")
@click.argument("lineup_id")
@click.pass_obj
@guard
def official_lineup_cmd(state: State, lineup_id: str) -> None:
    _emit(state, service.official_lineup(state.cache, lineup_id), _render_official_lineup)


def _render_official_news(data: dict[str, Any]) -> str:
    rows = [
        [
            i.get("id"),
            short_text(i.get("title"), 54),
            i.get("author"),
            i.get("publishTime") or i.get("created"),
        ]
        for i in data.get("items", [])
    ]
    header = (
        f"公告总数 {data.get('total')} | 显示 {len(data.get('items', []))} 条"
        f"（start={data.get('start')} limit={data.get('limit')}）"
    )
    return header + "\n" + render_table(["ID", "标题", "作者", "发布时间"], rows)


@official_group.command("news", help="官方公告列表")
@click.option("--start", type=int, default=0, show_default=True, help="起始偏移")
@click.option("--limit", type=int, default=10, show_default=True, help="条数")
@click.pass_obj
@guard
def official_news_cmd(state: State, start: int, limit: int) -> None:
    _emit(state, service.official_news(state.cache, start=start, limit=limit), _render_official_news)


def _render_official_news_detail(data: dict[str, Any]) -> str:
    lines = [
        f"{data.get('title')}",
        f"作者 {data.get('author')} | 时间 {data.get('publishTime') or data.get('created')}",
        "",
        data.get("text") or "",
    ]
    return "\n".join(lines)


@official_group.command("news-detail", help="官方公告正文（纯文本）")
@click.argument("doc_id")
@click.pass_obj
@guard
def official_news_detail_cmd(state: State, doc_id: str) -> None:
    _emit(state, service.official_news_detail(state.cache, doc_id), _render_official_news_detail)


def _render_official_data(data: dict[str, Any]) -> str:
    rows = []
    for it in data.get("items", []):
        extra = ""
        for key in ("price", "level", "cost"):
            if it.get(key) not in (None, ""):
                extra = f"{key}={it.get(key)}"
                break
        desc = (
            it.get("skillDesc")
            or it.get("desc")
            or it.get("descText")
            or it.get("basicDesc")
            or it.get("skillName")
            or ""
        )
        rows.append([it.get("id", ""), it.get("name", ""), extra, short_text(desc, 60)])
    header = (
        f"官方版本 {data.get('officialVersion')} | 共 {data.get('total')} 条"
        f"（匹配 {data.get('matched')}，显示 {data.get('count')}）"
    )
    return header + "\n" + render_table(["ID", "名称", "补充", "描述"], rows)


@official_group.command("data", help="官方资料原始数据：champions/items/augments/traits")
@click.argument("kind", type=click.Choice(["champions", "items", "augments", "traits"]))
@click.argument("query", required=False)
@click.option("--limit", type=int, default=20, show_default=True, help="最多显示条数")
@click.pass_obj
@guard
def official_data_cmd(state: State, kind: str, query: str | None, limit: int) -> None:
    data = service.official_data(state.cache, kind, search=query, limit=limit)
    _emit(state, data, _render_official_data)


# ---------------- maomi 静态页 ----------------

@cli.group("maomi", help="maomitft.com 静态页（仅 /jcc/，遵守 robots）")
def maomi_group() -> None:
    pass


def _render_maomi_comps(data: dict[str, Any]) -> str:
    rows = [
        [
            c.get("tier"),
            c.get("name"),
            fnum(c.get("avgPlacement")),
            fpct(c.get("top4Rate")),
            fpct(c.get("topRate")),
            fpct(c.get("pickRate")),
            c.get("core"),
        ]
        for c in data.get("comps", [])
    ]
    header = (
        f"共 {data.get('total')} 套（匹配 {data.get('matched')}，显示 {data.get('count')}） | "
        "来源 maomitft.com/jcc 静态页"
    )
    return header + "\n" + render_table(
        ["梯队", "阵容", "均排", "前四%", "登顶%", "出场%", "核心"], rows
    )


@maomi_group.command("comps", help="maomi 静态阵容表")
@click.option("--tier", default=None, help="按梯队过滤，如 T0")
@click.option("--search", default=None, help="按名称包含过滤")
@click.option("--limit", type=int, default=20, show_default=True, help="最多显示条数")
@click.pass_obj
@guard
def maomi_comps_cmd(
    state: State, tier: str | None, search: str | None, limit: int
) -> None:
    data = service.maomi_comps(state.cache, tier=tier, search=search, limit=limit)
    _emit(state, data, _render_maomi_comps)


def _render_maomi_updates(data: dict[str, Any]) -> str:
    rows = [[i.get("slug"), i.get("title")] for i in data.get("items", [])]
    return f"共 {data.get('count')} 条\n" + render_table(["slug", "标题"], rows)


@maomi_group.command("updates", help="maomi 更新公告索引")
@click.pass_obj
@guard
def maomi_updates_cmd(state: State) -> None:
    _emit(state, service.maomi_updates(state.cache), _render_maomi_updates)


def _render_maomi_update(data: dict[str, Any]) -> str:
    return f"{data.get('title')}\n{data.get('url')}\n\n{data.get('text') or ''}"


@maomi_group.command("update", help="maomi 更新公告正文（slug，如 19-2d）")
@click.argument("slug")
@click.pass_obj
@guard
def maomi_update_cmd(state: State, slug: str) -> None:
    _emit(state, service.maomi_update(state.cache, slug), _render_maomi_update)


# ---------------- 抽卡概率计算器 ----------------

def _parse_pairs(text: str | None) -> dict[int, int] | None:
    if not text:
        return None
    result: dict[int, int] = {}
    for part in text.replace("，", ",").split(","):
        part = part.strip()
        if not part:
            continue
        cost, _, value = part.replace("：", ":").partition(":")
        result[int(cost)] = int(value)
    return result


def _odds_row(level: int, text: str) -> dict[int, tuple[int, int, int, int, int]]:
    from .odds import _row

    parts = [p.strip() for p in text.replace("，", ",").split(",") if p.strip()]
    return {level: _row(parts, "费用概率")}


def _render_odds(data: dict[str, Any]) -> str:
    lines = [
        f"等级 {data.get('level')} · 当前商店 {data.get('shopSize')} 格 · 刷新费用 {data.get('rollCost')} 金",
        "",
    ]
    targets = data.get("targets") or []
    remaining = sum(int(item.get("remaining") or 0) for item in targets)
    detail = "、".join(
        f"{item.get('name')}（{item.get('cost')}费，剩余 {item.get('remaining')}）" for item in targets
    )
    lines.append(f"目标剩余 {remaining} 张：{detail}")
    lines.append(f"当前商店至少出 1 张：{fpct((data.get('shopHitProbability') or 0) * 100, 2)}")
    lines.append(f"刷新 1 次至少出 1 张：{fpct((data.get('refreshHitProbability') or 0) * 100, 2)}")
    rolls = data.get("rolls") or 1
    lines.append(f"刷新 {rolls} 次至少出 1 张：{fpct((data.get('rollsHitProbability') or 0) * 100, 2)}")
    lines.append(f"期望刷新次数：{fnum(data.get('expectedRolls'), 1)} 次")
    lines.append(f"期望金币：{fnum(data.get('expectedGold'), 1)} 金")
    if data.get("gold") is not None:
        lines.append(
            f"当前金币 {data.get('gold')} 可刷新 {data.get('maxRollsWithGold')} 次，"
            f"期间至少出 1 张：{fpct((data.get('goldRollsHitProbability') or 0) * 100, 2)}"
        )
    odds = data.get("levelOdds") or {}
    if odds:
        lines.append("等级费用概率：" + "/".join(f"{cost}费 {odds.get(str(cost), 0)}%" for cost in (1, 2, 3, 4, 5)))
    assumptions = data.get("assumptions") or {}
    pool = assumptions.get("poolBase") or {}
    counts = assumptions.get("heroCounts") or {}
    if pool:
        lines.append(
            "牌池假设：每英雄 "
            + "/".join(str(pool.get(str(c), "-")) for c in (1, 2, 3, 4, 5))
            + "；英雄数 "
            + "/".join(str(counts.get(str(c), "-")) for c in (1, 2, 3, 4, 5))
        )
    note = assumptions.get("note")
    if note:
        lines.append(note)
    return "\n".join(lines)


@cli.command("odds", help="抽卡概率计算器（纯数学，不读取游戏）：当前商店/刷新 N 次命中率、期望刷新与金币")
@click.option("--level", type=int, required=True, help="等级 1–10")
@click.option(
    "--target",
    "targets",
    multiple=True,
    required=True,
    help="目标：名称:费用[:已移除张数]，如 娑娜:5:2；也可 费用:已移除",
)
@click.option("--gold", type=int, default=None, help="当前金币（可选）")
@click.option("--rolls", type=int, default=1, show_default=True, help="刷新次数")
@click.option("--roll-cost", type=int, default=2, show_default=True, help="每次刷新金币")
@click.option("--shop-size", type=int, default=5, show_default=True, help="商店格数")
@click.option("--pool", "pool_text", default=None, help="每英雄牌池基数：30,25,18,10,9")
@click.option("--counts", "counts_text", default=None, help="各费英雄数：15,18,16,22,19")
@click.option("--pool-removed", default=None, help="其他英雄已移除张数：1:0,2:0")
@click.option("--odds", "odds_text", default=None, help="覆盖本等级费用概率：19,30,35,15,1")
@click.pass_obj
@guard
def odds_cmd(
    state: State,
    level: int,
    targets: tuple[str, ...],
    gold: int | None,
    rolls: int,
    roll_cost: int,
    shop_size: int,
    pool_text: str | None,
    counts_text: str | None,
    pool_removed: str | None,
    odds_text: str | None,
) -> None:
    from .odds import parse_cost_list

    data = service.odds(
        state.cache,
        level,
        list(targets),
        gold=gold,
        rolls=rolls,
        roll_cost=roll_cost,
        shop_size=shop_size,
        pool_base=parse_cost_list(pool_text, label="牌池基数") if pool_text else None,
        hero_counts=parse_cost_list(counts_text, label="英雄数") if counts_text else None,
        pool_removed=_parse_pairs(pool_removed),
        level_odds=_odds_row(level, odds_text) if odds_text else None,
    )
    _emit(state, data, _render_odds)


# ---------------- 版本变动 ----------------


def _change_source_text(item: dict[str, Any]) -> str:
    parts: list[str] = []
    for source in item.get("sources") or []:
        if source.get("kind") == "announcement":
            label = source.get("versionLabel") or ""
            text = "公告"
            if label:
                text += f" {label}"
            if source.get("announcementId"):
                text += f" #{source.get('announcementId')}"
            if source.get("date"):
                text += f" · {source.get('date')}"
            parts.append(text)
        elif source.get("kind") == "versionData":
            text = f"版本数据 {source.get('file') or ''}".strip()
            if source.get("version"):
                text += f" · {source.get('version')}"
            if source.get("date"):
                text += f" · {source.get('date')}"
            parts.append(text)
    return "；".join(parts)


def _render_changes(data: dict[str, Any]) -> str:
    from .changes import CATEGORIES, CHANGE_LABELS, DIRECTION_LABELS

    frm = data.get("from") or {}
    to = data.get("to") or {}
    lines = [
        f"版本变动 {frm.get('version')} → {to.get('version')}  "
        f"（{to.get('seasonName') or to.get('season') or '-'} · "
        f"{frm.get('startDate') or '-'} → {to.get('startDate') or '-'}）"
    ]
    announcement = to.get("announcement") or {}
    if announcement:
        label = announcement.get("label") or ""
        lines.append(
            f"公告：{label + ' ' if label else ''}{announcement.get('title') or ''}  "
            f"({announcement.get('date') or '-'}, id={announcement.get('id') or '-'})"
        )
    else:
        lines.append("公告：未找到对应的官方更新公告（仅比较官方版本数据）")
    summary = data.get("summary") or {}
    lines.append(
        f"共 {summary.get('total', 0)} 条：新增 {summary.get('added', 0)} · "
        f"移除 {summary.get('removed', 0)} · 数值调整 {summary.get('adjusted', 0)} · "
        f"待确认 {summary.get('pending', 0)} · 方向待确认 {summary.get('directionPending', 0)}"
    )
    groups = data.get("groups") or {}
    for category, label in CATEGORIES:
        group = groups.get(category) or {}
        if not any(group.get(key) for key in ("added", "removed", "adjusted")):
            continue
        lines.append("")
        lines.append(f"【{label}】")
        for change in ("added", "removed", "adjusted"):
            entries = group.get(change) or []
            if not entries:
                continue
            lines.append(f"{CHANGE_LABELS[change]}（{len(entries)}）")
            for item in entries:
                tags: list[str] = []
                if change == "adjusted":
                    tags.append(DIRECTION_LABELS.get(item.get("direction"), "方向待确认"))
                if item.get("confidence") == "pending":
                    tags.append("待确认")
                suffix = f" [{' · '.join(tags)}]" if tags else ""
                lines.append(f"  - {item.get('name')}{suffix}")
                for change_item in item.get("changes") or []:
                    text = short_text(change_item.get("text"), 240)
                    if text:
                        lines.append(f"      {text}")
                source_text = _change_source_text(item)
                if source_text:
                    lines.append(f"      来源：{source_text}")
    if not data.get("items"):
        lines.append("")
        lines.append("没有匹配的变更。")
    warnings = data.get("warnings") or []
    if warnings:
        lines.append("")
        lines.append("解析提示：")
        for warning in warnings:
            lines.append(f"  - {warning}")
    notes = data.get("notes") or []
    if notes:
        lines.append("")
        for note in notes:
            lines.append(f"* {note}")
    return "\n".join(lines)


@cli.command(
    "changes",
    help=(
        "两个官方版本之间的结构化变动：新增/移除/数值调整（不做解读、摘要或玩法建议）。"
        "省略版本时比较当前官方版本与上一版本；只给一个版本时视为 TO。"
    ),
)
@click.argument("from_version", metavar="[FROM]", required=False)
@click.argument("to_version", metavar="[TO]", required=False)
@click.option(
    "--category",
    "categories",
    multiple=True,
    type=click.Choice(["hero", "equip", "trait", "augment", "mechanic"]),
    help="筛选类别（英雄/装备/羁绊/海克斯/机制），可重复",
)
@click.option("--keyword", default=None, help="按名称或调整内容包含过滤")
@click.option(
    "--only",
    type=click.Choice(["buff", "nerf"]),
    default=None,
    help="仅看增强或削弱（按属性语义与数值方向判定，方向不明的条目不计入）",
)
@click.pass_obj
@guard
def changes_cmd(
    state: State,
    from_version: str | None,
    to_version: str | None,
    categories: tuple[str, ...],
    keyword: str | None,
    only: str | None,
) -> None:
    if from_version and not to_version:
        # `jcc changes 19.2d`：单个版本视为目标版本。
        from_version, to_version = None, from_version
    data = service.changes(
        state.cache,
        from_version=from_version,
        to_version=to_version,
        categories=categories or None,
        keyword=keyword,
        only=only,
    )
    _emit(state, data, _render_changes)
# ---------------- 抽牌日志 / 探索性统计（只读） ----------------

@cli.group(
    "draw-log",
    help="抽牌研究日志：手动记录/CSV 导入商店序列；只读统计检验，不预测下一刷",
)
def draw_log_group() -> None:
    pass


def _draw_store(file_: str | None) -> Path:
    return Path(file_) if file_ else drawlog.default_store_path()


def _render_draw_add(data: dict[str, Any]) -> str:
    record = data.get("record") or {}
    slots = "|".join(
        f"{slot.get('name') or '?'}:{slot.get('cost')}" for slot in record.get("slots", [])
    )
    return (
        f"已记录 {record.get('session')} #{record.get('seq')} 等级{record.get('level')}：{slots}\n"
        f"来源 {record.get('source')} | 时间 {record.get('recordedAt') or '-'} | 文件 {data.get('file')}"
    )


@draw_log_group.command("add", help="手动追加一条商店记录（5 格，带来源/时间）；只写本地 JSONL")
@click.option("--file", "file_", default=None, help="JSONL 数据文件；默认 JCC_DRAW_LOG 或 %LOCALAPPDATA%/jcc-cli/draw-log.jsonl")
@click.option("--session", required=True, help="会话 ID（同一局/同一段连续刷新）")
@click.option("--level", type=int, required=True, help="当前等级 1–10")
@click.option("--slots", required=True, help='5 格商店，如 "娑娜:5|盖伦:1|..."；也可只写费用 "4|2|..."')
@click.option("--seq", type=int, default=None, help="商店序号（默认按会话自动递增）")
@click.option("--source", type=click.Choice(drawlog.SOURCES), default="manual", show_default=True, help="采集来源")
@click.option("--recorded-at", default=None, help="采集时间（ISO8601，默认当前时间）")
@click.option("--evidence", default=None, help="截图/证据路径或标识（可选）")
@click.option("--notes", default=None, help="备注（可选）")
@click.option("--set-id", type=int, default=None, help="赛季 setId（可选）")
@click.option("--game-version", default=None, help="游戏版本（可选）")
@click.pass_obj
@guard
def draw_log_add_cmd(
    state: State,
    file_: str | None,
    session: str,
    level: int,
    slots: str,
    seq: int | None,
    source: str,
    recorded_at: str | None,
    evidence: str | None,
    notes: str | None,
    set_id: int | None,
    game_version: str | None,
) -> None:
    path = _draw_store(file_)
    record = drawlog.add_record(
        path,
        session=session,
        level=level,
        slots=slots,
        seq=seq,
        source=source,
        recorded_at=recorded_at,
        evidence=evidence,
        notes=notes,
        set_id=set_id,
        game_version=game_version,
    )
    _emit(state, {"file": str(path), "record": record}, _render_draw_add)


def _render_draw_import(data: dict[str, Any]) -> str:
    sessions = "、".join(data.get("sessions") or []) or "-"
    return (
        f"已导入 {data.get('imported')} 条（会话：{sessions}）\n"
        f"CSV {data.get('csv')} → {data.get('store')}"
    )


@draw_log_group.command("import", help="导入 CSV 到 JSONL 存储（拒绝重复 session+seq）；不改 CSV")
@click.argument("csv_path", type=click.Path(exists=True, dir_okay=False))
@click.option("--file", "file_", default=None, help="JSONL 数据文件；默认 JCC_DRAW_LOG 或 %LOCALAPPDATA%/jcc-cli/draw-log.jsonl")
@click.option(
    "--source",
    "source_default",
    type=click.Choice(drawlog.SOURCES),
    default="csv",
    show_default=True,
    help="CSV 行未写 source 列时使用的来源",
)
@click.pass_obj
@guard
def draw_log_import_cmd(state: State, csv_path: str, file_: str | None, source_default: str) -> None:
    path = _draw_store(file_)
    data = drawlog.import_csv(csv_path, path, source_default=source_default)
    _emit(state, data, _render_draw_import)


def _fmt_p(value: Any) -> str:
    if value is None:
        return "-"
    try:
        return f"{float(value):.4g}"
    except (TypeError, ValueError):
        return str(value)


def _fmt_rate(interval: Any) -> str:
    if not isinstance(interval, dict) or interval.get("point") is None:
        return "-"
    point = interval.get("point")
    low = interval.get("low")
    high = interval.get("high")
    return f"{point * 100:.2f}% [{low * 100:.2f}, {high * 100:.2f}]"


def _render_draw_analyze(data: dict[str, Any]) -> str:
    evidence = data.get("evidence") or {}
    sample = data.get("sample") or {}
    conclusion = data.get("conclusion") or {}
    lines = [
        f"文件 {data.get('file') or '-'}",
        f"证据状态 {evidence.get('status')} | 来源 {evidence.get('sources') or {}} | 合成={evidence.get('synthetic')}",
        f"事件 {((data.get('event') or {}).get('label'))} | 样本 {sample.get('shops')} 店 / "
        f"{sample.get('slots')} 格 / {sample.get('sessions')} 会话 | 等级 {sample.get('levels')} | "
        f"focusLevel {sample.get('focusLevel')} | 转移 {sample.get('transitions')} | 命中 {sample.get('hits')}",
        f"提示：{data.get('disclaimer')}",
        "",
    ]
    tests = data.get("tests") or {}
    cost_dist = tests.get("costDistribution") or {}
    cost_rows = []
    for item in cost_dist.get("perLevel", []):
        observed = item.get("observedRate") or {}
        expected = item.get("expectedRate") or {}
        cost_rows.append(
            [
                item.get("level"),
                item.get("shops"),
                f"{observed.get('4', 0) * 100:.2f}% / {expected.get('4', 0) * 100:.1f}%"
                if item.get("testable")
                else "-",
                _fmt_p(item.get("pValue")),
                _fmt_p(item.get("adjustedP")),
                "-" if item.get("testable") else item.get("reason", "不可检验"),
            ]
        )
    if cost_rows:
        lines.append("费用分布 vs 等级概率模型（4 费实际 / 期望，其余见 JSON）：")
        lines.append(render_table(["等级", "店数", "4费实际/期望", "p", "Holm p", "备注"], cost_rows))
        combined = cost_dist.get("combinedStratified") or {}
        lines.append(
            f"分层合并卡方：chi2={fnum(combined.get('chi2'), 2)} df={combined.get('df')} "
            f"p={_fmt_p(combined.get('pValue'))} Holm p={_fmt_p(combined.get('adjustedP'))}"
        )
    calibration = tests.get("modelCalibration") or {}
    if calibration.get("testable"):
        lines.append(
            f"事件命中率 vs 模型：实际 {calibration.get('observedRate') * 100:.2f}% "
            f"[{calibration.get('observedCI', {}).get('low', 0) * 100:.2f}, "
            f"{calibration.get('observedCI', {}).get('high', 0) * 100:.2f}] / 期望 "
            f"{calibration.get('expectedRate') * 100:.2f}% | p={_fmt_p(calibration.get('pValue'))} "
            f"Holm p={_fmt_p(calibration.get('adjustedP'))}"
        )
    slot = tests.get("slotPosition") or {}
    if slot.get("testable"):
        lines.append(
            f"槽位×费用关联（focusLevel {slot.get('level')}）：p={_fmt_p(slot.get('pValue'))} "
            f"Holm p={_fmt_p(slot.get('adjustedP'))} valid={slot.get('validApproximation')}"
        )
    sequence = tests.get("sequence") or {}
    lag = sequence.get("lagAutocorrelation") or {}
    lines.append("")
    if lag.get("testable"):
        lag_rows = [
            [item.get("lag"), fnum(item.get("r"), 3), item.get("nPairs"), _fmt_p(item.get("pValue"))]
            for item in lag.get("lags", [])
        ]
        lines.append(
            f"序列：lag1..{len(lag.get('lags', []))} 自相关（focusLevel {sequence.get('focusLevel')}，"
            f"置换 {lag.get('permutations')} 次，最大 |r|={fnum(lag.get('maxAbsR'), 3)}，max-stat p={_fmt_p(lag.get('maxStatP'))}，"
            f"Holm p={_fmt_p(lag.get('adjustedP'))}）"
        )
        lines.append(render_table(["lag", "r", "配对数", "置换 p"], lag_rows))
    else:
        lines.append(f"序列：自相关不可检验（{lag.get('reason', '-')}）")
    conditional = sequence.get("hitToNextHit") or {}
    if conditional.get("testable"):
        diff = conditional.get("difference") or {}
        lines.append(
            f"上一店命中→下一店命中：{_fmt_rate(conditional.get('pNextGivenPrevHit'))} vs "
            f"{_fmt_rate(conditional.get('pNextGivenPrevNoHit'))}，差 {diff.get('difference', 0) * 100:.2f}% "
            f"[{diff.get('low', 0) * 100:.2f}, {diff.get('high', 0) * 100:.2f}]，Fisher p={_fmt_p(conditional.get('pValue'))} "
            f"Holm p={_fmt_p(conditional.get('adjustedP'))}"
        )
    conditional_intensity = sequence.get("nextHitByPrevIntensity") or {}
    if conditional_intensity.get("testable"):
        lines.append(
            f"上一店命中强度→下一店命中：chi2 p={_fmt_p(conditional_intensity.get('pValue'))} "
            f"Holm p={_fmt_p(conditional_intensity.get('adjustedP'))} valid={conditional_intensity.get('validApproximation')}"
        )
    runs = sequence.get("runs") or {}
    if runs.get("testable"):
        lines.append(
            f"游程检验：z={fnum(runs.get('z'), 2)} p={_fmt_p(runs.get('pValue'))} "
            f"Holm p={_fmt_p(runs.get('adjustedP'))}"
        )
    pity = tests.get("pity") or {}
    hazard = pity.get("hazardByGap") or {}
    if hazard.get("testable"):
        lines.append("")
        bucket_rows = [
            [
                item.get("gap"),
                item.get("n"),
                item.get("hits"),
                _fmt_rate(item.get("hitCI")),
            ]
            for item in hazard.get("buckets", [])
        ]
        lines.append(
            f"保底/周期：命中后间隔风险集 {hazard.get('riskObservations')} 条，"
            f"模型基线命中率 {((hazard.get('baselineModelHitProbability') or 0) * 100):.2f}%"
        )
        lines.append(render_table(["间隔", "n", "命中", "命中率 [95%CI]"], bucket_rows))
        homogeneity = hazard.get("homogeneity") or {}
        trend = hazard.get("trend") or {}
        lines.append(
            f"间隔桶同质 chi2 p={_fmt_p(homogeneity.get('pValue'))} Holm p={_fmt_p(homogeneity.get('adjustedP'))}；"
            f"趋势 z={fnum(trend.get('z'), 2)} p={_fmt_p(trend.get('pValue'))} Holm p={_fmt_p(trend.get('adjustedP'))}"
        )
    else:
        lines.append(f"保底/周期：不可检验（{hazard.get('reason', '-')}）")
    lines.append("")
    families = (data.get("multipleTesting") or {}).get("families") or []
    if families:
        lines.append("多重检验（族内 Holm，alpha={})：".format((data.get("multipleTesting") or {}).get("alpha")))
        family_rows = []
        for family in families:
            for item in family.get("tests", []):
                family_rows.append(
                    [family.get("family"), item.get("name"), _fmt_p(item.get("pValue")), _fmt_p(item.get("adjustedP"))]
                )
        lines.append(render_table(["族", "检验", "p", "Holm p"], family_rows))
        global_tests = ((data.get("multipleTesting") or {}).get("globalHolm") or {}).get("tests") or []
        if global_tests:
            min_global = min(item.get("adjustedP") for item in global_tests if item.get("adjustedP") is not None)
            lines.append(f"全局 Holm（所有主检验）最小校正 p={_fmt_p(min_global)}")
    adequacy = data.get("adequacy") or {}
    if adequacy.get("warnings"):
        lines.append("样本量提示：" + "；".join(adequacy.get("warnings") or []))
    lines.append("")
    lines.append(f"结论[{conclusion.get('status')}]：{conclusion.get('text')}")
    return "\n".join(lines)


@draw_log_group.command("analyze", help="只读统计检验：费用分布/序列相关/周期/保底；不预测下一刷")
@click.option("--file", "file_", default=None, help="JSONL/JSON/CSV 数据文件；默认 JCC_DRAW_LOG 或 %LOCALAPPDATA%/jcc-cli/draw-log.jsonl")
@click.option("--event", default="cost>=4", show_default=True, help="命中事件：cost>=4 / cost:4 / name:英雄名")
@click.option("--focus-level", type=int, default=None, help="序列/槽位/保底检验固定等级（默认出现最多的等级）")
@click.option("--alpha", type=float, default=0.05, show_default=True, help="显著性水平；族内 Holm + 全局 Holm 校正")
@click.option("--permutations", type=int, default=1000, show_default=True, help="lag 置换次数（≥19；建议≥500）")
@click.option("--seed", type=int, default=20261231, show_default=True, help="置换随机种子")
@click.option("--max-lag", type=int, default=10, show_default=True, help="最大 lag")
@click.pass_obj
@guard
def draw_log_analyze_cmd(
    state: State,
    file_: str | None,
    event: str,
    focus_level: int | None,
    alpha: float,
    permutations: int,
    seed: int,
    max_lag: int,
) -> None:
    path = _draw_store(file_)
    records = drawlog.load_records(path)
    data = drawlog.analyze_records(
        records,
        event=event,
        alpha=alpha,
        permutations=permutations,
        seed=seed,
        max_lag=max_lag,
        focus_level=focus_level,
    )
    data["file"] = str(path)
    _emit(state, data, _render_draw_analyze)


# ---------------- MCP ----------------

@cli.command("mcp", help="以 stdio 方式启动 MCP 服务器（等价于 jcc-mcp）")
def mcp_cmd() -> None:
    from .mcp import serve

    serve()
