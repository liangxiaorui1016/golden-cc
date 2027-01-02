import { createHash } from "crypto";
import { Storage, signal } from "nsh";
import type {
  BattleBuild,
  BattleBuildGroup,
  BattleBuildHero,
  CompDetail,
  CompEquipStat,
  CompEquipsPiece,
  CompHeroStat,
  CompHeroesPiece,
  CompHexStat,
  CompHexesPiece,
  CompSummary,
  CompTrendPiece,
  EquipRef,
  ExplorerOverview,
  ExplorerResult,
  ExplorerSelection,
  HeroRef,
  OfficialLineup,
  OfficialLineupDetail,
  OfficialLineupUnit,
  OfficialNewsDetail,
  OfficialNewsResult,
  OfficialSeason,
  OfficialSeasonEntry,
  StarBreakdown,
  StatsRowMap,
  TraitRef,
  TrendPoint,
} from "./types";
import type { CompTrend, CompTrendsResult } from "./trends";
import { normalizeStatsRows } from "./dataj";
import { fetchJson } from "./http";
import { NEWS_DETAIL_URL, NEWS_LIST_URL, htmlToText, type LineupResult } from "./official";

export const TFT_PROXY_URL = "https://mlol.qt.qq.com/go/exploit/proxy";
export const TFT_STATIC_BASE = "https://game.gtimg.cn/images/lol";
export const TFT_CHESS_URL = `${TFT_STATIC_BASE}/act/img/tft/js/chess.js`;
export const TFT_EQUIP_URL = `${TFT_STATIC_BASE}/act/img/tft/js/equip.js`;
export const TFT_HEX_URL = `${TFT_STATIC_BASE}/act/img/tft/js/hex.js`;
export const TFT_JOB_URL = `${TFT_STATIC_BASE}/act/img/tft/js/job.js`;
export const TFT_RACE_URL = `${TFT_STATIC_BASE}/act/img/tft/js/race.js`;
export const TFT_VERSIONCONFIG_URL = `${TFT_STATIC_BASE}/tfth5lib/v1/versionconfig.json`;
export const TFT_CHAMPION_IMAGE_BASE = `${TFT_STATIC_BASE}/act/img/tft/champions/`;

export const TFT_QUEUE_ID = "1100";
export const TFT_QUEUE_DEFAULT = '["1100"]';
export const TFT_TIER_PART_ALL = "255";
export const TFT_VERSION_ID = "v1";
export const TFT_VERSION_ID_GROUP = "dgroup_v5";
export const TFT_TIME_TYPE_GROUP = "d_grouping_v5";
export const TFT_TIME_TYPE_DETAIL = "d_grouping_v3";

export const TFT_ALIAS = {
  recentVersions: "tft_recent_versions",
  matchOverview: "tft_match_overview",
  lineupRank: "tft_lineup_rank",
  heroRank: "tft_hero_rank",
  equipRank: "tft_equip_rank",
  traitRank: "tft_trait_rank",
  augmentRank: "tft_augment_rank",
  groupList: "tft_lineup_group_list",
  allDetail: "tft_lineup_all_detail",
  position: "tft_lineup_position",
} as const;

export const TFT_EQUIP_TYPE_LABELS: Record<string, string> = {
  "1": "基础装备",
  "2": "成型装备",
  "3": "光明武器",
  "4": "特殊装备",
  "5": "转职纹章",
  "6": "神器装备",
  "9": "辅助装备",
};

const TFT_ORIGIN = "https://lol.qq.com";
const TFT_REFERER = "https://lol.qq.com/";
const TFT_USER_AGENT =
  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36";

const TFT_MIN_INTERVAL_MS = 1000;
const TFT_VERSION_TTL = 10 * 60 * 1000;
const TFT_STAT_TTL = 4 * 60 * 1000;
const TFT_GROUP_TTL = 30 * 60 * 1000;
const TFT_STATIC_TTL = 8 * 60 * 60 * 1000;
const TFT_CACHE_LIMIT = 80;

export class TftError extends Error {
  readonly result: number | null;

  constructor(message: string, result: number | null = null) {
    super(message);
    this.name = "TftError";
    this.result = result;
  }
}

function str(value: unknown): string {
  if (value === null || value === undefined) return "";
  return typeof value === "string" ? value : String(value);
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return !!value && typeof value === "object" && !Array.isArray(value);
}

function record(value: unknown): Record<string, unknown> {
  return isRecord(value) ? value : {};
}

function records(value: unknown): Record<string, unknown>[] {
  if (!Array.isArray(value)) return [];
  return value.filter(isRecord);
}

function asNumber(value: unknown): number | null {
  if (value === null || value === undefined || value === "") return null;
  const num = typeof value === "number" ? value : Number(String(value).trim());
  return Number.isFinite(num) ? num : null;
}

function asInt(value: unknown): number | null {
  const num = asNumber(value);
  return num === null ? null : Math.trunc(num);
}

function round(value: number, digits: number): number {
  const factor = 10 ** digits;
  return Math.round(value * factor) / factor;
}

function asFloat(value: unknown, digits?: number): number | null {
  const num = asNumber(value);
  if (num === null) return null;
  return digits === undefined ? num : round(num, digits);
}

function asRate(count: unknown, total: unknown): number | null {
  const numerator = asNumber(count);
  const denominator = asNumber(total);
  if (numerator === null || denominator === null || denominator <= 0) return null;
  return round((numerator / denominator) * 100, 2);
}

function asPercent(value: unknown, digits = 2): number | null {
  const num = asNumber(value);
  if (num === null) return null;
  return round(num * 100, digits);
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

let lastProxyAt = 0;
let proxyQueue: Promise<unknown> = Promise.resolve();

function throttled<T>(task: () => Promise<T>, burst = false): Promise<T> {
  if (burst) {
    lastProxyAt = Date.now();
    return task();
  }
  const run = proxyQueue.then(async () => {
    const wait = TFT_MIN_INTERVAL_MS - (Date.now() - lastProxyAt);
    if (wait > 0) await sleep(wait);
    lastProxyAt = Date.now();
    return task();
  });
  proxyQueue = run.then(
    () => undefined,
    () => undefined,
  );
  return run;
}

interface ProxyEnvelope {
  result?: unknown;
  msg?: unknown;
  err_msg?: unknown;
  data?: unknown;
}

export async function tftProxy(
  alias: string,
  reqParams: Record<string, string>,
  versionId: string = TFT_VERSION_ID,
  signal?: AbortSignal,
  burst = false,
): Promise<unknown> {
  const body = JSON.stringify({
    req_alias: alias,
    is_return_source: 0,
    version_id: versionId,
    req_params: reqParams,
  });
  const payload = await throttled(
    () =>
      fetchJson<ProxyEnvelope>(TFT_PROXY_URL, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Accept: "application/json, text/plain, */*",
          Origin: TFT_ORIGIN,
          Referer: TFT_REFERER,
          "User-Agent": TFT_USER_AGENT,
        },
        body,
        signal,
      }),
    burst,
  );
  if (!isRecord(payload)) throw new TftError("掌盟统计接口响应格式异常");
  const code = asNumber(payload.result);
  if (code === 0) return payload.data;
  const detail = str(payload.err_msg).trim() || str(payload.msg).trim();
  if (code === 101) {
    throw new TftError(`${alias} 访问受限（result=101）：${detail || "白名单未放开"}`, 101);
  }
  if (code === 100) {
    throw new TftError(`${alias} 参数错误（result=100）：${detail || "请求参数无效"}`, 100);
  }
  throw new TftError(`${alias} 调用失败 result=${str(payload.result)}：${detail}`, code);
}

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

function sharedTask<K, V>(map: Map<K, Promise<V>>, key: K, run: () => Promise<V>): Promise<V> {
  const running = map.get(key);
  if (running) return running;
  return trackInflight(map, key, run());
}

function abortableTask<T>(task: Promise<T>, signal?: AbortSignal): Promise<T> {
  if (!signal) return task;
  if (signal.aborted) return Promise.reject(new Error("请求已取消"));
  return new Promise<T>((resolve, reject) => {
    const onAbort = () => reject(new Error("请求已取消"));
    signal.addEventListener("abort", onAbort, { once: true });
    void task.then(
      (value) => {
        signal.removeEventListener("abort", onAbort);
        resolve(value);
      },
      (error) => {
        signal.removeEventListener("abort", onAbort);
        reject(error);
      },
    );
  });
}

const proxyCache = new Map<string, TimedEntry<unknown>>();
const proxyInflight = new Map<string, Promise<unknown>>();

function proxyQueryOf(params: Record<string, string>): string {
  return Object.keys(params)
    .sort()
    .map((key) => `${key}=${params[key]}`)
    .join("&");
}

async function cachedProxy(
  alias: string,
  params: Record<string, string>,
  ttl: number,
  versionId: string = TFT_VERSION_ID,
  signal?: AbortSignal,
  burst = false,
): Promise<unknown> {
  if (signal?.aborted) throw new Error("请求已取消");
  const key = `${versionId}|${alias}|${proxyQueryOf(params)}`;
  const hit = proxyCache.get(key);
  if (hit && Date.now() - hit.at < ttl) return hit.value;
  const task = sharedTask(proxyInflight, key, async () => {
    const value = await tftProxy(alias, params, versionId, undefined, burst);
    proxyCache.set(key, { at: Date.now(), value });
    trimCache(proxyCache, TFT_CACHE_LIMIT);
    return value;
  });
  return abortableTask(task, signal);
}

function isoDate(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function tftToday(): string {
  return isoDate(new Date());
}

export function tftNormalizeDate(value?: string | null): string {
  const text = str(value).trim();
  if (!text) return tftToday();
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(text) ?? /^(\d{4})(\d{2})(\d{2})$/.exec(text);
  if (!match) throw new TftError(`日期格式应为 YYYY-MM-DD：${text}`, 100);
  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  if (month < 1 || month > 12 || day < 1 || day > 31) {
    throw new TftError(`日期不存在：${text}`, 100);
  }
  const probe = new Date(year, month - 1, day);
  const valid =
    probe.getFullYear() === year && probe.getMonth() === month - 1 && probe.getDate() === day;
  if (!valid) throw new TftError(`日期不存在：${text}`, 100);
  return `${match[1]}-${match[2]}-${match[3]}`;
}

function dateFromStamp(stamp: unknown): string {
  const text = str(stamp);
  if (text.length >= 8 && /^\d{8}/.test(text)) {
    return `${text.slice(0, 4)}-${text.slice(4, 6)}-${text.slice(6, 8)}`;
  }
  return "";
}

export interface TftVersion {
  version: string;
  startTime: string;
  endTime: string;
  startDate: string;
  endDate: string;
}

export interface TftWindow {
  version: string;
  date: string;
  startDate: string;
  endDate: string;
  note: string | null;
}

export async function tftVersions(signal?: AbortSignal): Promise<TftVersion[]> {
  const data = await cachedProxy(
    TFT_ALIAS.recentVersions,
    { env: "0" },
    TFT_VERSION_TTL,
    TFT_VERSION_ID,
    signal,
  );
  const rows = records(record(data).list).map((item) => {
    const startTime = str(item.start_time);
    const endTime = str(item.end_time);
    return {
      version: str(item.version_id),
      startTime,
      endTime,
      startDate: dateFromStamp(startTime),
      endDate: dateFromStamp(endTime),
    };
  });
  rows.sort((left, right) => {
    if (left.startTime !== right.startTime) return left.startTime < right.startTime ? 1 : -1;
    if (left.version !== right.version) return left.version < right.version ? 1 : -1;
    return 0;
  });
  return rows;
}

function versionCovers(entry: TftVersion, day: string): boolean {
  const compact = day.replace(/-/g, "");
  const start = entry.startTime.slice(0, 8);
  const end = entry.endTime.slice(0, 8);
  if (!start || !end) return false;
  return start <= compact && compact <= end;
}

export interface TftWindowOptions {
  version?: string;
  date?: string;
  signal?: AbortSignal;
}

export async function tftResolveWindow(options: TftWindowOptions = {}): Promise<TftWindow> {
  const listing = await tftVersions(options.signal);
  if (listing.length === 0) throw new TftError("统计版本列表为空，无法确定版本");
  const explicitDate = str(options.date).trim() !== "";
  const day = tftNormalizeDate(options.date);
  const wanted = str(options.version).trim();
  if (wanted) {
    const entry = listing.find((item) => item.version === wanted);
    if (!entry) {
      const available = listing.map((item) => item.version).join(", ");
      throw new TftError(`未知版本 ${wanted}；可用版本: ${available}`, 100);
    }
    if (!versionCovers(entry, day)) {
      throw new TftError(
        `日期 ${day} 不在版本 ${wanted} 的统计区间 ${entry.startDate}~${entry.endDate} 内`,
        100,
      );
    }
    return {
      version: entry.version,
      date: day,
      startDate: entry.startDate,
      endDate: entry.endDate,
      note: null,
    };
  }
  if (explicitDate) {
    const entry = listing.find((item) => versionCovers(item, day));
    if (!entry) {
      const ranges = listing
        .map((item) => `${item.version} ${item.startDate}~${item.endDate}`)
        .join("；");
      throw new TftError(`日期 ${day} 不在任何版本统计区间内：${ranges}`, 100);
    }
    return {
      version: entry.version,
      date: day,
      startDate: entry.startDate,
      endDate: entry.endDate,
      note: null,
    };
  }
  const entry = listing.find((item) => versionCovers(item, day));
  if (entry) {
    return {
      version: entry.version,
      date: day,
      startDate: entry.startDate,
      endDate: entry.endDate,
      note: null,
    };
  }
  const fallback = listing[0];
  const fallbackDay = fallback.endDate;
  return {
    version: fallback.version,
    date: fallbackDay,
    startDate: fallback.startDate,
    endDate: fallback.endDate,
    note: `今天 ${day} 不在任何统计版本区间内，已回退到 ${fallbackDay}（版本 ${fallback.version} 区间 ${fallback.startDate}~${fallback.endDate}）`,
  };
}

function cubeParams(version: string, stime: string, etime: string, tier = ""): Record<string, string> {
  return {
    queueId: TFT_QUEUE_DEFAULT,
    version,
    stime,
    etime,
    tier,
    level: "",
    threeStarCount: "",
    artifactCount: "",
    emblemCount: "",
    radiantCount: "",
    filterOptions: "",
  };
}

type StaticKind = "chess" | "equips" | "hexes" | "jobs" | "races" | "versionConfig";

const STATIC_URLS: Record<StaticKind, string> = {
  chess: TFT_CHESS_URL,
  equips: TFT_EQUIP_URL,
  hexes: TFT_HEX_URL,
  jobs: TFT_JOB_URL,
  races: TFT_RACE_URL,
  versionConfig: TFT_VERSIONCONFIG_URL,
};

const staticRows = new Map<StaticKind, TimedEntry<Record<string, unknown>[]>>();
const staticInflight = new Map<StaticKind, Promise<Record<string, unknown>[]>>();

function rowsOfPayload(payload: unknown): Record<string, unknown>[] {
  let inner: unknown = payload;
  if (isRecord(inner) && "data" in inner) inner = (inner as Record<string, unknown>)["data"];
  if (Array.isArray(inner)) return records(inner);
  if (isRecord(inner)) return Object.values(inner).filter(isRecord);
  return [];
}

async function staticRowsOf(kind: StaticKind, signal?: AbortSignal): Promise<Record<string, unknown>[]> {
  if (signal?.aborted) throw new Error("请求已取消");
  const hit = staticRows.get(kind);
  if (hit && Date.now() - hit.at < TFT_STATIC_TTL) return hit.value;
  const task = sharedTask(staticInflight, kind, async () => {
    const payload = await fetchJson<unknown>(STATIC_URLS[kind]);
    const rows = rowsOfPayload(payload);
    staticRows.set(kind, { at: Date.now(), value: rows });
    return rows;
  });
  return abortableTask(task, signal);
}

function alphaKey(value: unknown): string {
  return str(value).toLowerCase().replace(/[^a-z]/g, "");
}

function addKey(
  map: Map<string, Record<string, unknown>>,
  key: string,
  row: Record<string, unknown>,
): void {
  if (!key) return;
  if (map.has(key)) return;
  map.set(key, row);
}

const TFT_STAT_LABELS: Record<string, string> = {
  scaleArmor: "护甲",
  scaleMR: "魔法抗性",
  scaleHealth: "生命值",
  scaleAD: "攻击力",
  scaleAP: "法术强度",
  scaleAS: "攻击速度",
  scaleCrit: "暴击",
  scaleSV: "全能吸血",
  scaleDA: "伤害增幅",
  scaleDR: "伤害减免",
  scaleMana: "法力值",
  scaleArmorPen: "护甲穿透",
  scaleMagicPen: "法术穿透",
  scaleLifesteal: "生命偷取",
  scaleRange: "攻击距离",
  scaleMoveSpeed: "移动速度",
  scaleManaRegen: "法力回复",
  scaleCritMult: "暴击伤害",
  star: "★",
};

function stripTags(text: string): string {
  return text
    .replace(/<\/?(?:br|row|p)\b[^>]*>/gi, " ")
    .replace(/<[^>]+>/g, "");
}

function decodeUnicode(text: string): string {
  if (!/\\u[0-9a-fA-F]{4}/.test(text)) return text;
  try {
    return JSON.parse(`"${text.replace(/"/g, '\\"')}"`) as string;
  } catch {
    return text;
  }
}

export function tftStatText(text: string): string {
  const parsed = text.includes("%i:")
    ? text.replace(/%i:([A-Za-z0-9_]+)%/g, (_whole, key: string) => {
        const label = TFT_STAT_LABELS[key];
        return label ? ` ${label}` : "";
      })
    : text;
  return parsed
    .replace(/[ \t]+/g, " ")
    .replace(/ +([，。；、：:,.;])/g, "$1")
    .trim();
}

function cleanText(value: unknown): string {
  const text = decodeUnicode(str(value));
  return tftStatText(stripTags(text).replace(/\s+/g, " "));
}

function splitNames(value: unknown): string[] {
  const items = Array.isArray(value) ? value.map((item) => str(item)) : str(value).split(",");
  const names: string[] = [];
  for (const item of items) {
    const text = cleanText(item);
    if (text) names.push(text);
  }
  return names;
}

interface StaticIndex {
  hero: Map<string, Record<string, unknown>>;
  equip: Map<string, Record<string, unknown>>;
  trait: Map<string, Record<string, unknown>>;
  hex: Map<string, Record<string, unknown>>;
}

let staticIndex: TimedEntry<StaticIndex> | null = null;
const staticIndexInflight = new Map<string, Promise<StaticIndex>>();

function buildHeroIndex(rows: Record<string, unknown>[]): Map<string, Record<string, unknown>> {
  const map = new Map<string, Record<string, unknown>>();
  for (const row of rows) {
    const en = str(row.hero_EN_name);
    const file = str(row.name);
    const stem = file.replace(/\.png$/i, "");
    for (const key of [
      en,
      en.toUpperCase(),
      alphaKey(en),
      file,
      file.toUpperCase(),
      stem,
      stem.toUpperCase(),
      alphaKey(file),
      cleanText(row.displayName),
      str(row.chessId),
      str(row.TFTID),
      str(row.id),
    ]) {
      addKey(map, key, row);
    }
  }
  return map;
}

function buildEquipIndex(rows: Record<string, unknown>[]): Map<string, Record<string, unknown>> {
  const map = new Map<string, Record<string, unknown>>();
  for (const row of rows) {
    const en = str(row.englishName);
    for (const key of [
      en,
      en.toUpperCase(),
      alphaKey(en),
      str(row.equipId),
      str(row.TFTID),
      str(row.id),
      cleanText(row.name),
    ]) {
      addKey(map, key, row);
    }
  }
  return map;
}

function buildTraitIndex(jobs: Record<string, unknown>[], races: Record<string, unknown>[]): Map<string, Record<string, unknown>> {
  const map = new Map<string, Record<string, unknown>>();
  for (const [kind, rows] of [
    ["job", jobs],
    ["race", races],
  ] as [string, Record<string, unknown>[]][]) {
    for (const row of rows) {
      const entry: Record<string, unknown> = { ...row, kind };
      const characterId = str(row.characterid);
      for (const key of [
        characterId,
        characterId.toUpperCase(),
        alphaKey(characterId),
        str(row.traitId),
        str(row.TFTID),
        str(row.id),
        cleanText(row.name),
      ]) {
        addKey(map, key, entry);
      }
    }
  }
  return map;
}

function buildHexIndex(rows: Record<string, unknown>[]): Map<string, Record<string, unknown>> {
  const map = new Map<string, Record<string, unknown>>();
  for (const row of rows) {
    const augment = str(row.augments);
    for (const key of [
      augment,
      augment.toUpperCase(),
      alphaKey(augment),
      str(row.hexId),
      str(row.id),
      cleanText(row.name),
    ]) {
      addKey(map, key, row);
    }
  }
  return map;
}

async function tftStaticIndex(signal?: AbortSignal): Promise<StaticIndex> {
  if (signal?.aborted) throw new Error("请求已取消");
  if (staticIndex && Date.now() - staticIndex.at < TFT_STATIC_TTL) return staticIndex.value;
  const task = sharedTask(staticIndexInflight, "index", async () => {
    const [chess, equips, hexes, jobs, races] = await Promise.all([
      staticRowsOf("chess"),
      staticRowsOf("equips"),
      staticRowsOf("hexes"),
      staticRowsOf("jobs"),
      staticRowsOf("races"),
    ]);
    const index: StaticIndex = {
      hero: buildHeroIndex(chess),
      equip: buildEquipIndex(equips),
      trait: buildTraitIndex(jobs, races),
      hex: buildHexIndex(hexes),
    };
    staticIndex = { at: Date.now(), value: index };
    return index;
  });
  return abortableTask(task, signal);
}

function lookupRow(
  map: Map<string, Record<string, unknown>>,
  raw: string,
): Record<string, unknown> | null {
  const text = raw.trim();
  if (!text) return null;
  const direct = map.get(text) ?? map.get(text.toUpperCase()) ?? map.get(alphaKey(text));
  return direct ?? null;
}

export interface TftHeroInfo {
  id: string;
  name: string;
  price: number | null;
  contentId: string;
  traits: string[];
  picture: string;
  skillName: string;
}

export interface TftEquipInfo {
  id: string;
  name: string;
  typeLabel: string;
  typeId: number | null;
  picture: string;
  effect: string;
  components: string[];
}

export interface TftTraitInfo {
  id: string;
  traitId: string;
  name: string;
  kind: string;
  picture: string;
  thresholds: string[];
  introduce: string;
}

export interface TftHexInfo {
  id: string;
  hexId: string;
  name: string;
  level: number | null;
  picture: string;
  desc: string;
}

function heroInfo(index: StaticIndex, raw: string): TftHeroInfo | null {
  const row = lookupRow(index.hero, raw);
  if (!row) return null;
  const file = str(row.name);
  return {
    id: raw,
    name: cleanText(row.displayName) || raw,
    price: asInt(row.price),
    contentId: str(row.chessId),
    traits: [...splitNames(row.races), ...splitNames(row.jobs)],
    picture: file ? `${TFT_CHAMPION_IMAGE_BASE}${file}` : "",
    skillName: cleanText(row.skillName),
  };
}

function equipInfo(index: StaticIndex, raw: string): TftEquipInfo | null {
  const row = lookupRow(index.equip, raw);
  if (!row) return null;
  const typeId = asInt(row.type);
  const formula = str(row.formula)
    .split(",")
    .map((item) => item.trim())
    .filter(Boolean);
  return {
    id: raw,
    name: cleanText(row.name) || raw,
    typeLabel: TFT_EQUIP_TYPE_LABELS[str(typeId)] ?? "",
    typeId,
    picture: str(row.imagePath),
    effect: cleanText(row.effect),
    components: formula,
  };
}

function traitCore(raw: string): string {
  return raw.split(",")[0].trim();
}

function traitInfo(index: StaticIndex, raw: string): TftTraitInfo | null {
  const core = traitCore(raw);
  const row = lookupRow(index.trait, core);
  if (!row) return null;
  const level = record(row.level);
  return {
    id: core,
    traitId: str(row.traitId),
    name: cleanText(row.name) || core,
    kind: str(row.kind),
    picture: str(row.imagePath),
    thresholds: Object.keys(level).sort((left, right) => Number(left) - Number(right)),
    introduce: cleanText(row.introduce),
  };
}

function hexInfo(index: StaticIndex, raw: string): TftHexInfo | null {
  const row = lookupRow(index.hex, raw);
  if (!row) return null;
  return {
    id: str(row.augments) || raw,
    hexId: str(row.hexId),
    name: cleanText(row.name) || raw,
    level: asInt(row.type),
    picture: str(row.imgUrl),
    desc: cleanText(row.description),
  };
}

function emblemName(index: StaticIndex, raw: string): string {
  const base = raw.endsWith("_Emblem") ? raw.slice(0, raw.length - "_Emblem".length) : "";
  const info = base ? traitInfo(index, base) : null;
  if (info) return info.name;
  const equip = equipInfo(index, raw);
  return equip ? equip.name : raw;
}

function heroRefOf(
  index: StaticIndex,
  raw: unknown,
  extra: Partial<HeroRef> = {},
): HeroRef {
  const id = str(raw);
  const info = heroInfo(index, id);
  const ref: HeroRef = {
    id,
    heroId: id,
    heroName: info?.name ?? id,
    ...extra,
  };
  if (info && info.price !== null) ref.price = info.price;
  return ref;
}

function equipRefOf(equipId: unknown, heroId: unknown): EquipRef {
  const hero = str(heroId);
  return { heroId: hero, equipId: str(equipId), compHeroId: hero };
}

interface TraitRefEx extends TraitRef {
  count: number | null;
}

function traitRefOf(index: StaticIndex, item: unknown): TraitRefEx {
  const raw = isRecord(item) ? str(item.trait_id) : str(item);
  const count = isRecord(item) ? asInt(item.chess_num) : null;
  const info = traitInfo(index, raw) ?? traitInfo(index, raw.split(";")[0]);
  return { id: raw, name: info?.name ?? raw, count };
}

function traitParam(items: unknown): string {
  const parts: string[] = [];
  for (const item of Array.isArray(items) ? items : []) {
    if (isRecord(item)) {
      const id = str(item.trait_id).trim();
      const num = str(item.chess_num).trim();
      if (!id) continue;
      parts.push(num ? `${id},${num}` : id);
      continue;
    }
    const text = str(item).trim();
    if (text) parts.push(text);
  }
  return parts.join(";");
}

export interface TftDetailParams {
  champions: string;
  mainTraits: string;
  carry: string;
  minors: string;
}

export interface TftDetailRequest extends TftDetailParams {
  queue: string;
  tierPart: string;
  timeType: string;
}

function escapePart(value: string): string {
  return str(value).replace(/%/g, "%25").replace(/\|/g, "%7C");
}

function unescapePart(value: string): string {
  return value.replace(/%7C/gi, "|").replace(/%25/g, "%");
}

export function tftParamsKey(params: TftDetailParams): string {
  return [params.champions, params.mainTraits, params.carry, params.minors]
    .map((part) => escapePart(str(part)))
    .join("|");
}

export function tftParseParamsKey(key: string): TftDetailRequest {
  const parts = str(key).split("|").map((part) => unescapePart(part));
  const [champions = "", mainTraits = "", carry = "", minors = ""] = parts;
  return {
    champions,
    mainTraits,
    carry,
    minors,
    queue: TFT_QUEUE_ID,
    tierPart: TFT_TIER_PART_ALL,
    timeType: TFT_TIME_TYPE_DETAIL,
  };
}

function buildDetailParams(
  champions: unknown,
  mainTraits: unknown,
  minorTraits: unknown,
  carry: unknown,
): TftDetailParams {
  const championList = Array.isArray(champions) ? champions.map((item) => str(item)) : [];
  return {
    champions: championList.join(","),
    mainTraits: traitParam(mainTraits),
    carry: str(carry),
    minors: traitParam(minorTraits),
  };
}

function detailQuery(request: TftDetailRequest): Record<string, string> {
  return {
    champion_content_id: request.champions,
    main_traits_id: request.mainTraits,
    mc_champion_id: request.carry,
    minor_traits_id: request.minors,
    queue_id: request.queue,
    tier_part: request.tierPart,
    time_type: request.timeType,
  };
}

function detailTitle(index: StaticIndex, request: TftDetailRequest): string {
  const traitNames = request.mainTraits
    .split(";")
    .map((item) => traitCore(item))
    .filter(Boolean)
    .map((id) => traitInfo(index, id)?.name ?? id);
  const carryName = request.carry ? heroInfo(index, request.carry)?.name ?? "" : "";
  const title = [...traitNames, carryName].filter(Boolean).join(" ");
  return title || request.carry || tftParamsKey(request);
}

export interface TftCompSummary extends CompSummary {
  title: string;
  tag: string;
  params: string;
  avgRankDelta: number | null;
  finalLevel: number | null;
  total: number | null;
  score: number | null;
}

export interface TftCompRankResult {
  version: string;
  date: string;
  startDate: string;
  endDate: string;
  note: string | null;
  minSampleSize: number;
  total: number;
  comps: TftCompSummary[];
}

export interface TftCompRankOptions extends TftWindowOptions {
  limit?: number;
  minSampleSize?: number;
}

function compSummaryOf(index: StaticIndex, row: Record<string, unknown>): TftCompSummary {
  const lineup = record(row.lineup);
  const sample = asInt(row.comp_s);
  const carry = str(lineup.main_c_chess_id);
  const assist = str(row.assist_chess_id);
  const secondAssist = str(row.second_assist_chess_id);
  const params = buildDetailParams(
    row.champion_content_id_num,
    row.main_traits_num,
    row.minor_traits_num,
    row.mc_champion_id_num,
  );
  const key = tftParamsKey(params);
  const mainTraits = records(row.main_traits).map((item) => traitRefOf(index, item));
  const minorTraits = records(row.minor_traits).map((item) => traitRefOf(index, item));
  const tag = cleanText(row.lineup_tag);
  const carryName = carry ? heroInfo(index, carry)?.name ?? carry : "";
  const traitNames = mainTraits.map((trait) => trait.name).join("+");
  const title =
    (carryName && tag ? `${carryName} · ${tag}` : tag) ||
    [traitNames, carryName].filter(Boolean).join(" ") ||
    key;
  const heroes = (Array.isArray(lineup.chess_ids) ? lineup.chess_ids : []).map((item) => {
    const id = str(item);
    const extra: Partial<HeroRef> = {};
    if (id === carry) extra.isCarry = true;
    if (id === assist) extra.isSubCarry = true;
    return heroRefOf(index, id, extra);
  });
  const equips: EquipRef[] = [
    ...(Array.isArray(row.main_c_chess_equip) ? row.main_c_chess_equip : []).map((item) =>
      equipRefOf(item, carry),
    ),
    ...(Array.isArray(row.assist_chess_equip) ? row.assist_chess_equip : []).map((item) =>
      equipRefOf(item, assist),
    ),
    ...(Array.isArray(row.second_assist_chess_equip)
      ? row.second_assist_chess_equip
      : []
    ).map((item) => equipRefOf(item, secondAssist)),
  ];
  const traits: TraitRefEx[] = [...mainTraits, ...minorTraits];
  return {
    compId: key,
    name: title,
    title,
    tag,
    heroes,
    traits,
    equips,
    params: key,
    top4Rate: asRate(row.top4_cnt, sample),
    topRate: asRate(row.top1_cnt, sample),
    pickRate: asPercent(row.comp_rate),
    avgPlacement: asFloat(row.avg_rank, 3),
    sampleCount: sample,
    tier: str(row.tier) || null,
    dataMode: "tft",
    avgRankDelta: asFloat(row.avg_rank_delta, 3),
    finalLevel: asInt(row.final_level),
    total: asInt(row.total),
    score: asFloat(row.score, 4),
  };
}

export async function tftCompRank(options: TftCompRankOptions = {}): Promise<TftCompRankResult> {
  const window = await tftResolveWindow(options);
  const minSample = options.minSampleSize ?? 10;
  const limit = options.limit ?? 100;
  const params = {
    ...cubeParams(window.version, window.date, window.date),
    minSampleSize: String(minSample),
    limit: String(limit),
  };
  const [data, index] = await Promise.all([
    cachedProxy(TFT_ALIAS.lineupRank, params, TFT_STAT_TTL, TFT_VERSION_ID, options.signal),
    tftStaticIndex(options.signal),
  ]);
  const rows = records(data);
  const comps = rows.map((row) => compSummaryOf(index, row));
  return {
    version: window.version,
    date: window.date,
    startDate: window.startDate,
    endDate: window.endDate,
    note: window.note,
    minSampleSize: minSample,
    total: comps.length,
    comps,
  };
}

export interface TftCompTrendsOptions extends TftWindowOptions {
  limit?: number;
  force?: boolean;
}

const TFT_TREND_DAYS = 7;
const TFT_TREND_RANK_CAP = 100;

const trendCache = new Map<string, TimedEntry<CompTrendsResult>>();
const trendInflight = new Map<string, Promise<CompTrendsResult>>();

function trendDayBefore(day: string, offset: number): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day);
  if (!match) return day;
  const year = Number(match[1]);
  const month = Number(match[2]) - 1;
  const base = new Date(year, month, Number(match[3]));
  return isoDate(new Date(base.getFullYear(), base.getMonth(), base.getDate() - offset));
}

export function tftTrendDates(window: TftWindow): string[] {
  const end = str(window.date).trim();
  if (!/^\d{4}-\d{2}-\d{2}$/.test(end)) return [end];
  const days: string[] = [];
  for (let offset = TFT_TREND_DAYS - 1; offset >= 0; offset -= 1) {
    days.push(trendDayBefore(end, offset));
  }
  return days;
}

function tftTrendCompKey(comp: TftCompSummary): string {
  const key = str(comp.params).trim();
  if (key) return key;
  return str(comp.compId).trim();
}

function tftTrendPointOf(day: string, comp: TftCompSummary): TrendPoint {
  return {
    date: day,
    playRate: comp.pickRate ?? null,
    avgPlacement: comp.avgPlacement ?? null,
    top4Rate: comp.top4Rate ?? null,
    sampleCount: comp.sampleCount ?? null,
  };
}

async function tftCompTrendsBuild(window: TftWindow, limit: number): Promise<CompTrendsResult> {
  const days = tftTrendDates(window);
  const points = new Map<string, TrendPoint[]>();
  const current = new Map<string, TftCompSummary>();
  const order: string[] = [];
  let loaded = 0;
  let lastError: unknown = null;
  for (const day of days) {
    let rank: TftCompRankResult;
    try {
      rank = await tftCompRank({ date: day, limit });
    } catch (error) {
      lastError = error;
      continue;
    }
    loaded += 1;
    const chosen = new Map<string, TftCompSummary>();
    const sequence: string[] = [];
    for (const comp of rank.comps) {
      const key = tftTrendCompKey(comp);
      if (!key) continue;
      const kept = chosen.get(key);
      if (!kept) sequence.push(key);
      if (kept && (kept.sampleCount ?? 0) >= (comp.sampleCount ?? 0)) continue;
      chosen.set(key, comp);
    }
    for (const key of sequence) {
      const comp = chosen.get(key);
      if (!comp) continue;
      const list = points.get(key);
      if (!list) order.push(key);
      const next = list ?? [];
      next.push(tftTrendPointOf(day, comp));
      points.set(key, next);
      current.set(key, comp);
    }
  }
  if (loaded === 0) {
    if (lastError) throw lastError;
    throw new TftError("云顶阵容趋势没有可用数据");
  }
  const comps: CompTrend[] = order.map((key) => ({
    comp: current.get(key) as TftCompSummary,
    points: points.get(key) ?? [],
  }));
  return { setId: 0, gameVersion: window.version, comps, failed: 0 };
}

function resetTrendCache(): void {
  trendCache.clear();
  for (const key of Array.from(proxyCache.keys())) {
    if (key.includes(`|${TFT_ALIAS.lineupRank}|`)) proxyCache.delete(key);
  }
}

export async function tftCompTrends(options: TftCompTrendsOptions = {}): Promise<CompTrendsResult> {
  const window = await tftResolveWindow(options);
  if (options.force) resetTrendCache();
  const key = `${window.version}|${window.date}`;
  const hit = trendCache.get(key);
  if (hit && Date.now() - hit.at < TFT_STAT_TTL) return hit.value;
  const limit = options.limit ?? TFT_TREND_RANK_CAP;
  const task = sharedTask(trendInflight, key, async () => {
    const result = await tftCompTrendsBuild(window, limit);
    trendCache.set(key, { at: Date.now(), value: result });
    trimCache(trendCache, TFT_CACHE_LIMIT);
    return result;
  });
  return abortableTask(task, options.signal);
}

export interface TftCompPieces {
  heroes: CompHeroesPiece;
  hexes: CompHexesPiece;
  equips: CompEquipsPiece;
  "battle-builds": BattleBuildGroup[];
  trend: CompTrendPiece;
}

export interface TftCompDetailResult {
  params: string;
  found: boolean;
  detail: CompDetail;
  pieces: TftCompPieces;
}

function emptyPieces(compId: string): TftCompPieces {
  return {
    heroes: { compId, heroes: [] },
    hexes: { compId, hexes: [] },
    equips: { compId, equips: [] },
    "battle-builds": [],
    trend: { compId, trend: [] },
  };
}

function detailHeroes(
  index: StaticIndex,
  data: Record<string, unknown>,
  compId: string,
  carry: string,
): CompHeroesPiece {
  const heroes: CompHeroStat[] = records(data.key_champion_data).map((item) => {
    const chessId = str(item.chess_id);
    const info = record(item.info);
    const stars: StarBreakdown[] = [
      { starLevel: 1, playRate: asPercent(info["1_star_percent"]) },
      { starLevel: 2, playRate: asPercent(info["2_star_percent"]) },
      { starLevel: 3, playRate: asPercent(info["3_star_percent"]) },
    ];
    const ref = heroRefOf(index, chessId, chessId === carry ? { isCarry: true } : {});
    return {
      ...ref,
      isCore: true,
      sampleCount: null,
      playRate: asPercent(info.use_rate),
      avgPlacement: asFloat(info.avg_rank, 3),
      top4Rate: asPercent(info.top_4_rate),
      topRate: asPercent(info.top_1_rate),
      starBreakdown: stars,
    };
  });
  return { compId, heroes };
}

interface EquipAccumulator {
  sample: number;
  weighted: Map<string, { total: number; weight: number }>;
}

function collectEquipRow(
  buckets: Map<string, EquipAccumulator>,
  equipId: string,
  sample: number | null,
  avgPlacement: number | null,
  top4Rate: number | null,
  topRate: number | null,
  playRate: number | null = null,
): void {
  if (!equipId) return;
  let bucket = buckets.get(equipId);
  if (!bucket) {
    bucket = { sample: 0, weighted: new Map() };
    buckets.set(equipId, bucket);
  }
  if (sample !== null) bucket.sample += sample;
  const weight = sample !== null && sample > 0 ? sample : 0;
  if (weight <= 0) return;
  for (const [field, value] of [
    ["avgPlacement", avgPlacement],
    ["top4Rate", top4Rate],
    ["topRate", topRate],
    ["playRate", playRate],
  ] as [string, number | null][]) {
    if (value === null) continue;
    const entry = bucket.weighted.get(field) ?? { total: 0, weight: 0 };
    entry.total += value * weight;
    entry.weight += weight;
    bucket.weighted.set(field, entry);
  }
}

function detailEquips(
  index: StaticIndex,
  data: Record<string, unknown>,
  compId: string,
): CompEquipsPiece {
  const buckets = new Map<string, EquipAccumulator>();
  for (const group of records(data.equip_data)) {
    for (const sub of records(group.list)) {
      const info = record(sub.info);
      const equipId = str(info.equip_id);
      for (const row of records(sub.list)) {
        collectEquipRow(
          buckets,
          equipId,
          asInt(row.use_num),
          asFloat(row.avg_rank, 3),
          asPercent(row.top_4_rate),
          asPercent(row.top_1_rate),
          asPercent(row.use_rate),
        );
      }
    }
  }
  for (const item of records(data.key_champion_units_data)) {
    for (const equip of records(item.equip_list)) {
      collectEquipRow(
        buckets,
        str(equip.equip_id),
        asInt(equip.use_num),
        asFloat(equip.avg_rank, 3),
        null,
        null,
        asPercent(equip.use_rate),
      );
    }
  }
  const equips: CompEquipStat[] = [...buckets.entries()].map(([equipId, bucket]) => {
    const info = equipInfo(index, equipId);
    const stat: CompEquipStat = {
      equipId,
      name: info?.name ?? emblemName(index, equipId),
      sampleCount: bucket.sample,
      playRate: null,
      avgPlacement: null,
      top4Rate: null,
      topRate: null,
    };
    if (info?.picture) stat.picture = info.picture;
    for (const field of ["playRate", "avgPlacement", "top4Rate", "topRate"] as const) {
      const entry = bucket.weighted.get(field);
      stat[field] = entry && entry.weight > 0 ? round(entry.total / entry.weight, 4) : null;
    }
    return stat;
  });
  equips.sort((left, right) => (right.sampleCount ?? 0) - (left.sampleCount ?? 0));
  return { compId, equips };
}

function detailHexes(
  index: StaticIndex,
  data: Record<string, unknown>,
  compId: string,
): CompHexesPiece {
  const hexes: CompHexStat[] = records(data.augment_data).map((item) => {
    const runeId = str(item.rune_id);
    const info = record(item.info);
    const meta = hexInfo(index, runeId);
    const stat: CompHexStat = {
      hexId: runeId,
      name: meta?.name ?? runeId,
      level: asInt(info.rune_id_rank),
      sampleCount: asInt(info.use_num),
      playRate: asPercent(info.use_rate),
      avgPlacement: asFloat(info.avg_rank, 3),
      top4Rate: null,
      topRate: null,
      tier: null,
      placementDelta: null,
    };
    if (meta?.picture) stat.icon = meta.picture;
    return stat;
  });
  return { compId, hexes };
}

function detailBattleBuilds(
  index: StaticIndex,
  data: Record<string, unknown>,
  compId: string,
): BattleBuildGroup[] {
  const groups: BattleBuildGroup[] = [];
  for (const entry of records(data.level_change_lineup_data)) {
    const level = asInt(entry.level);
    const builds: BattleBuild[] = [];
    for (const row of records(entry.list)) {
      const params = buildDetailParams(
        row.lineup,
        row.main_trait_list,
        row.sub_trait_list,
        row.main_c_chess,
      );
      const key = tftParamsKey(params);
      const heroes: BattleBuildHero[] = (Array.isArray(row.lineup) ? row.lineup : []).map((item) => {
        const id = str(item);
        const hero: BattleBuildHero = { heroId: id };
        const info = heroInfo(index, id);
        if (info && info.price !== null) hero.heroType = info.price;
        return hero;
      });
      const build: BattleBuild = {
        id: key,
        peopleNum: level ?? undefined,
        sampleCount: asInt(row.use_num),
        avgPlacement: asFloat(row.avg_rank, 3),
        top4Rate: asPercent(row.top_4_rate),
        topRate: asPercent(row.top_1_rate),
        buildKey: key,
        heroes,
        rank: asInt(row.rank) ?? undefined,
      };
      builds.push(build);
    }
    groups.push({
      peopleNum: level ?? 0,
      builds,
    });
  }
  groups.sort((left, right) => left.peopleNum - right.peopleNum);
  return groups;
}

function detailOf(
  index: StaticIndex,
  data: Record<string, unknown>,
  request: TftDetailRequest,
): CompDetail {
  const lineup = record(data.lineup_data);
  const compId = tftParamsKey(request);
  const title = detailTitle(index, request);
  const carry = request.carry;
  const assistIds = (Array.isArray(lineup.assist_chess) ? lineup.assist_chess : []).map((item) =>
    str(item),
  );
  const secondAssist = str(lineup.second_assist_chess);
  const heroes = (Array.isArray(lineup.core_chess) ? lineup.core_chess : []).map((item) => {
    const id = str(item);
    const extra: Partial<HeroRef> = { isCore: true };
    if (id === carry) extra.isCarry = true;
    return heroRefOf(index, id, extra);
  });
  const equips: EquipRef[] = [
    ...(Array.isArray(lineup.main_c_chess_equip) ? lineup.main_c_chess_equip : []).map((item) =>
      equipRefOf(item, carry),
    ),
    ...(Array.isArray(lineup.assist_chess_equip) ? lineup.assist_chess_equip : []).map((item) =>
      equipRefOf(item, assistIds[0] ?? ""),
    ),
    ...(Array.isArray(lineup.second_assist_chess_equip)
      ? lineup.second_assist_chess_equip
      : []
    ).map((item) => equipRefOf(item, secondAssist)),
  ];
  const traits: TraitRefEx[] = [
    ...request.mainTraits
      .split(";")
      .filter(Boolean)
      .map((item) => traitRefOf(index, { trait_id: traitCore(item), chess_num: item.split(",")[1] })),
    ...request.minors
      .split(";")
      .filter(Boolean)
      .map((item) => traitRefOf(index, { trait_id: traitCore(item), chess_num: item.split(",")[1] })),
  ];
  const sample = asInt(lineup.use_num);
  return {
    compId,
    name: title,
    heroes,
    traits,
    equips,
    top4Rate: asPercent(lineup.top_4_rate),
    topRate: asPercent(lineup.top_1_rate),
    pickRate: asPercent(lineup.use_rate),
    avgPlacement: asFloat(lineup.avg_rank, 3),
    sampleCount: sample,
    tier: null,
    dataMode: "tft",
    desc: null,
    gameCode: null,
    placementDistribution: null,
  };
}

export function tftDetailRequestOf(input: string | TftDetailParams): TftDetailRequest {
  if (typeof input === "string") return tftParseParamsKey(input);
  return {
    champions: str(input.champions),
    mainTraits: str(input.mainTraits),
    carry: str(input.carry),
    minors: str(input.minors),
    queue: TFT_QUEUE_ID,
    tierPart: TFT_TIER_PART_ALL,
    timeType: TFT_TIME_TYPE_DETAIL,
  };
}

export async function tftCompDetail(
  input: string | TftDetailParams,
  signal?: AbortSignal,
  burst = false,
): Promise<TftCompDetailResult> {
  const request = tftDetailRequestOf(input);
  const compId = tftParamsKey(request);
  const empty = emptyPieces(compId);
  if (!request.champions.trim() || !request.mainTraits.trim() || !request.carry.trim()) {
    throw new TftError("缺少阵容详情必要参数：champions / mainTraits / carry", 100);
  }
  const query = detailQuery(request);
  const [data, index] = await Promise.all([
    cachedProxy(TFT_ALIAS.allDetail, query, TFT_STAT_TTL, TFT_VERSION_ID, signal, burst),
    tftStaticIndex(signal),
  ]);
  const payload = record(data);
  const found = Boolean(str(payload.id));
  if (!found) {
    return {
      params: compId,
      found: false,
      detail: {
        compId,
        name: detailTitle(index, request),
        heroes: [],
        traits: [],
        equips: [],
        dataMode: "tft",
      },
      pieces: empty,
    };
  }
  const detail = detailOf(index, payload, request);
  const pieces: TftCompPieces = {
    heroes: detailHeroes(index, payload, compId, request.carry),
    hexes: detailHexes(index, payload, compId),
    equips: detailEquips(index, payload, compId),
    "battle-builds": detailBattleBuilds(index, payload, compId),
    trend: { compId, trend: [] },
  };
  return { params: compId, found: true, detail, pieces };
}

export async function tftCompPiece<K extends keyof TftCompPieces>(
  input: string | TftDetailParams,
  piece: K,
  signal?: AbortSignal,
): Promise<TftCompPieces[K]> {
  const result = await tftCompDetail(input, signal);
  return result.pieces[piece];
}

export async function tftCompPieces(
  input: string | TftDetailParams,
  signal?: AbortSignal,
): Promise<TftCompPieces> {
  return (await tftCompDetail(input, signal)).pieces;
}

export interface TftPositionSpot {
  rank: number | null;
  x: number | null;
  y: number | null;
  useRate: number | null;
  winRate: number | null;
  score: number | null;
}

export interface TftChampionPosition {
  heroId: string;
  name: string;
  picture?: string;
  price: number | null;
  spots: TftPositionSpot[];
}

export interface TftFinalPosition {
  heroId: string;
  name: string;
  rank: number | null;
  x: number | null;
  y: number | null;
  score: number | null;
}

export interface TftExcessLineup {
  degree: number | null;
  heroes: HeroRef[];
  useRate: number | null;
  winRate: number | null;
}

export interface TftCompPositionResult {
  params: string;
  positions: TftChampionPosition[];
  finalPositions: TftFinalPosition[];
  excessive: TftExcessLineup[];
}

const TFT_BOARD_COLS = 7;
const TFT_BOARD_ROWS = 4;

export function tftBoardCell(x: number | null, y: number | null): string {
  if (x === null || y === null || !Number.isFinite(x) || !Number.isFinite(y)) return "";
  if (x < 1 || x > TFT_BOARD_COLS || y < 1 || y > TFT_BOARD_ROWS) return "";
  return `${TFT_BOARD_ROWS + 1 - y},${x}`;
}

export function tftLocationCell(raw: string): string {
  const parts = raw.split(/[,;|\s]+/).filter(Boolean);
  if (parts.length < 2) return "";
  const row = Number(parts[0]);
  const col = Number(parts[1]);
  if (!Number.isFinite(row) || !Number.isFinite(col)) return "";
  if (row < 1 || row > TFT_BOARD_ROWS || col < 1 || col > TFT_BOARD_COLS) return "";
  return `${row},${col}`;
}

export function tftPositionCells(result: TftCompPositionResult): Record<string, string> {
  const candidates = result.positions.map((champion) => {
    const spots = [...champion.spots].sort(
      (left, right) =>
        (right.useRate ?? 0) - (left.useRate ?? 0) || (left.rank ?? 999) - (right.rank ?? 999),
    );
    return {
      heroId: champion.heroId,
      weight: spots[0]?.useRate ?? 0,
      cells: spots.map((spot) => tftBoardCell(spot.x, spot.y)).filter(Boolean),
    };
  });
  for (const final of result.finalPositions) {
    const cell = tftBoardCell(final.x, final.y);
    if (!cell) continue;
    const row = candidates.find((item) => item.heroId === final.heroId);
    if (row) {
      if (!row.cells.includes(cell)) row.cells.push(cell);
      continue;
    }
    candidates.push({ heroId: final.heroId, weight: 0, cells: [cell] });
  }
  candidates.sort((left, right) => right.weight - left.weight);
  const taken = new Set<string>();
  const cells: Record<string, string> = {};
  for (const item of candidates) {
    const cell = item.cells.find((value) => !taken.has(value));
    if (!cell) continue;
    taken.add(cell);
    cells[item.heroId] = cell;
  }
  return cells;
}

export async function tftCompPosition(
  input: string | TftDetailParams,
  signal?: AbortSignal,
  burst = false,
): Promise<TftCompPositionResult> {
  const request = tftDetailRequestOf(input);
  const compId = tftParamsKey(request);
  const query = detailQuery(request);
  const [data, index] = await Promise.all([
    cachedProxy(TFT_ALIAS.position, query, TFT_STAT_TTL, TFT_VERSION_ID, signal, burst),
    tftStaticIndex(signal),
  ]);
  const payload = record(data);
  const positions: TftChampionPosition[] = records(payload.content_pos_data).map((item) => {
    const heroId = str(item.chess_id);
    const info = heroInfo(index, heroId);
    const row: TftChampionPosition = {
      heroId,
      name: info?.name ?? heroId,
      price: info?.price ?? null,
      spots: records(item.position_data).map((spot) => {
        const position = record(spot.position);
        return {
          rank: asInt(spot.rank),
          x: asInt(position.x),
          y: asInt(position.y),
          useRate: asPercent(spot.use_rate),
          winRate: asPercent(spot.win_rate),
          score: asFloat(spot.score, 4),
        };
      }),
    };
    if (info?.picture) row.picture = info.picture;
    return row;
  });
  const finalPositions: TftFinalPosition[] = records(payload.final_pos_data).map((item) => {
    const heroId = str(item.chess_id);
    return {
      heroId,
      name: heroInfo(index, heroId)?.name ?? heroId,
      rank: asInt(item.rank),
      x: asInt(item.x),
      y: asInt(item.y),
      score: asFloat(item.score, 4),
    };
  });
  const excessive: TftExcessLineup[] = records(payload.excessive_content_data).map((item) => ({
    degree: asInt(item.degree),
    heroes: (Array.isArray(item.lineup) ? item.lineup : []).map((id) => heroRefOf(index, id)),
    useRate: asPercent(item.use_rate),
    winRate: asPercent(item.win_rate),
  }));
  return { params: compId, positions, finalPositions, excessive };
}

export interface TftDistEntry {
  key: string;
  count: number;
}

export interface TftOverview {
  totalGames: number;
  top4Count: number | null;
  top1Count: number | null;
  top4Rate: number | null;
  top1Rate: number | null;
  avgRank: number | null;
  avgLevel: number | null;
  rankDist: TftDistEntry[];
  levelDist: TftDistEntry[];
}

export interface TftOverviewResult extends TftWindow {
  overview: TftOverview;
}

function parseDist(raw: unknown): TftDistEntry[] {
  let items: unknown = raw;
  if (typeof raw === "string") {
    const text = raw.trim();
    if (!text) return [];
    try {
      items = JSON.parse(text) as unknown;
    } catch {
      return [];
    }
  }
  if (!Array.isArray(items)) return [];
  const out: TftDistEntry[] = [];
  for (const item of items) {
    const parts = str(item).split(",");
    if (parts.length < 2) continue;
    out.push({ key: parts[0], count: asInt(parts[1]) ?? 0 });
  }
  return out;
}

export async function tftOverview(options: TftWindowOptions = {}): Promise<TftOverviewResult> {
  const window = await tftResolveWindow(options);
  const params = cubeParams(window.version, window.date, window.date);
  const data = await cachedProxy(TFT_ALIAS.matchOverview, params, TFT_STAT_TTL, TFT_VERSION_ID, options.signal);
  let row: Record<string, unknown> = {};
  if (Array.isArray(data)) {
    const first = records(data)[0];
    row = first ?? {};
  } else if (isRecord(data)) {
    row = data;
  }
  const total = asInt(row.total_games) ?? 0;
  return {
    ...window,
    overview: {
      totalGames: total,
      top4Count: asInt(row.top4_cnt),
      top1Count: asInt(row.top1_cnt),
      top4Rate: asRate(row.top4_cnt, total),
      top1Rate: asRate(row.top1_cnt, total),
      avgRank: asFloat(row.avg_rank, 3),
      avgLevel: asFloat(row.avg_level, 3),
      rankDist: parseDist(row.rank_dist),
      levelDist: parseDist(row.level_dist),
    },
  };
}

export interface TftStatsOptions extends TftWindowOptions {}

export async function tftHeroStats(options: TftStatsOptions = {}): Promise<StatsRowMap["hero"][]> {
  const window = await tftResolveWindow(options);
  const params = { ...cubeParams(window.version, window.date, window.date), limit: "100" };
  const [data, index] = await Promise.all([
    cachedProxy(TFT_ALIAS.heroRank, params, TFT_STAT_TTL, TFT_VERSION_ID, options.signal),
    tftStaticIndex(options.signal),
  ]);
  const rows = records(data).map((row) => {
    const rawId = str(row.unit_id);
    const info = heroInfo(index, rawId);
    const sample = asInt(row.unit_s);
    const item: StatsRowMap["hero"] = {
      heroId: rawId,
      name: info?.name ?? rawId,
      sampleCount: sample,
      playRate: asPercent(row.unit_rate),
      avgPlacement: asFloat(row.avg_rank, 3),
      top4Rate: asRate(row.top4_cnt, sample),
      topRate: asRate(row.top1_cnt, sample),
    };
    if (info?.picture) item.picture = info.picture;
    if (info && info.price !== null) item.price = info.price;
    return item;
  });
  return normalizeStatsRows("hero", rows);
}

export async function tftEquipStats(options: TftStatsOptions = {}): Promise<StatsRowMap["equip"][]> {
  const window = await tftResolveWindow(options);
  const params = { ...cubeParams(window.version, window.date, window.date), limit: "100" };
  const [data, index] = await Promise.all([
    cachedProxy(TFT_ALIAS.equipRank, params, TFT_STAT_TTL, TFT_VERSION_ID, options.signal),
    tftStaticIndex(options.signal),
  ]);
  const rows = records(data).map((row) => {
    const rawId = str(row.item_id);
    const info = equipInfo(index, rawId);
    const sample = asInt(row.build_s);
    const item: StatsRowMap["equip"] = {
      equipId: rawId,
      name: info?.name ?? emblemName(index, rawId),
      sampleCount: sample,
      playRate: asPercent(row.build_rate),
      avgPlacement: asFloat(row.avg_rank, 3),
      top4Rate: asRate(row.top4_cnt, sample),
      topRate: asRate(row.top1_cnt, sample),
    };
    if (info?.picture) item.picture = info.picture;
    return item;
  });
  return normalizeStatsRows("equip", rows);
}

export async function tftTraitStats(options: TftStatsOptions = {}): Promise<StatsRowMap["trait"][]> {
  const window = await tftResolveWindow(options);
  const params = { ...cubeParams(window.version, window.date, window.date), limit: "100" };
  const [data, index] = await Promise.all([
    cachedProxy(TFT_ALIAS.traitRank, params, TFT_STAT_TTL, TFT_VERSION_ID, options.signal),
    tftStaticIndex(options.signal),
  ]);
  const rows = records(data).map((row) => {
    const rawId = str(row.trait_id);
    const core = traitCore(rawId);
    const info = traitInfo(index, core);
    const sample = asInt(row.trait_s);
    const item: StatsRowMap["trait"] = {
      traitTierId: rawId,
      traitId: core,
      name: info?.name ?? core,
      sampleCount: sample,
      playRate: asPercent(row.trait_rate),
      avgPlacement: asFloat(row.avg_rank, 3),
      top4Rate: asRate(row.top4_cnt, sample),
      topRate: asRate(row.top1_cnt, sample),
    };
    if (info?.picture) item.picture = info.picture;
    return item;
  });
  return normalizeStatsRows("trait", rows);
}

export async function tftAugmentStats(): Promise<never> {
  throw new TftError("tft_augment_rank 访问受限（result=101）：白名单未放开", 101);
}

export const TFT_AUGMENT_STORAGE_PREFIX = "golden-cc.tft.augment.v1.";
export const TFT_AUGMENT_RARITY_LABELS: Record<string, string> = {
  "1": "白银",
  "2": "黄金",
  "3": "棱彩",
};

const TFT_AUGMENT_TTL = 24 * 60 * 60 * 1000;

export interface TftAugmentTask {
  running: boolean;
  done: number;
  total: number;
  error: string;
  stamp: number;
}

export const tftAugmentTask = signal<TftAugmentTask>({
  running: false,
  done: 0,
  total: 0,
  error: "",
  stamp: 0,
});

export interface TftAugmentBoard {
  version: string;
  date: string;
  totalGames: number;
  updatedAt: number;
  rows: StatsRowMap["hex"][];
}

export function tftAugmentRarityLabel(value: unknown): string {
  const code = asInt(value);
  if (code === null) return "";
  return TFT_AUGMENT_RARITY_LABELS[String(code)] ?? "";
}

function augmentStorageKey(version: string, date: string): string {
  return `${TFT_AUGMENT_STORAGE_PREFIX}${version}-${date}`;
}

function augmentRowOf(raw: Record<string, unknown>): StatsRowMap["hex"] | null {
  const key = str(raw["augmentId"]) || str(raw["hexId"]);
  if (!key) return null;
  const row: StatsRowMap["hex"] = {
    hexId: key,
    augmentId: key,
    name: str(raw["name"]) || key,
    sampleCount: asInt(raw["sampleCount"]),
    playRate: asFloat(raw["playRate"], 2),
    avgPlacement: asFloat(raw["avgPlacement"], 3),
    top4Rate: asFloat(raw["top4Rate"], 2),
    topRate: asFloat(raw["topRate"], 2),
  };
  const icon = str(raw["icon"]);
  if (icon) row.icon = icon;
  const rarity = asInt(raw["rarity"]);
  if (rarity !== null) row.rarity = rarity;
  return row;
}

export function tftAugmentRows(raw: unknown): StatsRowMap["hex"][] {
  return records(raw)
    .map(augmentRowOf)
    .filter((row): row is StatsRowMap["hex"] => row !== null);
}

export async function tftAugmentCache(): Promise<StatsRowMap["hex"][]> {
  let keys: string[] = [];
  try {
    keys = await Storage.keys();
  } catch {
    return [];
  }
  let best: { at: number; rows: StatsRowMap["hex"][] } | null = null;
  for (const key of keys) {
    if (!key.startsWith(TFT_AUGMENT_STORAGE_PREFIX)) continue;
    let entry: Record<string, unknown>;
    try {
      const raw = await Storage.getItem(key);
      if (!raw) continue;
      entry = record(JSON.parse(raw) as unknown);
    } catch {
      continue;
    }
    const at = asNumber(entry["updatedAt"]) ?? 0;
    if (at <= 0 || Date.now() - at > TFT_AUGMENT_TTL) continue;
    const rows = tftAugmentRows(entry["rows"]);
    if (rows.length === 0) continue;
    if (!best || at > best.at) best = { at, rows };
  }
  return best ? best.rows : [];
}

export function tftAugmentFilterOption(key: string): string {
  return JSON.stringify([{ type: "augment", key }]);
}

async function augmentOverviewOf(
  window: TftWindow,
  filterOptions: string,
  signal?: AbortSignal,
): Promise<Record<string, unknown>> {
  const params = { ...cubeParams(window.version, window.date, window.date), filterOptions };
  const data = await cachedProxy(TFT_ALIAS.matchOverview, params, TFT_STAT_TTL, TFT_VERSION_ID, signal);
  if (Array.isArray(data)) return records(data)[0] ?? {};
  return isRecord(data) ? data : {};
}

function augmentBoardSort(rows: StatsRowMap["hex"][]): StatsRowMap["hex"][] {
  return [...rows].sort((left, right) => {
    const l = left.avgPlacement;
    const r = right.avgPlacement;
    if ((l === null || l === undefined) !== (r === null || r === undefined)) {
      return l === null || l === undefined ? 1 : -1;
    }
    if (l !== r) return (l ?? 0) - (r ?? 0);
    const ls = left.sampleCount ?? -1;
    const rs = right.sampleCount ?? -1;
    if (ls !== rs) return rs - ls;
    return String(left.hexId).localeCompare(String(right.hexId));
  });
}

let augmentInflight: Promise<TftAugmentBoard> | null = null;

export async function tftAugmentBoard(signal?: AbortSignal): Promise<TftAugmentBoard> {
  const running = augmentInflight;
  if (running) return running;
  const task = (async () => {
    try {
      const window = await tftResolveWindow({ signal });
      const season = await tftSeason(signal);
      const entries = Object.values(season.hexes).filter((entry) => str(entry.id) !== "");
      const total = entries.length;
      if (total === 0) throw new TftError("官方静态表里没有取到强化符文列表，无法统计强化符文排行");
      const stamp = tftAugmentTask().stamp;
      tftAugmentTask.set({ running: true, done: 0, total, error: "", stamp });
      const baselineRow = await augmentOverviewOf(window, "", signal);
      const baseline = asInt(baselineRow["total_games"]) ?? 0;
      if (baseline <= 0) {
        throw new TftError(`版本 ${window.version} 的 ${window.date} 没有对局统计，无法统计强化符文排行`);
      }
      const rows: StatsRowMap["hex"][] = [];
      let done = 0;
      for (const entry of entries) {
        const key = str(entry.id);
        const data = await augmentOverviewOf(window, tftAugmentFilterOption(key), signal);
        done += 1;
        const sample = asInt(data["total_games"]) ?? 0;
        if (sample > 0) {
          const row: StatsRowMap["hex"] = {
            hexId: key,
            augmentId: key,
            name: entry.name || key,
            sampleCount: sample,
            playRate: round((sample / baseline) * 100, 2),
            avgPlacement: asFloat(data["avg_rank"], 3),
            top4Rate: asRate(data["top4_cnt"], sample),
            topRate: asRate(data["top1_cnt"], sample),
          };
          const icon = entry.icon || entry.picture;
          if (icon) row.icon = icon;
          const rarity = asInt(entry["level"]);
          if (rarity !== null) row.rarity = rarity;
          rows.push(row);
        }
        tftAugmentTask.set({ running: true, done, total, error: "", stamp });
      }
      const board: TftAugmentBoard = {
        version: window.version,
        date: window.date,
        totalGames: baseline,
        updatedAt: Date.now(),
        rows: augmentBoardSort(rows),
      };
      try {
        await Storage.setItem(
          augmentStorageKey(window.version, window.date),
          JSON.stringify(board),
        );
      } catch {
        if (board.rows.length === 0) throw new TftError("强化符文排行写入本机失败，本机存储空间可能已满");
      }
      tftAugmentTask.set({ running: false, done, total, error: "", stamp: Date.now() });
      return board;
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      tftAugmentTask.update((state) => ({ ...state, running: false, error: message }));
      throw error;
    }
  })();
  augmentInflight = task;
  try {
    return await task;
  } finally {
    if (augmentInflight === task) augmentInflight = null;
  }
}

export function resetTftAugmentTask(): void {
  augmentInflight = null;
  tftAugmentTask.set({ running: false, done: 0, total: 0, error: "", stamp: 0 });
}

export interface TftGroupUnit {
  id: string;
  rank: number | null;
  avgRank: number | null;
  avgRankDelta: number | null;
  top4Rate: number | null;
  top1Rate: number | null;
  playRate: number | null;
  sampleCount: number | null;
  population: number | null;
  unpopular: boolean;
  heroes: HeroRef[];
  coreHeroes: HeroRef[];
  freeHeroes: HeroRef[];
  mainCarry: HeroRef | null;
  assist: HeroRef[];
  secondAssist: HeroRef | null;
  equips: EquipRef[];
  mainTraits: TraitRef[];
  minorTraits: TraitRef[];
  augments: { id: string; name: string; rank: number | null; icon?: string }[];
  starDist: { heroId: string; oneStar: number | null; twoStar: number | null; threeStar: number | null }[];
  designateEquips: {
    equipId: string;
    name: string;
    equipRank: number | null;
    sampleCount: number | null;
    topHeroId: string;
  }[];
  params: string;
}

export interface TftGroup {
  id: string;
  groupId: string;
  score: number | null;
  mainTraitIds: string[];
  mainCarry: HeroRef | null;
  units: TftGroupUnit[];
}

export interface TftGroupListResult {
  dtstatdate: string;
  period: string;
  totalGroups: number;
  groups: TftGroup[];
}

function groupUnitOf(index: StaticIndex, item: Record<string, unknown>): TftGroupUnit {
  const lineup = Array.isArray(item.lineup) ? item.lineup : [];
  const carry = str(item.main_c_chess);
  const assistIds = Array.isArray(item.assist_chess) ? item.assist_chess : [];
  const secondAssist = str(item.second_assist_chess);
  const equips: EquipRef[] = [
    ...(Array.isArray(item.main_c_chess_equip) ? item.main_c_chess_equip : []).map((equip) =>
      equipRefOf(equip, carry),
    ),
    ...(Array.isArray(item.assist_chess_equip) ? item.assist_chess_equip : []).map((equip) =>
      equipRefOf(equip, assistIds[0] ?? ""),
    ),
    ...(Array.isArray(item.second_assist_chess_equip)
      ? item.second_assist_chess_equip
      : []
    ).map((equip) => equipRefOf(equip, secondAssist)),
  ];
  return {
    id: str(item.unit_id),
    rank: asInt(item.lineup_rank),
    avgRank: asFloat(item.avg_rank, 3),
    avgRankDelta: asFloat(item.avg_rank_diff, 3),
    top4Rate: asPercent(item.top_4_rate),
    top1Rate: asPercent(item.top_1_rate),
    playRate: asPercent(item.use_rate),
    sampleCount: asInt(item.use_num),
    population: asInt(item.num),
    unpopular: str(item.unpopular_lineup) === "1",
    heroes: lineup.map((id) => heroRefOf(index, id)),
    coreHeroes: (Array.isArray(item.core_chess) ? item.core_chess : []).map((id) =>
      heroRefOf(index, id, { isCore: true }),
    ),
    freeHeroes: (Array.isArray(item.free_chess) ? item.free_chess : []).map((id) =>
      heroRefOf(index, id),
    ),
    mainCarry: carry ? heroRefOf(index, carry, { isCarry: true }) : null,
    assist: assistIds.map((id) => heroRefOf(index, id, { isSubCarry: true })),
    secondAssist: secondAssist ? heroRefOf(index, secondAssist, { isSubCarry: true }) : null,
    equips,
    mainTraits: records(item.main_trait_list).map((trait) => traitRefOf(index, trait)),
    minorTraits: records(item.sub_trait_list).map((trait) => traitRefOf(index, trait)),
    augments: (Array.isArray(item.rune_id_group) ? item.rune_id_group : []).map((rune) => {
      const id = str(rune);
      const meta = hexInfo(index, id);
      const row: { id: string; name: string; rank: number | null; icon?: string } = {
        id,
        name: meta?.name ?? id,
        rank: meta?.level ?? null,
      };
      if (meta?.picture) row.icon = meta.picture;
      return row;
    }),
    starDist: records(item.star_dist_data).map((row) => ({
      heroId: str(row.chess_id),
      oneStar: asPercent(row["1_star_percent"]),
      twoStar: asPercent(row["2_star_percent"]),
      threeStar: asPercent(row["3_star_percent"]),
    })),
    designateEquips: records(item.designate_equip_data).map((row) => ({
      equipId: str(row.equip_name),
      name: emblemName(index, str(row.equip_name)),
      equipRank: asFloat(row.equip_rank, 2),
      sampleCount: asInt(row.use_num),
      topHeroId: str(row.top_1_chess),
    })),
    params: tftParamsKey(
      buildDetailParams(lineup, item.main_trait_list, item.sub_trait_list, item.main_c_chess),
    ),
  };
}

export async function tftGroupList(signal?: AbortSignal): Promise<TftGroupListResult> {
  const params = {
    queue_id: TFT_QUEUE_ID,
    tier_part: TFT_TIER_PART_ALL,
    time_type: TFT_TIME_TYPE_GROUP,
  };
  const [data, index] = await Promise.all([
    cachedProxy(TFT_ALIAS.groupList, params, TFT_GROUP_TTL, TFT_VERSION_ID_GROUP, signal),
    tftStaticIndex(signal),
  ]);
  const payload = record(data);
  const groups: TftGroup[] = records(payload.main_traits_data).map((entry) => {
    const info = record(entry.info);
    const carry = str(info.main_c_chess_id);
    return {
      id: str(entry.id),
      groupId: str(entry.group_id),
      score: asFloat(entry.score, 4),
      mainTraitIds: (Array.isArray(entry.main_trait_list) ? entry.main_trait_list : []).map((id) =>
        str(id),
      ),
      mainCarry: carry ? heroRefOf(index, carry, { isCarry: true }) : null,
      units: records(info.list).map((unit) => groupUnitOf(index, unit)),
    };
  });
  return {
    dtstatdate: str(payload.dtstatdate),
    period: str(payload.period),
    totalGroups: groups.length,
    groups,
  };
}

export interface TftSeasonInfo {
  season: string;
  name: string;
  versions: string[];
  preVersion: boolean;
}

export interface TftRecipe {
  equipId: string;
  name: string;
  picture: string;
  components: string[];
}

export interface TftSeasonResult extends OfficialSeason {
  seasons: TftSeasonInfo[];
  recipes: TftRecipe[];
}

function seasonTraitEntries(
  rows: Record<string, unknown>[],
  heroesByTrait: Map<string, string[]>,
): Record<string, OfficialSeasonEntry> {
  const map: Record<string, OfficialSeasonEntry> = {};
  for (const row of rows) {
    const traitId = str(row.traitId) || str(row.characterid);
    const name = cleanText(row.name);
    if (!traitId || !name) continue;
    const picture = str(row.imagePath);
    const level = record(row.level);
    const colors = str(row.job_color_list) || str(row.race_color_list);
    const colorByThreshold = new Map<string, string>();
    for (const pair of colors.split(",")) {
      const [threshold, color] = pair.split(":");
      if (threshold && color) colorByThreshold.set(threshold.trim(), color.trim());
    }
    const thresholds = Object.keys(level);
    for (const threshold of thresholds) {
      const key = `${traitId}|${threshold}`;
      map[key] = {
        id: key,
        checkId: traitId,
        name,
        picture,
        icon: picture,
        level: threshold,
        num: threshold,
        color: colorByThreshold.get(threshold) ?? "",
        desc: cleanText(row.introduce),
        realDesc: cleanText(level[threshold]),
        traitId,
        characterid: str(row.characterid),
        kind: str(row.kind),
        levels: thresholds,
        heroIds: heroesByTrait.get(traitId) ?? [],
        url: picture,
      };
    }
  }
  return map;
}

export async function tftSeason(signal?: AbortSignal, force = false): Promise<TftSeasonResult> {
  if (force) {
    staticRows.clear();
    staticIndex = null;
  }
  const [chessRows, equipRows, hexRows, jobRows, raceRows, configRows] = await Promise.all([
    staticRowsOf("chess", signal),
    staticRowsOf("equips", signal),
    staticRowsOf("hexes", signal),
    staticRowsOf("jobs", signal),
    staticRowsOf("races", signal),
    staticRowsOf("versionConfig", signal),
  ]);
  const index: StaticIndex = {
    hero: buildHeroIndex(chessRows),
    equip: buildEquipIndex(equipRows),
    trait: buildTraitIndex(jobRows, raceRows),
    hex: buildHexIndex(hexRows),
  };
  const seasons: TftSeasonInfo[] = configRows.map((row) => ({
    season: str(row.idSeason),
    name: cleanText(row.stringName),
    versions: (Array.isArray(row.arrVersionLimit) ? row.arrVersionLimit : []).map((item) => str(item)),
    preVersion: row.booleanPreVersion === true,
  }));
  const current = seasons[0] ?? { season: "", name: "", versions: [], preVersion: false };
  const heroes: Record<string, OfficialSeasonEntry> = {};
  for (const row of chessRows) {
    const chessId = str(row.chessId);
    if (!chessId) continue;
    const file = str(row.name);
    const picture = file ? `${TFT_CHAMPION_IMAGE_BASE}${file}` : "";
    const info = heroInfo(index, chessId);
    heroes[chessId] = {
      id: chessId,
      name: cleanText(row.displayName),
      picture,
      icon: picture,
      price: asInt(row.price) ?? 0,
      class: str(row.jobIds),
      species: str(row.raceIds),
      skillName: cleanText(row.skillName),
      skillDesc: cleanText(row.skillIntroduce),
      skillIcon: str(row.skillImage),
      picture_little: picture,
      key: str(row.hero_EN_name),
      contentId: chessId,
      heroType: str(row.skillType),
      races: splitNames(row.races),
      jobs: splitNames(row.jobs),
      traits: info?.traits ?? [],
      title: cleanText(row.title),
    };
  }
  const equips: Record<string, OfficialSeasonEntry> = {};
  const recipes: TftRecipe[] = [];
  for (const row of equipRows) {
    const englishName = str(row.englishName);
    if (!englishName) continue;
    const typeId = asInt(row.type);
    const formula = str(row.formula)
      .split(",")
      .map((item) => item.trim())
      .filter(Boolean);
    const picture = str(row.imagePath);
    equips[englishName] = {
      id: englishName,
      name: cleanText(row.name),
      picture,
      icon: picture,
      type: TFT_EQUIP_TYPE_LABELS[str(typeId)] ?? "",
      equipTypeId: str(typeId ?? ""),
      equipId: str(row.equipId),
      desc: cleanText(row.effect),
      basicDesc: "",
      effect: cleanText(row.effect),
      keywords: cleanText(row.keywords),
      synthesis1: formula[0] ?? "",
      synthesis2: formula[1] ?? "",
      formula,
      key: englishName,
      isShow: str(row.isShow),
    };
    if (formula.length > 0) {
      recipes.push({
        equipId: englishName,
        name: cleanText(row.name),
        picture,
        components: formula,
      });
    }
  }
  const traitIdByCharacter = new Map<string, string>();
  for (const row of [...jobRows, ...raceRows]) {
    const characterId = str(row.characterid);
    const numeric = str(row.traitId);
    if (characterId && numeric) traitIdByCharacter.set(characterId, numeric);
  }
  const heroesByTrait = new Map<string, string[]>();
  for (const row of chessRows) {
    const chessId = str(row.chessId);
    if (!chessId) continue;
    for (const group of [row.raceIds, row.jobIds]) {
      for (const entry of str(group).split(",")) {
        const id = entry.trim();
        if (!id) continue;
        for (const key of [id, traitIdByCharacter.get(id) ?? ""]) {
          if (!key) continue;
          const list = heroesByTrait.get(key) ?? [];
          if (!list.includes(chessId)) list.push(chessId);
          heroesByTrait.set(key, list);
        }
      }
    }
  }
  const traits = seasonTraitEntries(
    [
      ...jobRows.map((row) => ({ ...row, kind: "job" })),
      ...raceRows.map((row) => ({ ...row, kind: "race" })),
    ],
    heroesByTrait,
  );
  const hexes: Record<string, OfficialSeasonEntry> = {};
  for (const row of hexRows) {
    const augment = str(row.augments);
    if (!augment) continue;
    const picture = str(row.imgUrl);
    hexes[augment] = {
      id: augment,
      name: cleanText(row.name),
      picture,
      icon: picture,
      level: asInt(row.type) ?? 0,
      desc: cleanText(row.description),
      hexId: str(row.hexId),
      key: augment,
      isShow: str(row.isShow),
    };
  }
  const seasonNames = seasons.map((item) => item.name).filter((name) => name && name.length >= 2);
  const oldSeasonNames = Array.from(
    new Set(seasonNames.filter((name) => name !== current.name && !name.startsWith(current.name))),
  );
  return {
    mode: "tft",
    season: current.season,
    channel: "tft",
    officialVersion: current.versions.join(","),
    seasonName: current.name || "云顶之弈",
    ...(oldSeasonNames.length > 0 ? { oldSeasonNames } : {}),
    heroes,
    equips,
    traits,
    hexes,
    seasons,
    recipes,
  };
}

const seasonEntryIndex = new WeakMap<
  OfficialSeason,
  Map<string, Map<string, OfficialSeasonEntry>>
>();

function entryKeys(kind: "hero" | "equip" | "trait" | "hex", entry: OfficialSeasonEntry): string[] {
  const keys: string[] = [str(entry.id), alphaKey(entry.id)];
  if (kind === "hero") {
    keys.push(str(entry["contentId"]), alphaKey(entry["key"]), cleanText(entry.name));
  } else if (kind === "equip") {
    keys.push(alphaKey(entry["key"]), str(entry["equipId"]), cleanText(entry.name));
  } else if (kind === "trait") {
    keys.push(alphaKey(entry["characterid"]), str(entry["traitId"]), cleanText(entry.name));
  } else {
    keys.push(alphaKey(entry["key"]), str(entry["hexId"]), cleanText(entry.name));
  }
  return keys.filter(Boolean);
}

export function tftSeasonEntry(
  season: OfficialSeason | null,
  kind: "hero" | "equip" | "trait" | "hex",
  id: string | number,
): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const map = kind === "hero" ? season.heroes : kind === "equip" ? season.equips : kind === "trait" ? season.traits : season.hexes;
  const raw = str(id).trim();
  if (!raw) return undefined;
  const direct = map[raw];
  if (direct) return direct;
  let byKind = seasonEntryIndex.get(season);
  if (!byKind) {
    byKind = new Map();
    seasonEntryIndex.set(season, byKind);
  }
  let lookup = byKind.get(kind);
  if (!lookup) {
    lookup = new Map();
    for (const entry of Object.values(map)) {
      for (const key of entryKeys(kind, entry)) {
        if (!lookup.has(key)) lookup.set(key, entry);
      }
    }
    byKind.set(kind, lookup);
  }
  return lookup.get(raw) ?? lookup.get(raw.toUpperCase()) ?? lookup.get(alphaKey(raw));
}

export function tftSeasonHeroPicture(season: OfficialSeason | null, id: string | number): string | undefined {
  const entry = tftSeasonEntry(season, "hero", id);
  return entry ? entry.picture || entry.icon : undefined;
}

export function tftSeasonEquipPicture(season: OfficialSeason | null, id: string | number): string | undefined {
  const entry = tftSeasonEntry(season, "equip", id);
  return entry ? entry.picture || entry.icon : undefined;
}

export function tftSeasonTraitPicture(season: OfficialSeason | null, id: string | number): string | undefined {
  const entry = tftSeasonEntry(season, "trait", id);
  return entry ? entry.picture || entry.icon : undefined;
}

export function tftSeasonHexPicture(season: OfficialSeason | null, id: string | number): string | undefined {
  const entry = tftSeasonEntry(season, "hex", id);
  return entry ? entry.icon || entry.picture : undefined;
}

export function tftSeasonEntryName(
  season: OfficialSeason | null,
  kind: "hero" | "equip" | "trait" | "hex",
  id: string | number,
  fallback = "",
): string {
  const entry = tftSeasonEntry(season, kind, id);
  return entry?.name || fallback || str(id);
}

export const TFT_LINEUP_URL = `${TFT_STATIC_BASE}/act/tftzlkauto/json/lineupJson/s19/6/lineup_detail_total.json`;
export const TFT_NEWS_SERVICE_ID = "245";
export const TFT_NEWS_SOURCE = "zm";
export const TFT_NEWS_TAG_IDS = "118531";
export const TFT_NEWS_PAGE_SIZE = 20;
const TFT_LINEUP_TTL = 30 * 60 * 1000;
const TFT_NEWS_TYPE_IDS = "1";
const TFT_NEWS_LIST_HEADERS: Record<string, string> = { Referer: "https://lol.qq.com/" };
const TFT_NEWS_DETAIL_HEADERS: Record<string, string> = {
  Referer: "https://lol.qq.com/",
  Origin: "https://lol.qq.com",
};

export interface TftExplorerChoice {
  key: string;
  name: string;
}

export interface TftExplorerChoices {
  hero: TftExplorerChoice[];
  equip: TftExplorerChoice[];
  trait: TftExplorerChoice[];
  augment: TftExplorerChoice[];
}

export interface TftFilterOption {
  type: "hero" | "equip" | "trait" | "augment";
  key: string;
}

function choiceList(
  entries: OfficialSeasonEntry[],
  keyOf: (entry: OfficialSeasonEntry) => string,
): TftExplorerChoice[] {
  const byKey = new Map<string, TftExplorerChoice>();
  for (const entry of entries) {
    const key = str(keyOf(entry)).trim();
    const name = cleanText(entry.name);
    if (!key || !name) continue;
    if (byKey.has(key)) continue;
    byKey.set(key, { key, name });
  }
  return [...byKey.values()].sort((left, right) => left.name.localeCompare(right.name, "zh"));
}

export function tftExplorerChoices(season: OfficialSeason | null): TftExplorerChoices {
  if (!season) return { hero: [], equip: [], trait: [], augment: [] };
  return {
    hero: choiceList(Object.values(season.heroes), (entry) => str(entry["key"])),
    equip: choiceList(Object.values(season.equips), (entry) => str(entry["key"])),
    trait: choiceList(Object.values(season.traits), (entry) => str(entry["characterid"])),
    augment: choiceList(Object.values(season.hexes), (entry) => str(entry["key"])),
  };
}

export function tftFilterOptions(selection: ExplorerSelection): TftFilterOption[] {
  const out: TftFilterOption[] = [];
  const push = (type: TftFilterOption["type"], targets: readonly { id: string }[] | undefined) => {
    for (const target of targets ?? []) {
      const key = str(target.id).trim();
      if (key) out.push({ type, key });
    }
  };
  push("hero", selection?.heroes);
  push("equip", selection?.equips);
  push("trait", selection?.traits);
  push("augment", selection?.hexes);
  return out;
}

function explorerOverviewOf(rows: Record<string, unknown>[]): ExplorerOverview | null {
  let sample = 0;
  let placement = 0;
  let placementWeight = 0;
  let top4 = 0;
  let top1 = 0;
  for (const row of rows) {
    const count = asInt(row.comp_s) ?? 0;
    if (count <= 0) continue;
    sample += count;
    top4 += asInt(row.top4_cnt) ?? 0;
    top1 += asInt(row.top1_cnt) ?? 0;
    const rank = asFloat(row.avg_rank);
    if (rank !== null) {
      placement += rank * count;
      placementWeight += count;
    }
  }
  if (sample <= 0) return null;
  return {
    battleCount: sample,
    avgPlacement: placementWeight > 0 ? round(placement / placementWeight, 3) : null,
    top4Rate: round((top4 / sample) * 100, 1),
    topRate: round((top1 / sample) * 100, 1),
  };
}

export async function tftExplorer(
  selection: ExplorerSelection,
  options: TftWindowOptions = {},
): Promise<ExplorerResult> {
  const window = await tftResolveWindow(options);
  const filters = tftFilterOptions(selection);
  const params: Record<string, string> = {
    ...cubeParams(window.version, window.date, window.date),
    filterOptions: filters.length > 0 ? JSON.stringify(filters) : "",
    minSampleSize: "10",
    limit: "100",
  };
  const [data, index] = await Promise.all([
    cachedProxy(TFT_ALIAS.lineupRank, params, TFT_STAT_TTL, TFT_VERSION_ID, options.signal),
    tftStaticIndex(options.signal),
  ]);
  const rows = records(data);
  return {
    setId: 0,
    gameVersion: window.version,
    overview: explorerOverviewOf(rows),
    comps: rows.map((row) => compSummaryOf(index, row)),
  };
}

function decodeBlock(value: unknown): string {
  const text = decodeUnicode(str(value))
    .replace(/<br\s*\/?>/gi, "\n")
    .replace(/<\/p>/gi, "\n")
    .replace(/<[^>]+>/g, " ");
  return text
    .split(/\r?\n/)
    .map((line) => line.replace(/[ \t\u3000]+/g, " ").trim())
    .filter((line) => line.length > 0)
    .join("\n");
}

export function lenientParse(raw: unknown): Record<string, unknown> {
  if (isRecord(raw)) return raw;
  const text = str(raw).trim();
  if (!text) return {};
  try {
    const parsed = JSON.parse(text) as unknown;
    return record(parsed);
  } catch {
    const escaped = text.replace(/[\u0000-\u001f]/g, (char) => JSON.stringify(char).slice(1, -1));
    try {
      return record(JSON.parse(escaped) as unknown);
    } catch {
      return {};
    }
  }
}

function lineupUnitList(value: unknown): OfficialLineupUnit[] {
  const units: OfficialLineupUnit[] = [];
  for (const item of records(value)) {
    const heroId = str(item.hero_id).trim();
    if (!heroId) continue;
    const unit: OfficialLineupUnit = {
      hero_id: heroId,
      chess_type: str(item.chess_type),
      equipment_id: str(item.equipment_id),
      location: str(item.location),
      is_carry_hero: item.is_carry_hero === true,
    };
    const star = asInt(item.numStar);
    if (star !== null) unit.numStar = star;
    units.push(unit);
  }
  return units;
}

export function tftLineupDetailOf(raw: Record<string, unknown>): OfficialLineupDetail {
  const hexbuff = record(raw.hexbuff);
  const replace = record(raw.carry_hero_equip_replace);
  const primary = lineupUnitList(raw.hero_location);
  const levelMap: Record<string, OfficialLineupUnit[]> = {};
  for (const [level, field] of [
    ["6", "hero_location_l6"],
    ["8", "hero_location_l8"],
    ["9", "hero_location_l9"],
  ] as [string, string][]) {
    const units = lineupUnitList(raw[field]);
    if (units.length > 0) levelMap[level] = units;
  }
  if (!levelMap["9"] && primary.length > 0) levelMap["9"] = primary;
  return {
    line_name: cleanText(raw.line_name),
    line_tag: cleanText(raw.line_tag),
    line_feature: cleanText(raw.line_feature),
    early_info: decodeBlock(raw.early_info),
    d_time: decodeBlock(raw.d_time),
    equipment_info: decodeBlock(raw.equipment_info),
    location_info: decodeBlock(raw.location_info),
    enemy_info: decodeBlock(raw.enemy_info),
    hex_info: decodeBlock(raw.hex_info),
    equipment_order: str(raw.equipment_order).trim(),
    hexbuff: { recomm: str(hexbuff.recomm).trim(), replace: str(hexbuff.replace).trim() },
    hero_location: primary,
    y21_early_heros: lineupUnitList(raw.y21_early_heros),
    y21_metaphase_heros: lineupUnitList(raw.y21_metaphase_heros),
    levelMap,
    carry_hero_equip_replace: {
      main: str(replace.main).trim(),
      backup: str(replace.backup).trim(),
    },
    contact: records(raw.contact).map((item) => ({
      id: str(item.id),
      name: cleanText(item.name),
      type: str(item.type),
      num: asInt(item.num),
    })),
    hero_replace: records(raw.hero_replace).map((item) => ({
      hero_id: str(item.hero_id),
      replace_heros: str(item.replace_heros),
    })),
    needLevel: asInt(raw.needLevel),
    early_round: cleanText(raw.early_round),
    metaphase_round: cleanText(raw.metaphase_round),
  };
}

const lineupCache = new Map<string, TimedEntry<LineupResult>>();
const lineupInflight = new Map<string, Promise<LineupResult>>();

function tftLineupItems(payload: unknown): OfficialLineup[] {
  const items: OfficialLineup[] = [];
  for (const raw of records(record(payload).lineup_list)) {
    const id = str(raw.id).trim();
    if (!id) continue;
    const detail = tftLineupDetailOf(lenientParse(raw.detail));
    const author = record(raw.lineupauthor_data);
    const like = raw.like === undefined || raw.like === null ? null : str(raw.like);
    const lineup: OfficialLineup = {
      id,
      name: detail.line_name || `阵容 ${id}`,
      author: cleanText(author.name) || undefined,
      rel_time: str(raw.rel_time) || undefined,
      like,
      mode_type: str(raw.mode_type) || undefined,
      channel: str(raw.channel) || undefined,
      quality: cleanText(raw.quality) || undefined,
      shareCode: str(detail.shareCode),
      detail,
    };
    items.push(lineup);
  }
  return items;
}

async function loadTftLineups(signal?: AbortSignal): Promise<LineupResult> {
  const hit = lineupCache.get("total");
  if (hit && Date.now() - hit.at < TFT_LINEUP_TTL) return hit.value;
  const running = lineupInflight.get("total");
  if (running) return running;
  const task = (async () => {
    const payload = await fetchJson<unknown>(TFT_LINEUP_URL, { signal });
    const value: LineupResult = { url: "", items: tftLineupItems(payload) };
    lineupCache.set("total", { at: Date.now(), value });
    return value;
  })();
  return trackInflight(lineupInflight, "total", task);
}

export async function tftOfficialLineups(signal?: AbortSignal): Promise<LineupResult> {
  return loadTftLineups(signal);
}

export async function tftOfficialLineup(
  lineupId: string,
  signal?: AbortSignal,
): Promise<OfficialLineup | null> {
  const id = str(lineupId).trim();
  if (!id) return null;
  const result = await loadTftLineups(signal);
  return result.items.find((item) => item.id === id) ?? null;
}

export function tftNewsSign(timestamp: number): string {
  return createHash("md5")
    .update(`${TFT_NEWS_SOURCE}${TFT_NEWS_SOURCE}${TFT_NEWS_SERVICE_ID}${Math.trunc(timestamp)}`)
    .digest("hex");
}

export async function tftNewsList(
  start = 0,
  limit = TFT_NEWS_PAGE_SIZE,
  signal?: AbortSignal,
): Promise<OfficialNewsResult> {
  const offset = Math.max(0, Math.trunc(Number(start) || 0));
  const size = Math.max(1, Math.trunc(Number(limit) || TFT_NEWS_PAGE_SIZE));
  const url =
    `${NEWS_LIST_URL}?serviceId=${TFT_NEWS_SERVICE_ID}&source=${TFT_NEWS_SOURCE}` +
    `&tagids=${TFT_NEWS_TAG_IDS}&typeids=${TFT_NEWS_TYPE_IDS}&logic=and&start=${offset}&limit=${size}`;
  const payload = await fetchJson<{ data?: unknown }>(url, {
    signal,
    headers: TFT_NEWS_LIST_HEADERS,
  });
  const body = record(record(payload).data);
  const items = records(body.items)
    .map((raw) => ({
      id: str(raw.iDocID).trim(),
      title: cleanText(raw.sTitle),
      author: cleanText(raw.sAuthor) || undefined,
      created: str(raw.sCreated) || undefined,
      publishTime: str(raw.sIdxTime) || undefined,
    }))
    .filter((item) => item.id !== "");
  const total = asInt(body.total);
  return { total: total ?? undefined, start: offset, limit: size, items };
}

export async function tftNewsDetail(
  docId: string,
  signal?: AbortSignal,
): Promise<OfficialNewsDetail> {
  const id = str(docId).trim();
  if (!id) throw new TftError("缺少公告 id", 100);
  const ts = Math.floor(Date.now() / 1000);
  const url =
    `${NEWS_DETAIL_URL}?sign=${tftNewsSign(ts)}&ibiz=${TFT_NEWS_SERVICE_ID}` +
    `&source=${TFT_NEWS_SOURCE}&subBiz=0&t=${ts}&id=${encodeURIComponent(id)}&detailFlag=1`;
  const payload = await fetchJson<{ data?: unknown }>(url, {
    signal,
    headers: TFT_NEWS_DETAIL_HEADERS,
  });
  const raw = payload?.data;
  const entry = records(Array.isArray(raw) ? raw : [raw])[0];
  if (!entry) throw new TftError("公告不存在或已下线");
  const html = str(entry.sContent);
  return {
    id,
    title: cleanText(entry.sTitle),
    author: cleanText(entry.sAuthor) || undefined,
    created: str(entry.sCreated) || undefined,
    publishTime: str(entry.sIdxTime) || undefined,
    html,
    text: html ? htmlToText(html) : decodeBlock(entry.sDesc),
  };
}

export function resetTftCaches(): void {
  proxyCache.clear();
  proxyInflight.clear();
  trendCache.clear();
  trendInflight.clear();
  staticRows.clear();
  staticInflight.clear();
  staticIndexInflight.clear();
  staticIndex = null;
  lineupCache.clear();
  lineupInflight.clear();
  resetTftAugmentTask();
}
