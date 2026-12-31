import { signal } from "nsh";
import { officialHeroId } from "./official";
import {
  equipDescription,
  equipEntry,
  equipRecipe,
  hexDescription,
  hexEntry,
  traitDescription,
  traitHeroes,
  traitTierEntries,
  traitTiers,
  type StatRecipePart,
  type StatTraitHero,
  type StatTraitTier,
} from "./statInfo";
import type { OfficialSeason, OfficialSeasonEntry } from "./types";

export type EntityKind = "hero" | "equip" | "hex" | "trait";

export const ENTITY_KIND_LABELS: Record<EntityKind, string> = {
  hero: "英雄",
  equip: "装备",
  hex: "海克斯",
  trait: "羁绊",
};

export interface EntityRef {
  kind: EntityKind;
  id?: string | number | null;
  name?: string;
  picture?: string | null;
  price?: number | null;
}

export interface EntityInfo {
  kind: EntityKind;
  id: string;
  name: string;
  picture?: string;
  category: string;
  description: string;
  price?: number;
  level?: string;
  recipe: StatRecipePart[];
  tiers: StatTraitTier[];
  traitHeroes: StatTraitHero[];
}

const activeEntity = signal<EntityRef | null>(null);

export function openEntity(ref: EntityRef): void {
  activeEntity.set(ref);
}

export function closeEntity(): void {
  activeEntity.set(null);
}

export function activeEntityRef(): EntityRef | null {
  return activeEntity();
}

function clean(value: unknown): string {
  return typeof value === "string" ? value.replace(/\s+/g, " ").trim() : "";
}

function toPrice(value: unknown): number | undefined {
  const num = typeof value === "number" ? value : Number(value ?? 0);
  return Number.isFinite(num) && num > 0 ? num : undefined;
}

export function traitNameById(season: OfficialSeason | null, id: string | number | undefined): string {
  if (!season) return "";
  const key = String(id ?? "").trim();
  if (!key) return "";
  const direct = season.traits[key];
  if (direct?.name) return direct.name;
  const found = Object.values(season.traits).find((entry) => String(entry["checkId"] ?? "") === key);
  return found?.name ?? "";
}

function heroEntry(season: OfficialSeason, ref: EntityRef): OfficialSeasonEntry | undefined {
  const id = String(ref.id ?? "").trim();
  if (id && season.heroes[id]) return season.heroes[id];
  if (id && season.heroes[officialHeroId(id)]) return season.heroes[officialHeroId(id)];
  const name = (ref.name ?? "").trim();
  if (name) return Object.values(season.heroes).find((entry) => entry.name === name);
  return undefined;
}

function heroCategory(season: OfficialSeason, entry: OfficialSeasonEntry): string {
  const names: string[] = [];
  for (const key of ["class", "species"]) {
    const value = entry[key];
    if (typeof value !== "string" && typeof value !== "number") continue;
    const name = traitNameById(season, value);
    if (name && !names.includes(name)) names.push(name);
  }
  const price = toPrice(entry.price);
  const prefix = price ? `${price} 费` : ENTITY_KIND_LABELS.hero;
  return names.length > 0 ? `${prefix} · ${names.join(" / ")}` : prefix;
}

export function resolveEntity(
  season: OfficialSeason | null,
  ref: EntityRef | null | undefined,
): EntityInfo | null {
  if (!season || !ref) return null;
  if (ref.kind === "hero") {
    const entry = heroEntry(season, ref);
    const name = entry?.name || (ref.name ?? "").trim() || `英雄 ${ref.id ?? ""}`;
    const skillName = clean(entry?.["skillName"]);
    const skillDesc = clean(entry?.["skillDesc"]);
    return {
      kind: "hero",
      id: String(entry?.id ?? ref.id ?? ""),
      name,
      picture: entry?.picture || entry?.icon || ref.picture || undefined,
      category: entry ? heroCategory(season, entry) : ENTITY_KIND_LABELS.hero,
      description: skillName && skillDesc ? `${skillName}：${skillDesc}` : skillDesc || skillName,
      price: toPrice(entry?.price ?? ref.price),
      recipe: [],
      tiers: [],
      traitHeroes: [],
    };
  }
  if (ref.kind === "equip") {
    const entry = equipEntry(season, String(ref.id ?? ""), ref.name);
    const name = entry?.name || (ref.name ?? "").trim() || `装备 ${ref.id ?? ""}`;
    const type = clean(entry?.["type"]);
    return {
      kind: "equip",
      id: String(entry?.id ?? ref.id ?? ""),
      name,
      picture: entry?.picture || entry?.icon || ref.picture || undefined,
      category: type || ENTITY_KIND_LABELS.equip,
      description: equipDescription(entry),
      recipe: equipRecipe(season, entry),
      tiers: [],
      traitHeroes: [],
    };
  }
  if (ref.kind === "hex") {
    const entry = hexEntry(season, String(ref.id ?? ""), ref.name);
    const name = entry?.name || (ref.name ?? "").trim() || `海克斯 ${ref.id ?? ""}`;
    const level = clean(entry?.["level"]);
    return {
      kind: "hex",
      id: String(entry?.id ?? ref.id ?? ""),
      name,
      picture: entry?.icon || entry?.picture || ref.picture || undefined,
      category: level ? `强化等级 ${level}` : ENTITY_KIND_LABELS.hex,
      description: hexDescription(entry),
      level: level || undefined,
      recipe: [],
      tiers: [],
      traitHeroes: [],
    };
  }
  const traitId = ref.id === undefined || ref.id === null ? undefined : String(ref.id);
  const rows = traitTierEntries(season, traitId, ref.name);
  const name = rows[0]?.name || (ref.name ?? "").trim() || `羁绊 ${ref.id ?? ""}`;
  const numList = clean(rows[0]?.["numList"]);
  const checkId = String(rows[0]?.["checkId"] ?? traitId ?? "");
  return {
    kind: "trait",
    id: checkId,
    name,
    picture: rows[0]?.picture || ref.picture || undefined,
    category: numList ? `激活档位 ${numList.split("|").join(" / ")}` : ENTITY_KIND_LABELS.trait,
    description: traitDescription(rows),
    recipe: [],
    tiers: traitTiers(rows),
    traitHeroes: traitHeroes(season, checkId),
  };
}
