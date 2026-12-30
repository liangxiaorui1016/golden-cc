/** 应用路由与跨页状态：全部为模块级 signal，页面切换后筛选条件仍保留。 */

import { signal } from "nsh";
import type { StatsKind } from "./data/types";

export type StatsRouteKind = StatsKind;

export type Route =
  | { name: "comps" }
  | { name: "comp"; compId: string; gameVersion: string; title: string }
  | { name: "official" }
  | { name: "official-detail"; lineupId: string; title: string }
  | { name: "stats"; kind: StatsRouteKind };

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

export function goComps() {
  route.set({ name: "comps" });
}

export function openComp(compId: string, gameVersion: string, title: string) {
  route.set({ name: "comp", compId, gameVersion, title });
}

export function goOfficial() {
  route.set({ name: "official" });
}

export function openOfficial(lineupId: string, title: string) {
  route.set({ name: "official-detail", lineupId, title });
}

export function goStats(kind: StatsRouteKind) {
  route.set({ name: "stats", kind });
}

/** 当前选中的一级导航 key（用于侧边栏高亮）。 */
export function activeNav() {
  const r = route();
  if (r.name === "comps" || r.name === "comp") return "comps";
  if (r.name === "official" || r.name === "official-detail") return "official";
  return `stats:${r.kind}`;
}

/** 阵容排行筛选条件（跨页面返回时保留）。 */
export const compQuery = signal("");
export const compTier = signal("all");
export const compSort = signal("avgPlacement");
export const compView = signal("card");

/** 官方阵容库搜索词。 */
export const officialQuery = signal("");
