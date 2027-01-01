/** 视图映射：把 dataj 的阵容/官方阵容转成带真实图片的展示数据。 */

import type { CompDetail, CompSummary, EquipRef, HeroRef, OfficialLineup, OfficialLineupUnit, OfficialSeason, CompHeroStat } from "../data/types";
import {
  platformEquipImage,
  platformHeroImage,
  platformHexImage,
  platformTraitImage,
} from "../data/platform";
import { firstChar } from "../format";
import type { GearRef } from "./HeroPortrait";
import type { BoardUnit } from "./Board";

export function heroSort(heroes: HeroRef[]): HeroRef[] {
  return [...heroes].sort((a, b) => {
    const carry = Number(!!b.isCarry) - Number(!!a.isCarry);
    if (carry !== 0) return carry;
    const core = Number(!!b.isCore) - Number(!!a.isCore);
    if (core !== 0) return core;
    return (b.price ?? 0) - (a.price ?? 0);
  });
}

export function gearByCompHero(equips: EquipRef[] | undefined): Map<string, string[]> {
  const map = new Map<string, string[]>();
  for (const equip of equips ?? []) {
    const key = equip.compHeroId || equip.heroId;
    const list = map.get(key) ?? [];
    if (!list.includes(equip.equipId)) list.push(equip.equipId);
    map.set(key, list);
  }
  return map;
}

export function heroGears(
  hero: HeroRef,
  gearMap: Map<string, string[]>,
  season: OfficialSeason | null,
): GearRef[] {
  const ids = [...(gearMap.get(hero.id) ?? []), ...(gearMap.get(hero.heroId) ?? [])];
  const unique = Array.from(new Set(ids));
  return unique.slice(0, 3).map((equipId) => ({
    key: equipId,
    src: platformEquipImage(season, equipId),
    name: season?.equips[equipId]?.name ?? `装备 ${equipId}`,
  }));
}

export function compHeroPicture(hero: HeroRef, season: OfficialSeason | null): string | undefined {
  return platformHeroImage(season, hero.heroId);
}

export function compTraitPicture(traitId: string, season: OfficialSeason | null): string | undefined {
  return platformTraitImage(season, traitId);
}

export interface CompView {
  gearMap: Map<string, string[]>;
  sortedHeroes: HeroRef[];
}

export function buildCompView(comp: CompSummary | CompDetail): CompView {
  return {
    gearMap: gearByCompHero(comp.equips),
    sortedHeroes: heroSort(comp.heroes),
  };
}

export function boardUnitsFromComp(
  comp: CompDetail,
  season: OfficialSeason | null,
): BoardUnit[] {
  const gearMap = gearByCompHero(comp.equips);
  return comp.heroes.map((hero) => ({
    key: hero.id,
    id: hero.heroId,
    position: hero.position,
    name: hero.heroName,
    picture: compHeroPicture(hero, season),
    price: hero.price,
    star: hero.heroStarNum,
    isCarry: hero.isCarry,
    items: heroGears(hero, gearMap, season),
  }));
}

export function boardUnitsFromOfficial(
  units: OfficialLineupUnit[] | undefined,
  season: OfficialSeason | null,
): BoardUnit[] {
  return (units ?? []).map((unit, index) => {
    const id = String(unit.hero_id);
    const entry = season?.heroes[id];
    const equipIds = String(unit.equipment_id ?? "")
      .split(",")
      .map((part) => part.trim())
      .filter(Boolean);
    return {
      key: `${unit.idInLineup ?? id}-${index}`,
      id,
      position: unit.location,
      name: entry?.name ?? `英雄 ${id}`,
      picture: entry?.picture || entry?.icon,
      price: typeof entry?.price === "number" ? entry.price : Number(entry?.price ?? 0) || undefined,
      isCarry: unit.is_carry_hero,
      items: equipIds.map((equipId) => ({
        key: equipId,
        src: platformEquipImage(season, equipId),
        name: season?.equips[equipId]?.name ?? `装备 ${equipId}`,
      })),
    };
  });
}

export function lineupLevels(lineup: OfficialLineup): { level: string; units: OfficialLineupUnit[] }[] {
  const map = lineup.detail.levelMap ?? {};
  return ["4", "5", "6", "7", "8", "9"].map((level) => ({
    level,
    units: Array.isArray(map[level]) ? map[level] : [],
  }));
}

/** 官方阵容展示用主图：9 级（不足则取最高非空阶段）或 hero_location。 */
export function lineupMainUnits(lineup: OfficialLineup): OfficialLineupUnit[] {
  const levels = lineupLevels(lineup);
  for (let i = levels.length - 1; i >= 0; i--) {
    if (levels[i].units.length > 0) return levels[i].units;
  }
  return lineup.detail.hero_location ?? [];
}

export function lineupHexIds(lineup: OfficialLineup): string[] {
  const raw = lineup.detail.hexbuff?.recomm ?? "";
  return raw.split(",").map((part) => part.trim()).filter(Boolean);
}

export function lineupReplaceHexIds(lineup: OfficialLineup): string[] {
  const raw = lineup.detail.hexbuff?.replace ?? "";
  return raw.split(",").map((part) => part.trim()).filter(Boolean);
}

export function officialHeroName(season: OfficialSeason | null, id: string): string {
  const entry = season?.heroes[id];
  return entry?.name ?? `英雄 ${id}`;
}

export function officialTraitName(season: OfficialSeason | null, id: string): string {
  const entry = season?.traits[id];
  return entry?.name ?? `羁绊 ${id}`;
}

export function officialEquipName(season: OfficialSeason | null, id: string): string {
  const entry = season?.equips[id];
  return entry?.name ?? `装备 ${id}`;
}

export function officialHexName(season: OfficialSeason | null, id: string): string {
  const entry = season?.hexes[id];
  return entry?.name ?? `海克斯 ${id}`;
}

export function officialHexIcon(season: OfficialSeason | null, id: string): string | undefined {
  return platformHexImage(season, id);
}

export function compHeroLabel(hero: CompHeroStat): string {
  return hero.isCarry ? "主C" : hero.isSubCarry ? "副C" : hero.isCore ? "核心" : "挂件";
}

export function glyph(name: string): string {
  return firstChar(name);
}
