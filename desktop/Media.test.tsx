/** 视频讲解：B 站搜索 URL 编码、videoFor 命中/回退、VideoButton 打开与关闭。 */
import { expect, open, test } from "nsh/test";
import { bilibiliSearchUrl, videoFor, type CuratedVideo } from "./src/data/media";

const appOptions = { width: 1280, height: 900, platform: "windows" as const };

test("bilibiliSearchUrl：按「金铲铲之战 + 名称 + 标签」编码，特殊字符不丢失", () => {
  const url = bilibiliSearchUrl("石像鬼石板甲", "装备");
  expect(url).toBe(
    "https://search.bilibili.com/video?keyword=" +
      encodeURIComponent("金铲铲之战 石像鬼石板甲 装备"),
  );
  expect(url).toContain("%E9%87%91%E9%93%B2%E9%93%B2%E4%B9%8B%E6%88%98");
  expect(url).toContain("%20%E7%9F%B3%E5%83%8F%E9%AC%BC%E7%9F%B3%E6%9D%BF%E7%94%B2%20");
  expect(bilibiliSearchUrl("升级咯！", "海克斯")).toContain(encodeURIComponent("升级咯！"));
  expect(bilibiliSearchUrl("A&B", "装备")).toContain("A%26B");
  expect(url.startsWith("https://search.bilibili.com/video?keyword=")).toBe(true);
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

test("VideoButton：点击「看视频」打开对话框并显示标题，关闭后可重新打开", async () => {
  const app = await open("./MediaHarness.tsx", appOptions);
  await app.waitFor("看视频");
  expect(app.count("label:视频讲解：石像鬼石板甲")).toBe(1);

  await app.press("label:视频讲解：石像鬼石板甲");
  await app.waitFor("石像鬼石板甲 · 视频讲解");
  await app.waitFor("在应用内打开 B 站搜索结果，选择视频播放");

  await app.keyboard.press("escape");
  await app.waitFor("石像鬼石板甲 · 视频讲解", { state: "gone" });

  await app.press("label:视频讲解：石像鬼石板甲");
  await app.waitFor("石像鬼石板甲 · 视频讲解");

  await app.keyboard.press("escape");
  await app.waitFor("石像鬼石板甲 · 视频讲解", { state: "gone" });

  await app.press("label:视频讲解：主唱");
  await app.waitFor("主唱 · 视频讲解");
});

test("VideoButton：逐条视频模式显示播放按钮，不自动播放", async () => {
  const app = await open("./MediaHarness.tsx", appOptions);
  await app.waitFor("看视频");

  await app.press("label:视频讲解：测试视频");
  await app.waitFor("测试视频 · 视频讲解");
  // 初始不挂载 Video，只显示播放入口，避免自动播放带声音的视频。
  await app.waitFor("点击播放后加载视频");
  await app.press("label:播放：测试视频");
  await app.waitFor("视频无法加载");
  // 视频加载失败时提供浏览器兜底。
  await app.press("label:在浏览器打开");
  expect(app.openedUrls()).toContain("https://game.gtimg.cn/demo.mp4");
});

test("VideoButton：WebView 无法打开时显示兜底，并能在浏览器打开", async () => {
  const app = await open("./MediaHarness.tsx", appOptions);
  await app.waitFor("看视频");

  await app.press("label:视频讲解：测试网页");
  await app.waitFor("测试网页 · 视频讲解");
  await app.waitFor("无法在应用内打开", { timeout: 15000 });
  await app.press("label:在浏览器打开");
  expect(app.openedUrls()).toContain("https://example.com/");
});
