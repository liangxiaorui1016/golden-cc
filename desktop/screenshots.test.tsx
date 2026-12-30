/** 真实网络截图验收：浅色/深色下 阵容排行、阵容详情、英雄资料库、官方阵容详情。 */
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
  await app.waitFor("dataj 羁绊统计 · 共 97 条 · 按均排/前四/登顶/出场/样本排序", { timeout: 30000 });
  await app.wait(2000);
  await app.screenshot(`shots/stats-trait-${colorScheme}.png`);

  await app.press("role:button[官方阵容库]");
  await app.waitFor("【爵士拼多多-金克丝】3爵士乐3离子火花2大触打击乐", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/official-list-${colorScheme}.png`);

  await app.press("role:button[查看【爵士拼多多-金克丝】3爵士乐3离子火花2大触打击乐]");
  await app.waitFor("阶段站位", { timeout: 30000 });
  await app.waitFor("运营攻略", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/official-detail-${colorScheme}.png`);
}

test("live screenshots: light", async () => {
  await capture("light");
}, 90000);

test("live screenshots: dark", async () => {
  await capture("dark");
}, 90000);
