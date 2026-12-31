"""生成合成商店序列（仅用于验证统计流程；不代表真实游戏数据）。

用法（在 worktree 根目录）：
    python -X utf8 research/draw-pattern/generate_synthetic.py

输出：
    data/synthetic-fair.jsonl        按公开等级概率独立抽样的合成序列（零假设数据）
    data/synthetic-pity.jsonl        人为植入「连续 2 店未命中后提升 4/5 费」的合成序列
    data/synthetic-fair-sample.csv   前 5 条合成数据的 CSV 导入示例

所有记录的 source 都是 synthetic；它们只能用来检查分析流程，不能用来推断游戏机制。
"""

from __future__ import annotations

import argparse
import csv
import json
import random
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT / "src") not in sys.path:
    sys.path.insert(0, str(ROOT / "src"))

from jcc_cli.odds import DEFAULT_HERO_COUNTS  # noqa: E402

FAIR_ODDS = [19, 30, 35, 15, 1]  # 云顶 S19 等级 7 参考口径（来源见 REPORT.md）
PITY_ODDS = [15, 10, 30, 40, 5]  # 合成偏差：4/5 费合计 45%
SEED = 20261231
SESSIONS = 30
SHOPS_PER_SESSION = 20
LEVEL = 7
RECORDED_AT = "2026-01-01T00:00:00+08:00"


def _pick_cost(rng: random.Random, probs: list[int]) -> int:
    roll = rng.random() * 100.0
    cumulative = 0.0
    for index, probability in enumerate(probs):
        cumulative += probability
        if roll < cumulative:
            return index + 1
    return 5


def _colored_name(rng: random.Random, cost: int) -> str:
    count = DEFAULT_HERO_COUNTS[cost]
    return f"SYN-{cost}费-{rng.randrange(1, count + 1):02d}"


def simulate(seed: int, sessions: int, shops_per_session: int, *, bias: bool) -> list[dict]:
    rng = random.Random(seed)
    records: list[dict] = []
    label = "pity" if bias else "fair"
    for session_index in range(sessions):
        gap = 99
        session = f"syn-{label}-{session_index + 1:02d}"
        for seq in range(1, shops_per_session + 1):
            probs = PITY_ODDS if bias and gap >= 2 else FAIR_ODDS
            slots = []
            for slot_index in range(1, 6):
                cost = _pick_cost(rng, probs)
                slots.append({"slot": slot_index, "name": _colored_name(rng, cost), "cost": cost})
            hit = any(slot["cost"] >= 4 for slot in slots)
            gap = 0 if hit else gap + 1
            records.append(
                {
                    "session": session,
                    "seq": seq,
                    "level": LEVEL,
                    "source": "synthetic",
                    "recordedAt": RECORDED_AT,
                    "slots": slots,
                    "setId": 19,
                    "gameVersion": "synthetic",
                    "notes": "合成数据：仅用于验证统计流程，不代表真实游戏数据",
                }
            )
    return records


def write_jsonl(path: Path, records: list[dict]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("w", encoding="utf-8", newline="\n") as handle:
        for record in records:
            handle.write(json.dumps(record, ensure_ascii=False, separators=(",", ":")) + "\n")


def write_csv_sample(path: Path, records: list[dict], limit: int = 5) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("w", encoding="utf-8", newline="") as handle:
        writer = csv.DictWriter(
            handle,
            fieldnames=["session", "seq", "level", "slots", "source", "recorded_at", "notes"],
        )
        writer.writeheader()
        for record in records[:limit]:
            writer.writerow(
                {
                    "session": record["session"],
                    "seq": record["seq"],
                    "level": record["level"],
                    "slots": "|".join(f"{slot['name']}:{slot['cost']}" for slot in record["slots"]),
                    "source": "synthetic",
                    "recorded_at": record["recordedAt"],
                    "notes": record["notes"],
                }
            )


def main() -> None:
    parser = argparse.ArgumentParser(description="生成 F17 合成商店序列（仅流程验证）")
    parser.add_argument("--seed", type=int, default=SEED)
    parser.add_argument("--sessions", type=int, default=SESSIONS)
    parser.add_argument("--shops", type=int, default=SHOPS_PER_SESSION)
    parser.add_argument("--out-dir", type=Path, default=Path(__file__).resolve().parent / "data")
    args = parser.parse_args()
    fair = simulate(args.seed, args.sessions, args.shops, bias=False)
    pity = simulate(args.seed, args.sessions, args.shops, bias=True)
    paths = {
        "fair": args.out_dir / "synthetic-fair.jsonl",
        "pity": args.out_dir / "synthetic-pity.jsonl",
        "csv": args.out_dir / "synthetic-fair-sample.csv",
    }
    write_jsonl(paths["fair"], fair)
    write_jsonl(paths["pity"], pity)
    write_csv_sample(paths["csv"], fair)
    print(f"seed={args.seed} sessions={args.sessions} shops/session={args.shops}")
    print(f"fair: {len(fair)} 条 -> {paths['fair']}")
    print(f"pity: {len(pity)} 条 -> {paths['pity']}")
    print(f"csv sample: {paths['csv']}")
    print("Synthetic data only: not evidence about the real game.")


if __name__ == "__main__":
    main()
