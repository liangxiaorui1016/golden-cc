/** 真实网络截图验收：浅色/深色下 阵容排行、阵容详情、资料库（含悬浮与详情）、推荐阵容、总览、检索与公告；另用桩数据截个人数据页。 */
import { open, test, type AccessibilityNode } from "nsh/test";
import { openOptions } from "./test-fixtures";
import { changesOpenOptions } from "./changes-fixtures";

const live = { ...openOptions, network: "live" as const };

function findHexLabel(node: AccessibilityNode | null): string | null {
  if (!node) return null;
  if (node.label && node.label.startsWith("查看海克斯")) return node.label;
  for (const child of node.children) {
    const found = findHexLabel(child);
    if (found) return found;
  }
  return null;
}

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
  await app.waitFor("主唱", { timeout: 30000 });
  await app.wait(2000);
  await app.screenshot(`shots/stats-trait-${colorScheme}.png`);
  await app.type("label:搜索羁绊", "主唱");
  await app.waitFor("主唱", { timeout: 30000 });

  await app.press("role:button[查看主唱] >> nth=0");
  await app.waitFor("激活档位", { timeout: 30000 });
  await app.waitFor("所属英雄", { timeout: 30000 });
  await app.wait(2000);
  await app.screenshot(`shots/stats-trait-detail-${colorScheme}.png`);
  await app.press("label:返回羁绊列表");
  await app.waitFor("资料库 · 羁绊", { timeout: 30000 });
  await app.clear("label:搜索羁绊");

  await app.press("role:button[装备]");
  await app.waitFor("资料库 · 成装", { timeout: 30000 });
  await app.type("label:搜索装备", "石像鬼石板甲");
  await app.waitFor("石像鬼石板甲", { timeout: 30000 });
  await app.hover("label:预览石像鬼石板甲 >> nth=0");
  await app.wait(1200);
  await app.screenshot(`shots/stats-equip-hover-${colorScheme}.png`);
  await app.press("role:button[查看石像鬼石板甲] >> nth=0");
  await app.waitFor("合成路径", { timeout: 30000 });
  await app.waitFor("推荐英雄", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/stats-equip-detail-${colorScheme}.png`);
  await app.press("label:返回装备列表");
  await app.waitFor("资料库 · 成装", { timeout: 30000 });
  await app.clear("label:搜索装备");

  await app.press("role:button[海克斯]");
  await app.waitFor("资料库 · 强化符文", { timeout: 30000 });
  await app.type("label:搜索海克斯", "四喜临门");
  await app.waitFor("四喜临门", { timeout: 30000 });
  await app.press("role:button[查看四喜临门] >> nth=0");
  await app.waitFor("适用阶段", { timeout: 30000 });
  await app.waitFor("强化等级 2", { timeout: 30000 });
  await app.wait(2000);
  await app.screenshot(`shots/stats-hex-detail-${colorScheme}.png`);
  await app.press("label:返回海克斯列表");
  await app.waitFor("资料库 · 强化符文", { timeout: 30000 });
  await app.clear("label:搜索海克斯");

  await app.press("role:button[推荐阵容]");
  await app.waitFor("【爵士拼多多-金克丝】3爵士乐3离子火花2大触打击乐", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/official-list-${colorScheme}.png`);

  await app.press("role:button[查看【爵士拼多多-金克丝】3爵士乐3离子火花2大触打击乐]");
  await app.waitFor("阶段站位", { timeout: 30000 });
  await app.waitFor("运营攻略", { timeout: 30000 });
  await app.wait(2500);
  await app.screenshot(`shots/official-detail-${colorScheme}.png`);

  // 海克斯推荐：悬浮介绍 + 点击进入详情再返回。
  const hexLabel = findHexLabel(app.accessibility());
  if (hexLabel) {
    await app.hover(`label:${hexLabel}`);
    await app.wait(1200);
    await app.screenshot(`shots/official-hex-hover-${colorScheme}.png`);
    await app.press(`label:${hexLabel}`);
    await app.waitFor("适用阶段", { timeout: 30000 });
    await app.wait(2000);
    await app.screenshot(`shots/hex-detail-${colorScheme}.png`);
    await app.press("label:返回推荐阵容");
    await app.waitFor("阶段站位", { timeout: 30000 });
  }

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

  await app.press("role:button[Skills]");
  await app.waitFor("AI Skills", { timeout: 30000 });
  await app.wait(1500);
  await app.screenshot(`shots/ai-skills-${colorScheme}.png`);

  await app.press("role:button[MCP]");
  await app.waitFor("jcc MCP", { timeout: 30000 });
  await app.wait(1500);
  await app.screenshot(`shots/ai-mcp-${colorScheme}.png`);

  await app.press("role:button[关于]");
  await app.waitFor("功能一览", { timeout: 30000 });
  await app.wait(1500);
  await app.screenshot(`shots/about-${colorScheme}.png`);

  await app.hover("label:收起侧边栏");
  await app.wait(400);
  await app.screenshot(`shots/titlebar-logo-hover-${colorScheme}.png`);
  await app.press("label:收起侧边栏");
  await app.wait(600);
  await app.screenshot(`shots/sidebar-collapsed-${colorScheme}.png`);
  await app.press("label:展开侧边栏");
  await app.wait(600);
}

test("live screenshots: light", async () => {
  await capture("light");
}, 180000);

test("live screenshots: dark", async () => {
  await capture("dark");
}, 180000);

test("profile screenshots (stub data): light and dark", async () => {
  for (const colorScheme of ["light", "dark"] as const) {
    const app = await open("./App.tsx", { ...openOptions, colorScheme });
    await app.waitFor("琴女17");
    await app.press("label:登录");
    await app.waitFor("微信扫码登录");
    await app.wait(500);
    await app.screenshot(`shots/profile-login-${colorScheme}.png`);
    await app.press("role:button[微信扫码登录]");
    await app.waitFor("测试玩家", { timeout: 15000 });
    await app.waitFor("名次分布", { timeout: 15000 });
    await app.wait(2000);
    await app.screenshot(`shots/profile-${colorScheme}.png`);
  }
}, 120000);

test("narrow window screenshots (1024): comp detail, equip detail and home", async () => {
  for (const colorScheme of ["light", "dark"] as const) {
    const app = await open("./App.tsx", { ...openOptions, width: 1024, height: 680, colorScheme });
    await app.waitFor("琴女17");
    await app.press("role:button[查看琴女17]");
    await app.waitFor("名次分布", { timeout: 15000 });
    await app.wait(1200);
    await app.screenshot(`shots/comp-detail-1024-${colorScheme}.png`);
    await app.press("label:返回阵容排行");
    await app.waitFor("琴女17");
    await app.press("role:button[装备]");
    await app.waitFor("资料库 · 成装");
    await app.waitFor("蓝霸符");
    await app.press("role:button[查看蓝霸符] >> nth=0");
    await app.waitFor("推荐英雄");
    await app.waitFor("合成路径", { timeout: 15000 });
    await app.wait(1200);
    await app.screenshot(`shots/stats-equip-detail-1024-${colorScheme}.png`);
    await app.press("role:button[总览]");
    await app.waitFor("当前版本强势阵容");
    await app.waitUntil(() => app.texts().filter((text) => text === "按出场率").length >= 4, { timeout: 20000 });
    await app.wait(2500);
    await app.screenshot(`shots/home-1024-${colorScheme}.png`);
  }
}, 120000);

test("hover screenshots (stub data): comp card and quick entry", async () => {
  const app = await open("./App.tsx", { ...openOptions, colorScheme: "light" });
  await app.waitFor("琴女17");
  await app.hover("label:查看琴女17 >> nth=0");
  await app.wait(400);
  await app.screenshot("shots/comp-card-hover-light.png");
  await app.press("role:button[总览]");
  await app.waitFor("当前版本强势阵容");
  await app.waitFor("资料榜单");
  await app.hover("label:打开数据检索");
  await app.wait(400);
  await app.screenshot("shots/quick-tile-hover-light.png");
}, 60000);

test("odds screenshots (stub data): light and dark", async () => {
  for (const colorScheme of ["light", "dark"] as const) {
    const app = await open("./App.tsx", { ...openOptions, colorScheme });
    await app.waitFor("琴女17");
    await app.press("role:button[概率计算器]");
    await app.waitFor("抽卡概率计算器", { timeout: 15000 });
    await app.waitFor("当前商店至少出 1 张");
    await app.wait(800);
    await app.screenshot(`shots/odds-${colorScheme}.png`);
  }
}, 60000);

test("version changes screenshots (stub data): light and dark", async () => {
  for (const colorScheme of ["light", "dark"] as const) {
    const app = await open("./App.tsx", { ...changesOpenOptions, colorScheme });
    await app.waitFor("阵容排行");
    await app.press("role:button[版本变动]");
    await app.waitUntil(() => app.texts().some((text) => text.startsWith("19.19.3 → 19.19.4")));
    await app.waitFor("安妮");
    await app.waitFor("待确认");
    await app.wait(800);
    await app.screenshot(`shots/version-changes-${colorScheme}.png`);
    await app.press("label:查看安妮的变动");
    await app.waitFor("关闭");
    await app.wait(500);
    await app.screenshot(`shots/version-changes-detail-${colorScheme}.png`);
  }
}, 60000);

test("live screenshots: version changes (light/dark)", async () => {
  for (const colorScheme of ["light", "dark"] as const) {
    const app = await open("./App.tsx", { ...live, colorScheme });
    await app.waitFor("琴女17", { timeout: 30000 });
    await app.press("role:button[版本变动]");
    await app.waitFor("两个版本的差异", { timeout: 30000 });
    await app.waitFor("全部类别", { timeout: 30000 });
    await app.waitUntil(
      () => app.texts().some((text) => text === "增强" || text === "削弱" || text === "方向待确认"),
      { timeout: 30000 },
    );
    await app.wait(2000);
    await app.screenshot(`shots/version-changes-live-${colorScheme}.png`);
    await app.press("label:查看安妮的变动");
    await app.waitFor("关闭", { timeout: 10000 });
    await app.wait(600);
    await app.screenshot(`shots/version-changes-live-detail-${colorScheme}.png`);
    await app.press("关闭");
    await app.waitFor("关闭", { state: "gone" });
    await app.press("label:筛选类别");
    await app.waitFor("装备类别");
    await app.press("装备类别");
    await app.wait(1000);
    await app.screenshot(`shots/version-changes-live-equip-${colorScheme}.png`);
  }
}, 120000);
