/** 游戏美术预取：受控优先级队列（原生 Image.prefetch 为最低 Priority::Prefetch，JS 侧再限并发 ≤4）与 URL 提取。 */
import { Image } from "nsh";
import type {
  CompDetail,
  CompSummary,
  OfficialLineup,
  OfficialLineupUnit,
  OfficialSeason,
  OfficialSeasonEntry,
} from "./types";
import { equipPicture, hexPicture, heroPicture, traitPicture } from "./official";
import {
  activePlatform,
  platformEquipImage,
  platformHeroEntry,
  platformHeroImage,
  platformHexImage,
  platformSeasonData,
  platformTraitImage,
} from "./platform";
import { onPlatformChange } from "../store";

export type ArtworkPriority = "high" | "low";

export interface ArtworkSchedulerOptions {
  prefetch?: (url: string) => Promise<unknown>;
  /** 默认 3，硬上限 4（原生同一 host 下载并发上限为 4）。 */
  concurrency?: number;
  /** 失败后的冷却毫秒数，默认 30s。 */
  cooldownMs?: number;
  /** 已成功预取 URL 去重集合上限，默认 2000。 */
  maxDone?: number;
  now?: () => number;
}

export interface ArtworkScheduler {
  enqueue(urls: Iterable<string>, priority?: ArtworkPriority): void;
  whenIdle(): Promise<void>;
}

/** 仅预取 https 且落在 capabilities.network 白名单内的官方图床域名，避免无谓 ERR_ACCESS_DENIED。 */
export function isPrefetchableArtworkUrl(value: unknown): value is string {
  if (typeof value !== "string" || !value.startsWith("https://")) return false;
  const match = /^https:\/\/([^/?#]+)(?:[/?#]|$)/i.exec(value);
  if (!match) return false;
  const host = match[1].toLowerCase().replace(/:\d+$/, "");
  return /(^|\.)gtimg\.cn$/.test(host) || host === "jcc.qq.com" || host === "q.qlogo.cn";
}

function uniqueAllowed(values: Iterable<unknown>): string[] {
  const out = new Set<string>();
  for (const value of values) {
    if (isPrefetchableArtworkUrl(value)) out.add(value);
  }
  return Array.from(out);
}

export function createArtworkScheduler(options: ArtworkSchedulerOptions = {}): ArtworkScheduler {
  const prefetchFn = options.prefetch ?? ((url: string) => Image.prefetch(url));
  const concurrency = Math.max(1, Math.min(4, Math.floor(options.concurrency ?? 3)));
  const cooldownMs = options.cooldownMs ?? 30_000;
  const maxDone = Math.max(1, options.maxDone ?? 2000);
  const now = options.now ?? (() => Date.now());

  const highQueue: string[] = [];
  const lowQueue: string[] = [];
  /** 当前仍在排队的 URL 及其最新优先级；用于去重和把已排队的 low 升级为 high。 */
  const queuedPriority = new Map<string, ArtworkPriority>();
  const inFlight = new Set<string>();
  const done = new Set<string>();
  const failedAt = new Map<string, number>();
  const idleWaiters: (() => void)[] = [];
  let active = 0;

  function hasQueued(): boolean {
    for (const url of highQueue) {
      if (queuedPriority.get(url) === "high") return true;
    }
    for (const url of lowQueue) {
      if (queuedPriority.get(url) === "low") return true;
    }
    return false;
  }

  function settleIdle(): void {
    if (active !== 0 || hasQueued() || idleWaiters.length === 0) return;
    const waiters = idleWaiters.splice(0, idleWaiters.length);
    for (const resolve of waiters) resolve();
  }

  function nextUrl(): string | null {
    while (highQueue.length > 0) {
      const url = highQueue.shift()!;
      if (queuedPriority.get(url) !== "high") continue;
      queuedPriority.delete(url);
      return url;
    }
    while (lowQueue.length > 0) {
      const url = lowQueue.shift()!;
      if (queuedPriority.get(url) !== "low") continue;
      queuedPriority.delete(url);
      return url;
    }
    return null;
  }

  async function runOne(url: string): Promise<void> {
    try {
      await prefetchFn(url);
      done.add(url);
      while (done.size > maxDone) {
        const oldest = done.values().next().value;
        if (oldest === undefined) break;
        done.delete(oldest);
      }
    } catch {
      // 图片预取失败（含 ERR_ACCESS_DENIED）一律吞掉并进入短期冷却。
      failedAt.set(url, now());
    } finally {
      inFlight.delete(url);
      active -= 1;
      pump();
    }
  }

  function pump(): void {
    while (active < concurrency) {
      const url = nextUrl();
      if (url === null) break;
      inFlight.add(url);
      active += 1;
      void runOne(url);
    }
    settleIdle();
  }

  return {
    enqueue(urls, priority = "low") {
      try {
        for (const url of urls) {
          if (!isPrefetchableArtworkUrl(url) || done.has(url) || inFlight.has(url)) continue;
          const failed = failedAt.get(url);
          if (failed !== undefined && now() - failed < cooldownMs) continue;
          const existing = queuedPriority.get(url);
          if (existing) {
            if (priority === "high" && existing === "low") {
              queuedPriority.set(url, "high");
              highQueue.push(url);
            }
            continue;
          }
          queuedPriority.set(url, priority);
          if (priority === "high") highQueue.push(url);
          else lowQueue.push(url);
        }
        pump();
      } catch {
        // 预取入口永不向调用方抛错。
      }
    },
    whenIdle() {
      if (active === 0 && !hasQueued()) return Promise.resolve();
      return new Promise<void>((resolve) => {
        idleWaiters.push(resolve);
      });
    },
  };
}

const defaultScheduler = createArtworkScheduler({
  prefetch: (url) => Image.prefetch(url),
  concurrency: 3,
});

export function prefetchArtwork(
  urls: Iterable<string>,
  options: { priority?: ArtworkPriority } = {},
): void {
  defaultScheduler.enqueue(urls, options.priority ?? "high");
}

function pushEntryUrls(entry: OfficialSeasonEntry | undefined, urls: unknown[]): void {
  if (!entry) return;
  urls.push(entry.picture, entry.icon);
}

export function seasonArtworkUrls(season: OfficialSeason | null | undefined): string[] {
  if (!season) return [];
  const urls: unknown[] = [];
  for (const map of [season.heroes, season.equips, season.traits, season.hexes]) {
    for (const entry of Object.values(map ?? {})) pushEntryUrls(entry, urls);
  }
  return uniqueAllowed(urls);
}

/** 当前阵容卡片/详情/棋盘用到的英雄头像、羁绊与装备角标图片。 */
export function compsArtworkUrls(
  comps: readonly (CompSummary | CompDetail)[],
  season: OfficialSeason | null | undefined,
): string[] {
  if (!season) return [];
  const urls: unknown[] = [];
  for (const comp of comps) {
    for (const hero of comp.heroes ?? []) {
      urls.push(platformHeroImage(season, hero.heroId));
    }
    for (const trait of comp.traits ?? []) {
      urls.push(platformTraitImage(season, trait.id));
    }
    for (const equip of comp.equips ?? []) {
      urls.push(platformEquipImage(season, equip.equipId));
    }
  }
  return uniqueAllowed(urls);
}

/** 统计行/海克斯装备补充接口行自带的 picture/icon 及推荐装备/英雄图片（不依赖 season）。 */
export function statsArtworkUrls(rows: readonly unknown[] | undefined | null): string[] {
  if (!rows) return [];
  const urls: unknown[] = [];
  const collect = (value: unknown) => {
    if (!value || typeof value !== "object") return;
    const row = value as Record<string, unknown>;
    urls.push(row["picture"], row["icon"]);
  };
  for (const row of rows) {
    collect(row);
    if (!row || typeof row !== "object") continue;
    const rec = row as Record<string, unknown>;
    for (const key of ["recommendedEquips", "recommendedHeroes"]) {
      const list = rec[key];
      if (Array.isArray(list)) for (const item of list) collect(item);
    }
  }
  return uniqueAllowed(urls);
}

function mainUnitsOf(lineup: OfficialLineup): OfficialLineupUnit[] {
  const map = lineup.detail?.levelMap ?? {};
  for (const level of ["9", "8", "7", "6", "5", "4"]) {
    const units = map[level];
    if (Array.isArray(units) && units.length > 0) return units;
  }
  return lineup.detail?.hero_location ?? [];
}

/** 官方阵容列表卡片/详情用到的主站位英雄、装备与海克斯图标。 */
export function officialLineupsArtworkUrls(
  lineups: readonly OfficialLineup[],
  season: OfficialSeason | null | undefined,
): string[] {
  if (!season) return [];
  const urls: unknown[] = [];
  for (const lineup of lineups) {
    for (const unit of mainUnitsOf(lineup)) {
      const id = String(unit.hero_id);
      const entry = activePlatform() === "tft" ? platformHeroEntry(season, id) : season.heroes[id];
      pushEntryUrls(entry, urls);
      for (const equipId of String(unit.equipment_id ?? "").split(",")) {
        const trimmed = equipId.trim();
        if (trimmed) urls.push(platformEquipImage(season, trimmed));
      }
    }
    for (const raw of [lineup.detail?.hexbuff?.recomm ?? "", lineup.detail?.hexbuff?.replace ?? ""]) {
      for (const hexId of raw.split(",")) {
        const trimmed = hexId.trim();
        if (trimmed) urls.push(platformHexImage(season, trimmed));
      }
    }
  }
  return uniqueAllowed(urls);
}

let initStarted = false;

async function warmArtwork(): Promise<void> {
  try {
    const season = await platformSeasonData();
    prefetchArtwork(seasonArtworkUrls(season), { priority: "low" });
  } catch {
    return;
  }
}

/** App 启动预热：非阻塞恢复赛季快照/触发赛季加载，随后 low 优先级预热全量核心图标。 */
export function initArtwork(): void {
  if (initStarted) return;
  initStarted = true;
  void warmArtwork();
  onPlatformChange(() => {
    void warmArtwork();
  });
}
