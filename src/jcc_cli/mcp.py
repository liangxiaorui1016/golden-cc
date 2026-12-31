"""jcc MCP 服务器（stdio、换行分隔 JSON-RPC 2.0，仅标准库）。"""

from __future__ import annotations

import json
import sys
from typing import Any, Callable, TextIO

from . import __version__, service
from .cache import Cache

DEFAULT_PROTOCOL = "2024-11-05"


def _p(kind: str, description: str, **extra: Any) -> dict[str, Any]:
    prop = {"type": kind, "description": description}
    prop.update(extra)
    return prop


def _schema(properties: dict[str, Any] | None = None, required: list[str] | None = None) -> dict[str, Any]:
    schema: dict[str, Any] = {"type": "object", "properties": properties or {}}
    if required:
        schema["required"] = required
    return schema


SET_PROP = _p("integer", "赛季 setId，默认取 JCC_SET 或 19")
VERSION_PROP = _p("string", "dataj 游戏版本（如 19.2d），默认自动取最新")

TOOLS: list[dict[str, Any]] = [
    {
        "name": "jcc_info",
        "description": "返回 jcc-cli 版本、默认赛季、数据源列表与缓存目录（不联网）。",
        "inputSchema": _schema(),
    },
    {
        "name": "jcc_status",
        "description": "探测三个数据源（dataj、腾讯官方公开源、maomitft 静态页）是否可用及最新版本。",
        "inputSchema": _schema(),
    },
    {
        "name": "jcc_comps",
        "description": "金铲铲国服阵容梯队榜（dataj）：梯队、平均排名、前四率、登顶率、出场率、样本、核心英雄。",
        "inputSchema": _schema(
            {
                "set": SET_PROP,
                "version": VERSION_PROP,
                "tier": _p("string", "按梯队过滤，如 S、A"),
                "limit": _p("integer", "最多返回条数"),
            }
        ),
    },
    {
        "name": "jcc_comp",
        "description": "单套阵容详情：英雄/站位/羁绊/装备/阵容码；full=true 时附带英雄/海克斯/装备统计、走势、人口构筑。",
        "inputSchema": _schema(
            {
                "comp_id": _p("string", "dataj 阵容 ID（可从 jcc_comps 获取）"),
                "set": SET_PROP,
                "version": VERSION_PROP,
                "full": _p("boolean", "是否附带完整统计明细"),
            },
            ["comp_id"],
        ),
    },
    {
        "name": "jcc_stats",
        "description": "dataj 统计页：英雄、装备、羁绊、海克斯的胜率/均排/出场率数据。",
        "inputSchema": _schema(
            {
                "kind": _p("string", "hero / equip / hex / trait", enum=["hero", "equip", "hex", "trait"]),
                "search": _p("string", "按名称包含过滤"),
                "sort": _p(
                    "string",
                    "排序字段：avgPlacement(默认,升序)/top4Rate/topRate/playRate/sampleCount/name",
                ),
                "limit": _p("integer", "最多返回条数"),
                "set": SET_PROP,
                "version": VERSION_PROP,
            },
            ["kind"],
        ),
    },
    {
        "name": "jcc_explorer",
        "description": "dataj 检索器：按英雄/装备/羁绊/海克斯名称或 ID 组合过滤，返回阵容与统计。多个条件为 AND。",
        "inputSchema": _schema(
            {
                "heroes": _p("array", "英雄名或 ID 列表", items={"type": "string"}),
                "equips": _p("array", "装备名或 ID 列表", items={"type": "string"}),
                "traits": _p("array", "羁绊名或 ID 列表", items={"type": "string"}),
                "hexes": _p("array", "海克斯名或 ID 列表", items={"type": "string"}),
                "set": SET_PROP,
                "version": VERSION_PROP,
            }
        ),
    },
    {
        "name": "jcc_official_season",
        "description": "腾讯官方当前赛季/最新官方版本/数据文件地址/阵容库地址。",
        "inputSchema": _schema(),
    },
    {
        "name": "jcc_official_lineups",
        "description": "腾讯官方阵容库列表（支持 name 包含搜索、只要带 shareCode 的阵容）。",
        "inputSchema": _schema(
            {
                "search": _p("string", "按名称包含过滤"),
                "share_code_only": _p("boolean", "只要带掌盟 shareCode 的阵容"),
                "limit": _p("integer", "最多返回条数"),
            }
        ),
    },
    {
        "name": "jcc_official_lineup",
        "description": "官方阵容详情：装备/站位/海克斯/运营文字/阵容码（阵容 id 来自 jcc_official_lineups）。",
        "inputSchema": _schema(
            {"lineup_id": _p("string", "官方阵容 ID")}, ["lineup_id"]
        ),
    },
    {
        "name": "jcc_official_news",
        "description": "腾讯官方金铲铲公告列表（含 ID、标题、作者、发布时间）。",
        "inputSchema": _schema(
            {
                "start": _p("integer", "起始偏移，默认 0"),
                "limit": _p("integer", "条数，默认 10"),
            }
        ),
    },
    {
        "name": "jcc_official_news_detail",
        "description": "官方公告正文（纯文本 + 原始 HTML）。",
        "inputSchema": _schema({"doc_id": _p("string", "公告 ID")}, ["doc_id"]),
    },
    {
        "name": "jcc_official_data",
        "description": "腾讯官方资料原始数据：champions/items/augments/traits（可搜索名称、限制条数）。",
        "inputSchema": _schema(
            {
                "kind": _p(
                    "string",
                    "champions / items / augments / traits",
                    enum=["champions", "items", "augments", "traits"],
                ),
                "search": _p("string", "按名称包含过滤"),
                "limit": _p("integer", "最多返回条数"),
            },
            ["kind"],
        ),
    },
    {
        "name": "jcc_maomi_comps",
        "description": "maomitft.com 静态页的阵容排行榜（只读 /jcc/ 公开静态页，遵守 robots）。",
        "inputSchema": _schema(
            {
                "tier": _p("string", "按梯队过滤，如 T0"),
                "search": _p("string", "按名称包含过滤"),
                "limit": _p("integer", "最多返回条数"),
            }
        ),
    },
    {
        "name": "jcc_maomi_updates",
        "description": "maomitft.com 静态页的更新公告索引（slug + 标题 + URL）。",
        "inputSchema": _schema(),
    },
    {
        "name": "jcc_maomi_update",
        "description": "maomitft.com 某条更新公告正文（slug 如 19-2d）。",
        "inputSchema": _schema({"slug": _p("string", "公告 slug，如 19-2d")}, ["slug"]),
    },
    {
        "name": "jcc_odds",
        "description": "抽卡概率计算器（静态数学，不读取游戏）：给定等级与目标牌（费用、已持有+已见张数），返回当前商店/刷新 N 次至少出 1 张的概率、期望刷新次数与期望金币。默认数值为云顶 S19 参考口径，可用 pool/counts/odds 覆盖。",
        "inputSchema": _schema(
            {
                "level": _p("integer", "等级 1–10"),
                "targets": _p(
                    "array",
                    "目标牌列表：[{name?, cost, removed?}]，cost 1–5，removed 为已持有+已见张数",
                    items={
                        "type": "object",
                        "properties": {
                            "name": {"type": "string"},
                            "cost": {"type": "integer"},
                            "removed": {"type": "integer"},
                        },
                        "required": ["cost"],
                    },
                ),
                "gold": _p("integer", "当前金币（可选）"),
                "rolls": _p("integer", "刷新次数，默认 1"),
                "roll_cost": _p("integer", "每次刷新金币，默认 2"),
                "shop_size": _p("integer", "商店格数，默认 5"),
                "pool": _p("array", "各费每英雄牌池基数 [1..5]，默认 [30,25,18,10,9]", items={"type": "integer"}),
                "counts": _p("array", "各费英雄数 [1..5]，默认 [15,18,16,22,19]", items={"type": "integer"}),
                "pool_removed": _p("object", "其他英雄已移除张数，如 {\"1\":0,\"2\":0}"),
                "odds": _p("array", "覆盖本等级费用概率 [1..5]，如 [19,30,35,15,1]", items={"type": "integer"}),
            },
            ["level", "targets"],
        ),
    },
    {
        "name": "jcc_changes",
        "description": "两个官方版本之间的结构化变动（官方版本数据 + 官方更新公告的调整条目）：按英雄/装备/羁绊/海克斯/机制分组，列出新增/移除/数值调整；不生成解读、摘要或玩法建议。每条保留来源与日期，解析不确定的条目标待确认。",
        "inputSchema": _schema(
            {
                "from": _p("string", "起始官方版本（如 19.19.3），缺省为 to 的上一版本"),
                "to": _p("string", "目标官方版本（如 19.19.4），缺省为当前最新版本；也可用公告版本号如 19.2d"),
                "categories": _p(
                    "array",
                    "筛选类别：hero / equip / trait / augment / mechanic",
                    items={
                        "type": "string",
                        "enum": ["hero", "equip", "trait", "augment", "mechanic"],
                    },
                ),
                "keyword": _p("string", "按名称或调整内容包含过滤"),
                "only": _p(
                    "string",
                    "仅看增强或削弱（按属性语义与数值方向判定）",
                    enum=["buff", "nerf"],
                ),
            }
        ),
    },
]


def _opt_int(value: Any) -> int | None:
    if value in (None, ""):
        return None
    return int(value)


def _opt_str(value: Any) -> str | None:
    if value in (None, ""):
        return None
    return str(value)


def _str_list(value: Any) -> list[str]:
    if value in (None, ""):
        return []
    if isinstance(value, (list, tuple)):
        return [str(v) for v in value if v not in (None, "")]
    return [str(value)]


def _h_info(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    data = service.infos()
    data["cacheDir"] = str(cache.dir)
    data["cacheEnabled"] = cache.enabled
    return data


def _h_status(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.status(cache)


def _h_comps(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.comps(
        cache,
        set_id=_opt_int(args.get("set")),
        version=_opt_str(args.get("version")),
        tier=_opt_str(args.get("tier")),
        limit=_opt_int(args.get("limit")),
    )


def _h_comp(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.comp(
        cache,
        str(args.get("comp_id") or ""),
        set_id=_opt_int(args.get("set")),
        version=_opt_str(args.get("version")),
        full=bool(args.get("full")),
    )


def _h_stats(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.stats(
        cache,
        str(args.get("kind") or ""),
        set_id=_opt_int(args.get("set")),
        version=_opt_str(args.get("version")),
        search=_opt_str(args.get("search")),
        sort=_opt_str(args.get("sort")),
        limit=_opt_int(args.get("limit")),
    )


def _h_explorer(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.explorer(
        cache,
        set_id=_opt_int(args.get("set")),
        version=_opt_str(args.get("version")),
        heroes=_str_list(args.get("heroes")),
        equips=_str_list(args.get("equips")),
        traits=_str_list(args.get("traits")),
        hexes=_str_list(args.get("hexes")),
    )


def _h_official_season(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.official_season(cache)


def _h_official_lineups(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.official_lineups(
        cache,
        search=_opt_str(args.get("search")),
        share_code_only=bool(args.get("share_code_only")),
        limit=_opt_int(args.get("limit")),
    )


def _h_official_lineup(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.official_lineup(cache, str(args.get("lineup_id") or ""))


def _h_official_news(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.official_news(
        cache,
        start=_opt_int(args.get("start")) or 0,
        limit=_opt_int(args.get("limit")) or 10,
    )


def _h_official_news_detail(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.official_news_detail(cache, str(args.get("doc_id") or ""))


def _h_official_data(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.official_data(
        cache,
        str(args.get("kind") or ""),
        search=_opt_str(args.get("search")),
        limit=_opt_int(args.get("limit")),
    )


def _h_maomi_comps(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.maomi_comps(
        cache,
        tier=_opt_str(args.get("tier")),
        search=_opt_str(args.get("search")),
        limit=_opt_int(args.get("limit")),
    )


def _h_maomi_updates(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.maomi_updates(cache)


def _h_maomi_update(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.maomi_update(cache, str(args.get("slug") or ""))


def _h_odds(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    level = _opt_int(args.get("level"))
    targets = args.get("targets")
    if level is None:
        raise ValueError("缺少 level")
    if not isinstance(targets, list) or not targets:
        raise ValueError("targets 必须是非空数组")
    pool = args.get("pool")
    counts = args.get("counts")
    odds = args.get("odds")
    removed = args.get("pool_removed")
    return service.odds(
        cache,
        level,
        targets,
        gold=_opt_int(args.get("gold")),
        rolls=_opt_int(args.get("rolls")) or 1,
        roll_cost=_opt_int(args.get("roll_cost")) or 2,
        shop_size=_opt_int(args.get("shop_size")) or 5,
        pool_base={i + 1: int(v) for i, v in enumerate(pool)} if isinstance(pool, list) else None,
        hero_counts={i + 1: int(v) for i, v in enumerate(counts)} if isinstance(counts, list) else None,
        pool_removed={int(k): int(v) for k, v in removed.items()} if isinstance(removed, dict) else None,
        level_odds={level: tuple(int(v) for v in odds)} if isinstance(odds, list) else None,
    )


def _h_changes(args: dict[str, Any], cache: Cache) -> dict[str, Any]:
    return service.changes(
        cache,
        from_version=_opt_str(args.get("from")),
        to_version=_opt_str(args.get("to")),
        categories=_str_list(args.get("categories")),
        keyword=_opt_str(args.get("keyword")),
        only=_opt_str(args.get("only")),
    )


HANDLERS: dict[str, Callable[[dict[str, Any], Cache], dict[str, Any]]] = {
    "jcc_info": _h_info,
    "jcc_status": _h_status,
    "jcc_comps": _h_comps,
    "jcc_comp": _h_comp,
    "jcc_stats": _h_stats,
    "jcc_explorer": _h_explorer,
    "jcc_official_season": _h_official_season,
    "jcc_official_lineups": _h_official_lineups,
    "jcc_official_lineup": _h_official_lineup,
    "jcc_official_news": _h_official_news,
    "jcc_official_news_detail": _h_official_news_detail,
    "jcc_official_data": _h_official_data,
    "jcc_maomi_comps": _h_maomi_comps,
    "jcc_maomi_updates": _h_maomi_updates,
    "jcc_maomi_update": _h_maomi_update,
    "jcc_odds": _h_odds,
    "jcc_changes": _h_changes,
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
    try:
        data = handler(arguments, cache)
    except Exception as exc:  # noqa: BLE001 - 工具错误按 MCP 约定放进 isError 结果
        return {
            "content": [{"type": "text", "text": f"错误: {exc}"}],
            "isError": True,
        }
    payload = {"ok": True}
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
                "serverInfo": {"name": "jcc", "version": __version__},
                "instructions": (
                    "金铲铲之战国服数据：dataj 统计 + 腾讯官方公开源 + maomitft 静态页。"
                    "先调 jcc_status 看数据源是否可用；阵容从 jcc_comps/jcc_comp 取，"
                    "官方阵容/公告用 jcc_official_*。"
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
    except Exception as exc:  # noqa: BLE001
        return {"jsonrpc": "2.0", "id": msg_id, "error": {"code": -32603, "message": f"Internal error: {exc}"}}
    return {"jsonrpc": "2.0", "id": msg_id, "result": result}


def _write(stdout: TextIO, payload: Any) -> None:
    stdout.write(json.dumps(payload, ensure_ascii=False, separators=(",", ":")) + "\n")
    stdout.flush()


def serve(
    stdin: TextIO | None = None,
    stdout: TextIO | None = None,
    cache: Cache | None = None,
) -> None:
    stdin = stdin or sys.stdin
    stdout = stdout or sys.stdout
    for stream in (stdin, stdout):
        if hasattr(stream, "reconfigure"):
            try:
                stream.reconfigure(encoding="utf-8", newline="\n")
            except Exception:  # noqa: BLE001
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
