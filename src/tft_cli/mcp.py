from __future__ import annotations

import json
import sys
from typing import Any, Callable, TextIO

from . import __version__, service
from .cache import Cache
from .errors import ParamError

DEFAULT_PROTOCOL = "2024-11-05"
AUGMENT_MCP_LIMIT = 50


def _p(kind: str, description: str, **extra: Any) -> dict[str, Any]:
    prop: dict[str, Any] = {"type": kind, "description": description}
    prop.update(extra)
    return prop


def _schema(properties: dict[str, Any] | None = None, required: list[str] | None = None) -> dict[str, Any]:
    schema: dict[str, Any] = {"type": "object", "properties": properties or {}}
    if required:
        schema["required"] = required
    return schema


VERSION_PROP = _p("string", "统计版本如 19.2.6202275，默认取最新")
DATE_PROP = _p("string", "统计日期 YYYY-MM-DD，默认当天，须落在版本统计区间内")
TIER_B_PROP = _p("string", "B 组统计接口实测只接受空值（全部段位）")
TIER_PART_PROP = _p("string", "段位档 tier_part：255 全部 / 0 大师+ / 1 钻石+ / 2 黄金铂金翡翠 / 3 黄金以下")
LIMIT_PROP = _p("integer", "显示条数，0 为全部")
SEARCH_PROP = _p("string", "按名称或 ID 过滤")

TOOLS: list[dict[str, Any]] = [
    {
        "name": "tft_info",
        "description": "返回 tft-cli 版本、队列、段位档枚举、缓存目录与数据源列表（不联网）。",
        "inputSchema": _schema(),
    },
    {
        "name": "tft_status",
        "description": "探测掌盟统计代理与腾讯官方静态素材是否可用及最新统计版本。",
        "inputSchema": _schema(),
    },
    {
        "name": "tft_versions",
        "description": "统计版本列表（tft_recent_versions）：版本号与统计区间，用于确认可用版本与日期范围。",
        "inputSchema": _schema(),
    },
    {
        "name": "tft_overview",
        "description": "对局概览（tft_match_overview）：总场次、前四/登顶场次与比率、平均排名与等级、名次与等级分布。",
        "inputSchema": _schema({"version": VERSION_PROP, "date": DATE_PROP, "tier": TIER_B_PROP}),
    },
    {
        "name": "tft_comps",
        "description": "阵容排行（tft_lineup_rank）：梯队、均排、前四率、登顶率、出场率、样本、阵容与主C装备，并给出可直接喂给 tft_comp 的 params。",
        "inputSchema": _schema(
            {
                "version": VERSION_PROP,
                "date": DATE_PROP,
                "tier": TIER_B_PROP,
                "limit": LIMIT_PROP,
                "min_sample": _p("integer", "最小样本数，默认 10"),
            }
        ),
    },
    {
        "name": "tft_comp",
        "description": "阵容详情（tft_lineup_all_detail）：升级节奏、强化符文、核心弈子装备、装备套装，可选站位（tft_lineup_position）。四项参数可从 tft_comps / tft_groups 的 params 取。",
        "inputSchema": _schema(
            {
                "champions": _p("string", "champion_content_id，逗号分隔如 100601,100609,100611"),
                "traits": _p("string", 'main_traits_id，如 "10518,6;10536,3"'),
                "carry": _p("string", "mc_champion_id，如 100601"),
                "minors": _p("string", 'minor_traits_id，如 "10523,2;10529,1"'),
                "tier": TIER_PART_PROP,
                "position": _p("boolean", "是否同时取站位数据"),
            },
            ["champions", "traits", "carry", "minors"],
        ),
    },
    {
        "name": "tft_groups",
        "description": "全量阵容分组（tft_lineup_group_list，原始响应约 1.4MB）：每组含主羁绊与多个 unit 阵容，默认只返回前若干组并缓存，full=true 返回全部与转职数据。",
        "inputSchema": _schema(
            {
                "tier": TIER_PART_PROP,
                "limit": _p("integer", "显示分组数，默认 10"),
                "full": _p("boolean", "返回全部分组与 transfer 数据"),
            }
        ),
    },
    {
        "name": "tft_hero_stats",
        "description": "英雄排行（tft_hero_rank）与单英雄近 10 日趋势（tft_hero_ranking）；search 命中唯一英雄时附趋势。",
        "inputSchema": _schema(
            {
                "version": VERSION_PROP,
                "date": DATE_PROP,
                "tier": TIER_B_PROP,
                "search": SEARCH_PROP,
                "limit": LIMIT_PROP,
            }
        ),
    },
    {
        "name": "tft_equip_stats",
        "description": "装备排行（tft_equip_rank）与单装备趋势（tft_equip_ranking）；search 命中唯一装备时附趋势。",
        "inputSchema": _schema(
            {
                "version": VERSION_PROP,
                "date": DATE_PROP,
                "tier": TIER_B_PROP,
                "search": SEARCH_PROP,
                "limit": LIMIT_PROP,
            }
        ),
    },
    {
        "name": "tft_trait_stats",
        "description": "羁绊排行（tft_trait_rank）：羁绊名、激活人数、均排、前四率、登顶率、出场率。",
        "inputSchema": _schema(
            {
                "version": VERSION_PROP,
                "date": DATE_PROP,
                "tier": TIER_B_PROP,
                "search": SEARCH_PROP,
                "limit": LIMIT_PROP,
            }
        ),
    },
    {
        "name": "tft_augment_stats",
        "description": (
            "强化符文排行（自算：tft_match_overview + augment 筛选）：按 hex.js 逐个强化符文查对局概览，"
            "均排升序，行为 augment_id/name/rarity/avg_rank/top4_rate/top1_rate/aug_rate/aug_s，"
            "登场率分母取同窗口无筛选的对局概览。默认只读本地缓存（24 小时），缓存缺失或未构建完时返回错误并提示先跑 tft augment；"
            "refresh=true 会联网扫描全部强化符文（361 个约 9 分钟），慎用。"
        ),
        "inputSchema": _schema(
            {
                "version": VERSION_PROP,
                "date": DATE_PROP,
                "limit": _p("integer", "显示条数，默认 50，0 为全部"),
                "refresh": _p("boolean", "忽略本地扫描缓存强制重建：会联网扫描全部强化符文，约 9 分钟"),
            }
        ),
    },
    {
        "name": "tft_champions",
        "description": "官方静态弈子表（chess.js）：ID、中文名、价格、羁绊、技能。",
        "inputSchema": _schema({"search": SEARCH_PROP, "limit": LIMIT_PROP}),
    },
    {
        "name": "tft_equips",
        "description": "官方静态装备表（equip.js）：ID、名称、类型、效果。",
        "inputSchema": _schema({"search": SEARCH_PROP, "limit": LIMIT_PROP}),
    },
    {
        "name": "tft_hexes",
        "description": "官方静态强化符文表（hex.js）：ID、名称、类型、描述。",
        "inputSchema": _schema({"search": SEARCH_PROP, "limit": LIMIT_PROP}),
    },
    {
        "name": "tft_traits",
        "description": "官方静态羁绊表（job.js + race.js）：traitId、中文名、类别、层级、说明。",
        "inputSchema": _schema({"search": SEARCH_PROP, "limit": LIMIT_PROP}),
    },
]


TOOL_INDEX: dict[str, dict[str, Any]] = {tool["name"]: tool for tool in TOOLS}

TRUE_WORDS = ("true", "1", "yes", "on")
FALSE_WORDS = ("false", "0", "no", "off", "")


def _is_bool_word(value: Any) -> bool:
    return isinstance(value, str) and value.strip().lower() in TRUE_WORDS + FALSE_WORDS


TYPE_CHECKS: dict[str, Callable[[Any], bool]] = {
    "string": lambda v: isinstance(v, str),
    "integer": lambda v: isinstance(v, int) and not isinstance(v, bool),
    "number": lambda v: isinstance(v, (int, float)) and not isinstance(v, bool),
    "boolean": lambda v: isinstance(v, bool) or _is_bool_word(v),
}


def _opt_str(value: Any) -> str | None:
    if value is None:
        return None
    text = str(value).strip()
    return text or None


def _opt_int(value: Any) -> int | None:
    if value is None or value == "":
        return None
    if isinstance(value, bool):
        return None
    try:
        return int(value)
    except (TypeError, ValueError):
        return None


def _opt_bool(value: Any) -> bool:
    if value is None:
        return False
    if isinstance(value, bool):
        return value
    text = str(value).strip().lower()
    if text in TRUE_WORDS:
        return True
    if text in FALSE_WORDS:
        return False
    raise ParamError(f"布尔参数只接受 true/false（或 1/0、yes/no），收到: {str(value)[:40]}")


def _validate_arguments(name: str, arguments: dict[str, Any]) -> str | None:
    tool = TOOL_INDEX.get(name)
    if tool is None:
        return None
    schema = tool.get("inputSchema") or {}
    props = schema.get("properties") or {}
    missing = []
    for key in schema.get("required") or []:
        value = arguments.get(key)
        if value is None or (isinstance(value, str) and not value.strip()):
            missing.append(f"{key}（{props.get(key, {}).get('description', '')}）")
    if missing:
        return "缺少必填参数: " + "、".join(missing)
    for key, value in arguments.items():
        if value is None:
            continue
        spec = props.get(key)
        if spec is None:
            continue
        expected = str(spec.get("type") or "")
        check = TYPE_CHECKS.get(expected)
        if check is not None and not check(value):
            return f"参数 {key} 类型应为 {expected}，收到 {type(value).__name__}: {str(value)[:40]}"
    return None


def _h_info(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.infos()


def _h_status(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.status(cache)


def _h_versions(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.versions(cache)


def _h_overview(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.overview(
        cache,
        version=_opt_str(args.get("version")),
        day=_opt_str(args.get("date")),
        tier=_opt_str(args.get("tier")),
    )


def _h_comps(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    sample = _opt_int(args.get("min_sample"))
    return service.comps(
        cache,
        version=_opt_str(args.get("version")),
        day=_opt_str(args.get("date")),
        tier=_opt_str(args.get("tier")),
        limit=_opt_int(args.get("limit")),
        min_sample=10 if sample is None else sample,
    )


def _h_comp(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.comp_detail(
        cache,
        champions=_opt_str(args.get("champions")),
        main_traits=_opt_str(args.get("traits")),
        carry=_opt_str(args.get("carry")),
        minors=_opt_str(args.get("minors")),
        tier=_opt_str(args.get("tier")),
        with_position=_opt_bool(args.get("position")),
    )


def _h_groups(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.groups(
        cache,
        tier=_opt_str(args.get("tier")),
        limit=_opt_int(args.get("limit")),
        full=_opt_bool(args.get("full")),
    )


def _h_hero_stats(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.hero_stats(
        cache,
        version=_opt_str(args.get("version")),
        day=_opt_str(args.get("date")),
        tier=_opt_str(args.get("tier")),
        search=_opt_str(args.get("search")),
        limit=_opt_int(args.get("limit")),
    )


def _h_equip_stats(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.equip_stats(
        cache,
        version=_opt_str(args.get("version")),
        day=_opt_str(args.get("date")),
        tier=_opt_str(args.get("tier")),
        search=_opt_str(args.get("search")),
        limit=_opt_int(args.get("limit")),
    )


def _h_trait_stats(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.trait_stats(
        cache,
        version=_opt_str(args.get("version")),
        day=_opt_str(args.get("date")),
        tier=_opt_str(args.get("tier")),
        search=_opt_str(args.get("search")),
        limit=_opt_int(args.get("limit")),
    )


def _h_augment_stats(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    limit = _opt_int(args.get("limit"))
    refresh = _opt_bool(args.get("refresh"))
    return service.augment_rank(
        cache,
        version=_opt_str(args.get("version")),
        day=_opt_str(args.get("date")),
        limit=AUGMENT_MCP_LIMIT if limit is None else limit,
        refresh=refresh,
        build=refresh,
    )


def _h_static(kind: str) -> Callable[[dict[str, Any], Cache], dict[str, Any]]:
    def handler(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
        return service.static_list(
            cache,
            kind,
            search=_opt_str(args.get("search")),
            limit=_opt_int(args.get("limit")),
        )

    return handler


HANDLERS: dict[str, Callable[[dict[str, Any], Cache], dict[str, Any]]] = {
    "tft_info": _h_info,
    "tft_status": _h_status,
    "tft_versions": _h_versions,
    "tft_overview": _h_overview,
    "tft_comps": _h_comps,
    "tft_comp": _h_comp,
    "tft_groups": _h_groups,
    "tft_hero_stats": _h_hero_stats,
    "tft_equip_stats": _h_equip_stats,
    "tft_trait_stats": _h_trait_stats,
    "tft_augment_stats": _h_augment_stats,
    "tft_champions": _h_static("champions"),
    "tft_equips": _h_static("equips"),
    "tft_hexes": _h_static("hexes"),
    "tft_traits": _h_static("traits"),
}


class RpcError(Exception):
    def __init__(self, code: int, message: str) -> None:
        super().__init__(message)
        self.code = code
        self.message = message


def _call_tool(name: str, arguments: dict[str, Any], cache: Cache) -> dict[str, Any]:
    handler = HANDLERS.get(name)
    if handler is None:
        raise RpcError(-32602, f"未知工具: {name}")
    problem = _validate_arguments(name, arguments)
    if problem:
        return {"content": [{"type": "text", "text": f"参数错误: {problem}"}], "isError": True}
    try:
        data = handler(arguments, cache)
    except Exception as exc:
        return {"content": [{"type": "text", "text": f"错误: {exc}"}], "isError": True}
    payload: dict[str, Any] = {"ok": True}
    payload.update(data)
    return {
        "content": [{"type": "text", "text": json.dumps(payload, ensure_ascii=False)}],
        "isError": False,
    }


def handle_message(msg: Any, cache: Cache) -> dict[str, Any] | list[dict[str, Any]] | None:
    if not isinstance(msg, dict):
        return {"jsonrpc": "2.0", "id": None, "error": {"code": -32600, "message": "Invalid Request"}}
    method = msg.get("method")
    msg_id = msg.get("id")
    params = msg.get("params")
    if not isinstance(params, dict):
        params = {}
    is_notification = "id" not in msg or msg_id is None
    if not method:
        if is_notification:
            return None
        return {"jsonrpc": "2.0", "id": msg_id, "error": {"code": -32600, "message": "Invalid Request"}}
    if is_notification:
        return None
    try:
        if method == "initialize":
            protocol = str(params.get("protocolVersion") or DEFAULT_PROTOCOL)
            result: Any = {
                "protocolVersion": protocol,
                "capabilities": {"tools": {"listChanged": False}},
                "serverInfo": {"name": "tft", "version": __version__},
                "instructions": (
                    "云顶之弈（国服）数据：掌盟统计代理 + 腾讯官方静态素材。"
                    "先调 tft_versions 确认可用版本与日期区间；阵容榜用 tft_comps 或 tft_groups，"
                    "它们返回的 params 可直接作为 tft_comp 的四项参数。"
                ),
            }
        elif method == "ping":
            result = {}
        elif method == "tools/list":
            result = {"tools": TOOLS}
        elif method == "tools/call":
            arguments = params.get("arguments")
            if not isinstance(arguments, dict):
                arguments = {}
            result = _call_tool(str(params.get("name") or ""), arguments, cache)
        elif method == "resources/list":
            result = {"resources": []}
        elif method == "prompts/list":
            result = {"prompts": []}
        else:
            return {"jsonrpc": "2.0", "id": msg_id, "error": {"code": -32601, "message": f"Method not found: {method}"}}
    except RpcError as exc:
        return {"jsonrpc": "2.0", "id": msg_id, "error": {"code": exc.code, "message": exc.message}}
    except Exception as exc:
        return {"jsonrpc": "2.0", "id": msg_id, "error": {"code": -32603, "message": f"Internal error: {exc}"}}
    return {"jsonrpc": "2.0", "id": msg_id, "result": result}


def _write(stdout: TextIO, payload: Any) -> None:
    stdout.write(json.dumps(payload, ensure_ascii=False, separators=(",", ":")) + "\n")
    stdout.flush()


def serve(stdin: TextIO | None = None, stdout: TextIO | None = None, cache: Cache | None = None) -> None:
    stdin = stdin or sys.stdin
    stdout = stdout or sys.stdout
    for stream in (stdin, stdout):
        if hasattr(stream, "reconfigure"):
            try:
                stream.reconfigure(encoding="utf-8", newline="\n")
            except Exception:
                pass
    cache = cache or Cache()
    for raw in stdin:
        line = raw.strip()
        if not line:
            continue
        try:
            msg = json.loads(line)
        except json.JSONDecodeError:
            _write(stdout, {"jsonrpc": "2.0", "id": None, "error": {"code": -32700, "message": "Parse error"}})
            continue
        if isinstance(msg, list):
            responses = []
            for item in msg:
                resp = handle_message(item, cache)
                if isinstance(resp, list):
                    responses.extend(resp)
                elif resp is not None:
                    responses.append(resp)
            if responses:
                _write(stdout, responses)
            continue
        resp = handle_message(msg, cache)
        if resp is not None:
            _write(stdout, resp)


def main() -> None:
    serve()


if __name__ == "__main__":
    main()
