"""抽牌日志与探索性统计分析（只读分析，不预测下一刷）。

数据模型：一个 JSONL 文件，每行是一条「商店」观测。每条记录必须能追溯到采集方式
（source）与时间（recordedAt）；可选保留截图/证据路径（evidence）。F14 实时识别尚未
确定，这里先提供 manual / csv 入口，并预留 source="ocr" 的字段约定。

分析入口 ``analyze_records`` 只读取记录、输出检验结果；不会写回数据，不读取游戏。
只读统计，不预测下一刷。
"""

from __future__ import annotations

import csv
import json
import os
import random
import re
from collections import Counter, defaultdict
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Iterable

from .drawstats import (
    chi_square_contingency,
    chi_square_goodness,
    cochran_armitage_trend,
    difference_interval,
    fisher_exact_2x2,
    holm_adjust,
    normal_sf,
    pearson_correlation,
    runs_test,
    wilson_interval,
)
from .errors import JccError

SOURCES = ("manual", "csv", "ocr", "synthetic")

SHOP_SIZE = 5
# 云顶 S19 参考口径的等级费用概率（1–10 级，各费用百分比）。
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

# 样本量提示（不是硬性门禁；分析结果里会明确标出是否偏小）。
RECOMMENDED_SHOPS = 500
RECOMMENDED_TRANSITIONS = 200
RECOMMENDED_HITS = 100

DISCLAIMER = "只做统计检验与实验记录，不预测下一刷、不读取游戏、不修改游戏；观测相关不等于可预测。"


class DrawLogError(JccError):
    """抽牌日志/分析输入错误。"""


def _now_iso() -> str:
    return datetime.now(timezone.utc).astimezone().isoformat(timespec="seconds")


def default_store_path() -> Path:
    env = os.environ.get("JCC_DRAW_LOG", "").strip()
    if env:
        return Path(env)
    base = os.environ.get("LOCALAPPDATA") or os.path.expanduser("~/.local/share")
    return Path(base) / "jcc-cli" / "draw-log.jsonl"


def _int_field(value: Any, label: str) -> int:
    try:
        result = int(value)
    except (TypeError, ValueError) as exc:
        raise DrawLogError(f"{label} 必须是整数，收到 {value!r}") from exc
    if result < 0:
        raise DrawLogError(f"{label} 不能为负数")
    return result


def parse_slots_text(text: str, shop_size: int = SHOP_SIZE) -> list[dict[str, Any]]:
    """解析 ``名称:费用|名称:费用...`` 或 ``费用|费用...``；也接受逗号/分号/空白分隔。"""
    raw = "" if text is None else str(text).strip()
    if not raw:
        raise DrawLogError("slots 不能为空")
    parts = [p for p in re.split(r"[|;；，,\s]+", raw) if p]
    if len(parts) != shop_size:
        raise DrawLogError(f"商店应有 {shop_size} 格，实际解析到 {len(parts)} 格：{raw!r}")
    slots: list[dict[str, Any]] = []
    for index, part in enumerate(parts, start=1):
        item = part.strip()
        if ":" in item or "：" in item:
            name, cost_text = re.split(r"[:：]", item, maxsplit=1)
            name = name.strip()
        else:
            name, cost_text = "", item
        cost = _int_field(cost_text.strip(), f"第 {index} 格费用")
        if cost not in (1, 2, 3, 4, 5):
            raise DrawLogError(f"第 {index} 格费用必须在 1–5 内，收到 {cost}")
        slots.append({"slot": index, "name": name, "cost": cost})
    return slots


def _normalize_slots(raw: Any, shop_size: int = SHOP_SIZE) -> list[dict[str, Any]]:
    if isinstance(raw, str):
        return parse_slots_text(raw, shop_size)
    if not isinstance(raw, (list, tuple)):
        raise DrawLogError("slots 必须是数组或字符串")
    if len(raw) != shop_size:
        raise DrawLogError(f"商店应有 {shop_size} 格，实际 {len(raw)} 格")
    slots: list[dict[str, Any]] = []
    for index, item in enumerate(raw, start=1):
        if isinstance(item, str):
            text = item.strip()
            if ":" in text or "：" in text:
                name, cost_text = re.split(r"[:：]", text, maxsplit=1)
            else:
                name, cost_text = "", text
            cost = _int_field(cost_text, f"第 {index} 格费用")
        elif isinstance(item, dict):
            name = str(item.get("name") or "")
            cost = _int_field(item.get("cost"), f"第 {index} 格费用")
        else:
            raise DrawLogError(f"第 {index} 格无法解析：{item!r}")
        if cost not in (1, 2, 3, 4, 5):
            raise DrawLogError(f"第 {index} 格费用必须在 1–5 内，收到 {cost}")
        slots.append({"slot": index, "name": name.strip(), "cost": cost})
    return slots


def normalize_record(raw: Any) -> dict[str, Any]:
    """校验并规范化一条商店记录；保留未知字段以便未来扩展。"""
    if not isinstance(raw, dict):
        raise DrawLogError("记录必须是 JSON 对象")
    data = dict(raw)
    session = str(data.get("session") or data.get("session_id") or "").strip()
    if not session:
        raise DrawLogError("缺少 session")
    if "seq" not in data and "shopIndex" in data:
        data["seq"] = data["shopIndex"]
    if "seq" not in data or data.get("seq") in (None, ""):
        raise DrawLogError("缺少 seq（商店在该会话内的序号）")
    seq = _int_field(data["seq"], "seq")
    if seq <= 0:
        raise DrawLogError("seq 必须从 1 开始")
    level = _int_field(data.get("level"), "level")
    if level not in DEFAULT_LEVEL_ODDS:
        raise DrawLogError(f"level 必须在 1–10 内，收到 {level}")
    source = str(data.get("source") or "manual").strip().lower()
    if source not in SOURCES:
        raise DrawLogError(f"source 必须是 {', '.join(SOURCES)} 之一，收到 {source!r}")
    slots = _normalize_slots(data.get("slots"))

    record: dict[str, Any] = {
        "session": session,
        "seq": seq,
        "level": level,
        "source": source,
        "slots": slots,
    }
    recorded_at = data.get("recordedAt") or data.get("recorded_at")
    if recorded_at:
        record["recordedAt"] = str(recorded_at)
    for source_key, target_key in (
        ("importedFrom", "importedFrom"),
        ("imported_from", "importedFrom"),
        ("importedAt", "importedAt"),
        ("imported_at", "importedAt"),
        ("gameVersion", "gameVersion"),
        ("game_version", "gameVersion"),
        ("notes", "notes"),
        ("evidence", "evidence"),
    ):
        if data.get(source_key) not in (None, ""):
            record[target_key] = data[source_key]
    for key in ("setId", "set_id"):
        if data.get(key) not in (None, ""):
            record["setId"] = _int_field(data[key], "setId")
            break
    for key, value in data.items():
        if key not in record and key not in {
            "session_id",
            "shopIndex",
            "recorded_at",
            "imported_from",
            "imported_at",
            "game_version",
            "set_id",
        }:
            record[key] = value
    return record


def _duplicate_keys(records: Iterable[dict[str, Any]]) -> set[tuple[str, int]]:
    seen: set[tuple[str, int]] = set()
    duplicates: set[tuple[str, int]] = set()
    for record in records:
        key = (record["session"], record["seq"])
        if key in seen:
            duplicates.add(key)
        seen.add(key)
    return duplicates


def _read_jsonl(path: Path) -> list[dict[str, Any]]:
    records: list[dict[str, Any]] = []
    with path.open("r", encoding="utf-8") as handle:
        for line_number, line in enumerate(handle, start=1):
            text = line.strip()
            if not text:
                continue
            try:
                raw = json.loads(text)
            except json.JSONDecodeError as exc:
                raise DrawLogError(f"{path}:{line_number} 不是合法 JSON：{exc}") from exc
            try:
                records.append(normalize_record(raw))
            except DrawLogError as exc:
                raise DrawLogError(f"{path}:{line_number} {exc}") from exc
    return records


def read_csv_records(
    csv_path: Path | str, *, source_default: str = "csv", shop_size: int = SHOP_SIZE
) -> list[dict[str, Any]]:
    """读取 CSV（一行一个商店）：必需列 session, level, slots。

    slots 形如 ``娑娜:5|盖伦:1|...``。可选列：seq、recorded_at、source、set_id、
    game_version、notes、evidence。缺 seq 时按会话从 1 递增。
    """
    path = Path(csv_path)
    if not path.exists():
        raise DrawLogError(f"CSV 文件不存在：{path}")
    records: list[dict[str, Any]] = []
    next_seq: dict[str, int] = {}
    with path.open("r", encoding="utf-8-sig", newline="") as handle:
        reader = csv.DictReader(handle)
        headers = set(reader.fieldnames or [])
        missing = [name for name in ("session", "level", "slots") if name not in headers]
        if missing:
            raise DrawLogError(f"CSV 缺少必需列：{', '.join(missing)}（需要 session, level, slots）")
        for line_number, row in enumerate(reader, start=2):
            session = str(row.get("session") or "").strip()
            if not session:
                raise DrawLogError(f"{path}:{line_number} 缺少 session")
            source = str(row.get("source") or source_default or "csv").strip().lower()
            raw: dict[str, Any] = {
                "session": session,
                "level": row.get("level"),
                "slots": row.get("slots"),
                "source": source,
                "recordedAt": row.get("recorded_at") or row.get("recordedAt") or _now_iso(),
            }
            if str(row.get("seq") or "").strip():
                raw["seq"] = row.get("seq")
            else:
                next_seq[session] = next_seq.get(session, 0) + 1
                raw["seq"] = next_seq[session]
            for csv_key, field in (
                ("set_id", "setId"),
                ("game_version", "gameVersion"),
                ("notes", "notes"),
                ("evidence", "evidence"),
            ):
                if row.get(csv_key) not in (None, ""):
                    raw[field] = row.get(csv_key)
            try:
                records.append(normalize_record(raw))
            except DrawLogError as exc:
                raise DrawLogError(f"{path}:{line_number} {exc}") from exc
    return records


def load_records(path: Path | str, *, allow_missing: bool = False) -> list[dict[str, Any]]:
    """读取 JSONL / JSON 数组 / CSV。只读，不修改文件。"""
    target = Path(path)
    if not target.exists():
        if allow_missing:
            return []
        raise DrawLogError(f"数据文件不存在：{target}")
    if target.suffix.lower() == ".csv":
        return read_csv_records(target)
    if target.suffix.lower() == ".json":
        try:
            data = json.loads(target.read_text(encoding="utf-8"))
        except json.JSONDecodeError as exc:
            raise DrawLogError(f"{target} 不是合法 JSON：{exc}") from exc
        if not isinstance(data, list):
            raise DrawLogError(f"{target} 顶层必须是数组")
        return [normalize_record(item) for item in data]
    return _read_jsonl(target)


def append_records(path: Path | str, records: Iterable[dict[str, Any]]) -> None:
    target = Path(path)
    target.parent.mkdir(parents=True, exist_ok=True)
    with target.open("a", encoding="utf-8", newline="\n") as handle:
        for record in records:
            handle.write(json.dumps(record, ensure_ascii=False, separators=(",", ":")) + "\n")


def _next_seq(existing: Iterable[dict[str, Any]], session: str) -> int:
    values = [r["seq"] for r in existing if r["session"] == session]
    return max(values) + 1 if values else 1


def add_record(
    store_path: Path | str,
    *,
    session: str,
    level: int,
    slots: str | list[Any],
    seq: int | None = None,
    source: str = "manual",
    recorded_at: str | None = None,
    evidence: str | None = None,
    notes: str | None = None,
    set_id: int | None = None,
    game_version: str | None = None,
) -> dict[str, Any]:
    """追加一条手动记录；自动分配会话内下一个 seq。"""
    existing = load_records(store_path, allow_missing=True)
    session = str(session).strip()
    if not session:
        raise DrawLogError("session 不能为空")
    if seq is None:
        seq = _next_seq(existing, session)
    raw: dict[str, Any] = {
        "session": session,
        "seq": seq,
        "level": level,
        "slots": slots,
        "source": source,
        "recordedAt": recorded_at or _now_iso(),
    }
    if evidence:
        raw["evidence"] = evidence
    if notes:
        raw["notes"] = notes
    if set_id is not None:
        raw["setId"] = set_id
    if game_version:
        raw["gameVersion"] = game_version
    record = normalize_record(raw)
    if (record["session"], record["seq"]) in {(r["session"], r["seq"]) for r in existing}:
        raise DrawLogError(f"记录已存在：session={record['session']} seq={record['seq']}")
    append_records(store_path, [record])
    return record


def import_csv(
    csv_path: Path | str,
    store_path: Path | str,
    *,
    source_default: str = "csv",
    shop_size: int = SHOP_SIZE,
) -> dict[str, Any]:
    """把 CSV 导入 JSONL 存储；拒绝与已有记录或文件内重复的 (session, seq)。"""
    existing = load_records(store_path, allow_missing=True)
    incoming = read_csv_records(csv_path, source_default=source_default, shop_size=shop_size)
    all_keys = {(r["session"], r["seq"]) for r in existing}
    now = _now_iso()
    imported: list[dict[str, Any]] = []
    for record in incoming:
        key = (record["session"], record["seq"])
        if key in all_keys:
            raise DrawLogError(f"导入冲突：session={record['session']} seq={record['seq']} 已存在")
        all_keys.add(key)
        record["importedFrom"] = str(csv_path)
        record["importedAt"] = now
        imported.append(record)
    if imported:
        append_records(store_path, imported)
    return {
        "imported": len(imported),
        "csv": str(csv_path),
        "store": str(store_path),
        "sessions": sorted({r["session"] for r in imported}),
    }


# ----------------------------- 统计检验 -----------------------------

def parse_event(spec: str) -> dict[str, Any]:
    """事件定义：``cost>=4``、``cost==4`` / ``cost:4``、``name:娑娜``。"""
    text = str(spec or "").strip()
    lower = text.lower()
    match = re.match(r"^cost\s*>=\s*([1-5])$", lower)
    if match:
        value = int(match.group(1))
        return {"spec": text, "kind": "costGte", "value": value, "label": f"费用≥{value}", "modelKnown": True}
    match = re.match(r"^cost\s*>\s*([1-5])$", lower)
    if match:
        value = int(match.group(1))
        return {
            "spec": text,
            "kind": "costGte",
            "value": value + 1,
            "label": f"费用≥{value + 1}",
            "modelKnown": True,
        }
    match = re.match(r"^cost\s*(?:==?|:)\s*([1-5])$", lower)
    if match:
        value = int(match.group(1))
        return {"spec": text, "kind": "costEq", "value": value, "label": f"费用={value}", "modelKnown": True}
    match = re.match(r"^name\s*:\s*(.+)$", text, re.IGNORECASE)
    if match:
        name = match.group(1).strip()
        if not name:
            raise DrawLogError(f"事件缺少英雄名：{spec!r}")
        return {"spec": text, "kind": "name", "value": name, "label": f"英雄={name}", "modelKnown": False}
    raise DrawLogError(f"无法解析事件 {spec!r}；支持 cost>=4、cost:4、name:英雄名")


def event_intensity(record: dict[str, Any], event: dict[str, Any]) -> int:
    if event["kind"] == "costGte":
        return sum(1 for slot in record["slots"] if slot["cost"] >= event["value"])
    if event["kind"] == "costEq":
        return sum(1 for slot in record["slots"] if slot["cost"] == event["value"])
    target = str(event["value"]).casefold()
    return sum(1 for slot in record["slots"] if str(slot.get("name") or "").casefold() == target)


def model_event_probability(level: int, event: dict[str, Any], shop_size: int = SHOP_SIZE) -> float | None:
    """按公开等级概率模型算「单次商店至少命中 1 张」的概率；未知返回 None。"""
    if not event.get("modelKnown"):
        return None
    row = DEFAULT_LEVEL_ODDS.get(int(level))
    if row is None:
        return None
    if event["kind"] == "costGte":
        per_slot = sum(row[event["value"] - 1 :]) / 100.0
    elif event["kind"] == "costEq":
        per_slot = row[event["value"] - 1] / 100.0
    else:
        return None
    return 1.0 - (1.0 - per_slot) ** shop_size


def _merge_sparse_binary_rows(rows: list[tuple[str, int, int]], min_total: int = 10) -> list[tuple[str, int, int]]:
    """合并样本量过小的相邻行：rows=[(label, n, hits)]。"""
    merged = list(rows)
    while len(merged) > 1 and min(row[1] for row in merged) < min_total:
        index = min(range(len(merged)), key=lambda i: merged[i][1])
        other = index - 1 if index > 0 and (index == len(merged) - 1 or merged[index - 1][1] <= merged[index + 1][1]) else index + 1
        left, right = sorted((index, other))
        label = f"{merged[left][0]},{merged[right][0]}"
        merged[left : right + 1] = [(label, merged[left][1] + merged[right][1], merged[left][2] + merged[right][2])]
    return merged


def _bucket_gap(gap: int) -> str:
    if gap <= 2:
        return str(gap)
    if gap <= 4:
        return "3-4"
    if gap <= 9:
        return "5-9"
    return "10+"


def _gap_score(label: str) -> float:
    if label.endswith("+"):
        return float(label[:-1]) + 1.0
    if "-" in label:
        left, right = label.split("-", 1)
        return (float(left) + float(right)) / 2.0
    return float(label)


def _lag_autocorrelation(
    sessions_series: list[list[int]],
    *,
    max_lag: int,
    permutations: int,
    seed: int,
) -> dict[str, Any]:
    lags = list(range(1, max_lag + 1))

    def lag_r(series_list: list[list[int]], lag: int) -> dict[str, Any]:
        pairs = []
        for series in series_list:
            for i in range(len(series) - lag):
                pairs.append((series[i], series[i + lag]))
        return pearson_correlation(pairs)

    observed = [lag_r(sessions_series, lag) for lag in lags]
    testable = [i for i, item in enumerate(observed) if item["testable"]]
    if not testable:
        return {
            "testable": False,
            "permutations": permutations,
            "lags": [{"lag": lag, **item} for lag, item in zip(lags, observed)],
            "reason": "没有足够长度的会话或序列无变异",
        }
    max_obs = max(abs(observed[i]["r"]) for i in testable)
    counts = [0] * len(lags)
    max_count = 0
    rng = random.Random(seed)
    for _ in range(permutations):
        shuffled = []
        for series in sessions_series:
            copy = list(series)
            rng.shuffle(copy)
            shuffled.append(copy)
        perm_values = []
        for i, lag in enumerate(lags):
            item = lag_r(shuffled, lag)
            if not item["testable"]:
                continue
            perm_values.append(abs(item["r"]))
            if observed[i]["testable"] and abs(item["r"]) >= abs(observed[i]["r"]) - 1e-15:
                counts[i] += 1
        if perm_values and max(perm_values) >= max_obs - 1e-15:
            max_count += 1
    out_lags = []
    for i, (lag, item) in enumerate(zip(lags, observed)):
        entry = {"lag": lag, **item}
        if item["testable"]:
            entry["pValue"] = (counts[i] + 1) / (permutations + 1)
        out_lags.append(entry)
    return {
        "testable": True,
        "permutations": permutations,
        "lags": out_lags,
        "maxAbsR": max_obs,
        "maxStatP": (max_count + 1) / (permutations + 1),
        "note": "对会话内序列做置换，取 1..maxLag 的最大 |r| 作为统计量（控制 lag 族错误率）",
    }


def _empty_result(records: list[dict[str, Any]], event: dict[str, Any], alpha: float) -> dict[str, Any]:
    return {
        "mode": "observational-analysis",
        "readOnly": True,
        "disclaimer": DISCLAIMER,
        "evidence": {
            "status": "no-data",
            "synthetic": False,
            "sources": {},
            "note": "没有记录，不能得出任何游戏机制结论",
        },
        "event": event,
        "sample": {
            "shops": 0,
            "slots": 0,
            "sessions": 0,
            "levels": {},
            "focusLevel": None,
            "transitions": 0,
            "hits": 0,
        },
        "adequacy": {
            "adequate": False,
            "recommendedShops": RECOMMENDED_SHOPS,
            "recommendedTransitions": RECOMMENDED_TRANSITIONS,
            "recommendedHits": RECOMMENDED_HITS,
            "warnings": ["没有样本"],
        },
        "tests": {},
        "multipleTesting": {"alpha": alpha, "families": []},
        "conclusion": {
            "status": "insufficient-evidence",
            "text": "没有样本；不得得出可预测、不可预测或存在偏差的结论。",
            "deviationDetected": False,
        },
    }


def analyze_records(
    records: Iterable[dict[str, Any]],
    *,
    event: str = "cost>=4",
    alpha: float = 0.05,
    permutations: int = 1000,
    seed: int = 20261231,
    max_lag: int = 10,
    focus_level: int | None = None,
) -> dict[str, Any]:
    """对商店序列做探索性检验；只读、不预测、不修改输入。"""
    if not 0 < alpha < 1:
        raise DrawLogError("alpha 必须在 (0, 1) 内")
    if permutations < 19:
        raise DrawLogError("permutations 至少 19（建议 ≥ 500）")
    if max_lag <= 1:
        raise DrawLogError("max_lag 必须大于 1")
    parsed_event = parse_event(event)
    parsed = [normalize_record(record) for record in records]
    duplicates = _duplicate_keys(parsed)
    if duplicates:
        sample = sorted(duplicates)[:3]
        raise DrawLogError(f"存在重复的 (session, seq)：{sample}")
    parsed.sort(key=lambda r: (r["session"], r["seq"]))
    if not parsed:
        return _empty_result(parsed, parsed_event, alpha)

    sessions: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for record in parsed:
        sessions[record["session"]].append(record)
    source_counts = Counter(r.get("source", "manual") for r in parsed)
    synthetic = source_counts.get("synthetic", 0) == len(parsed)
    has_observed = any(r.get("source") != "synthetic" for r in parsed)
    if synthetic:
        evidence_status = "synthetic-only"
    elif has_observed and source_counts.get("synthetic"):
        evidence_status = "mixed"
    else:
        evidence_status = "observed-unverified"
    level_counts = Counter(r["level"] for r in parsed)
    if focus_level is None:
        focus_level = max(level_counts, key=lambda lv: (level_counts[lv], -lv))
    if focus_level not in DEFAULT_LEVEL_ODDS:
        raise DrawLogError("focus_level 必须在 1–10 内")
    focus_records = [r for r in parsed if r["level"] == focus_level]

    for record in parsed:
        record["_intensity"] = event_intensity(record, parsed_event)
        record["_hit"] = 1 if record["_intensity"] > 0 else 0
    for record in focus_records:
        record["_intensity"] = event_intensity(record, parsed_event)
        record["_hit"] = 1 if record["_intensity"] > 0 else 0

    # 序列检验只在「连续且同为 focusLevel」的商店段内进行；遇到换等级或序号缺口就切段。
    focus_runs: list[list[dict[str, Any]]] = []
    for session_records in sessions.values():
        run: list[dict[str, Any]] = []
        for record in session_records:
            if record["level"] != focus_level:
                if run:
                    focus_runs.append(run)
                    run = []
                continue
            if run and record["seq"] != run[-1]["seq"] + 1:
                focus_runs.append(run)
                run = []
            run.append(record)
        if run:
            focus_runs.append(run)
    transitions = sum(max(0, len(run) - 1) for run in focus_runs)
    hits = sum(r["_hit"] for r in parsed)
    focus_hits = sum(r["_hit"] for r in focus_records)

    sample = {
        "shops": len(parsed),
        "slots": sum(len(r["slots"]) for r in parsed),
        "sessions": len(sessions),
        "levels": {str(k): v for k, v in sorted(level_counts.items())},
        "focusLevel": focus_level,
        "focusShops": len(focus_records),
        "transitions": transitions,
        "hits": hits,
        "focusHits": focus_hits,
        "sources": dict(source_counts),
    }

    # 1) 费用分布 vs 公开等级概率模型（分层卡方）。
    per_level_cost: list[dict[str, Any]] = []
    for level in sorted(level_counts):
        level_records = [r for r in parsed if r["level"] == level]
        observed = [0.0] * 5
        for record in level_records:
            for slot in record["slots"]:
                observed[slot["cost"] - 1] += 1
        n_slots = sum(observed)
        probs = [value / 100.0 for value in DEFAULT_LEVEL_ODDS[level]]
        expected = [n_slots * p for p in probs]
        test = chi_square_goodness(observed, expected, labels=[str(c) for c in range(1, 6)])
        per_level_cost.append(
            {
                "level": level,
                "shops": len(level_records),
                "slots": int(n_slots),
                "observed": {str(i + 1): int(observed[i]) for i in range(5)},
                "expected": {str(i + 1): round(expected[i], 3) for i in range(5)},
                "observedRate": {str(i + 1): (observed[i] / n_slots if n_slots else None) for i in range(5)},
                "expectedRate": {str(i + 1): probs[i] for i in range(5)},
                "costCIs": {
                    str(i + 1): wilson_interval(int(observed[i]), int(n_slots), 1.0 - alpha) for i in range(5)
                },
                **test,
            }
        )
    testable_levels = [item for item in per_level_cost if item.get("testable")]
    combined_cost = {
        "testable": bool(testable_levels),
        "chi2": sum(item["chi2"] for item in testable_levels) if testable_levels else None,
        "df": sum(item["df"] for item in testable_levels) if testable_levels else None,
        "pValue": None,
        "levelsTested": [item["level"] for item in testable_levels],
    }
    if testable_levels:
        from .drawstats import chi2_sf

        combined_cost["pValue"] = chi2_sf(combined_cost["chi2"], combined_cost["df"])
    cost_distribution = {"perLevel": per_level_cost, "combinedStratified": combined_cost}

    # 2) 事件命中率与模型校准。
    model_known = bool(parsed_event.get("modelKnown"))
    calibration: dict[str, Any] = {"testable": False, "reason": "事件不是费用事件，缺少可直接对照的公开概率"}
    if model_known:
        expected_hits = 0.0
        variance = 0.0
        for record in parsed:
            p = model_event_probability(record["level"], parsed_event)
            if p is None:
                continue
            expected_hits += p
            variance += p * (1.0 - p)
        if variance > 0:
            observed_rate = hits / len(parsed)
            expected_rate = expected_hits / len(parsed)
            z = (hits - expected_hits) / variance**0.5
            calibration = {
                "testable": True,
                "observedHits": hits,
                "expectedHits": expected_hits,
                "observedRate": observed_rate,
                "expectedRate": expected_rate,
                "observedCI": wilson_interval(hits, len(parsed), 1.0 - alpha),
                "z": z,
                "pValue": 2.0 * normal_sf(abs(z)),
            }
        else:
            calibration = {"testable": False, "reason": "模型期望命中率方差为 0"}

    # 3) 槽位与费用是否相关（只在 focusLevel 上，避免等级混杂）。
    slot_position: dict[str, Any] = {"testable": False, "reason": "focusLevel 样本不足"}
    if len(focus_records) >= 10:
        table = [[0 for _ in range(5)] for _ in range(5)]
        for record in focus_records:
            for slot in record["slots"]:
                table[slot["slot"] - 1][slot["cost"] - 1] += 1
        cost_cols = [c for c in range(5) if sum(table[r][c] for r in range(5)) > 0]
        if len(cost_cols) >= 2:
            reduced = [[row[c] for c in cost_cols] for row in table]
            try:
                test = chi_square_contingency(reduced)
                slot_position = {
                    "level": focus_level,
                    "testable": True,
                    "rows": "slot1..slot5",
                    "costs": [c + 1 for c in cost_cols],
                    **test,
                }
            except Exception as exc:  # noqa: BLE001 - 稀疏/单列时退回不可检验
                slot_position = {"testable": False, "reason": str(exc)}

    # 4) 序列相关性（focusLevel 内）。
    series_sessions = [list(map(lambda r: r["_intensity"], recs)) for recs in focus_runs]
    binary_sessions = [list(map(lambda r: r["_hit"], recs)) for recs in focus_runs]

    lag_tests = _lag_autocorrelation(
        series_sessions, max_lag=max_lag, permutations=permutations, seed=seed
    )

    transitions_table = [[0, 0], [0, 0]]
    for records_in_session in focus_runs:
        for left, right in zip(records_in_session, records_in_session[1:]):
            transitions_table[0 if left["_hit"] else 1][0 if right["_hit"] else 1] += 1
    n11, n10 = transitions_table[0]
    n01, n00 = transitions_table[1]
    if min(n11 + n10, n01 + n00) > 0:
        fisher = fisher_exact_2x2(transitions_table)
        conditional_2x2 = {
            "testable": True,
            "table": {
                "prevHit_nextHit": n11,
                "prevHit_nextNoHit": n10,
                "prevNoHit_nextHit": n01,
                "prevNoHit_nextNoHit": n00,
            },
            "pNextGivenPrevHit": wilson_interval(n11, n11 + n10, 1.0 - alpha) if n11 + n10 else None,
            "pNextGivenPrevNoHit": wilson_interval(n01, n01 + n00, 1.0 - alpha) if n01 + n00 else None,
            "difference": difference_interval(n11, n11 + n10, n01, n01 + n00, 1.0 - alpha)
            if n11 + n10 > 0 and n01 + n00 > 0
            else None,
            **fisher,
        }
    else:
        conditional_2x2 = {"testable": False, "reason": "没有可用的相邻商店转移"}

    intensity_rows: list[tuple[str, int, int]] = []
    for bucket, key in (("0", 0), ("1", 1), ("2+", None)):
        pairs = []
        for records_in_session in focus_runs:
            for left, right in zip(records_in_session, records_in_session[1:]):
                matched = left["_intensity"] == key if key is not None else left["_intensity"] >= 2
                if matched:
                    pairs.append(right["_hit"])
        if pairs:
            intensity_rows.append((bucket, len(pairs), sum(pairs)))
    intensity_rows = _merge_sparse_binary_rows(intensity_rows)
    conditional_intensity: dict[str, Any] = {"testable": False, "reason": "没有可用的相邻商店转移"}
    if len(intensity_rows) >= 2:
        table = [[hits_in_bucket, n - hits_in_bucket] for _, n, hits_in_bucket in intensity_rows]
        try:
            test = chi_square_contingency(table)
            conditional_intensity = {
                "testable": True,
                "buckets": [
                    {
                        "prevIntensity": label,
                        "n": n,
                        "nextHits": hits_in_bucket,
                        "nextHitRate": hits_in_bucket / n if n else None,
                        "nextHitCI": wilson_interval(hits_in_bucket, n, 1.0 - alpha),
                    }
                    for label, n, hits_in_bucket in intensity_rows
                ],
                **test,
            }
        except Exception as exc:  # noqa: BLE001
            conditional_intensity = {"testable": False, "reason": str(exc)}
    runs = runs_test(binary_sessions)

    # 5) 保底/周期：上次命中后的间隔（gap）与本次命中率的关系。
    gap_observations: list[tuple[int, int]] = []
    completed_waits: list[int] = []
    gap_totals: dict[int, list[int]] = defaultdict(lambda: [0, 0])
    for records_in_session in focus_runs:
        last_hit_index: int | None = None
        for index, record in enumerate(records_in_session):
            if last_hit_index is not None:
                gap = index - last_hit_index - 1
                gap_observations.append((gap, record["_hit"]))
                gap_totals[gap][0] += 1
                gap_totals[gap][1] += record["_hit"]
                if record["_hit"]:
                    completed_waits.append(gap)
            if record["_hit"]:
                last_hit_index = index
    gap_rows: list[tuple[str, int, int]] = []
    gap_counts: dict[str, list[int]] = defaultdict(lambda: [0, 0])
    for gap, hit in gap_observations:
        bucket = _bucket_gap(gap)
        gap_counts[bucket][0] += 1
        gap_counts[bucket][1] += hit
    for bucket in ("0", "1", "2", "3-4", "5-9", "10+"):
        if bucket in gap_counts:
            n, hit_count = gap_counts[bucket]
            gap_rows.append((bucket, n, hit_count))
    gap_rows = _merge_sparse_binary_rows(gap_rows)
    baseline_event_prob = model_event_probability(focus_level, parsed_event)
    hazard: dict[str, Any] = {
        "testable": False,
        "riskObservations": len(gap_observations),
        "level": focus_level,
        "baselineModelHitProbability": baseline_event_prob,
        "reason": "没有足够的命中后间隔观测",
    }
    if len(gap_rows) >= 2:
        table = [[hit_count, n - hit_count] for _, n, hit_count in gap_rows]
        try:
            homogeneity = chi_square_contingency(table)
        except Exception as exc:  # noqa: BLE001
            homogeneity = {"error": str(exc)}
        trend_groups = [
            (float(gap), counts[0], counts[1]) for gap, counts in sorted(gap_totals.items())
        ]
        trend = cochran_armitage_trend(trend_groups)
        hazard = {
            "testable": True,
            "riskObservations": len(gap_observations),
            "level": focus_level,
            "baselineModelHitProbability": baseline_event_prob,
            "buckets": [
                {
                    "gap": label,
                    "n": n,
                    "hits": hit_count,
                    "hitRate": hit_count / n if n else None,
                    "hitCI": wilson_interval(hit_count, n, 1.0 - alpha),
                }
                for label, n, hit_count in gap_rows
            ],
            "homogeneity": homogeneity,
            "trend": trend,
        }
    if completed_waits:
        ordered = sorted(completed_waits)
        mid = len(ordered) // 2
        median = ordered[mid] if len(ordered) % 2 else (ordered[mid - 1] + ordered[mid]) / 2.0
        hazard["completedWaits"] = {
            "count": len(ordered),
            "mean": sum(ordered) / len(ordered),
            "median": median,
            "max": ordered[-1],
        }

    tests = {
        "costDistribution": cost_distribution,
        "modelCalibration": calibration,
        "slotPosition": slot_position,
        "sequence": {
            "focusLevel": focus_level,
            "lagAutocorrelation": lag_tests,
            "hitToNextHit": conditional_2x2,
            "nextHitByPrevIntensity": conditional_intensity,
            "runs": runs,
        },
        "pity": {"hazardByGap": hazard, "waitingTimes": hazard.get("completedWaits")},
    }

    # 多重检验：族内 Holm；lag 族由 max-stat 置换控制。
    families: list[dict[str, Any]] = []
    all_entries: list[tuple[str, float, dict[str, Any]]] = []

    def add_family(name: str, entries: list[tuple[str, float, dict[str, Any]]]) -> None:
        if not entries:
            return
        adjusted = holm_adjust([p for _, p, _ in entries])
        items = []
        for (label, p_value, target), adj in zip(entries, adjusted):
            target["adjustedP"] = adj
            target["pValue"] = p_value
            items.append({"name": label, "pValue": p_value, "adjustedP": adj})
            all_entries.append((f"{name}:{label}", p_value, target))
        families.append({"family": name, "alpha": alpha, "tests": items})

    model_entries: list[tuple[str, float, dict[str, Any]]] = []
    for item in per_level_cost:
        if item.get("testable") and item.get("pValue") is not None:
            model_entries.append((f"costFit:level{item['level']}", item["pValue"], item))
    if combined_cost.get("testable") and combined_cost.get("pValue") is not None:
        model_entries.append(("costFit:combinedStratified", combined_cost["pValue"], combined_cost))
    if calibration.get("testable") and calibration.get("pValue") is not None:
        model_entries.append(("eventRateVsModel", calibration["pValue"], calibration))
    if slot_position.get("testable") and slot_position.get("pValue") is not None and slot_position.get("validApproximation"):
        model_entries.append(("slotPositionAssociation", slot_position["pValue"], slot_position))
    add_family("modelFit", model_entries)

    sequence_entries: list[tuple[str, float, dict[str, Any]]] = []
    if lag_tests.get("testable"):
        max_p = lag_tests["maxStatP"]
        lag_tests["pValue"] = max_p
        sequence_entries.append(("lagMaxStat(1..maxLag)", max_p, lag_tests))
    if conditional_2x2.get("testable"):
        sequence_entries.append(("prevHit_to_nextHit(fisher)", conditional_2x2["pValue"], conditional_2x2))
    if conditional_intensity.get("testable") and conditional_intensity.get("validApproximation"):
        sequence_entries.append(("prevIntensity_to_nextHit(chi2)", conditional_intensity["pValue"], conditional_intensity))
    if runs.get("testable"):
        sequence_entries.append(("runsTest", runs["pValue"], runs))
    add_family("sequence", sequence_entries)

    pity_entries: list[tuple[str, float, dict[str, Any]]] = []
    if hazard.get("testable"):
        homogeneity = hazard.get("homogeneity") or {}
        trend = hazard.get("trend") or {}
        if homogeneity.get("pValue") is not None and homogeneity.get("validApproximation"):
            pity_entries.append(("hazardHomogeneityByGap", homogeneity["pValue"], homogeneity))
        if trend.get("testable") and trend.get("pValue") is not None:
            pity_entries.append(("hazardTrendWithGap", trend["pValue"], trend))
    add_family("pity", pity_entries)

    global_adjusted = holm_adjust([p for _, p, _ in all_entries])
    global_items = []
    for (label, p_value, target), adj in zip(all_entries, global_adjusted):
        target["globalAdjustedP"] = adj
        global_items.append({"name": label, "pValue": p_value, "adjustedP": adj})
    adjusted_values = [item["adjustedP"] for item in global_items]
    deviation = bool(adjusted_values) and min(adjusted_values) < alpha
    warnings: list[str] = []
    if len(parsed) < RECOMMENDED_SHOPS:
        warnings.append(f"商店数 {len(parsed)} 低于建议下限 {RECOMMENDED_SHOPS}")
    if transitions < RECOMMENDED_TRANSITIONS:
        warnings.append(f"相邻转移数 {transitions} 低于建议下限 {RECOMMENDED_TRANSITIONS}")
    if focus_hits < RECOMMENDED_HITS:
        warnings.append(f"focusLevel 命中数 {focus_hits} 低于建议下限 {RECOMMENDED_HITS}")
    adequate = not warnings
    adequacy = {
        "adequate": adequate,
        "recommendedShops": RECOMMENDED_SHOPS,
        "recommendedTransitions": RECOMMENDED_TRANSITIONS,
        "recommendedHits": RECOMMENDED_HITS,
        "warnings": warnings,
    }

    if evidence_status == "synthetic-only":
        if deviation:
            conclusion = {
                "status": "synthetic-pipeline-detected",
                "text": "数据集为合成数据：检出的信号仅用于验证分析流程，不是游戏机制结论；不外推、不预测。",
                "deviationDetected": True,
            }
        else:
            conclusion = {
                "status": "synthetic-pipeline-no-detection",
                "text": "数据集为合成数据：流程未检出偏差，仅说明分析流程可用，不能作为游戏不可预测的证明。",
                "deviationDetected": False,
            }
    elif evidence_status == "mixed":
        conclusion = {
            "status": "invalid-mixed-provenance",
            "text": "数据同时含合成与观测来源，不能合并下结论；请分开文件重跑。",
            "deviationDetected": deviation,
        }
    elif evidence_status == "no-data":
        conclusion = {
            "status": "insufficient-evidence",
            "text": "没有样本；不得得出可预测、不可预测或存在偏差的结论。",
            "deviationDetected": False,
        }
    elif deviation:
        conclusion = {
            "status": "deviation-signal-needs-confirmation",
            "text": "当前观测样本在样本内检验中出现显著信号；需用预注册、独立的新样本复现后才能讨论偏差，不能据此预测下一刷。",
            "deviationDetected": True,
        }
    elif not adequate:
        conclusion = {
            "status": "inconclusive-underpowered",
            "text": "样本量不足以检出中等/细微偏差；目前没有显著信号，也不能据此声称不可预测。",
            "deviationDetected": False,
        }
    else:
        conclusion = {
            "status": "no-deviation-detected-in-sample",
            "text": "在本次样本与检验功效范围内未检出偏差；这不是‘不可预测’的证明，也不能用于预测下一刷。",
            "deviationDetected": False,
        }

    return {
        "mode": "observational-analysis",
        "readOnly": True,
        "disclaimer": DISCLAIMER,
        "evidence": {
            "status": evidence_status,
            "synthetic": synthetic,
            "sources": dict(source_counts),
            "note": "真实游戏数据尚未采集；结论只描述当前样本，不预测未来。",
        },
        "event": parsed_event,
        "sample": sample,
        "adequacy": adequacy,
        "tests": tests,
        "multipleTesting": {
            "alpha": alpha,
            "families": families,
            "globalHolm": {"alpha": alpha, "tests": global_items},
            "primaryCriterion": "所有主检验的全局 Holm 校正 p < alpha 才标记为‘检出信号’",
        },
        "conclusion": conclusion,
    }
