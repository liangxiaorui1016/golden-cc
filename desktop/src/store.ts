/** 应用路由与跨页状态：全部为模块级 signal，页面切换后筛选条件仍保留。 */

import { LayoutAnimation, reduceMotion, setColorScheme, signal, Storage } from "nsh";
import type { StatsKind } from "./data/types";
import type { TrendMetric } from "./data/trends";

export type StatsRouteKind = StatsKind;

export type Route =
  | { name: "home" }
  | { name: "comps" }
  | { name: "trend" }
  | { name: "comp"; compId: string; gameVersion: string; title: string }
  | { name: "explorer" }
  | { name: "official" }
  | { name: "official-detail"; lineupId: string; title: string }
  | { name: "hex-detail"; hexId: string; title: string }
  | { name: "news" }
  | { name: "news-detail"; docId: string; title: string }
  | { name: "changes" }
  | { name: "favorites" }
  | { name: "profile" }
  | { name: "stats"; kind: StatsRouteKind }
  | { name: "ai-skills" }
  | { name: "ai-skill"; id: string }
  | { name: "ai-mcp" }
  | { name: "about" }
  | { name: "settings" }
  | { name: "equip-quick" }
  | { name: "overlay" };

const route = signal<Route>({ name: "comps" });

export const currentRoute = () => route();

export const detailRoute = () => {
  const r = route();
  return r.name === "comp" ? r : null;
};

export const officialDetailRoute = () => {
  const r = route();
  return r.name === "official-detail" ? r : null;
};

export function goHome() {
  route.set({ name: "home" });
}

export function goComps() {
  route.set({ name: "comps" });
}

export function goTrends() {
  route.set({ name: "trend" });
}

const compBack = signal<Route | null>(null);

const backLabels: Record<Route["name"], string> = {
  home: "总览",
  comps: "阵容排行",
  trend: "阵容趋势",
  comp: "阵容排行",
  explorer: "数据检索",
  official: "推荐阵容",
  "official-detail": "推荐阵容",
  "hex-detail": "海克斯",
  news: "公告",
  "news-detail": "公告",
  changes: "版本变动",
  favorites: "我的收藏",
  profile: "登录",
  stats: "资料库",
  "ai-skills": "Skills",
  "ai-skill": "AI Skills",
  "ai-mcp": "MCP",
  about: "关于",
  settings: "设置",
  "equip-quick": "装备速查",
  overlay: "悬浮窗",
};

export function openComp(compId: string, gameVersion: string, title: string) {
  if (route().name !== "comp") compBack.set(route());
  route.set({ name: "comp", compId, gameVersion, title });
}

export function compBackLabel() {
  const back = compBack();
  return `返回${backLabels[back ? back.name : "comps"]}`;
}

export function backFromComp() {
  const back = compBack();
  compBack.set(null);
  route.set(back ?? { name: "comps" });
}

export function goExplorer() {
  route.set({ name: "explorer" });
}

export function goOfficial() {
  route.set({ name: "official" });
}

export function openOfficial(lineupId: string, title: string) {
  route.set({ name: "official-detail", lineupId, title });
}

const hexDetailBack = signal<Route | null>(null);

/** 从推荐阵容的海克斯推荐进入海克斯详情，返回时回到原页面。 */
export function openHexDetail(hexId: string, title: string) {
  hexDetailBack.set(route());
  route.set({ name: "hex-detail", hexId, title });
}

export function backFromHexDetail() {
  const back = hexDetailBack();
  hexDetailBack.set(null);
  route.set(back ?? { name: "official" });
}

export function goNews() {
  route.set({ name: "news" });
}

export function openNews(docId: string, title: string) {
  route.set({ name: "news-detail", docId, title });
}

export function goChanges() {
  route.set({ name: "changes" });
}

export function goFavorites() {
  route.set({ name: "favorites" });
}

export function goProfile() {
  route.set({ name: "profile" });
}

let statsKindFallback: ((kind: StatsRouteKind) => StatsRouteKind) | null = null;

export function setStatsKindFallback(fn: (kind: StatsRouteKind) => StatsRouteKind) {
  statsKindFallback = fn;
}

export function goStats(kind: StatsRouteKind) {
  const next = statsKindFallback ? statsKindFallback(kind) : kind;
  route.set({ name: "stats", kind: next });
}

export function goAiSkills() {
  route.set({ name: "ai-skills" });
}

export function goAiSkill(id: string) {
  route.set({ name: "ai-skill", id });
}

export function backFromAiSkill() {
  route.set({ name: "ai-skills" });
}

export function aiSkillRouteId() {
  const r = route();
  return r.name === "ai-skill" ? r.id : "";
}

export function goAiMcp() {
  route.set({ name: "ai-mcp" });
}

export function goAbout() {
  route.set({ name: "about" });
}

export function goSettings() {
  route.set({ name: "settings" });
}

export function goEquipQuick() {
  route.set({ name: "equip-quick" });
}

export function goOverlay() {
  route.set({ name: "overlay" });
}

export type Appearance = "system" | "light" | "dark";

const APPEARANCE_KEY = "appearance";

export const appearance = signal<Appearance>("system");

let appearanceChosen = false;

export function setAppearance(value: Appearance) {
  appearanceChosen = true;
  appearance.set(value);
  setColorScheme(value);
  const write = value === "system" ? Storage.removeItem(APPEARANCE_KEY) : Storage.setItem(APPEARANCE_KEY, value);
  void write.catch(() => {});
}

export function initAppearance() {
  void (async () => {
    const saved = await Storage.getItem(APPEARANCE_KEY).catch(() => null);
    if (appearanceChosen) return;
    if (saved !== "light" && saved !== "dark") return;
    appearance.set(saved);
    setColorScheme(saved);
  })();
}

/** 侧边栏是否收起；标题栏左侧图标点击切换。 */
export const sidebarCollapsed = signal(false);

export function toggleSidebar() {
  if (!reduceMotion()) {
    LayoutAnimation.configureNext(LayoutAnimation.create(220, "easeInEaseOut"));
  }
  sidebarCollapsed.update((value) => !value);
}

/** 当前选中的一级导航 key（用于侧边栏高亮）。 */
export function activeNav() {
  const r = route();
  if (r.name === "home") return "home";
  if (r.name === "comps" || r.name === "comp") return "comps";
  if (r.name === "trend") return "trend";
  if (r.name === "explorer") return "explorer";
  if (r.name === "official" || r.name === "official-detail") return "official";
  if (r.name === "hex-detail") return "stats:hex";
  if (r.name === "news" || r.name === "news-detail") return "news";
  if (r.name === "changes") return "changes";
  if (r.name === "favorites") return "favorites";
  if (r.name === "profile") return "profile";
  if (r.name === "ai-skills" || r.name === "ai-skill") return "ai-skills";
  if (r.name === "ai-mcp") return "ai-mcp";
  if (r.name === "about") return "about";
  if (r.name === "settings") return "settings";
  if (r.name === "equip-quick") return "equip-quick";
  if (r.name === "overlay") return "overlay";
  return `stats:${r.kind}`;
}

/** 阵容排行筛选条件（跨页面返回时保留）。 */
export const compQuery = signal("");
export const compTier = signal("all");
export const compSort = signal("avgPlacement");
export const compView = signal("card");

export const TREND_METRIC_KEY = "golden-cc.view.trend.metric";

export const trendMetric = signal<TrendMetric>("top4");

let trendMetricChosen = false;

export function setTrendMetric(value: TrendMetric) {
  trendMetricChosen = true;
  trendMetric.set(value);
  void Storage.setItem(TREND_METRIC_KEY, value).catch(() => {});
}

function initTrendMetric() {
  void (async () => {
    const saved = await Storage.getItem(TREND_METRIC_KEY).catch(() => null);
    if (trendMetricChosen) return;
    if (saved !== "top4" && saved !== "pick" && saved !== "place") return;
    trendMetric.set(saved);
  })();
}

initTrendMetric();

/** 官方阵容库搜索词。 */
export const officialQuery = signal("");

/** 官方公告搜索词。 */
export const newsQuery = signal("");

export type Platform = "jcc" | "tft";

const PLATFORM_KEY = "golden-cc.platform";

export const platform = signal<Platform>("jcc");

let platformChosen = false;
let platformRestored = false;

const platformListeners = new Set<(next: Platform) => void>();

export function onPlatformChange(listener: (next: Platform) => void): void {
  platformListeners.add(listener);
}

function applyPlatform(value: Platform) {
  const previous = platform();
  if (previous === value) return;
  platform.set(value);
  for (const listener of platformListeners) {
    listener(value);
  }
}

export function setPlatform(value: Platform) {
  platformChosen = true;
  platformRestored = true;
  applyPlatform(value);
  void Storage.setItem(PLATFORM_KEY, value).catch(() => {});
}

export function initPlatform() {
  if (platformRestored) return;
  platformRestored = true;
  void (async () => {
    let saved: string | null = null;
    try {
      saved = await Storage.getItem(PLATFORM_KEY);
    } catch {
      saved = null;
    }
    if (platformChosen) return;
    if (saved !== "jcc" && saved !== "tft") return;
    applyPlatform(saved);
  })();
}

initPlatform();
