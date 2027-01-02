import { expect, open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";

const COMMENT_A = "卡片间距偏大，标题字号可以再小一档";
const COMMENT_B = "这里图标和文字没有对齐";

interface Frame {
  x: number;
  y: number;
  width: number;
  height: number;
}

function near(a: number, b: number, tol = 2): boolean {
  return Math.abs(a - b) <= tol;
}

function middle(f: Frame): { x: number; y: number } {
  return { x: Math.round(f.x + f.width / 2), y: Math.round(f.y + f.height / 2) };
}

async function enableDebug(app: Awaited<ReturnType<typeof open>>) {
  await app.press("id:debug-toggle");
  await app.waitUntil(() => app.storage()["debug-annotate"] === "on");
  await app.waitFor("id:debug-menu");
}

async function disableDebug(app: Awaited<ReturnType<typeof open>>) {
  await app.press("id:debug-toggle");
  await app.waitUntil(() => !("debug-annotate" in app.storage()));
}

test("Debug 框选：默认关闭无痕、开启无面板、debug 开着能切页", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  expect(app.count("id:debug-toggle")).toBe(1);
  expect(app.count("id:debug-menu")).toBe(0);
  expect(app.count("id:debug-panel")).toBe(0);
  expect(app.count("id:debug-box-0")).toBe(0);
  expect(app.count("id:debug-pin-0")).toBe(0);
  expect(app.texts().some((t) => t.includes("Debug 批注") || t.includes("当前界面"))).toBe(false);
  await enableDebug(app);
  expect(app.count("id:debug-menu")).toBe(1);
  expect(app.count("id:debug-panel")).toBe(0);
  expect(app.texts().some((t) => t.includes("当前界面") || t.includes("Debug 批注："))).toBe(false);
  await app.press("role:button[设置]");
  await app.waitFor("外观");
  expect(app.count("id:debug-box-0")).toBe(0);
  await disableDebug(app);
  await app.waitUntil(() => app.count("id:debug-menu") === 0);
});

test("Debug 框选：拖框弹窗、保存成框与图钉、第二条、状态切换与 Markdown", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await enableDebug(app);
  const card = app.layout("text:琴女17") as Frame;
  const p1 = middle(card);
  await app.hover("text:琴女17");
  await app.drag("text:琴女17", { x: 200, y: 100 });
  await app.waitFor("id:debug-dialog-title");
  const title1 = app.texts("id:debug-dialog-title")[0] ?? "";
  expect(title1.includes(`${p1.x}, ${p1.y}`) && title1.includes("200×100")).toBe(true);
  await app.type("id:debug-comment-input", COMMENT_A);
  await app.press("id:debug-save");
  await app.waitUntil(() => app.count("id:debug-box-0") === 1);
  const box0 = app.layout("id:debug-box-0") as Frame;
  expect(near(box0.x, p1.x) && near(box0.y, p1.y) && near(box0.width, 200) && near(box0.height, 2)).toBe(true);
  const side0 = app.layout("id:debug-box-0-side") as Frame;
  expect(near(side0.x, p1.x) && near(side0.y, p1.y) && near(side0.height, 100)).toBe(true);
  const pin0 = app.layout("id:debug-pin-0") as Frame;
  expect(near(pin0.x, p1.x - 11) && near(pin0.y, p1.y - 11)).toBe(true);
  expect(near(pin0.width, 22) && near(pin0.height, 22)).toBe(true);
  const p2 = middle(box0);
  await app.hover("id:debug-box-0");
  await app.drag("id:debug-box-0", { x: 150, y: 80 });
  await app.waitFor("id:debug-dialog-title");
  const title2 = app.texts("id:debug-dialog-title")[0] ?? "";
  expect(title2.includes(`${p2.x}, ${p2.y}`) && title2.includes("150×80")).toBe(true);
  await app.type("id:debug-comment-input", COMMENT_B);
  await app.press("id:debug-save");
  await app.waitUntil(() => app.count("id:debug-box-1") === 1);
  const box1 = app.layout("id:debug-box-1") as Frame;
  expect(near(box1.x, p2.x) && near(box1.y, p2.y) && near(box1.width, 150)).toBe(true);
  const side1 = app.layout("id:debug-box-1-side") as Frame;
  expect(near(side1.height, 80)).toBe(true);
  const saved = app.storage()["debug-annotations"] ?? "";
  expect(saved.includes(COMMENT_A) && saved.includes(COMMENT_B)).toBe(true);
  await app.press("id:debug-pin-0");
  await app.waitUntil(() => (app.storage()["debug-annotations"] ?? "").includes('"status":"done"'));
  await app.press("id:debug-menu");
  await app.waitFor("id:debug-menu-list");
  await app.press("id:debug-show-markdown");
  await app.waitFor("id:debug-markdown");
  const md = app.texts("id:debug-markdown")[0] ?? "";
  expect(md.includes("## 界面：阵容排行（comps）")).toBe(true);
  expect(md.includes("### 批注 1")).toBe(true);
  expect(md.includes(`- 区域：(${p1.x}, ${p1.y}) 尺寸 200×100`)).toBe(true);
  expect(md.includes(COMMENT_A) && md.includes(COMMENT_B)).toBe(true);
  await app.press("text:关闭");
  await app.waitUntil(() => app.count("id:debug-markdown") === 0);
  await app.press("id:debug-menu");
  await app.waitFor("id:debug-menu-list");
  await app.press("id:debug-clear");
  await app.waitFor("text:清空当前界面的批注？");
  await app.press("id:debug-clear-confirm");
  await app.waitUntil(() => !("debug-annotations" in app.storage()));
  await disableDebug(app);
  await app.waitUntil(() => app.count("id:debug-box-0") === 0);
  await app.waitUntil(() => app.count("id:debug-pin-0") === 0);
});

test("Debug 框选：小于 6px 不弹窗、菜单清空当前界面、关闭后消失", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await enableDebug(app);
  await app.hover("id:titlebar-space");
  await app.drag("id:titlebar-space", { x: 4, y: 0 });
  await app.wait(300);
  expect(app.count("id:debug-dialog-title")).toBe(0);
  expect(app.count("id:debug-box-0")).toBe(0);
  const card = app.layout("text:琴女17") as Frame;
  const p1 = middle(card);
  await app.hover("text:琴女17");
  await app.drag("text:琴女17", { x: 200, y: 100 });
  await app.waitFor("id:debug-dialog-title");
  await app.press("id:debug-save");
  await app.waitUntil(() => app.count("id:debug-box-0") === 1);
  const box0 = app.layout("id:debug-box-0") as Frame;
  expect(near(box0.x, p1.x) && near(box0.width, 200) && near(box0.height, 2)).toBe(true);
  await app.press("id:debug-menu");
  await app.waitFor("id:debug-menu-list");
  await app.press("id:debug-clear");
  await app.waitFor("text:清空当前界面的批注？");
  await app.press("id:debug-clear-confirm");
  await app.waitUntil(() => !("debug-annotations" in app.storage()));
  await app.waitUntil(() => app.count("id:debug-box-0") === 0);
  await disableDebug(app);
  await app.waitUntil(() => app.count("id:debug-pin-0") === 0);
  expect(app.count("id:debug-menu")).toBe(0);
});

test("Debug 框选：真窗口截图（关/拖动中/弹窗/双框图钉）", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.wait(300);
  await app.screenshot("tmp/shots/debug/1-debug-off.png");
  await enableDebug(app);
  await app.hover("text:琴女17");
  await app.dragAndHold("text:琴女17", { x: 260, y: 140 });
  await app.wait(700);
  await app.screenshot("tmp/shots/debug/2-dragging.png");
  await app.drop();
  await app.waitFor("id:debug-dialog-title");
  await app.type("id:debug-comment-input", COMMENT_A);
  await app.wait(400);
  await app.screenshot("tmp/shots/debug/3-dialog.png");
  await app.press("id:debug-save");
  await app.waitUntil(() => app.count("id:debug-box-0") === 1);
  await app.hover("id:debug-box-0");
  await app.drag("id:debug-box-0", { x: 150, y: 90 });
  await app.waitFor("id:debug-dialog-title");
  await app.type("id:debug-comment-input", COMMENT_B);
  await app.press("id:debug-save");
  await app.waitUntil(() => app.count("id:debug-box-1") === 1);
  await app.wait(600);
  await app.screenshot("tmp/shots/debug/4-boxes.png");
  await app.press("id:debug-menu");
  await app.waitFor("id:debug-menu-list");
  await app.press("id:debug-clear");
  await app.waitFor("text:清空当前界面的批注？");
  await app.press("id:debug-clear-confirm");
  await app.waitUntil(() => !("debug-annotations" in app.storage()));
  await disableDebug(app);
});
