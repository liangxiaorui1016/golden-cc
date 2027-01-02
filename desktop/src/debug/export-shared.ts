import type { Annotation } from "./store";

export type { Annotation };

export interface CaptureMeta {
  hash: string;
  branch: string;
  display: string;
}

export interface ExportJob {
  outDir: string;
  relDir: string;
  list: Annotation[];
  meta: CaptureMeta;
}

export interface CaptureResult {
  ok: boolean;
  relDir?: string;
  error?: string;
}

export interface TreeNode {
  type: string;
  testID?: string | null;
  frame: { x: number; y: number; width: number; height: number };
  hidden: boolean;
  clipped: boolean;
  children: TreeNode[];
}

export interface FlatNode {
  type: string;
  testID: string | null;
  x: number;
  y: number;
  w: number;
  h: number;
  childCount: number;
  visible: boolean;
  debug: boolean;
}

export interface TextSlot {
  index: number;
  x: number;
  y: number;
  w: number;
  h: number;
  testID: string | null;
  debug: boolean;
}

const CIRCLED = "①②③④⑤⑥⑦⑧⑨⑩⑪⑫⑬⑭⑮⑯⑰⑱⑲⑳";

export function circled(n: number): string {
  return n >= 1 && n <= 20 ? CIRCLED[n - 1] : `(${n})`;
}

export function pad2(n: number): string {
  return n.toString().padStart(2, "0");
}

export function fileNameFor(screen: string): string {
  return screen.replace(/:/g, "-");
}

const ROUTE_LABELS: Record<string, string> = {
  home: "总览",
  comps: "阵容排行",
  explorer: "数据检索",
  official: "推荐阵容",
  news: "公告",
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

export function navLabelFor(screen: string): string | null {
  return ROUTE_LABELS[screen] ?? null;
}

export function flattenNodes(roots: TreeNode[], views: FlatNode[], slots: TextSlot[]) {
  const walk = (node: TreeNode, debugAncestor: boolean) => {
    const testID = typeof node.testID === "string" ? node.testID : null;
    const debug = debugAncestor || (testID !== null && testID.startsWith("debug-"));
    if (node.type === "text") {
      slots.push({
        index: slots.length,
        x: node.frame.x,
        y: node.frame.y,
        w: node.frame.width,
        h: node.frame.height,
        testID,
        debug,
      });
    } else {
      views.push({
        type: node.type,
        testID,
        x: node.frame.x,
        y: node.frame.y,
        w: node.frame.width,
        h: node.frame.height,
        childCount: node.children.length,
        visible: !node.hidden && !node.clipped,
        debug,
      });
    }
    for (const child of node.children) walk(child, debug);
  };
  for (const root of roots) walk(root, false);
}

export function centerInBox(node: { x: number; y: number; w: number; h: number }, a: Annotation): boolean {
  const cx = Math.round(node.x + node.w / 2);
  const cy = Math.round(node.y + node.h / 2);
  return cx >= a.x && cx < a.x + a.w && cy >= a.y && cy < a.y + a.h;
}

export function elementLines(views: FlatNode[], slots: TextSlot[], texts: string[], a: Annotation): string[] {
  const contentOf = new Map<number, string>();
  if (slots.length === texts.length) {
    slots.forEach((slot, i) => {
      const content = texts[i];
      if (typeof content === "string") contentOf.set(slot.index, content);
    });
  }
  const rows: { y: number; x: number; line: string }[] = [];
  for (const n of views) {
    if (!n.visible || n.debug || !n.testID) continue;
    if (!centerInBox(n, a)) continue;
    rows.push({ y: n.y, x: n.x, line: `  - ${n.type} testID=${n.testID}（子元素 ${n.childCount} 个）` });
  }
  for (const s of slots) {
    if (s.debug || !centerInBox(s, a)) continue;
    const content = contentOf.get(s.index);
    if (!content && !s.testID) continue;
    const label = content ? `text「${content}」` : "text";
    rows.push({ y: s.y, x: s.x, line: `  - ${label}${s.testID ? ` testID=${s.testID}` : ""}` });
  }
  rows.sort((p, q) => p.y - q.y || p.x - q.x);
  return rows.map((r) => r.line);
}

export function statusName(a: Annotation): string {
  return a.status === "open" ? "待处理" : "已完成";
}

export function screenTitleOf(a: Annotation): string {
  return a.screenTitle || a.screen;
}

export function buildScreenMarkdown(group: Annotation[], roots: TreeNode[], texts: string[], meta: CaptureMeta): string {
  const views: FlatNode[] = [];
  const slots: TextSlot[] = [];
  flattenNodes(roots, views, slots);
  const lines: string[] = [
    `# ${screenTitleOf(group[0])}（${group[0].screen}）· ${group.length} 条批注`,
    `代码版本：${meta.hash} · 导出时间：${meta.display}`,
    "",
  ];
  group.forEach((a, i) => {
    lines.push(
      `## ${circled(i + 1)} ${statusName(a)}`,
      `- 区域：(${Math.round(a.x)}, ${Math.round(a.y)}) 尺寸 ${Math.round(a.w)}×${Math.round(a.h)}`,
      "- 框内元素：",
    );
    const elements = elementLines(views, slots, texts, a);
    if (elements.length === 0) lines.push("  - （无）");
    else lines.push(...elements);
    lines.push(`- 评语：${a.comment || "（无评语）"}`, "");
  });
  return lines.join("\n");
}

export function buildIndexMarkdown(
  rows: { title: string; screen: string; png: string; md: string; count: number }[],
  summary: { total: number; open: number; done: number },
  meta: CaptureMeta,
  skipped: string[],
): string {
  const lines: string[] = [
    `# 批注导出 · ${meta.display}`,
    `代码版本：${meta.hash}（${meta.branch}）`,
    `共 ${summary.total} 条批注：${summary.open} 待处理 / ${summary.done} 已完成`,
    "",
    "| 界面 | 截图 | 文档 | 批注数 |",
    "|---|---|---|---|",
    ...rows.map((r) => `| ${r.title}（${r.screen}） | ${r.png} | ${r.md} | ${r.count} |`),
  ];
  if (skipped.length > 0) lines.push("", `未导出界面（无法还原路由）：${skipped.join("、")}`);
  return lines.join("\n");
}
