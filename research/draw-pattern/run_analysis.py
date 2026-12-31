"""F17 可复现只读分析入口：读取合成数据集并打印检验摘要（不写任何文件）。

用法（worktree 根目录）：
    python -X utf8 research/draw-pattern/run_analysis.py
    python -X utf8 research/draw-pattern/run_analysis.py --json
    python -X utf8 research/draw-pattern/run_analysis.py --data-dir path/to/data

默认读取同目录 data/synthetic-fair.jsonl 与 synthetic-pity.jsonl。脚本只用于验证分析
流程：检验结果不是对真实游戏机制（伪随机/牌浪/预测）的结论。
"""

from __future__ import annotations

import argparse
import json
import math
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT / "src") not in sys.path:
    sys.path.insert(0, str(ROOT / "src"))

from jcc_cli import drawlog, drawstats  # noqa: E402

DEFAULT_DATA_DIR = Path(__file__).resolve().parent / "data"
PERMUTATIONS = 1000
SEED = 20261231


def _fmt(value, digits: int = 4) -> str:
    if value is None:
        return "-"
    if isinstance(value, float):
        return f"{value:.{digits}g}"
    return str(value)


def _summary(dataset: str, analysis: dict) -> dict:
    families = analysis["multipleTesting"]["families"]
    global_tests = (analysis["multipleTesting"].get("globalHolm") or {}).get("tests") or []
    min_adjusted = min((item["adjustedP"] for item in global_tests), default=None)
    return {
        "dataset": dataset,
        "evidenceStatus": analysis["evidence"]["status"],
        "conclusionStatus": analysis["conclusion"]["status"],
        "deviationDetected": analysis["conclusion"]["deviationDetected"],
        "minAdjustedP": min_adjusted,
        "shops": analysis["sample"]["shops"],
        "sessions": analysis["sample"]["sessions"],
        "transitions": analysis["sample"]["transitions"],
        "hits": analysis["sample"]["hits"],
        "tests": {
            family["family"]: [
                {"name": item["name"], "pValue": item["pValue"], "adjustedP": item["adjustedP"]}
                for item in family["tests"]
            ]
            for family in families
        },
    }


def sample_size_table() -> list[dict]:
    """报告中的样本量规划表（近似；详见 REPORT.md）。"""
    rows: list[dict] = []
    p4 = 0.15
    for half_width in (0.01, 0.02, 0.03):
        slots = drawstats.required_slots_proportion_ci(p4, half_width)
        rows.append(
            {
                "scenario": f"4 费比例 95%CI 半宽 ±{half_width:.0%}",
                "slotsNeeded": slots,
                "shopsNeeded": math.ceil(slots / 5),
            }
        )
    baseline_hit = 1.0 - (1.0 - 0.16) ** 5
    for delta in (0.05, 0.10):
        shops = drawstats.required_per_group_two_proportions(baseline_hit, baseline_hit + delta)
        rows.append(
            {
                "scenario": f"两店命中率 {baseline_hit:.3f}→{baseline_hit + delta:.3f}（每组）",
                "slotsNeeded": None,
                "shopsNeeded": shops,
            }
        )
    for effect in (0.05, 0.08, 0.10):
        slots = drawstats.required_slots_chi_square(effect, 4, power=0.8)
        rows.append(
            {
                "scenario": f"卡方拟合 df=4，w={effect}",
                "slotsNeeded": slots,
                "shopsNeeded": math.ceil(slots / 5),
            }
        )
    for rho in (0.10, 0.15, 0.20):
        pairs = drawstats.required_pairs_for_correlation(rho)
        rows.append(
            {
                "scenario": f"lag 相关 |r|={rho}",
                "slotsNeeded": None,
                "shopsNeeded": pairs,
                "note": "有效相邻配对数",
            }
        )
    return rows


def main() -> int:
    parser = argparse.ArgumentParser(description="F17 抽牌规律研究：合成数据流程验证")
    parser.add_argument("--data-dir", type=Path, default=DEFAULT_DATA_DIR)
    parser.add_argument("--json", action="store_true", help="打印完整 JSON")
    parser.add_argument("--event", default="cost>=4")
    parser.add_argument("--permutations", type=int, default=PERMUTATIONS)
    parser.add_argument("--seed", type=int, default=SEED)
    args = parser.parse_args()

    analyses: dict[str, dict] = {}
    summaries: list[dict] = []
    for name, filename in (
        ("synthetic-fair", "synthetic-fair.jsonl"),
        ("synthetic-pity", "synthetic-pity.jsonl"),
    ):
        path = args.data_dir / filename
        records = drawlog.load_records(path)
        analysis = drawlog.analyze_records(
            records,
            event=args.event,
            permutations=args.permutations,
            seed=args.seed,
        )
        analyses[name] = analysis
        summaries.append(_summary(name, analysis))

    table = sample_size_table()
    if args.json:
        print(
            json.dumps(
                {"datasets": analyses, "sampleSizePlanning": table},
                ensure_ascii=False,
                indent=2,
            )
        )
    else:
        print("F17 抽牌规律研究 — 合成数据流程验证（不是真实游戏结论）")
        print("=" * 78)
        for item in summaries:
            print(
                f"{item['dataset']}: 证据={item['evidenceStatus']} "
                f"结论={item['conclusionStatus']} 检出={item['deviationDetected']}"
            )
            print(
                f"  样本: {item['shops']} 店 / {item['sessions']} 会话 / "
                f"{item['transitions']} 转移 / {item['hits']} 命中; min Holm p={_fmt(item['minAdjustedP'])}"
            )
            for family, tests in item["tests"].items():
                detail = ", ".join(
                    f"{test['name']} p={_fmt(test['pValue'])} adj={_fmt(test['adjustedP'])}"
                    for test in tests
                )
                print(f"  [{family}] {detail}")
            print()
        print("样本量规划（近似，alpha=0.05，power=0.8；详见 REPORT.md）：")
        for row in table:
            parts = [row["scenario"]]
            if row.get("slotsNeeded") is not None:
                parts.append(f"slots={row['slotsNeeded']}")
            if row.get("shopsNeeded") is not None:
                label = "pairs" if row.get("note") else "shops"
                parts.append(f"{label}={row['shopsNeeded']}")
            print("  - " + "，".join(parts))

    fair = analyses["synthetic-fair"]
    pity = analyses["synthetic-pity"]
    ok = (
        fair["conclusion"]["status"] == "synthetic-pipeline-no-detection"
        and pity["conclusion"]["status"] == "synthetic-pipeline-detected"
    )
    if not ok:
        print(
            "\nWARNING: 合成流程自检未达到预期（fair=未检出 / pity=检出），请检查数据与种子。",
            file=sys.stderr,
        )
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
