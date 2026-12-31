/** 详情页集成：页头不再有「看视频」，视频预览区位于内容底部。 */
import { expect, open, test } from "nsh/test";
import { traitTiers } from "./src/data/statInfo";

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

test("羁绊详情：激活档位每档用官方图标与官方档位色，不是自绘灰圈", async () => {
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
  expect(first).not.toBeNull();
  expect(second).not.toBeNull();
  if (first && second) {
    expect(Math.round(first.width)).toBe(40);
    expect(Math.round(first.height)).toBe(40);
    expect(second.y).toBeGreaterThan(first.y);
  }
});
