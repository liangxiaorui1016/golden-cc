import { expect, open, test, type LayoutTreeNode } from "nsh/test";
import { openOptions } from "./test-fixtures";

const CARD_LABELS = ["第 1 套 琴女17", "第 2 套 6护卫", "第 3 套 未定级样本"];
const GROUP_IDS = ["overlay-group-style", "overlay-group-source", "overlay-group-switch"];
const HOTKEY_IDS = ["overlay-hotkey-toggle", "overlay-hotkey-next"];

function findNode(nodes: LayoutTreeNode[], testID: string): LayoutTreeNode | null {
  for (const node of nodes) {
    if (node.testID === testID) return node;
    const hit = findNode(node.children ?? [], testID);
    if (hit) return hit;
  }
  return null;
}

function bottom(node: LayoutTreeNode): number {
  return node.frame.y + node.frame.height;
}

function right(node: LayoutTreeNode): number {
  return node.frame.x + node.frame.width;
}

function leafNodes(node: LayoutTreeNode): LayoutTreeNode[] {
  const children = node.children ?? [];
  if (children.length === 0) return [node];
  return children.flatMap((child) => leafNodes(child));
}

function rowSpan(nodes: LayoutTreeNode[]): number {
  const centers = nodes.map((node) => node.frame.y + node.frame.height / 2);
  return Math.max(...centers) - Math.min(...centers);
}

async function openPage(extra: Record<string, unknown> = {}) {
  const app = await open("./OverlayHarness.tsx", { ...openOptions, ...extra });
  await app.waitFor("琴女17");
  await app.waitUntil(() => CARD_LABELS.every((label) => app.layout(`label:${label}`) !== null));
  return app;
}

test("悬浮窗页面控制条：主操作 / 选项 / 快捷键三层，分组带小标题且在面板内", async () => {
  const app = await openPage();

  expect(app.texts().join(" ")).not.toContain("预览");
  expect(app.texts().join(" ")).toContain("对局悬浮窗");
  expect(app.texts().join(" ")).toContain("开启悬浮窗");

  const tree = app.layoutTree();
  const controls = findNode(tree, "overlay-controls");
  const comps = findNode(tree, "overlay-comps");
  const main = findNode(tree, "overlay-main-row");
  const options = findNode(tree, "overlay-options-row");
  const hotkeys = findNode(tree, "overlay-hotkeys-row");
  expect(controls).not.toBeNull();
  expect(comps).not.toBeNull();
  expect(main).not.toBeNull();
  expect(options).not.toBeNull();
  expect(hotkeys).not.toBeNull();

  expect(Math.round(main!.frame.y)).toBeGreaterThanOrEqual(Math.round(controls!.frame.y));
  expect(options!.frame.y).toBeGreaterThanOrEqual(bottom(main!) - 1);
  expect(hotkeys!.frame.y).toBeGreaterThanOrEqual(bottom(options!) - 1);
  expect(Math.round(hotkeys!.frame.y)).toBeGreaterThan(Math.round(options!.frame.y));
  expect(Math.round(comps!.frame.y)).toBeGreaterThanOrEqual(Math.round(bottom(controls!)));

  for (const row of [main!, options!, hotkeys!]) {
    expect(row.frame.x).toBeGreaterThanOrEqual(controls!.frame.x - 1);
    expect(right(row)).toBeLessThanOrEqual(right(controls!) + 1);
    expect(bottom(row)).toBeLessThanOrEqual(bottom(controls!) + 1);
  }

  expect(app.texts("id:overlay-group-style").join(" ")).toContain("样式");
  expect(app.texts("id:overlay-group-source").join(" ")).toContain("阵容来源");
  expect(app.texts("id:overlay-group-switch").join(" ")).toContain("切换阵容");
  expect(app.texts("id:overlay-group-style").join(" ")).toContain("紧凑条");
  expect(app.texts("id:overlay-group-style").join(" ")).toContain("完整面板");
  expect(app.texts("id:overlay-group-source").join(" ")).toContain("强势阵容");
  expect(app.texts("id:overlay-group-source").join(" ")).toContain("我的收藏");
  expect(app.texts("id:overlay-group-switch").join(" ")).toContain("上一套");
  expect(app.texts("id:overlay-group-switch").join(" ")).toContain("下一套");
  expect(app.texts("id:overlay-count").join(" ")).toBe("第 1 / 共 3 套");

  for (const groupID of GROUP_IDS) {
    const group = findNode(tree, groupID);
    expect(group).not.toBeNull();
    expect(group!.frame.x).toBeGreaterThanOrEqual(options!.frame.x - 1);
    expect(right(group!)).toBeLessThanOrEqual(right(options!) + 1);
    expect(bottom(group!)).toBeLessThanOrEqual(bottom(options!) + 1);
    expect(group!.clipped).toBe(false);
  }

  expect(app.texts("id:overlay-hotkey-toggle").join(" ")).toContain("显示/隐藏");
  expect(app.texts("id:overlay-hotkey-next").join(" ")).toContain("下一套");
  for (const keyID of HOTKEY_IDS) {
    const hint = findNode(tree, keyID);
    expect(hint).not.toBeNull();
    expect(rowSpan(leafNodes(hint!))).toBeLessThanOrEqual(2);
    expect(hint!.frame.x).toBeGreaterThanOrEqual(hotkeys!.frame.x - 1);
    expect(right(hint!)).toBeLessThanOrEqual(right(hotkeys!) + 1);
    expect(bottom(hint!)).toBeLessThanOrEqual(bottom(hotkeys!) + 1);
  }

  await app.screenshot("tmp/round7/overlay-page-wide.png");
});

test("悬浮窗页面控制条：选项行控件等高、切套与样式即时生效", async () => {
  const app = await openPage();

  const heights = ["label:紧凑条", "label:完整面板", "label:强势阵容", "label:我的收藏", "label:上一套阵容", "label:下一套阵容"]
    .map((selector) => app.layout(selector))
    .map((box) => Math.round(box!.height));
  expect(new Set(heights).size).toBe(1);

  const controlsHeight = Math.round(findNode(app.layoutTree(), "overlay-controls")!.frame.height);

  await app.press("label:下一套阵容");
  await app.waitUntil(() => app.texts("id:overlay-count").join(" ") === "第 2 / 共 3 套");
  await app.press("label:上一套阵容");
  await app.waitUntil(() => app.texts("id:overlay-count").join(" ") === "第 1 / 共 3 套");

  await app.press("label:完整面板");
  await app.waitUntil(() => app.accessibility("label:完整面板")?.pressed === "true");
  expect(app.storage()["golden-cc.overlay-style"]).toBe("panel");
  expect(Math.round(findNode(app.layoutTree(), "overlay-controls")!.frame.height)).toBe(controlsHeight);

  await app.press("label:悬浮窗开关");
  await app.waitFor("关闭悬浮窗");
  expect(app.texts().join(" ")).toContain("对局悬浮窗");
});

test("悬浮窗页面控制条：最小窗口宽度下分组不越界、键帽仍单行", async () => {
  const app = await openPage();
  await app.setViewport(1024, 820);
  await app.waitUntil(() => {
    const grid = findNode(app.layoutTree(), "overlay-comps");
    return grid !== null && Math.round(grid.frame.width) < 800;
  });

  const tree = app.layoutTree();
  const controls = findNode(tree, "overlay-controls")!;
  const options = findNode(tree, "overlay-options-row")!;
  const hotkeys = findNode(tree, "overlay-hotkeys-row")!;

  expect(hotkeys.frame.y).toBeGreaterThanOrEqual(bottom(options) - 1);
  expect(bottom(hotkeys)).toBeLessThanOrEqual(bottom(controls) + 1);

  for (const groupID of GROUP_IDS) {
    const group = findNode(tree, groupID)!;
    expect(group.frame.x).toBeGreaterThanOrEqual(options.frame.x - 1);
    expect(right(group)).toBeLessThanOrEqual(right(options) + 1);
    expect(bottom(group)).toBeLessThanOrEqual(bottom(options) + 1);
    expect(group.clipped).toBe(false);
  }

  for (const keyID of HOTKEY_IDS) {
    const hint = findNode(tree, keyID)!;
    expect(rowSpan(leafNodes(hint))).toBeLessThanOrEqual(2);
    expect(right(hint)).toBeLessThanOrEqual(right(hotkeys) + 1);
    expect(bottom(hint)).toBeLessThanOrEqual(bottom(hotkeys) + 1);
    expect(hint.clipped).toBe(false);
  }

  await app.screenshot("tmp/round7/overlay-page-narrow.png");
});

test("悬浮窗页面：关闭再开启悬浮窗保持上次选中的阵容", async () => {
  const app = await openPage();
  await app.press("label:下一套阵容");
  await app.waitUntil(() => app.texts("id:overlay-count").join(" ") === "第 2 / 共 3 套");

  await app.press("label:悬浮窗开关");
  await app.waitFor("关闭悬浮窗");
  await app.press("label:悬浮窗开关");
  await app.waitFor("开启悬浮窗");
  expect(app.texts("id:overlay-count").join(" ")).toBe("第 2 / 共 3 套");

  await app.press("label:下一套阵容");
  await app.waitUntil(() => app.texts("id:overlay-count").join(" ") === "第 3 / 共 3 套");
  await app.press("label:悬浮窗开关");
  await app.waitFor("关闭悬浮窗");
  await app.press("label:悬浮窗开关");
  await app.waitFor("开启悬浮窗");
  expect(app.texts("id:overlay-count").join(" ")).toBe("第 3 / 共 3 套");
});
