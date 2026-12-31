import { expect, open, test, type LayoutTreeNode } from "nsh/test";
import { openOptions } from "./test-fixtures";

function countType(nodes: LayoutTreeNode[], type: string): number {
  return nodes.reduce(
    (sum, node) => sum + (node.type === type ? 1 : 0) + countType(node.children ?? [], type),
    0,
  );
}

test("悬浮窗页面：预览显示强势阵容棋盘与英雄图标", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("悬浮窗");
  await app.waitFor("强势阵容");
  await app.waitFor("琴女17");
  await app.waitUntil(() => countType(app.layoutTree(), "image") > 3);

  await app.press("label:悬浮窗开关");
  await app.waitFor("琴女17");
  expect(app.texts().join(" ")).toContain("悬浮窗");
});

test("悬浮窗：下一套与上一套轮换阵容并换站位", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("琴女17");

  await app.press("label:下一套阵容");
  await app.waitFor("6护卫");
  const urls = app.requests().map((item) => item.url);
  expect(urls.some((url) => url.includes("/comp/126?"))).toBe(true);

  await app.press("label:下一套阵容");
  await app.waitFor("未定级样本");

  await app.press("label:下一套阵容");
  await app.waitFor("琴女17");

  await app.press("label:上一套阵容");
  await app.waitFor("未定级样本");
});

test("悬浮窗：收藏来源显示收藏阵容并可切回强势", async () => {
  const storage = {
    "golden-cc.favorites.v1": JSON.stringify({
      comps: [{ compId: "126", gameVersion: "19.2d", name: "6护卫" }],
      official: [],
    }),
  };
  const app = await open("./OverlayHarness.tsx", { ...openOptions, storage });
  await app.waitFor("琴女17");

  await app.press("label:我的收藏");
  await app.waitFor("6护卫");

  await app.press("label:强势阵容");
  await app.waitFor("琴女17");
});

test("悬浮窗：收藏为空时显示空态", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("label:我的收藏");
  await app.waitFor("还没有收藏阵容");
});

test("悬浮窗页面截图", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.waitUntil(() => countType(app.layoutTree(), "image") > 3);
  await app.screenshot("tmp/overlay-page.png");
});
