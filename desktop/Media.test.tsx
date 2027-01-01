import { expect, open, test } from "nsh/test";
import {
  bilibiliSearchUrl,
  filterVideoSearchResults,
  parseVideoSearchResult,
  videoFor,
  type CuratedVideo,
} from "./src/data/media";
import type { OfficialSeason } from "./src/data/types";

const appOptions = { width: 1280, height: 900, platform: "windows" as const };

const spiResponse = {
  body: { code: 0, data: { b_3: "TEST-B3", b_4: "TEST-B4" } },
};

const searchBody = {
  body: {
    code: 0,
    data: {
      result: [
        {
          bvid: "BV1TESTVID",
          title: '<em class="keyword">石像鬼石板甲</em> &amp; 讲解',
          pic: "//i0.hdslb.com/bfs/archive/cover.jpg",
          author: "测试作者",
          duration: "4:20",
          play: "12345",
          pubdate: 1798700000,
          tag: "金铲铲之战,装备",
        },
        {
          bvid: "BV1OTHER",
          title: "梦战百科 石像鬼外套",
          pic: "//i0.hdslb.com/bfs/archive/other.jpg",
          author: "其它游戏",
          duration: "1:00",
          play: 999999,
          pubdate: 1798700000,
          tag: "梦幻模拟战",
        },
      ],
    },
  },
};

function mediaRoutes(overrides: Record<string, unknown> = {}) {
  return {
    "GET https://api.bilibili.com/x/frontend/finger/spi": spiResponse,
    "GET https://api.bilibili.com/x/web-interface/search/type*": searchBody,
    "GET https://api.bilibili.com/x/web-interface/view*": {
      body: { code: 0, data: { cid: 123456 } },
    },
    "GET https://api.bilibili.com/x/player/playurl*": {
      body: {
        code: 0,
        data: { durl: [{ url: "https://example.com/demo.mp4" }] },
      },
    },
    ...overrides,
  };
}

test("bilibiliSearchUrl：按「名称 + 金铲铲 + 标签」编码，特殊字符不丢失", () => {
  const url = bilibiliSearchUrl("石像鬼石板甲", "装备");
  expect(url).toBe(
    "https://search.bilibili.com/video?keyword=" +
      encodeURIComponent("石像鬼石板甲 金铲铲 装备"),
  );
  expect(url).toContain("%E7%9F%B3%E5%83%8F%E9%AC%BC%E7%9F%B3%E6%9D%BF%E7%94%B2");
  expect(url).toContain(encodeURIComponent("金铲铲"));
  expect(bilibiliSearchUrl("升级咯！", "海克斯")).toContain(encodeURIComponent("升级咯！"));
  expect(bilibiliSearchUrl("A&B", "装备")).toContain("A%26B");
  expect(url.startsWith("https://search.bilibili.com/video?keyword=")).toBe(true);
});

test("parseVideoSearchResult：去标签、解实体、补全协议并去重", () => {
  const hits = parseVideoSearchResult([
    {
      bvid: "BV1A",
      title: '<em class="keyword">石像鬼石板甲</em> &amp; 讲解',
      pic: "//i0.hdslb.com/cover-a.jpg",
      author: "作者&amp;A",
      duration: "4:20",
      play: "12345",
      pubdate: 1798700000,
    },
    {
      bvid: "BV1A",
      title: "重复条目",
      pic: "//i0.hdslb.com/cover-a2.jpg",
      author: "重复作者",
      duration: "1:00",
      play: 1,
    },
    { bvid: "BV1B", title: "缺封面", author: "作者B", duration: "1:00", play: 1 },
    { title: "缺 bvid", pic: "//i0.hdslb.com/cover-c.jpg" },
  ]);
  expect(hits.length).toBe(1);
  expect(hits[0]?.title).toBe("石像鬼石板甲 & 讲解");
  expect(hits[0]?.cover).toBe("https://i0.hdslb.com/cover-a.jpg");
  expect(hits[0]?.author).toBe("作者&A");
  expect(hits[0]?.playCount).toBe(12345);
  expect(hits[0]?.publishedAt).toBe(1798700000);
  expect(hits[0]?.durationSeconds).toBe(260);
  expect(hits[0]?.pageUrl).toBe("https://www.bilibili.com/video/BV1A/");
});

test("filterVideoSearchResults：平台、赛季、条目聚焦、付费与时长门禁", () => {
  const season: OfficialSeason = {
    mode: "19",
    season: "S20",
    channel: "11",
    officialVersion: "19.19.4",
    seasonName: "棱彩音乐盛典",
    seasonStartAt: "2026-12-03",
    oldSeasonNames: ["自然之力"],
    heroes: {},
    equips: {},
    traits: {},
    hexes: {},
  };
  const afterStart = Date.parse("2026-12-04T00:00:00+08:00") / 1000;
  const beforeStart = Date.parse("2026-11-20T00:00:00+08:00") / 1000;
  const base = {
    pic: "//i0.hdslb.com/cover.jpg",
    author: "测试作者",
    duration: "4:20",
    play: 1000,
    pubdate: afterStart,
  };
  const items = [
    { ...base, bvid: "BVGOOD", title: "金铲铲 石像鬼石板甲 装备讲解", tag: "金铲铲之战,装备" },
    { ...base, bvid: "BVOLD", title: "金铲铲 石像鬼石板甲 装备讲解", tag: "金铲铲之战", pubdate: beforeStart },
    { ...base, bvid: "BVTFT", title: "云顶之弈S20 石像鬼石板甲", tag: "云顶之弈,金铲铲" },
    { ...base, bvid: "BVBOTH", title: "金铲铲 云顶 石像鬼石板甲", tag: "金铲铲之战" },
    { ...base, bvid: "BVCOMP", title: "金铲铲推荐阵容 石像鬼石板甲", tag: "金铲铲之战" },
    { ...base, bvid: "BVSEASON", title: "金铲铲 自然之力 石像鬼石板甲", tag: "金铲铲之战" },
    { ...base, bvid: "BVPAY", title: "金铲铲 石像鬼石板甲 装备讲解", tag: "金铲铲之战", is_pay: 1 },
    { ...base, bvid: "BVDUR", title: "金铲铲 石像鬼石板甲 装备讲解", tag: "金铲铲之战", duration: "0:10" },
    {
      ...base,
      bvid: "BVNEUTRAL",
      title: "石像鬼石板甲 装备讲解",
      tag: "",
      description: "英雄联盟云顶之弈正版授权手游《金铲铲之战》",
    },
  ];
  const allowed = filterVideoSearchResults(items, "equip", "石像鬼石板甲", season);
  expect(allowed.map((video) => video.bvid)).toEqual(["BVGOOD", "BVNEUTRAL"]);

  const shortItems = [
    { ...base, bvid: "BVSHORTCOMP", title: "金铲铲 主唱艾希 阵容", tag: "金铲铲之战" },
    { ...base, bvid: "BVSHORT", title: "金铲铲 主唱 羁绊讲解", tag: "金铲铲之战,羁绊" },
  ];
  const shortAllowed = filterVideoSearchResults(shortItems, "trait", "主唱", season);
  expect(shortAllowed.map((video) => video.bvid)).toEqual(["BVSHORT"]);
});

test("videoFor：逐条视频命中返回 video，未命中返回 B 站搜索 webview", () => {
  const entries: readonly CuratedVideo[] = [
    {
      kind: "equip",
      name: "石像鬼石板甲",
      url: "https://example.com/gargoyle.mp4",
      title: "石像鬼石板甲讲解",
      source: "测试官方",
      poster: "https://example.com/gargoyle.jpg",
    },
    {
      kind: "trait",
      id: "trait-main-vocal",
      url: "https://example.com/main-vocal.mp4",
      title: "主唱讲解",
      source: "测试官方",
    },
  ];

  const byName = videoFor("equip", "石像鬼石板甲", undefined, entries);
  expect(byName).toEqual({
    mode: "video",
    url: "https://example.com/gargoyle.mp4",
    title: "石像鬼石板甲讲解",
    source: "测试官方",
    poster: "https://example.com/gargoyle.jpg",
  });

  const byId = videoFor("trait", "任意名称", "trait-main-vocal", entries);
  expect(byId.mode).toBe("video");
  expect(byId.url).toBe("https://example.com/main-vocal.mp4");

  const missKind = videoFor("equip", "无关名称", "trait-main-vocal", entries);
  expect(missKind.mode).toBe("webview");

  const fallback = videoFor("hex", "升级咯！");
  expect(fallback).toEqual({
    mode: "webview",
    url: bilibiliSearchUrl("升级咯！", "海克斯"),
    title: "升级咯！ · 视频讲解",
    source: "B 站搜索",
  });

  const traitFallback = videoFor("trait", "主唱");
  expect(traitFallback.url).toBe(bilibiliSearchUrl("主唱", "羁绊"));
});

test("VideoSection：渲染预览卡片，点击后在对话框中播放，失败可改用浏览器", async () => {
  const app = await open("./MediaHarness.tsx", {
    ...appOptions,
    network: mediaRoutes(),
  });
  await app.waitFor("label:播放视频：石像鬼石板甲 & 讲解");
  const search = app.requests().find((request) => request.url.includes("/search/type"));
  expect(search?.headers["cookie"] ?? "").toContain("buvid3=TEST-B3");
  expect(search?.url).toContain(encodeURIComponent("石像鬼石板甲 金铲铲 装备"));

  await app.press("label:播放视频：石像鬼石板甲 & 讲解");
  await app.waitFor("正在准备视频…", { state: "gone" });
  await app.waitFor("视频无法加载", { timeout: 15000 });
  await app.press("label:在浏览器打开");
  expect(app.openedUrls()).toContain("https://www.bilibili.com/video/BV1TESTVID/");

  await app.keyboard.press("escape");
  await app.waitFor("label:在浏览器打开", { state: "gone" });
});

test("VideoSection：搜索失败显示重试，重试成功后出现卡片", async () => {
  let calls = 0;
  const app = await open("./MediaHarness.tsx", {
    ...appOptions,
    network: mediaRoutes({
      "GET https://api.bilibili.com/x/web-interface/search/type*": () => {
        calls += 1;
        return calls === 1 ? { status: 400, body: "bad request" } : searchBody;
      },
    }),
  });
  await app.waitFor("视频加载失败");
  await app.press("role:button[重试]");
  await app.waitFor("label:播放视频：石像鬼石板甲 & 讲解");
});

test("VideoSection：没有结果时整块不渲染", async () => {
  const app = await open("./MediaHarness.tsx", {
    ...appOptions,
    network: mediaRoutes({
      "GET https://api.bilibili.com/x/web-interface/search/type*": {
        body: { code: 0, data: { result: [] } },
      },
    }),
  });
  await app.waitFor("视频讲解", { state: "gone" });
  expect(app.count("label:视频加载中")).toBe(0);
});
