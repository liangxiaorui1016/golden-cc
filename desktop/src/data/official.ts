/** 腾讯金铲铲官方公开源：当前赛季资料（英雄/装备/羁绊/海克斯图标）、官方阵容库与官方公告。 */

import { createHash } from "crypto";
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

export async function loadBasicConfig(signal?: AbortSignal): Promise<BasicConfig> {
  if (basicCache) return basicCache;
  if (!basicInflight) {
    basicInflight = (async () => {
      const text = await fetchText(BASIC_CONFIG_URL, { signal });
      const config = parseBasicConfig(text);
      if (!config.mode) throw new Error("基础配置里没有 mode");
      basicCache = config;
      return config;
    })();
    basicInflight.catch(() => {
      basicInflight = null;
    });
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
let seasonInflight: Promise<OfficialSeason> | null = null;

/** 当前赛季官方图标/名称：basicConfig → versiondataconfig → 四个 js 资料文件。 */
export async function loadOfficialSeason(signal?: AbortSignal): Promise<OfficialSeason> {
  if (seasonCache) return seasonCache;
  if (!seasonInflight) {
    seasonInflight = (async () => {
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
      seasonCache = season;
      return season;
    })();
    seasonInflight.catch(() => {
      seasonInflight = null;
    });
  }
  return seasonInflight;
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
    .replace(/&hellip;/gi, "…")
    .replace(/&mdash;/gi, "—")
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
