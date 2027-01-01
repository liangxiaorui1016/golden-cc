/** 本地收藏：阵容与官方阵容。写入 NSH Storage，跨启动保留。 */
import { signal } from "nsh";
import { Storage } from "nsh";
import { onPlatformChange, platform } from "./store";

export interface FavoriteComp {
  compId: string;
  gameVersion: string;
  name: string;
  tier?: string | null;
  avgPlacement?: number | null;
  top4Rate?: number | null;
  sampleCount?: number | null;
}

export interface FavoriteOfficial {
  lineupId: string;
  name: string;
}

export interface Favorites {
  comps: FavoriteComp[];
  official: FavoriteOfficial[];
}

const STORAGE_KEY = "golden-cc.favorites.v1";
const TFT_STORAGE_KEY = "golden-cc.favorites.tft.v1";

function storageKey(): string {
  return platform() === "tft" ? TFT_STORAGE_KEY : STORAGE_KEY;
}

export const favorites = signal<Favorites>({ comps: [], official: [] });

function parseFavorites(raw: string | null): Favorites {
  if (!raw) return { comps: [], official: [] };
  try {
    const parsed = JSON.parse(raw) as Partial<Favorites>;
    const comps = Array.isArray(parsed.comps)
      ? parsed.comps.filter(
          (item): item is FavoriteComp => !!item && typeof item.compId === "string" && typeof item.name === "string",
        )
      : [];
    const official = Array.isArray(parsed.official)
      ? parsed.official.filter(
          (item): item is FavoriteOfficial => !!item && typeof item.lineupId === "string" && typeof item.name === "string",
        )
      : [];
    return { comps, official };
  } catch {
    return { comps: [], official: [] };
  }
}

export async function loadFavorites(): Promise<void> {
  const key = storageKey();
  try {
    const raw = await Storage.getItem(key);
    if (storageKey() !== key) return;
    favorites.set(parseFavorites(raw));
  } catch {
    // 存储不可用时保持空收藏，不影响其他功能。
  }
}

function persist(): void {
  Storage.setItem(storageKey(), JSON.stringify(favorites())).catch(() => {
    // 写入失败只影响跨启动保留，当前会话仍以内存状态为准。
  });
}

onPlatformChange(() => {
  favorites.set({ comps: [], official: [] });
  void loadFavorites();
});

export function isFavoriteComp(compId: string): boolean {
  return favorites().comps.some((item) => item.compId === compId);
}

/** 切换阵容收藏；返回 true 表示本次是新增收藏。 */
export function toggleFavoriteComp(entry: FavoriteComp): boolean {
  const current = favorites();
  const exists = current.comps.some((item) => item.compId === entry.compId);
  const comps = exists ? current.comps.filter((item) => item.compId !== entry.compId) : [entry, ...current.comps];
  favorites.set({ ...current, comps });
  persist();
  return !exists;
}

export function isFavoriteOfficial(lineupId: string): boolean {
  return favorites().official.some((item) => item.lineupId === lineupId);
}

/** 切换官方阵容收藏；返回 true 表示本次是新增收藏。 */
export function toggleFavoriteOfficial(entry: FavoriteOfficial): boolean {
  const current = favorites();
  const exists = current.official.some((item) => item.lineupId === entry.lineupId);
  const official = exists
    ? current.official.filter((item) => item.lineupId !== entry.lineupId)
    : [entry, ...current.official];
  favorites.set({ ...current, official });
  persist();
  return !exists;
}
