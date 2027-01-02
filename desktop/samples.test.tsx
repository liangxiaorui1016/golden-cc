/** 阵容最小场次门槛：不足 10 场从各列表隐藏、各处套数只算可见，详情页给出提示。 */
import { expect, open, test } from "nsh/test";
import { COMP_MIN_SAMPLES, compShortSamples, compVisible } from "./src/data/dataj";
import type { CompSummary } from "./src/data/types";
import {
  DATAJ,
  compBuilds,
  compEquips,
  compHeroStats,
  compHexes,
  compS,
  compTrend,
  network,
  openOptions,
} from "./test-fixtures";

const shortComp = { ...compS, compId: "910", name: "九场阵容", sampleCount: 9, tier: "C" };
const tenComp = { ...compS, compId: "911", name: "十场阵容", sampleCount: 10, tier: "B" };
const plainComp = {
  compId: "912",
  name: "无场次阵容",
  heroes: compS.heroes,
  traits: compS.traits,
  equips: compS.equips,
  conditions: [],
  top4Rate: 55.5,
  topRate: 12.1,
  pickRate: 0.22,
  avgPlacement: 4.12,
  tier: null,
  dataMode: "stats",
};

const FAVORITES_KEY = "golden-cc.favorites.v1";
const shortFavorite = {
  compId: "910",
  gameVersion: "19.2d",
  name: "九场阵容",
  tier: "C",
  avgPlacement: 3.6,
  top4Rate: 60.1,
  sampleCount: 9,
};
const tenFavorite = {
  compId: "911",
  gameVersion: "19.2d",
  name: "十场阵容",
  tier: "B",
  avgPlacement: 3.7,
  top4Rate: 60.7,
  sampleCount: 10,
};
const plainFavorite = {
  compId: "912",
  gameVersion: "19.2d",
  name: "无场次阵容",
  tier: null,
  avgPlacement: 4.12,
  top4Rate: 55.5,
};

function favoritesStorage(comps: unknown[]) {
  return { [FAVORITES_KEY]: JSON.stringify({ comps, official: [] }) };
}

const rankNetwork = {
  ...network,
  [`GET ${DATAJ}/comp/rank?setId=19&gameVersion=19.2d`]: {
    body: { code: 200, data: [shortComp, tenComp, plainComp] },
  },
};

const explorerNetwork = {
  ...rankNetwork,
  [`POST ${DATAJ}/explorer/query`]: {
    body: {
      code: 200,
      data: { overview: { battleCount: 1234, avgPlacement: 3.45, top4Rate: 61.2, topRate: 18.7 }, comps: [shortComp, tenComp, plainComp] },
    },
  },
};

function detailOf(comp: { compId: string; name: string; sampleCount: number }) {
  return {
    ...comp,
    gameCode: `【阵容码】#${comp.name}#TEST`,
    desc: null,
    placementDistribution: [{ ranking: 1, count: 4 }],
    heroes: compS.heroes.map((hero) => ({ ...hero, position: "4,7" })),
  };
}

const detailNetwork = {
  ...rankNetwork,
  [`GET ${DATAJ}/comp/910?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: detailOf(shortComp) } },
  [`GET ${DATAJ}/comp/911?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: detailOf(tenComp) } },
  [`GET ${DATAJ}/comp/910/heroes?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compHeroStats } },
  [`GET ${DATAJ}/comp/910/hexes?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compHexes } },
  [`GET ${DATAJ}/comp/910/equips?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compEquips } },
  [`GET ${DATAJ}/comp/910/battle-builds?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compBuilds } },
  [`GET ${DATAJ}/comp/910/trend`]: { body: { code: 200, data: compTrend } },
  [`GET ${DATAJ}/comp/911/heroes?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compHeroStats } },
  [`GET ${DATAJ}/comp/911/hexes?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compHexes } },
  [`GET ${DATAJ}/comp/911/equips?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compEquips } },
  [`GET ${DATAJ}/comp/911/battle-builds?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: compBuilds } },
  [`GET ${DATAJ}/comp/911/trend`]: { body: { code: 200, data: compTrend } },
};

test("样本门槛：不足 10 场判定，缺失场次按达标处理，过滤保留原顺序", () => {
  expect(COMP_MIN_SAMPLES).toBe(10);
  expect(compShortSamples(0)).toBe(true);
  expect(compShortSamples(9)).toBe(true);
  expect(compShortSamples(10)).toBe(false);
  expect(compShortSamples(11)).toBe(false);
  expect(compShortSamples(null)).toBe(false);
  expect(compShortSamples(undefined)).toBe(false);
  const mixed: CompSummary[] = [shortComp, tenComp, { ...compS, sampleCount: null }, plainComp];
  const visible = compVisible(mixed);
  expect(visible.map((comp) => comp.compId)).toEqual(["911", "150", "912"]);
});

test("阵容排行：九场阵容隐藏，套数与梯队筛选只算可见阵容", async () => {
  const app = await open("./App.tsx", { ...openOptions, network: rankNetwork });
  await app.waitFor("2 套阵容");
  await app.waitFor("十场阵容");
  await app.waitFor("无场次阵容");
  expect(app.texts().join(" ")).not.toContain("九场阵容");

  await app.press("label:梯队筛选");
  await app.waitFor("B 级阵容");
  expect(app.texts().join(" ")).not.toContain("C 级阵容");
  await app.press("B 级阵容");
  await app.wait(250);
  await app.waitFor("十场阵容");
  expect(app.texts().join(" ")).not.toContain("无场次阵容");
  await app.waitFor("2 套阵容");
});

test("总览：强势阵容与套数只算可见，收藏角标同步过滤", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: rankNetwork,
    storage: favoritesStorage([shortFavorite, tenFavorite]),
  });
  await app.waitFor("2 套阵容");
  await app.press("role:button[总览]");
  await app.waitFor("当前版本强势阵容");
  await app.waitFor("金铲铲国服 · 十场阵容");
  await app.waitFor("2 套");
  expect(app.texts().join(" ")).not.toContain("九场阵容");
  const tile = app.texts("label:打开我的收藏").join(" ");
  expect(tile).toContain("我的收藏");
  expect(tile).toContain("1");
  expect(tile).not.toContain("2");
});

test("数据检索：命中阵容与套数只算可见阵容", async () => {
  const app = await open("./App.tsx", { ...openOptions, network: explorerNetwork });
  await app.waitFor("2 套阵容");
  await app.press("role:button[总览]");
  await app.waitFor("当前版本强势阵容");
  await app.press("label:打开数据检索");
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
  await app.waitFor("2 套");
  await app.waitFor("十场阵容");
  expect(app.texts().join(" ")).not.toContain("九场阵容");
  expect(app.texts().join(" ")).not.toContain("3 套");
});

test("我的收藏：样本不足的收藏隐藏，套数只算可见", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: rankNetwork,
    storage: favoritesStorage([shortFavorite, tenFavorite, plainFavorite]),
  });
  await app.waitFor("2 套阵容");
  await app.press("role:button[我的收藏]");
  await app.waitFor("已收藏 2 套阵容");
  await app.waitFor("十场阵容");
  await app.waitFor("均排 3.70 · 前四 60.7% · 10 场");
  await app.waitFor("无场次阵容");
  expect(app.texts().join(" ")).not.toContain("九场阵容");
});

test("悬浮窗：强势阵容与收藏来源都跳过样本不足的阵容", async () => {
  const app = await open("./OverlayHarness.tsx", {
    ...openOptions,
    network: rankNetwork,
    storage: favoritesStorage([shortFavorite, tenFavorite]),
  });
  await app.waitFor("十场阵容");
  await app.waitFor("第 1 / 共 2 套");
  expect(app.texts().join(" ")).not.toContain("九场阵容");

  await app.press("label:我的收藏");
  await app.waitUntil(() => app.texts("id:overlay-count").join(" ") === "第 1 / 共 1 套");
  expect(app.texts().join(" ")).not.toContain("九场阵容");
});

test("阵容详情：样本不足给提示，十场阵容不提示", async () => {
  const short = await open("./CompDetailHarness.tsx", { ...openOptions, network: detailNetwork });
  await short.waitFor("站位棋盘");
  await short.waitFor("样本不足（仅 9 场），已从榜单隐藏");
  await short.waitFor("平均排名");
  await short.waitFor("阵容码");

  const enough = await open("./App.tsx", { ...openOptions, network: detailNetwork });
  await enough.waitFor("2 套阵容");
  await enough.press("role:button[查看十场阵容]");
  await enough.waitFor("站位棋盘");
  await enough.waitFor("平均排名");
  expect(enough.texts().join(" ")).not.toContain("样本不足");
});
