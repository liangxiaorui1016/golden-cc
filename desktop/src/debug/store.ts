import { signal, Storage } from "nsh";
import { currentRoute, type Route } from "../store";

const ANNOTATIONS_KEY = "debug-annotations";

export type AnnotationStatus = "open" | "done";

export interface Annotation {
  id: string;
  screen: string;
  screenTitle: string;
  x: number;
  y: number;
  w: number;
  h: number;
  comment: string;
  status: AnnotationStatus;
  createdAt: string;
  route?: Route;
}

export const annotations = signal<Annotation[]>([]);

let counter = 0;

export function screenKey(): string {
  const route = currentRoute();
  return route.name === "stats" ? `stats:${route.kind}` : route.name;
}

const SCREEN_TITLES: Record<string, string> = {
  home: "总览",
  comps: "阵容排行",
  comp: "阵容详情",
  explorer: "数据检索",
  official: "推荐阵容",
  "official-detail": "推荐阵容详情",
  "hex-detail": "海克斯详情",
  news: "公告",
  "news-detail": "公告详情",
  changes: "版本变动",
  favorites: "我的收藏",
  profile: "档案",
  "stats:hero": "英雄",
  "stats:equip": "装备",
  "stats:hex": "海克斯",
  "stats:trait": "羁绊",
  "ai-skills": "Skills",
  "ai-mcp": "MCP",
  about: "关于",
  settings: "设置",
  "equip-quick": "装备速查",
  overlay: "悬浮窗",
};

export function screenTitle(key: string): string {
  return SCREEN_TITLES[key] ?? key;
}

export function screenAnnotations(screen: string): Annotation[] {
  return annotations().filter((a) => a.screen === screen);
}

function persist() {
  const list = annotations();
  const write = list.length === 0 ? Storage.removeItem(ANNOTATIONS_KEY) : Storage.setItem(ANNOTATIONS_KEY, JSON.stringify(list));
  void write.catch(() => {});
}

export function addAnnotation(input: { x: number; y: number; w: number; h: number; comment: string }): Annotation {
  const screen = screenKey();
  counter += 1;
  const annotation: Annotation = {
    id: `${screen}-${counter.toString(36)}`,
    screen,
    screenTitle: screenTitle(screen),
    x: input.x,
    y: input.y,
    w: input.w,
    h: input.h,
    comment: input.comment,
    status: "open",
    createdAt: new Date().toISOString(),
    route: currentRoute(),
  };
  annotations.update((list) => [...list, annotation]);
  persist();
  return annotation;
}

export function toggleAnnotation(id: string) {
  annotations.update((list) => list.map((a) => (a.id === id ? { ...a, status: a.status === "open" ? "done" : "open" } : a)));
  persist();
}

export function clearScreenAnnotations(screen: string) {
  annotations.update((list) => list.filter((a) => a.screen !== screen));
  persist();
}

export function clearAllAnnotations() {
  annotations.set([]);
  persist();
}

export function toMarkdown(): string {
  const list = annotations();
  if (list.length === 0) return "";
  const byScreen = new Map<string, Annotation[]>();
  for (const a of list) {
    const group = byScreen.get(a.screen);
    if (group) group.push(a);
    else byScreen.set(a.screen, [a]);
  }
  const lines: string[] = ["# Debug 批注", ""];
  for (const [screen, group] of byScreen) {
    lines.push(`## 界面：${screenTitle(screen)}（${screen}）`, "");
    group.forEach((a, i) => {
      lines.push(
        `### 批注 ${i + 1}`,
        "",
        `- 区域：(${Math.round(a.x)}, ${Math.round(a.y)}) 尺寸 ${Math.round(a.w)}×${Math.round(a.h)}`,
        `- 状态：${a.status === "open" ? "待处理" : "已完成"}`,
        "",
        a.comment || "（无评语）",
        "",
      );
    });
  }
  return lines.join("\n");
}

export function initAnnotations() {
  void (async () => {
    const saved = await Storage.getItem(ANNOTATIONS_KEY).catch(() => null);
    if (!saved) return;
    try {
      const parsed = JSON.parse(saved) as Annotation[];
      if (Array.isArray(parsed)) {
        annotations.set(parsed);
        counter = parsed.length;
      }
    } catch {
      return;
    }
  })();
}
