import type { OfficialSeason, OfficialSeasonEntry } from "../../data/types";

export interface EquipMatrix {
  basics: OfficialSeasonEntry[];
  cells: (OfficialSeasonEntry | null)[][];
}

function synthesisIds(entry: OfficialSeasonEntry): [string, string] | null {
  const first = String(entry["synthesis1"] ?? "").trim();
  const second = String(entry["synthesis2"] ?? "").trim();
  if (!first || first === "0" || !second || second === "0") return null;
  return [first, second];
}

function pairKey(first: string, second: string): string {
  return first <= second ? `${first}-${second}` : `${second}-${first}`;
}

export function basicEquips(season: OfficialSeason | null): OfficialSeasonEntry[] {
  if (!season) return [];
  return Object.values(season.equips)
    .filter((entry) => String(entry["type"] ?? "") === "基础装备")
    .sort((left, right) => {
      const diff = Number(left.id) - Number(right.id);
      return Number.isFinite(diff) && diff !== 0 ? diff : left.id.localeCompare(right.id);
    });
}

export function equipMatrix(season: OfficialSeason | null): EquipMatrix {
  const basics = basicEquips(season);
  const byPair = new Map<string, OfficialSeasonEntry>();
  for (const entry of Object.values(season?.equips ?? {})) {
    const ids = synthesisIds(entry);
    if (!ids) continue;
    byPair.set(pairKey(ids[0], ids[1]), entry);
  }
  const cells = basics.map((row) =>
    basics.map((col) => byPair.get(pairKey(row.id, col.id)) ?? null),
  );
  return { basics, cells };
}
