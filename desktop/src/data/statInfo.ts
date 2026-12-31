import { heroPicture } from "./official";
import type {
  EquipStatsRow,
  HexCompRow,
  HexStatsRow,
  OfficialSeason,
  OfficialSeasonEntry,
  TraitStatsRow,
} from "./types";

export type StatDetailKind = "equip" | "hex" | "trait";
export type StatDetailRow = EquipStatsRow | HexStatsRow | TraitStatsRow;

export interface StatTraitTier {
  id: string;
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

function tidy(value: string): string {
  return value.replace(/[\s\u3000]+/g, " ").trim();
}

export function splitSentences(text: string): string[] {
  if (typeof text !== "string" || !text) return [];
  const out: string[] = [];
  for (const chunk of text.split(/\r?\n|[\s\u3000]{2,}/)) {
    const trimmed = chunk.trim();
    if (!trimmed) continue;
    let buffer = "";
    for (const char of trimmed) {
      buffer += char;
      if (char === "。" || char === "；") {
        const sentence = tidy(buffer);
        if (sentence) out.push(sentence);
        buffer = "";
      }
    }
    const tail = tidy(buffer);
    if (tail) out.push(tail);
  }
  return out;
}

function uniqueSentences(items: string[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const item of items) {
    const key = item.replace(/[\s\u3000]+/g, "").replace(/[。；;.]+$/g, "");
    if (!key || seen.has(key)) continue;
    seen.add(key);
    out.push(item);
  }
  return out;
}

function sentences(text: unknown): string[] {
  if (typeof text !== "string") return [];
  return splitSentences(text).map((sentence) => (/[。；;]$/.test(sentence) ? sentence : `${sentence}。`));
}

export function equipDescriptionParts(entry: OfficialSeasonEntry | undefined): string[] {
  if (!entry) return [];
  return uniqueSentences([...sentences(entry["basicDesc"]), ...sentences(entry["desc"])]);
}

export function hexDescriptionParts(entry: OfficialSeasonEntry | undefined): string[] {
  return entry ? uniqueSentences(sentences(entry["desc"])) : [];
}

export interface TraitDescriptionParts {
  lines: string[];
  picks: string[];
}

const GUEST_MARK = /当前客串[：:]/;

function cutTierMarker(text: string): string {
  const marker = text.search(/[（(]\s*\d+\s*[）)]/);
  return marker > 0 ? text.slice(0, marker).trim() : text;
}

function trimPick(value: string): string {
  return tidy(value).replace(/[。；;，,、]+$/g, "").trim();
}

function splitGuestPicks(text: string): TraitDescriptionParts {
  const marker = text.search(GUEST_MARK);
  if (marker < 0) return { lines: sentences(cutTierMarker(text)), picks: [] };
  const body = text.slice(0, marker);
  const tail = text.slice(marker);
  const picks = uniqueSentences(
    tail
      .split(GUEST_MARK)
      .map(trimPick)
      .filter(Boolean),
  );
  return { lines: sentences(cutTierMarker(body)), picks };
}

export function traitDescriptionParts(entries: OfficialSeasonEntry[]): TraitDescriptionParts {
  const first = entries[0];
  if (!first) return { lines: [], picks: [] };
  const text = (clean(first["prefix"]) || clean(first["desc"]) || clean(first["realDesc"]))
    .replace(/\{\d+\}/g, "")
    .trim();
  return splitGuestPicks(text);
}

export function traitDescription(entries: OfficialSeasonEntry[]): string {
  const first = entries[0];
  if (!first) return "";
  let text = clean(first["prefix"]) || clean(first["desc"]) || clean(first["realDesc"]);
  text = text.replace(/\{\d+\}/g, "").trim();
  return cutTierMarker(text);
}

function stripTierMarker(text: string): string {
  return clean(text)
    .replace(/^[（(]\s*\d+\s*[）)]\s*/, "")
    .replace(/\s*\|\s*$/, "")
    .trim();
}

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
    return { id: code(entry["id"]), level, threshold, text: body, color, picture };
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

export interface StatHexHero {
  name: string;
  picture?: string;
  price?: number;
  sampleCount: number;
}

function heroNameKey(value: string): string {
  return value.replace(/[·\s\u3000]/g, "");
}

function hexHeroPicture(
  season: OfficialSeason | null,
  heroId: string,
  name: string,
): string | undefined {
  if (!season) return undefined;
  const direct = heroPicture(season, heroId);
  if (direct) return direct;
  const key = heroNameKey(name);
  if (!key) return undefined;
  for (const entry of Object.values(season.heroes)) {
    if (heroNameKey(entry.name ?? "") !== key) continue;
    const picture = entry.picture || entry.icon;
    if (picture) return picture;
  }
  return undefined;
}

export function hexHeroes(
  comps: HexCompRow[],
  season: OfficialSeason | null,
  limit = 8,
): StatHexHero[] {
  const total = comps.reduce((sum, comp) => sum + (comp.sampleCount > 0 ? comp.sampleCount : 0), 0);
  if (total <= 0) return [];
  const buckets = new Map<string, { hero: StatHexHero; heroId: string }>();
  for (const comp of comps) {
    if (!(comp.sampleCount > 0)) continue;
    for (const hero of comp.heroes) {
      const key = hero.heroId || hero.name;
      const existing = buckets.get(key);
      if (existing) {
        existing.hero.sampleCount += comp.sampleCount;
        continue;
      }
      const row: StatHexHero = {
        name: hero.name,
        sampleCount: comp.sampleCount,
      };
      if (hero.price !== undefined && hero.price > 0) row.price = hero.price;
      buckets.set(key, { hero: row, heroId: hero.heroId || hero.name });
    }
  }
  return [...buckets.values()]
    .map((entry) => ({
      ...entry.hero,
      picture: hexHeroPicture(season, entry.heroId, entry.hero.name),
    }))
    .sort(
      (left, right) => right.sampleCount - left.sampleCount || left.name.localeCompare(right.name, "zh"),
    )
    .slice(0, limit);
}

export function shortenText(text: string, max = 70): string {
  if (text.length <= max) return text;
  return `${text.slice(0, max).trimEnd()}…`;
}
