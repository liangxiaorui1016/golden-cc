/** 腾讯金铲铲官方公开源：当前赛季资料（英雄/装备/羁绊/海克斯图标）、官方阵容库与官方公告。 */

import { createHash } from "crypto";
import { Storage } from "nsh";
import type {
  OfficialLineup,
  OfficialLineupDetail,
  OfficialNewsDetail,
  OfficialNewsItem,
  OfficialNewsResult,
  OfficialSeason,
  OfficialSeasonEntry,
} from "./types";
import { fetchJson, fetchText } from "./http";

export const BASIC_CONFIG_URL = "https://jcc.qq.com/data-js/basicConfig.js";
export const VERSION_CONFIG_URL = "https://game.gtimg.cn/images/lol/act/jkzlk/js/config/versiondataconfig.js";
export const GTIMG_JS_BASE = "https://game.gtimg.cn/images/lol/act/jkzlk/js";
export const NEWS_LIST_URL = "https://apps.game.qq.com/cmc/cross";
export const NEWS_DETAIL_URL = "https://apps.game.qq.com/cmc/complexDetail";
export const OFFICIAL_SEASON_STORAGE_KEY = "golden-cc.official-season.v1";
export const BASIC_CONFIG_STORAGE_KEY = "golden-cc.basic-config.v1";
export const SEASON_STORAGE_TTL_MS = 8 * 60 * 60 * 1000;
export const BASIC_STORAGE_TTL_MS = 8 * 60 * 60 * 1000;
const CLOCK_SKEW_TOLERANCE_MS = 5 * 60 * 1000;

interface VersionEntry {
  mode?: string | number;
  version?: string;
  season?: string;
  name?: string;
  version_start_time?: string;
  is_newest_version?: string | number;
  herourl?: string;
  equipurl?: string;
  traiturl?: string;
  hexurl?: string;
}

export interface BasicConfig {
  mode: string;
  season: string;
  channel: string;
  lineupUrls: Record<string, string>;
}

function parseVar(text: string, name: string): string {
  const match = new RegExp(`var\\s+${name}\\s*=\\s*['"]([^'"]+)`).exec(text);
  return match ? match[1].trim() : "";
}

export function parseBasicConfig(text: string): BasicConfig {
  const lineupUrls: Record<string, string> = {};
  const re = /['"]([^'"]+)['"]\s*:\s*`([^`]*lineupJson[^`]*)`/g;
  let match: RegExpExecArray | null;
  while ((match = re.exec(text)) !== null) {
    lineupUrls[match[1]] = match[2];
  }
  return {
    mode: parseVar(text, "mode"),
    season: parseVar(text, "season"),
    channel: parseVar(text, "channel"),
    lineupUrls,
  };
}

function versionScore(version: string): number[] {
  return (version.match(/\d+/g) ?? []).map((part) => Number.parseInt(part, 10));
}

function isNewer(a: string, b: string): boolean {
  const left = versionScore(a);
  const right = versionScore(b);
  const length = Math.max(left.length, right.length);
  for (let i = 0; i < length; i++) {
    const l = left[i] ?? 0;
    const r = right[i] ?? 0;
    if (l !== r) return l > r;
  }
  return false;
}

let basicCache: BasicConfig | null = null;
let basicInflight: Promise<BasicConfig> | null = null;

function parseBasicSnapshot(raw: string | null, now: number): BasicConfig | null {
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw) as { v?: unknown; savedAt?: unknown; config?: unknown } | null;
    if (!parsed || parsed.v !== 1 || typeof parsed.savedAt !== "number" || !Number.isFinite(parsed.savedAt)) {
      return null;
    }
    if (now - parsed.savedAt > BASIC_STORAGE_TTL_MS || parsed.savedAt - now > CLOCK_SKEW_TOLERANCE_MS) {
      return null;
    }
    const config = parsed.config as BasicConfig | undefined;
    if (
      !config ||
      typeof config !== "object" ||
      typeof config.mode !== "string" ||
      !config.mode ||
      typeof config.season !== "string" ||
      !config.lineupUrls ||
      typeof config.lineupUrls !== "object"
    ) {
      return null;
    }
    return {
      mode: config.mode,
      season: config.season,
      channel: typeof config.channel === "string" ? config.channel : "",
      lineupUrls: { ...config.lineupUrls },
    };
  } catch {
    return null;
  }
}

export async function loadBasicConfig(signal?: AbortSignal, force = false): Promise<BasicConfig> {
  if (basicCache && !force) return basicCache;
  if (!basicInflight) {
    basicInflight = (async () => {
      if (!force) {
        try {
          const stored = parseBasicSnapshot(await Storage.getItem(BASIC_CONFIG_STORAGE_KEY), Date.now());
          if (stored) {
            basicCache = stored;
            return stored;
          }
        } catch {
          // Storage 读取失败时继续走网络。
        }
      }
      const text = await fetchText(BASIC_CONFIG_URL, { signal });
      const config = parseBasicConfig(text);
      if (!config.mode) throw new Error("基础配置里没有 mode");
      basicCache = config;
      try {
        await Storage.setItem(
          BASIC_CONFIG_STORAGE_KEY,
          JSON.stringify({ v: 1, savedAt: Date.now(), config }),
        );
      } catch {
        // 写入失败不影响当前内存缓存。
      }
      return config;
    })();
    void basicInflight.then(
      () => {
        basicInflight = null;
      },
      () => {
        basicInflight = null;
      },
    );
  }
  return basicInflight;
}

async function loadVersionConfig(signal?: AbortSignal): Promise<VersionEntry[]> {
  const payload = await fetchJson<VersionEntry[]>(VERSION_CONFIG_URL, { signal });
  return Array.isArray(payload) ? payload : [];
}

interface VersionState {
  entry: VersionEntry;
  all: VersionEntry[];
}

async function latestVersionState(config: BasicConfig, signal?: AbortSignal): Promise<VersionState> {
  const all = await loadVersionConfig(signal);
  const entries = all.filter((entry) => String(entry.mode ?? "") === config.mode);
  if (entries.length === 0) throw new Error(`版本配置里没有 mode=${config.mode} 的条目`);
  let newest = entries.find((entry) => String(entry.is_newest_version ?? "") === "1");
  if (!newest) {
    newest = entries[0];
    for (const entry of entries) {
      if (isNewer(String(entry.version ?? ""), String(newest.version ?? ""))) newest = entry;
    }
  }
  return { entry: newest, all };
}

async function seasonRows(
  relative: string | undefined,
  signal?: AbortSignal,
): Promise<Record<string, unknown>[]> {
  if (!relative) return [];
  const payload = await fetchJson<{ data?: unknown }>(GTIMG_JS_BASE + relative, { signal });
  const raw = payload?.data;
  if (!raw) return [];
  const rows = Array.isArray(raw) ? raw : Object.values(raw as Record<string, unknown>);
  return rows.filter((row): row is Record<string, unknown> => !!row && typeof row === "object");
}

function toEntryMap(rows: Record<string, unknown>[]): Record<string, OfficialSeasonEntry> {
  const result: Record<string, OfficialSeasonEntry> = {};
  for (const row of rows) {
    const id = row["id"];
    if (id === undefined || id === null) continue;
    const name = typeof row["name"] === "string" ? row["name"] : "";
    const picture = typeof row["picture"] === "string" ? row["picture"] : "";
    const icon = typeof row["icon"] === "string" ? row["icon"] : picture;
    result[String(id)] = { ...(row as Record<string, unknown>), id: String(id), name, picture, icon };
  }
  return result;
}

let seasonCache: OfficialSeason | null = null;
let seasonCacheFull = false;
let seasonInflight: Promise<OfficialSeason> | null = null;
let seasonHydrateInflight: Promise<OfficialSeason | null> | null = null;
let seasonNetworkSeq = 0;
let appliedSeasonNetworkSeq = 0;

const SLIM_FIELDS = {
  heroes: ["price", "class", "species", "skillName", "skillDesc"],
  equips: ["price", "type", "basicDesc", "desc", "synthesis1", "synthesis2"],
  traits: ["level", "num", "numList", "checkId", "color", "prefix", "desc", "realDesc", "desc2"],
  hexes: ["level", "desc"],
} as const;

function toSlimMap(
  map: Record<string, OfficialSeasonEntry>,
  fields: readonly string[],
): Record<string, OfficialSeasonEntry> {
  const out: Record<string, OfficialSeasonEntry> = {};
  for (const [key, entry] of Object.entries(map)) {
    if (!entry || typeof entry !== "object") continue;
    const item: OfficialSeasonEntry = { id: String(entry.id ?? key), name: entry.name || "" };
    if (entry.picture) item.picture = entry.picture;
    if (entry.icon && entry.icon !== entry.picture) item.icon = entry.icon;
    for (const field of fields) {
      const value = entry[field];
      if (value !== undefined && value !== null && value !== "") item[field] = value;
    }
    out[key] = item;
  }
  return out;
}

/** 精简快照只保留 UI 与资料详情实际读取的字段，避免持久化 1MB+ 的原始行。 */
export function serializeOfficialSeasonSnapshot(season: OfficialSeason, savedAt = Date.now()): string {
  const slim: OfficialSeason = {
    mode: season.mode,
    season: season.season,
    channel: season.channel,
    officialVersion: season.officialVersion,
    seasonName: season.seasonName,
    ...(season.seasonStartAt ? { seasonStartAt: season.seasonStartAt } : {}),
    ...(season.oldSeasonNames ? { oldSeasonNames: season.oldSeasonNames } : {}),
    heroes: toSlimMap(season.heroes, SLIM_FIELDS.heroes),
    equips: toSlimMap(season.equips, SLIM_FIELDS.equips),
    traits: toSlimMap(season.traits, SLIM_FIELDS.traits),
    hexes: toSlimMap(season.hexes, SLIM_FIELDS.hexes),
  };
  return JSON.stringify({ v: 1, savedAt, season: slim });
}

function normalizeEntryMap(value: unknown): Record<string, OfficialSeasonEntry> | null {
  if (!value || typeof value !== "object" || Array.isArray(value)) return null;
  const out: Record<string, OfficialSeasonEntry> = {};
  for (const [key, raw] of Object.entries(value as Record<string, unknown>)) {
    if (!raw || typeof raw !== "object") continue;
    const row = raw as OfficialSeasonEntry;
    const picture = typeof row.picture === "string" ? row.picture : "";
    out[key] = {
      ...row,
      id: String(row.id ?? key),
      name: typeof row.name === "string" ? row.name : "",
      picture,
      icon: typeof row.icon === "string" && row.icon ? row.icon : picture,
    };
  }
  return out;
}

/** 解析并校验本地赛季快照；坏 JSON、缺字段或过期一律返回 null。 */
export function parseOfficialSeasonSnapshot(
  raw: string | null,
  now = Date.now(),
  ttlMs = SEASON_STORAGE_TTL_MS,
): OfficialSeason | null {
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw) as { v?: unknown; savedAt?: unknown; season?: unknown } | null;
    if (!parsed || parsed.v !== 1 || typeof parsed.savedAt !== "number" || !Number.isFinite(parsed.savedAt)) {
      return null;
    }
    if (now - parsed.savedAt > ttlMs || parsed.savedAt - now > CLOCK_SKEW_TOLERANCE_MS) return null;
    const s = parsed.season as OfficialSeason | undefined;
    if (!s || typeof s !== "object") return null;
    if (
      typeof s.mode !== "string" ||
      typeof s.season !== "string" ||
      typeof s.channel !== "string" ||
      typeof s.officialVersion !== "string" ||
      typeof s.seasonName !== "string"
    ) {
      return null;
    }
    const heroes = normalizeEntryMap(s.heroes);
    const equips = normalizeEntryMap(s.equips);
    const traits = normalizeEntryMap(s.traits);
    const hexes = normalizeEntryMap(s.hexes);
    if (!heroes || !equips || !traits || !hexes || Object.keys(heroes).length === 0) return null;
    return {
      mode: s.mode,
      season: s.season,
      channel: s.channel,
      officialVersion: s.officialVersion,
      seasonName: s.seasonName,
      ...(s.seasonStartAt ? { seasonStartAt: s.seasonStartAt } : {}),
      ...(Array.isArray(s.oldSeasonNames) ? { oldSeasonNames: s.oldSeasonNames } : {}),
      heroes,
      equips,
      traits,
      hexes,
    };
  } catch {
    return null;
  }
}

async function persistSeasonSnapshot(season: OfficialSeason): Promise<void> {
  try {
    await Storage.setItem(OFFICIAL_SEASON_STORAGE_KEY, serializeOfficialSeasonSnapshot(season));
  } catch {
    // Storage 不可用或超配额时保留内存缓存即可。
  }
}

function startSeasonNetwork(signal?: AbortSignal): Promise<OfficialSeason> {
  if (!seasonInflight) {
    const seq = ++seasonNetworkSeq;
    const task = (async () => {
      const config = await loadBasicConfig(signal);
      const state = await latestVersionState(config, signal);
      const entry = state.entry;
      const [heroRows, equipRows, traitRows, hexRows] = await Promise.all([
        seasonRows(entry.herourl, signal),
        seasonRows(entry.equipurl, signal),
        seasonRows(entry.traiturl, signal),
        seasonRows(entry.hexurl, signal),
      ]);
      const heroes = toEntryMap(heroRows);
      const equips = toEntryMap(equipRows);
      const traits = toEntryMap(traitRows);
      const hexes = toEntryMap(hexRows);
      const currentSeason = String(entry.season ?? "");
      const startDates = state.all
        .filter(
          (item) =>
            String(item.mode ?? "") === config.mode &&
            String(item.season ?? "") === currentSeason,
        )
        .map((item) => String(item.version_start_time ?? "").slice(0, 10))
        .filter((date) => /^\d{4}-\d{2}-\d{2}$/.test(date))
        .sort();
      const currentNames = new Set<string>();
      for (const map of [heroes, equips, traits, hexes]) {
        for (const row of Object.values(map)) {
          if (row.name) currentNames.add(row.name);
        }
      }
      const oldSeasonNames = Array.from(
        new Set(
          state.all
            .filter((item) => String(item.season ?? "") !== currentSeason)
            .map((item) => String(item.name ?? "").trim())
            .filter(
              (name) =>
                name.length >= 2 && name !== String(entry.name ?? "") && !currentNames.has(name),
            ),
        ),
      );
      const season: OfficialSeason = {
        mode: config.mode,
        season: config.season,
        channel: config.channel,
        officialVersion: String(entry.version ?? ""),
        seasonName: String(entry.name ?? "当前赛季"),
        ...(startDates.length > 0 ? { seasonStartAt: startDates[0] } : {}),
        ...(oldSeasonNames.length > 0 ? { oldSeasonNames } : {}),
        heroes,
        equips,
        traits,
        hexes,
      };
      if (seq >= appliedSeasonNetworkSeq) {
        appliedSeasonNetworkSeq = seq;
        seasonCache = season;
        seasonCacheFull = true;
        void persistSeasonSnapshot(season);
      }
      return seasonCache ?? season;
    })();
    seasonInflight = task;
    void task.then(
      () => {
        if (seasonInflight === task) seasonInflight = null;
      },
      () => {
        if (seasonInflight === task) seasonInflight = null;
      },
    );
  }
  return seasonInflight;
}

/** 从 Storage 恢复有效赛季快照到内存；只在内存无缓存时写入，绝不覆盖已加载数据。 */
export function hydrateOfficialSeason(): Promise<OfficialSeason | null> {
  if (seasonCache) return Promise.resolve(seasonCache);
  if (!seasonHydrateInflight) {
    const task = (async () => {
      try {
        const raw = await Storage.getItem(OFFICIAL_SEASON_STORAGE_KEY);
        const stored = parseOfficialSeasonSnapshot(raw, Date.now());
        if (!seasonCache && stored) {
          seasonCache = stored;
          seasonCacheFull = false;
        }
      } catch {
        // Storage 读取失败按无快照处理。
      }
      return seasonCache;
    })();
    seasonHydrateInflight = task;
    void task.then(
      () => {
        if (seasonHydrateInflight === task) seasonHydrateInflight = null;
      },
      () => {
        if (seasonHydrateInflight === task) seasonHydrateInflight = null;
      },
    );
  }
  return seasonHydrateInflight;
}

/** 当前赛季官方图标/名称：本地快照立即可用并后台刷新，冷缓存走 basicConfig → versiondataconfig → 四个 js。 */
export async function loadOfficialSeason(signal?: AbortSignal, force = false): Promise<OfficialSeason> {
  if (force) return startSeasonNetwork(signal);
  if (!seasonCache) await hydrateOfficialSeason();
  if (seasonCache) {
    // 精简快照已支撑首屏字段；后台拉一次完整数据更新 seasonCache 与本地快照供后续页面使用。
    if (!seasonCacheFull) void startSeasonNetwork().catch(() => {});
    return seasonCache;
  }
  return startSeasonNetwork(signal);
}

export interface LineupResult {
  time?: string;
  url: string;
  items: OfficialLineup[];
}

let lineupCache: LineupResult | null = null;
let lineupInflight: Promise<LineupResult> | null = null;

function parseDetail(raw: unknown): OfficialLineupDetail {
  if (raw && typeof raw === "object") return raw as OfficialLineupDetail;
  if (typeof raw !== "string" || !raw.trim()) return {};
  try {
    const parsed = JSON.parse(raw) as unknown;
    return parsed && typeof parsed === "object" ? (parsed as OfficialLineupDetail) : {};
  } catch {
    return {};
  }
}

/** 腾讯官方阵容库（当前 49 套），明细就在同一份 JSON 里。 */
export async function loadOfficialLineups(signal?: AbortSignal): Promise<LineupResult> {
  if (lineupCache) return lineupCache;
  if (!lineupInflight) {
    lineupInflight = (async () => {
      const config = await loadBasicConfig(signal);
      const key = `Mode${config.mode}_${config.season}`;
      const template = config.lineupUrls[key];
      if (!template) throw new Error(`basicConfig 里找不到 ${key} 的阵容地址`);
      const url = template.replace("${channel}", String(config.channel || ""));
      const payload = await fetchJson<{ lineup_list?: Record<string, unknown>[]; time?: string }>(url, { signal });
      const items: OfficialLineup[] = (payload?.lineup_list ?? []).map((raw) => {
        const detail = parseDetail(raw["detail"]);
        const id = String(raw["id"] ?? "");
        return {
          id,
          name: detail.line_name || (typeof raw["name"] === "string" ? raw["name"] : "") || `阵容 ${id}`,
          author: raw["author"] === undefined ? undefined : String(raw["author"]),
          rel_time: raw["rel_time"] === undefined ? undefined : String(raw["rel_time"]),
          like: (raw["like"] as string | number | null | undefined) ?? null,
          mode_type: raw["mode_type"] === undefined ? undefined : String(raw["mode_type"]),
          channel: raw["channel"] === undefined ? undefined : String(raw["channel"]),
          shareCode: detail.shareCode || "",
          detail,
        };
      });
      const result: LineupResult = { time: payload?.time, url, items };
      lineupCache = result;
      return result;
    })();
    lineupInflight.catch(() => {
      lineupInflight = null;
    });
  }
  return lineupInflight;
}

/** dataj heroId（如 7553）→ 官方 hero id（如 17553）。 */
export function officialHeroId(heroId: string | number): string {
  return `1${String(heroId)}`;
}

export function heroPicture(season: OfficialSeason | null, heroId: string | number, officialAlready = false): string | undefined {
  if (!season) return undefined;
  const entry = season.heroes[officialAlready ? String(heroId) : officialHeroId(heroId)];
  return entry?.picture || entry?.icon || undefined;
}

export function equipPicture(season: OfficialSeason | null, equipId: string | number): string | undefined {
  if (!season) return undefined;
  const entry = season.equips[String(equipId)];
  return entry?.picture || entry?.icon || undefined;
}

export function traitPicture(season: OfficialSeason | null, traitId: string | number): string | undefined {
  if (!season) return undefined;
  const entry = season.traits[String(traitId)];
  return entry?.picture || entry?.icon || undefined;
}

export function hexPicture(season: OfficialSeason | null, hexId: string | number): string | undefined {
  if (!season) return undefined;
  const entry = season.hexes[String(hexId)];
  return entry?.icon || entry?.picture || undefined;
}

export function seasonEntry(season: OfficialSeason | null, kind: "hero" | "equip" | "trait" | "hex", id: string | number): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const map = kind === "hero" ? season.heroes : kind === "equip" ? season.equips : kind === "trait" ? season.traits : season.hexes;
  return map[String(id)];
}

// ---------------------------------------------------------------------------
// 腾讯官方公告（列表 + 正文）
// ---------------------------------------------------------------------------

function textOf(value: unknown): string {
  if (value === undefined || value === null) return "";
  return typeof value === "string" ? value : String(value);
}

/** 公告正文签名：md5("JK_gw" + "JK_gw" + "283" + unix_ts)。 */
export function newsSign(timestamp: number): string {
  return createHash("md5").update(`JK_gwJK_gw283${Math.trunc(timestamp)}`).digest("hex");
}

/** 把公告 HTML 转成阅读文本：保留段落换行、列表前缀，去掉脚本/样式与标签。 */
export function htmlToText(raw: string): string {
  if (!raw) return "";
  let text = raw
    .replace(/<(script|style)[^>]*>[\s\S]*?<\/\1>/gi, "")
    .replace(/<br\s*\/?>/gi, "\n")
    .replace(/<\/(p|div|li|h[1-6]|tr|section|blockquote)>/gi, "\n")
    .replace(/<(li|tr)[^>]*>/gi, "\n")
    .replace(/<[^>]+>/g, "")
    .replace(/&nbsp;/gi, " ")
    .replace(/&lt;/gi, "<")
    .replace(/&gt;/gi, ">")
    .replace(/&quot;/gi, "\"")
    .replace(/&#39;|&apos;/gi, "'")
    .replace(/&ldquo;/gi, "“")
    .replace(/&rdquo;/gi, "”")
    .replace(/&lsquo;/gi, "‘")
    .replace(/&rsquo;/gi, "’")
    .replace(/&hellip;/gi, "…")
    .replace(/&mdash;/gi, "—")
    .replace(/&ndash;/gi, "–")
    .replace(/&middot;/gi, "·")
    .replace(/&bull;/gi, "•")
    .replace(/&rArr;/g, "⇒")
    .replace(/&rarr;/g, "→")
    .replace(/&lArr;/g, "⇐")
    .replace(/&hArr;/g, "⇔")
    .replace(/&times;/gi, "×")
    .replace(/&divide;/gi, "÷")
    .replace(/&plusmn;/gi, "±")
    .replace(/&deg;/gi, "°")
    .replace(/&le;/gi, "≤")
    .replace(/&ge;/gi, "≥")
    .replace(/&ne;/gi, "≠")
    .replace(/&copy;/gi, "©")
    .replace(/&reg;/gi, "®")
    .replace(/&trade;/gi, "™")
    .replace(/&amp;/gi, "&")
    .replace(/&#(\d+);/g, (_match, code: string) => String.fromCharCode(Number(code)))
    .replace(/&#x([0-9a-f]+);/gi, (_match, code: string) => String.fromCharCode(parseInt(code, 16)));
  const lines = text.split(/\r?\n/).map((line) => line.replace(/[ \t\u3000]+/g, " ").trim());
  text = lines.join("\n").replace(/\n{3,}/g, "\n\n").trim();
  return text;
}

/** 官方公告列表（`start` 偏移，`limit` 条数）。 */
export async function fetchOfficialNews(start = 0, limit = 10, signal?: AbortSignal): Promise<OfficialNewsResult> {
  const url = `${NEWS_LIST_URL}?serviceId=283&source=JK_gw&tagids=116054&typeids=1,2&logic=and&start=${start}&limit=${limit}`;
  const payload = await fetchJson<{ data?: { total?: number; items?: Record<string, unknown>[] } }>(url, {
    signal,
    headers: { Referer: "https://jcc.qq.com/" },
  });
  const items: OfficialNewsItem[] = (payload?.data?.items ?? []).map((raw) => ({
    id: textOf(raw["iDocID"]),
    title: textOf(raw["sTitle"]),
    author: textOf(raw["sAuthor"]) || undefined,
    created: textOf(raw["sCreated"]) || undefined,
    publishTime: textOf(raw["sIdxTime"]) || undefined,
  }));
  const total = payload?.data?.total;
  return { total: typeof total === "number" ? total : undefined, start, limit, items };
}

/** 官方公告正文（返回纯文本与原始 HTML）。 */
export async function fetchOfficialNewsDetail(docId: string, signal?: AbortSignal): Promise<OfficialNewsDetail> {
  const ts = Math.floor(Date.now() / 1000);
  const sign = newsSign(ts);
  const url = `${NEWS_DETAIL_URL}?sign=${sign}&ibiz=283&source=JK_gw&subBiz=0&t=${ts}&id=${encodeURIComponent(docId)}&detailFlag=1`;
  const payload = await fetchJson<{ data?: unknown }>(url, {
    signal,
    headers: { Referer: "https://jcc.qq.com/", Origin: "https://jcc.qq.com" },
  });
  const raw = payload?.data;
  const entry = Array.isArray(raw) ? raw[0] : raw;
  if (!entry || typeof entry !== "object") throw new Error("公告不存在或已下线");
  const record = entry as Record<string, unknown>;
  const html = textOf(record["sContent"]);
  return {
    id: docId,
    title: textOf(record["sTitle"]),
    author: textOf(record["sAuthor"]) || undefined,
    created: textOf(record["sCreated"]) || undefined,
    publishTime: textOf(record["sIdxTime"]) || undefined,
    html,
    text: htmlToText(html),
  };
}
