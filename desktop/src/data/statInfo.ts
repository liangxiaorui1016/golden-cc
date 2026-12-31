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
  color: string;
  picture: string;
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

function code(value: unknown): string {
  return typeof value === "number" ? String(value) : clean(value);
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
  let text = clean(first["prefix"]) || clean(first["desc"]) || clean(first["realDesc"]);
  text = text.replace(/\{\d+\}/g, "").trim();
  // 有的羁绊把全部档位写在同一段文案里（如 K/DA），说明只保留档位标记之前的部分。
  const marker = text.search(/[（(]\s*\d+\s*[）)]/);
  if (marker > 0) text = text.slice(0, marker).trim();
  return text;
}

function stripTierMarker(text: string): string {
  return clean(text)
    .replace(/^[（(]\s*\d+\s*[）)]\s*/, "")
    .replace(/\s*\|\s*$/, "")
    .trim();
}

/** 把一段“（2）…（4）…（6）…”的羁绊文案按档位门槛拆开；没有档位标记时返回空表。 */
function tierTextByThreshold(text: string): Map<string, string> {
  const map = new Map<string, string>();
  const re = /[（(]\s*(\d+)\s*[）)]/g;
  const markers: { threshold: string; start: number; end: number }[] = [];
  let match: RegExpExecArray | null;
  while ((match = re.exec(text)) !== null) {
    markers.push({ threshold: match[1], start: match.index, end: match.index + match[0].length });
  }
  for (let index = 0; index < markers.length; index++) {
    const marker = markers[index];
    const next = index + 1 < markers.length ? markers[index + 1].start : text.length;
    const body = stripTierMarker(text.slice(marker.end, next));
    if (marker.threshold && !map.has(marker.threshold)) map.set(marker.threshold, body);
  }
  return map;
}

function tierColorFallback(count: number, level: string): string {
  if (count <= 1) return "5";
  if (level === "1") return "1";
  if (level === "2") return "2";
  return "3";
}

export function traitTiers(entries: OfficialSeasonEntry[]): StatTraitTier[] {
  const shared = entries.map((entry) => clean(entry["desc2"])).find(Boolean) ?? "";
  const byThreshold = shared ? tierTextByThreshold(shared) : new Map<string, string>();
  const parts = shared.includes("|") ? shared.split("|").map((part) => stripTierMarker(part)) : [];
  const fallbackPicture =
    entries.map((entry) => clean(entry["picture"]) || clean(entry["icon_dark"])).find(Boolean) ?? "";
  return entries.map((entry, index) => {
    const level = clean(entry["level"]) || String(index + 1);
    const threshold =
      clean(entry["num"]) || clean(entry["numList"]).split("|")[index] || String(index + 1);
    let body = byThreshold.get(threshold) ?? "";
    if (!body && parts.length === entries.length) body = parts[index] ?? "";
    if (!body) body = stripTierMarker(clean(entry["realDesc"]));
    if (!body && entries.length === 1 && shared) body = stripTierMarker(shared);
    const picture = clean(entry["picture"]) || clean(entry["icon_dark"]) || fallbackPicture;
    const color = code(entry["color"]) || tierColorFallback(entries.length, level);
    return { level, threshold, text: body, color, picture };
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
