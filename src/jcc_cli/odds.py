"""抽卡概率计算器（纯数学，不读取游戏）。

模型：每次商店 5 格；每格先按等级概率（1–5 费）决定费用，再从该费用的共享牌池里
随机抽一张（同一次商店内不放回）。返回「当前商店 / 刷新 N 次至少出 1 张目标牌」、
期望刷新次数与期望金币。默认数值是云顶 S19 参考口径，可用参数覆盖校准。
"""

from __future__ import annotations

from collections import defaultdict
from typing import Any, Iterable

from .errors import JccError

SHOP_SIZE = 5
ROLL_COST = 2
COSTS = (1, 2, 3, 4, 5)

# 云顶 S19 参考口径（国服金铲铲需用官方/游戏内数据核对，可逐项覆盖）。
DEFAULT_POOL_BASE = {1: 30, 2: 25, 3: 18, 4: 10, 5: 9}
DEFAULT_HERO_COUNTS = {1: 15, 2: 18, 3: 16, 4: 22, 5: 19}
DEFAULT_LEVEL_ODDS = {
    1: (100, 0, 0, 0, 0),
    2: (100, 0, 0, 0, 0),
    3: (75, 25, 0, 0, 0),
    4: (55, 30, 15, 0, 0),
    5: (45, 33, 20, 2, 0),
    6: (30, 40, 25, 5, 0),
    7: (19, 30, 35, 15, 1),
    8: (18, 25, 32, 22, 3),
    9: (10, 20, 25, 35, 10),
    10: (5, 10, 20, 40, 25),
}
DEFAULTS_NOTE = "默认费用概率与牌池为云顶 S19 参考口径（30/25/18/10/9 张/英雄，英雄数 15/18/16/22/19）；金铲铲国服数值尚未核对，可用参数覆盖。"


class OddsError(JccError):
    """概率计算器输入错误。"""


def parse_targets(raw: Iterable[Any]) -> list[dict[str, Any]]:
    """把 CLI / MCP 的多种目标写法规整为 {name, cost, removed}。

    - dict：{"name"?, "cost", "removed"?}
    - 字符串 "名称:费用:已移除"、"名称:费用"、"费用:已移除"、"费用"
    - 字符串 "名称=费用,已移除=2" 之类的简单 patch 写法
    """
    targets: list[dict[str, Any]] = []
    for index, item in enumerate(raw, start=1):
        if isinstance(item, dict):
            name = str(item.get("name") or f"目标{index}")
            cost = _int(item.get("cost"), "费用")
            removed = _int(item.get("removed", 0), "已移除张数")
            targets.append({"name": name, "cost": cost, "removed": removed})
            continue
        text = str(item).strip()
        if not text:
            continue
        parts = [p.strip() for p in text.replace("：", ":").split(":")]
        if len(parts) == 1 and "=" in parts[0]:
            fields = dict(p.strip().split("=", 1) for p in text.split(",") if "=" in p)
            targets.append(
                {
                    "name": str(fields.get("name") or fields.get("名称") or f"目标{index}"),
                    "cost": _int(fields.get("cost", fields.get("费用")), "费用"),
                    "removed": _int(fields.get("removed", fields.get("已移除", 0)), "已移除张数"),
                }
            )
            continue
        if len(parts) == 1:
            targets.append({"name": f"目标{index}", "cost": _int(parts[0], "费用"), "removed": 0})
        elif len(parts) == 2:
            if parts[0].isdigit():
                targets.append({"name": f"目标{index}", "cost": _int(parts[0], "费用"), "removed": _int(parts[1], "已移除张数")})
            else:
                targets.append({"name": parts[0] or f"目标{index}", "cost": _int(parts[1], "费用"), "removed": 0})
        elif len(parts) >= 3:
            targets.append(
                {
                    "name": parts[0] or f"目标{index}",
                    "cost": _int(parts[1], "费用"),
                    "removed": _int(parts[2], "已移除张数"),
                }
            )
        else:
            raise OddsError(f"无法解析目标：{text!r}")
    return targets


def parse_cost_list(text: str, *, label: str) -> dict[int, int]:
    """解析 '30,25,18,10,9' 或 '7:19,30,35,15,1' 这类配置。"""
    parts = [p.strip() for p in str(text).replace("，", ",").split(",") if p.strip()]
    if ":" in parts[0]:
        slot, first = parts[0].split(":", 1)
        values = [int(first)] + [int(p) for p in parts[1:]]
        return _cost_map(int(slot), values, label)
    return _cost_map(None, [int(p) for p in parts], label)


def _cost_map(slot: int | None, values: list[int], label: str) -> dict[int, int]:
    if slot is not None:
        row = _row(values, label)
        return {slot: row}
    if len(values) == len(COSTS):
        return {cost: value for cost, value in zip(COSTS, values)}
    if len(values) == 2 and slot is None:
        return {int(values[0]): int(values[1])}
    raise OddsError(f"{label} 需要 5 个费用档（1–5 费）的值，收到 {len(values)} 个")


def _row(values: Iterable[Any], label: str) -> tuple[int, int, int, int, int]:
    items = [int(v) for v in values]
    if len(items) != len(COSTS):
        raise OddsError(f"{label} 需要 5 个值")
    if any(v < 0 for v in items):
        raise OddsError(f"{label} 不能为负数")
    total = sum(items)
    if total <= 0:
        raise OddsError(f"{label} 之和必须大于 0")
    return tuple(items)  # type: ignore[return-value]


def _int(value: Any, label: str) -> int:
    try:
        result = int(value)
    except (TypeError, ValueError) as exc:
        raise OddsError(f"{label} 必须是整数，收到 {value!r}") from exc
    if result < 0 and label == "已移除张数":
        raise OddsError("已移除张数不能为负数")
    return result


def _no_target_probability(
    odds: tuple[int, int, int, int, int],
    totals: dict[int, int],
    target_remaining: dict[int, int],
    shop_size: int,
) -> float:
    """一次商店里没有任何目标牌的概率（同一商店内逐格不放回）。

    失败路径上只可能抽到非目标牌，所以状态只需记录每个费用已抽走的非目标张数。
    """
    probs = [value / 100.0 for value in odds]
    states: dict[tuple[int, ...], float] = {tuple([0] * len(COSTS)): 1.0}
    for _ in range(shop_size):
        next_states: dict[tuple[int, ...], float] = defaultdict(float)
        for drawn, path_prob in states.items():
            if path_prob <= 0:
                continue
            for index, cost in enumerate(COSTS):
                cost_prob = probs[index]
                if cost_prob <= 0:
                    continue
                pool_left = totals[cost] - drawn[index]
                if pool_left <= 0:
                    continue
                non_target = pool_left - target_remaining.get(cost, 0)
                if non_target <= 0:
                    continue
                updated = list(drawn)
                updated[index] += 1
                next_states[tuple(updated)] += path_prob * cost_prob * (non_target / pool_left)
        states = next_states
    return sum(states.values())


def compute_odds(
    level: int,
    targets: Iterable[Any],
    *,
    pool_base: dict[int, int] | None = None,
    hero_counts: dict[int, int] | None = None,
    pool_removed: dict[int, int] | None = None,
    level_odds: dict[int, tuple[int, int, int, int, int]] | None = None,
    shop_size: int = SHOP_SIZE,
    roll_cost: int = ROLL_COST,
    rolls: int = 1,
    gold: int | None = None,
) -> dict[str, Any]:
    try:
        level = int(level)
    except (TypeError, ValueError) as exc:
        raise OddsError(f"等级必须是整数，收到 {level!r}") from exc
    odds_map = dict(DEFAULT_LEVEL_ODDS)
    if level_odds:
        odds_map.update(level_odds)
    if level not in odds_map:
        raise OddsError(f"等级 {level} 不在 1–10 内")
    if shop_size <= 0:
        raise OddsError("商店格数必须大于 0")
    if roll_cost <= 0:
        raise OddsError("刷新费用必须大于 0")
    if rolls <= 0:
        raise OddsError("刷新次数必须大于 0")

    bases = dict(DEFAULT_POOL_BASE)
    if pool_base:
        bases.update({int(k): int(v) for k, v in pool_base.items()})
    counts = dict(DEFAULT_HERO_COUNTS)
    if hero_counts:
        counts.update({int(k): int(v) for k, v in hero_counts.items()})

    parsed = parse_targets(targets)
    if not parsed:
        raise OddsError("至少需要一个目标牌")

    targets_out: list[dict[str, Any]] = []
    target_remaining: dict[int, int] = defaultdict(int)
    removed_by_cost: dict[int, int] = defaultdict(int)
    for target in parsed:
        cost = target["cost"]
        if cost not in COSTS:
            raise OddsError(f"目标 {target['name']} 的费用 {cost} 不在 1–5 内")
        base = bases.get(cost, 0)
        if base <= 0 or counts.get(cost, 0) <= 0:
            raise OddsError(f"{cost} 费的牌池基数/英雄数必须大于 0")
        removed = int(target["removed"])
        remaining = max(0, base - removed)
        target_remaining[cost] += remaining
        removed_by_cost[cost] += min(removed, base)
        targets_out.append(
            {
                "name": target["name"],
                "cost": cost,
                "poolBase": base,
                "removed": removed,
                "remaining": remaining,
            }
        )

    other_removed = {int(k): int(v) for k, v in (pool_removed or {}).items()}
    totals: dict[int, int] = {}
    for cost in COSTS:
        total = bases[cost] * counts[cost] - removed_by_cost.get(cost, 0) - other_removed.get(cost, 0)
        if total < target_remaining.get(cost, 0):
            total = target_remaining.get(cost, 0)
        totals[cost] = max(0, total)

    odds_row = tuple(odds_map[level])
    if not any(value > 0 for value in odds_row):
        raise OddsError(f"等级 {level} 的费用概率之和必须大于 0")
    no_hit = _no_target_probability(odds_row, totals, target_remaining, shop_size)
    no_hit = min(1.0, max(0.0, no_hit))
    shop_hit = 1.0 - no_hit
    if shop_hit < 1e-12:
        shop_hit = 0.0
    n_roll_hit = 1.0 - (1.0 - shop_hit) ** rolls
    expected_rolls = 1.0 / shop_hit if shop_hit > 0 else None
    expected_gold = expected_rolls * roll_cost if expected_rolls is not None else None

    result: dict[str, Any] = {
        "mode": "static-math",
        "level": level,
        "shopSize": shop_size,
        "rollCost": roll_cost,
        "rolls": rolls,
        "levelOdds": {str(cost): odds_row[i] for i, cost in enumerate(COSTS)},
        "targets": targets_out,
        "perCost": [
            {
                "cost": cost,
                "oddsPercent": odds_row[i],
                "targetRemaining": target_remaining.get(cost, 0),
                "costPoolRemaining": totals[cost],
                "perSlotChance": (
                    (odds_row[i] / 100.0) * target_remaining.get(cost, 0) / totals[cost]
                    if totals[cost] > 0
                    else 0.0
                ),
            }
            for i, cost in enumerate(COSTS)
        ],
        "shopHitProbability": shop_hit,
        "refreshHitProbability": shop_hit,
        "rollsHitProbability": n_roll_hit,
        "expectedRolls": expected_rolls,
        "expectedGold": expected_gold,
        "assumptions": {
            "poolBase": {str(k): v for k, v in bases.items()},
            "heroCounts": {str(k): v for k, v in counts.items()},
            "otherRemoved": {str(k): v for k, v in other_removed.items() if v},
            "note": DEFAULTS_NOTE,
        },
    }
    if gold is not None:
        if gold < 0:
            raise OddsError("金币不能为负数")
        max_rolls = gold // roll_cost
        result["gold"] = gold
        result["maxRollsWithGold"] = max_rolls
        result["goldRollsHitProbability"] = 1.0 - (1.0 - shop_hit) ** max_rolls
    return result


def monte_carlo(
    level: int,
    targets: Iterable[Any],
    *,
    trials: int = 100_000,
    seed: int = 1,
    pool_base: dict[int, int] | None = None,
    hero_counts: dict[int, int] | None = None,
    shop_size: int = SHOP_SIZE,
) -> float:
    """验证用蒙特卡洛：返回一次商店至少出 1 张目标牌的概率（与 compute_odds 同一模型）。"""
    import random

    bases = dict(DEFAULT_POOL_BASE)
    if pool_base:
        bases.update(pool_base)
    counts = dict(DEFAULT_HERO_COUNTS)
    if hero_counts:
        counts.update(hero_counts)
    parsed = parse_targets(targets)
    odds = DEFAULT_LEVEL_ODDS[int(level)]
    rng = random.Random(seed)
    hits = 0
    for _ in range(trials):
        # 每个费用：总牌池 = 英雄数 × 每英雄张数；目标牌剩余张数单独标记。
        pools = {cost: bases[cost] * counts[cost] for cost in COSTS}
        targets_left = {cost: 0 for cost in COSTS}
        for target in parsed:
            cost = target["cost"]
            targets_left[cost] += max(0, bases[cost] - int(target["removed"]))
            pools[cost] -= min(int(target["removed"]), bases[cost])
        hit = False
        for _slot in range(shop_size):
            roll = rng.random() * 100.0
            cumulative = 0.0
            chosen = 1
            for index, cost in enumerate(COSTS):
                cumulative += odds[index]
                if roll < cumulative:
                    chosen = cost
                    break
            else:
                chosen = 5
            pool_left = pools[chosen]
            if pool_left <= 0:
                continue
            if rng.randrange(pool_left) < targets_left[chosen]:
                hit = True
                break
            pools[chosen] -= 1
        if hit:
            hits += 1
    return hits / trials
