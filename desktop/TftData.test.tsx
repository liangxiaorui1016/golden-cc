import { expect, open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";
import {
  TFT_TREND_NEW_VERSION,
  TFT_TREND_OLD_VERSION,
  tftCallOf,
  tftNetwork,
  tftProxyCalls,
  tftTrendDays,
  tftTrendNetwork,
} from "./tft-network";
import {
  TFT_QUEUE_ID,
  TFT_TIER_PART_ALL,
  TFT_TIME_TYPE_DETAIL,
  TFT_TIME_TYPE_GROUP,
  TFT_VERSION_ID,
  TFT_VERSION_ID_GROUP,
  TftError,
  tftAugmentStats,
  tftBoardCell,
  tftLocationCell,
  tftNormalizeDate,
  tftParamsKey,
  tftParseParamsKey,
  tftPositionCells,
  tftStatText,
  tftToday,
} from "./src/data/tft";
import { errorText } from "./src/ui/errorText";

const PARAMS = {
  champions: "100593,100602,100611,100616,100620,100623,100639,100646,100654",
  mainTraits: "10560,4;10534,3",
  carry: "100602",
  minors: "10516,2;10518,2",
};

test("云顶参数构造：详情参数键可往返，B 组日期默认今天，A 组段位档与版本号常量固定", async () => {
  expect(TFT_VERSION_ID).toBe("v1");
  expect(TFT_VERSION_ID_GROUP).toBe("dgroup_v5");
  expect(TFT_TIME_TYPE_DETAIL).toBe("d_grouping_v3");
  expect(TFT_TIME_TYPE_GROUP).toBe("d_grouping_v5");
  expect(TFT_TIER_PART_ALL).toBe("255");
  expect(TFT_QUEUE_ID).toBe("1100");

  const key = tftParamsKey(PARAMS);
  expect(key).toBe(`${PARAMS.champions}|10560,4;10534,3|100602|10516,2;10518,2`);
  const request = tftParseParamsKey(key);
  expect(request.champions).toBe(PARAMS.champions);
  expect(request.mainTraits).toBe(PARAMS.mainTraits);
  expect(request.carry).toBe(PARAMS.carry);
  expect(request.minors).toBe(PARAMS.minors);
  expect(request.queue).toBe(TFT_QUEUE_ID);
  expect(request.tierPart).toBe(TFT_TIER_PART_ALL);
  expect(request.timeType).toBe(TFT_TIME_TYPE_DETAIL);

  const escaped = tftParamsKey({ champions: "1", mainTraits: "2", carry: "a|b%c", minors: "" });
  expect(escaped).toBe("1|2|a%7Cb%25c|");
  expect(tftParseParamsKey(escaped).carry).toBe("a|b%c");

  const today = tftToday();
  expect(/^\d{4}-\d{2}-\d{2}$/.test(today)).toBe(true);
  expect(tftNormalizeDate(today)).toBe(today);
  expect(tftNormalizeDate("2026-12-31")).toBe("2026-12-31");
  expect(tftNormalizeDate("20261231")).toBe("2026-12-31");
  expect(tftNormalizeDate("")).toBe(today);
  expect(tftNormalizeDate(null)).toBe(today);

  let code: number | null = null;
  try {
    tftNormalizeDate("2026/12/31");
  } catch (error) {
    code = (error as TftError).result;
  }
  expect(code).toBe(100);

  for (const bad of ["2026-13-45", "2026-02-30", "2026-00-10", "20260139"]) {
    let badCode: number | null = null;
    try {
      tftNormalizeDate(bad);
    } catch (error) {
      badCode = (error as TftError).result;
    }
    expect(badCode).toBe(100);
  }
  expect(tftNormalizeDate("20240229")).toBe("2024-02-29");

  let error: TftError | null = null;
  try {
    await tftAugmentStats();
  } catch (caught) {
    error = caught as TftError;
  }
  expect(error?.result).toBe(101);
  expect(error?.message.includes("tft_augment_rank")).toBe(true);
});

test("云顶请求参数：B 组带版本与日期、段位只发空值，详情与分组用 tier_part 255 且分组用 dgroup_v5", async () => {
  const app = await open("./TftDataHarness.tsx", { ...openOptions, network: tftNetwork() });
  await app.waitUntil(() => app.texts().some((text) => text.includes("tft:done")), { timeout: 60000 });

  const requests = app.requests();
  const calls = tftProxyCalls(requests);
  expect(calls.length).toBeGreaterThan(0);
  for (const call of calls) {
    expect(call.returnSource).toBe(0);
    if (call.params["tier"] !== undefined) expect(call.params["tier"]).toBe("");
    if (call.params["tier_part"] !== undefined) expect(call.params["tier_part"]).toBe("255");
    expect(call.headers["origin"]).toBe("https://lol.qq.com");
    expect(call.headers["referer"]).toBe("https://lol.qq.com/");
    expect(call.headers["user-agent"]).toContain("Mozilla/5.0");
    expect(call.headers["content-type"]).toContain("application/json");
  }

  const day = tftToday();
  const versions = tftCallOf(requests, "tft_recent_versions");
  expect(versions?.versionId).toBe(TFT_VERSION_ID);
  expect(versions?.params["env"]).toBe("0");

  const rank = tftCallOf(requests, "tft_lineup_rank");
  expect(rank?.versionId).toBe(TFT_VERSION_ID);
  expect(rank?.params["queueId"]).toBe('["1100"]');
  expect(rank?.params["version"]).toBe("19.2.6202275");
  expect(rank?.params["stime"]).toBe(day);
  expect(rank?.params["etime"]).toBe(day);
  expect(rank?.params["tier"]).toBe("");
  expect(rank?.params["level"]).toBe("");
  expect(rank?.params["filterOptions"]).toBe("");
  expect(rank?.params["minSampleSize"]).toBe("10");
  expect(rank?.params["limit"]).toBe("100");

  const detail = tftCallOf(requests, "tft_lineup_all_detail");
  expect(detail?.versionId).toBe(TFT_VERSION_ID);
  expect(detail?.params["champion_content_id"]).toBe(PARAMS.champions);
  expect(detail?.params["main_traits_id"]).toBe("10560,4;10534,3");
  expect(detail?.params["mc_champion_id"]).toBe("100602");
  expect(detail?.params["minor_traits_id"]).toContain("10516,2");
  expect(detail?.params["queue_id"]).toBe(TFT_QUEUE_ID);
  expect(detail?.params["tier_part"]).toBe(TFT_TIER_PART_ALL);
  expect(detail?.params["time_type"]).toBe(TFT_TIME_TYPE_DETAIL);

  const position = tftCallOf(requests, "tft_lineup_position");
  expect(position?.params["tier_part"]).toBe(TFT_TIER_PART_ALL);
  expect(position?.params["time_type"]).toBe(TFT_TIME_TYPE_DETAIL);

  const group = tftCallOf(requests, "tft_lineup_group_list");
  expect(group?.versionId).toBe(TFT_VERSION_ID_GROUP);
  expect(group?.params["queue_id"]).toBe(TFT_QUEUE_ID);
  expect(group?.params["tier_part"]).toBe(TFT_TIER_PART_ALL);
  expect(group?.params["time_type"]).toBe(TFT_TIME_TYPE_GROUP);
  expect(group?.params["version"]).toBeUndefined();

  const hero = tftCallOf(requests, "tft_hero_rank");
  expect(hero?.params["limit"]).toBe("100");
  expect(hero?.params["tier"]).toBe("");
  expect(hero?.params["version"]).toBe("19.2.6202275");
});

test("云顶归一化：排行、详情、站位、统计、总览、分组与静态赛季按 types.ts 字段落地", async () => {
  const app = await open("./TftDataHarness.tsx", { ...openOptions, network: tftNetwork() });
  await app.waitUntil(() => app.texts().some((text) => text.includes("tft:done")), { timeout: 60000 });
  const text = app.texts().join("\n");

  expect(text).toContain("versions:19.2.6202275@");
  expect(text).toContain(`window:19.2.6202275|${tftToday()}|`);
  expect(text).toContain("window.note:none");
  expect(text).toContain("window.badrange:100");
  expect(text).toContain("window.baddate:100");

  expect(text).toContain("rank.count:2");
  expect(text).toContain("rank.title:烬 · 8级D牌");
  expect(text).toContain("rank.tag:8级D牌");
  expect(text).toContain("rank.tier:A");
  expect(text).toContain("rank.avg:2.652");
  expect(text).toContain("rank.top4:87.98");
  expect(text).toContain("rank.top1:24.97");
  expect(text).toContain("rank.pick:0.5");
  expect(text).toContain("rank.sample:1706");
  expect(text).toContain("rank.mode:tft");
  expect(text).toContain("rank.heroes:加里奥,烬,奎桑提,卢锡安,梅尔,内瑟斯,史密奇,锤石,弗拉基米尔");
  expect(text).toContain("rank.carry:烬");
  expect(text).toContain("rank.traits:爵士乐,古典乐,法师,护卫,安可,主唱,心之钢,舞者,R&B");
  expect(text).toContain("rank.equips:DA_Deathblade,DA_InfinityEdge,DA_LastWhisper");
  expect(text).toContain(`rank.params:${PARAMS.champions}|10560,4;10534,3|100602|`);
  expect(text).toContain("rank.plain:true");

  expect(text).toContain("detail.found:true");
  expect(text).toContain("detail.name:古典乐 爵士乐 烬");
  expect(text).toContain("detail.heroes:烬,弗拉基米尔,锤石,史密奇,梅尔,奎桑提,加里奥,卢锡安,内瑟斯");
  expect(text).toContain("detail.carry:烬");
  expect(text).toContain("detail.traits:古典乐,爵士乐,法师,护卫,主唱,舞者,安可,心之钢,R&B");
  expect(text).toContain("detail.top4:90.92");
  expect(text).toContain("detail.top1:29.88");
  expect(text).toContain("detail.avg:2.5");
  expect(text).toContain("detail.sample:12071");
  expect(text).toContain("detail.dist:null");
  expect(text).toContain("detail.code:null");
  expect(text).toContain("detail.hexes:金蛋:1,DA_Warpath:2");
  expect(text).toContain("detail.hexicon:https://game.gtimg.cn/images/lol/act/img/tft/hex/da_goldenegg.png");
  expect(text).toContain("detail.equipnames:舞者纹章,DA_GuinsoosRagebladeRadiant");
  expect(text).toContain("detail.equipplay:DA_Mosher19_Emblem=6.43,DA_GuinsoosRagebladeRadiant=0.45,DA_Swiftstriker19_Emblem=0.09,DA_Hitmaker19_Emblem=0.1067");
  expect(text).toContain("detail.kheroes:烬,锤石");
  expect(text).toContain("detail.stars:1=5.52,2=91.61,3=3.05");
  expect(text).toContain("detail.builds:9:1");
  expect(text).toContain("detail.buildheroes:9");
  expect(text).toContain("detail.trend:0");

  expect(text).toContain("pos.count:1");
  expect(text).toContain("pos.hero:加里奥:3");
  expect(text).toContain("pos.spots:5,3 3,4");
  expect(text).toContain("pos.final:史密奇@7,2 奎桑提@2,3");
  expect(text).toContain("pos.extra:3:100606/内瑟斯/100632");

  expect(text).toContain("hero.count:3");
  expect(text).toContain("hero.name:蕾欧娜,奎桑提,加里奥");
  expect(text).toContain("hero.first:蕾欧娜:DA_Leona19:38.3:4.061:57.8");
  expect(text).toContain("hero.price:4");
  expect(text).toContain("hero.picture:set");
  expect(text).toContain("equip.count:2");
  expect(text).toContain("equip.name:石像鬼石板甲,鬼索的狂暴之刃");
  expect(text).toContain("equip.first:DA_GargoyleStoneplate:73.9:69.91");
  expect(text).toContain("trait.count:3");
  expect(text).toContain("trait.name:主唱,护卫,心之钢");
  expect(text).toContain("trait.first:DA_Frontman19:DA_Frontman19,2:54.98");

  expect(text).toContain("overview.total:340115");
  expect(text).toContain("overview.top4:54.24");
  expect(text).toContain("overview.top1:14.4");
  expect(text).toContain("overview.avg:4.285");
  expect(text).toContain("overview.level:8.612");
  expect(text).toContain("overview.rank:8:1=48971");
  expect(text).toContain("overview.levels:7");

  expect(text).toContain("group.total:1");
  expect(text).toContain("group.carry:烬");
  expect(text).toContain("group.unit.carry:烬");
  expect(text).toContain("group.unit.heroes:加里奥,烬,史密奇");
  expect(text).toContain("group.unit.augments:金蛋");
  expect(text).toContain("group.unit.equips:DA_Deathblade,DA_InfinityEdge,DA_BlueBuff,DA_Crownguard");
  expect(text).toContain("group.unit.params:100593,100602,100639|10560,4|100602|10516,2");

  expect(text).toContain("season.season:s19");
  expect(text).toContain("season.name:棱彩音乐盛典");
  expect(text).toContain("season.heroes:10");
  expect(text).toContain("season.hero:烬:4:DA_Encore19");
  expect(text).toContain("season.hero.picture:https://game.gtimg.cn/images/lol/act/img/tft/champions/da_jhin19.png");
  expect(text).toContain("season.equip:死亡之刃:成型装备");
  expect(text).toContain("season.synthesis:DA_Component_BFSword/DA_Component_BFSword");
  expect(text).toContain("season.hex:金蛋:3");
  expect(text).toContain("season.trait:古典乐:2:4");
  expect(text).toContain("season.lookup.hero:烬:烬");
  expect(text).toContain("season.lookup.equip:鬼索的狂暴之刃");
  expect(text).toContain("season.lookup.trait:古典乐");
  expect(text).toContain("season.lookup.hex:金蛋");
  expect(text).toContain("season.lookup.miss:true");
  expect(text).toContain("season.recipes:10");
  expect(text).toContain("season.seasons:s19,s18m18");
  expect(text).toContain("season.trait.desc:当至少有1个【护卫】还存活时");
  expect(text).toContain("season.trait.real:(2) 37 护甲 魔法抗性");
  expect(text).toContain("season.trait.kw:");
  expect(text).toContain("陷入迷醉。");
  expect(text).toContain("season.tokens:0");
  expect(text).not.toContain(":error:");
  expect(text).not.toContain("window.badrange:ok");
});

test("云顶并发加载：一处取消不影响同键调用，结果仍写缓存且不重复请求", async () => {
  const app = await open("./TftAbortHarness.tsx", { ...openOptions, network: tftNetwork() });
  await app.waitUntil(() => app.texts().some((text) => text.includes("abort:done")), { timeout: 60000 });
  const text = app.texts().join("\n");

  expect(text).toContain("abort.first:error:请求已取消");
  expect(text).not.toContain("abort.second:error");
  expect(text).toContain("abort.second:2:石像鬼石板甲");
  expect(text).toContain("abort.cached:2:石像鬼石板甲");
  const calls = tftProxyCalls(app.requests()).filter((call) => call.alias === "tft_equip_rank");
  expect(calls.length).toBe(1);
});

test("云顶站位坐标：官方阵容 x,y 与站位接口落成棋盘 row,col，描述占位符转可读中文", async () => {
  expect(tftBoardCell(5, 3)).toBe("2,5");
  expect(tftBoardCell(7, 4)).toBe("1,7");
  expect(tftBoardCell(1, 1)).toBe("4,1");
  expect(tftBoardCell(0, 0)).toBe("");
  expect(tftBoardCell(8, 2)).toBe("");
  expect(tftBoardCell(3, 5)).toBe("");

  expect(tftLocationCell("1,3")).toBe("1,3");
  expect(tftLocationCell("4,2")).toBe("4,2");
  expect(tftLocationCell("0,0")).toBe("");
  expect(tftLocationCell("5,2")).toBe("");
  expect(tftLocationCell("2,8")).toBe("");
  expect(tftLocationCell("")).toBe("");

  const cells = tftPositionCells({
    params: "p",
    positions: [
      {
        heroId: "100593",
        name: "加里奥",
        price: 3,
        spots: [
          { rank: 2, x: 3, y: 4, useRate: 11.2, winRate: 28.8, score: 0.2 },
          { rank: 1, x: 5, y: 3, useRate: 14.1, winRate: 32.5, score: 0.23 },
        ],
      },
      {
        heroId: "100602",
        name: "烬",
        price: 4,
        spots: [{ rank: 1, x: 5, y: 3, useRate: 2.1, winRate: 20, score: 0.1 }],
      },
    ],
    finalPositions: [
      { heroId: "100639", name: "史密奇", rank: 1, x: 7, y: 2, score: 0.23 },
    ],
    excessive: [],
  });
  expect(cells["100593"]).toBe("2,5");
  expect(cells["100602"]).toBeUndefined();
  expect(cells["100639"]).toBe("3,7");

  expect(tftStatText("37 %i:scaleArmor%%i:scaleMR%")).toBe("37 护甲 魔法抗性");
  expect(tftStatText("20% %i:scaleAS%，8% %i:scaleSV%")).toBe("20% 攻击速度，8% 全能吸血");
  expect(tftStatText("1%%i:scaleHealth%，1%%i:scaleDA%")).toBe("1% 生命值，1% 伤害增幅");
  expect(tftStatText("未知 %i:scaleUnknown% 保留")).toBe("未知 保留");
  expect(tftStatText("没有占位符的说明")).toBe("没有占位符的说明");
});

test("云顶错误分级：受限、上游异常与网络问题给出不同中文提示", async () => {
  expect(errorText(new TftError("tft_augment_rank 访问受限（result=101）：白名单未放开", 101))).toBe(
    "该数据接口暂不可用，请稍后再试。",
  );
  expect(errorText(new TftError("tft_lineup_rank 参数错误（result=100）：请求参数无效", 100))).toBe(
    "数据接口返回异常，请稍后再试。",
  );
  expect(errorText(new TftError("tft_lineup_rank 调用失败 result=500：上游异常", 500))).toBe(
    "数据接口返回异常，请稍后再试。",
  );
  expect(errorText(new TftError("统计版本列表为空，无法确定版本"))).toBe("请检查网络连接后重试。");
  expect(errorText(new Error("请求已取消"))).toBe("请检查网络连接后重试。");
  expect(errorText(new Error("HTTP 502：https://example.com/secret"))).toBe("请检查网络连接后重试。");
});

test("云顶统计窗口：今天不在任何版本区间时回退到版本末日并带说明", async () => {
  const app = await open("./TftWindowHarness.tsx", { ...openOptions, network: tftNetwork({ past: true }) });
  await app.waitUntil(() => app.texts().some((text) => text.includes("done")), { timeout: 30000 });
  const text = app.texts().join("\n");

  expect(text).toContain("versions:18.1.1000000@2020-01-01~2020-01-01,16.9.9999999@2019-12-01~2019-12-31");
  expect(text).toContain("window:18.1.1000000|2020-01-01|2020-01-01|2020-01-01");
  expect(text).toContain("note:今天 ");
  expect(text).toContain("已回退到 2020-01-01");
  expect(text).toContain("版本 18.1.1000000");
});

function trendCompPoints(text: string, name: string): { count: number; points: string[] } {
  const line = text.split("\n").find((item) => item.startsWith(`comp:${name}|`));
  if (!line) throw new Error(`缺少云顶趋势阵容行：${name}`);
  const parts = line.split("|");
  return { count: Number(parts[1]), points: parts[2].split(",") };
}

test("云顶阵容趋势：逐日拉 7 天排行拼日点、按当日所属版本查询、同日同键留样本最大", async () => {
  const app = await open("./TftTrendsHarness.tsx", {
    ...openOptions,
    network: tftTrendNetwork(),
    storage: { "golden-cc.platform": "tft" },
  });
  await app.waitUntil(() => app.texts().some((text) => text.includes("platform:tft")), { timeout: 30000 });
  await app.press("role:button[跑云顶趋势]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("trends:done")), { timeout: 120000 });
  const text = app.texts().join("\n");
  const days = tftTrendDays();

  expect(text).toContain("trends:supported:tft");
  expect(text).toContain(`result:0|${TFT_TREND_NEW_VERSION}|3|0`);

  const calls = tftProxyCalls(app.requests()).filter((call) => call.alias === "tft_lineup_rank");
  expect(calls.length).toBe(7);
  expect(calls.map((call) => call.params["stime"])).toEqual(days);
  expect(calls.map((call) => call.params["etime"])).toEqual(days);
  expect(calls.map((call) => call.params["version"])).toEqual([
    TFT_TREND_OLD_VERSION,
    TFT_TREND_OLD_VERSION,
    TFT_TREND_OLD_VERSION,
    TFT_TREND_OLD_VERSION,
    TFT_TREND_NEW_VERSION,
    TFT_TREND_NEW_VERSION,
    TFT_TREND_NEW_VERSION,
  ]);
  expect(calls.every((call) => call.params["limit"] === "100")).toBe(true);

  const lineA = trendCompPoints(text, "烬 · 8级D牌");
  expect(lineA.count).toBe(7);
  expect(lineA.points.length).toBe(7);
  expect(lineA.points[0]).toBe(`${days[0]}:1000:50:51.2:4`);
  expect(lineA.points[3]).toBe(`${days[3]}:1000:53:55:3.9`);
  expect(lineA.points[6]).toBe(`${days[6]}:1000:56:60:3.8`);
  expect(lineA.points.every((point) => point.split(":")[1] === "1000")).toBe(true);

  const lineB = trendCompPoints(text, "烬 · 9级成型");
  expect(lineB.count).toBe(7);
  expect(lineB.points.join(",")).toBe(
    days
      .map((day, index) => {
        const head = index <= 2;
        const tail = index >= 4;
        const top4 = tail ? 55 : head ? 60 : 58;
        const pick = tail ? 25 : head ? 30.5 : 28;
        const avg = tail ? 3.7 : head ? 3.5 : 3.6;
        return `${day}:1000:${top4}:${pick}:${avg}`;
      })
      .join(","),
  );

  const lineC = trendCompPoints(text, "烬 · 快速上分");
  expect(lineC.count).toBe(7);
  expect(lineC.points.join(",")).toBe(days.map((day) => `${day}:1000:55:20.1:4`).join(","));

  expect(text).toContain(
    "rows:top4:烬 · 8级D牌=6/56/60/56/3.8,烬 · 快速上分=0/55/20.1/55/4,烬 · 9级成型=-5/55/25/55/3.7",
  );
  expect(text).toContain(
    "rows:pick:烬 · 8级D牌=8.8/60/60/56/3.8,烬 · 快速上分=0/20.1/20.1/55/4,烬 · 9级成型=-5.5/25/25/55/3.7",
  );
  expect(text).toContain(
    "rows:place:烬 · 8级D牌=0.2/3.8/60/56/3.8,烬 · 快速上分=0/4/20.1/55/4,烬 · 9级成型=-0.2/3.7/25/55/3.7",
  );
  expect(text).toContain("rows:jccpick:0");

  const elapsed = Number(/elapsed:(\d+)/.exec(text)?.[1] ?? 0);
  expect(elapsed).toBeGreaterThan(6000);
});
