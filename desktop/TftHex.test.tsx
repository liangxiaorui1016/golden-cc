import { expect, open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";
import { TFT_HEX_URL, tftHexBoardPayload } from "./tft-fixtures";
import { tftNetwork, tftProxyCalls } from "./tft-network";

const BOARD_NETWORK = {
  ...openOptions.network,
  ...tftNetwork({ extra: { [`GET ${TFT_HEX_URL}`]: { body: tftHexBoardPayload } } }),
};

const SORTED_ROWS = "高级贷款|2|3.289|54.26|14.19|1.57|5348,金蛋|3|4.2|50|10|1.18|4000";

test("云顶海克斯自算：筛选项、品质、行归一化、缓存读写与进度", async () => {
  const app = await open("./TftHexHarness.tsx", { ...openOptions, network: BOARD_NETWORK });
  await app.waitFor("role:button[探测元信息]");

  await app.press("role:button[探测元信息]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("probe:done")), { timeout: 20000 });
  const meta = app.texts().join("\n");
  expect(meta).toContain(`filter:${JSON.stringify([{ type: "augment", key: "DA_GoldenEgg" }])}`);
  expect(meta).toContain("rarity:白银|黄金|棱彩|||强化符文");
  expect(meta).toContain("norm:甲|2|4.123|");
  expect(meta).toContain("|10|3.33|300,乙|-|-|-|-|-|5");

  await app.press("role:button[读缓存]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("cache:empty")), { timeout: 20000 });

  await app.press("role:button[写旧缓存]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("write:stale")), { timeout: 20000 });
  await app.press("role:button[读缓存]");
  await app.waitUntil(() => app.texts().filter((text) => text.includes("cache:empty")).length > 0, {
    timeout: 20000,
  });
  expect(app.texts().join("\n")).not.toContain("cache:高级贷款");

  await app.press("role:button[写新缓存]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("write:fresh")), { timeout: 20000 });
  await app.press("role:button[读缓存]");
  await app.waitUntil(
    () => app.texts().some((text) => text.includes("cache:高级贷款|2|3.2|61.5|21.2|10|100,金蛋|3|4.4|48.3|9.8|30|300")),
    { timeout: 20000 },
  );

  await app.press("role:button[开始统计]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("board:")), { timeout: 90000 });

  const text = app.texts().join("\n");
  expect(text).toContain(`board:19.2.6202275|`);
  expect(text).toContain(`|340115|${SORTED_ROWS}`);
  expect(text).toContain(`cacheAfter:${SORTED_ROWS}`);
  expect(text).toContain("task:run:1/3");
  expect(text).toContain("task:run:3/3");
  expect(text).toContain("task:idle:3/3");

  const keys = Object.keys(app.storage()).filter((key) =>
    key.startsWith("golden-cc.tft.augment.v1.19.2.6202275-"),
  );
  expect(keys.length).toBe(1);
  expect(app.storage()[keys[0]] ?? "").toContain("DA_AdvancedLoan");
  expect(app.storage()[keys[0]] ?? "").not.toContain("DA_ZeroSample");

  const calls = tftProxyCalls(app.requests()).filter((call) => call.alias === "tft_match_overview");
  const baseline = calls.filter((call) => call.params["filterOptions"] === "");
  expect(baseline.length).toBe(1);
  expect(baseline[0].versionId).toBe("v1");
  expect(baseline[0].params["queueId"]).toBe('["1100"]');
  expect(baseline[0].params["version"]).toBe("19.2.6202275");
  expect(baseline[0].params["tier"]).toBe("");
  expect(baseline[0].params["level"]).toBe("");
  expect(baseline[0].params["stime"]).toBe(baseline[0].params["etime"]);
  expect(baseline[0].headers["origin"]).toBe("https://lol.qq.com");
  expect(baseline[0].headers["referer"]).toBe("https://lol.qq.com/");

  const filtered = calls
    .map((call) => call.params["filterOptions"])
    .filter((value) => value !== "")
    .sort();
  expect(filtered).toEqual([
    JSON.stringify([{ type: "augment", key: "DA_AdvancedLoan" }]),
    JSON.stringify([{ type: "augment", key: "DA_GoldenEgg" }]),
    JSON.stringify([{ type: "augment", key: "DA_ZeroSample" }]),
  ]);
});

test("云顶海克斯页：首次进入有引导，统计中显示进度，完成后出榜可看详情", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: BOARD_NETWORK,
    storage: { "golden-cc.platform": "tft" },
  });
  await app.waitFor("阵容排行");
  await app.waitUntil(() => app.texts().some((text) => text.includes("烬 · 8级D牌")), { timeout: 30000 });

  await app.press("role:button[海克斯]");
  await app.waitFor("role:button[开始统计]");
  const guide = app.texts().join("\n");
  expect(guide).toContain("云顶没有现成的强化符文排行接口");
  expect(guide).toContain("24 小时内再次打开可直接查看");
  expect(app.texts().join("\n")).not.toContain("暂无");

  await app.press("role:button[开始统计]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("正在统计")), { timeout: 30000 });
  await app.waitUntil(() => app.texts().some((text) => text.includes("金蛋")), { timeout: 90000 });

  const list = app.texts().join("\n");
  expect(list).toContain("2 条");
  expect(list).toContain("高级贷款");
  expect(list).toContain("棱彩");
  expect(list).toContain("54.3%");
  expect(app.count("role:button[重新统计]")).toBe(1);
  expect(list).not.toContain("暂无");

  await app.press("role:button[查看金蛋]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("50.0%")), { timeout: 20000 });
  const detail = app.texts().join("\n");
  expect(detail).toContain("金蛋");
  expect(detail).toContain("获得1个大金蛋");
  expect(detail).toContain("4,000");
  expect(detail).not.toContain("暂无阶段数据");
  expect(detail).not.toContain("暂无说明");
  expect(detail).not.toContain("推荐英雄");
  expect(detail).not.toContain("适用阶段");

  await app.press("role:button[返回海克斯列表]");
  await app.waitUntil(() => app.texts().some((text) => text.includes("高级贷款")), { timeout: 20000 });
});
