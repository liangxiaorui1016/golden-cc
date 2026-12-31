/**
 * 装备 / 羁绊 / 海克斯 / 英雄的视频讲解来源。
 *
 * 官方当前赛季（19.19.4 S20「棱彩音乐盛典」）没有逐条视频：官方数据文件
 * equip.js / hex.js / trait.js 不含视频字段，官方 B 站账号与 TFT 官方 YouTube
 * 频道也只有赛季宣传、版本前瞻等分类级内容。因此这里保留经过核验的逐条映射，
 * 目前为空；视频区改为按条目检索 B 站视频，用缩略图卡片展示，点击后播放。
 *
 * 只允许加入当前赛季、逐条对应的官方或精选视频；旧赛季视频不要加入。
 */

import { fetchJson } from "./http";
import type { OfficialSeason } from "./types";

export type MediaKind = "equip" | "hex" | "trait" | "hero";

export interface MediaTarget {
  mode: "video" | "webview";
  url: string;
  title: string;
  source?: string;
  poster?: string;
}

export interface CuratedVideo {
  kind: MediaKind;
  /** 与条目名称匹配，如「石像鬼石板甲」「主唱」「升级咯！」。 */
  name?: string;
  /** 与游戏内条目 id 匹配，如装备 id、羁绊 id。 */
  id?: string;
  url: string;
  title: string;
  source?: string;
  poster?: string;
}

/** 一条可展示、可播放的视频搜索结果。 */
export interface VideoHit {
  bvid: string;
  title: string;
  cover: string;
  author: string;
  duration: string;
  playCount: number;
  publishedAt: number;
  durationSeconds: number;
  pageUrl: string;
}

/** 视频直链解析结果：`url` 交给原生播放器，`pageUrl` 用作浏览器兜底。 */
export interface VideoPlayback {
  url: string;
  pageUrl: string;
}

/** 已核实的逐条视频表。当前赛季没有逐条官方视频，保持为空。 */
export const CURATED_VIDEOS: readonly CuratedVideo[] = [];

const KIND_LABELS: Record<MediaKind, string> = {
  equip: "装备",
  hex: "海克斯",
  trait: "羁绊",
  hero: "英雄",
};

const BILIBILI_API = "https://api.bilibili.com";
const BILIBILI_UA =
  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36";
const BILIBILI_COOKIE_TTL = 30 * 60 * 1000;
const VIDEO_LIMIT = 6;

interface BilibiliEnvelope<T> {
  code: number;
  message?: string;
  data?: T;
}

interface BilibiliSearchData {
  result?: unknown[];
}

interface BilibiliViewData {
  cid?: number;
}

interface BilibiliPlayData {
  durl?: Array<{ url?: string }>;
}

let bilibiliCookieCache: { cookie: string; at: number } | null = null;

export function mediaKindLabel(kind: MediaKind): string {
  return KIND_LABELS[kind];
}

/** B 站综合搜索页；keyword 与页面实际使用的参数一致。 */
export function bilibiliSearchUrl(name: string, label: string): string {
  return `https://search.bilibili.com/video?keyword=${encodeURIComponent(`${name} 金铲铲 ${label}`)}`;
}

function decodeHtmlEntities(raw: string): string {
  return raw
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
}

function cleanText(raw: unknown): string {
  if (typeof raw !== "string") return "";
  return decodeHtmlEntities(raw.replace(/<[^>]*>/g, "")).replace(/\s+/g, " ").trim();
}

function httpsUrl(raw: unknown): string {
  if (typeof raw !== "string" || !raw) return "";
  return raw.startsWith("//") ? `https:${raw}` : raw;
}

function toNumber(raw: unknown): number {
  if (typeof raw === "number" && Number.isFinite(raw)) return raw;
  const parsed = Number.parseInt(String(raw ?? ""), 10);
  return Number.isFinite(parsed) ? parsed : 0;
}

function parseDurationText(raw: string): number {
  const parts = raw.split(":").map((part) => Number.parseInt(part, 10));
  if (parts.length === 2) return parts[0] * 60 + parts[1];
  if (parts.length === 3) return parts[0] * 3600 + parts[1] * 60 + parts[2];
  return 0;
}

function normalizeForMatch(raw: string): string {
  return raw.normalize("NFKC").toLowerCase().replace(/[^a-z0-9\u4e00-\u9fff]+/g, "");
}

function stripNeutralPhrase(raw: string): string {
  return raw.replace(/英雄联盟\s*[《「]?\s*云顶之弈\s*正版授权手游\s*[》」]?/g, "");
}

function isJccPlatform(titleRaw: string, descriptionRaw: string, tagRaw: string): boolean {
  const title = stripNeutralPhrase(titleRaw);
  const description = stripNeutralPhrase(descriptionRaw);
  const tag = stripNeutralPhrase(tagRaw);
  const jccTitle = /金铲铲|铲铲|端手互通/.test(title);
  const tftTitle = /云顶之弈|云顶|TFT|PBE|美测服?|测试服|端游云顶/i.test(title);
  if (jccTitle && tftTitle) return false;
  if (tftTitle) return false;
  if (jccTitle) return true;
  const weak = `${description} ${tag}`;
  return /金铲铲|铲铲/.test(weak) && !/云顶之弈|云顶|TFT|PBE|美测服?|测试服|端游云顶/i.test(weak);
}

function isItemFocused(title: string, description: string, tag: string, kind: MediaKind, name: string): boolean {
  if (/阵容|上分|冲分|运营|吃鸡|登顶|九五|赌狗|版本答案|梯度|T0/i.test(title)) return false;
  const normName = normalizeForMatch(name);
  const normTitle = normalizeForMatch(title);
  if (!normName || !normTitle) return false;
  if (normName.length <= 2) {
    if (!normTitle.includes(normName)) return false;
    return normalizeForMatch(`${title} ${description} ${tag}`).includes(normalizeForMatch(KIND_LABELS[kind]));
  }
  if (normTitle.includes(normName)) return true;
  return normName.length >= 4 && normTitle.includes(normName.slice(0, 3));
}

function isAllowedVideo(
  raw: unknown,
  kind: MediaKind,
  name: string,
  season: OfficialSeason | null,
): boolean {
  if (!raw || typeof raw !== "object") return false;
  const item = raw as Record<string, unknown>;
  const title = cleanText(item["title"]);
  const description = cleanText(item["description"]);
  const tag = cleanText(item["tag"]);
  if (!title || !isJccPlatform(title, description, tag)) return false;
  if (!isItemFocused(title, description, tag, kind, name)) return false;
  const publishedAt = toNumber(item["pubdate"] ?? item["senddate"]);
  if (!publishedAt) return false;
  if (season?.seasonStartAt) {
    const start = Date.parse(`${season.seasonStartAt.slice(0, 10)}T00:00:00+08:00`);
    if (Number.isFinite(start) && publishedAt * 1000 < start) return false;
  }
  const haystack = `${title} ${description} ${tag}`;
  if (season?.oldSeasonNames?.some((old) => old.length >= 2 && haystack.includes(old))) return false;
  if (item["is_pay"] === true || item["is_charge_video"] === true) return false;
  if (toNumber(item["is_pay"]) === 1 || toNumber(item["is_charge_video"]) === 1) return false;
  const durationSeconds = parseDurationText(cleanText(item["duration"]));
  return durationSeconds >= 30 && durationSeconds <= 4 * 3600;
}

/** 把 B 站搜索接口的原始 `result` 转成视频卡片所需的最小字段。 */
export function parseVideoSearchResult(result: readonly unknown[]): VideoHit[] {
  const hits: VideoHit[] = [];
  const seen = new Set<string>();
  for (const raw of result) {
    if (!raw || typeof raw !== "object") continue;
    const item = raw as Record<string, unknown>;
    const bvid = typeof item["bvid"] === "string" ? item["bvid"] : "";
    const cover = httpsUrl(item["pic"]);
    if (!bvid || !cover || seen.has(bvid)) continue;
    const title = cleanText(item["title"]) || bvid;
    const playCount =
      typeof item["play"] === "number"
        ? item["play"]
        : Number.parseInt(String(item["play"] ?? "0"), 10) || 0;
    seen.add(bvid);
    const duration = cleanText(item["duration"]);
    hits.push({
      bvid,
      title,
      cover,
      author: cleanText(item["author"]) || "B 站用户",
      duration,
      playCount,
      publishedAt: toNumber(item["pubdate"] ?? item["senddate"]),
      durationSeconds: parseDurationText(duration),
      pageUrl: `https://www.bilibili.com/video/${bvid}/`,
    });
  }
  return hits;
}

/** 搜索结果的硬门禁：平台、当前赛季、条目聚焦、时长与付费。 */
export function filterVideoSearchResults(
  result: readonly unknown[],
  kind: MediaKind,
  name: string,
  season: OfficialSeason | null = null,
): VideoHit[] {
  return parseVideoSearchResult(result.filter((item) => isAllowedVideo(item, kind, name, season)));
}

async function bilibiliCookie(signal?: AbortSignal): Promise<string> {
  if (bilibiliCookieCache && Date.now() - bilibiliCookieCache.at < BILIBILI_COOKIE_TTL) {
    return bilibiliCookieCache.cookie;
  }
  try {
    const response = await fetchJson<BilibiliEnvelope<{ b_3?: string; b_4?: string }>>(
      `${BILIBILI_API}/x/frontend/finger/spi`,
      {
        headers: { "User-Agent": BILIBILI_UA },
        signal,
      },
    );
    const parts: string[] = [];
    if (response.code === 0 && response.data?.b_3) parts.push(`buvid3=${response.data.b_3}`);
    if (response.code === 0 && response.data?.b_4) parts.push(`buvid4=${response.data.b_4}`);
    if (parts.length > 0) {
      const cookie = parts.join("; ");
      bilibiliCookieCache = { cookie, at: Date.now() };
      return cookie;
    }
  } catch (error) {
    if (signal?.aborted) throw error;
  }
  return "";
}

async function bilibiliHeaders(referer: string, signal?: AbortSignal): Promise<Record<string, string>> {
  const cookie = await bilibiliCookie(signal);
  return {
    "User-Agent": BILIBILI_UA,
    Referer: referer,
    ...(cookie ? { Cookie: cookie } : {}),
  };
}

/** 按条目名称检索视频：先取游客 cookie，再请求 B 站视频搜索接口。 */
export async function searchVideos(
  kind: MediaKind,
  name: string,
  season: OfficialSeason | null = null,
  signal?: AbortSignal,
): Promise<VideoHit[]> {
  const label = mediaKindLabel(kind);
  const keyword = `${name} 金铲铲 ${label}`;
  const url = `${BILIBILI_API}/x/web-interface/search/type?search_type=video&keyword=${encodeURIComponent(keyword)}&page=1&order=pubdate`;
  const headers = await bilibiliHeaders(bilibiliSearchUrl(name, label), signal);
  const response = await fetchJson<BilibiliEnvelope<BilibiliSearchData>>(url, { headers, signal });
  if (response.code !== 0) throw new Error("视频检索失败");
  const result = Array.isArray(response.data?.result) ? response.data.result : [];
  return filterVideoSearchResults(result, kind, name, season).slice(0, VIDEO_LIMIT);
}

/** 把 bvid 解析成原生播放器可用的直链；失败时调用方用 pageUrl 兜底。 */
export async function resolveVideoPlayback(
  bvid: string,
  signal?: AbortSignal,
): Promise<VideoPlayback> {
  const pageUrl = `https://www.bilibili.com/video/${bvid}/`;
  const headers = await bilibiliHeaders(pageUrl, signal);
  const view = await fetchJson<BilibiliEnvelope<BilibiliViewData>>(
    `${BILIBILI_API}/x/web-interface/view?bvid=${encodeURIComponent(bvid)}`,
    { headers, signal },
  );
  if (view.code !== 0 || !view.data?.cid) throw new Error("视频信息读取失败");
  const play = await fetchJson<BilibiliEnvelope<BilibiliPlayData>>(
    `${BILIBILI_API}/x/player/playurl?bvid=${encodeURIComponent(bvid)}&cid=${view.data.cid}&qn=64&fnval=1&platform=html5&high_quality=1`,
    { headers, signal },
  );
  const url = play.code === 0 ? play.data?.durl?.[0]?.url : undefined;
  if (!url) throw new Error("视频地址解析失败");
  return { url, pageUrl };
}

/** 在给定的逐条视频表中查找；id 或名称任一命中即可。 */
export function curatedVideoFor(
  kind: MediaKind,
  name: string,
  id?: string,
  entries: readonly CuratedVideo[] = CURATED_VIDEOS,
): MediaTarget | null {
  const entry = entries.find(
    (item) =>
      item.kind === kind &&
      ((item.id !== undefined && id !== undefined && item.id === id) ||
        (item.name !== undefined && item.name === name)),
  );
  if (!entry) return null;
  return {
    mode: "video",
    url: entry.url,
    title: entry.title,
    ...(entry.source !== undefined ? { source: entry.source } : {}),
    ...(entry.poster !== undefined ? { poster: entry.poster } : {}),
  };
}

/**
 * 取一个条目的视频来源。命中逐条视频时返回直链；否则返回 B 站搜索页。
 * `entries` 默认是内置映射表，仅测试或调用方自带已核验表时传入。
 */
export function videoFor(
  kind: MediaKind,
  name: string,
  id?: string,
  entries: readonly CuratedVideo[] = CURATED_VIDEOS,
): MediaTarget {
  const curated = curatedVideoFor(kind, name, id, entries);
  if (curated) return curated;
  return {
    mode: "webview",
    url: bilibiliSearchUrl(name, mediaKindLabel(kind)),
    title: `${name} · 视频讲解`,
    source: "B 站搜索",
  };
}
