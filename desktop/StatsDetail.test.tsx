import { expect, open, test } from "nsh/test";
import {
  equipDescriptionParts,
  hexDescriptionParts,
  hexHeroes,
  splitSentences,
  traitDescriptionParts,
  traitTiers,
} from "./src/data/statInfo";

const emptyVideos = {
  "GET https://api.bilibili.com/x/frontend/finger/spi": {
    body: { code: 0, data: { b_3: "TEST-B3", b_4: "TEST-B4" } },
  },
  "GET https://api.bilibili.com/x/web-interface/search/type*": {
    body: { code: 0, data: { result: [] } },
  },
};

test("描述拆句：句号、分号、换行与连续空格都切开，去重后保留句末标点", () => {
  expect(splitSentences("甲。乙；  丙\n丁")).toEqual(["甲。", "乙；", "丙", "丁"]);
  expect(splitSentences("   ")).toEqual([]);
  expect(splitSentences("只有一句")).toEqual(["只有一句"]);

  expect(equipDescriptionParts(undefined)).toEqual([]);
  expect(
    equipDescriptionParts({
      id: "1",
      name: "红霸符",
      basicDesc: "+45%攻击速度",
      desc: "+45%攻击速度。攻击造成灼烧。  灼烧：每秒造成真实伤害",
    }),
  ).toEqual(["+45%攻击速度。", "攻击造成灼烧。", "灼烧：每秒造成真实伤害。"]);

  expect(hexDescriptionParts(undefined)).toEqual([]);
  expect(
    hexDescriptionParts({
      id: "1",
      name: "花到上头",
      desc: "你不再获得利息，但每个回合获得3金币。  利息是每储存10金币时的额外金币。",
    }),
  ).toEqual(["你不再获得利息，但每个回合获得3金币。", "利息是每储存10金币时的额外金币。"]);
});

test("羁绊说明：官方重复串的「当前客串」解析成去重后的 picks", () => {
  const parts = traitDescriptionParts([
    {
      id: "86060101",
      checkId: "527",
      name: "音乐总监",
      level: "1",
      num: "1",
      prefix:
        "在【娑娜】登场时，选择一支要客串的乐队。  【娑娜】会将额外物理加成转化为法术加成。  当前客串：当前客串：K/DA当前客串：五杀乐队当前客串：K/DA",
    },
  ]);
  expect(parts.lines).toEqual([
    "在【娑娜】登场时，选择一支要客串的乐队。",
    "【娑娜】会将额外物理加成转化为法术加成。",
  ]);
  expect(parts.picks).toEqual(["K/DA", "五杀乐队"]);
  expect(parts.lines.join(" ")).not.toContain("当前客串");
  expect(traitDescriptionParts([])).toEqual({ lines: [], picks: [] });
  expect(traitDescriptionParts([{ id: "1", name: "爵士乐", prefix: "每拥有 1 个激活羁绊，队伍获得加成。" }])).toEqual({
    lines: ["每拥有 1 个激活羁绊，队伍获得加成。"],
    picks: [],
  });
});

test("海克斯详情：没有核心占比，没有视频时整块不出现", async () => {
  const app = await open("./StatsDetailHarness.tsx", {
    width: 1280,
    height: 900,
    platform: "windows",
    network: emptyVideos,
  });
  await app.waitFor("适用阶段");
  await app.waitFor("视频讲解", { state: "gone" });
  const texts = app.texts();
  expect(texts).not.toContain("核心占比");
  expect(texts).not.toContain("暂无相关视频");
  expect(texts).toContain("前四率");
  expect(texts).toContain("登顶率");
  expect(texts).toContain("出场率");
});

test("羁绊详情：hero 带所属英雄，描述分句 + 当前客串 chips，单档不重复说明", async () => {
  const app = await open("./StatsDetailGuestHarness.tsx", {
    width: 1280,
    height: 900,
    platform: "windows",
    network: emptyVideos,
  });
  await app.waitFor("音乐总监");
  await app.waitFor("当前客串");
  await app.waitFor("视频讲解", { state: "gone" });
  const texts = app.texts();
  const opening = "在【娑娜】登场时，选择一支要客串的乐队，从而获得该乐队的特质/职业。";
  const second = "【娑娜】会将所有额外物理加成和攻击速度转化为法术加成。";
  expect(texts.filter((text) => text === opening).length).toBe(1);
  expect(texts.filter((text) => text === second).length).toBe(1);
  for (const pick of ["K/DA", "五杀乐队", "真实伤害", "离子火花", "心之钢"]) {
    expect(texts).toContain(pick);
  }
  expect(texts.some((text) => text.includes("当前客串："))).toBe(false);
  expect(texts).not.toContain("核心占比");
  expect(texts).toContain("1 档");
  expect(app.count("label:棱彩档")).toBe(1);
  const heroes = app.layout("text:所属英雄");
  const tiers = app.layout("text:激活档位");
  expect(heroes).not.toBeNull();
  expect(tiers).not.toBeNull();
  if (heroes && tiers) expect(tiers.y).toBeGreaterThan(heroes.y);
});

const network = {
  "GET https://api.bilibili.com/x/frontend/finger/spi": {
    body: { code: 0, data: { b_3: "TEST-B3", b_4: "TEST-B4" } },
  },
  "GET https://api.bilibili.com/x/web-interface/search/type*": {
    body: {
      code: 0,
      data: {
        result: [
          {
            bvid: "BV1HEXVID",
            title: "升级咯！海克斯讲解 金铲铲",
            pic: "//i0.hdslb.com/bfs/archive/hex.jpg",
            author: "测试作者",
            duration: "2:30",
            play: 1000,
            pubdate: 1798700000,
            tag: "金铲铲之战,海克斯",
          },
        ],
      },
    },
  },
};

test("StatsDetail：视频讲解在底部卡片区，页头不再有看视频按钮", async () => {
  const app = await open("./StatsDetailHarness.tsx", {
    width: 1280,
    height: 900,
    platform: "windows",
    network,
  });
  await app.waitFor("适用阶段");
  await app.waitFor("播放视频：升级咯！海克斯讲解 金铲铲");
  expect(app.count("label:视频讲解：升级咯！")).toBe(0);
  const stage = app.layout("text:适用阶段");
  const video = app.layout("text:视频讲解");
  expect(stage).not.toBeNull();
  expect(video).not.toBeNull();
  if (stage && video) expect(video.y).toBeGreaterThan(stage.y);
});

test("羁绊档位数据：带上官方档位色与官方图标，缺图缺色回退", async () => {
  const tiers = traitTiers([
    {
      id: "1",
      checkId: "507",
      name: "K/DA",
      level: "1",
      num: "3",
      color: "1",
      picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_kda.png",
      desc2: "(3)甲 (5)乙 (7)丙",
    },
    {
      id: "2",
      checkId: "507",
      name: "K/DA",
      level: "2",
      num: "5",
      color: "2",
      icon_dark: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_kda_dark.png",
      desc2: "(3)甲 (5)乙 (7)丙",
    },
    { id: "3", checkId: "507", name: "K/DA", level: "3", num: "7", color: "3", desc2: "(3)甲 (5)乙 (7)丙" },
  ]);
  expect(tiers.map((tier) => tier.threshold)).toEqual(["3", "5", "7"]);
  expect(tiers.map((tier) => tier.color)).toEqual(["1", "2", "3"]);
  expect(tiers.map((tier) => tier.text)).toEqual(["甲", "乙", "丙"]);
  expect(tiers[0].picture).toContain("s19_trait_icon_kda.png");
  expect(tiers[1].picture).toContain("s19_trait_icon_kda_dark.png");
  expect(tiers[2].picture).toBe(tiers[0].picture);

  const single = traitTiers([
    { id: "9", checkId: "534", name: "风仙子", level: "1", num: "1", desc2: "丁" },
  ]);
  expect(single[0].color).toBe("5");
  expect(single[0].threshold).toBe("1");
  expect(single[0].text).toBe("丁");
  expect(single[0].picture).toBe("");

  const everyLevel = traitTiers([
    { id: "4", checkId: "500", name: "甲", level: "1", num: "2" },
    { id: "5", checkId: "500", name: "甲", level: "2", num: "4" },
    { id: "6", checkId: "500", name: "甲", level: "3", num: "6" },
  ]);
  expect(everyLevel.map((tier) => tier.color)).toEqual(["1", "2", "3"]);
});

test("羁绊详情：激活档位每档只用官方档位六边形（阈值压在图上），不再重复羁绊图与自绘色环", async () => {
  const app = await open("./StatsDetailTraitHarness.tsx", {
    width: 1280,
    height: 900,
    platform: "windows",
    network,
  });
  await app.waitFor("激活档位");
  await app.waitFor("青铜档");
  expect(app.count("label:青铜档")).toBe(1);
  expect(app.count("label:白银档")).toBe(4);
  expect(app.count("label:黄金档")).toBe(1);
  expect(app.count("label:棱彩档")).toBe(0);

  const texts = app.texts();
  for (const threshold of ["3", "5", "7", "10", "13", "15"]) {
    expect(texts).toContain(threshold);
  }
  expect(texts.some((text) => text.includes("POP/STARS"))).toBe(true);
  expect(app.count("label:棱彩档")).toBe(0);

  const first = app.layout("label:青铜档");
  const second = app.layout("label:白银档 >> nth=0");
  const number = app.layout("text:3");
  expect(first).not.toBeNull();
  expect(second).not.toBeNull();
  if (first && second) {
    expect(Math.round(first.width)).toBe(35);
    expect(Math.round(first.height)).toBe(40);
    expect(Math.round(second.width)).toBe(35);
    expect(Math.round(second.height)).toBe(40);
    expect(Math.round(second.x)).toBe(Math.round(first.x));
    expect(second.y).toBeGreaterThan(first.y);
    if (number) {
      expect(number.x).toBeGreaterThanOrEqual(first.x);
      expect(number.x + number.width).toBeLessThanOrEqual(first.x + first.width);
      expect(number.y).toBeGreaterThanOrEqual(first.y);
      expect(number.y + number.height).toBeLessThanOrEqual(first.y + first.height);
    }
  }
});

const hexComps = [
  {
    compId: "126",
    name: "6护卫",
    sampleCount: 100,
    avgPlacement: 2.84,
    top4Rate: 82.76,
    heroes: [
      { id: "2419", heroId: "3566", heroName: "奎桑提", heroType: 0, isCarry: false, isSubCarry: false, isCore: false, price: 3 },
      { id: "2420", heroId: "2567", heroName: "萨勒芬妮", heroType: 0, isCarry: false, isSubCarry: false, isCore: true, price: 2 },
    ],
    traits: [{ id: "84770103", name: "护卫" }],
    equips: [],
  },
  {
    compId: "127",
    name: "音乐总监",
    sampleCount: 40,
    avgPlacement: 3.2,
    top4Rate: 70.2,
    heroes: [
      { id: "2421", heroId: "3566", heroName: "奎桑提", heroType: 0, isCarry: false, isSubCarry: false, isCore: false, price: 3 },
      { id: "2422", heroId: "2563", heroName: "烈娜塔戈拉斯克", heroType: 0, isCarry: true, isSubCarry: false, isCore: true, price: 2 },
    ],
    traits: [{ id: "85700101", name: "古典乐" }],
    equips: [],
  },
];

const hexNetwork = {
  ...emptyVideos,
  "GET https://www.dataj.cc/api/web/gamedata/gameVersion?setId=19": {
    body: { code: 200, data: [{ gameVersion: "19.2d", startTime: "2026-12-24T01:00:00.000Z" }] },
  },
  "GET https://www.dataj.cc/api/web/stats/hex/3137/comps?setId=19&gameVersion=19.2d": {
    body: { code: 200, data: hexComps },
  },
};

const hexCompRows = [
  {
    compId: "126",
    name: "6护卫",
    sampleCount: 100,
    heroes: [
      { heroId: "3566", name: "奎桑提", price: 3 },
      { heroId: "2567", name: "萨勒芬妮", price: 2, isCore: true },
    ],
  },
  {
    compId: "127",
    name: "音乐总监",
    sampleCount: 40,
    heroes: [
      { heroId: "3566", name: "奎桑提", price: 3 },
      { heroId: "2563", name: "烈娜塔戈拉斯克", price: 2, isCarry: true },
    ],
  },
];

test("海克斯推荐英雄：按阵容样本加权聚合、降序截断，头像按官方 id 与名称兜底", () => {
  const season = {
    mode: "19",
    season: "S20",
    channel: "11",
    officialVersion: "19.19.4",
    seasonName: "棱彩音乐盛典",
    heroes: {
      "13558": {
        id: "13558",
        name: "奎桑提",
        picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/s19_head_ksante.png",
      },
      "12563": {
        id: "12563",
        name: "烈娜塔·戈拉斯克",
        picture: "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/s19_head_renata.png",
      },
    },
    equips: {},
    traits: {},
    hexes: {},
  };
  const heroes = hexHeroes(hexCompRows, season);
  expect(heroes.map((hero) => hero.name)).toEqual(["奎桑提", "萨勒芬妮", "烈娜塔戈拉斯克"]);
  expect(heroes.map((hero) => hero.sampleCount)).toEqual([140, 100, 40]);
  expect(heroes[0].picture).toContain("s19_head_ksante.png");
  expect(heroes[0].price).toBe(3);
  expect(heroes[2].picture).toContain("s19_head_renata.png");
  expect(heroes[1].picture).toBeUndefined();
  expect(hexHeroes(hexCompRows, season, 2).map((hero) => hero.name)).toEqual(["奎桑提", "萨勒芬妮"]);
  expect(hexHeroes(hexCompRows, null)[0].picture).toBeUndefined();
  expect(hexHeroes([], season)).toEqual([]);
  expect(
    hexHeroes(
      [
        {
          compId: "9",
          name: "空样本",
          sampleCount: 0,
          heroes: [{ heroId: "3566", name: "奎桑提", price: 3 }],
        },
      ],
      season,
    ),
  ).toEqual([]);
});

test("海克斯详情：推荐英雄区块在指标条下方、适用阶段上方，只出头像与名字", async () => {
  const app = await open("./StatsDetailHexHarness.tsx", {
    width: 1280,
    height: 900,
    platform: "windows",
    network: hexNetwork,
  });
  await app.waitFor("推荐英雄");
  await app.waitFor("适用阶段");
  await app.waitFor("视频讲解", { state: "gone" });
  const texts = app.texts();
  const names = ["奎桑提", "萨勒芬妮", "烈娜塔戈拉斯克"];
  for (const name of names) {
    expect(texts).toContain(name);
  }
  const lefts = names.map((name) => app.layout(`text:${name}`)?.x ?? Number.NaN);
  for (let index = 1; index < lefts.length; index += 1) {
    expect(lefts[index]).toBeGreaterThan(lefts[index - 1]);
  }
  expect(texts.some((text) => text.includes("套阵容"))).toBe(false);
  expect(texts.filter((text) => /^\d+\s*名/.test(text))).toEqual([]);
  expect(texts).not.toContain("样本 140");
  expect(texts).not.toContain("样本 100");
  expect(texts).not.toContain("样本 40");
  const strip = app.layout("text:前四率");
  const heroes = app.layout("text:推荐英雄");
  const stage = app.layout("text:适用阶段");
  expect(strip).not.toBeNull();
  expect(heroes).not.toBeNull();
  expect(stage).not.toBeNull();
  if (strip && heroes && stage) {
    expect(heroes.y).toBeGreaterThan(strip.y);
    expect(stage.y).toBeGreaterThan(heroes.y);
  }
});

test("海克斯详情：推荐英雄接口失败或没有阵容时整块不渲染，主内容照常", async () => {
  const app = await open("./StatsDetailHexHarness.tsx", {
    width: 1280,
    height: 900,
    platform: "windows",
    network: {
      ...emptyVideos,
      "GET https://www.dataj.cc/api/web/gamedata/gameVersion?setId=19": {
        body: { code: 200, data: [{ gameVersion: "19.2d", startTime: "2026-12-24T01:00:00.000Z" }] },
      },
      "GET https://www.dataj.cc/api/web/stats/hex/3137/comps?setId=19&gameVersion=19.2d": {
        status: 404,
        body: "not found",
      },
    },
  });
  await app.waitFor("适用阶段");
  await app.waitFor("视频讲解", { state: "gone" });
  await app.wait(400);
  const texts = app.texts();
  expect(texts).not.toContain("推荐英雄");
  expect(texts).toContain("适用阶段");
  expect(texts).toContain("前四率");
});
