import { expect, open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";
import { tftNetwork } from "./tft-network";

const JCC_PLAY = "1.36/8|0.26/8|31.04/8|12.34/8|100.00/8|—";
const JCC_PICK = "1.36/8|3.10/8|0.26/8|0.00/8|—";

test("出场率格式：金铲铲 X.XX/8、云顶 X.X%，刻度按平台换算", async () => {
  const app = await open("./RateFormatHarness.tsx", { width: 900, height: 600, platform: "windows" });
  await app.waitFor("role:button[切到云顶]");
  await app.waitUntil(() => app.texts("id:pick").length > 0, { timeout: 10000 });

  expect(app.texts("id:platform").join("")).toBe("jcc");
  expect(app.texts("id:pick")).toEqual([JCC_PICK]);
  expect(app.texts("id:play")).toEqual([JCC_PLAY]);
  expect(app.texts("id:meter")).toEqual(["50|100|100|100|nil"]);

  await app.press("role:button[切到云顶]");
  await app.waitUntil(() => app.texts("id:platform").join("") === "tft", { timeout: 10000 });
  expect(app.texts("id:pick")).toEqual([JCC_PICK]);
  expect(app.texts("id:play")).toEqual(["1.4%|0.3%|31.0%|12.3%|100.0%|—"]);
  expect(app.texts("id:meter")).toEqual(["4|8|31.04|100|nil"]);

  await app.press("role:button[切到金铲铲]");
  await app.waitUntil(() => app.texts("id:platform").join("") === "jcc", { timeout: 10000 });
  expect(app.texts("id:play")).toEqual([JCC_PLAY]);
  expect(app.texts("id:meter")).toEqual(["50|100|100|100|nil"]);
});

test("出场率：金铲铲排行与详情形如 X.XX/8，前四率与登顶率仍是百分数", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  const list = app.texts().join("\n");
  expect(list).toContain("0.26/8");
  expect(list).toContain("60.7%");
  expect(list).toContain("42.3%");

  await app.press("role:button[查看琴女17]");
  await app.waitFor("平均排名");
  const detail = app.texts().join("\n");
  expect(detail).toContain("0.26/8");
  expect(detail).toContain("60.7%");
  expect(detail).toContain("42.3%");
});

test("数据检索：金铲铲 explorer 的出场率按 ×8 换算后显示 X.XX/8", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[数据检索]");
  await app.waitFor("检索条件");
  await app.waitFor("label:选择英雄", { timeout: 15000 });
  await app.wait(400);
  await app.press("label:选择英雄");
  await app.waitFor("娑娜", { timeout: 15000 });
  await app.wait(200);
  await app.press("娑娜");
  await app.keyboard.press("escape");
  await app.waitFor("已选 1 项 · 多条件为「同时满足」", { timeout: 10000 });
  await app.press("role:button[开始检索]");
  await app.waitFor("命中阵容");
  await app.waitFor("1 套");
  const texts = app.texts().join("\n");
  expect(texts).toContain("2.08/8");
  expect(texts).toContain("60.7%");
});

test("出场率：云顶保持百分数，comp_rate 0.5% 显示 0.5% 而不是 /8", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...tftNetwork() },
    storage: { "golden-cc.platform": "tft" },
  });
  await app.waitFor("阵容排行");
  await app.waitUntil(() => app.texts().some((text) => text.includes("烬 · 8级D牌")), { timeout: 30000 });
  const texts = app.texts().join("\n");
  expect(texts).toContain("0.5%");
  expect(texts).not.toContain("0.50/8");
  expect(texts).not.toContain("/8");
});
