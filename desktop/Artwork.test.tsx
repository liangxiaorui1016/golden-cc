/** 美术预取队列、官方赛季精简快照缓存与阵容排行/详情内存缓存的行为测试。 */
import { expect, open, test } from "nsh/test";
import {
  compsArtworkUrls,
  createArtworkScheduler,
  isPrefetchableArtworkUrl,
  seasonArtworkUrls,
  statsArtworkUrls,
} from "./src/data/artwork";
import {
  OFFICIAL_SEASON_STORAGE_KEY,
  SEASON_STORAGE_TTL_MS,
  parseOfficialSeasonSnapshot,
  serializeOfficialSeasonSnapshot,
} from "./src/data/official";
import type { OfficialSeason } from "./src/data/types";
import { compA, compNull, compS, DATAJ, detailS, network, openOptions } from "./test-fixtures";

const IMG_HOST = "https://game.gtimg.cn/images/test";

function img(name: string): string {
  return `${IMG_HOST}/${name}.png`;
}

interface Deferred {
  promise: Promise<void>;
  resolve: () => void;
  reject: (reason: unknown) => void;
}

function deferred(): Deferred {
  let resolve!: () => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<void>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

async function flushMicrotasks(): Promise<void> {
  for (let i = 0; i < 6; i++) await Promise.resolve();
}

function sampleSeason(seasonName = "棱彩音乐盛典"): OfficialSeason {
  return {
    mode: "19",
    season: "S20",
    channel: "11",
    officialVersion: "19.19.4",
    seasonName,
    seasonStartAt: "2026-12-03",
    oldSeasonNames: ["自然之力"],
    heroes: {
      "17553": {
        id: "17553",
        name: "娑娜",
        picture: img("sona"),
        icon: img("sona"),
        price: 5,
        class: "364",
        species: "513",
        skillDesc: "被动：无法攻击。",
        heroPaint: "不应进入精简快照的超长技能描述",
      },
    },
    equips: {
      "2022": { id: "2022", name: "蓝霸符", picture: img("equip-2022"), type: "成型装备" },
    },
    traits: {
      "85760102": { id: "85760102", name: "爵士乐", picture: img("trait-85760102"), checkId: "364", level: 2 },
    },
    hexes: {
      "3008": { id: "3008", name: "升级咯！", icon: img("hex-3008"), level: "3", desc: "即刻获得 8 经验值" },
    },
  };
}

test("预取队列：并发峰值不超过上限，in-flight 与已完成 URL 去重", async () => {
  const pending = new Map<string, Deferred>();
  let active = 0;
  let peak = 0;
  const calls: string[] = [];
  const scheduler = createArtworkScheduler({
    concurrency: 3,
    prefetch: (url) => {
      calls.push(url);
      active += 1;
      peak = Math.max(peak, active);
      const d = deferred();
      pending.set(url, d);
      return d.promise.finally(() => {
        active -= 1;
      });
    },
  });

  const batch = [img("a"), img("b"), img("c"), img("d"), img("e"), img("a")];
  scheduler.enqueue(batch, "low");
  scheduler.enqueue([img("a"), img("b")], "high");
  expect(calls.length).toBe(3);
  expect(peak).toBe(3);

  for (const name of ["a", "b", "c"]) pending.get(img(name))?.resolve();
  await flushMicrotasks();
  expect(calls.length).toBe(5);
  expect(peak).toBe(3);

  for (const d of pending.values()) d.resolve();
  await scheduler.whenIdle();
  expect(active).toBe(0);

  scheduler.enqueue([img("a"), img("e"), img("f")], "high");
  await flushMicrotasks();
  expect(calls.filter((url) => url === img("a")).length).toBe(1);
  expect(calls.filter((url) => url === img("e")).length).toBe(1);
  pending.get(img("f"))?.resolve();
  await scheduler.whenIdle();
  expect(calls.length).toBe(6);
});

test("预取队列：high 优先于 low 执行，已排队 low 可升级为 high", async () => {
  const pending = new Map<string, Deferred>();
  const started: string[] = [];
  const scheduler = createArtworkScheduler({
    concurrency: 1,
    prefetch: (url) => {
      started.push(url);
      const d = deferred();
      pending.set(url, d);
      return d.promise;
    },
  });

  scheduler.enqueue([img("first")], "low");
  scheduler.enqueue([img("low1"), img("low2")], "low");
  scheduler.enqueue([img("high1"), img("high2")], "high");
  scheduler.enqueue([img("low2")], "high");

  expect(started).toEqual([img("first")]);
  pending.get(img("first"))?.resolve();
  await flushMicrotasks();
  pending.get(img("high1"))?.resolve();
  await flushMicrotasks();
  pending.get(img("high2"))?.resolve();
  await flushMicrotasks();
  pending.get(img("low2"))?.resolve();
  await flushMicrotasks();
  pending.get(img("low1"))?.resolve();
  await scheduler.whenIdle();

  expect(started).toEqual([img("first"), img("high1"), img("high2"), img("low2"), img("low1")]);
});

test("预取队列：失败与同步异常全部吞掉，冷却期内不重试、冷却后可再试", async () => {
  let clock = 10_000;
  const calls: string[] = [];
  const scheduler = createArtworkScheduler({
    concurrency: 4,
    cooldownMs: 30_000,
    now: () => clock,
    prefetch: (url) => {
      calls.push(url);
      if (url.includes("bad-sync")) throw new Error("同步失败");
      if (url.includes("bad")) return Promise.reject(new Error("网络失败"));
      return Promise.resolve();
    },
  });

  scheduler.enqueue([img("bad"), img("bad-sync"), img("ok")], "high");
  await scheduler.whenIdle();
  expect(calls.length).toBe(3);

  scheduler.enqueue([img("bad"), img("bad-sync")], "high");
  await scheduler.whenIdle();
  expect(calls.length).toBe(3);

  clock += 31_000;
  scheduler.enqueue([img("bad")], "high");
  await scheduler.whenIdle();
  expect(calls.length).toBe(4);
});

test("美术 URL 收集：仅保留白名单 https 图床并去重", () => {
  expect(isPrefetchableArtworkUrl("https://game.gtimg.cn/a.png")).toBe(true);
  expect(isPrefetchableArtworkUrl("https://jcc.qq.com/a.png")).toBe(true);
  expect(isPrefetchableArtworkUrl("http://game.gtimg.cn/a.png")).toBe(false);
  expect(isPrefetchableArtworkUrl("https://gtimg.cn.evil.com/a.png")).toBe(false);
  expect(isPrefetchableArtworkUrl("https://www.dataj.cc/a.png")).toBe(false);
  expect(isPrefetchableArtworkUrl("")).toBe(false);
  expect(isPrefetchableArtworkUrl(null)).toBe(false);

  const season = sampleSeason();
  const seasonUrls = seasonArtworkUrls(season);
  // picture 与 icon 同址去重后剩 4 张官方图。
  expect(seasonUrls.length).toBe(4);

  const compUrls = compsArtworkUrls([compS], season);
  expect(compUrls).toContain(img("sona"));
  expect(compUrls).toContain(img("equip-2022"));
  expect(compUrls).toContain(img("trait-85760102"));

  const statUrls = statsArtworkUrls([
    { picture: img("sona"), recommendedEquips: [{ picture: img("equip-2022") }, { picture: "https://bad.example/x.png" }] },
  ]);
  expect(statUrls).toEqual([img("sona"), img("equip-2022")]);
});

test("赛季精简快照：裁剪大字段、icon 回退归一化，坏 JSON / 过期 / 非法结构拒绝", () => {
  const season = sampleSeason();
  const raw = serializeOfficialSeasonSnapshot(season, 1_000_000);
  expect(raw.length < JSON.stringify(season).length || raw.indexOf("超长技能描述") === -1).toBe(true);
  expect(raw).not.toContain("超长技能描述");

  const restored = parseOfficialSeasonSnapshot(raw, 1_001_000);
  expect(restored).not.toBe(null);
  expect(restored?.seasonName).toBe("棱彩音乐盛典");
  expect(restored?.heroes["17553"]?.icon).toBe(img("sona"));
  expect(restored?.heroes["17553"]?.price).toBe(5);
  expect(restored?.heroes["17553"]?.skillDesc).toBe("被动：无法攻击。");

  expect(parseOfficialSeasonSnapshot("{not-json", 1_001_000)).toBe(null);
  expect(parseOfficialSeasonSnapshot(null, 1_001_000)).toBe(null);
  expect(parseOfficialSeasonSnapshot(raw, 1_000_000 + SEASON_STORAGE_TTL_MS + 1)).toBe(null);
  expect(parseOfficialSeasonSnapshot(raw, 1_000_000 + SEASON_STORAGE_TTL_MS - 1000)).not.toBe(null);

  const emptyHeroes = JSON.parse(serializeOfficialSeasonSnapshot({ ...season, heroes: {} }, 1_000_000)) as {
    season: OfficialSeason;
  };
  expect(emptyHeroes.season.heroes).toEqual({});
  expect(
    parseOfficialSeasonSnapshot(
      serializeOfficialSeasonSnapshot({ ...season, heroes: {} }, 1_000_000),
      1_001_000,
    ),
  ).toBe(null);
});

test("fetchCompRank 内存缓存：并发请求合并、缓存命中不发网络、force 强制重新请求", async () => {
  let rankCalls = 0;
  const customNetwork = {
    ...network,
    [`GET ${DATAJ}/comp/rank?setId=19&gameVersion=19.2d`]: () => {
      rankCalls += 1;
      return { body: { code: 200, data: [compS] } };
    },
  };
  const app = await open("./ArtworkHarness.tsx", { ...openOptions, network: customNetwork });
  await app.press("并发请求");
  await app.waitFor("并发完成");
  expect(rankCalls).toBe(1);

  await app.press("缓存读取");
  await app.waitFor("缓存完成");
  expect(rankCalls).toBe(1);

  await app.press("强制刷新");
  await app.waitFor("强制完成");
  expect(rankCalls).toBe(2);
});

test("页面缓存链路：详情返回列表直接显示缓存内容，手动刷新强制发网络请求", async () => {
  let rankCalls = 0;
  let detailCalls = 0;
  const customNetwork = {
    ...network,
    [`GET ${DATAJ}/comp/rank?setId=19&gameVersion=19.2d`]: () => {
      rankCalls += 1;
      const first = rankCalls === 1 ? compS : { ...compS, name: "已刷新阵容" };
      return { body: { code: 200, data: [first, compA, compNull] } };
    },
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: () => {
      detailCalls += 1;
      return { body: { code: 200, data: detailS } };
    },
  };
  const app = await open("./App.tsx", { ...openOptions, network: customNetwork });
  await app.waitFor("琴女17");
  await app.waitFor("3 套阵容");
  await app.wait(150);
  expect(rankCalls).toBe(1);

  await app.press("role:button[查看琴女17]");
  await app.waitFor("站位棋盘");
  expect(detailCalls).toBe(1);

  await app.press("label:返回阵容排行");
  await app.waitFor("3 套阵容");
  await app.waitFor("琴女17");
  await app.wait(200);
  expect(rankCalls).toBe(1);
  expect(app.requests().filter((request) => request.url.includes("/comp/rank")).length).toBe(1);

  // 再次进入详情命中详情内存缓存，不再发详情主接口请求。
  await app.press("role:button[查看琴女17]");
  await app.waitFor("站位棋盘");
  await app.wait(150);
  expect(detailCalls).toBe(1);
  await app.press("label:返回阵容排行");
  await app.waitFor("3 套阵容");

  await app.press("role:button[刷新]");
  await app.waitFor("已刷新阵容");
  expect(rankCalls).toBe(2);
  expect(app.texts().some((text) => text.startsWith("更新于 "))).toBe(true);

  // 赛季资料只拉取一次完整网络链并写入 Storage 精简快照。
  await app.waitUntil(() => Boolean(app.storage()[OFFICIAL_SEASON_STORAGE_KEY]));
  expect(app.requests().filter((request) => request.url.endsWith("/chess.js")).length).toBe(1);
});

test("赛季 Storage 缓存：有效快照冷启动立即渲染，坏 JSON 与过期快照降级网络", async () => {
  const snapshot = serializeOfficialSeasonSnapshot(sampleSeason("本地快照赛季"), Date.now());
  const offlineOfficial = {
    ...network,
    "GET https://jcc.qq.com/data-js/basicConfig.js": { status: 404, body: "offline" },
  };
  const hydrated = await open("./App.tsx", {
    ...openOptions,
    network: offlineOfficial,
    storage: { [OFFICIAL_SEASON_STORAGE_KEY]: snapshot },
  });
  await hydrated.waitFor("3 套阵容");
  await hydrated.press("role:button[总览]");
  await hydrated.waitFor("本地快照赛季");
  await hydrated.wait(250);
  await hydrated.waitFor("本地快照赛季");
  // 每个 open 都是独立 Storage：全新 open 不带该 key。
  expect(hydrated.storage()[OFFICIAL_SEASON_STORAGE_KEY]).toBeTruthy();

  const broken = await open("./App.tsx", {
    ...openOptions,
    storage: { [OFFICIAL_SEASON_STORAGE_KEY]: "{bad json" },
  });
  await broken.waitFor("3 套阵容");
  await broken.press("role:button[总览]");
  await broken.waitFor("棱彩音乐盛典");
  expect(broken.storage()[OFFICIAL_SEASON_STORAGE_KEY]).not.toBe(snapshot);

  const expired = serializeOfficialSeasonSnapshot(
    sampleSeason("过期快照赛季"),
    Date.now() - SEASON_STORAGE_TTL_MS - 60_000,
  );
  const stale = await open("./App.tsx", {
    ...openOptions,
    storage: { [OFFICIAL_SEASON_STORAGE_KEY]: expired },
  });
  await stale.waitFor("3 套阵容");
  await stale.press("role:button[总览]");
  await stale.waitFor("棱彩音乐盛典");
});
