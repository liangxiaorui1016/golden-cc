import { expect, test } from "nsh/test";
import {
  buildIndexMarkdown,
  buildScreenMarkdown,
  circled,
  elementLines,
  flattenNodes,
  type Annotation,
  type CaptureMeta,
  type FlatNode,
  type TextSlot,
  type TreeNode,
} from "./src/debug/export-shared";

const META: CaptureMeta = { hash: "abc1234", branch: "lane/debug-annotate", display: "2027-01-02 12:05" };

const BOX: Annotation = {
  id: "comps-1",
  screen: "comps",
  screenTitle: "阵容排行",
  x: 480,
  y: 264,
  w: 380,
  h: 150,
  comment: "卡片间距太大",
  status: "open",
  createdAt: "2027-01-02T12:00:00.000Z",
};

const TREE: TreeNode[] = [
  {
    type: "view",
    testID: null,
    frame: { x: 0, y: 0, width: 1280, height: 820 },
    hidden: false,
    clipped: false,
    children: [
      {
        type: "view",
        testID: "comp-card",
        frame: { x: 248, y: 240, width: 800, height: 220 },
        hidden: false,
        clipped: false,
        children: [
          { type: "text", testID: null, frame: { x: 305, y: 252, width: 351, height: 24 }, hidden: false, clipped: false, children: [] },
          { type: "text", testID: null, frame: { x: 305, y: 278, width: 351, height: 16 }, hidden: false, clipped: false, children: [] },
          { type: "view", testID: "comp-heroes", frame: { x: 305, y: 300, width: 351, height: 40 }, hidden: false, clipped: false, children: [] },
          { type: "text", testID: null, frame: { x: 667, y: 266, width: 52, height: 32 }, hidden: false, clipped: false, children: [] },
        ],
      },
      {
        type: "view",
        testID: "debug-pin-0",
        frame: { x: 469, y: 253, width: 22, height: 22 },
        hidden: false,
        clipped: false,
        children: [{ type: "text", testID: null, frame: { x: 475, y: 258, width: 10, height: 12 }, hidden: false, clipped: false, children: [] }],
      },
    ],
  },
];

const TEXTS = ["琴女17", "2 名英雄 · 4,471 场", "3.70", "N1"];

test("导出文档：框内元素含 text 内容与 view testID，debug 节点被过滤", async () => {
  const views: FlatNode[] = [];
  const slots: TextSlot[] = [];
  flattenNodes(TREE, views, slots);
  expect(views.length).toBe(4);
  expect(slots.length).toBe(4);
  expect(views.some((v) => v.debug && v.testID === "debug-pin-0")).toBe(true);
  const pinText = slots.find((s) => s.debug);
  expect(pinText?.index).toBe(3);

  const md = buildScreenMarkdown([BOX], TREE, TEXTS, META);
  expect(md.includes("# 阵容排行（comps）· 1 条批注")).toBe(true);
  expect(md.includes("代码版本：abc1234 · 导出时间：2027-01-02 12:05")).toBe(true);
  expect(md.includes("## ① 待处理")).toBe(true);
  expect(md.includes("- 区域：(480, 264) 尺寸 380×150")).toBe(true);
  expect(md.includes("- 框内元素：")).toBe(true);
  expect(md.includes("text「琴女17」")).toBe(true);
  expect(md.includes("text「2 名英雄 · 4,471 场」")).toBe(true);
  expect(md.includes("text「3.70」")).toBe(true);
  expect(md.includes("view testID=comp-card（子元素 4 个）")).toBe(true);
  expect(md.includes("view testID=comp-heroes（子元素 0 个）")).toBe(true);
  expect(md.includes("N1")).toBe(false);
  expect(md.includes("debug-pin")).toBe(false);
  expect(md.includes("- 评语：卡片间距太大")).toBe(true);
}, 30000);

test("导出文档：texts 数量不齐时不猜内容，仍列出带 testID 的 view", async () => {
  const views: FlatNode[] = [];
  const slots: TextSlot[] = [];
  flattenNodes(TREE, views, slots);
  const md = buildScreenMarkdown([BOX], TREE, ["对不上的一条"], META);
  expect(md.includes("view testID=comp-card（子元素 4 个）")).toBe(true);
  expect(md.includes("text「")).toBe(false);
  const lines = elementLines(views, slots, ["对不上的一条"], BOX);
  expect(lines.every((l) => !l.includes("琴女17"))).toBe(true);
  expect(lines.some((l) => l.includes("testID=comp-card"))).toBe(true);
  expect(lines.some((l) => l.includes("debug"))).toBe(false);
}, 30000);

test("导出目录：index.md 含版本、汇总、界面表格与跳过列表", async () => {
  const indexMd = buildIndexMarkdown(
    [{ title: "阵容排行", screen: "comps", png: "comps.png", md: "comps.md", count: 1 }],
    { total: 2, open: 1, done: 1 },
    META,
    ["阵容详情（comp）"],
  );
  expect(indexMd.includes("# 批注导出 · 2027-01-02 12:05")).toBe(true);
  expect(indexMd.includes("代码版本：abc1234（lane/debug-annotate）")).toBe(true);
  expect(indexMd.includes("共 2 条批注：1 待处理 / 1 已完成")).toBe(true);
  expect(indexMd.includes("| 阵容排行（comps） | comps.png | comps.md | 1 |")).toBe(true);
  expect(indexMd.includes("未导出界面（无法还原路由）：阵容详情（comp）")).toBe(true);
  expect(circled(21)).toBe("(21)");
}, 30000);
