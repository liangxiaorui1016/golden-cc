from __future__ import annotations

import functools
import json
from dataclasses import dataclass
from typing import Any, Callable

import click

from . import __version__, config, service
from .cache import Cache
from .errors import TftError
from .formatting import fnum, fpct, render_table, short_text


@dataclass
class State:
    as_json: bool
    cache: Cache


def guard(fn):
    @functools.wraps(fn)
    def wrapper(*args: Any, **kwargs: Any):
        ctx = click.get_current_context()
        state: State = ctx.find_object(State)
        try:
            return fn(*args, **kwargs)
        except TftError as exc:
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
        lines = []
        note = data.get("note")
        if note:
            lines.append(f"提示: {note}")
        lines.append(render(data))
        click.echo("\n".join(lines))


@click.group(
    context_settings={"help_option_names": ["-h", "--help"]},
    no_args_is_help=True,
    help=(
        "云顶之弈（国服）数据 CLI / MCP：掌盟统计代理 + 腾讯官方静态素材。\n\n"
        "示例:\n"
        "  tft status\n"
        "  tft comps --limit 5\n"
        '  tft comp --champions 100601,100609 --traits "10518,6" --carry 100601 --minors "10523,2" --tier 2\n'
        "  tft hero 阿狸\n"
        "  tft groups --tier 2 --limit 3\n"
        "  tft static champions --search 阿狸"
    ),
)
@click.option("--json", "as_json", is_flag=True, help="以 JSON 输出（全局选项放在子命令前）")
@click.option("--no-cache", is_flag=True, help="本次不读写本地缓存")
@click.option("--refresh", is_flag=True, help="忽略已有缓存，强制重新请求")
@click.option(
    "--cache-ttl",
    type=int,
    default=config.DEFAULT_TTL,
    show_default=True,
    help="缓存有效期（秒）；条目自带固定 TTL 时取两者较小值，0 等于每次都重新请求",
)
@click.version_option(__version__, "--version", prog_name="tft")
@click.pass_context
def cli(ctx: click.Context, as_json: bool, no_cache: bool, refresh: bool, cache_ttl: int) -> None:
    ctx.obj = State(as_json=as_json, cache=Cache(ttl=cache_ttl, enabled=not no_cache, refresh=refresh))


def _version_option(fn):
    return click.option("--version", "version", default=None, metavar="V", help="统计版本，默认取最新")(fn)


def _date_option(fn):
    return click.option("--date", "day", default=None, metavar="YYYY-MM-DD", help="统计日期，默认当天")(fn)


def _tier_option(help_text: str):
    def decorator(fn):
        return click.option("--tier", "tier", default=None, metavar="T", help=help_text)(fn)

    return decorator


TIER_HELP_B = "B 组统计接口实测只接受空值（全部段位）"
TIER_HELP_PART = "段位档 tier_part：255 全部 / 0 大师+ / 1 钻石+ / 2 黄金铂金翡翠 / 3 黄金以下"


def _render_status(data: dict[str, Any]) -> str:
    rows = []
    for item in data.get("sources") or []:
        rows.append(
            [
                item.get("source"),
                "OK" if item.get("ok") else "失败",
                item.get("version") or "-",
                short_text(item.get("detail") or "", 72),
            ]
        )
    return render_table(["数据源", "状态", "版本", "说明"], rows)


def _render_versions(data: dict[str, Any]) -> str:
    rows = [
        [item.get("version"), item.get("startDate"), item.get("endDate"), item.get("startTime"), item.get("endTime")]
        for item in data.get("versions") or []
    ]
    head = f"统计版本 {data.get('count')} 个，最新 {data.get('latest')}，今天 {data.get('today')}"
    return head + "\n" + render_table(["版本", "起", "止", "start_time", "end_time"], rows)


def _render_overview(data: dict[str, Any]) -> str:
    ov = data.get("overview") or {}
    lines = [
        f"版本 {data.get('version')} 日期 {data.get('date')}",
        f"对局 {ov.get('totalGames')} | 前四 {ov.get('top4Count')} ({fpct(ov.get('top4Rate'))}) | 登顶 {ov.get('top1Count')} ({fpct(ov.get('top1Rate'))})",
        f"平均排名 {fnum(ov.get('avgRank'), 3)} | 平均等级 {fnum(ov.get('avgLevel'), 2)}",
    ]
    rank_dist = ov.get("rankDist") or []
    if rank_dist:
        lines.append(
            render_table(
                ["名次", "场次"],
                [[item.get("key"), item.get("count")] for item in rank_dist],
            )
        )
    level_dist = ov.get("levelDist") or []
    if level_dist:
        lines.append(
            render_table(
                ["等级", "场次"],
                [[item.get("key"), item.get("count")] for item in level_dist],
            )
        )
    return "\n".join(lines)


def _comps_params_line(index: int, comp: dict[str, Any]) -> str:
    params = comp.get("params") or {}
    return (
        f"#{index} params: --champions {params.get('champion_content_id')} "
        f"--traits \"{params.get('main_traits_id')}\" --carry {params.get('mc_champion_id')} "
        f"--minors \"{params.get('minor_traits_id')}\""
    )


def _render_comps(data: dict[str, Any]) -> str:
    rows = []
    for i, comp in enumerate(data.get("comps") or [], 1):
        lineup = comp.get("lineup") or {}
        champions = ",".join(ref.get("name") or ref.get("id") or "" for ref in lineup.get("champions") or [])
        carry = ",".join(ref.get("name") or ref.get("id") or "" for ref in (comp.get("equips") or {}).get("carry") or [])
        rows.append(
            [
                i,
                comp.get("tier"),
                fnum(comp.get("avgRank"), 3),
                fpct(comp.get("top4Rate")),
                fpct(comp.get("top1Rate")),
                fpct(comp.get("pickRate"), 2),
                comp.get("sampleCount"),
                comp.get("tag"),
                short_text(champions, 46),
                short_text(carry, 30),
            ]
        )
    head = f"版本 {data.get('version')} 日期 {data.get('date')} 阵容排行 共 {data.get('total')} 条，显示 {data.get('count')} 条"
    lines = [head, render_table(["#", "梯队", "均排", "前四率", "登顶率", "出场率", "样本", "标签", "阵容", "主C装备"], rows)]
    for i, comp in enumerate(data.get("comps") or [], 1):
        lines.append(short_text(_comps_params_line(i, comp), 300))
    return "\n".join(lines)


def _render_comp(data: dict[str, Any]) -> str:
    if not data.get("found"):
        return f"未命中统计样本: {data.get('hint', '')}\n参数 {json.dumps(data.get('params'), ensure_ascii=False)}"
    detail = data.get("detail") or {}
    lineup = detail.get("lineup") or {}
    lines = [
        f"阵容 {detail.get('id')} | 段位档 {data.get('tierPart')} | 数据日期 {detail.get('dtstatdate')}",
        "参数 " + json.dumps(data.get("params"), ensure_ascii=False),
        f"人口 {lineup.get('population')} | 均排 {fnum(lineup.get('avgRank'), 3)} | 前四率 {fpct(lineup.get('top4Rate'))} | 登顶率 {fpct(lineup.get('top1Rate'))} | 出场率 {fpct(lineup.get('useRate'), 2)} | 样本 {lineup.get('useCount')}",
    ]
    champs = ",".join(
        f"{ref.get('name') or ref.get('id')}" for ref in lineup.get("coreChampions") or []
    )
    lines.append(f"核心: {champs} | 自由位: " + ",".join(str((r or {}).get('name') or (r or {}).get('id')) for r in lineup.get("freeChampions") or []))
    equips = lineup.get("equips") or {}
    lines.append(
        "主C装备: "
        + ",".join(ref.get("name") or ref.get("id") or "" for ref in equips.get("carry") or [])
        + " | 副C装备: "
        + ",".join(ref.get("name") or ref.get("id") or "" for ref in equips.get("assist") or [])
    )
    levels = detail.get("levels") or []
    if levels:
        lines.append(
            render_table(
                ["升级", "均排", "样本", "占比"],
                [
                    [item.get("level"), fnum(item.get("avgRank"), 2), item.get("useCount"), fpct(item.get("useRate"))]
                    for item in levels
                ],
            )
        )
    augments = detail.get("augments") or []
    if augments:
        lines.append(
            render_table(
                ["强化符文", "排名", "均排", "出场率", "样本"],
                [
                    [
                        item.get("name") or item.get("id"),
                        item.get("rank"),
                        fnum(item.get("avgRank"), 2),
                        fpct(item.get("useRate"), 2),
                        item.get("useCount"),
                    ]
                    for item in augments
                ],
            )
        )
    key_champions = detail.get("keyChampions") or []
    if key_champions:
        lines.append(
            render_table(
                ["核心弈子", "排名", "均排", "前四率", "登顶率", "3星率", "装备数"],
                [
                    [
                        (item.get("champion") or {}).get("name") or item.get("id"),
                        item.get("rank"),
                        fnum(item.get("avgRank"), 2),
                        fpct(item.get("top4Rate")),
                        fpct(item.get("top1Rate")),
                        fpct(item.get("threeStar")),
                        fnum(item.get("equipCount"), 2),
                    ]
                    for item in key_champions
                ],
            )
        )
    for entry in detail.get("keyChampionEquips") or []:
        name = (entry.get("champion") or {}).get("name") or entry.get("id")
        eq = ",".join(
            f"{(e.get('name') or e.get('id'))}({fnum(e.get('avgRank'), 2)},{fpct(e.get('useRate'), 2)})"
            for e in entry.get("equips") or []
        )
        lines.append(f"{name} 装备推荐: {short_text(eq, 200)}")
    position = data.get("position")
    if position:
        finals = position.get("finalPositions") or []
        if finals:
            lines.append(
                render_table(
                    ["弈子", "x", "y", "评分"],
                    [
                        [(item.get("champion") or {}).get("name") or item.get("id"), item.get("x"), item.get("y"), fnum(item.get("score"), 3)]
                        for item in finals
                    ],
                )
            )
    return "\n".join(lines)


def _render_groups(data: dict[str, Any]) -> str:
    rows = []
    for i, group in enumerate(data.get("groups") or [], 1):
        traits = ",".join(str(t) for t in group.get("mainTraitIds") or [])
        units = group.get("units") or []
        top = units[0] if units else {}
        champions = ",".join(ref.get("name") or ref.get("id") or "" for ref in top.get("champions") or [])
        rows.append(
            [
                i,
                fnum(group.get("score"), 3),
                traits,
                (group.get("mainCarry") or {}).get("name") or "",
                top.get("rank"),
                fnum(top.get("avgRank"), 2),
                fpct(top.get("top4Rate"), 1),
                fpct(top.get("useRate"), 2),
                top.get("useCount"),
                short_text(champions, 44),
            ]
        )
    head = (
        f"分组 {data.get('count')}/{data.get('totalGroups')}（{data.get('tierLabel')}，数据日 {data.get('dtstatdate')}）"
        + ("，已截断，用 --full 取全部" if data.get("truncated") else "")
    )
    lines = [
        head,
        render_table(["#", "分组分", "主羁绊", "主C", "序", "均排", "前四率", "出场率", "样本", "阵容"], rows),
    ]
    for i, group in enumerate(data.get("groups") or [], 1):
        units = group.get("units") or []
        if not units:
            continue
        params = units[0].get("params") or {}
        lines.append(
            f"#{i} params: --champions {params.get('champion_content_id')} --traits \"{params.get('main_traits_id')}\" "
            f"--carry {params.get('mc_champion_id')} --minors \"{params.get('minor_traits_id')}\""
        )
    return "\n".join(lines)


def _render_rank_rows(data: dict[str, Any], kind: str) -> str:
    rows = []
    for i, row in enumerate(data.get("rows") or [], 1):
        extra = ""
        if kind == "hero":
            extra = f"价格{row.get('cost')} " + ",".join(row.get("traits") or [])
        elif kind == "equip":
            extra = f"type{row.get('type')}"
        elif kind == "trait":
            extra = f"层级{row.get('count')}"
        rows.append(
            [
                i,
                row.get("tier"),
                row.get("name"),
                row.get("id"),
                fnum(row.get("avgRank"), 3),
                fpct(row.get("top4Rate")),
                fpct(row.get("top1Rate")),
                fpct(row.get("useRate"), 2),
                row.get("sampleCount"),
                short_text(extra, 26),
            ]
        )
    head = (
        f"版本 {data.get('version')} 日期 {data.get('date')} 共 {data.get('total')} 条，"
        f"命中 {data.get('matched')} 条，显示 {data.get('count')} 条"
    )
    lines = [
        head,
        render_table(["#", "梯队", "名称", "ID", "均排", "前四率", "登顶率", "出场率", "样本", "备注"], rows),
    ]
    trend = data.get("trend")
    if trend:
        series = trend.get("series") or []
        lines.append(
            render_table(
                ["周期", "均排", "前四率", "登顶率", "出场率"],
                [
                    [item.get("cycle"), fnum(item.get("avgRank"), 3), fpct(item.get("top4Rate")), fpct(item.get("top1Rate")), fpct(item.get("useRate"), 2)]
                    for item in series[:10]
                ],
            )
        )
    return "\n".join(lines)


def _render_augments(data: dict[str, Any]) -> str:
    rows = []
    for i, row in enumerate(data.get("rows") or [], 1):
        rows.append(
            [
                i,
                row.get("name") or row.get("augment_id"),
                row.get("rarity"),
                fnum(row.get("avg_rank"), 3),
                fpct(row.get("top4_rate")),
                fpct(row.get("top1_rate")),
                fpct(row.get("aug_rate"), 2),
                row.get("aug_s"),
            ]
        )
    head = (
        f"版本 {data.get('version')} 日期 {data.get('date')} 强化符文排行（自算）"
        f" | 全量样本 {data.get('totalGames')} | 扫描 {data.get('scanned')} 个"
        f" | 有效 {data.get('total')} 个 | 显示 {data.get('count')} 个"
    )
    return head + "\n" + render_table(
        ["#", "强化符文", "品质", "均排", "前四率", "登顶率", "登场率", "样本"],
        rows,
    )


def _augment_progress(done: int, total: int) -> None:
    if done <= 0:
        click.echo(f"开始扫描 {total} 个强化符文，每个约 1.15s，每 20 个报一次进度并落盘", err=True)
        return
    click.echo(f"进度 {done}/{total}", err=True)


def _render_static(data: dict[str, Any]) -> str:
    rows = []
    kind = data.get("kind")
    for row in data.get("rows") or []:
        if kind == "champions":
            rows.append([row.get("id"), row.get("name"), row.get("cost"), ",".join(row.get("traits") or []), row.get("key"), short_text(row.get("skillName"), 18)])
        elif kind == "equips":
            rows.append([row.get("id"), row.get("name"), row.get("type"), row.get("key"), short_text(row.get("effect"), 40)])
        elif kind == "hexes":
            rows.append([row.get("id"), row.get("name"), row.get("type"), row.get("key"), short_text(row.get("description"), 40)])
        else:
            rows.append([row.get("id"), row.get("name"), row.get("kind"), row.get("key"), ",".join(row.get("levels") or []), short_text(row.get("introduce"), 30)])
    headers = {
        "champions": ["ID", "名称", "价格", "羁绊", "heroKey", "技能"],
        "equips": ["ID", "名称", "类型", "englishName", "效果"],
        "hexes": ["ID", "名称", "类型", "augments", "描述"],
        "traits": ["traitId", "名称", "类别", "characterid", "层级", "说明"],
    }[str(kind)]
    head = f"静态 {kind} 共 {data.get('total')} 条，命中 {data.get('matched')} 条，显示 {data.get('count')} 条"
    return head + "\n" + render_table(headers, rows)


@cli.command("status", help="探测统计源与静态源可用性")
@click.pass_obj
@guard
def status_cmd(state: State) -> None:
    _emit(state, service.status(state.cache), _render_status)


@cli.command("info", help="显示工具版本与内置信息（不联网）")
@click.pass_obj
@guard
def info_cmd(state: State) -> None:
    data = service.infos()
    _emit(state, data, lambda d: json.dumps(d, ensure_ascii=False, indent=2))


@cli.command("versions", help="统计版本列表")
@click.pass_obj
@guard
def versions_cmd(state: State) -> None:
    _emit(state, service.versions(state.cache), _render_versions)


@cli.command("overview", help="对局概览（tft_match_overview）")
@click.option("--version", "version", default=None, metavar="V", help="统计版本，默认最新")
@click.option("--date", "day", default=None, metavar="YYYY-MM-DD", help="统计日期，默认当天")
@_tier_option(TIER_HELP_B)
@click.pass_obj
@guard
def overview_cmd(state: State, version: str | None, day: str | None, tier: str | None) -> None:
    _emit(state, service.overview(state.cache, version=version, day=day, tier=tier), _render_overview)


@cli.command("comps", help="阵容排行（tft_lineup_rank）")
@click.option("--version", "version", default=None, metavar="V", help="统计版本，默认最新")
@click.option("--date", "day", default=None, metavar="YYYY-MM-DD", help="统计日期，默认当天")
@_tier_option(TIER_HELP_B)
@click.option("--limit", type=int, default=10, show_default=True, metavar="N", help="显示条数，0 为全部")
@click.option("--min-sample", type=int, default=10, show_default=True, metavar="N", help="最小样本数")
@click.pass_obj
@guard
def comps_cmd(
    state: State,
    version: str | None,
    day: str | None,
    tier: str | None,
    limit: int,
    min_sample: int,
) -> None:
    data = service.comps(state.cache, version=version, day=day, tier=tier, limit=limit, min_sample=min_sample)
    _emit(state, data, _render_comps)


@cli.command(
    "comp",
    help=(
        "阵容详情（tft_lineup_all_detail，可选站位）；\n\n"
        "--champions / --traits / --carry / --minors 四项必须同时给出，\n"
        "可从 tft comps 或 tft groups 输出的 params 行直接拷贝，缺任一项会报错而不是猜。"
    ),
)
@click.option("--champions", default=None, metavar="IDS", help="champion_content_id，如 100601,100609,100611")
@click.option("--traits", default=None, metavar="PAIRS", help='main_traits_id，如 "10518,6;10536,3"')
@click.option("--carry", default=None, metavar="ID", help="mc_champion_id，如 100601")
@click.option("--minors", default=None, metavar="PAIRS", help='minor_traits_id，如 "10523,2;10529,1"')
@_tier_option(TIER_HELP_PART)
@click.option("--position", "with_position", is_flag=True, help="同时取站位数据")
@click.pass_obj
@guard
def comp_cmd(
    state: State,
    champions: str | None,
    traits: str | None,
    carry: str | None,
    minors: str | None,
    tier: str | None,
    with_position: bool,
) -> None:
    data = service.comp_detail(
        state.cache,
        champions=champions,
        main_traits=traits,
        carry=carry,
        minors=minors,
        tier=tier,
        with_position=with_position,
    )
    _emit(state, data, _render_comp)


@cli.command("groups", help="全量阵容分组（tft_lineup_group_list，默认截断并缓存）")
@_tier_option(TIER_HELP_PART)
@click.option("--limit", type=int, default=config.GROUP_LIMIT, show_default=True, metavar="N", help="显示分组数")
@click.option("--full", is_flag=True, help="输出全部分组与转职数据")
@click.pass_obj
@guard
def groups_cmd(state: State, tier: str | None, limit: int, full: bool) -> None:
    _emit(state, service.groups(state.cache, tier=tier, limit=limit, full=full), _render_groups)


@cli.command("hero", help="英雄排行与单英雄趋势（tft_hero_rank / tft_hero_ranking）")
@click.argument("search", required=False)
@click.option("--version", "version", default=None, metavar="V", help="统计版本，默认最新")
@click.option("--date", "day", default=None, metavar="YYYY-MM-DD", help="统计日期，默认当天")
@_tier_option(TIER_HELP_B)
@click.option("--limit", type=int, default=20, show_default=True, metavar="N", help="显示条数，0 为全部")
@click.pass_obj
@guard
def hero_cmd(state: State, search: str | None, version: str | None, day: str | None, tier: str | None, limit: int) -> None:
    data = service.hero_stats(state.cache, version=version, day=day, tier=tier, search=search, limit=limit)
    _emit(state, data, lambda d: _render_rank_rows(d, "hero"))


@cli.command("equip", help="装备排行与单装备趋势（tft_equip_rank / tft_equip_ranking）")
@click.argument("search", required=False)
@click.option("--version", "version", default=None, metavar="V", help="统计版本，默认最新")
@click.option("--date", "day", default=None, metavar="YYYY-MM-DD", help="统计日期，默认当天")
@_tier_option(TIER_HELP_B)
@click.option("--limit", type=int, default=20, show_default=True, metavar="N", help="显示条数，0 为全部")
@click.pass_obj
@guard
def equip_cmd(state: State, search: str | None, version: str | None, day: str | None, tier: str | None, limit: int) -> None:
    data = service.equip_stats(state.cache, version=version, day=day, tier=tier, search=search, limit=limit)
    _emit(state, data, lambda d: _render_rank_rows(d, "equip"))


@cli.command("trait", help="羁绊排行（tft_trait_rank）")
@click.argument("search", required=False)
@click.option("--version", "version", default=None, metavar="V", help="统计版本，默认最新")
@click.option("--date", "day", default=None, metavar="YYYY-MM-DD", help="统计日期，默认当天")
@_tier_option(TIER_HELP_B)
@click.option("--limit", type=int, default=20, show_default=True, metavar="N", help="显示条数，0 为全部")
@click.pass_obj
@guard
def trait_cmd(state: State, search: str | None, version: str | None, day: str | None, tier: str | None, limit: int) -> None:
    data = service.trait_stats(state.cache, version=version, day=day, tier=tier, search=search, limit=limit)
    _emit(state, data, lambda d: _render_rank_rows(d, "trait"))


@cli.group("static", help="腾讯官方静态数据")
def static_cmd() -> None:
    pass


def _static_command(kind: str) -> Callable[..., Any]:
    @click.command(kind, help=f"官方静态数据: {kind}")
    @click.option("--search", "search", default=None, metavar="X", help="按名称或 ID 过滤")
    @click.option("--limit", type=int, default=0, show_default=True, metavar="N", help="显示条数，0 为全部")
    @click.pass_obj
    @guard
    def command(state: State, search: str | None, limit: int) -> None:
        data = service.static_list(state.cache, kind, search=search, limit=limit)
        _emit(state, data, _render_static)

    return command


for _kind in service.STATIC_KINDS:
    static_cmd.add_command(_static_command(_kind))


@cli.command("mcp", help="启动 stdio MCP 服务器（tft-mcp）")
@click.pass_obj
@guard
def mcp_cmd(state: State) -> None:
    from . import mcp

    mcp.serve(cache=state.cache)


@cli.command(
    "augment",
    help=(
        "强化符文排行（自算：tft_match_overview + augment 筛选）；\n\n"
        "tft_augment_rank 官方接口恒 101，改为按 hex.js 的每个强化符文 key 逐个查对局概览，\n"
        "全量分母取同窗口无筛选的对局概览。首次扫描 361 个约 9 分钟（1.15s/个），\n"
        "每 20 个报一次进度并落盘，中断后重跑自动续跑；结果缓存 24 小时，--refresh 强制重建。"
    ),
)
@click.option("--version", "version", default=None, metavar="V", help="统计版本，默认最新")
@click.option("--date", "day", default=None, metavar="YYYY-MM-DD", help="统计日期，默认当天")
@click.option("--limit", type=int, default=20, show_default=True, metavar="N", help="显示条数，0 为全部")
@click.option("--refresh", "augment_refresh", is_flag=True, help="忽略已有扫描缓存，强制重建（约 9 分钟）")
@click.pass_obj
@guard
def augment_cmd(
    state: State,
    version: str | None,
    day: str | None,
    limit: int,
    augment_refresh: bool,
) -> None:
    data = service.augment_rank(
        state.cache,
        version=version,
        day=day,
        limit=limit,
        refresh=augment_refresh,
        progress=_augment_progress,
    )
    _emit(state, data, _render_augments)
