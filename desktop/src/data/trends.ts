import { DEFAULT_SET_ID, compEnoughSamples, fetchCompRank, fetchCompTrend } from "./dataj";
import type { CompSummary, TrendPoint } from "./types";

export type TrendMetric = "top4" | "pick" | "place";

export const TREND_WINDOW_DAYS = 3;
export const TREND_MIN_WINDOW_POINTS = 6;
export const TREND_MIN_SAMPLE_COUNT = 10;
export const TREND_MIN_WINDOW_SAMPLE = 100;
export const TREND_PLACE_MIN = 1;
export const TREND_PLACE_MAX = 8;
export const TREND_PICK_MIN = 0;
export const TREND_PICK_MAX = 8;
export const TREND_PICK_MAX_TFT = 100;
export const TREND_RATE_MIN = 0;
export const TREND_RATE_MAX = 100;
export const TREND_WORKERS = 6;

export interface CompTrend {
  comp: CompSummary;
  points: TrendPoint[];
}

export interface CompTrendsResult {
  setId: number;
  gameVersion: string;
  comps: CompTrend[];
  failed: number;
}

export interface TrendRow {
  comp: CompSummary;
  delta: number;
  hasDelta: boolean;
  current: number;
  top4: number;
  pick: number;
  placement: number;
  points: TrendPoint[];
}

interface TrendLimits {
  pickMax: number;
}

function numeric(value: number | null | undefined): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function round2(value: number): number {
  const scaled = value * 100;
  return (Math.sign(scaled) * Math.round(Math.abs(scaled))) / 100;
}

function trendLimitsOf(platform: "jcc" | "tft"): TrendLimits {
  return platform === "tft" ? { pickMax: TREND_PICK_MAX_TFT } : { pickMax: TREND_PICK_MAX };
}

export function trendSortedPoints(points: readonly TrendPoint[]): TrendPoint[] {
  return [...points].sort((left, right) => {
    if (left.date === right.date) return 0;
    return left.date < right.date ? -1 : 1;
  });
}

export function trendPointValid(point: TrendPoint): boolean {
  const samples = numeric(point.sampleCount);
  if (samples !== null && samples < TREND_MIN_SAMPLE_COUNT) return false;
  return true;
}

export function trendFilterPoints(points: readonly TrendPoint[]): TrendPoint[] {
  return points.filter(trendPointValid);
}

function trendPointMetric(point: TrendPoint, metric: TrendMetric, limits: TrendLimits): number | null {
  if (metric === "pick") {
    const value = numeric(point.playRate);
    if (value === null || value < TREND_PICK_MIN || value > limits.pickMax) return null;
    return value;
  }
  if (metric === "place") {
    const value = numeric(point.avgPlacement);
    if (value === null || value < TREND_PLACE_MIN || value > TREND_PLACE_MAX) return null;
    return value;
  }
  const value = numeric(point.top4Rate);
  if (value === null || value < TREND_RATE_MIN || value > TREND_RATE_MAX) return null;
  return value;
}

function trendMean(points: readonly TrendPoint[], metric: TrendMetric, limits: TrendLimits): number | null {
  let total = 0;
  let count = 0;
  for (const point of points) {
    const value = trendPointMetric(point, metric, limits);
    if (value === null) continue;
    total += value;
    count += 1;
  }
  if (count === 0) return null;
  return total / count;
}

function trendWindows(points: readonly TrendPoint[]): [TrendPoint[], TrendPoint[]] | null {
  const size = points.length;
  if (size < TREND_MIN_WINDOW_POINTS) return null;
  return [points.slice(0, TREND_WINDOW_DAYS), points.slice(size - TREND_WINDOW_DAYS)];
}

function trendWindowSampled(points: readonly TrendPoint[]): boolean {
  let total = 0;
  for (const point of points) {
    const samples = numeric(point.sampleCount);
    if (samples !== null) total += samples;
  }
  return total >= TREND_MIN_WINDOW_SAMPLE;
}

export function rankTrends(
  result: CompTrendsResult,
  metric: TrendMetric,
  platform: "jcc" | "tft" = "jcc",
): TrendRow[] {
  const limits = trendLimitsOf(platform);
  const rows: TrendRow[] = [];
  for (const item of result.comps ?? []) {
    if (!compEnoughSamples(item.comp)) continue;
    const points = trendFilterPoints(trendSortedPoints(item.points ?? []));
    const windows = trendWindows(points);
    if (!windows) continue;
    const [head, tail] = windows;
    if (!trendWindowSampled(head) || !trendWindowSampled(tail)) continue;
    const headMean = trendMean(head, metric, limits);
    const tailMean = trendMean(tail, metric, limits);
    if (headMean === null || tailMean === null) continue;
    const delta = metric === "place" ? headMean - tailMean : tailMean - headMean;
    const top4 = round2(numeric(item.comp.top4Rate) ?? 0);
    const pick = round2(numeric(item.comp.pickRate) ?? 0);
    const placement = round2(numeric(item.comp.avgPlacement) ?? 0);
    rows.push({
      comp: item.comp,
      points,
      delta: round2(delta),
      hasDelta: true,
      top4,
      pick,
      placement,
      current: metric === "pick" ? pick : metric === "place" ? placement : top4,
    });
  }
  return rows.sort((left, right) => {
    if (left.delta !== right.delta) return right.delta - left.delta;
    if (left.comp.name === right.comp.name) return 0;
    return left.comp.name < right.comp.name ? -1 : 1;
  });
}

export async function fetchCompTrends(signal?: AbortSignal, force = false): Promise<CompTrendsResult> {
  const rank = await fetchCompRank(signal, DEFAULT_SET_ID, force);
  const comps = rank.comps ?? [];
  const collected: TrendPoint[][] = comps.map(() => []);
  let failed = 0;
  let cursor = 0;
  const worker = async (): Promise<void> => {
    for (;;) {
      const index = cursor;
      cursor += 1;
      if (index >= comps.length) return;
      try {
        const piece = await fetchCompTrend(String(comps[index].compId), signal, force);
        collected[index] = piece?.trend ?? [];
      } catch (error) {
        if (signal?.aborted) throw error;
        failed += 1;
      }
    }
  };
  const workers = Math.min(TREND_WORKERS, comps.length);
  await Promise.all(Array.from({ length: workers }, () => worker()));
  return {
    setId: rank.setId,
    gameVersion: rank.gameVersion,
    comps: comps.map((comp, index) => ({ comp, points: collected[index] })),
    failed,
  };
}
