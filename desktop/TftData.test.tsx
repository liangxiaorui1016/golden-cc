import { expect, open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";
import { tftCallOf, tftNetwork, tftProxyCalls } from "./tft-network";
import {
  TFT_QUEUE_ID,
  TFT_TIER_PART_ALL,
  TFT_TIME_TYPE_DETAIL,
  TFT_TIME_TYPE_GROUP,
  TFT_VERSION_ID,
  TFT_VERSION_ID_GROUP,
  TftError,
  tftAugmentStats,
  tftNormalizeDate,
  tftParamsKey,
  tftParseParamsKey,
  tftToday,
} from "./src/data/tft";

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
  expect(text).toContain("rank.top4:0.8798");
  expect(text).toContain("rank.top1:0.2497");
  expect(text).toContain("rank.pick:0.005");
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
  expect(text).toContain("detail.top4:0.9092");
  expect(text).toContain("detail.top1:0.2988");
  expect(text).toContain("detail.avg:2.5");
  expect(text).toContain("detail.sample:12071");
  expect(text).toContain("detail.dist:null");
  expect(text).toContain("detail.code:null");
  expect(text).toContain("detail.hexes:金蛋:1,DA_Warpath:2");
  expect(text).toContain("detail.hexicon:https://game.gtimg.cn/images/lol/act/img/tft/hex/da_goldenegg.png");
  expect(text).toContain("detail.equipnames:舞者纹章,DA_GuinsoosRagebladeRadiant");
  expect(text).toContain("detail.equipplay:null");
  expect(text).toContain("detail.kheroes:烬,锤石");
  expect(text).toContain("detail.stars:1=0.0552,2=0.9161,3=0.0305");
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
  expect(text).toContain("hero.first:蕾欧娜:DA_Leona19:0.383:4.061:0.578");
  expect(text).toContain("hero.price:4");
  expect(text).toContain("hero.picture:set");
  expect(text).toContain("equip.count:2");
  expect(text).toContain("equip.name:石像鬼石板甲,鬼索的狂暴之刃");
  expect(text).toContain("equip.first:DA_GargoyleStoneplate:0.739:0.6991");
  expect(text).toContain("trait.count:3");
  expect(text).toContain("trait.name:主唱,护卫,心之钢");
  expect(text).toContain("trait.first:DA_Frontman19:DA_Frontman19,2:0.5498");

  expect(text).toContain("overview.total:340115");
  expect(text).toContain("overview.top4:0.5424");
  expect(text).toContain("overview.top1:0.144");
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
  expect(text).not.toContain(":error:");
  expect(text).not.toContain("window.badrange:ok");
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
