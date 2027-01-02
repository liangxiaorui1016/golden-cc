import { expect, open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";
import { TFT_LINEUP_URL, TFT_NEWS_DETAIL_URL, TFT_NEWS_LIST_URL } from "./tft-fixtures";
import { tftNetwork, tftProxyCalls, tftUrlCalls, urlQuery } from "./tft-network";

const FILTERS = JSON.stringify([
  { type: "hero", key: "DA_Zeri19" },
  { type: "equip", key: "DA_Component_BFSword" },
  { type: "trait", key: "DA_Frontman19" },
  { type: "augment", key: "DA_LevelUp" },
]);

async function sourcesText() {
  const app = await open("./TftSourcesHarness.tsx", { ...openOptions, network: tftNetwork() });
  await app.waitUntil(() => app.texts().some((text) => text.includes("sources:done")), { timeout: 90000 });
  return { app, text: app.texts().join("\n") };
}

test("云顶检索条件：四类条件序列化为 DA_ 键并按 AND 请求掌盟", async () => {
  const { app, text } = await sourcesText();

  expect(text).toContain(`filters:${FILTERS}`);
  expect(text).toContain("filters.empty:[]");
  expect(text).toContain("filters.blank:[]");

  const calls = tftProxyCalls(app.requests());
  const explorer = calls.find((call) => call.params["filterOptions"] === FILTERS);
  expect(explorer?.alias).toBe("tft_lineup_rank");
  expect(explorer?.versionId).toBe("v1");
  expect(explorer?.params["minSampleSize"]).toBe("10");
  expect(explorer?.params["limit"]).toBe("100");
  expect(explorer?.params["tier"]).toBe("");
  expect(explorer?.params["level"]).toBe("");
  expect(explorer?.params["queueId"]).toBe('["1100"]');
  expect(explorer?.headers["origin"]).toBe("https://lol.qq.com");
  expect(explorer?.headers["referer"]).toBe("https://lol.qq.com/");

  const other = calls.find((call) => call.params["filterOptions"]?.includes("DA_ZeroSample"));
  expect(other?.params["filterOptions"]).toBe(JSON.stringify([{ type: "hero", key: "DA_ZeroSample" }]));
});

test("云顶检索归一化：行归一化复用阵容排行，overview 按 comp_s 加权，零样本返回空", async () => {
  const { text } = await sourcesText();

  expect(text).toContain("ex.version:19.2.6202275");
  expect(text).toContain("ex.setId:0");
  expect(text).toContain("ex.count:2");
  expect(text).toContain("ex.overview:4000|3.75|75|17.5");
  expect(text).toContain("ex.first:烬 · 8级D牌|1000|A|3|0.6|0.1");
  expect(text).toContain("ex.heroes:加里奥,烬,奎桑提,卢锡安,梅尔,内瑟斯,史密奇,锤石,弗拉基米尔");
  expect(text).toContain("ex.empty:null|1|0");
  expect(text).not.toContain("ex.error:");
});

test("云顶检索下拉项：来自赛季静态表，按 DA_ 键去重且可回查中文名", async () => {
  const { text } = await sourcesText();

  expect(text).toContain("choices:10|10|9|1");
  expect(text).toContain("choices.unique:10|10|9|1");
  expect(text).toContain("choices.hero:true");
  expect(text).toContain("choices.trait:true");
  expect(text).toContain("choices.equip:true");
  expect(text).toContain("choices.augment:DA_GoldenEgg=金蛋");
  expect(text).toContain('choices.empty:{"hero":[],"equip":[],"trait":[],"augment":[]}');
  expect(text).not.toContain("choices.error:");
});

test("云顶推荐阵容：详情字符串宽松解析，站位/羁绊/攻略字段按 OfficialLineupDetail 落地", async () => {
  const { app, text } = await sourcesText();

  expect(text).toContain("lenient.object:对象直返");
  expect(text).toContain("lenient.text:正常");
  expect(text).toContain("lenient.ctrl:前/后");
  expect(text).toContain("lenient.bad:0");
  expect(text).toContain("lenient.blank:0");
  expect(text).toContain("lenient.number:0");
  expect(text).toContain('detail.direct:"直接构造"|8|0|0|""');

  expect(text).toContain('lineups.url:""');
  expect(text).toContain("lineups.count:2");
  expect(text).toContain(
    'lineups.first:14458|【爵士95】3爵士乐3迅击鼓手2电子舞曲|公众号云顶小猪|SS|2026-12-16 11:22:37|0|""',
  );
  expect(text).toContain('lineups.second:14459|【护卫95】4护卫2秘术|none|none|""');
  expect(text).toContain("lineups.levels:6,8,9");
  expect(text).toContain(
    "lineups.units9:100593@1,3:DA_GargoyleStoneplate:sub:2 100602@7,2:DA_Deathblade,DA_InfinityEdge:carry:3",
  );
  expect(text).toContain("lineups.primary:100593");
  expect(text).toContain("lineups.y21:100616|100611");
  expect(text).toContain("lineups.contact:DA_Jazz19:爵士乐:race:3 10560:古典乐:job:4");
  expect(text).toContain("lineups.hexbuff:DA_LevelUp,DA_AllThatShimmers|");
  expect(text).toContain("lineups.early:2|前期过渡：用 加里奥 带装备。|2-1上3人口");
  expect(text).toContain("lineups.tag:运营|8级大成，爵士乐拉满");
  expect(text).toContain("lineups.replace:DA_InfinityEdge|DA_LastWhisper");
  expect(text).toContain("lineups.extra:8|2-1|3-2|1,2,3");
  expect(text).toContain("lineups.heroReplace:100602>100654");
  expect(text).toContain("lineups.second.levels:9");
  expect(text).toContain("lineups.second.early:前期/过渡");
  expect(text).toContain("lineups.second.hex:|DA_Warpath");

  expect(text).toContain("lineup.found:【爵士95】3爵士乐3迅击鼓手2电子舞曲");
  expect(text).toContain("lineup.missing:true");
  expect(text).toContain("lineup.blank:true");
  expect(text).not.toContain("lineups.error:");

  const lineup = tftUrlCalls(app.requests(), TFT_LINEUP_URL);
  expect(lineup.length).toBe(1);
  expect(text).not.toContain("lineup_detail_total.json");
});

test("云顶公告：签名与请求参数对齐腾讯 CMC，正文缺失时回退摘要", async () => {
  const { app, text } = await sourcesText();

  expect(text).toContain("news.sign:1ac5a2eeef2483edb98e3f957003afca");
  expect(text).toContain("news.sign.round:1ac5a2eeef2483edb98e3f957003afca");
  expect(text).toContain("news.list:3284|20|10|2");
  expect(text).toContain(
    "news.first:3581515278814827112|云顶之弈 19.6 版本更新公告|云顶之弈运营团队|2026-12-28 10:00:00|1767000000",
  );
  expect(text).toContain("news.second:none");
  expect(text).toContain(
    "news.detail:3581515278814827112|云顶之弈 19.6 版本更新公告|云顶之弈运营团队|2026-12-28 10:00:00|1767000000",
  );
  expect(text).toContain("news.html:set");
  expect(text).toContain("news.text:亲爱的弈士：/本次更新调整了烬的技能数值。");
  expect(text).toContain("news.fallback:empty|只有摘要/第二行");
  expect(text).not.toContain("news.error:");

  const lists = tftUrlCalls(app.requests(), TFT_NEWS_LIST_URL);
  expect(lists.length).toBe(1);
  const listQuery = urlQuery(lists[0].url);
  expect(listQuery["serviceId"]).toBe("245");
  expect(listQuery["source"]).toBe("zm");
  expect(listQuery["tagids"]).toBe("118531");
  expect(listQuery["typeids"]).toBe("1");
  expect(listQuery["logic"]).toBe("and");
  expect(listQuery["start"]).toBe("20");
  expect(listQuery["limit"]).toBe("10");

  const details = tftUrlCalls(app.requests(), TFT_NEWS_DETAIL_URL);
  expect(details.length).toBe(2);
  const detailQuery = urlQuery(details[0].url);
  expect(detailQuery["ibiz"]).toBe("245");
  expect(detailQuery["source"]).toBe("zm");
  expect(detailQuery["subBiz"]).toBe("0");
  expect(detailQuery["detailFlag"]).toBe("1");
  expect(/^[0-9a-f]{32}$/.test(detailQuery["sign"] ?? "")).toBe(true);
  expect(detailQuery["id"]).toBe("3581515278814827112");
});
