import { expect, open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";
import { tftNetwork } from "./tft-network";
import { TFT_PROXY } from "./tft-fixtures";

const JCC_FAVORITES = JSON.stringify({ comps: [{ compId: "150", gameVersion: "19.2d", name: "琴女17" }], official: [] });

function textOf(app: { texts: () => string[] }): string {
  return app.texts().join("\n");
}

test("平台默认：金铲铲启动，能力矩阵全开，金铲铲的独立站位接口不可用", async () => {
  const app = await open("./PlatformHarness.tsx", openOptions);
  await app.waitFor("role:button[切到云顶]");
  await app.waitUntil(() => textOf(app).includes("features:"), { timeout: 20000 });
  const text = textOf(app);

  expect(text).toContain("platform:jcc active:jcc label:金铲铲 route:comps");
  expect(text).toContain("explorer=true");
  expect(text).toContain("statsHex=true");
  expect(text).toContain("officialLineups=true");
  expect(text).toContain("changes=true");
  expect(text).toContain("news=true");
  expect(text).toContain("profile=true");
  expect(text).toContain("videos=true");
  expect(text).toContain("comps=true");

  await app.press("role:button[探测站位]");
  await app.waitUntil(() => textOf(app).includes("probe:done"), { timeout: 20000 });
  expect(textOf(app)).toContain("position:unsupported:jcc");
});

test("切到云顶：能力矩阵缩小、被隐藏页自动回到阵容排行、资料库海克斯保留、平台写入本机", async () => {
  const app = await open("./PlatformHarness.tsx", openOptions);
  await app.waitFor("role:button[切到云顶]");

  await app.press("role:button[切数据检索]");
  await app.waitUntil(() => textOf(app).includes("route:explorer"), { timeout: 20000 });
  await app.press("role:button[切版本变动]");
  await app.waitUntil(() => textOf(app).includes("route:changes"), { timeout: 20000 });

  await app.press("role:button[切到云顶]");
  await app.waitUntil(() => textOf(app).includes("platform:tft"), { timeout: 20000 });
  await app.waitUntil(() => textOf(app).includes("route:comps"), { timeout: 20000 });
  const text = textOf(app);

  expect(text).toContain("active:tft label:云顶之弈");
  expect(text).toContain("explorer=true");
  expect(text).toContain("statsHex=true");
  expect(text).toContain("officialLineups=true");
  expect(text).toContain("changes=false");
  expect(text).toContain("news=true");
  expect(text).toContain("profile=false");
  expect(text).toContain("videos=false");
  expect(text).toContain("overview=true");
  expect(text).toContain("comps=true");
  expect(text).toContain("compDetail=true");
  expect(text).toContain("statsHero=true");
  expect(text).toContain("statsEquip=true");
  expect(text).toContain("statsTrait=true");
  expect(text).toContain("equipQuick=true");
  expect(text).toContain("favorites=true");
  expect(text).toContain("overlay=true");
  expect(text).toContain("aiSkills=true");

  await app.waitUntil(() => app.storage()["golden-cc.platform"] === "tft", { timeout: 20000 });

  await app.press("role:button[切公告]");
  await app.waitUntil(() => textOf(app).includes("route:news"), { timeout: 20000 });
  await app.press("role:button[切到金铲铲]");
  await app.waitUntil(() => textOf(app).includes("platform:jcc"), { timeout: 20000 });
  expect(textOf(app)).toContain("route:news");
  await app.waitUntil(() => app.storage()["golden-cc.platform"] === "jcc", { timeout: 20000 });

  await app.press("role:button[切到云顶]");
  await app.waitUntil(() => textOf(app).includes("platform:tft"), { timeout: 20000 });
  await app.waitUntil(() => textOf(app).includes("route:news"), { timeout: 20000 });
  await app.press("role:button[切数据检索]");
  await app.waitUntil(() => textOf(app).includes("route:explorer"), { timeout: 20000 });
  await app.wait(300);
  expect(textOf(app)).toContain("route:explorer");

  await app.press("role:button[切海克斯]");
  await app.waitUntil(() => textOf(app).includes("route:stats:hex"), { timeout: 20000 });

  await app.press("role:button[切到金铲铲]");
  await app.waitUntil(() => textOf(app).includes("platform:jcc"), { timeout: 20000 });
  await app.wait(300);
  expect(textOf(app)).toContain("route:stats:hex");
});

test("云顶不支持入口：版本变动、海克斯推荐英雄与视频返回明确不支持", async () => {
  const app = await open("./PlatformHarness.tsx", openOptions);
  await app.waitFor("role:button[切到云顶]");
  await app.press("role:button[切到云顶]");
  await app.waitUntil(() => textOf(app).includes("platform:tft"), { timeout: 20000 });

  await app.press("role:button[探测不支持]");
  await app.waitUntil(() => textOf(app).includes("probe:done"), { timeout: 30000 });
  const text = textOf(app);

  for (const name of ["changes", "hexComps", "videos"]) {
    expect(text).toContain(`${name}:unsupported:tft`);
  }
  expect(text).not.toContain("noreason");
  expect(text).not.toContain(":supported:");
});

test("云顶新增入口：数据检索、公告、推荐阵容与资料库海克斯走云顶数据源", async () => {
  const app = await open("./PlatformHarness.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...tftNetwork() },
  });
  await app.waitFor("role:button[切到云顶]");
  await app.press("role:button[切到云顶]");
  await app.waitUntil(() => textOf(app).includes("platform:tft"), { timeout: 20000 });

  await app.press("role:button[探测云顶入口]");
  await app.waitUntil(() => textOf(app).includes("probe:done"), { timeout: 60000 });
  const text = textOf(app);

  for (const name of ["statsHex", "explorer", "news", "newsDetail", "officialLineups", "officialLineup"]) {
    expect(text).toContain(`${name}:supported:tft`);
  }
  expect(text).not.toContain(":unsupported:");
});

test("重新打开后恢复上次选的平台", async () => {
  const app = await open("./PlatformHarness.tsx", {
    ...openOptions,
    storage: { "golden-cc.platform": "tft" },
  });
  await app.waitUntil(() => textOf(app).includes("platform:tft"), { timeout: 20000 });
  expect(textOf(app)).toContain("active:tft label:云顶之弈");
  expect(textOf(app)).toContain("explorer=true");
});

test("收藏分桶：金铲铲读旧键，云顶用新键，两边互不干扰", async () => {
  const app = await open("./PlatformHarness.tsx", {
    ...openOptions,
    storage: { "golden-cc.favorites.v1": JCC_FAVORITES },
  });
  await app.waitUntil(() => textOf(app).includes("favs:[150]"), { timeout: 20000 });

  await app.press("role:button[切到云顶]");
  await app.waitUntil(() => textOf(app).includes("platform:tft"), { timeout: 20000 });
  await app.waitUntil(() => textOf(app).includes("favs:[]"), { timeout: 20000 });

  await app.press("role:button[收藏云顶]");
  await app.waitUntil(() => textOf(app).includes("favs:[tft-1]"), { timeout: 20000 });
  await app.waitUntil(
    () => (app.storage()["golden-cc.favorites.tft.v1"] ?? "").includes("tft-1"),
    { timeout: 20000 },
  );
  expect(app.storage()["golden-cc.favorites.v1"]).toBe(JCC_FAVORITES);
  expect(app.storage()["golden-cc.favorites.tft.v1"] ?? "").not.toContain("150");

  await app.press("role:button[切到金铲铲]");
  await app.waitUntil(() => textOf(app).includes("platform:jcc"), { timeout: 20000 });
  await app.waitUntil(() => textOf(app).includes("favs:[150]"), { timeout: 20000 });
  expect(textOf(app)).not.toContain("tft-1");
  expect(app.storage()["golden-cc.favorites.tft.v1"] ?? "").toContain("tft-1");
});

test("设置页切换平台：侧栏不再有切换控件，云顶模式保留数据检索、推荐阵容、公告与海克斯", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...tftNetwork() },
  });
  await app.waitFor("阵容排行");
  await app.waitFor("琴女17");
  expect(app.count("label:云顶之弈")).toBe(0);
  expect(app.count("label:金铲铲")).toBe(0);
  expect(app.count("testID:platform-switch")).toBe(0);
  expect(app.count("role:button[数据检索]")).toBe(1);
  expect(app.count("role:button[推荐阵容]")).toBe(1);
  expect(app.count("role:button[海克斯]")).toBe(1);
  expect(app.count("role:button[版本变动]")).toBe(1);
  expect(app.count("role:button[公告]")).toBe(1);
  expect(app.count("role:button[登录]")).toBe(1);

  await app.press("role:button[设置]");
  await app.waitFor("label:云顶之弈");
  await app.press("label:云顶之弈");
  await app.waitUntil(() => app.storage()["golden-cc.platform"] === "tft", { timeout: 20000 });

  await app.press("role:button[阵容排行]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("烬 · 8级D牌")), { timeout: 30000 });
  await app.wait(300);

  expect(app.count("role:button[数据检索]")).toBe(1);
  expect(app.count("role:button[推荐阵容]")).toBe(1);
  expect(app.count("role:button[公告]")).toBe(1);
  expect(app.count("role:button[海克斯]")).toBe(1);
  expect(app.count("role:button[版本变动]")).toBe(0);
  expect(app.count("role:button[登录]")).toBe(0);
  expect(app.count("label:云顶之弈")).toBe(0);

  for (const label of ["总览", "阵容排行", "英雄", "装备", "羁绊", "装备速查", "悬浮窗", "我的收藏", "设置", "关于"]) {
    expect(app.count(`role:button[${label}]`)).toBe(1);
  }
  expect(app.texts().some((text) => text.includes("琴女17"))).toBe(false);

  await app.press("role:button[设置]");
  await app.waitFor("label:金铲铲");
  await app.press("label:金铲铲");
  await app.waitUntil(() => app.storage()["golden-cc.platform"] === "jcc", { timeout: 20000 });
  await app.press("role:button[阵容排行]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("琴女17")), { timeout: 30000 });
  expect(app.count("role:button[数据检索]")).toBe(1);
  expect(app.count("role:button[公告]")).toBe(1);
  expect(app.count("role:button[登录]")).toBe(1);
});

test("AI 技能按平台换名，云顶查不到阵容时抛出错而不是空成功", async () => {
  const app = await open("./PlatformHarness.tsx", {
    ...openOptions,
    network: tftNetwork({
      extra: {
        [`POST ${TFT_PROXY}`]: { body: { result: 0, data: {} } },
      },
    }),
  });
  await app.waitFor("role:button[探测技能]");

  await app.press("role:button[探测技能]");
  await app.waitUntil(() => textOf(app).includes("skills:"), { timeout: 20000 });
  expect(textOf(app)).toContain("海克斯选择/升级咯！");

  await app.press("role:button[切到云顶]");
  await app.waitUntil(() => textOf(app).includes("platform:tft"), { timeout: 20000 });
  await app.press("role:button[探测技能]");
  await app.waitUntil(() => textOf(app).includes("强化符文选择/金蛋"), { timeout: 20000 });
  const segments = textOf(app).split("skills:");
  const tftSkills = segments[segments.length - 1] ?? "";
  expect(tftSkills).toContain("版本强势阵容/烬");
  expect(tftSkills).toContain("装备分配/死亡之刃");
  expect(tftSkills).toContain("手牌反查/蕾欧娜");
  expect(tftSkills).not.toContain("娑娜");
  expect(tftSkills).not.toContain("伊莉丝");
  expect(tftSkills).not.toContain("升级咯！");
  expect(tftSkills).not.toContain("蓝霸符");

  await app.press("role:button[探测空详情]");
  await app.waitUntil(() => textOf(app).includes("missing:"), { timeout: 30000 });
  const text = textOf(app);
  expect(text).toContain("missing:云顶数据里查不到这套阵容");
  expect(text).not.toContain("missing:leak");
  expect(text).not.toContain("missing:ok");
});
