import { expect, open, test } from "nsh/test";
import { normalizeStatsRows, statsEntityId, statsRowKey } from "./src/data/dataj";
import type { EquipStatsRow, HeroStatsRow, HexStatsRow, TraitStatsRow } from "./src/data/types";
import { openOptions } from "./test-fixtures";

const KDA_PICTURE = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_kda.png";

const kdaTiers: TraitStatsRow[] = [
  {
    traitTierId: 85630101,
    traitId: "507",
    name: "K/DA",
    picture: KDA_PICTURE,
    sampleCount: 26935,
    playRate: 1.38,
    avgPlacement: 4.7,
    top4Rate: 46.29,
    topRate: 10.01,
  },
  {
    traitTierId: 85630102,
    traitId: "507",
    name: "K/DA",
    picture: KDA_PICTURE,
    sampleCount: 8813,
    playRate: 0.45,
    avgPlacement: 3,
    top4Rate: 81.3,
    topRate: 21.65,
  },
  {
    traitTierId: 85630103,
    traitId: "507",
    name: "K/DA",
    picture: KDA_PICTURE,
    sampleCount: 1814,
    playRate: 0.09,
    avgPlacement: 2.74,
    top4Rate: 85.06,
    topRate: 25.91,
  },
  {
    traitTierId: 85630104,
    traitId: "507",
    name: "K/DA",
    picture: KDA_PICTURE,
    sampleCount: 191,
    playRate: 0.01,
    avgPlacement: 3.1,
    top4Rate: 76.44,
    topRate: 23.56,
  },
  {
    traitTierId: 85630106,
    traitId: "507",
    name: "K/DA",
    picture: KDA_PICTURE,
    sampleCount: 100,
    playRate: 0.01,
    avgPlacement: 5.26,
    top4Rate: 36,
    topRate: 5,
  },
];

test("羁绊归一化：数据源每档一行，合并成一羁绊一行，场次求和、比率按场次加权、出场率相加", () => {
  const rows = normalizeStatsRows("trait", kdaTiers);
  expect(rows.length).toBe(1);
  const row = rows[0];
  expect(row.traitId).toBe("507");
  expect(row.name).toBe("K/DA");
  expect(row.sampleCount).toBe(37853);
  expect(row.avgPlacement).toBe(4.2);
  expect(row.top4Rate).toBe(56.42);
  expect(row.topRate).toBe(13.54);
  expect(row.playRate).toBe(1.94);
  expect(row.traitTierId).toBe("85630101");
  expect((row.tiers ?? []).map((tier) => String(tier.traitTierId))).toEqual([
    "85630101",
    "85630102",
    "85630103",
    "85630104",
    "85630106",
  ]);
  expect((row.tiers ?? []).map((tier) => tier.sampleCount)).toEqual([26935, 8813, 1814, 191, 100]);
  expect(statsEntityId("trait", row)).toBe("507");
  expect(statsRowKey("trait", row)).toBe("trait-507");

  const three = normalizeStatsRows("trait", kdaTiers.slice(0, 3));
  expect(three.length).toBe(1);
  expect(three[0].sampleCount).toBe(37562);
  expect(three[0].avgPlacement).toBe(4.21);
  expect(three[0].top4Rate).toBe(56.38);
  expect(three[0].topRate).toBe(13.51);
  expect(three[0].playRate).toBe(1.92);
});

test("归一化不合并不同实体：同名不同 id 的英雄各自一行，装备与海克斯按 id 唯一", () => {
  const heroes = normalizeStatsRows("hero", [
    { heroId: 7559, name: "娑娜", price: 5, sampleCount: 3723, playRate: 0.19, avgPlacement: 3.16, top4Rate: 70, topRate: 20 },
    { heroId: 7555, name: "娑娜", price: 5, sampleCount: 2760, playRate: 0.14, avgPlacement: 3.66, top4Rate: 68, topRate: 18 },
    { heroId: 5563, name: "盖伦", price: 4, sampleCount: 40000, playRate: 2.3, avgPlacement: 4.2, top4Rate: 55, topRate: 14 },
  ] as HeroStatsRow[]);
  expect(heroes.length).toBe(3);
  expect(heroes.map((row) => row.heroId)).toEqual([7559, 7555, 5563]);
  expect(heroes[0].playRate).toBe(0.19);
  expect(heroes.map((row) => statsRowKey("hero", row))).toEqual(["hero-7559", "hero-7555", "hero-5563"]);

  const equips = normalizeStatsRows("equip", [
    { equipId: 2022, name: "蓝霸符", sampleCount: 100231, playRate: 5.06, avgPlacement: 4.46, top4Rate: 50.52, topRate: 12.85 },
    { equipId: 2010, name: "鬼索的狂暴之刃", sampleCount: 90000, playRate: 4.6, avgPlacement: 4.2, top4Rate: 54.1, topRate: 14.2 },
  ] as EquipStatsRow[]);
  expect(equips.length).toBe(2);
  expect(equips[0].avgPlacement).toBe(4.46);

  const hexes = normalizeStatsRows("hex", [
    { hexId: 3008, name: "升级咯！", sampleCount: 9720, playRate: 0.57, avgPlacement: 4.89, top4Rate: 41.9, topRate: 10.45 },
    { hexId: 20629, name: "杖之工匠", sampleCount: 8000, playRate: 0.44, avgPlacement: 4.1, top4Rate: 55.9, topRate: 15.45 },
  ] as HexStatsRow[]);
  expect(hexes.length).toBe(2);
  expect(hexes.map((row) => statsEntityId("hex", row))).toEqual(["3008", "20629"]);

  const merged = normalizeStatsRows("equip", [
    { equipId: 2022, name: "蓝霸符", sampleCount: 100, playRate: 1, avgPlacement: 4, top4Rate: 50, topRate: 10 },
    { equipId: 2022, name: "蓝霸符", sampleCount: 300, playRate: 3, avgPlacement: 5, top4Rate: 30, topRate: 6 },
  ] as EquipStatsRow[]);
  expect(merged.length).toBe(1);
  expect(merged[0].sampleCount).toBe(400);
  expect(merged[0].avgPlacement).toBe(4.75);
  expect(merged[0].top4Rate).toBe(35);
  expect(merged[0].topRate).toBe(7);
  expect(merged[0].playRate).toBe(4);
});

test("资料库羁绊列表：同一羁绊的多档行只出现一行，并显示合并后的指标与激活档位", async () => {
  const app = await open("./StatsListHarness.tsx", openOptions);

  await app.waitFor("资料库 · 羁绊");
  await app.waitFor("K/DA", { timeout: 15000 });
  await app.waitFor("3 条");
  expect(app.count("label:查看K/DA")).toBe(1);
  expect(app.count("label:预览K/DA")).toBe(1);
  expect(app.count("label:查看爵士乐")).toBe(1);
  const texts = app.texts();
  expect(texts).toContain("4.21");
  expect(texts).toContain("56.4%");
  expect(texts).toContain("13.5%");
  expect(texts).toContain("1.92/8");
  expect(texts).toContain("3.8万");
  expect(texts).toContain("激活 3 / 5 / 7");

  await app.press("role:button[查看K/DA]");
  await app.waitFor("激活档位");
  await app.waitFor("3 档");
  await app.waitFor("4.70");
  await app.waitFor("2.74");
  await app.waitFor("1,814 场");
  await app.waitFor("2.7万 场");
  const detail = app.texts();
  expect(detail).toContain("4.70");
  expect(detail.filter((text) => text === "暂无数据").length).toBe(0);
  await app.press("label:返回羁绊列表");
  await app.waitFor("资料库 · 羁绊");
  expect(app.count("label:查看K/DA")).toBe(1);
});

test("总览资料榜单与数据检索：羁绊同样按实体只出现一次", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[总览]");
  await app.waitFor("资料榜单");
  await app.waitFor("K/DA");
  expect(app.count("text:K/DA")).toBe(1);
  const home = app.texts();
  expect(home).toContain("56.4%");
  expect(home).toContain("1.92/8");

  await app.press("role:button[数据检索]");
  await app.waitFor("检索条件");
  await app.waitFor("label:选择羁绊", { timeout: 15000 });
  await app.wait(400);
  await app.press("label:选择羁绊");
  await app.waitFor("K/DA", { timeout: 15000 });
  await app.wait(200);
  expect(app.count("text:K/DA")).toBe(1);
  await app.keyboard.press("escape");
  await app.wait(200);
});
