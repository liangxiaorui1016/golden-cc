"""版本变动：官方版本数据 + 官方更新公告的结构化差异。

只列官方版本数据与更新公告中的新增/移除/调整条目，不生成解读、摘要或玩法建议。
解析不确定的条目标 ``confidence=pending``，由调用方显示为「待确认」。
"""

from __future__ import annotations

import datetime as _dt
import re
from difflib import SequenceMatcher
from typing import Any, Iterable

CATEGORIES: list[tuple[str, str]] = [
    ("hero", "英雄"),
    ("equip", "装备"),
    ("trait", "羁绊"),
    ("augment", "海克斯"),
    ("mechanic", "机制"),
]
CATEGORY_LABELS = dict(CATEGORIES)
CHANGE_LABELS = {"added": "新增", "removed": "移除", "adjusted": "数值调整"}
DATA_KINDS = {"chess": "hero", "equip": "equip", "trait": "trait", "hex": "augment"}
DATA_FIELDS: dict[str, tuple[str, ...]] = {
    "chess": ("name", "skillName", "skillDesc"),
    "equip": ("name", "basicDesc", "desc"),
    "hex": ("name", "desc"),
    "trait": ("name", "prefix", "desc", "desc2", "realDesc", "values"),
}
FIELD_LABELS = {
    "name": "名称",
    "skillName": "技能名",
    "skillDesc": "技能描述",
    "basicDesc": "基础属性",
    "desc": "描述",
    "desc2": "效果描述",
    "realDesc": "说明",
    "prefix": "羁绊说明",
    "values": "档位数值",
}
DIRECTION_LABELS = {"buff": "增强", "nerf": "削弱", "mixed": "混合变化", "unknown": "方向待确认"}

_UP_BETTER = (
    "伤害",
    "攻击力",
    "攻击速度",
    "攻速",
    "生命值",
    "生命上限",
    "护盾",
    "治疗",
    "回复",
    "物理加成",
    "法术加成",
    "法强",
    "加成",
    "增幅",
    "减免",
    "减伤",
    "几率",
    "概率",
    "金币",
    "经验",
    "刷新",
    "次数",
    "数量",
    "奖励",
    "效能",
    "名望",
    "护甲",
    "魔抗",
    "魔法抗性",
    "属性",
    "价值",
)
_DOWN_BETTER = ("冷却", "消耗", "费用", "所需", "要求", "门槛", "施法时间", "间隔", "充能时间")
_NUMBER_RE = re.compile(r"-?\d[\d,]*(?:\.\d+)?")
_SECTION_RE = re.compile(r"^【(.+)】$")
_TITLE_VERSION_RE = re.compile(r"(\d+\.\d+[a-zA-Z]?)\s*版本")


def _norm_text(value: Any) -> str:
    return re.sub(r"\s+", "", "" if value is None else str(value))


def _num_strings(value: Any) -> list[str]:
    return [m.group(0) for m in _NUMBER_RE.finditer("" if value is None else str(value))]


def _num_values(value: Any) -> list[float]:
    numbers: list[float] = []
    for token in _num_strings(value):
        try:
            numbers.append(float(token.replace(",", "")))
        except ValueError:
            continue
    return numbers


def _signs(old: list[float], new: list[float]) -> list[int]:
    signs: list[int] = []
    for left, right in zip(old, new):
        if right > left:
            signs.append(1)
        elif right < left:
            signs.append(-1)
        else:
            signs.append(0)
    return signs


def _orientation(label: str, old_nums: list[float]) -> int | None:
    """返回 1 表示数值越高越好，-1 表示越低越好；None 表示无法判断。"""
    text = str(label or "")
    if "初始/最大法力值" in text or ("法力值" in text and len(old_nums) == 2):
        # 双值法力值：初始值越高越好，最大值越低越好；由调用方按位处理。
        return 0
    if "最大法力值" in text:
        return -1
    if any(word in text for word in ("受到伤害", "承受伤害", "受到的伤害", "受伤")):
        return -1
    if any(word in text for word in _DOWN_BETTER):
        return -1
    if any(word in text for word in _UP_BETTER):
        return 1
    if any(word in text for word in ("持续时间", "免疫时间")):
        return 1
    return None


def classify_direction(label: str, old: Any, new: Any) -> str:
    """按属性语义（越高越好/越低越好）与数值方向判定增强/削弱。

    只在属性语义可识别且全部变化方向一致时给出 buff/nerf；否则返回 mixed/unknown。
    """
    old_nums = _num_values(old)
    new_nums = _num_values(new)
    if not old_nums or not new_nums or len(old_nums) != len(new_nums):
        return "unknown"
    text = str(label or "")
    special_mana = "初始/最大法力值" in text or ("法力值" in text and len(old_nums) == 2)
    orientation = _orientation(text, old_nums)
    signs = _signs(old_nums, new_nums)
    if special_mana:
        orientations = [1, -1] if len(old_nums) == 2 else [1]
    elif orientation in (1, -1):
        orientations = [orientation] * len(old_nums)
    else:
        return "unknown"
    verdicts: list[str] = []
    for sign, orient in zip(signs, orientations):
        if sign == 0:
            continue
        verdicts.append("buff" if sign * orient > 0 else "nerf")
    if not verdicts:
        return "unknown"
    if all(v == "buff" for v in verdicts):
        return "buff"
    if all(v == "nerf" for v in verdicts):
        return "nerf"
    return "mixed"


def combine_directions(directions: Iterable[str]) -> str:
    values = [d for d in directions if d and d != "unknown"]
    if not values:
        return "unknown"
    if all(v == "buff" for v in values):
        return "buff"
    if all(v == "nerf" for v in values):
        return "nerf"
    return "mixed"


def aggregate_change_directions(changes: Iterable[dict[str, Any]]) -> str:
    """汇总一组变更的方向；含描述性（无旧/新数值）或方向未知的条目时不给单一增强/削弱。"""
    known: list[str] = []
    uncertain = False
    for change in changes:
        old = change.get("old")
        new = change.get("new")
        if old and new:
            direction = classify_direction(str(change.get("label") or ""), old, new)
            if direction in ("buff", "nerf"):
                known.append(direction)
            else:
                uncertain = True
        else:
            uncertain = True
    base = combine_directions(known)
    if uncertain:
        return "mixed" if base in ("buff", "nerf", "mixed") else "unknown"
    return base


def _has_arrow(line: str) -> bool:
    return "⇒" in line or "->" in line or "→" in line


def _arrow_count(line: str) -> int:
    return line.count("⇒") + line.count("->") + line.count("→")


def _split_arrow(line: str) -> tuple[str, str] | None:
    for sep in ("⇒", "->", "→"):
        if sep in line:
            left, _, right = line.partition(sep)
            return left, right
    return None


def _looks_like_detail(line: str) -> bool:
    if _has_arrow(line):
        return True
    if line.endswith(("。", "！", "；", ";")):
        return True
    if line.startswith(
        (
            "现在",
            "不再",
            "已",
            "将会",
            "能够",
            "提高",
            "降低",
            "移除",
            "新增",
            "调整",
            "修复",
            "改为",
            "重做",
            "优化",
            "每次",
            "每回合",
            "该",
            "当",
            "若",
            "如果",
            "所有",
            "对",
        )
    ):
        return True
    if "，" in line or "," in line:
        return True
    if re.search(r"[：:]\s*[-+\d]", line):
        return True
    return False


def _map_subsection(text: str) -> str:
    if "英雄" in text or ("三星" in text and "费" in text):
        return "hero"
    if "装备" in text:
        return "equip"
    if "羁绊" in text:
        return "trait"
    if "强化符文" in text or "海克斯" in text:
        return "augment"
    return "mechanic"


def _subsection_change(text: str) -> str:
    if "新增" in text or "加入" in text:
        return "added"
    if "移除" in text or "删除" in text:
        return "removed"
    return "adjusted"


def _change_from_line(line: str) -> tuple[dict[str, Any], bool]:
    """解析一行调整内容；返回 (change, 是否解析不确定)。"""
    if not _has_arrow(line):
        return {"label": "", "old": "", "new": "", "text": line}, False
    if _arrow_count(line) != 1:
        return {"label": "", "old": "", "new": "", "text": line}, True
    pair = _split_arrow(line)
    if pair is None:
        return {"label": "", "old": "", "new": "", "text": line}, True
    left, right = pair
    label = ""
    old = left.strip()
    for sep in ("：", ":"):
        if sep in left:
            label, _, old = left.partition(sep)
            label = label.strip()
            old = old.strip()
            break
    new = right.strip()
    if not old or not new:
        return {"label": label, "old": old, "new": new, "text": line}, True
    return {"label": label, "old": old, "new": new, "text": line}, False


def _finish_announcement_item(
    name: str | None,
    details: list[str],
    subsection: str,
    category: str,
    change: str,
    raw: str,
) -> dict[str, Any]:
    changes: list[dict[str, Any]] = []
    pending = not name or not details
    for line in details:
        parsed, uncertain = _change_from_line(line)
        changes.append(parsed)
        pending = pending or uncertain
    numeric = any(c["old"] and c["new"] for c in changes)
    return {
        "category": category,
        "change": change,
        "name": name or "（未具名条目）",
        "changes": changes,
        "detail": "；".join(c["text"] for c in changes if c["text"]),
        "direction": aggregate_change_directions(changes) if change == "adjusted" else "unknown",
        "confidence": "pending" if pending or not name else "confirmed",
        "numeric": numeric,
        "unnamed": not name,
        "raw": raw,
        "sources": [],
    }


def parse_announcement(text: str) -> dict[str, Any]:
    """解析官方更新公告正文里的调整条目（只解析含「调整」的章节）。"""
    lines = [line.strip() for line in str(text or "").splitlines()]
    items: list[dict[str, Any]] = []
    warnings: list[str] = []
    in_adjust = False
    subsection_active = False
    subsection = ""
    category = ""
    current: dict[str, Any] | None = None
    raws: list[str] = []

    def flush() -> None:
        nonlocal current
        if current is None:
            return
        name = current.get("name")
        details = current.get("details") or []
        if name or details:
            items.append(
                _finish_announcement_item(
                    name,
                    details,
                    current.get("subsection") or "",
                    current.get("category") or "mechanic",
                    current.get("change") or "adjusted",
                    "\n".join(current.get("raw") or []),
                )
            )
        current = None

    for line in lines:
        if not line:
            continue
        section_match = _SECTION_RE.match(line)
        if section_match:
            flush()
            section = section_match.group(1)
            in_adjust = "调整" in section
            subsection_active = False
            subsection = ""
            category = ""
            continue
        if not in_adjust:
            continue
        if line.startswith("——"):
            flush()
            subsection = line.lstrip("—").strip()
            subsection_active = any(word in subsection for word in ("调整", "新增", "移除"))
            category = _map_subsection(subsection) if subsection_active else ""
            continue
        if not subsection_active or not subsection or not category:
            continue
        if _looks_like_detail(line) and current is None:
            current = {
                "name": None,
                "details": [line],
                "subsection": subsection,
                "category": category,
                "change": _subsection_change(subsection),
                "raw": [line],
            }
            continue
        if current is not None and _looks_like_detail(line):
            current["details"].append(line)
            current["raw"].append(line)
            continue
        flush()
        current = {
            "name": line,
            "details": [],
            "subsection": subsection,
            "category": category,
            "change": _subsection_change(subsection),
            "raw": [line],
        }
    flush()
    if not items:
        warnings.append("公告中没有解析到「调整」章节的条目")
    return {"items": items, "warnings": warnings}


def _norm_change(change: dict[str, Any]) -> dict[str, Any]:
    return {
        "label": str(change.get("label") or ""),
        "old": str(change.get("old") or ""),
        "new": str(change.get("new") or ""),
        "text": str(change.get("text") or ""),
    }


def _text_diff_changes(old: Any, new: Any) -> list[dict[str, Any]]:
    before = _norm_text(old)
    after = _norm_text(new)
    if before == after:
        return []
    matcher = SequenceMatcher(None, before, after)
    changes: list[dict[str, Any]] = []
    for tag, i1, i2, j1, j2 in matcher.get_opcodes():
        if tag == "equal":
            continue
        # 数字可能只是长数字的一部分（如 105 -> 100 只替换了末位），扩展到完整数字。
        while i1 > 0 and (before[i1 - 1].isdigit() or before[i1 - 1] in ".,"):
            i1 -= 1
        while i2 < len(before) and (before[i2].isdigit() or before[i2] in ".,"):
            i2 += 1
        while j1 > 0 and (after[j1 - 1].isdigit() or after[j1 - 1] in ".,"):
            j1 -= 1
        while j2 < len(after) and (after[j2].isdigit() or after[j2] in ".,"):
            j2 += 1
        old_frag = before[i1:i2].strip()
        new_frag = after[j1:j2].strip()
        if not old_frag and not new_frag:
            continue
        old_tokens = _num_strings(old_frag)
        new_tokens = _num_strings(new_frag)
        if old_tokens and new_tokens and len(old_tokens) == len(new_tokens):
            for old_token, new_token in zip(old_tokens, new_tokens):
                if old_token == new_token:
                    continue
                changes.append(
                    {
                        "label": "描述",
                        "old": old_token,
                        "new": new_token,
                        "text": f"{old_token} ⇒ {new_token}",
                    }
                )
            continue
        changes.append(
            {
                "label": "描述",
                "old": old_frag[:160],
                "new": new_frag[:160],
                "text": f"{old_frag[:80]} ⇒ {new_frag[:80]}",
            }
        )
    return changes


def _combined_item(
    category: str,
    change: str,
    name: str,
    changes: list[dict[str, Any]],
    *,
    confidence: str = "confirmed",
    unnamed: bool = False,
) -> dict[str, Any]:
    return {
        "category": category,
        "change": change,
        "name": name,
        "changes": changes,
        "detail": "；".join(c["text"] for c in changes if c["text"]),
        "direction": aggregate_change_directions(changes) if change == "adjusted" else "unknown",
        "confidence": confidence,
        "numeric": any(c["old"] and c["new"] for c in changes),
        "unnamed": unnamed,
        "sources": [],
    }


def diff_version_data(kind: str, old_rows: dict[str, Any], new_rows: dict[str, Any]) -> list[dict[str, Any]]:
    """比较两个版本的官方数据文件，返回新增/移除/调整条目（不含来源）。"""
    if kind not in DATA_KINDS:
        raise ValueError(f"unknown data kind: {kind}")
    category = DATA_KINDS[kind]
    fields = DATA_FIELDS[kind]
    old_ids = {str(k) for k in old_rows}
    new_ids = {str(k) for k in new_rows}
    items: list[dict[str, Any]] = []
    for row_id in new_ids - old_ids:
        row = new_rows.get(row_id) or next((v for k, v in new_rows.items() if str(k) == row_id), {})
        name = str(row.get("name") or row_id) if isinstance(row, dict) else row_id
        items.append(_combined_item(category, "added", name, []))
    for row_id in old_ids - new_ids:
        row = old_rows.get(row_id) or next((v for k, v in old_rows.items() if str(k) == row_id), {})
        name = str(row.get("name") or row_id) if isinstance(row, dict) else row_id
        items.append(_combined_item(category, "removed", name, []))

    grouped: dict[str, dict[str, Any]] = {}
    order: list[str] = []
    for key in sorted(old_ids & new_ids):
        old_row = old_rows.get(key) or next((v for k, v in old_rows.items() if str(k) == key), {})
        new_row = new_rows.get(key) or next((v for k, v in new_rows.items() if str(k) == key), {})
        if not isinstance(old_row, dict) or not isinstance(new_row, dict):
            continue
        changes: list[dict[str, Any]] = []
        for field in fields:
            old_value = old_row.get(field)
            new_value = new_row.get(field)
            if field == "name":
                old_name = str(old_value or "")
                new_name = str(new_value or "")
                if old_name != new_name:
                    changes.append(
                        {
                            "label": FIELD_LABELS[field],
                            "old": old_name,
                            "new": new_name,
                            "text": f"{old_name} ⇒ {new_name}",
                        }
                    )
                continue
            if _norm_text(old_value) == _norm_text(new_value):
                continue
            field_changes = _text_diff_changes(old_value, new_value)
            for change in field_changes:
                if change["label"] == "描述":
                    change["label"] = FIELD_LABELS.get(field, "描述")
                change["text"] = (
                    f"{change['label']}：{change['text']}" if change["label"] else change["text"]
                )
            changes.extend(field_changes)
        if not changes:
            continue
        name = str(new_row.get("name") or old_row.get("name") or key)
        if name not in grouped:
            grouped[name] = {"category": category, "name": name, "changes": [], "_keys": set()}
            order.append(name)
        target = grouped[name]
        for change in changes:
            key = (change["label"], _norm_text(change["old"]), _norm_text(change["new"]), change["text"])
            if key not in target["_keys"]:
                target["_keys"].add(key)
                target["changes"].append(change)
    for name in order:
        target = grouped[name]
        items.append(_combined_item(category, "adjusted", name, target["changes"]))
    return items


def _change_matches(left: dict[str, Any], right: dict[str, Any]) -> bool:
    if _norm_text(left.get("text")) == _norm_text(right.get("text")):
        return True
    left_old, left_new = left.get("old"), left.get("new")
    right_old, right_new = right.get("old"), right.get("new")
    if left_old and left_new and right_old and right_new:
        if _num_values(left_old) and _num_values(right_old):
            return _num_values(left_old) == _num_values(right_old) and _num_values(
                left_new
            ) == _num_values(right_new)
        return _norm_text(left_old) == _norm_text(right_old) and _norm_text(
            left_new
        ) == _norm_text(right_new)
    return False


def _merge_change_list(target: list[dict[str, Any]], additions: list[dict[str, Any]]) -> None:
    for change in additions:
        if any(_change_matches(existing, change) for existing in target):
            continue
        target.append(change)


def _source_key(source: dict[str, Any]) -> tuple[str, str, str]:
    return (
        str(source.get("kind") or ""),
        str(source.get("announcementId") or ""),
        str(source.get("url") or ""),
    )


def merge_change_items(items: Iterable[dict[str, Any]]) -> list[dict[str, Any]]:
    """按 类别+变化类型+名称 合并公告与版本数据条目，合并来源并去重细节。"""
    merged: dict[tuple[str, str, str], dict[str, Any]] = {}
    order: list[tuple[str, str, str]] = []
    for raw in items:
        category = str(raw.get("category") or "mechanic")
        change = str(raw.get("change") or "adjusted")
        name = str(raw.get("name") or "")
        key = (category, change, name)
        item = {
            "category": category,
            "change": change,
            "name": name,
            "changes": [_norm_change(c) for c in raw.get("changes") or []],
            "direction": raw.get("direction") or "unknown",
            "confidence": raw.get("confidence") or "confirmed",
            "numeric": bool(raw.get("numeric")),
            "unnamed": bool(raw.get("unnamed")),
            "raw": raw.get("raw") or "",
            "sources": [dict(s) for s in raw.get("sources") or [] if isinstance(s, dict)],
        }
        if key not in merged:
            # 公告里的「合成器浪潮(盖伦)」与版本数据里的「合成器浪潮」等价：名称互相包含且
            # 全部细节都能对应上时合并，避免同一处调整重复出现。
            fuzzy_key = None
            if item["changes"]:
                for existing_key, existing in merged.items():
                    if existing_key[0] != category or existing_key[1] != change:
                        continue
                    left_name, right_name = str(existing.get("name") or ""), name
                    if not left_name or not right_name:
                        continue
                    if left_name not in right_name and right_name not in left_name:
                        continue
                    if all(
                        any(_change_matches(done, change_item) for done in existing["changes"])
                        for change_item in item["changes"]
                    ):
                        fuzzy_key = existing_key
                        break
            if fuzzy_key is not None:
                target = merged[fuzzy_key]
                for source in item["sources"]:
                    if all(_source_key(source) != _source_key(s) for s in target["sources"]):
                        target["sources"].append(source)
                target["confidence"] = (
                    "confirmed"
                    if "confirmed" in (target["confidence"], item["confidence"])
                    else "pending"
                )
                continue
            merged[key] = item
            order.append(key)
            continue
        target = merged[key]
        _merge_change_list(target["changes"], item["changes"])
        for source in item["sources"]:
            if all(_source_key(source) != _source_key(s) for s in target["sources"]):
                target["sources"].append(source)
        if target["confidence"] == "pending" and item["confidence"] == "confirmed":
            target["confidence"] = "confirmed"
        target["direction"] = combine_directions([target["direction"], item["direction"]])
        target["numeric"] = target["numeric"] or item["numeric"]
        if item["raw"] and not target["raw"]:
            target["raw"] = item["raw"]
    result: list[dict[str, Any]] = []
    for key in order:
        item = merged[key]
        item["detail"] = "；".join(c["text"] for c in item["changes"] if c["text"])
        if item["change"] == "adjusted":
            item["direction"] = aggregate_change_directions(item["changes"])
        else:
            item["direction"] = "unknown"
        result.append(item)
    return result


def build_groups(items: Iterable[dict[str, Any]]) -> dict[str, dict[str, list[dict[str, Any]]]]:
    groups: dict[str, dict[str, list[dict[str, Any]]]] = {
        category: {"label": label, "added": [], "removed": [], "adjusted": []}
        for category, label in CATEGORIES
    }
    for item in items:
        category = item.get("category")
        change = item.get("change")
        if category in groups and change in ("added", "removed", "adjusted"):
            groups[category][change].append(item)
    return groups


def filter_items(
    items: Iterable[dict[str, Any]],
    categories: Iterable[str] | None = None,
    keyword: str | None = None,
    only: str | None = None,
) -> list[dict[str, Any]]:
    selected = {str(c) for c in categories or [] if str(c)}
    query = str(keyword or "").strip().casefold()
    result: list[dict[str, Any]] = []
    for item in items:
        if selected and item.get("category") not in selected:
            continue
        if only:
            if item.get("change") != "adjusted" or item.get("direction") != only:
                continue
        if query:
            haystack = " ".join(
                [
                    str(item.get("name") or ""),
                    str(item.get("detail") or ""),
                    *[str(c.get("text") or "") for c in item.get("changes") or []],
                ]
            ).casefold()
            if query not in haystack:
                continue
        result.append(item)
    return result


# ---------------- 公告与版本匹配 ----------------


def _parse_date(value: Any) -> _dt.date | None:
    text = str(value or "").strip()[:10]
    try:
        return _dt.date.fromisoformat(text)
    except ValueError:
        return None


def announcement_label(title: str) -> str:
    match = _TITLE_VERSION_RE.search(str(title or ""))
    return match.group(1) if match else ""


def match_announcement(entry: dict[str, Any], news_items: Iterable[dict[str, Any]]) -> dict[str, Any] | None:
    """按版本生效日与公告发布时间匹配该版本的官方更新公告（±1 天窗口）。"""
    start = _parse_date(entry.get("version_start_time"))
    if start is None:
        return None
    candidates: list[tuple[int, int, dict[str, Any]]] = []
    for item in news_items:
        title = str(item.get("title") or "")
        if "版本" not in title or "问题修复" in title:
            continue
        if "更新" not in title and "欢迎来到" not in title:
            continue
        published = _parse_date(item.get("publishTime") or item.get("created"))
        if published is None:
            continue
        delta = (published - start).days
        if -1 <= delta <= 2:
            candidates.append((abs(delta), -published.toordinal(), item))
    if not candidates:
        return None
    candidates.sort(key=lambda pair: (pair[0], pair[1]))
    return candidates[0][2]


def version_info(entry: dict[str, Any], announcement: dict[str, Any] | None) -> dict[str, Any]:
    info = {
        "version": str(entry.get("version") or ""),
        "season": str(entry.get("season") or ""),
        "seasonName": str(entry.get("name") or ""),
        "startDate": str(entry.get("version_start_time") or "")[:10],
    }
    if announcement:
        info["announcement"] = {
            "id": str(announcement.get("id") or ""),
            "title": str(announcement.get("title") or ""),
            "label": announcement_label(str(announcement.get("title") or "")),
            "date": str(
                announcement.get("publishTime") or announcement.get("created") or ""
            )[:10],
        }
    else:
        info["announcement"] = None
    return info
