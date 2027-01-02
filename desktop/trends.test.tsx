import { expect, open, test } from "nsh/test";
import { rankTrends, type CompTrend, type CompTrendsResult, type TrendMetric } from "./src/data/trends";
import { TREND_METRIC_KEY } from "./src/store";
import type { CompSummary, TrendPoint } from "./src/data/types";
import { DATAJ, compA, compNull, compS, network, openOptions } from "./test-fixtures";
import { tftTrendNetwork } from "./tft-network";

const TREND_DATES = [
  "2026-12-26",
  "2026-12-27",
  "2026-12-28",
  "2026-12-29",
  "2026-12-30",
  "2026-12-31",
  "2027-01-01",
];

function pointOf(date: string, top4: number, place: number, pick: number, samples: number | null = 700): TrendPoint {
  const point: TrendPoint = { date, top4Rate: top4, avgPlacement: place, playRate: pick };
  if (samples !== null) point.sampleCount = samples;
  return point;
}

function stepPoints(head: number, tail: number, count = TREND_DATES.length): TrendPoint[] {
  return TREND_DATES.slice(0, count).map((date, index) =>
    pointOf(date, index >= count - 3 ? tail : head, 4, 0.1),
  );
}

function trendCompOf(
  comp: CompSummary,
  points: TrendPoint[],
): CompTrend {
  return { comp, points };
}

function trendResult(comps: CompTrend[]): CompTrendsResult {
  return { setId: 19, gameVersion: "19.2d", comps, failed: 0 };
}

function names(rows: { comp: CompSummary }[]): string[] {
  return rows.map((row) => row.comp.name);
}

const named = (compId: string, name: string, sampleCount = 4200): CompSummary => ({
  ...compS,
  compId,
  name,
  sampleCount,
});

const trendS = {
  compId: "150",
  trend: [
    pointOf(TREND_DATES[0], 50, 4.0, 0.1),
    pointOf(TREND_DATES[1], 50, 4.0, 0.1),
    pointOf(TREND_DATES[2], 50, 4.0, 0.1),
    pointOf(TREND_DATES[3], 53, 3.9, 0.15),
    pointOf(TREND_DATES[4], 56, 3.7, 0.2),
    pointOf(TREND_DATES[5], 56, 3.7, 0.2),
    pointOf(TREND_DATES[6], 56, 3.7, 0.2),
  ],
};

const trendA = {
  compId: "126",
  trend: [
    pointOf(TREND_DATES[0], 60, 3.5, 0.3, 620),
    pointOf(TREND_DATES[1], 60, 3.5, 0.3, 620),
    pointOf(TREND_DATES[2], 60, 3.5, 0.3, 620),
    pointOf(TREND_DATES[3], 61, 3.2, 0.25, 620),
    pointOf(TREND_DATES[4], 62, 3.0, 0.2, 620),
    pointOf(TREND_DATES[5], 62, 3.0, 0.2, 620),
    pointOf(TREND_DATES[6], 62, 3.0, 0.2, 620),
  ],
};

const trendNull = {
  compId: "777",
  trend: [
    pointOf(TREND_DATES[0], 55, 4.4, 0.1, 540),
    pointOf(TREND_DATES[1], 55, 4.4, 0.1, 540),
    pointOf(TREND_DATES[2], 55, 4.4, 0.1, 540),
    pointOf(TREND_DATES[3], 55, 4.2, 0.18, 540),
    pointOf(TREND_DATES[4], 55, 4.0, 0.25, 540),
    pointOf(TREND_DATES[5], 55, 4.0, 0.25, 540),
    pointOf(TREND_DATES[6], 55, 4.0, 0.25, 540),
  ],
};

const trendNetwork = {
  ...network,
  [`GET ${DATAJ}/comp/150/trend`]: { body: { code: 200, data: trendS } },
  [`GET ${DATAJ}/comp/126/trend`]: { body: { code: 200, data: trendA } },
  [`GET ${DATAJ}/comp/777/trend`]: { body: { code: 200, data: trendNull } },
};

function expectOrder(app: { texts: () => string[] }, ordered: string[]) {
  const texts = app.texts();
  const indexes = ordered.map((name) => texts.findIndex((text) => text === name));
  for (const index of indexes) expect(index).toBeGreaterThanOrEqual(0);
  for (let i = 1; i < indexes.length; i++) expect(indexes[i]).toBeGreaterThan(indexes[i - 1]);
}

test("趋势 Δ 规则：日点不足、前后窗样本不足、小样本点与越界值都成不了行", () => {
  const cases: { name: string; points: TrendPoint[]; want: number }[] = [
    { name: "没有日点", points: [], want: 0 },
    { name: "一个日点", points: [pointOf(TREND_DATES[6], 55, 4.4, 0.25)], want: 0 },
    { name: "五个日点", points: stepPoints(50, 60, 5), want: 0 },
    { name: "六个日点", points: stepPoints(50, 60, 6), want: 1 },
    { name: "七个日点", points: stepPoints(50, 60), want: 1 },
  ];
  for (const item of cases) {
    const result = trendResult([trendCompOf(named("923", "门槛阵容"), item.points)]);
    for (const metric of ["top4", "pick", "place"] as TrendMetric[]) {
      expect({ name: item.name, metric, rows: names(rankTrends(result, metric)).length }).toEqual({
        name: item.name,
        metric,
        rows: item.want,
      });
    }
  }

  const smallEdge = TREND_DATES.map((date, index) => pointOf(date, index >= 4 ? 60 : 50, 4, 0.1, 33));
  const enough = TREND_DATES.map((date, index) => pointOf(date, index >= 4 ? 60 : 50, 4, 0.1, 34));
  const headOnly = TREND_DATES.map((date, index) => pointOf(date, index >= 4 ? 60 : 50, 4, 0.1, index < 3 ? 33 : 700));
  const sampleCases: { name: string; points: TrendPoint[]; want: number }[] = [
    { name: "每边 60 样本", points: TREND_DATES.map((date, index) => pointOf(date, index >= 4 ? 60 : 50, 4, 0.1, 20)), want: 0 },
    { name: "前边只有 99 样本", points: headOnly, want: 0 },
    { name: "每边 99 样本", points: smallEdge, want: 0 },
    { name: "每边 102 样本", points: enough, want: 1 },
  ];
  for (const item of sampleCases) {
    const result = trendResult([trendCompOf(named("924", "样本阵容"), item.points)]);
    for (const metric of ["top4", "pick", "place"] as TrendMetric[]) {
      expect({ name: item.name, metric, rows: names(rankTrends(result, metric)).length }).toEqual({
        name: item.name,
        metric,
        rows: item.want,
      });
    }
  }

  const mixed = [
    pointOf(TREND_DATES[0], 50, 4.0, 0.1),
    pointOf(TREND_DATES[1], 51, 4.1, 0.11),
    pointOf(TREND_DATES[2], 52, 4.2, 0.12),
    pointOf(TREND_DATES[3], 53, 3.9, 0.13),
    pointOf(TREND_DATES[4], 56, 3.6, 0.2),
    pointOf(TREND_DATES[5], 58, 3.5, 0.21),
    pointOf(TREND_DATES[6], 60, 3.4, 0.22),
  ];
  const withSmall = [pointOf("2026-12-25", 0, 0, 0, 1), ...mixed, pointOf("2027-01-02", 0, 0, 0, 0)];
  const row = rankTrends(trendResult([trendCompOf(named("155", "小样本混排阵容"), withSmall)]), "top4")[0];
  expect(row.points.length).toBe(7);
  expect(row.points[0].date).toBe("2026-12-26");
  expect(row.points[6].date).toBe("2027-01-01");
  expect(row.delta).toBe(7);
  expect(row.top4).toBe(60.7);
  expect(row.pick).toBe(0.26);
  expect(row.placement).toBe(3.7);

  const missing = [
    pointOf(TREND_DATES[0], 50, 4, 0.1),
    pointOf(TREND_DATES[1], 50, 4, 0.1),
    pointOf(TREND_DATES[2], 50, 4, 0.1),
    pointOf(TREND_DATES[3], 53, 4, 0.1),
    pointOf(TREND_DATES[4], 54, 4, 0.1, null),
    pointOf(TREND_DATES[5], 54, 4, 0.1),
    pointOf(TREND_DATES[6], 54, 4, 0.1),
  ];
  const kept = rankTrends(trendResult([trendCompOf(named("157", "无样本字段阵容"), missing)]), "top4")[0];
  expect(kept.points.length).toBe(7);
  expect(kept.delta).toBe(4);

  const outOfRange = [
    pointOf(TREND_DATES[0], 50, 0, 0.1),
    pointOf(TREND_DATES[1], 52, 3, 0.1),
    pointOf(TREND_DATES[2], 54, 3, 0.1),
    pointOf(TREND_DATES[3], 120, 4, 0.2),
    pointOf(TREND_DATES[4], 60, 4, 0.2),
    pointOf(TREND_DATES[5], 60, 4, 0.2),
    pointOf(TREND_DATES[6], 60, 4, 0.2),
  ];
  const rangeResult = trendResult([trendCompOf(named("158", "越界阵容"), outOfRange)]);
  expect(rankTrends(rangeResult, "place")[0].delta).toBe(-1);
  expect(rankTrends(rangeResult, "top4")[0].delta).toBe(8);
  expect(rankTrends(rangeResult, "pick")[0].delta).toBe(0.1);

  const overPick = stepPoints(50, 60).map((point) => ({ ...point, playRate: 9 }));
  const pickResult = trendResult([trendCompOf(named("922", "越界出场阵容"), overPick)]);
  expect(rankTrends(pickResult, "pick").length).toBe(0);
  expect(rankTrends(pickResult, "top4").length).toBe(1);
  expect(rankTrends(pickResult, "pick", "tft").length).toBe(1);

  const short = trendCompOf(named("910", "九场阵容", 9), stepPoints(50, 60));
  const enoughComp = trendCompOf(named("911", "十场阵容", 10), stepPoints(50, 60));
  expect(names(rankTrends(trendResult([short, enoughComp]), "top4"))).toEqual(["十场阵容"]);
});

test("趋势 Δ 方向与排序：均排反转、只留有 Δ 的行、Δ 降序同名按名次", () => {
  const placePoints = [
    pointOf(TREND_DATES[0], 52, 4.2, 0.1),
    pointOf(TREND_DATES[1], 52, 4.2, 0.1),
    pointOf(TREND_DATES[2], 52, 4.2, 0.1),
    pointOf(TREND_DATES[3], 51, 4.1, 0.1),
    pointOf(TREND_DATES[4], 50, 3.9, 0.1),
    pointOf(TREND_DATES[5], 50, 3.9, 0.1),
    pointOf(TREND_DATES[6], 50, 3.9, 0.1),
  ];
  const placeResult = trendResult([trendCompOf(named("905", "法师阵容"), placePoints)]);
  expect(rankTrends(placeResult, "place")[0].delta).toBe(0.3);
  expect(rankTrends(placeResult, "top4")[0].delta).toBe(-2);

  const sorted = trendResult([
    trendCompOf(named("906", "阵容D"), [pointOf(TREND_DATES[6], 55, 4, 0.2)]),
    trendCompOf(named("907", "阵容A"), stepPoints(50, 55)),
    trendCompOf(named("908", "阵容E"), stepPoints(55, 55)),
    trendCompOf(named("909", "阵容B"), stepPoints(56, 55)),
    trendCompOf(named("910", "阵容C"), stepPoints(55, 55)),
  ]);
  const rows = rankTrends(sorted, "top4");
  expect(names(rows)).toEqual(["阵容A", "阵容C", "阵容E", "阵容B"]);
  expect(rows.map((row) => row.delta)).toEqual([5, 0, 0, -1]);
  expect(rows.every((row) => row.hasDelta)).toBe(true);
});

test("趋势 Δ 规则：云顶出场率按 0-100 量纲成行，金铲铲 0-8 口径不给行", () => {
  const tftComp = (compId: string, name: string, pick: number): CompSummary => ({
    ...named(compId, name, 900),
    pickRate: pick,
    top4Rate: 55,
    avgPlacement: 4,
  });
  const tftPoints = (
    headPick: number,
    tailPick: number,
    headTop4: number,
    tailTop4: number,
  ): TrendPoint[] =>
    TREND_DATES.map((date, index) =>
      pointOf(date, index >= 4 ? tailTop4 : headTop4, 4, index >= 4 ? tailPick : headPick, 900),
    );
  const result = trendResult([
    trendCompOf(tftComp("771", "云顶阵容A", 60), tftPoints(51.2, 60, 50, 56)),
    trendCompOf(tftComp("772", "云顶阵容B", 20.1), tftPoints(20.1, 20.1, 55, 55)),
    trendCompOf(tftComp("773", "云顶阵容C", 25), tftPoints(30.5, 25, 60, 50)),
  ]);

  const pickRows = rankTrends(result, "pick", "tft");
  expect(names(pickRows)).toEqual(["云顶阵容A", "云顶阵容B", "云顶阵容C"]);
  expect(pickRows.map((row) => row.delta)).toEqual([8.8, 0, -5.5]);
  expect(pickRows.map((row) => row.pick)).toEqual([60, 20.1, 25]);
  expect(pickRows.map((row) => row.current)).toEqual([60, 20.1, 25]);
  expect(pickRows.every((row) => row.points.length === 7)).toBe(true);
  expect(rankTrends(result, "pick").length).toBe(0);
  expect(rankTrends(result, "top4", "tft").map((row) => row.delta)).toEqual([6, 0, -10]);
});

test("阵容趋势：三列渲染、指标切换与偏好落库", async () => {
  const app = await open("./App.tsx", { ...openOptions, network: trendNetwork });
  await app.waitFor("阵容排行");
  await app.press("role:button[阵容趋势]");

  await app.waitFor("近 3 天对比前 3 天");
  await app.waitFor("前四率变化");
  await app.waitUntil(() => app.texts().some((text) => text.startsWith("3 套阵容 · 更新于")), {
    timeout: 20000,
  });
  await app.waitFor("60.7%");
  await app.waitFor("3.70");
  await app.waitFor("+6.0%");
  await app.waitFor("+2.0%");
  await app.waitFor("0.0%");
  expectOrder(app, ["琴女17", "6护卫", "未定级样本"]);

  await app.press("label:按出场率");
  await app.waitFor("出场率变化");
  await app.waitFor("0.26/8");
  await app.waitFor("1.03/8");
  await app.waitFor("0.12/8");
  await app.waitFor("+0.15");
  await app.waitFor("-0.10");
  expectOrder(app, ["未定级样本", "琴女17", "6护卫"]);
  await app.waitUntil(() => app.storage()[TREND_METRIC_KEY] === "pick", { timeout: 20000 });

  await app.press("label:按场均排名");
  await app.waitFor("场均排名变化");
  await app.waitFor("57.9%");
  await app.waitFor("4.15");
  await app.waitFor("+0.50");
  expectOrder(app, ["6护卫", "未定级样本", "琴女17"]);
  await app.waitUntil(() => app.storage()[TREND_METRIC_KEY] === "place", { timeout: 20000 });

  await app.press("label:按前四率");
  await app.waitFor("前四率变化");
  await app.waitFor("+6.0%");
  expectOrder(app, ["琴女17", "6护卫", "未定级样本"]);
  await app.waitUntil(() => app.storage()[TREND_METRIC_KEY] === "top4", { timeout: 20000 });
});

test("阵容趋势：点行进详情带来源，返回回趋势页且指标保留", async () => {
  const app = await open("./App.tsx", { ...openOptions, network: trendNetwork });
  await app.waitFor("阵容排行");
  await app.press("role:button[阵容趋势]");
  await app.waitFor("近 3 天对比前 3 天");
  await app.waitFor("前四率变化");

  await app.press("label:按出场率");
  await app.waitFor("出场率变化");
  await app.waitFor("+0.15");

  await app.press("label:查看琴女17");
  await app.waitFor("站位棋盘");
  await app.waitFor("平均排名");
  await app.press("label:返回阵容趋势");
  await app.waitFor("近 3 天对比前 3 天");
  await app.waitFor("出场率变化");
  await app.waitFor("+0.15");
  await app.waitFor("1.03/8");
  expectOrder(app, ["未定级样本", "琴女17", "6护卫"]);
});

test("阵容趋势：三列左对齐且同宽同距", async () => {
  const app = await open("./App.tsx", { ...openOptions, network: trendNetwork });
  await app.waitFor("阵容排行");
  await app.press("role:button[阵容趋势]");
  await app.waitFor("前四率变化");
  await app.waitFor("60.7%");
  await app.waitFor("3.70");
  await app.waitFor("+6.0%");

  const headDelta = app.layout("text:前四率变化");
  const first = app.layout("text:60.7%");
  const placement = app.layout("text:3.70");
  const delta = app.layout("text:+6.0%");
  if (!headDelta || !first || !placement || !delta) throw new Error("缺少三列文本");
  expect(Math.abs(delta.x - headDelta.x)).toBeLessThan(0.5);
  expect(Math.abs(placement.x - first.x - 104)).toBeLessThan(0.5);
  expect(Math.abs(delta.x - first.x - 208)).toBeLessThan(0.5);
});

test("阵容趋势：两平台都有入口，云顶也能进趋势页", async () => {
  const jcc = await open("./App.tsx", { ...openOptions, network: trendNetwork });
  await jcc.waitFor("阵容排行");
  expect(jcc.count("role:button[阵容趋势]")).toBe(1);
  expect(jcc.count("role:button[阵容排行]")).toBe(1);

  const tft = await open("./App.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...tftTrendNetwork() },
    storage: { "golden-cc.platform": "tft" },
  });
  await tft.waitFor("阵容排行");
  await tft.waitUntil(() => tft.texts().some((text) => text.includes("烬 · 8级D牌")), {
    timeout: 60000,
  });
  expect(tft.count("role:button[阵容趋势]")).toBe(1);
  expect(tft.count("role:button[阵容排行]")).toBe(1);
  await tft.press("role:button[阵容趋势]");
  await tft.waitFor("云顶之弈 · 当前版本");
});

test("阵容趋势：云顶按日拼点后出场率走百分比，Δ 按云顶口径出多行", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...tftTrendNetwork() },
    storage: { "golden-cc.platform": "tft" },
  });
  await app.waitFor("阵容排行");
  await app.waitUntil(() => app.texts().some((text) => text.includes("烬 · 8级D牌")), {
    timeout: 60000,
  });
  await app.press("role:button[阵容趋势]");
  await app.waitFor("云顶之弈 · 当前版本");
  await app.waitUntil(() => app.texts().includes("近 3 天对比前 3 天"), { timeout: 60000 });
  await app.waitUntil(() => app.texts().includes("前四率变化"), { timeout: 60000 });
  await app.waitUntil(() => app.texts().some((text) => text.startsWith("3 套阵容 · 更新于")), {
    timeout: 60000,
  });
  await app.waitFor("56.0%");
  await app.waitFor("3.80");
  await app.waitFor("+6.0%");
  await app.waitFor("-5.0%");
  expectOrder(app, ["烬 · 8级D牌", "烬 · 快速上分", "烬 · 9级成型"]);

  await app.press("label:按出场率");
  await app.waitFor("出场率变化");
  await app.waitFor("60.0%");
  await app.waitFor("25.0%");
  await app.waitFor("+8.8%");
  await app.waitFor("-5.5%");
  expectOrder(app, ["烬 · 8级D牌", "烬 · 快速上分", "烬 · 9级成型"]);
  expect(app.texts().join(" ")).not.toContain("/8");

  await app.press("label:按场均排名");
  await app.waitFor("场均排名变化");
  await app.waitFor("56.0%");
  await app.waitFor("+0.20");
  await app.waitFor("-0.20");
  expectOrder(app, ["烬 · 8级D牌", "烬 · 快速上分", "烬 · 9级成型"]);
});

test("阵容趋势：云顶点行进详情，返回仍回趋势页且指标保留", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...tftTrendNetwork() },
    storage: { "golden-cc.platform": "tft" },
  });
  await app.waitFor("阵容排行");
  await app.waitUntil(() => app.texts().some((text) => text.includes("烬 · 8级D牌")), {
    timeout: 60000,
  });
  await app.press("role:button[阵容趋势]");
  await app.waitUntil(() => app.texts().includes("前四率变化"), { timeout: 60000 });
  await app.press("label:按出场率");
  await app.waitUntil(() => app.texts().some((text) => text === "+8.8%"), { timeout: 60000 });

  await app.press("label:查看烬 · 8级D牌");
  await app.waitUntil(() => app.texts().some((text) => text.includes("平均排名")), {
    timeout: 60000,
  });
  await app.press("label:返回阵容趋势");
  await app.waitUntil(() => app.texts().some((text) => text.includes("出场率变化")), {
    timeout: 60000,
  });
  await app.waitUntil(() => app.texts().some((text) => text === "+8.8%"), { timeout: 60000 });
  await app.waitUntil(() => app.texts().some((text) => text === "60.0%"), { timeout: 60000 });
});

test("阵容趋势：日点不足给空态，梯队失败给错误并可重试", async () => {
  const emptyNetwork = {
    ...trendNetwork,
    [`GET ${DATAJ}/comp/150/trend`]: { status: 404, body: "not found" },
    [`GET ${DATAJ}/comp/126/trend`]: { status: 404, body: "not found" },
    [`GET ${DATAJ}/comp/777/trend`]: { status: 404, body: "not found" },
  };
  const empty = await open("./App.tsx", { ...openOptions, network: emptyNetwork });
  await empty.waitFor("阵容排行");
  await empty.press("role:button[阵容趋势]");
  await empty.waitFor("暂无趋势数据");
  await empty.waitFor("换一个指标或稍后再看看。");
  expect(empty.texts().join(" ")).not.toContain("琴女17");

  let rankReady = false;
  const retryNetwork = {
    ...trendNetwork,
    [`GET ${DATAJ}/comp/rank?setId=19&gameVersion=19.2d`]: () =>
      rankReady
        ? { body: { code: 200, data: [compS, compA, compNull] } }
        : { status: 404, body: "not found" },
  };
  const app = await open("./App.tsx", { ...openOptions, network: retryNetwork });
  await app.waitFor("阵容排行");
  await app.press("role:button[阵容趋势]");
  await app.waitFor("阵容趋势加载失败");
  expect(app.texts().join(" ")).not.toContain("琴女17");
  rankReady = true;
  await app.press("role:button[重试]");
  await app.waitFor("+6.0%");
  await app.waitFor("琴女17");
});
