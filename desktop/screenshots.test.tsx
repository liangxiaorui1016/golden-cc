/** 真实网络截图验收：浅色/深色下 阵容排行、阵容详情、资料库、推荐阵容、总览、检索与公告。 */
import { open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";

const live = { ...openOptions, network: "live" as const };

async function capture(colorScheme: "light" | "dark") {
  const app = await open("./App.tsx", { ...live, colorScheme });
  await app.waitFor("琴女17", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/comp-list-${colorScheme}.png`);

  await app.press("role:button[查看琴女17]");
  await app.waitFor("站位棋盘", { timeout: 30000 });
  await app.waitFor("名次分布", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/comp-detail-${colorScheme}.png`);

  await app.press("label:返回阵容排行");
  await app.waitFor("琴女17", { timeout: 30000 });
  await app.press("role:button[英雄]");
  await app.waitFor("资料库 · 棋子", { timeout: 30000 });
  await app.waitFor("洛", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/stats-hero-${colorScheme}.png`);

  await app.press("role:button[羁绊]");
  await app.waitFor("资料库 · 羁绊", { timeout: 30000 });
  await app.waitFor("共 97 条", { timeout: 30000 });
  await app.wait(2000);
  await app.screenshot(`shots/stats-trait-${colorScheme}.png`);

  await app.press("role:button[推荐阵容]");
  await app.waitFor("【爵士拼多多-金克丝】3爵士乐3离子火花2大触打击乐", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/official-list-${colorScheme}.png`);

  await app.press("role:button[查看【爵士拼多多-金克丝】3爵士乐3离子火花2大触打击乐]");
  await app.waitFor("阶段站位", { timeout: 30000 });
  await app.waitFor("运营攻略", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/official-detail-${colorScheme}.png`);

  await app.press("role:button[总览]");
  await app.waitFor("当前版本强势阵容", { timeout: 30000 });
  await app.waitFor("资料榜单", { timeout: 30000 });
  await app.waitFor("最新公告", { timeout: 30000 });
  // 资料榜单的四个 Panel 只有在四项统计都返回后才渲染；等它们出现再截图，避免截到“—”占位。
  await app.waitUntil(() => app.texts().filter((text) => text === "按出场率").length >= 4, { timeout: 30000 });
  await app.wait(4000);
  await app.screenshot(`shots/home-${colorScheme}.png`);

  await app.press("role:button[数据检索]");
  await app.waitFor("按手牌反查阵容", { timeout: 30000 });
  await app.waitFor("检索条件", { timeout: 30000 });
  await app.waitFor("选择英雄（可多选）…", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/explorer-${colorScheme}.png`);

  await app.press("role:button[公告]");
  await app.waitFor("版本与活动", { timeout: 30000 });
  await app.wait(4000);
  await app.screenshot(`shots/news-${colorScheme}.png`);
}

test("live screenshots: light", async () => {
  await capture("light");
}, 180000);

test("live screenshots: dark", async () => {
  await capture("dark");
}, 180000);
