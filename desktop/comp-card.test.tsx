import { expect, open, test, type LayoutTreeNode } from "nsh/test";

function findNode(nodes: LayoutTreeNode[], testID: string): LayoutTreeNode | null {
  for (const node of nodes) {
    if (node.testID === testID) return node;
    const hit = findNode(node.children ?? [], testID);
    if (hit) return hit;
  }
  return null;
}

function collect(nodes: LayoutTreeNode[], testID: string): LayoutTreeNode[] {
  const hits: LayoutTreeNode[] = [];
  for (const node of nodes) {
    if (node.testID === testID) hits.push(node);
    hits.push(...collect(node.children ?? [], testID));
  }
  return hits;
}

function descendants(node: LayoutTreeNode): LayoutTreeNode[] {
  const out: LayoutTreeNode[] = [];
  for (const child of node.children ?? []) {
    out.push(child);
    out.push(...descendants(child));
  }
  return out;
}

function within(inner: LayoutTreeNode["frame"], outer: LayoutTreeNode["frame"]): boolean {
  const pad = 0.5;
  return (
    inner.x >= outer.x - pad &&
    inner.y >= outer.y - pad &&
    inner.x + inner.width <= outer.x + outer.width + pad &&
    inner.y + inner.height <= outer.y + outer.height + pad
  );
}

const openOptions = { width: 1280, height: 900, platform: "windows" as const };

test("阵容卡片：480 宽与两列布局下 10 人 / 9 人阵容的头像与 +N 都在卡片框内", async () => {
  const app = await open("./CompCardHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.waitFor("国风95");
  await app.waitUntil(() => collect(app.layoutTree(), "comp-card").length === 3);

  const tree = app.layoutTree();
  const cards = collect(tree, "comp-card");
  const scene480 = findNode(tree, "scene-480");
  const sceneTwoCol = findNode(tree, "scene-two-col");
  expect(cards).toHaveLength(3);
  expect(scene480).not.toBeNull();
  expect(sceneTwoCol).not.toBeNull();

  const narrow = cards.filter((card) => card.frame.y < sceneTwoCol!.frame.y);
  const wide = cards.filter((card) => card.frame.y >= sceneTwoCol!.frame.y);
  expect(narrow).toHaveLength(1);
  expect(wide).toHaveLength(2);

  expect(Math.round(narrow[0]!.frame.width)).toBe(480);
  expect(Math.round(wide[0]!.frame.width)).toBe(Math.round(wide[1]!.frame.width));
  expect(wide[0]!.frame.width).toBeGreaterThanOrEqual(480);
  expect(Math.round(wide[0]!.frame.y)).toBe(Math.round(wide[1]!.frame.y));
  expect(Math.round(narrow[0]!.frame.x)).toBe(Math.round(scene480!.frame.x));
  expect(wide[0]!.frame.x + wide[0]!.frame.width).toBeLessThanOrEqual(sceneTwoCol!.frame.x + sceneTwoCol!.frame.width + 0.5);
  expect(wide[1]!.frame.x + wide[1]!.frame.width).toBeLessThanOrEqual(sceneTwoCol!.frame.x + sceneTwoCol!.frame.width + 0.5);

  for (const card of cards) {
    expect(card.clipped).toBe(false);
    const inner = descendants(card);
    const images = inner.filter((node) => node.type === "image");
    const more = inner.filter((node) => node.testID === "comp-more");
    const traits = inner.filter((node) => node.testID === "comp-traits");
    expect(images.length).toBeGreaterThan(10);
    expect(more).toHaveLength(1);
    expect(traits).toHaveLength(1);

    for (const node of images) {
      expect(within(node.frame, card.frame)).toBe(true);
      expect(node.clipped).toBe(false);
    }
    for (const node of more) {
      expect(within(node.frame, card.frame)).toBe(true);
      expect(node.clipped).toBe(false);
    }
    for (const node of traits) {
      expect(within(node.frame, card.frame)).toBe(true);
      expect(node.clipped).toBe(false);
    }
    for (const node of inner) {
      expect(within(node.frame, card.frame)).toBe(true);
      expect(node.clipped).toBe(false);
    }
  }
});

test("阵容卡片：头像行只放宽度预算内的头像，+N 占位块与头像同宽同高", async () => {
  const app = await open("./CompCardHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.waitFor("国风95");
  await app.waitUntil(() => collect(app.layoutTree(), "comp-card").length === 3);

  const tree = app.layoutTree();
  const cards = collect(tree, "comp-card");
  expect(app.texts().join(" ")).toContain("10 名英雄");
  expect(app.texts().join(" ")).toContain("9 名英雄");

  for (const card of cards) {
    const inner = descendants(card);
    const row = inner.find((node) => node.testID === "comp-heroes");
    expect(row).toBeDefined();
    const contentWidth = card.frame.width - 2 * 16;
    const portraits = descendants(row!).filter((node) => node.type === "image" && node.frame.height > 30);
    const more = descendants(row!).find((node) => node.testID === "comp-more");
    expect(portraits).toHaveLength(6);
    expect(more).toBeDefined();
    expect(Math.round(more!.frame.width)).toBe(56);
    expect(Math.round(more!.frame.height)).toBe(65);
    expect(Math.round(row!.frame.height)).toBe(65);
    expect(more!.frame.y + more!.frame.height).toBeLessThanOrEqual(row!.frame.y + row!.frame.height + 0.5);

    const last = portraits[portraits.length - 1]!;
    const rowLeft = row!.frame.x;
    expect(more!.frame.x - (last.frame.x + last.frame.width)).toBeGreaterThanOrEqual(5);
    expect(more!.frame.x + more!.frame.width - rowLeft).toBeLessThanOrEqual(contentWidth);
  }

  expect(app.texts("id:comp-more")).toEqual(["+4", "+3", "+4"]);
});
