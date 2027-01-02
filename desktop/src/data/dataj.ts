/** dataj.cc 数据访问：版本、阵容梯队、阵容详情、阵容补充接口与四个统计页。 */

import type {
  BattleBuildGroup,
  CompDetail,
  CompEquipStat,
  CompEquipsPiece,
  CompHeroesPiece,
  CompHexesPiece,
  CompSummary,
  CompTrendPiece,
  ExplorerOverview,
  ExplorerResult,
  ExplorerRule,
  ExplorerSelection,
  ExplorerTarget,
  GameVersion,
  HexCompHeroRow,
  HexCompRow,
  PieceKind,
  StatsKind,
  StatsRowMap,
  TraitTierStatsRow,
} from "./types";
import { fetchJson, fetchText } from "./http";

export const DATAJ_API = "https://www.dataj.cc/api/web";
export const DATAJ_SITE = "https://www.dataj.cc";
export const DEFAULT_SET_ID = 19;

interface Envelope<T> {
  code: number;
  message?: string;
  data: T;
}

export interface CompRankResult {
  setId: number;
  gameVersion: string;
  comps: CompSummary[];
}

export const COMP_MIN_SAMPLES = 10;

export interface SampleCounted {
  sampleCount?: number | null;
}

export function compShortSamples(count: number | null | undefined): boolean {
  return typeof count === "number" && Number.isFinite(count) && count < COMP_MIN_SAMPLES;
}

export function compEnoughSamples(comp: SampleCounted): boolean {
  return !compShortSamples(comp.sampleCount);
}

export function compVisible<T extends SampleCounted>(comps: readonly T[]): T[] {
  return comps.filter((comp) => compEnoughSamples(comp));
}

interface VersionCache {
  setId: number;
  gameVersion: string;
  at: number;
}

let versionCache: VersionCache | null = null;
let versionInflight: Promise<string> | null = null;
const VERSION_TTL = 5 * 60 * 1000;
const COMP_CACHE_TTL = 4 * 60 * 1000;

interface TimedEntry<T> {
  at: number;
  value: T;
}

function trimCache<K, V>(map: Map<K, V>, max: number): void {
  while (map.size > max) {
    const oldest = map.keys().next().value;
    if (oldest === undefined) break;
    map.delete(oldest);
  }
}

function trackInflight<K, V>(map: Map<K, Promise<V>>, key: K, task: Promise<V>): Promise<V> {
  map.set(key, task);
  void task.then(
    () => {
      if (map.get(key) === task) map.delete(key);
    },
    () => {
      if (map.get(key) === task) map.delete(key);
    },
  );
  return task;
}

function buildUrl(path: string, params: Record<string, string | number>): string {
  const query = Object.entries(params)
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`)
    .join("&");
  return `${DATAJ_API}${path}${query ? `?${query}` : ""}`;
}

async function getData<T>(
  path: string,
  params: Record<string, string | number>,
  signal?: AbortSignal,
): Promise<T> {
  const url = buildUrl(path, params);
  const payload = await fetchJson<Envelope<T>>(url, { signal });
  if (!payload || payload.code !== 200) {
    const message = payload?.message ? `：${payload.message}` : "";
    throw new Error(`服务错误 code=${payload?.code ?? "?"}${message}`);
  }
  return payload.data;
}

/** 当前 setId 下 startTime 最新的版本。 */
export async function resolveVersion(signal?: AbortSignal, setId = DEFAULT_SET_ID): Promise<string> {
  if (versionCache && versionCache.setId === setId && Date.now() - versionCache.at < VERSION_TTL) {
    return versionCache.gameVersion;
  }
  if (!versionInflight) {
    const task = (async () => {
      const versions = await getData<GameVersion[]>("/gamedata/gameVersion", { setId }, signal);
      if (!versions || versions.length === 0) throw new Error(`没有 setId=${setId} 的版本信息`);
      let newest = versions[0];
      for (const version of versions) {
        if (String(version.startTime ?? "") > String(newest.startTime ?? "")) newest = version;
      }
      const gameVersion = String(newest.gameVersion);
      versionCache = { setId, gameVersion, at: Date.now() };
      return gameVersion;
    })();
    versionInflight = task;
    void task.then(
      () => {
        if (versionInflight === task) versionInflight = null;
      },
      () => {
        if (versionInflight === task) versionInflight = null;
      },
    );
  }
  return versionInflight;
}

const rankCache = new Map<string, TimedEntry<CompRankResult>>();
const rankInflight = new Map<string, Promise<CompRankResult>>();

/** 当前版本完整梯队榜。刷新按钮会重新请求本接口。 */
export async function fetchCompRank(
  signal?: AbortSignal,
  setId = DEFAULT_SET_ID,
  force = false,
): Promise<CompRankResult> {
  const gameVersion = await resolveVersion(signal, setId);
  const key = `${setId}:${gameVersion}`;
  if (!force) {
    const hit = rankCache.get(key);
    if (hit && Date.now() - hit.at < COMP_CACHE_TTL) return hit.value;
  }
  const running = rankInflight.get(key);
  if (running) return running;
  const task = (async () => {
    const comps = await getData<CompSummary[]>("/comp/rank", { setId, gameVersion }, signal);
    const result: CompRankResult = { setId, gameVersion, comps: comps ?? [] };
    rankCache.set(key, { at: Date.now(), value: result });
    trimCache(rankCache, 20);
    return result;
  })();
  return trackInflight(rankInflight, key, task);
}

const detailCache = new Map<string, TimedEntry<CompDetail>>();
const detailInflight = new Map<string, Promise<CompDetail>>();

export async function fetchCompDetail(
  compId: string,
  gameVersion: string,
  setId = DEFAULT_SET_ID,
  signal?: AbortSignal,
  force = false,
): Promise<CompDetail> {
  const key = `${setId}:${gameVersion}:${compId}`;
  if (!force) {
    const hit = detailCache.get(key);
    if (hit && Date.now() - hit.at < COMP_CACHE_TTL) return hit.value;
  }
  const running = detailInflight.get(key);
  if (running) return running;
  const task = (async () => {
    const comp = await getData<CompDetail>(
      `/comp/${encodeURIComponent(compId)}`,
      { setId, gameVersion },
      signal,
    );
    if (!comp) throw new Error(`未找到阵容 id=${compId}`);
    detailCache.set(key, { at: Date.now(), value: comp });
    trimCache(detailCache, 60);
    return comp;
  })();
  return trackInflight(detailInflight, key, task);
}

export interface PieceResultMap {
  heroes: CompHeroesPiece;
  hexes: CompHexesPiece;
  equips: CompEquipsPiece;
  "battle-builds": BattleBuildGroup[];
  trend: CompTrendPiece;
}

const pieceCache = new Map<string, TimedEntry<unknown>>();
const pieceInflight = new Map<string, Promise<unknown>>();

export async function fetchCompPiece<K extends PieceKind>(
  compId: string,
  piece: K,
  gameVersion: string,
  setId = DEFAULT_SET_ID,
  signal?: AbortSignal,
  force = false,
): Promise<PieceResultMap[K]> {
  const key = `${piece}:${setId}:${gameVersion}:${compId}`;
  if (!force) {
    const hit = pieceCache.get(key);
    if (hit && Date.now() - hit.at < COMP_CACHE_TTL) return hit.value as PieceResultMap[K];
  }
  const running = pieceInflight.get(key);
  if (running) return running as Promise<PieceResultMap[K]>;
  const path = `/comp/${encodeURIComponent(compId)}/${piece}`;
  const params: Record<string, string | number> = piece === "trend" ? {} : { setId, gameVersion };
  const task = (async () => {
    const data = await getData<PieceResultMap[K]>(path, params, signal);
    const value = (piece === "battle-builds"
      ? (Array.isArray(data) ? data : [])
      : (data ?? (piece === "heroes" ? { heroes: [] } : piece === "hexes" ? { hexes: [] } : piece === "equips" ? { equips: [] } : { trend: [] }))) as PieceResultMap[K];
    pieceCache.set(key, { at: Date.now(), value });
    trimCache(pieceCache, 200);
    return value;
  })();
  return trackInflight(pieceInflight, key, task as Promise<unknown>) as Promise<PieceResultMap[K]>;
}

export async function fetchCompHeroes(compId: string, gameVersion: string, signal?: AbortSignal, force = false): Promise<CompHeroesPiece> {
  return fetchCompPiece(compId, "heroes", gameVersion, DEFAULT_SET_ID, signal, force);
}

export async function fetchCompHexes(compId: string, gameVersion: string, signal?: AbortSignal, force = false): Promise<CompHexesPiece> {
  return fetchCompPiece(compId, "hexes", gameVersion, DEFAULT_SET_ID, signal, force);
}

export async function fetchCompEquips(compId: string, gameVersion: string, signal?: AbortSignal, force = false): Promise<CompEquipsPiece> {
  return fetchCompPiece(compId, "equips", gameVersion, DEFAULT_SET_ID, signal, force);
}

export async function fetchCompBattleBuilds(
  compId: string,
  gameVersion: string,
  signal?: AbortSignal,
  force = false,
): Promise<BattleBuildGroup[]> {
  return fetchCompPiece(compId, "battle-builds", gameVersion, DEFAULT_SET_ID, signal, force);
}

export async function fetchCompTrend(compId: string, signal?: AbortSignal, force = false): Promise<CompTrendPiece> {
  return fetchCompPiece(compId, "trend", "", DEFAULT_SET_ID, signal, force);
}

/** 从 Next.js RSC payload 中取出 initialRows 的原始 JSON 数组。 */
export function extractInitialRows(html: string): unknown[] {
  const chunks: string[] = [];
  const re = /self\.__next_f\.push\((\[\s*[\s\S]*?\])\)<\/script>/g;
  let match: RegExpExecArray | null;
  while ((match = re.exec(html)) !== null) {
    try {
      const arr = JSON.parse(match[1]) as unknown[];
      if (Array.isArray(arr) && arr.length >= 2 && typeof arr[1] === "string") {
        chunks.push(arr[1]);
      }
    } catch {
      // 某一段不是 JSON（或只是注释）就跳过，与 Python 参考实现一致。
    }
  }
  const joined = chunks.join("");
  const marker = '"initialRows"';
  const index = joined.indexOf(marker);
  if (index < 0) throw new Error("页面响应里没有 initialRows，页面结构可能已变");
  const colon = joined.indexOf(":", index);
  if (colon < 0) throw new Error("initialRows 缺少冒号");
  let pos = colon + 1;
  while (pos < joined.length && /\s/.test(joined[pos])) pos++;
  const end = scanJsonValue(joined, pos);
  if (end < 0) throw new Error("initialRows 解析失败：括号不匹配");
  try {
    const rows = JSON.parse(joined.slice(pos, end + 1)) as unknown;
    if (!Array.isArray(rows)) throw new Error("initialRows 不是数组");
    return rows;
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new Error(`initialRows 解析失败：${message}`);
  }
}

/** 从 pos 开始扫描一个 JSON 值，返回结束字符的下标；字符串转义与嵌套括号都处理。 */
function scanJsonValue(text: string, start: number): number {
  let depth = 0;
  let inString = false;
  let escaped = false;
  let began = false;
  for (let i = start; i < text.length; i++) {
    const ch = text[i];
    if (inString) {
      if (escaped) escaped = false;
      else if (ch === "\\") escaped = true;
      else if (ch === '"') inString = false;
      continue;
    }
    if (ch === '"') {
      inString = true;
      began = true;
      continue;
    }
    if (ch === "[" || ch === "{") {
      depth++;
      began = true;
      continue;
    }
    if (ch === "]" || ch === "}") {
      depth--;
      if (began && depth === 0) return i;
      continue;
    }
    if (!began) return -1;
  }
  return -1;
}

const STATS_URL: Record<StatsKind, string> = {
  hero: "hero",
  equip: "equip",
  hex: "hex",
  trait: "trait",
};

const STATS_ENTITY_FIELD: Record<StatsKind, string> = {
  hero: "heroId",
  equip: "equipId",
  hex: "hexId",
  trait: "traitId",
};

const STATS_WEIGHTED_FIELDS = ["avgPlacement", "top4Rate", "topRate"] as const;

function numeric(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function round2(value: number): number {
  return Math.round(value * 100) / 100;
}

function rowSamples(record: Record<string, unknown>): number {
  const value = numeric(record["sampleCount"]);
  return value === null ? 0 : value;
}

function statsGroupKey(kind: StatsKind, record: Record<string, unknown>): string {
  const id = record[STATS_ENTITY_FIELD[kind]];
  if (id !== undefined && id !== null && String(id).trim() !== "") return `id:${String(id).trim()}`;
  const name = typeof record["name"] === "string" ? record["name"].trim() : "";
  return name ? `name:${name}` : "";
}

function mergedMetrics(
  records: Record<string, unknown>[],
): Record<string, number | null> {
  let samples = 0;
  let sampleSeen = false;
  let playRate = 0;
  let playSeen = false;
  const totals: Record<string, number> = {};
  const weights: Record<string, number> = {};
  for (const record of records) {
    const count = numeric(record["sampleCount"]);
    if (count !== null) {
      samples += count;
      sampleSeen = true;
    }
    const rate = numeric(record["playRate"]);
    if (rate !== null) {
      playRate += rate;
      playSeen = true;
    }
    if (count === null || count <= 0) continue;
    for (const field of STATS_WEIGHTED_FIELDS) {
      const metric = numeric(record[field]);
      if (metric === null) continue;
      totals[field] = (totals[field] ?? 0) + metric * count;
      weights[field] = (weights[field] ?? 0) + count;
    }
  }
  const result: Record<string, number | null> = {
    sampleCount: sampleSeen ? samples : null,
    playRate: playSeen ? round2(playRate) : null,
  };
  for (const field of STATS_WEIGHTED_FIELDS) {
    const weight = weights[field] ?? 0;
    if (weight > 0) {
      result[field] = round2((totals[field] ?? 0) / weight);
      continue;
    }
    let fallback: number | null = null;
    for (const record of records) {
      const metric = numeric(record[field]);
      if (metric === null) continue;
      fallback = metric;
      break;
    }
    result[field] = fallback;
  }
  return result;
}

function traitTierOf(record: Record<string, unknown>): TraitTierStatsRow {
  const tier: TraitTierStatsRow = { traitTierId: String(record["traitTierId"] ?? "") };
  const samples = numeric(record["sampleCount"]);
  const playRate = numeric(record["playRate"]);
  const avgPlacement = numeric(record["avgPlacement"]);
  const top4Rate = numeric(record["top4Rate"]);
  const topRate = numeric(record["topRate"]);
  if (samples !== null) tier.sampleCount = samples;
  if (playRate !== null) tier.playRate = playRate;
  if (avgPlacement !== null) tier.avgPlacement = avgPlacement;
  if (top4Rate !== null) tier.top4Rate = top4Rate;
  if (topRate !== null) tier.topRate = topRate;
  return tier;
}

export function normalizeStatsRows<K extends StatsKind>(
  kind: K,
  rows: readonly StatsRowMap[K][],
): StatsRowMap[K][] {
  const groups = new Map<string, StatsRowMap[K][]>();
  const ordered: { key: string; rows: StatsRowMap[K][] }[] = [];
  for (const row of rows) {
    const record = row as unknown as Record<string, unknown>;
    const key = statsGroupKey(kind, record);
    if (!key) {
      ordered.push({ key: "", rows: [row] });
      continue;
    }
    const existing = groups.get(key);
    if (existing) {
      existing.push(row);
      continue;
    }
    const group: StatsRowMap[K][] = [row];
    groups.set(key, group);
    ordered.push({ key, rows: group });
  }
  const out: StatsRowMap[K][] = [];
  for (const entry of ordered) {
    const group = entry.rows;
    const records = group.map((row) => row as unknown as Record<string, unknown>);
    let base = records[0];
    for (const record of records) {
      if (rowSamples(record) > rowSamples(base)) base = record;
    }
    const merged: Record<string, unknown> = { ...base };
    if (records.length > 1) {
      const metrics = mergedMetrics(records);
      for (const [field, value] of Object.entries(metrics)) merged[field] = value;
    }
    if (kind === "trait") {
      const tiers = records
        .map(traitTierOf)
        .sort(
          (left, right) =>
            (right.sampleCount ?? -1) - (left.sampleCount ?? -1) ||
            String(left.traitTierId).localeCompare(String(right.traitTierId)),
        );
      merged["tiers"] = tiers;
      merged["traitTierId"] = tiers[0]?.traitTierId ?? String(base["traitTierId"] ?? "");
    }
    out.push(merged as unknown as StatsRowMap[K]);
  }
  return out;
}

export function statsEntityId(kind: StatsKind, row: StatsRowMap[StatsKind]): string {
  const record = row as unknown as Record<string, unknown>;
  if (kind === "trait") return String(record["traitId"] ?? "");
  return String(record[STATS_ENTITY_FIELD[kind]] ?? "");
}

export function statsRowKey(kind: StatsKind, row: StatsRowMap[StatsKind]): string {
  return `${kind}-${statsEntityId(kind, row)}`;
}

const statsCache = new Map<string, { at: number; rows: unknown[] }>();
const STATS_TTL = 5 * 60 * 1000;

function statsKey(kind: StatsKind, setId: number, gameVersion: string): string {
  return `${kind}:${setId}:${gameVersion}`;
}

/** 统计页是 SSR，没有 JSON API；成功后短期缓存，首页/资料库/检索器共用。 */
export async function fetchStats<K extends StatsKind>(
  kind: K,
  signal?: AbortSignal,
  setId = DEFAULT_SET_ID,
): Promise<StatsRowMap[K][]> {
  const gameVersion = await resolveVersion(signal, setId);
  const key = statsKey(kind, setId, gameVersion);
  const hit = statsCache.get(key);
  if (hit && Date.now() - hit.at < STATS_TTL) return hit.rows as StatsRowMap[K][];
  const url = `${DATAJ_SITE}/${STATS_URL[kind]}?setId=${setId}&gameVersion=${encodeURIComponent(gameVersion)}`;
  const html = await fetchText(url, { signal, headers: { Accept: "text/html" } });
  const rows = normalizeStatsRows(kind, (extractInitialRows(html) ?? []) as StatsRowMap[K][]);
  statsCache.set(key, { at: Date.now(), rows });
  return rows;
}

const hexCompCache = new Map<string, TimedEntry<HexCompRow[]>>();
const hexCompInflight = new Map<string, Promise<HexCompRow[]>>();

function hexCompOf(raw: unknown): HexCompRow | null {
  if (!raw || typeof raw !== "object") return null;
  const record = raw as Record<string, unknown>;
  const rawId = record["compId"];
  const compId = typeof rawId === "string" || typeof rawId === "number" ? String(rawId).trim() : "";
  if (!compId) return null;
  const heroes: HexCompHeroRow[] = [];
  const rawHeroes = Array.isArray(record["heroes"]) ? record["heroes"] : [];
  for (const item of rawHeroes) {
    if (!item || typeof item !== "object") continue;
    const hero = item as Record<string, unknown>;
    const name = typeof hero["heroName"] === "string" ? hero["heroName"].trim() : "";
    if (!name) continue;
    const rawHeroId = hero["heroId"];
    const heroId =
      typeof rawHeroId === "string" || typeof rawHeroId === "number" ? String(rawHeroId).trim() : name;
    const heroRow: HexCompHeroRow = { heroId: heroId || name, name };
    const price = numeric(hero["price"]);
    if (price !== null) heroRow.price = price;
    if (hero["isCarry"] === true) heroRow.isCarry = true;
    if (hero["isCore"] === true) heroRow.isCore = true;
    heroes.push(heroRow);
  }
  const row: HexCompRow = {
    compId,
    name: typeof record["name"] === "string" ? record["name"] : "",
    sampleCount: numeric(record["sampleCount"]) ?? 0,
    heroes,
  };
  const avgPlacement = numeric(record["avgPlacement"]);
  if (avgPlacement !== null) row.avgPlacement = avgPlacement;
  const top4Rate = numeric(record["top4Rate"]);
  if (top4Rate !== null) row.top4Rate = top4Rate;
  return row;
}

export async function fetchHexComps(
  hexId: string | number,
  signal?: AbortSignal,
  setId = DEFAULT_SET_ID,
): Promise<HexCompRow[]> {
  const id = String(hexId ?? "").trim();
  if (!id) return [];
  const gameVersion = await resolveVersion(signal, setId);
  const key = `${id}:${setId}:${gameVersion}`;
  const hit = hexCompCache.get(key);
  if (hit && Date.now() - hit.at < STATS_TTL) return hit.value;
  const running = hexCompInflight.get(key);
  if (running) return running;
  const task = (async () => {
    const data = await getData<unknown[]>(
      `/stats/hex/${encodeURIComponent(id)}/comps`,
      { setId, gameVersion },
      signal,
    );
    const rows = (Array.isArray(data) ? data : [])
      .map(hexCompOf)
      .filter((row): row is HexCompRow => row !== null);
    hexCompCache.set(key, { at: Date.now(), value: rows });
    trimCache(hexCompCache, 120);
    return rows;
  })();
  return trackInflight(hexCompInflight, key, task);
}

/** 按名称解析检索器目标时保留的规则构造（与 CLI 同一请求契约）。 */
function explorerRule(type: ExplorerRule["type"], target: ExplorerTarget): ExplorerRule {
  return {
    type,
    targetId: String(target.id),
    targetName: target.name,
    starCount: "",
    equipCount: "",
    hexRound: "",
    equipCarry: "",
    nameMatch: false,
    enable: true,
    exclude: false,
  };
}

/** 数据检索器：按英雄/装备/羁绊/海克斯组合过滤（AND）。 */
export async function fetchExplorer(
  selection: ExplorerSelection,
  signal?: AbortSignal,
): Promise<ExplorerResult> {
  const version = await resolveVersion(signal);
  const rules: ExplorerRule[] = [
    ...selection.heroes.map((target) => explorerRule("hero", target)),
    ...selection.equips.map((target) => explorerRule("equip", target)),
    ...selection.traits.map((target) => explorerRule("trait", target)),
    ...selection.hexes.map((target) => explorerRule("hex", target)),
  ];
  const filter = rules.length > 0 ? { combinator: "and", rules } : null;
  const payload = await fetchJson<Envelope<Record<string, unknown>>>(
    `${DATAJ_API}/explorer/query`,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ setId: DEFAULT_SET_ID, version, filter }),
      signal,
    },
  );
  if (!payload || payload.code !== 200) {
    const message = payload?.message ? `：${payload.message}` : "";
    throw new Error(`检索失败 code=${payload?.code ?? "?"}${message}`);
  }
  const data = payload.data ?? {};
  const rawOverview = data["overview"];
  const overview: ExplorerOverview | null =
    rawOverview && typeof rawOverview === "object" ? (rawOverview as ExplorerOverview) : null;
  const comps = Array.isArray(data["comps"]) ? (data["comps"] as CompSummary[]) : [];
  return { setId: DEFAULT_SET_ID, gameVersion: version, overview, comps };
}

export type { CompEquipStat };
