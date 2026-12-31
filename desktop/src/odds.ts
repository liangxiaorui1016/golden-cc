/** 抽卡概率核心（与 CLI/MCP 的 jcc odds 同一模型）：一次商店 5 格逐格不放回。 */

export const ODDS_COSTS = [1, 2, 3, 4, 5] as const;

export const DEFAULT_POOL_BASE: Record<number, number> = { 1: 30, 2: 25, 3: 18, 4: 10, 5: 9 };
export const DEFAULT_HERO_COUNTS: Record<number, number> = { 1: 15, 2: 18, 3: 16, 4: 22, 5: 19 };
export const DEFAULT_LEVEL_ODDS: Record<number, readonly number[]> = {
  1: [100, 0, 0, 0, 0],
  2: [100, 0, 0, 0, 0],
  3: [75, 25, 0, 0, 0],
  4: [55, 30, 15, 0, 0],
  5: [45, 33, 20, 2, 0],
  6: [30, 40, 25, 5, 0],
  7: [19, 30, 35, 15, 1],
  8: [18, 25, 32, 22, 3],
  9: [10, 20, 25, 35, 10],
  10: [5, 10, 20, 40, 25],
};

export interface OddsTarget {
  id: string;
  name: string;
  cost: number;
  removed: number;
}

export interface OddsPerCost {
  cost: number;
  oddsPercent: number;
  targetRemaining: number;
  costPoolRemaining: number;
}

export interface OddsResult {
  level: number;
  shopHitProbability: number;
  rollsHitProbability: number;
  expectedRolls: number | null;
  expectedGold: number | null;
  targetRemaining: number;
  perCost: OddsPerCost[];
  levelOdds: readonly number[];
  rollCost: number;
  rolls: number;
  gold?: number;
  maxRollsWithGold?: number;
  goldRollsHitProbability?: number;
}

function noTargetProbability(
  odds: readonly number[],
  totals: Record<number, number>,
  targetRemaining: Record<number, number>,
  shopSize: number,
): number {
  let states = new Map<string, number>();
  states.set("0,0,0,0,0", 1);
  for (let slot = 0; slot < shopSize; slot += 1) {
    const next = new Map<string, number>();
    for (const [key, pathProb] of states) {
      if (pathProb <= 0) continue;
      const drawn = key.split(",").map(Number);
      for (let index = 0; index < ODDS_COSTS.length; index += 1) {
        const cost = ODDS_COSTS[index];
        const costProb = (odds[index] ?? 0) / 100;
        if (costProb <= 0) continue;
        const poolLeft = (totals[cost] ?? 0) - drawn[index];
        if (poolLeft <= 0) continue;
        const nonTarget = poolLeft - (targetRemaining[cost] ?? 0);
        if (nonTarget <= 0) continue;
        const updated = drawn.slice();
        updated[index] += 1;
        const nextKey = updated.join(",");
        next.set(nextKey, (next.get(nextKey) ?? 0) + pathProb * costProb * (nonTarget / poolLeft));
      }
    }
    states = next;
  }
  let noHit = 0;
  for (const value of states.values()) noHit += value;
  return Math.min(1, Math.max(0, noHit));
}

export function computeOdds(input: {
  level: number;
  targets: OddsTarget[];
  poolBase?: Record<number, number>;
  heroCounts?: Record<number, number>;
  levelOdds?: Record<number, readonly number[]>;
  shopSize?: number;
  rollCost?: number;
  rolls?: number;
  gold?: number;
}): OddsResult | null {
  const level = Math.trunc(input.level);
  const odds = (input.levelOdds ?? DEFAULT_LEVEL_ODDS)[level];
  if (!odds || level < 1 || level > 10) return null;
  const shopSize = input.shopSize ?? 5;
  const rollCost = input.rollCost ?? 2;
  const rolls = Math.max(1, Math.trunc(input.rolls ?? 1));
  if (shopSize <= 0 || rollCost <= 0) return null;
  const targets = (input.targets ?? []).filter((target) => target.cost >= 1 && target.cost <= 5);
  if (targets.length === 0) return null;

  const bases: Record<number, number> = { ...DEFAULT_POOL_BASE, ...(input.poolBase ?? {}) };
  const counts: Record<number, number> = { ...DEFAULT_HERO_COUNTS, ...(input.heroCounts ?? {}) };
  const targetRemaining: Record<number, number> = {};
  const removedByCost: Record<number, number> = {};
  let totalRemaining = 0;
  for (const target of targets) {
    const base = bases[target.cost] ?? 0;
    const removed = Math.max(0, Math.trunc(target.removed || 0));
    const remaining = Math.max(0, base - removed);
    targetRemaining[target.cost] = (targetRemaining[target.cost] ?? 0) + remaining;
    removedByCost[target.cost] = (removedByCost[target.cost] ?? 0) + Math.min(removed, base);
    totalRemaining += remaining;
  }
  const totals: Record<number, number> = {};
  for (const cost of ODDS_COSTS) {
    const total = (bases[cost] ?? 0) * (counts[cost] ?? 0) - (removedByCost[cost] ?? 0);
    totals[cost] = Math.max(total, targetRemaining[cost] ?? 0);
  }

  const noHit = noTargetProbability(odds, totals, targetRemaining, shopSize);
  let shopHit = 1 - noHit;
  if (shopHit < 1e-12) shopHit = 0;
  const rollsHit = 1 - Math.pow(1 - shopHit, rolls);
  const expectedRolls = shopHit > 0 ? 1 / shopHit : null;
  const expectedGold = expectedRolls === null ? null : expectedRolls * rollCost;

  const result: OddsResult = {
    level,
    shopHitProbability: shopHit,
    rollsHitProbability: rollsHit,
    expectedRolls,
    expectedGold,
    targetRemaining: totalRemaining,
    perCost: ODDS_COSTS.map((cost, index) => ({
      cost,
      oddsPercent: odds[index] ?? 0,
      targetRemaining: targetRemaining[cost] ?? 0,
      costPoolRemaining: totals[cost] ?? 0,
    })),
    levelOdds: odds,
    rollCost,
    rolls,
  };
  if (input.gold !== undefined && input.gold !== null && Number.isFinite(input.gold) && input.gold >= 0) {
    const maxRolls = Math.floor(input.gold / rollCost);
    result.gold = input.gold;
    result.maxRollsWithGold = maxRolls;
    result.goldRollsHitProbability = 1 - Math.pow(1 - shopHit, maxRolls);
  }
  return result;
}
