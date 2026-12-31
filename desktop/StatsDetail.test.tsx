/** 详情页集成：页头不再有「看视频」，视频预览区位于内容底部。 */
import { expect, open, test } from "nsh/test";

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
