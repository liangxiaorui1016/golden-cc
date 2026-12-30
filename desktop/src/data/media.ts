/**
 * 装备 / 羁绊 / 海克斯 / 英雄的视频讲解来源。
 *
 * 官方当前赛季（19.19.4 S20「棱彩音乐盛典」）没有逐条视频：官方数据文件
 * equip.js / hex.js / trait.js 不含视频字段，官方 B 站账号与 TFT 官方 YouTube
 * 频道也只有赛季宣传、版本前瞻等分类级内容。因此这里只保留经过核验的逐条映射，
 * 目前为空；未命中统一落到 B 站搜索页，在应用内 WebView 打开。
 *
 * 只允许加入当前赛季、逐条对应的官方或精选视频；旧赛季视频不要加入。
 */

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

/** 已核实的逐条视频表。当前赛季没有逐条官方视频，保持为空。 */
export const CURATED_VIDEOS: readonly CuratedVideo[] = [];

const KIND_LABELS: Record<MediaKind, string> = {
  equip: "装备",
  hex: "海克斯",
  trait: "羁绊",
  hero: "英雄",
};

export function mediaKindLabel(kind: MediaKind): string {
  return KIND_LABELS[kind];
}

/** B 站综合搜索页；keyword 与页面实际使用的参数一致。 */
export function bilibiliSearchUrl(name: string, label: string): string {
  return `https://search.bilibili.com/video?keyword=${encodeURIComponent(`金铲铲之战 ${name} ${label}`)}`;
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
