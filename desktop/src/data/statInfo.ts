/** 资料库详情与悬浮说明：把统计行和官方的说明、合成表、羁绊档位、所属英雄对应起来。 */
import type {
  EquipStatsRow,
  HexStatsRow,
  OfficialSeason,
  OfficialSeasonEntry,
  TraitStatsRow,
} from "./types";

export type StatDetailKind = "equip" | "hex" | "trait";
export type StatDetailRow = EquipStatsRow | HexStatsRow | TraitStatsRow;

export interface StatTraitTier {
  level: string;
  threshold: string;
  text: string;
}

export interface StatRecipePart {
  name: string;
  picture?: string;
}

export interface StatTraitHero {
  name: string;
  picture?: string;
  price?: number;
}

function clean(value: unknown): string {
  return typeof value === "string" ? value.replace(/\s+/g, " ").trim() : "";
}

export function equipEntry(
  season: OfficialSeason | null,
  equipId: string | number,
  name?: string,
): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const direct = season.equips[String(equipId)];
  if (direct) return direct;
  return name ? Object.values(season.equips).find((entry) => entry.name === name) : undefined;
}

export function hexEntry(
  season: OfficialSeason | null,
  hexId: string | number,
  name?: string,
): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const direct = season.hexes[String(hexId)];
  if (direct) return direct;
  return name ? Object.values(season.hexes).find((entry) => entry.name === name) : undefined;
}

/** 羁绊的官方档位行（按等级排序）；优先按 checkId / id 对应，找不到再按名称。 */
export function traitTierEntries(
  season: OfficialSeason | null,
  traitId: string | number | undefined,
  name?: string,
): OfficialSeasonEntry[] {
  if (!season) return [];
  const id = String(traitId ?? "").trim();
  const entries = Object.values(season.traits);
  let rows = id
    ? entries.filter(
        (entry) => String(entry["checkId"] ?? "") === id || String(entry.id ?? "") === id,
      )
    : [];
  if (rows.length === 0 && name) rows = entries.filter((entry) => entry.name === name);
  return rows.sort((left, right) => Number(left["level"] ?? 0) - Number(right["level"] ?? 0));
}

export function equipDescription(entry: OfficialSeasonEntry | undefined): string {
  if (!entry) return "";
  const basic = clean(entry["basicDesc"]);
  const desc = clean(entry["desc"]);
  if (!basic) return desc;
  if (!desc) return basic;
  return `${basic}。${desc}`;
}

export function hexDescription(entry: OfficialSeasonEntry | undefined): string {
  return entry ? clean(entry["desc"]) : "";
}

export function traitDescription(entries: OfficialSeasonEntry[]): string {
  const first = entries[0];
  if (!first) return "";
  const prefix = clean(first["prefix"]);
  if (prefix) return prefix;
  return clean(first["desc"]).replace(/\{\d+\}/g, "");
}

export function traitTiers(entries: OfficialSeasonEntry[]): StatTraitTier[] {
  return entries.map((entry, index) => {
    const level = clean(entry["level"]) || String(index + 1);
    const threshold =
      clean(entry["num"]) || clean(entry["numList"]).split("|")[index] || String(index + 1);
    let body = clean(entry["realDesc"]);
    if (!body) {
      const parts = clean(entry["desc2"]).split("|");
      body = parts[index] ?? "";
    }
    body = body.replace(/^\(\d+\)\s*/, "");
    return { level, threshold, text: body };
  });
}

export function equipRecipe(
  season: OfficialSeason | null,
  entry: OfficialSeasonEntry | undefined,
): StatRecipePart[] {
  if (!season || !entry) return [];
  const parts: StatRecipePart[] = [];
  for (const key of ["synthesis1", "synthesis2"]) {
    const id = String(entry[key] ?? "");
    if (!id || id === "0") continue;
    const item = season.equips[id];
    if (item) parts.push({ name: item.name, picture: item.picture || item.icon });
  }
  return parts;
}

/** 官方英雄的 class / species 存的是羁绊 id，用来给出该羁绊的英雄头像网格。 */
export function traitHeroes(season: OfficialSeason | null, traitId: string | number | undefined): StatTraitHero[] {
  if (!season) return [];
  const id = String(traitId ?? "").trim();
  if (!id) return [];
  const seen = new Map<string, StatTraitHero>();
  for (const entry of Object.values(season.heroes)) {
    const cls = String(entry["class"] ?? "");
    const species = String(entry["species"] ?? "");
    if (cls !== id && species !== id) continue;
    const price = Number(entry["price"] ?? 0);
    if (!(price > 0) || price > 5) continue;
    if (seen.has(entry.name)) continue;
    seen.set(entry.name, { name: entry.name, picture: entry.picture || entry.icon, price });
  }
  return [...seen.values()].sort(
    (left, right) => (left.price ?? 0) - (right.price ?? 0) || left.name.localeCompare(right.name, "zh"),
  );
}

export function shortenText(text: string, max = 70): string {
  if (text.length <= max) return text;
  return `${text.slice(0, max).trimEnd()}…`;
}
