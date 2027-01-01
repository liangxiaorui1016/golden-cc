import type { OfficialSeason, OfficialSeasonEntry } from "../../data/types";

export const ALL_TAB = "全部";
export const OTHER_TYPE = "其他";

const TYPE_ORDER = [
  "成型装备",
  "转职纹章",
  "神器装备",
  "光明武器",
  "辅助装备",
  "特殊装备",
  "其他",
  "基础装备",
];

export interface EquipTab {
  value: string;
  label: string;
  count: number;
}

export function equipType(entry: OfficialSeasonEntry): string {
  const raw = String(entry["type"] ?? "").trim();
  if (!raw || raw === "-1") return OTHER_TYPE;
  return raw;
}

function typeRank(type: string): number {
  const index = TYPE_ORDER.indexOf(type);
  return index < 0 ? TYPE_ORDER.indexOf(OTHER_TYPE) + 0.5 : index;
}

function byId(left: OfficialSeasonEntry, right: OfficialSeasonEntry): number {
  const diff = Number(left.id) - Number(right.id);
  if (Number.isFinite(diff) && diff !== 0) return diff;
  return left.name.localeCompare(right.name, "zh");
}

export function equipEntries(season: OfficialSeason | null): OfficialSeasonEntry[] {
  if (!season) return [];
  const seen = new Set<string>();
  const entries: OfficialSeasonEntry[] = [];
  for (const entry of Object.values(season.equips)) {
    if (!entry.name || seen.has(entry.id)) continue;
    seen.add(entry.id);
    entries.push(entry);
  }
  return entries.sort((left, right) => {
    const rank = typeRank(equipType(left)) - typeRank(equipType(right));
    return rank !== 0 ? rank : byId(left, right);
  });
}

export function equipTabs(season: OfficialSeason | null): EquipTab[] {
  const entries = equipEntries(season);
  const counts = new Map<string, number>();
  for (const entry of entries) {
    const type = equipType(entry);
    counts.set(type, (counts.get(type) ?? 0) + 1);
  }
  const types = [...counts.keys()].sort((left, right) => typeRank(left) - typeRank(right));
  return [
    { value: ALL_TAB, label: ALL_TAB, count: entries.length },
    ...types.map((type) => ({ value: type, label: type, count: counts.get(type) ?? 0 })),
  ];
}

export function filterEquips(
  season: OfficialSeason | null,
  tab: string,
  query: string,
): OfficialSeasonEntry[] {
  const keyword = query.trim().toLowerCase();
  const entries = equipEntries(season);
  const scoped = tab === ALL_TAB ? entries : entries.filter((entry) => equipType(entry) === tab);
  if (!keyword) return scoped;
  return scoped.filter((entry) => entry.name.toLowerCase().includes(keyword));
}
