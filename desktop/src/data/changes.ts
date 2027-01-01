/** 版本变动：官方版本数据与更新公告的结构化差异（不做解读、摘要或玩法建议）。 */

import { fetchJson } from "./http";
import {
  fetchOfficialNews,
  fetchOfficialNewsDetail,
  GTIMG_JS_BASE,
  loadBasicConfig,
  VERSION_CONFIG_URL,
} from "./official";
import type {
  ChangeCategory,
  ChangeDirection,
  ChangeKind,
  VersionChange,
  VersionChangeItem,
  VersionChangeSource,
  VersionChangesResult,
  VersionInfo,
} from "./types";
import mechanicCrestBook from "../../assets/mechanic-crest-book.png";
import mechanicGreedOne from "../../assets/mechanic-greed-1.png";
import mechanicGreedTwo from "../../assets/mechanic-greed-2.png";
import mechanicKeyPiltover from "../../assets/mechanic-key-piltover.png";
import mechanicSmolder from "../../assets/mechanic-smolder.png";
import mechanicUnlockLadder from "../../assets/mechanic-unlock-ladder.png";

export interface VersionEntry {
  mode?: string | number;
  version?: string;
  season?: string;
  name?: string;
  version_start_time?: string;
  is_newest_version?: string | number;
  herourl?: string;
  equipurl?: string;
  hexurl?: string;
  traiturl?: string;
}

export interface NewsLike {
  id: string;
  title: string;
  publishTime?: string;
  created?: string;
}

export const CHANGE_CATEGORIES: { key: ChangeCategory; label: string }[] = [
  { key: "hero", label: "英雄" },
  { key: "equip", label: "装备" },
  { key: "trait", label: "羁绊" },
  { key: "augment", label: "海克斯" },
  { key: "mechanic", label: "机制" },
];

export const CATEGORY_LABELS: Record<ChangeCategory, string> = Object.fromEntries(
  CHANGE_CATEGORIES.map((item) => [item.key, item.label]),
) as Record<ChangeCategory, string>;

export const CHANGE_LABELS: Record<ChangeKind, string> = {
  added: "新增",
  removed: "移除",
  adjusted: "数值调整",
};

export const DIRECTION_LABELS: Record<ChangeDirection, string> = {
  buff: "增强",
  nerf: "削弱",
  mixed: "混合变化",
  unknown: "方向待确认",
};

type DataFileKind = "chess" | "equip" | "hex" | "trait";

const DATA_KINDS: DataFileKind[] = ["chess", "equip", "hex", "trait"];
const DATA_CATEGORY: Record<DataFileKind, ChangeCategory> = {
  chess: "hero",
  equip: "equip",
  hex: "augment",
  trait: "trait",
};
const DATA_FIELD_URL: Record<DataFileKind, keyof VersionEntry> = {
  chess: "herourl",
  equip: "equipurl",
  hex: "hexurl",
  trait: "traiturl",
};
const DATA_FIELDS: Record<DataFileKind, string[]> = {
  chess: ["name", "skillName", "skillDesc"],
  equip: ["name", "basicDesc", "desc"],
  hex: ["name", "desc"],
  trait: ["name", "prefix", "desc", "desc2", "realDesc", "values"],
};
const FIELD_LABELS: Record<string, string> = {
  name: "名称",
  skillName: "技能名",
  skillDesc: "技能描述",
  basicDesc: "基础属性",
  desc: "描述",
  desc2: "效果描述",
  realDesc: "说明",
  prefix: "羁绊说明",
  values: "档位数值",
};

const UP_BETTER = [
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
];
const DOWN_BETTER = ["冷却", "消耗", "费用", "所需", "要求", "门槛", "施法时间", "间隔", "充能时间"];
const NUMBER_RE = /-?\d[\d,]*(?:\.\d+)?/g;
const TITLE_VERSION_RE = /(\d+\.\d+[a-zA-Z]?)\s*版本/;
const SECTION_RE = /^【(.+)】$/;

function textOf(value: unknown): string {
  if (value === undefined || value === null) return "";
  return typeof value === "string" ? value : String(value);
}

function normalizeText(value: unknown): string {
  return textOf(value).replace(/\s+/g, "");
}

export function numericStrings(value: unknown): string[] {
  return textOf(value).match(NUMBER_RE) ?? [];
}

function numericValues(value: unknown): number[] {
  const numbers: number[] = [];
  for (const token of numericStrings(value)) {
    const parsed = Number(token.replace(/,/g, ""));
    if (Number.isFinite(parsed)) numbers.push(parsed);
  }
  return numbers;
}

function orientation(label: string, oldNums: number[]): number | null {
  const text = String(label ?? "");
  if (text.includes("初始/最大法力值") || (text.includes("法力值") && oldNums.length === 2)) return 0;
  if (text.includes("最大法力值")) return -1;
  if (["受到伤害", "承受伤害", "受到的伤害", "受伤"].some((word) => text.includes(word))) return -1;
  if (DOWN_BETTER.some((word) => text.includes(word))) return -1;
  if (UP_BETTER.some((word) => text.includes(word))) return 1;
  if (text.includes("持续时间") || text.includes("免疫时间")) return 1;
  return null;
}

export function classifyDirection(label: string, oldValue: unknown, newValue: unknown): ChangeDirection {
  const oldNums = numericValues(oldValue);
  const newNums = numericValues(newValue);
  if (oldNums.length === 0 || newNums.length === 0 || oldNums.length !== newNums.length) return "unknown";
  const text = String(label ?? "");
  const specialMana = text.includes("初始/最大法力值") || (text.includes("法力值") && oldNums.length === 2);
  const orient = orientation(text, oldNums);
  const orientations: number[] = specialMana
    ? oldNums.length === 2
      ? [1, -1]
      : [1]
    : orient === 1 || orient === -1
      ? oldNums.map(() => orient)
      : [];
  if (orientations.length === 0) return "unknown";
  const verdicts: ChangeDirection[] = [];
  oldNums.forEach((left, index) => {
    const right = newNums[index] ?? left;
    if (right === left) return;
    const sign = right > left ? 1 : -1;
    const direction = sign * (orientations[index] ?? orientations[0] ?? 1) > 0 ? "buff" : "nerf";
    verdicts.push(direction);
  });
  if (verdicts.length === 0) return "unknown";
  if (verdicts.every((item) => item === "buff")) return "buff";
  if (verdicts.every((item) => item === "nerf")) return "nerf";
  return "mixed";
}

export function combineDirections(directions: ChangeDirection[]): ChangeDirection {
  const values = directions.filter((item) => item && item !== "unknown");
  if (values.length === 0) return "unknown";
  if (values.every((item) => item === "buff")) return "buff";
  if (values.every((item) => item === "nerf")) return "nerf";
  return "mixed";
}

export function aggregateChangeDirections(changes: VersionChange[]): ChangeDirection {
  const known: ChangeDirection[] = [];
  let uncertain = false;
  for (const change of changes) {
    if (change.old && change.new) {
      const direction = classifyDirection(change.label, change.old, change.new);
      if (direction === "buff" || direction === "nerf") known.push(direction);
      else uncertain = true;
    } else {
      uncertain = true;
    }
  }
  const base = combineDirections(known);
  if (uncertain) {
    return base === "buff" || base === "nerf" || base === "mixed" ? "mixed" : "unknown";
  }
  return base;
}

function hasArrow(line: string): boolean {
  return line.includes("⇒") || line.includes("->") || line.includes("→");
}

function arrowCount(line: string): number {
  return (line.match(/⇒|->|→/g) ?? []).length;
}

function splitArrow(line: string): [string, string] | null {
  for (const separator of ["⇒", "->", "→"]) {
    if (line.includes(separator)) {
      const index = line.indexOf(separator);
      return [line.slice(0, index), line.slice(index + separator.length)];
    }
  }
  return null;
}

function looksLikeDetail(line: string): boolean {
  if (hasArrow(line)) return true;
  if (line.endsWith("。") || line.endsWith("！") || line.endsWith("；") || line.endsWith(";")) return true;
  if (
    [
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
    ].some((word) => line.startsWith(word))
  ) {
    return true;
  }
  if (line.includes("，") || line.includes(",")) return true;
  return /[：:]\s*[-+\d]/.test(line);
}

function mapSubsection(text: string): ChangeCategory {
  if (text.includes("英雄") || (text.includes("三星") && text.includes("费"))) return "hero";
  if (text.includes("装备")) return "equip";
  if (text.includes("羁绊")) return "trait";
  if (text.includes("强化符文") || text.includes("海克斯")) return "augment";
  return "mechanic";
}

function subsectionChange(text: string): ChangeKind {
  if (text.includes("新增") || text.includes("加入")) return "added";
  if (text.includes("移除") || text.includes("删除")) return "removed";
  return "adjusted";
}

function changeFromLine(line: string): { change: VersionChange; uncertain: boolean } {
  if (!hasArrow(line)) {
    return { change: { label: "", old: "", new: "", text: line }, uncertain: false };
  }
  if (arrowCount(line) !== 1) {
    return { change: { label: "", old: "", new: "", text: line }, uncertain: true };
  }
  const pair = splitArrow(line);
  if (!pair) return { change: { label: "", old: "", new: "", text: line }, uncertain: true };
  let left = pair[0];
  let right = pair[1];
  let label = "";
  for (const separator of ["：", ":"]) {
    if (left.includes(separator)) {
      const index = left.indexOf(separator);
      label = left.slice(0, index).trim();
      left = left.slice(index + separator.length);
      break;
    }
  }
  const oldValue = left.trim();
  const newValue = right.trim();
  if (!oldValue || !newValue) {
    return { change: { label, old: oldValue, new: newValue, text: line }, uncertain: true };
  }
  return { change: { label, old: oldValue, new: newValue, text: line }, uncertain: false };
}

function finishAnnouncementItem(
  name: string | null,
  details: string[],
  category: ChangeCategory,
  change: ChangeKind,
): VersionChangeItem {
  let pending = !name || details.length === 0;
  const changes = details.map((line) => {
    const parsed = changeFromLine(line);
    pending = pending || parsed.uncertain;
    return parsed.change;
  });
  return {
    id: "",
    category,
    change,
    name: name || "（未具名条目）",
    changes,
    detail: changes
      .map((item) => item.text)
      .filter(Boolean)
      .join("；"),
    direction: change === "adjusted" ? aggregateChangeDirections(changes) : "unknown",
    confidence: pending ? "pending" : "confirmed",
    numeric: changes.some((item) => item.old && item.new),
    unnamed: !name,
    sources: [],
  };
}

export interface ParsedAnnouncement {
  items: VersionChangeItem[];
  warnings: string[];
}

/** 只解析含「调整」的官方章节及其下的调整/新增/移除小节。 */
export function parseAnnouncement(text: string): ParsedAnnouncement {
  const lines = textOf(text)
    .split(/\r?\n/)
    .map((line) => line.trim());
  const items: VersionChangeItem[] = [];
  const warnings: string[] = [];
  let inAdjust = false;
  let subsectionActive = false;
  let subsection = "";
  let category: ChangeCategory | "" = "";
  interface Current {
    name: string | null;
    details: string[];
    subsection: string;
    category: ChangeCategory;
    change: ChangeKind;
  }
  let current: Current | null = null;

  const flush = () => {
    if (!current) return;
    items.push(finishAnnouncementItem(current.name, current.details, current.category, current.change));
    current = null;
  };

  for (const line of lines) {
    if (!line) continue;
    const section = SECTION_RE.exec(line);
    if (section) {
      flush();
      inAdjust = section[1].includes("调整");
      subsectionActive = false;
      subsection = "";
      category = "";
      continue;
    }
    if (!inAdjust) continue;
    if (line.startsWith("——")) {
      flush();
      subsection = line.replace(/^—+/, "").trim();
      subsectionActive = ["调整", "新增", "移除"].some((word) => subsection.includes(word));
      category = subsectionActive ? mapSubsection(subsection) : "";
      continue;
    }
    if (!subsectionActive || !subsection || !category) continue;
    if (looksLikeDetail(line) && current === null) {
      current = {
        name: null,
        details: [line],
        subsection,
        category,
        change: subsectionChange(subsection),
      };
      continue;
    }
    if (current && looksLikeDetail(line)) {
      current.details.push(line);
      continue;
    }
    flush();
    current = {
      name: line,
      details: [],
      subsection,
      category,
      change: subsectionChange(subsection),
    };
  }
  flush();
  if (items.length === 0) warnings.push("公告中没有解析到「调整」章节的条目");
  return { items, warnings };
}

function diffTextChanges(oldValue: unknown, newValue: unknown, label: string): VersionChange[] {
  const before = normalizeText(oldValue);
  const after = normalizeText(newValue);
  if (before === after) return [];
  let prefix = 0;
  const maxPrefix = Math.min(before.length, after.length);
  while (prefix < maxPrefix && before[prefix] === after[prefix]) prefix += 1;
  let suffix = 0;
  const maxSuffix = Math.min(before.length, after.length) - prefix;
  while (
    suffix < maxSuffix &&
    before[before.length - 1 - suffix] === after[after.length - 1 - suffix]
  ) {
    suffix += 1;
  }
  let oldStart = prefix;
  let oldEnd = before.length - suffix;
  let newStart = prefix;
  let newEnd = after.length - suffix;
  while (oldStart > 0 && (/\d/.test(before[oldStart - 1]) || ".,".includes(before[oldStart - 1]))) oldStart -= 1;
  while (oldEnd < before.length && (/\d/.test(before[oldEnd]) || ".,".includes(before[oldEnd]))) oldEnd += 1;
  while (newStart > 0 && (/\d/.test(after[newStart - 1]) || ".,".includes(after[newStart - 1]))) newStart -= 1;
  while (newEnd < after.length && (/\d/.test(after[newEnd]) || ".,".includes(after[newEnd]))) newEnd += 1;
  const oldFragment = before.slice(oldStart, oldEnd);
  const newFragment = after.slice(newStart, newEnd);
  if (!oldFragment && !newFragment) return [];
  const oldTokens = numericStrings(oldFragment);
  const newTokens = numericStrings(newFragment);
  if (oldTokens.length > 0 && oldTokens.length === newTokens.length) {
    const changes: VersionChange[] = [];
    oldTokens.forEach((oldToken, index) => {
      const newToken = newTokens[index] ?? oldToken;
      if (oldToken === newToken) return;
      changes.push({ label, old: oldToken, new: newToken, text: `${oldToken} ⇒ ${newToken}` });
    });
    if (changes.length > 0) return changes;
  }
  return [
    {
      label,
      old: oldFragment.slice(0, 160),
      new: newFragment.slice(0, 160),
      text: `${oldFragment.slice(0, 80)} ⇒ ${newFragment.slice(0, 80)}`,
    },
  ];
}

function combinedItem(
  category: ChangeCategory,
  change: ChangeKind,
  name: string,
  changes: VersionChange[],
  confidence: "confirmed" | "pending" = "confirmed",
  unnamed = false,
  art: { picture?: string; price?: number } = {},
): VersionChangeItem {
  const item: VersionChangeItem = {
    id: "",
    category,
    change,
    name,
    changes,
    detail: changes
      .map((item) => item.text)
      .filter(Boolean)
      .join("；"),
    direction: change === "adjusted" ? aggregateChangeDirections(changes) : "unknown",
    confidence,
    numeric: changes.some((item) => item.old && item.new),
    unnamed,
    sources: [],
  };
  if (art.picture) item.picture = art.picture;
  if (art.price) item.price = art.price;
  return item;
}

/** 官方版本数据行中的美术资源（头像/装备/羁绊/海克斯图标）与英雄费用。 */
function rowArt(row: Record<string, unknown> | undefined): { picture?: string; price?: number } {
  if (!row) return {};
  const raw = textOf(row["picture"]) || textOf(row["icon"]);
  const picture = /^https?:\/\//.test(raw) ? raw : undefined;
  const priceNumber = Number(textOf(row["price"]));
  const price = Number.isFinite(priceNumber) && priceNumber > 0 && priceNumber <= 5 ? priceNumber : undefined;
  return { picture, price };
}

export type ChangeArt = { picture?: string; price?: number };

const MECHANIC_LOCAL_ART: Record<string, string> = {
  "皮尔特沃夫秩序钥匙": mechanicKeyPiltover.url,
  "斯莫德": mechanicSmolder.url,
  "解锁天梯": mechanicUnlockLadder.url,
  "纹章之书II": mechanicCrestBook.url,
  "贪欲恶魔I": mechanicGreedOne.url,
  "贪欲恶魔II": mechanicGreedTwo.url,
};
const MECHANIC_SOURCE_CATEGORIES: ChangeCategory[] = ["augment", "equip", "trait", "hero"];
const TIER_SUFFIX_RE = /(?:[+＋]|[ⅠⅡⅢⅣⅤⅥ]|[IVX]{1,3})$/u;

function baseName(name: unknown): string {
  return normalizeText(name).replace(/密钥/g, "钥匙");
}

export function mechanicKey(name: unknown): string {
  let key = baseName(name);
  for (let round = 0; round < 2; round += 1) {
    const next = key.replace(TIER_SUFFIX_RE, "");
    if (!next || next === key) break;
    key = next;
  }
  return key;
}

export function localMechanicArt(name: string): string | undefined {
  return MECHANIC_LOCAL_ART[baseName(name)];
}

function collectArtByName(map: Map<string, ChangeArt>, rows: Record<string, unknown>): void {
  for (const value of Object.values(rows)) {
    if (!value || typeof value !== "object") continue;
    const row = value as Record<string, unknown>;
    const key = baseName(row["name"]);
    if (!key || map.has(key)) continue;
    const art = rowArt(row);
    if (art.picture || art.price) map.set(key, art);
  }
}

export function artMapOf(rows: Record<string, unknown>): Map<string, ChangeArt> {
  const map = new Map<string, ChangeArt>();
  collectArtByName(map, rows);
  return map;
}

export function lookupArtByName(map: Map<string, ChangeArt> | undefined, name: string): ChangeArt | undefined {
  if (!map) return undefined;
  const exact = map.get(baseName(name));
  if (exact) return exact;
  const key = mechanicKey(name);
  if (key.length < 2) return undefined;
  let fuzzy: ChangeArt | undefined;
  for (const [candidate, art] of map) {
    const other = mechanicKey(candidate);
    if (other.length < 2) continue;
    if (other === key) return art;
    if (!fuzzy && (key.includes(other) || other.includes(key))) fuzzy = art;
  }
  return fuzzy;
}

export function mechanicArt(
  name: string,
  artByCategory: Map<ChangeCategory, Map<string, ChangeArt>>,
): ChangeArt {
  const local = localMechanicArt(name);
  if (local) return { picture: local };
  for (const category of MECHANIC_SOURCE_CATEGORIES) {
    const art = lookupArtByName(artByCategory.get(category), name);
    if (art?.picture) return { picture: art.picture };
  }
  return {};
}

export function diffVersionData(
  kind: DataFileKind,
  oldRows: Record<string, unknown>,
  newRows: Record<string, unknown>,
): VersionChangeItem[] {
  const category = DATA_CATEGORY[kind];
  const fields = DATA_FIELDS[kind];
  const oldIds = new Set(Object.keys(oldRows));
  const newIds = new Set(Object.keys(newRows));
  const items: VersionChangeItem[] = [];
  for (const id of newIds) {
    if (oldIds.has(id)) continue;
    const row = newRows[id] as Record<string, unknown> | undefined;
    items.push(
      combinedItem(category, "added", textOf(row?.["name"]) || id, [], "confirmed", false, rowArt(row)),
    );
  }
  for (const id of oldIds) {
    if (newIds.has(id)) continue;
    const row = oldRows[id] as Record<string, unknown> | undefined;
    items.push(
      combinedItem(category, "removed", textOf(row?.["name"]) || id, [], "confirmed", false, rowArt(row)),
    );
  }
  const grouped = new Map<
    string,
    { changes: VersionChange[]; keys: Set<string>; art: { picture?: string; price?: number } }
  >();
  const order: string[] = [];
  for (const id of Array.from(oldIds).sort()) {
    if (!newIds.has(id)) continue;
    const oldRow = (oldRows[id] ?? {}) as Record<string, unknown>;
    const newRow = (newRows[id] ?? {}) as Record<string, unknown>;
    const changes: VersionChange[] = [];
    for (const field of fields) {
      const oldValue = oldRow[field];
      const newValue = newRow[field];
      if (field === "name") {
        const oldName = textOf(oldValue);
        const newName = textOf(newValue);
        if (oldName !== newName) {
          changes.push({
            label: FIELD_LABELS[field] ?? field,
            old: oldName,
            new: newName,
            text: `${oldName} ⇒ ${newName}`,
          });
        }
        continue;
      }
      if (normalizeText(oldValue) === normalizeText(newValue)) continue;
      for (const change of diffTextChanges(oldValue, newValue, FIELD_LABELS[field] ?? "描述")) {
        changes.push(
          change.label
            ? { ...change, text: `${change.label}：${change.text}` }
            : change,
        );
      }
    }
    if (changes.length === 0) continue;
    const name = textOf(newRow["name"]) || textOf(oldRow["name"]) || id;
    if (!grouped.has(name)) {
      grouped.set(name, { changes: [], keys: new Set<string>(), art: {} });
      order.push(name);
    }
    const target = grouped.get(name);
    if (!target) continue;
    const newArt = rowArt(newRow);
    const oldArt = rowArt(oldRow);
    if (!target.art.picture) target.art.picture = newArt.picture ?? oldArt.picture;
    if (!target.art.price) target.art.price = newArt.price ?? oldArt.price;
    for (const change of changes) {
      const key = `${change.label}\u0000${normalizeText(change.old)}\u0000${normalizeText(change.new)}\u0000${change.text}`;
      if (target.keys.has(key)) continue;
      target.keys.add(key);
      target.changes.push(change);
    }
  }
  for (const name of order) {
    const target = grouped.get(name);
    if (target) items.push(combinedItem(category, "adjusted", name, target.changes, "confirmed", false, target.art));
  }
  return items;
}

function changeMatches(left: VersionChange, right: VersionChange): boolean {
  if (normalizeText(left.text) === normalizeText(right.text)) return true;
  if (left.old && left.new && right.old && right.new) {
    const leftNums = numericValues(left.old);
    const rightNums = numericValues(right.old);
    if (leftNums.length > 0 && rightNums.length > 0) {
      const leftNew = numericValues(left.new);
      const rightNew = numericValues(right.new);
      return (
        leftNums.length === rightNums.length &&
        leftNums.every((value, index) => value === rightNums[index]) &&
        leftNew.length === rightNew.length &&
        leftNew.every((value, index) => value === rightNew[index])
      );
    }
    return normalizeText(left.old) === normalizeText(right.old) && normalizeText(left.new) === normalizeText(right.new);
  }
  return false;
}

function sourceKey(source: VersionChangeSource): string {
  return `${source.kind}\u0000${source.announcementId ?? ""}\u0000${source.url ?? ""}`;
}

function mergeSourceList(target: VersionChangeSource[], additions: VersionChangeSource[]): void {
  for (const source of additions) {
    if (!target.some((existing) => sourceKey(existing) === sourceKey(source))) target.push(source);
  }
}

function mergeChangeList(target: VersionChange[], additions: VersionChange[]): void {
  for (const change of additions) {
    if (!target.some((existing) => changeMatches(existing, change))) target.push({ ...change });
  }
}

function fillArt(target: VersionChangeItem, source: VersionChangeItem): void {
  if (!target.picture && source.picture) target.picture = source.picture;
  if (!target.price && source.price) target.price = source.price;
}

export function mergeChangeItems(items: VersionChangeItem[]): VersionChangeItem[] {
  const merged = new Map<string, VersionChangeItem>();
  const order: string[] = [];
  for (const raw of items) {
    const key = `${raw.category}\u0000${raw.change}\u0000${raw.name}`;
    const item: VersionChangeItem = {
      ...raw,
      changes: raw.changes.map((change) => ({ ...change })),
      sources: raw.sources.map((source) => ({ ...source })),
    };
    if (!merged.has(key)) {
      let fuzzyKey: string | null = null;
      if (item.changes.length > 0) {
        for (const [existingKey, existing] of merged) {
          if (existing.category !== item.category || existing.change !== item.change) continue;
          const left = existing.name;
          const right = item.name;
          if (!left || !right || (!left.includes(right) && !right.includes(left))) continue;
          if (item.changes.every((change) => existing.changes.some((done) => changeMatches(done, change)))) {
            fuzzyKey = existingKey;
            break;
          }
        }
      }
      if (fuzzyKey) {
        const target = merged.get(fuzzyKey);
        if (target) {
          mergeSourceList(target.sources, item.sources);
          fillArt(target, item);
          target.confidence =
            target.confidence === "confirmed" || item.confidence === "confirmed" ? "confirmed" : "pending";
        }
        continue;
      }
      merged.set(key, item);
      order.push(key);
      continue;
    }
    const target = merged.get(key);
    if (!target) continue;
    mergeChangeList(target.changes, item.changes);
    mergeSourceList(target.sources, item.sources);
    fillArt(target, item);
    if (target.confidence === "pending" && item.confidence === "confirmed") target.confidence = "confirmed";
    target.numeric = target.numeric || item.numeric;
    target.direction = combineDirections([target.direction, item.direction]);
  }
  const result: VersionChangeItem[] = [];
  for (const key of order) {
    const item = merged.get(key);
    if (!item) continue;
    item.detail = item.changes
      .map((change) => change.text)
      .filter(Boolean)
      .join("；");
    item.direction = item.change === "adjusted" ? aggregateChangeDirections(item.changes) : "unknown";
    result.push(item);
  }
  const seen = new Map<string, number>();
  for (const item of result) {
    const base = `${item.category}:${item.change}:${item.name}`;
    const count = (seen.get(base) ?? 0) + 1;
    seen.set(base, count);
    item.id = count === 1 ? base : `${base}#${count}`;
  }
  return result;
}

export interface ChangeFilter {
  category: ChangeCategory | "all";
  keyword: string;
  only: "all" | "buff" | "nerf";
}

export function filterChangeItems(items: VersionChangeItem[], filter: ChangeFilter): VersionChangeItem[] {
  const query = filter.keyword.trim().toLowerCase();
  return items.filter((item) => {
    if (filter.category !== "all" && item.category !== filter.category) return false;
    if (filter.only !== "all") {
      if (item.change !== "adjusted" || item.direction !== filter.only) return false;
    }
    if (query) {
      const haystack = [item.name, item.detail, ...item.changes.map((change) => change.text)]
        .join(" ")
        .toLowerCase();
      if (!haystack.includes(query)) return false;
    }
    return true;
  });
}

export interface ChangeGroup {
  category: ChangeCategory;
  label: string;
  added: VersionChangeItem[];
  removed: VersionChangeItem[];
  adjusted: VersionChangeItem[];
  total: number;
}

export function groupChangeItems(items: VersionChangeItem[]): ChangeGroup[] {
  const groups = CHANGE_CATEGORIES.map(({ key, label }) => ({
    category: key,
    label,
    added: [] as VersionChangeItem[],
    removed: [] as VersionChangeItem[],
    adjusted: [] as VersionChangeItem[],
    total: 0,
  }));
  const byCategory = new Map(groups.map((group) => [group.category, group]));
  for (const item of items) {
    const group = byCategory.get(item.category);
    if (!group) continue;
    group[item.change].push(item);
    group.total += 1;
  }
  return groups.filter((group) => group.total > 0);
}

// ---------------------------------------------------------------------------
// 官方版本与公告匹配
// ---------------------------------------------------------------------------

function versionScore(version: string): number[] {
  return (version.match(/\d+/g) ?? []).map((part) => Number.parseInt(part, 10));
}

function isNewerVersion(a: string, b: string): boolean {
  const left = versionScore(a);
  const right = versionScore(b);
  const length = Math.max(left.length, right.length);
  for (let i = 0; i < length; i += 1) {
    const l = left[i] ?? 0;
    const r = right[i] ?? 0;
    if (l !== r) return l > r;
  }
  return false;
}

export function announcementLabel(title: string): string {
  const match = TITLE_VERSION_RE.exec(String(title ?? ""));
  return match ? match[1] : "";
}

function dayNumber(value: unknown): number | null {
  const text = textOf(value).slice(0, 10);
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(text);
  if (!match) return null;
  return Date.UTC(Number(match[1]), Number(match[2]) - 1, Number(match[3])) / 86400000;
}

export function matchAnnouncement(entry: VersionEntry, newsItems: NewsLike[]): NewsLike | null {
  const start = dayNumber(entry.version_start_time);
  if (start === null) return null;
  const candidates: { delta: number; order: number; item: NewsLike }[] = [];
  for (const item of newsItems) {
    const title = item.title || "";
    if (!title.includes("版本") || title.includes("问题修复")) continue;
    if (!title.includes("更新") && !title.includes("欢迎来到")) continue;
    const published = dayNumber(item.publishTime || item.created);
    if (published === null) continue;
    const delta = published - start;
    if (delta >= -1 && delta <= 2) candidates.push({ delta, order: -published, item });
  }
  if (candidates.length === 0) return null;
  candidates.sort((a, b) => Math.abs(a.delta) - Math.abs(b.delta) || a.order - b.order);
  return candidates[0].item;
}

function versionInfo(entry: VersionEntry, announcement: NewsLike | null): VersionInfo {
  const info: VersionInfo = {
    version: textOf(entry.version),
    season: textOf(entry.season),
    seasonName: textOf(entry.name),
    startDate: textOf(entry.version_start_time).slice(0, 10),
    announcement: null,
  };
  if (announcement) {
    info.announcement = {
      id: textOf(announcement.id),
      title: textOf(announcement.title),
      label: announcementLabel(announcement.title),
      date: textOf(announcement.publishTime || announcement.created).slice(0, 10),
    };
  }
  return info;
}

async function loadRows(
  entry: VersionEntry,
  field: keyof VersionEntry,
  signal?: AbortSignal,
): Promise<Record<string, unknown>> {
  const relative = entry[field];
  if (!relative || typeof relative !== "string") throw new Error("版本配置缺少数据地址");
  const payload = await fetchJson<{ data?: unknown }>(GTIMG_JS_BASE + relative, { signal });
  const raw = payload?.data;
  if (Array.isArray(raw)) {
    const rows: Record<string, unknown> = {};
    raw.forEach((row, index) => {
      if (row && typeof row === "object") {
        const id = textOf((row as Record<string, unknown>)["id"]) || String(index);
        rows[id] = row;
      }
    });
    return rows;
  }
  if (raw && typeof raw === "object") return raw as Record<string, unknown>;
  return {};
}

async function loadVersionEntries(signal?: AbortSignal): Promise<VersionEntry[]> {
  const payload = await fetchJson<VersionEntry[]>(VERSION_CONFIG_URL, { signal });
  if (!Array.isArray(payload)) return [];
  const basic = await loadBasicConfig(signal);
  const mode = String(basic.mode ?? "");
  const season = String(basic.season ?? "");
  return payload
    .filter(
      (entry) =>
        String(entry.mode ?? "") === mode && (season === "" || String(entry.season ?? "") === season),
    )
    .sort((a, b) => {
      const dateA = textOf(a.version_start_time);
      const dateB = textOf(b.version_start_time);
      if (dateA !== dateB) return dateA < dateB ? -1 : 1;
      const left = textOf(a.version);
      const right = textOf(b.version);
      if (left === right) return 0;
      return isNewerVersion(left, right) ? 1 : -1;
    });
}

/** 当前官方版本 vs 上一官方版本的结构化变动。 */
export async function loadVersionChanges(signal?: AbortSignal): Promise<VersionChangesResult> {
  const entries = await loadVersionEntries(signal);
  if (entries.length < 2) throw new Error("当前赛季版本不足两个，无法比较");
  const toEntry = entries[entries.length - 1];
  const fromEntry = entries[entries.length - 2];
  const news = await fetchOfficialNews(0, 80, signal);
  const toAnnouncement = matchAnnouncement(toEntry, news.items);
  const fromAnnouncement = matchAnnouncement(fromEntry, news.items);
  const warnings: string[] = [];
  const announcementItems: VersionChangeItem[] = [];
  if (!toAnnouncement) {
    warnings.push("未找到当前版本对应的官方更新公告，仅比较官方版本数据");
  } else {
    try {
      const detail = await fetchOfficialNewsDetail(toAnnouncement.id, signal);
      const parsed = parseAnnouncement(detail.text);
      warnings.push(...parsed.warnings);
      const source: VersionChangeSource = {
        kind: "announcement",
        announcementId: toAnnouncement.id,
        title: toAnnouncement.title,
        version: textOf(toEntry.version),
        versionLabel: announcementLabel(toAnnouncement.title),
        date: textOf(toAnnouncement.publishTime || toAnnouncement.created).slice(0, 10) ||
          textOf(toEntry.version_start_time).slice(0, 10),
      };
      for (const item of parsed.items) {
        item.sources = [{ ...source }];
        announcementItems.push(item);
      }
    } catch {
      warnings.push("官方更新公告正文读取失败，仅比较官方版本数据");
    }
  }

  const dataItems: VersionChangeItem[] = [];
  const artByCategory = new Map<ChangeCategory, Map<string, { picture?: string; price?: number }>>();
  let failedFiles = 0;
  for (const kind of DATA_KINDS) {
    try {
      const [oldRows, newRows] = await Promise.all([
        loadRows(fromEntry, DATA_FIELD_URL[kind], signal),
        loadRows(toEntry, DATA_FIELD_URL[kind], signal),
      ]);
      const items = diffVersionData(kind, oldRows, newRows);
      const artMap = new Map<string, { picture?: string; price?: number }>();
      collectArtByName(artMap, newRows);
      collectArtByName(artMap, oldRows);
      artByCategory.set(DATA_CATEGORY[kind], artMap);
      const relative = textOf(toEntry[DATA_FIELD_URL[kind]]);
      const source: VersionChangeSource = {
        kind: "versionData",
        file: `${kind}.js`,
        version: textOf(toEntry.version),
        date: textOf(toEntry.version_start_time).slice(0, 10),
        url: relative ? GTIMG_JS_BASE + relative : "",
        title: `官方版本数据 ${kind}.js`,
      };
      for (const item of items) {
        item.sources = [{ ...source }];
        dataItems.push(item);
      }
    } catch {
      failedFiles += 1;
      warnings.push(`官方版本数据 ${kind}.js 读取失败，该类仅保留公告条目`);
    }
  }
  if (failedFiles === DATA_KINDS.length && announcementItems.length === 0) {
    throw new Error("版本变动解析失败：官方版本数据与更新公告均不可用");
  }
  const merged = mergeChangeItems([...announcementItems, ...dataItems]);
  // 公告解析出的条目本身没有图片：按名称回填官方版本数据里的美术资源。
  for (const item of merged) {
    if (item.picture && item.price) continue;
    const art =
      item.category === "mechanic"
        ? mechanicArt(item.name, artByCategory)
        : lookupArtByName(artByCategory.get(item.category), item.name);
    if (!art) continue;
    if (!item.picture && art.picture) item.picture = art.picture;
    if (!item.price && art.price) item.price = art.price;
  }
  return {
    from: versionInfo(fromEntry, fromAnnouncement),
    to: versionInfo(toEntry, toAnnouncement),
    items: merged,
    warnings,
    notes: [
      "只列官方版本数据与更新公告中的新增、移除与调整条目，不生成解读、摘要或玩法建议。",
      "增强/削弱按属性语义与数值方向判定；无法判定的标为「方向待确认」。",
      "未具名或无法结构化解析的公告条目标为「待确认」。",
    ],
  };
}
