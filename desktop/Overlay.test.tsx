import { expect, open, test, type AccessibilityNode, type LayoutTreeNode } from "nsh/test";
import { DATAJ, GTIMG_JS, network, openOptions } from "./test-fixtures";
import { tftNetwork, tftProxyCalls } from "./tft-network";

function countType(nodes: LayoutTreeNode[], type: string): number {
  return nodes.reduce(
    (sum, node) => sum + (node.type === type ? 1 : 0) + countType(node.children ?? [], type),
    0,
  );
}

function namesByRole(node: AccessibilityNode | null, role: string): string[] {
  if (!node) return [];
  const own = node.role === role ? [node.name] : [];
  return own.concat(...(node.children ?? []).map((child) => namesByRole(child, role)));
}

function findNode(nodes: LayoutTreeNode[], testID: string): LayoutTreeNode | null {
  for (const node of nodes) {
    if (node.testID === testID) return node;
    const hit = findNode(node.children ?? [], testID);
    if (hit) return hit;
  }
  return null;
}

function imagesUnder(nodes: LayoutTreeNode[], testID: string): number {
  const node = findNode(nodes, testID);
  return node ? countType(node.children ?? [], "image") : 0;
}

function collect(nodes: LayoutTreeNode[], testID: string): LayoutTreeNode[] {
  const hits: LayoutTreeNode[] = [];
  for (const node of nodes) {
    if (node.testID === testID) hits.push(node);
    hits.push(...collect(node.children ?? [], testID));
  }
  return hits;
}

function typeNodes(node: LayoutTreeNode, type: string): LayoutTreeNode[] {
  const hits: LayoutTreeNode[] = [];
  for (const child of node.children ?? []) {
    if (child.type === type) hits.push(child);
    hits.push(...typeNodes(child, type));
  }
  return hits;
}

function bottom(node: LayoutTreeNode): number {
  return node.frame.y + node.frame.height;
}

function bottomGap(nodes: LayoutTreeNode[]): number {
  const card = findNode(nodes, "overlay-card");
  const traits = findNode(nodes, "overlay-traits");
  if (!card || !traits) return -1;
  return card.frame.y + card.frame.height - (traits.frame.y + traits.frame.height);
}

const heroPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/s19_head_${name}.png`;
const equipPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/${name}.png`;
const traitPic = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png";

const richHeroes = {
  17553: { id: "17553", name: "娑娜", picture: heroPic("sona"), price: "5", class: "355", species: "506" },
  15563: { id: "15563", name: "盖伦", picture: heroPic("garen"), price: "4", class: "353", species: "506" },
  12563: { id: "12563", name: "蕾欧娜", picture: heroPic("leona"), price: "2", class: "353|355", species: "507" },
  11550: { id: "11550", name: "伊莉丝", picture: heroPic("elise"), price: "1", class: "364", species: "507" },
  13557: { id: "13557", name: "金克丝", picture: heroPic("jinx"), price: "3", class: "362", species: "508" },
  12550: { id: "12550", name: "纳尔", picture: heroPic("gnar"), price: "2", class: "364", species: "502" },
  13558: { id: "13558", name: "亚索", picture: heroPic("yasuo"), price: "3", class: "362", species: "502" },
  13559: { id: "13559", name: "卡莎", picture: heroPic("kaisa"), price: "4", class: "355", species: "509" },
  13560: { id: "13560", name: "阿狸", picture: heroPic("ahri"), price: "2", class: "364", species: "506" },
};

const traitRow = (id: string, checkId: string, name: string, level: string, num: string, numList: string, color: string) => ({
  id,
  checkId,
  name,
  level,
  num,
  numList,
  color,
  picture: traitPic,
});

const richTraits = {
  85760101: traitRow("85760101", "506", "爵士乐", "1", "2", "2|3|4", "1"),
  85760102: traitRow("85760102", "506", "爵士乐", "2", "3", "2|3|4", "2"),
  85760103: traitRow("85760103", "506", "爵士乐", "3", "4", "2|3|4", "3"),
  84770101: traitRow("84770101", "353", "护卫", "1", "2", "2|4|6", "1"),
  84770102: traitRow("84770102", "353", "护卫", "2", "4", "2|4|6", "2"),
  84770103: traitRow("84770103", "353", "护卫", "3", "6", "2|4|6", "3"),
  85630101: traitRow("85630101", "507", "K/DA", "1", "3", "3|5|7", "1"),
  85630102: traitRow("85630102", "507", "K/DA", "2", "5", "3|5|7", "2"),
  85630103: traitRow("85630103", "507", "K/DA", "3", "7", "3|5|7", "3"),
  85630104: traitRow("85630104", "502", "法师", "1", "2", "2|4", "1"),
  85630105: traitRow("85630105", "508", "狙神", "1", "2", "2", "5"),
  85630106: traitRow("85630106", "509", "秘术师", "1", "2", "2", "5"),
  85630701: traitRow("85630701", "599", "大魔王", "1", "1", "1", "5"),
};

const richUnits = [
  { id: "9001", heroId: "7553", heroName: "娑娜", price: 5, heroStarNum: 2, isCarry: true, isSubCarry: false, position: "4,3", compHeroId: "9001", heroKey: "7553" },
  { id: "9002", heroId: "5563", heroName: "盖伦", price: 4, heroStarNum: 2, isCarry: false, isSubCarry: false, position: "1,4", compHeroId: "9002", heroKey: "5563" },
  { id: "9003", heroId: "2563", heroName: "蕾欧娜", price: 2, heroStarNum: 3, isCarry: false, isSubCarry: false, position: "1,2", compHeroId: "9003", heroKey: "2563" },
  { id: "9004", heroId: "1550", heroName: "伊莉丝", price: 1, heroStarNum: 2, isCarry: false, isSubCarry: false, position: "1,6", compHeroId: "9004", heroKey: "1550" },
  { id: "9005", heroId: "3557", heroName: "金克丝", price: 3, heroStarNum: 2, isCarry: false, isSubCarry: false, position: "3,5", compHeroId: "9005", heroKey: "3557" },
  { id: "9006", heroId: "2550", heroName: "纳尔", price: 2, heroStarNum: 2, isCarry: false, isSubCarry: false, position: "2,3", compHeroId: "9006", heroKey: "2550" },
  { id: "9007", heroId: "3558", heroName: "亚索", price: 3, heroStarNum: 2, isCarry: false, isSubCarry: false, position: "2,7", compHeroId: "9007", heroKey: "3558" },
  { id: "9008", heroId: "3559", heroName: "卡莎", price: 4, heroStarNum: 2, isCarry: false, isSubCarry: true, position: "4,6", compHeroId: "9008", heroKey: "3559" },
  { id: "9009", heroId: "3560", heroName: "阿狸", price: 2, heroStarNum: 2, isCarry: false, isSubCarry: false, position: "3,1", compHeroId: "9009", heroKey: "3560" },
];

const richDetail = {
  compId: "150",
  name: "琴女17",
  heroes: richUnits.map((unit) => ({
    id: unit.id,
    heroId: unit.heroId,
    heroName: unit.heroName,
    heroType: 0,
    isCarry: unit.isCarry,
    isSubCarry: unit.isSubCarry,
    isCore: true,
    price: unit.price,
    heroStarNum: unit.heroStarNum,
    position: unit.position,
  })),
  traits: [
    { id: "85760102", name: "爵士乐" },
    { id: "84770103", name: "护卫" },
    { id: "85630101", name: "K/DA" },
    { id: "85630104", name: "法师" },
    { id: "85630105", name: "狙神" },
    { id: "85630106", name: "秘术师" },
    { id: "85630701", name: "大魔王" },
  ],
  equips: [
    { heroId: "7553", equipId: "2025", compHeroId: "9001" },
    { heroId: "7553", equipId: "2034", compHeroId: "9001" },
    { heroId: "7553", equipId: "2028", compHeroId: "9001" },
    { heroId: "3559", equipId: "2022", compHeroId: "9008" },
    { heroId: "3559", equipId: "2024", compHeroId: "9008" },
    { heroId: "3559", equipId: "2038", compHeroId: "9008" },
    { heroId: "5563", equipId: "2010", compHeroId: "9002" },
    { heroId: "5563", equipId: "2012", compHeroId: "9002" },
    { heroId: "5563", equipId: "2006", compHeroId: "9002" },
  ],
  conditions: [{ type: "hex", value: "3008" }],
  top4Rate: 60.7,
  topRate: 42.27,
  pickRate: 0.26,
  avgPlacement: 3.7,
  sampleCount: 4471,
  tier: "S",
  dataMode: "stats",
  gameCode: "【阵容码】#琴女17#TEST",
  desc: "测试阵容说明",
  placementDistribution: [
    { ranking: 1, count: 1890 },
    { ranking: 2, count: 363 },
  ],
};

const seasonEquips = {
  1001: { id: "1001", name: "暴风之剑", picture: equipPic("1001"), type: "基础装备", synthesis1: "0", synthesis2: "0" },
  1002: { id: "1002", name: "反曲之弓", picture: equipPic("1002"), type: "基础装备", synthesis1: "0", synthesis2: "0" },
  1003: { id: "1003", name: "无用大棒", picture: equipPic("1003"), type: "基础装备", synthesis1: "0", synthesis2: "0" },
  1004: { id: "1004", name: "女神之泪", picture: equipPic("1004"), type: "基础装备", synthesis1: "0", synthesis2: "0" },
  1005: { id: "1005", name: "锁子甲", picture: equipPic("1005"), type: "基础装备", synthesis1: "0", synthesis2: "0" },
  1006: { id: "1006", name: "负极斗篷", picture: equipPic("1006"), type: "基础装备", synthesis1: "0", synthesis2: "0" },
  1007: { id: "1007", name: "巨人腰带", picture: equipPic("1007"), type: "基础装备", synthesis1: "0", synthesis2: "0" },
  1009: { id: "1009", name: "拳套", picture: equipPic("1009"), type: "基础装备", synthesis1: "0", synthesis2: "0" },
  2006: { id: "2006", name: "汲取剑", picture: equipPic("2006"), type: "成型装备", synthesis1: "1001", synthesis2: "1006" },
  2010: { id: "2010", name: "鬼索的狂暴之刃", picture: equipPic("2010"), type: "成型装备", synthesis1: "1002", synthesis2: "1003" },
  2012: { id: "2012", name: "泰坦的坚决", picture: equipPic("2052"), type: "成型装备", synthesis1: "1002", synthesis2: "1005" },
  2022: { id: "2022", name: "蓝霸符", picture: equipPic("2222"), type: "成型装备", synthesis1: "1004", synthesis2: "1004" },
  2024: { id: "2024", name: "适应性头盔", picture: equipPic("adaptivehelm"), type: "成型装备", synthesis1: "1004", synthesis2: "1006" },
  2025: { id: "2025", name: "振奋盔甲", picture: equipPic("spiritvisage"), type: "成型装备", synthesis1: "1004", synthesis2: "1007" },
  2028: { id: "2028", name: "石像鬼石板甲", picture: equipPic("2248"), type: "成型装备", synthesis1: "1005", synthesis2: "1006" },
  2034: { id: "2034", name: "狂徒铠甲", picture: equipPic("2034"), type: "成型装备", synthesis1: "1007", synthesis2: "1007" },
  2038: { id: "2038", name: "珠光护手", picture: equipPic("2038"), type: "成型装备", synthesis1: "1003", synthesis2: "1009" },
};

const richNetwork = {
  ...network,
  [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: richDetail } },
  [`GET ${DATAJ}/comp/150/equips?setId=19&gameVersion=19.2d`]: {
    body: {
      code: 200,
      data: {
        compId: "150",
        equips: [
          { equipId: 2022, name: "蓝霸符", picture: equipPic("2222"), type: "成型装备", sampleCount: 2675, playRate: 59.83, avgPlacement: 3.53 },
          { equipId: 2010, name: "鬼索的狂暴之刃", picture: equipPic("2010"), type: "成型装备", sampleCount: 2410, playRate: 54.2, avgPlacement: 3.41 },
          { equipId: 2001, name: "无尽之刃", picture: equipPic("2001"), type: "成型装备", sampleCount: 1880, playRate: 42.6, avgPlacement: 3.15 },
          { equipId: 2038, name: "珠光护手", picture: equipPic("2038"), type: "神器装备", sampleCount: 1320, playRate: 31.4, avgPlacement: 3.3 },
          { equipId: 1002, name: "反曲之弓", picture: equipPic("1002"), type: "基础装备", sampleCount: 4200, playRate: 71.2, avgPlacement: 3.8 },
        ],
      },
    },
  },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/chess.js`]: { body: { version: "19.19.4", season: "S20", data: richHeroes } },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/trait.js`]: { body: { version: "19.19.4", season: "S20", data: richTraits } },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/equip.js`]: {
    body: { version: "19.19.4", season: "S20", data: seasonEquips },
  },
};

const wideHero = { id: "13561", name: "瑟提", picture: heroPic("sett"), price: "5", class: "353", species: "506" };

const wideUnit = { id: "9010", heroId: "3561", heroName: "瑟提", price: 5, heroStarNum: 2, isCarry: false, position: "1,1", compHeroId: "9010", heroKey: "3561" };

const wideTraitDefs: [string, string, string][] = [
  ["601", "狂战士", "2|4|6"],
  ["602", "神射手", "2|4"],
  ["603", "剑士", "2|3|4|5"],
  ["604", "斗士", "2|4"],
  ["605", "重装战士", "2|4|6"],
  ["606", "游侠", "2|3"],
  ["607", "龙魂", "3|5|7"],
  ["608", "刺客", "2|4|6"],
  ["609", "骑士", "2|3|4|5"],
  ["610", "元素使", "2|4"],
  ["611", "守护神", "2|4|6"],
  ["612", "猎人", "2|3"],
];

function wideTraits(): Record<string, unknown> {
  const rows: Record<string, unknown> = {};
  for (const [check, name, list] of wideTraitDefs) {
    list.split("|").forEach((value, index) => {
      const id = `8588${check}${index}`;
      rows[id] = traitRow(id, check, name, String(index + 1), value, list, String(index + 1));
    });
  }
  return rows;
}

const wideDetail = {
  ...richDetail,
  heroes: [...richDetail.heroes, { ...wideUnit, heroType: 0, isSubCarry: false, isCore: false }],
  traits: [
    ...richDetail.traits,
    ...wideTraitDefs.map(([check, name]) => ({ id: `8588${check}0`, name })),
  ],
};

const wideNetwork = {
  ...richNetwork,
  [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: wideDetail } },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/chess.js`]: {
    body: { version: "19.19.4", season: "S20", data: { ...richHeroes, 13561: wideHero } },
  },
  [`GET ${GTIMG_JS}/19/19.19.4-S20/trait.js`]: {
    body: { version: "19.19.4", season: "S20", data: { ...richTraits, ...wideTraits() } },
  },
};

const realBuildHeroIds = [17553, 15563, 12563, 11550, 13557, 12550, 13558, 13559, 13560, 13561];

function realBuild(
  peopleNum: number,
  winRate: number | null,
  sampleCount: number,
  avgPlacement: number | null,
) {
  const heroes = realBuildHeroIds.slice(0, peopleNum);
  return {
    id: `rb-${peopleNum}`,
    gameVersion: "19.2d",
    peopleNum,
    sampleCount,
    winRate,
    avgPlacement,
    topRate: null,
    top4Rate: null,
    buildKey: heroes.join("|"),
    heroes: heroes.map((heroId, index) => ({
      heroId,
      heroBaseId: Number(String(heroId).slice(1)),
      heroStarNum: 2,
      heroType: 0,
      position: `${(index % 4) + 1},${(index % 7) + 1}`,
    })),
    rank: 1,
    updatedAt: "2026-12-29T21:25:44.802Z",
  };
}

const realBuilds = [
  { peopleNum: 4, playRate: null, builds: [realBuild(4, 76.21, 143, null)] },
  { peopleNum: 10, playRate: null, builds: [realBuild(10, null, 156, null)] },
  { peopleNum: 6, playRate: null, builds: [realBuild(6, 82.81, 64, 3.42)] },
  { peopleNum: 5, playRate: null, builds: [realBuild(5, 90.23, 133, null)] },
];

const realEquips = [
  { equipId: 2022, name: "蓝霸符", picture: equipPic("2222"), type: "成型装备", sampleCount: 4426, playRate: 61.83 },
  { equipId: 2010, name: "鬼索的狂暴之刃", picture: equipPic("2010"), type: "成型装备", sampleCount: 3592, playRate: 52.4 },
  { equipId: 2001, name: "无尽之刃", picture: equipPic("2001"), type: "成型装备", sampleCount: 3510, playRate: 48.9 },
  { equipId: 2038, name: "珠光护手", picture: equipPic("2038"), type: "成型装备", sampleCount: 3413, playRate: 46.2 },
  { equipId: 2065, name: "正义之手", picture: equipPic("2065"), type: "成型装备", sampleCount: 3395, playRate: 41.7 },
  { equipId: 2015, name: "巨人捕手", picture: equipPic("2015"), type: "成型装备", sampleCount: 2953, playRate: 38.4 },
  { equipId: 2004, name: "守护天使", picture: equipPic("2004"), type: "成型装备", sampleCount: 2231, playRate: 29.1 },
  { equipId: 2013, name: "汲取剑", picture: equipPic("2013"), type: "成型装备", sampleCount: 2132, playRate: 27.6 },
  { equipId: 2024, name: "斯特拉克的挑战护手", picture: equipPic("2024"), type: "成型装备", sampleCount: 1876, playRate: 24.3 },
  { equipId: 2035, name: "灭世者的死亡之帽", picture: equipPic("2035"), type: "神器装备", sampleCount: 1204, playRate: 18.9 },
];

const realDetail = {
  ...richDetail,
  heroes: [
    ...richDetail.heroes,
    {
      id: "9010",
      heroId: "3561",
      heroName: "瑟提",
      heroType: 0,
      isCarry: false,
      isSubCarry: false,
      isCore: true,
      price: 5,
      heroStarNum: 2,
      position: "1,1",
    },
  ],
  conditions: [
    { type: "hex", value: "3008" },
    { type: "hex", value: "20629" },
    { type: "hex", value: "3158" },
  ],
};

const realNetwork = {
  ...wideNetwork,
  [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: realDetail } },
  [`GET ${DATAJ}/comp/150/equips?setId=19&gameVersion=19.2d`]: {
    body: { code: 200, data: { compId: "150", equips: realEquips } },
  },
  [`GET ${DATAJ}/comp/150/battle-builds?setId=19&gameVersion=19.2d`]: {
    body: { code: 200, data: realBuilds },
  },
};

const CARD_LABELS = ["第 1 套 琴女17", "第 2 套 6护卫", "第 3 套 未定级样本"];

test("悬浮窗内容：紧凑条显示阵容名、英雄头像与激活羁绊", async () => {
  const app = await open("./OverlayContentHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.waitFor("label:娑娜");
  await app.waitFor("label:爵士乐 激活 3");
  await app.waitUntil(() => countType(app.layoutTree(), "image") > 3);
  expect(imagesUnder(app.layoutTree(), "overlay-heroes")).toBeGreaterThanOrEqual(3);
  expect(imagesUnder(app.layoutTree(), "overlay-traits")).toBeGreaterThanOrEqual(1);

  const dots = findNode(app.layoutTree(), "overlay-dots");
  expect(dots).not.toBeNull();
  expect(dots!.children.length).toBe(3);

  await app.waitUntil(() => {
    const gap = bottomGap(app.layoutTree());
    return gap >= 12 && gap <= 15;
  });

  const tree = app.layoutTree();
  const host = findNode(tree, "overlay-host");
  expect(host).not.toBeNull();
  expect(Math.round(host!.frame.width)).toBe(520);
  expect(Math.round(findNode(tree, "overlay-card")!.frame.height)).toBeLessThan(244);
  expect(findNode(tree, "overlay-strip")).not.toBeNull();
  expect(findNode(tree, "overlay-panel")).toBeNull();
  expect(findNode(tree, "overlay-tabs")).toBeNull();
  expect(findNode(tree, "overlay-board")).toBeNull();
  expect(findNode(tree, "overlay-drag")).not.toBeNull();
  expect(app.texts("id:overlay-stat")).toEqual([]);
  await app.screenshot("tmp/overlay-r6-content-strip.png");
});

test("悬浮窗内容：九人阵容的羁绊按激活档位排序并带激活数与档位刻度", async () => {
  const app = await open("./OverlayContentHarness.tsx", { ...openOptions, network: richNetwork });
  await app.waitFor("琴女17");
  await app.waitFor("label:爵士乐 激活 3");
  await app.waitFor("label:护卫 激活 2");
  await app.waitFor("label:阿狸");

  expect(app.texts("id:trait-count")).toEqual(["3", "2", "2"]);
  expect(app.texts("id:trait-tick-on")).toEqual(["3", "2", "2"]);
  expect(app.texts("id:trait-tick-off")).toEqual(["2", "4", "4", "6"]);

  expect(app.accessibility("label:K/DA 激活 2")).toBeNull();
  expect(app.accessibility("label:狙神 激活 1")).toBeNull();
  expect(app.accessibility("label:秘术师 激活 1")).toBeNull();
  expect(app.accessibility("label:大魔王 激活 1")).toBeNull();

  const tree = app.layoutTree();
  const host = findNode(tree, "overlay-host")!;
  const heroes = findNode(tree, "overlay-heroes");
  const traits = findNode(tree, "overlay-traits");
  expect(host).not.toBeNull();
  expect(heroes).not.toBeNull();
  expect(traits).not.toBeNull();
  expect(imagesUnder(tree, "overlay-heroes")).toBeGreaterThanOrEqual(18);
  expect(imagesUnder(tree, "overlay-traits")).toBe(3);

  expect(bottomGap(tree)).toBeGreaterThanOrEqual(12);
  expect(bottomGap(tree)).toBeLessThanOrEqual(15);
  expect(heroes!.frame.y + heroes!.frame.height).toBeLessThanOrEqual(traits!.frame.y);

  const heroNames = ["娑娜", "盖伦", "蕾欧娜", "伊莉丝", "金克丝", "纳尔", "亚索", "卡莎", "阿狸"];
  const boxes = heroNames.map((name) => app.layout(`label:${name}`));
  expect(boxes.every((box) => box !== null)).toBe(true);
  expect(boxes.map((box) => Math.round(box!.y))).toEqual(Array(9).fill(Math.round(boxes[0]!.y)));
  expect(boxes[8]!.x + boxes[8]!.width).toBeLessThanOrEqual(host.frame.x + host.frame.width - 12);
  expect(app.texts().join(" ")).not.toContain("娑娜");

  const images = typeNodes(heroes!, "image");
  expect(images).toHaveLength(18);
  for (const box of boxes) {
    const own = images.filter(
      (image) =>
        image.frame.x >= box!.x - 0.5 &&
        image.frame.x + image.frame.width <= box!.x + box!.width + 0.5,
    );
    const gears = own.filter((image) => image.frame.height <= 13);
    expect(own.length - gears.length).toBe(1);
    expect(gears.length).toBeLessThanOrEqual(3);
    for (const gear of gears) expect(Math.round(gear.frame.width)).toBeLessThanOrEqual(12);
    if (gears.length === 0) continue;
    const first = gears[0]!;
    const last = gears[gears.length - 1]!;
    const center = (first.frame.x + last.frame.x + last.frame.width) / 2;
    expect(Math.abs(center - (box!.x + box!.width / 2))).toBeLessThanOrEqual(1);
  }
});

test("悬浮窗内容：十人阵容单行不出窗，多行羁绊撑高卡片不被裁掉", async () => {
  const app = await open("./OverlayContentHarness.tsx", { ...openOptions, network: wideNetwork });
  await app.waitFor("琴女17");
  await app.waitFor("label:狂战士 激活 2");
  await app.waitFor("label:猎人 激活 2");

  const heroNames = ["娑娜", "盖伦", "蕾欧娜", "伊莉丝", "金克丝", "纳尔", "亚索", "卡莎", "阿狸", "瑟提"];
  await app.waitUntil(() => heroNames.every((name) => app.layout(`label:${name}`) !== null));

  const tree = app.layoutTree();
  const host = findNode(tree, "overlay-host")!;
  const card = findNode(tree, "overlay-card")!;
  const traits = findNode(tree, "overlay-traits");
  expect(host).not.toBeNull();
  expect(traits).not.toBeNull();

  const boxes = heroNames.map((name) => app.layout(`label:${name}`)!);
  expect(boxes.map((box) => Math.round(box.y))).toEqual(Array(10).fill(Math.round(boxes[0]!.y)));
  expect(boxes[9]!.x + boxes[9]!.width).toBeLessThanOrEqual(host.frame.x + host.frame.width - 12);

  const cells = traits!.children ?? [];
  expect(cells).toHaveLength(15);
  const rows = new Set(cells.map((cell) => Math.round(cell.frame.y)));
  expect(rows.size).toBeGreaterThanOrEqual(3);
  expect(bottomGap(tree)).toBeGreaterThanOrEqual(12);
  expect(bottomGap(tree)).toBeLessThanOrEqual(15);
  for (const cell of cells) {
    expect(cell.frame.y + cell.frame.height).toBeLessThanOrEqual(card.frame.y + card.frame.height - 12 + 1);
    expect(cell.frame.x + cell.frame.width).toBeLessThanOrEqual(card.frame.x + card.frame.width - 12 + 1);
  }
  await app.screenshot("tmp/overlay-r6-content-wide.png");
});

test("悬浮窗内容：完整面板带顶栏统计与分区选项条，切分区各区块到位", async () => {
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: richNetwork,
    height: 1200,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-tabs") !== null);
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.waitFor("label:爵士乐 激活 3");

  const tree = app.layoutTree();
  expect(findNode(tree, "overlay-strip")).toBeNull();
  expect(findNode(tree, "overlay-panel")).not.toBeNull();
  expect(findNode(tree, "overlay-quick")).not.toBeNull();
  expect(app.texts("id:overlay-stat")).toEqual(["均排3.70", "前四60.7%", "登顶42.3%", "登场0.26/8"]);
  expect(app.texts("id:overlay-ready")).toEqual(["4 人成型"]);
  expect(imagesUnder(tree, "overlay-marks")).toBeGreaterThanOrEqual(1);
  expect(findNode(tree, "overlay-dots")!.children.length).toBe(3);
  expect(imagesUnder(tree, "overlay-heroes")).toBeGreaterThanOrEqual(18);
  expect(imagesUnder(tree, "overlay-traits")).toBe(3);
  expect(app.texts("id:overlay-heroes").join(" ")).toContain("娑娜");

  const tabNames = () =>
    (findNode(app.layoutTree(), "overlay-tabs")?.children ?? []).map((node) => node.testID);
  expect(tabNames()).toEqual([
    "overlay-tab-quick",
    "overlay-tab-items",
    "overlay-tab-units",
    "overlay-tab-comps",
    "overlay-tab-conditions",
  ]);

  const card = findNode(tree, "overlay-card")!;
  const drag = findNode(tree, "overlay-drag")!;
  const host = findNode(tree, "overlay-host")!;
  expect(card).not.toBeNull();
  expect(drag).not.toBeNull();
  expect(drag.frame.width).toBeGreaterThan(card.frame.width - 26);
  expect(Math.abs(drag.frame.x - (card.frame.x + 12))).toBeLessThanOrEqual(1);
  expect(Math.abs(drag.frame.y - (card.frame.y + 12))).toBeLessThanOrEqual(1);
  expect(Math.round(host.frame.width)).toBe(780);

  const tabs = findNode(tree, "overlay-tabs")!;
  const core = findNode(tree, "overlay-core")!;
  const coreStats = findNode(tree, "overlay-core-stats")!;
  const heroes = findNode(tree, "overlay-heroes")!;
  const quick = findNode(tree, "overlay-quick")!;
  const left = findNode(tree, "overlay-quick-left")!;
  const right = findNode(tree, "overlay-quick-right")!;
  const board = findNode(tree, "overlay-board")!;
  const traits = findNode(tree, "overlay-traits")!;
  expect(core).not.toBeNull();
  expect(coreStats).not.toBeNull();
  expect(drag.frame.y + drag.frame.height).toBeLessThanOrEqual(core.frame.y + 1);
  expect(Math.abs(core.frame.x - (card.frame.x + 12))).toBeLessThanOrEqual(1);
  expect(coreStats.frame.x).toBeGreaterThanOrEqual(heroes.frame.x + heroes.frame.width);
  expect(coreStats.frame.x + coreStats.frame.width).toBeLessThanOrEqual(
    card.frame.x + card.frame.width - 11,
  );
  expect(coreStats.frame.y + coreStats.frame.height).toBeLessThanOrEqual(core.frame.y + core.frame.height + 1);
  expect(heroes.frame.y + heroes.frame.height).toBeLessThanOrEqual(tabs.frame.y + 1);
  expect(core.frame.y + core.frame.height).toBeLessThanOrEqual(tabs.frame.y + 1);
  expect(tabs.frame.y + tabs.frame.height).toBeLessThanOrEqual(quick.frame.y + 1);
  expect(Math.round(left.frame.width)).toBe(348);
  expect(Math.round(right.frame.x - (left.frame.x + left.frame.width))).toBe(16);
  expect(right.frame.x + right.frame.width).toBeLessThanOrEqual(card.frame.x + card.frame.width - 11);
  expect(board.frame.x).toBeGreaterThanOrEqual(right.frame.x);
  expect(board.frame.x + board.frame.width).toBeLessThanOrEqual(right.frame.x + right.frame.width + 1);
  expect(board.frame.width).toBeLessThan(card.frame.width - 240);
  expect(board.clipped).toBe(false);
  expect(traits.frame.x).toBeGreaterThanOrEqual(left.frame.x);
  expect(traits.frame.x + traits.frame.width).toBeLessThanOrEqual(left.frame.x + left.frame.width + 1);
  expect(traits.frame.y + traits.frame.height).toBeLessThanOrEqual(card.frame.y + card.frame.height - 11);

  const builds = findNode(tree, "overlay-quick-builds")!;
  const win = findNode(tree, "overlay-quick-win")!;
  const priority = findNode(tree, "overlay-quick-priority")!;
  const carries = findNode(tree, "overlay-quick-carries")!;
  const priorityRow = findNode(tree, "overlay-quick-priority-row")!;
  expect(builds).not.toBeNull();
  expect(win).not.toBeNull();
  expect(priority).not.toBeNull();
  expect(carries).not.toBeNull();
  expect(builds.frame.x + builds.frame.width).toBeLessThanOrEqual(left.frame.x + left.frame.width + 1);
  expect(win.frame.y).toBeGreaterThanOrEqual(builds.frame.y + builds.frame.height - 1);
  expect(app.texts("id:overlay-quick-build").join(" ")).toContain("4 人成型");
  expect(app.texts("id:overlay-quick-build").join(" ")).not.toContain("场");
  expect(app.texts("id:overlay-quick-build").join(" ")).not.toContain("%");
  expect(app.texts("id:overlay-quick-win-rate")).toEqual([]);
  expect(imagesUnder(tree, "overlay-quick-builds")).toBe(2);
  expect(priorityRow.children.length).toBe(8);
  expect(app.texts("id:overlay-quick-priority").join(" ")).toContain("×4");
  expect(app.texts("id:overlay-quick-priority").join(" ")).not.toContain("%");
  expect(app.texts("id:overlay-quick-priority").join(" ")).not.toContain("女神之泪");
  expect(carries.children.length).toBe(2);
  expect(imagesUnder(tree, "overlay-quick-carries")).toBe(8);
  expect(priority.frame.y + priority.frame.height).toBeLessThanOrEqual(
    card.frame.y + card.frame.height - 11,
  );
  expect(Math.round(carries.frame.y)).toBe(Math.round(priorityRow.frame.y));
  expect(
    Math.abs(
      findNode(tree, "overlay-quick-carries-block")!.frame.x -
        (priority.frame.x + priority.frame.width + 8),
    ),
  ).toBeLessThanOrEqual(1);
  expect(carries.frame.x + carries.frame.width).toBeLessThanOrEqual(right.frame.x + right.frame.width + 1);
  await app.screenshot("tmp/round7/quick2-panel-light.png");

  await app.setColorScheme("dark");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.screenshot("tmp/round7/quick2-panel-dark.png");
  await app.setColorScheme("light");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);

  await app.press("label:装备");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-items") !== null);
  const itemsTree = app.layoutTree();
  expect(findNode(itemsTree, "overlay-quick")).toBeNull();
  expect(findNode(itemsTree, "overlay-heroes")).not.toBeNull();
  expect(findNode(itemsTree, "overlay-priority-row")!.children.length).toBe(4);
  expect(app.texts("id:overlay-priority").join(" ")).toContain("60%");
  expect(app.texts("id:overlay-priority").join(" ")).not.toContain("×");
  expect(app.texts("id:overlay-priority").join(" ")).not.toContain("反曲之弓");
  expect(findNode(itemsTree, "overlay-carries")!.children.length).toBe(2);
  expect(imagesUnder(itemsTree, "overlay-items")).toBeGreaterThanOrEqual(10);
  await app.screenshot("tmp/round7/quick2-items.png");

  await app.press("label:变阵");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-groups") !== null);
  const compsTree = app.layoutTree();
  expect(findNode(compsTree, "overlay-items")).toBeNull();
  expect(findNode(compsTree, "overlay-groups")!.children.length).toBe(1);
  expect(app.texts("id:overlay-win-rate")).toEqual([]);
  expect(app.texts("id:overlay-groups").join(" ")).toContain("4 人");
  expect(app.texts("id:overlay-groups").join(" ")).not.toContain("%");
  expect(app.texts("id:overlay-groups").join(" ")).not.toContain("场");
  expect(imagesUnder(compsTree, "overlay-groups")).toBeGreaterThanOrEqual(2);
  await app.screenshot("tmp/round7/quick2-comps.png");

  await app.press("label:条件");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-dist") !== null);
  expect(findNode(app.layoutTree(), "overlay-groups")).toBeNull();
  expect(findNode(app.layoutTree(), "overlay-condition-row")).not.toBeNull();
  expect(app.texts("id:overlay-condition").join(" ")).toContain("升级咯！");

  await app.press("label:英雄");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-units") !== null);
  const unitsTree = app.layoutTree();
  expect(findNode(unitsTree, "overlay-dist")).toBeNull();
  expect(collect(unitsTree, "overlay-unit")).toHaveLength(9);
  expect(app.texts("id:overlay-star")).toEqual(["1★ 5.44"]);
  expect(app.texts("id:overlay-units").join(" ")).not.toContain("件");
  await app.screenshot("tmp/round7/quick2-units.png");
});

test("悬浮窗内容：真实形态速览的头部横带、单行变阵与网格块", async () => {
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: realNetwork,
    height: 1400,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-builds") !== null);
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-priority") !== null);
  await app.waitFor("label:爵士乐 激活 4");

  const tree = app.layoutTree();
  const card = findNode(tree, "overlay-card")!;
  const drag = findNode(tree, "overlay-drag")!;
  const core = findNode(tree, "overlay-core")!;
  const stats = findNode(tree, "overlay-core-stats")!;
  const tabs = findNode(tree, "overlay-tabs")!;
  const quick = findNode(tree, "overlay-quick")!;
  const left = findNode(tree, "overlay-quick-left")!;
  const right = findNode(tree, "overlay-quick-right")!;
  const board = findNode(tree, "overlay-board")!;
  expect(card.clipped).toBe(false);

  expect(Math.abs(drag.frame.y - (card.frame.y + 12))).toBeLessThanOrEqual(1);
  expect(drag.frame.y + drag.frame.height).toBeLessThanOrEqual(core.frame.y + 1);
  expect(core.frame.y + core.frame.height).toBeLessThanOrEqual(tabs.frame.y + 1);
  expect(tabs.frame.y + tabs.frame.height).toBeLessThanOrEqual(quick.frame.y + 1);
  expect(app.texts("id:overlay-stat")).toEqual(["均排3.70", "前四60.7%", "登顶42.3%", "登场0.26/8"]);
  const statNodes = collect(tree, "overlay-stat");
  expect(statNodes).toHaveLength(4);
  for (const node of statNodes) {
    expect(node.frame.y).toBeGreaterThanOrEqual(core.frame.y - 1);
    expect(node.frame.y + node.frame.height).toBeLessThanOrEqual(core.frame.y + core.frame.height + 1);
  }
  expect(new Set(statNodes.map((node) => Math.round(node.frame.width))).size).toBe(1);
  for (const node of statNodes) {
    const center = node.frame.x + node.frame.width / 2;
    const cells = (node.children ?? []).filter((child) => child.type === "text");
    expect(cells).toHaveLength(2);
    for (const cell of cells) {
      expect(Math.abs(cell.frame.x + cell.frame.width / 2 - center)).toBeLessThanOrEqual(1);
    }
  }
  expect(stats.frame.x + stats.frame.width).toBeLessThanOrEqual(card.frame.x + card.frame.width - 11);

  const coreCells = findNode(tree, "overlay-heroes")!.children ?? [];
  expect(coreCells).toHaveLength(10);
  expect(new Set(coreCells.map((cell) => Math.round(cell.frame.y))).size).toBe(1);
  expect(coreCells.some((cell) => cell.clipped)).toBe(false);
  expect(coreCells[9]!.frame.x + coreCells[9]!.frame.width).toBeLessThanOrEqual(stats.frame.x - 1);
  expect(coreCells[0]!.frame.x).toBeGreaterThanOrEqual(card.frame.x + 11);

  expect(Math.round(left.frame.width)).toBe(348);
  expect(Math.round(right.frame.width)).toBeGreaterThanOrEqual(390);
  expect(Math.round(right.frame.width)).toBeLessThanOrEqual(394);
  expect(Math.round(left.frame.width + right.frame.width + 16)).toBeGreaterThanOrEqual(755);

  const buildNodes = collect(tree, "overlay-quick-build");
  expect(buildNodes).toHaveLength(4);
  const buildTexts = app.texts("id:overlay-quick-build");
  expect(buildTexts).toHaveLength(4);
  expect(buildTexts[0]).toContain("10 人成型");
  expect(buildTexts[1]).toContain("6 人成型");
  for (const text of buildTexts) {
    expect(text).not.toContain("场");
    expect(text).not.toContain("%");
    expect(text).not.toContain("均排");
  }
  expect(app.texts("id:overlay-quick-win-rate")).toEqual([]);
  expect(app.texts("id:overlay-quick-build-sample")).toEqual([]);
  expect(app.texts().join(" ")).not.toContain("—");

  const buildPeople = collect(tree, "overlay-quick-build-people");
  expect(buildPeople).toHaveLength(4);
  for (const node of buildPeople) {
    expect(Math.abs(node.frame.x - left.frame.x)).toBeLessThanOrEqual(0.5);
  }
  expect(collect(tree, "overlay-quick-build-meta")).toHaveLength(0);
  const buildRows = collect(tree, "overlay-quick-build-heroes");
  expect(buildRows.map((row) => (row.children ?? []).length)).toEqual([10, 6, 5, 4]);
  for (const row of buildRows) {
    const cells = row.children ?? [];
    expect(new Set(cells.map((cell) => Math.round(cell.frame.y))).size).toBe(1);
    expect(cells[0]!.frame.x).toBeGreaterThanOrEqual(left.frame.x);
    expect(
      cells[cells.length - 1]!.frame.x + cells[cells.length - 1]!.frame.width,
    ).toBeLessThanOrEqual(left.frame.x + left.frame.width + 1);
  }
  for (let index = 1; index < buildNodes.length; index += 1) {
    expect(buildNodes[index]!.frame.y).toBeGreaterThanOrEqual(
      buildNodes[index - 1]!.frame.y + buildNodes[index - 1]!.frame.height,
    );
  }

  const win = findNode(tree, "overlay-quick-win")!;
  expect(win.frame.x + win.frame.width).toBeLessThanOrEqual(left.frame.x + left.frame.width + 1);
  expect(win.frame.y).toBeGreaterThanOrEqual(
    buildNodes[buildNodes.length - 1]!.frame.y + buildNodes[buildNodes.length - 1]!.frame.height - 1,
  );
  const hexGrid = findNode(tree, "overlay-quick-hexes")!;
  const hexCards = hexGrid.children ?? [];
  expect(hexCards).toHaveLength(3);
  expect(new Set(hexCards.map((cell) => Math.round(cell.frame.y))).size).toBe(1);
  const traitGrid = findNode(tree, "overlay-traits")!;
  const traitCards = traitGrid.children ?? [];
  expect(traitCards).toHaveLength(3);
  expect(new Set(traitCards.map((cell) => Math.round(cell.frame.y))).size).toBe(1);
  for (const cell of [...hexCards, ...traitCards]) {
    expect(cell.frame.x).toBeGreaterThanOrEqual(left.frame.x);
    expect(cell.frame.x + cell.frame.width).toBeLessThanOrEqual(left.frame.x + left.frame.width + 1);
    expect(Math.round(cell.frame.width)).toBeGreaterThanOrEqual(108);
    expect(Math.round(cell.frame.width)).toBeLessThanOrEqual(116);
  }
  for (let index = 0; index < 3; index += 1) {
    expect(Math.abs(hexCards[index]!.frame.x - traitCards[index]!.frame.x)).toBeLessThanOrEqual(0.5);
    expect(Math.abs(hexCards[index]!.frame.width - traitCards[index]!.frame.width)).toBeLessThanOrEqual(
      0.5,
    );
    expect(Math.round(hexCards[index]!.frame.height)).toBe(Math.round(traitCards[index]!.frame.height));
  }
  expect(new Set([...hexCards, ...traitCards].map((cell) => Math.round(cell.frame.height))).size).toBe(1);

  expect(Math.round(board.frame.width)).toBe(Math.round(right.frame.width));
  const priorityBlock = findNode(tree, "overlay-quick-priority")!;
  const carriesBlock = findNode(tree, "overlay-quick-carries-block")!;
  const priorityRow = findNode(tree, "overlay-quick-priority-row")!;
  const priorityTitle = findNode(tree, "overlay-quick-priority-title")!;
  const carriesTitle = findNode(tree, "overlay-quick-carries-title")!;
  const leveling = findNode(tree, "overlay-quick-leveling")!;
  expect(board.frame.y + board.frame.height).toBeLessThanOrEqual(leveling.frame.y);
  expect(leveling.frame.y + leveling.frame.height).toBeLessThanOrEqual(priorityBlock.frame.y);
  expect(leveling.frame.y + leveling.frame.height).toBeLessThanOrEqual(carriesBlock.frame.y);
  expect(leveling.frame.x).toBeGreaterThanOrEqual(right.frame.x - 0.5);
  expect(Math.abs(leveling.frame.width - right.frame.width)).toBeLessThanOrEqual(1);
  expect(app.texts("id:overlay-quick-leveling-title")).toEqual(["升级"]);
  expect(app.texts("id:overlay-quick-leveling").join(" ")).not.toContain("Lvl");
  const quickTexts = app.texts("id:overlay-quick").join(" ");
  for (const banned of ["样本", "胜率", "散件", "Lvl", "Leveling"]) {
    expect(quickTexts).not.toContain(banned);
  }
  for (const heading of ["升级", "海克斯与羁绊", "装备", "主C"]) {
    expect(quickTexts).toContain(heading);
  }
  const levelCells = collect(tree, "overlay-leveling-cell");
  expect(levelCells).toHaveLength(8);
  expect(new Set(levelCells.map((cell) => Math.round(cell.frame.y))).size).toBe(1);
  expect(new Set(levelCells.map((cell) => Math.round(cell.frame.width))).size).toBe(1);
  expect(levelCells[0]!.frame.x).toBeGreaterThanOrEqual(right.frame.x - 0.5);
  expect(levelCells[7]!.frame.x + levelCells[7]!.frame.width).toBeLessThanOrEqual(
    right.frame.x + right.frame.width + 1,
  );
  expect(app.texts("id:overlay-leveling-level")).toEqual([
    "2 级",
    "3 级",
    "4 级",
    "5 级",
    "6 级",
    "7 级",
    "8 级",
    "9 级",
  ]);
  expect(app.texts("id:overlay-leveling-round")).toEqual([
    "1-3",
    "1-4",
    "2-1",
    "2-5",
    "3-2",
    "3-5",
    "4-2",
    "5-1",
  ]);
  expect(app.texts("id:overlay-leveling-gold")).toEqual([
    "2",
    "8",
    "18",
    "32",
    "52",
    "88",
    "136",
  ]);
  for (const cell of levelCells) {
    expect(cell.frame.x).toBeGreaterThanOrEqual(leveling.frame.x - 0.5);
    expect(cell.frame.x + cell.frame.width).toBeLessThanOrEqual(
      leveling.frame.x + leveling.frame.width + 1,
    );
  }
  expect(board.frame.y + board.frame.height).toBeLessThanOrEqual(priorityBlock.frame.y);
  expect(board.frame.y + board.frame.height).toBeLessThanOrEqual(carriesBlock.frame.y);
  expect(priorityBlock.frame.x + priorityBlock.frame.width).toBeLessThanOrEqual(carriesBlock.frame.x);
  expect(Math.round(priorityTitle.frame.y)).toBe(Math.round(carriesTitle.frame.y));
  expect(Math.round(priorityRow.frame.y)).toBe(
    Math.round(findNode(tree, "overlay-quick-carries")!.frame.y),
  );
  expect(Math.abs(priorityBlock.frame.x - right.frame.x)).toBeLessThanOrEqual(0.5);
  expect(Math.abs(priorityBlock.frame.width - carriesBlock.frame.width)).toBeLessThanOrEqual(1);
  expect(Math.abs(priorityBlock.frame.height - carriesBlock.frame.height)).toBeLessThanOrEqual(1);
  expect(
    Math.abs(carriesBlock.frame.x - (priorityBlock.frame.x + priorityBlock.frame.width + 8)),
  ).toBeLessThanOrEqual(1);
  expect(Math.abs(carriesBlock.frame.x + carriesBlock.frame.width - (right.frame.x + right.frame.width))).toBeLessThanOrEqual(1);
  const priorityCells = priorityRow.children ?? [];
  expect(priorityCells).toHaveLength(8);
  const priorityRows = new Map<number, number>();
  for (const cell of priorityCells) {
    const row = Math.round(cell.frame.y);
    priorityRows.set(row, (priorityRows.get(row) ?? 0) + 1);
    expect(cell.frame.x).toBeGreaterThanOrEqual(priorityRow.frame.x - 0.5);
    expect(cell.frame.x + cell.frame.width).toBeLessThanOrEqual(
      priorityRow.frame.x + priorityRow.frame.width + 1,
    );
  }
  expect([...priorityRows.values()]).toEqual([5, 3]);
  for (const cell of priorityCells) {
    const label = findNode(cell.children ?? [], "overlay-quick-priority-count");
    const icon = findNode(cell.children ?? [], "overlay-quick-priority-icon");
    expect(label).not.toBeNull();
    expect(icon).not.toBeNull();
    expect(label!.frame.y + label!.frame.height).toBeLessThanOrEqual(icon!.frame.y + 0.5);
    expect(label!.frame.x).toBeGreaterThanOrEqual(cell.frame.x - 0.5);
    expect(label!.frame.x + label!.frame.width).toBeLessThanOrEqual(
      cell.frame.x + cell.frame.width + 0.5,
    );
    expect(icon!.frame.x).toBeGreaterThanOrEqual(cell.frame.x - 0.5);
    expect(icon!.frame.x + icon!.frame.width).toBeLessThanOrEqual(
      cell.frame.x + cell.frame.width + 0.5,
    );
    expect(icon!.frame.y + icon!.frame.height).toBeLessThanOrEqual(
      cell.frame.y + cell.frame.height + 0.5,
    );
  }
  const priorityText = app.texts("id:overlay-quick-priority").join(" ");
  expect(priorityText).not.toContain("%");
  expect(priorityText).toMatch(/×\d/);
  expect(priorityText).not.toMatch(/×\s*\d{3,}/);
  expect(priorityText).not.toContain("女神之泪");
  expect(app.texts("id:overlay-quick-priority-count")).toEqual([
    "×4",
    "×3",
    "×3",
    "×2",
    "×2",
    "×2",
    "×1",
    "×1",
  ]);
  for (const name of [
    "女神之泪",
    "负极斗篷",
    "巨人腰带",
    "反曲之弓",
    "无用大棒",
    "锁子甲",
    "暴风之剑",
    "拳套",
  ]) {
    expect(app.accessibility(`label:${name}`)).not.toBeNull();
  }

  const carries = collect(tree, "overlay-quick-carry");
  expect(carries).toHaveLength(2);
  expect(app.texts("id:overlay-quick-carry-role")).toEqual(["主C", "副C"]);
  expect(Math.round(carries[0]!.frame.y)).toBe(Math.round(carries[1]!.frame.y));
  expect(carries[1]!.frame.x).toBeGreaterThan(carries[0]!.frame.x + carries[0]!.frame.width - 1);
  expect(carries[1]!.frame.x + carries[1]!.frame.width).toBeLessThanOrEqual(
    right.frame.x + right.frame.width + 1,
  );
  expect(Math.abs(carries[0]!.frame.width - carries[1]!.frame.width)).toBeLessThanOrEqual(1);
  expect(Math.abs(carries[0]!.frame.height - carries[1]!.frame.height)).toBeLessThanOrEqual(1);

  for (const image of typeNodes(card, "image")) {
    expect(image.frame.x).toBeGreaterThanOrEqual(card.frame.x + 11);
    expect(image.frame.x + image.frame.width).toBeLessThanOrEqual(card.frame.x + card.frame.width - 11);
    expect(image.frame.y + image.frame.height).toBeLessThanOrEqual(card.frame.y + card.frame.height - 11);
  }

  await app.screenshot("tmp/round7/quick5-light.png");
  await app.setColorScheme("dark");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.screenshot("tmp/round7/quick5-dark.png");
});

test("悬浮窗内容：只有主C时出一张主C卡", async () => {
  const soloDetail = {
    ...realDetail,
    heroes: realDetail.heroes.map((hero) => ({
      ...hero,
      isCarry: hero.heroId === "7553",
      isSubCarry: false,
    })),
  };
  const soloNetwork = {
    ...realNetwork,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: soloDetail } },
  };
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: soloNetwork,
    height: 1400,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-carries") !== null);
  await app.waitFor("label:爵士乐 激活 4");
  const tree = app.layoutTree();
  const carries = collect(tree, "overlay-quick-carry");
  expect(carries).toHaveLength(1);
  expect(app.texts("id:overlay-quick-carry-role")).toEqual(["主C"]);
  expect(app.accessibility("label:娑娜 主C")).not.toBeNull();
  const right = findNode(tree, "overlay-quick-right")!;
  expect(carries[0]!.frame.x).toBeGreaterThanOrEqual(right.frame.x);
  expect(carries[0]!.frame.x + carries[0]!.frame.width).toBeLessThanOrEqual(
    right.frame.x + right.frame.width + 1,
  );
});

test("悬浮窗内容：无旗标阵容按装备件数出主C块（卡密95）", async () => {
  const kamiDetail = {
    ...realDetail,
    name: "卡密95",
    heroes: [
      { id: "9301", heroId: "7553", heroName: "崔斯特", heroType: 0, isCarry: false, isSubCarry: false, isCore: false, price: 5, heroStarNum: 2, position: "4,3" },
      { id: "9302", heroId: "5563", heroName: "史密奇", heroType: 0, isCarry: false, isSubCarry: false, isCore: false, price: 4, heroStarNum: 2, position: "4,5" },
      { id: "9303", heroId: "2563", heroName: "约里克", heroType: 0, isCarry: false, isSubCarry: false, isCore: false, price: 2, heroStarNum: 3, position: "1,2" },
      { id: "9304", heroId: "3557", heroName: "梅尔", heroType: 0, isCarry: false, isSubCarry: false, isCore: false, price: 3, heroStarNum: 2, position: "3,5" },
    ],
    equips: [
      { heroId: "7553", equipId: "2025", compHeroId: "9301" },
      { heroId: "7553", equipId: "2034", compHeroId: "9301" },
      { heroId: "7553", equipId: "2028", compHeroId: "9301" },
      { heroId: "5563", equipId: "2010", compHeroId: "9302" },
      { heroId: "5563", equipId: "2012", compHeroId: "9302" },
      { heroId: "5563", equipId: "2006", compHeroId: "9302" },
      { heroId: "2563", equipId: "2022", compHeroId: "9303" },
      { heroId: "2563", equipId: "2024", compHeroId: "9303" },
      { heroId: "2563", equipId: "2038", compHeroId: "9303" },
      { heroId: "3557", equipId: "2025", compHeroId: "9304" },
      { heroId: "3557", equipId: "2038", compHeroId: "9304" },
    ],
  };
  const kamiNetwork = {
    ...realNetwork,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: {
      body: { code: 200, data: kamiDetail },
    },
  };
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: kamiNetwork,
    height: 1400,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitFor("琴女17");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-carries") !== null);
  const tree = app.layoutTree();
  expect(findNode(tree, "overlay-quick-carries-title")).not.toBeNull();
  const carries = collect(tree, "overlay-quick-carry");
  expect(carries).toHaveLength(3);
  expect(app.texts("id:overlay-quick-carry-role")).toEqual(["主C", "主C", "主C"]);
  expect(app.accessibility("label:崔斯特 主C")).not.toBeNull();
  expect(app.accessibility("label:史密奇 主C")).not.toBeNull();
  expect(app.accessibility("label:约里克 主C")).not.toBeNull();
  expect(app.accessibility("label:梅尔 主C")).toBeNull();
  expect(app.texts("id:overlay-quick-carries").join(" ")).not.toContain("梅尔");
});

test("悬浮窗内容：旗标与装备记录都没有时主C块不渲染", async () => {
  const bareDetail = {
    ...realDetail,
    heroes: realDetail.heroes.map((hero) => ({ ...hero, isCarry: false, isSubCarry: false })),
    equips: [],
  };
  const bareNetwork = {
    ...realNetwork,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: {
      body: { code: 200, data: bareDetail },
    },
  };
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: bareNetwork,
    height: 1400,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-lower") !== null);
  await app.waitFor("label:爵士乐 激活 4");
  const tree = app.layoutTree();
  expect(findNode(tree, "overlay-quick-carries-block")).toBeNull();
  expect(findNode(tree, "overlay-quick-priority")).toBeNull();
  expect(collect(tree, "overlay-quick-carry")).toHaveLength(0);
  expect(app.texts("id:overlay-quick").join(" ")).not.toContain("主C");
});

test("悬浮窗内容：速览变阵行、变阵分区与英雄分区都不带场次胜率与装备件数", async () => {
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: realNetwork,
    height: 1400,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-builds") !== null);
  await app.waitFor("label:爵士乐 激活 4");
  const buildText = app.texts("id:overlay-quick-build").join(" ");
  expect(buildText).toContain("人成型");
  expect(buildText).not.toContain("场");
  expect(buildText).not.toContain("%");
  expect(buildText).not.toContain("·");
  expect(app.texts("id:overlay-quick-win-rate")).toEqual([]);
  expect(app.texts("id:overlay-quick-build-sample")).toEqual([]);

  await app.press("label:变阵");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-groups") !== null);
  const compsText = app.texts("id:overlay-groups").join(" ");
  expect(compsText).toContain("10 人");
  expect(compsText).not.toContain("%");
  expect(compsText).not.toContain("场");
  expect(collect(app.layoutTree(), "overlay-win-rate")).toHaveLength(0);

  await app.press("label:英雄");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-units") !== null);
  const unitsText = app.texts("id:overlay-units").join(" ");
  expect(unitsText.length).toBeGreaterThan(0);
  expect(unitsText).not.toContain("件");
  expect(app.texts("id:overlay-star").length).toBeGreaterThanOrEqual(1);
});

test("悬浮窗内容：变阵卡片点开放大占满面板宽，收起回列表，切分区重置", async () => {
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: realNetwork,
    height: 1400,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-builds") !== null);
  await app.waitFor("label:爵士乐 激活 4");

  await app.press("label:变阵");
  await app.waitUntil(() => collect(app.layoutTree(), "overlay-group").length === 4);
  const listTree = app.layoutTree();
  const grid = findNode(listTree, "overlay-groups")!;
  const small = collect(listTree, "overlay-group");
  const smallWidth = small[0]!.frame.width;
  const smallBoard = small[0]!.children[1]!;
  expect(smallWidth).toBeLessThan(grid.frame.width / 2);
  expect(app.accessibility("label:收起")).toBeNull();

  await app.press("label:10 人变阵");
  await app.waitUntil(() => app.accessibility("label:收起") !== null);
  const zoomTree = app.layoutTree();
  const zoomed = collect(zoomTree, "overlay-group");
  expect(zoomed).toHaveLength(1);
  expect(Math.abs(zoomed[0]!.frame.width - findNode(zoomTree, "overlay-groups")!.frame.width)).toBeLessThanOrEqual(1);
  expect(zoomed[0]!.frame.width).toBeGreaterThan(smallWidth * 2);
  expect(zoomed[0]!.children[1]!.frame.width).toBeGreaterThan(smallBoard.frame.width * 2);
  expect(app.texts("id:overlay-group-collapse")).toEqual(["收起"]);

  await app.press("label:收起");
  await app.waitUntil(() => collect(app.layoutTree(), "overlay-group").length === 4);
  expect(app.accessibility("label:收起")).toBeNull();
  expect(
    Math.abs(collect(app.layoutTree(), "overlay-group")[0]!.frame.width - smallWidth),
  ).toBeLessThanOrEqual(1);

  await app.press("label:10 人变阵");
  await app.waitUntil(() => app.accessibility("label:收起") !== null);
  await app.press("label:速览");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick") !== null);
  await app.press("label:变阵");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-groups") !== null);
  expect(collect(app.layoutTree(), "overlay-group")).toHaveLength(4);
  expect(app.accessibility("label:收起")).toBeNull();
});

test("悬浮窗内容：完整面板 780 宽下棋盘与官方图片都在卡片内", async () => {
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: wideNetwork,
    height: 1200,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.waitFor("label:狂战士 激活 2");

  const tree = app.layoutTree();
  const host = findNode(tree, "overlay-host")!;
  const card = findNode(tree, "overlay-card")!;
  const board = findNode(tree, "overlay-board")!;
  const left = findNode(tree, "overlay-quick-left")!;
  const right = findNode(tree, "overlay-quick-right")!;
  const heroes = findNode(tree, "overlay-heroes")!;
  expect(Math.round(host.frame.width)).toBe(780);
  expect(card.clipped).toBe(false);
  expect(board.clipped).toBe(false);
  expect(left.frame.x + left.frame.width).toBeLessThan(right.frame.x);
  expect(right.frame.x + right.frame.width).toBeLessThanOrEqual(card.frame.x + card.frame.width - 11);
  expect(board.frame.x).toBeGreaterThanOrEqual(right.frame.x);
  expect(board.frame.x + board.frame.width).toBeLessThanOrEqual(right.frame.x + right.frame.width + 1);
  const cells = heroes.children ?? [];
  expect(cells).toHaveLength(10);
  const rows = new Set(cells.map((cell) => Math.round(cell.frame.y)));
  expect(rows.size).toBe(1);
  expect(cells[9]!.frame.x + cells[9]!.frame.width).toBeLessThanOrEqual(card.frame.x + card.frame.width - 11);
  for (const name of ["overlay-quick-builds", "overlay-quick-win"]) {
    const block = findNode(tree, name)!;
    expect(block).not.toBeNull();
    expect(block.frame.x).toBeGreaterThanOrEqual(left.frame.x);
    expect(block.frame.x + block.frame.width).toBeLessThanOrEqual(left.frame.x + left.frame.width + 1);
    expect(block.frame.y + block.frame.height).toBeLessThanOrEqual(card.frame.y + card.frame.height - 11);
  }
  expect(findNode(tree, "overlay-quick-priority")).not.toBeNull();
  expect(findNode(tree, "overlay-quick-carries")).not.toBeNull();
  expect(findNode(tree, "overlay-traits")).not.toBeNull();
  for (const image of typeNodes(card, "image")) {
    expect(image.frame.x).toBeGreaterThanOrEqual(card.frame.x + 11);
    expect(image.frame.x + image.frame.width).toBeLessThanOrEqual(card.frame.x + card.frame.width - 11);
    expect(image.frame.y + image.frame.height).toBeLessThanOrEqual(card.frame.y + card.frame.height - 11);
  }
});

test("悬浮窗内容：超过 10 个英雄时变阵头像截到 10 个带 +N、核心行也截到 10 个", async () => {
  const overHeroIds = [...realBuildHeroIds, 17553, 15563, 12563];
  const overBuild = {
    id: "rb-13",
    gameVersion: "19.2d",
    peopleNum: 13,
    sampleCount: 88,
    winRate: 81.5,
    avgPlacement: 3.11,
    topRate: null,
    top4Rate: null,
    buildKey: overHeroIds.join("|"),
    heroes: overHeroIds.map((heroId, index) => ({
      heroId,
      heroBaseId: Number(String(heroId).slice(1)),
      heroStarNum: 2,
      heroType: 0,
      position: `${(index % 4) + 1},${(index % 7) + 1}`,
    })),
    rank: 1,
    updatedAt: "2026-12-29T21:25:44.802Z",
  };
  const overDetail = {
    ...realDetail,
    heroes: [
      ...realDetail.heroes,
      {
        id: "9011",
        heroId: "9999",
        heroName: "测试",
        heroType: 0,
        isCarry: false,
        isSubCarry: false,
        isCore: false,
        price: 3,
        heroStarNum: 2,
        position: "3,6",
      },
    ],
  };
  const overNetwork = {
    ...realNetwork,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: overDetail } },
    [`GET ${DATAJ}/comp/150/battle-builds?setId=19&gameVersion=19.2d`]: {
      body: { code: 200, data: [{ peopleNum: 13, playRate: null, builds: [overBuild] }] },
    },
  };
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: overNetwork,
    height: 1400,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-build-heroes") !== null);
  await app.waitFor("label:爵士乐 激活 4");
  const tree = app.layoutTree();
  const left = findNode(tree, "overlay-quick-left")!;
  const coreCells = findNode(tree, "overlay-heroes")!.children ?? [];
  expect(coreCells).toHaveLength(10);
  expect(new Set(coreCells.map((cell) => Math.round(cell.frame.y))).size).toBe(1);
  expect(coreCells.some((cell) => cell.clipped)).toBe(false);
  const row = findNode(tree, "overlay-quick-build-heroes")!;
  expect(countType(row.children ?? [], "image")).toBe(10);
  const images = typeNodes(row, "image");
  expect(new Set(images.map((image) => Math.round(image.frame.y))).size).toBe(1);
  expect(app.texts("id:overlay-quick-build-extra")).toEqual(["+3"]);
  const extra = findNode(tree, "overlay-quick-build-extra")!;
  expect(extra.frame.x).toBeGreaterThanOrEqual(left.frame.x);
  expect(extra.frame.x + extra.frame.width).toBeLessThanOrEqual(left.frame.x + left.frame.width + 1);
  expect(extra.frame.y + extra.frame.height).toBeLessThanOrEqual(row.frame.y + row.frame.height + 1);
  expect(Math.round(extra.frame.y)).toBeGreaterThanOrEqual(Math.round(row.frame.y));
});

test("悬浮窗内容：速览缺变阵与海克斯羁绊数据时两块都不渲染", async () => {
  const bareDetail = { ...richDetail, traits: [], conditions: [], placementDistribution: [] };
  const bareNetwork = {
    ...richNetwork,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: bareDetail } },
    [`GET ${DATAJ}/comp/150/battle-builds?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: [] } },
  };
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: bareNetwork,
    height: 1200,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-quick-priority") !== null);
  const tree = app.layoutTree();
  expect(findNode(tree, "overlay-quick-left")).not.toBeNull();
  expect(findNode(tree, "overlay-quick-builds")).toBeNull();
  expect(findNode(tree, "overlay-quick-win")).toBeNull();
  expect(findNode(tree, "overlay-traits")).toBeNull();
  expect(app.texts().join(" ")).not.toContain("海克斯与羁绊");
  expect(app.texts().join(" ")).not.toContain("变阵");
  expect(findNode(tree, "overlay-quick-priority-row")!.children.length).toBe(8);
  expect(findNode(tree, "overlay-quick-carries")!.children.length).toBe(2);
  expect(findNode(tree, "overlay-board")!.clipped).toBe(false);
  await app.screenshot("tmp/round7/quick2-bare.png");
});

test("悬浮窗内容：分区空数据时不出现对应选项", async () => {
  const sparseDetail = { ...richDetail, conditions: [], placementDistribution: [] };
  const sparseNetwork = {
    ...richNetwork,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: sparseDetail } },
    [`GET ${DATAJ}/comp/150/battle-builds?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: [] } },
  };
  const app = await open("./OverlayContentHarness.tsx", {
    ...openOptions,
    network: sparseNetwork,
    height: 1200,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-tabs") !== null);
  await app.waitUntil(() => (findNode(app.layoutTree(), "overlay-tabs")?.children ?? []).length >= 3);
  const tabs = (findNode(app.layoutTree(), "overlay-tabs")?.children ?? []).map((node) => node.testID);
  expect(tabs).toEqual(["overlay-tab-quick", "overlay-tab-items", "overlay-tab-units"]);
  expect(app.accessibility("label:变阵")).toBeNull();
  expect(app.accessibility("label:条件")).toBeNull();
  expect(app.texts("id:overlay-ready")).toEqual([]);
});

test("悬浮窗内容：阵容详情请求失败时给短提示而不是一直转圈", async () => {
  const failing = {
    ...network,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { status: 404, body: "not found" },
  };
  const app = await open("./OverlayContentHarness.tsx", { ...openOptions, network: failing });
  await app.waitFor("琴女17");
  await app.waitFor("加载失败");
  expect(findNode(app.layoutTree(), "overlay-heroes")).toBeNull();
});

test("悬浮窗页面：没有预览，控制条置顶、阵容卡片铺满整行", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.waitUntil(() => CARD_LABELS.every((label) => app.layout(`label:${label}`) !== null));

  const tree = app.layoutTree();
  expect(app.texts().join(" ")).not.toContain("预览");
  expect(findNode(tree, "overlay-preview")).toBeNull();
  expect(findNode(tree, "overlay-preview-col")).toBeNull();
  expect(findNode(tree, "overlay-card")).toBeNull();
  expect(findNode(tree, "overlay-strip")).toBeNull();
  expect(findNode(tree, "overlay-panel")).toBeNull();
  expect(findNode(tree, "overlay-host")).toBeNull();

  const controls = findNode(tree, "overlay-controls");
  const comps = findNode(tree, "overlay-comps");
  expect(controls).not.toBeNull();
  expect(comps).not.toBeNull();
  expect(Math.round(comps!.frame.y)).toBeGreaterThanOrEqual(Math.round(bottom(controls!)));
  expect(comps!.frame.x).toBeGreaterThanOrEqual(230);
  expect(comps!.frame.x + comps!.frame.width).toBeGreaterThanOrEqual(1280 - 25);

  const cards = CARD_LABELS.map((label) => app.layout(`label:${label}`)!);
  expect(new Set(cards.map((card) => Math.round(card.width))).size).toBe(1);
  expect(new Set(cards.map((card) => Math.round(card.height))).size).toBe(1);
  expect(new Set(cards.map((card) => Math.round(card.y))).size).toBe(1);
  expect(Math.round(cards[0]!.width)).toBeGreaterThanOrEqual(330);
  expect(cards[0]!.y + cards[0]!.height).toBeLessThan(820);
  for (const card of cards) {
    expect(card.x).toBeGreaterThanOrEqual(comps!.frame.x - 1);
    expect(card.x + card.width).toBeLessThanOrEqual(comps!.frame.x + comps!.frame.width + 1);
  }

  await app.waitUntil(() => app.texts("id:overlay-card-stat").length === 12);
  expect(app.texts("id:overlay-card-stat").slice(0, 4)).toEqual(["3.70", "60.7%", "42.3%", "0.26/8"]);
  expect(collect(app.layoutTree(), "overlay-card-stats")).toHaveLength(3);

  const buttons = namesByRole(app.accessibility(), "button");
  expect(buttons.filter((name) => name.includes("上一套"))).toEqual(["上一套阵容"]);
  expect(buttons.filter((name) => name.includes("下一套"))).toEqual(["下一套阵容"]);
  expect(buttons.some((name) => name.includes("关闭悬浮窗"))).toBe(false);

  await app.press("label:悬浮窗开关");
  await app.waitFor("琴女17");
  expect(app.texts().join(" ")).toContain("关闭悬浮窗");
  expect(app.texts().join(" ")).toContain("对局悬浮窗");
  await app.screenshot("tmp/overlay-r6-page-strip.png");
});

test("悬浮窗页面：卡片头像放大到 44 以上、每行 5 个、不越界不被裁", async () => {
  const app = await open("./OverlayHarness.tsx", { ...openOptions, network: richNetwork });
  await app.waitFor("琴女17");
  await app.waitUntil(() => CARD_LABELS.every((label) => app.layout(`label:${label}`) !== null));

  const tree = app.layoutTree();
  const cards = CARD_LABELS.map((label) => app.layout(`label:${label}`)!);
  const blocks = collect(tree, "overlay-card-heroes");
  expect(blocks).toHaveLength(CARD_LABELS.length);

  const images = typeNodes(blocks[0]!, "image");
  expect(images).toHaveLength(9);
  for (const image of images) {
    expect(Math.round(image.frame.width)).toBeGreaterThanOrEqual(44);
    expect(Math.round(image.frame.width)).toBeLessThanOrEqual(48);
    expect(image.frame.x).toBeGreaterThanOrEqual(blocks[0]!.frame.x - 0.5);
    expect(image.frame.x + image.frame.width).toBeLessThanOrEqual(
      blocks[0]!.frame.x + blocks[0]!.frame.width + 1,
    );
    expect(image.frame.y).toBeGreaterThanOrEqual(blocks[0]!.frame.y - 0.5);
    expect(image.frame.y + image.frame.height).toBeLessThanOrEqual(
      blocks[0]!.frame.y + blocks[0]!.frame.height + 1,
    );
    expect(image.frame.x).toBeGreaterThanOrEqual(cards[0]!.x);
    expect(image.frame.x + image.frame.width).toBeLessThanOrEqual(cards[0]!.x + cards[0]!.width + 1);
    expect(image.frame.y + image.frame.height).toBeLessThanOrEqual(cards[0]!.y + cards[0]!.height + 1);
  }
  const rows = [...new Set(images.map((image) => Math.round(image.frame.y)))];
  expect(rows).toHaveLength(2);
  const perRow = rows
    .map((row) => images.filter((image) => Math.round(image.frame.y) === row).length)
    .sort((left, right) => right - left);
  expect(perRow).toEqual([5, 4]);
  for (const block of blocks) {
    expect(block.frame.x).toBeGreaterThanOrEqual(0);
    expect(block.clipped).toBe(false);
  }
  await app.screenshot("tmp/overlay-r6-page-panel.png");

  await app.setViewport(1024, 900);
  await app.waitUntil(() => {
    const grid = findNode(app.layoutTree(), "overlay-comps");
    const last = app.layout(`label:${CARD_LABELS[2]}`);
    if (!grid || !last) return false;
    return Math.round(grid.frame.width) < 1000 && last.x + last.width <= grid.frame.x + grid.frame.width + 1;
  });
  const narrowTree = app.layoutTree();
  const narrowGrid = findNode(narrowTree, "overlay-comps")!;
  const narrowCards = CARD_LABELS.map((label) => app.layout(`label:${label}`)!);
  expect(new Set(narrowCards.map((card) => Math.round(card.width))).size).toBe(1);
  expect(new Set(narrowCards.map((card) => Math.round(card.height))).size).toBe(1);
  expect(Math.round(narrowCards[0]!.width)).toBeGreaterThanOrEqual(370);
  expect(Math.round(narrowCards[1]!.y)).toBe(Math.round(narrowCards[0]!.y));
  expect(Math.round(narrowCards[1]!.x)).toBeGreaterThan(Math.round(narrowCards[0]!.x));
  expect(Math.round(narrowCards[2]!.y)).toBeGreaterThan(Math.round(narrowCards[0]!.y));
  for (const card of narrowCards) {
    expect(card.x + card.width).toBeLessThanOrEqual(narrowGrid.frame.x + narrowGrid.frame.width + 1);
  }
  const narrowImages = typeNodes(collect(narrowTree, "overlay-card-heroes")[0]!, "image");
  expect(narrowImages).toHaveLength(9);
  const narrowRows = new Set(narrowImages.map((image) => Math.round(image.frame.y)));
  expect(narrowRows.size).toBe(2);
  const narrowPerRow = [...narrowRows]
    .map((row) => narrowImages.filter((image) => Math.round(image.frame.y) === row).length)
    .sort((left, right) => right - left);
  expect(narrowPerRow).toEqual([5, 4]);
  for (const image of narrowImages) {
    expect(Math.round(image.frame.width)).toBeGreaterThanOrEqual(44);
  }
  await app.screenshot("tmp/overlay-r6-card.png");
});

test("悬浮窗：下一套与上一套轮换阵容", async () => {
  const app = await open("./OverlayHarness.tsx", {
    ...openOptions,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitFor("琴女17");
  await app.waitUntil(() => app.accessibility("label:下一套阵容")?.disabled === false);
  expect(app.accessibility(`label:${CARD_LABELS[0]}`)?.selected).toBe(true);

  await app.press("label:悬浮窗开关");
  await app.waitFor("关闭悬浮窗");
  const win = app.window("overlay");
  await app.waitUntil(() => win.state() !== null);
  await app.waitUntil(() => app.requests().some((req) => req.url.includes("/comp/150/equips")));

  await app.press("label:下一套阵容");
  await app.waitUntil(() => app.accessibility(`label:${CARD_LABELS[1]}`)?.selected === true);
  expect(app.accessibility(`label:${CARD_LABELS[0]}`)?.selected).toBe(false);
  expect(collect(app.layoutTree(), "overlay-card-heroes").length).toBe(3);
  await app.waitUntil(() => app.requests().some((req) => req.url.includes("/comp/126/equips")));

  await app.press("label:下一套阵容");
  await app.waitUntil(() => app.accessibility(`label:${CARD_LABELS[2]}`)?.selected === true);
  await app.waitUntil(() => app.requests().some((req) => req.url.includes("/comp/777/equips")));

  await app.press("label:下一套阵容");
  await app.waitUntil(() => app.accessibility(`label:${CARD_LABELS[0]}`)?.selected === true);

  await app.press("label:上一套阵容");
  await app.waitUntil(() => app.accessibility(`label:${CARD_LABELS[2]}`)?.selected === true);
});

test("悬浮窗：收藏来源显示收藏阵容并可切回强势", async () => {
  const storage = {
    "golden-cc.favorites.v1": JSON.stringify({
      comps: [{ compId: "126", gameVersion: "19.2d", name: "6护卫" }],
      official: [],
    }),
  };
  const app = await open("./OverlayHarness.tsx", { ...openOptions, storage });
  await app.waitFor("琴女17");
  expect(collect(app.layoutTree(), "overlay-card-heroes")).toHaveLength(3);

  await app.press("label:我的收藏");
  await app.waitUntil(() => collect(app.layoutTree(), "overlay-card-heroes").length === 1);
  expect(app.accessibility("label:第 1 套 6护卫")).not.toBeNull();
  expect(app.accessibility("label:第 2 套 6护卫")).toBeNull();

  await app.press("label:强势阵容");
  await app.waitUntil(() => collect(app.layoutTree(), "overlay-card-heroes").length === 3);
  expect(app.accessibility(`label:${CARD_LABELS[0]}`)).not.toBeNull();
});

test("悬浮窗：收藏为空时显示空态", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("label:我的收藏");
  await app.waitFor("还没有收藏阵容");
  expect(findNode(app.layoutTree(), "overlay-comps")).toBeNull();
});

test("悬浮窗：样式与位置从存储恢复，切换样式窗口变宽且不动位置", async () => {
  const app = await open("./OverlayHarness.tsx", {
    ...openOptions,
    network: richNetwork,
    height: 1000,
    storage: {
      "golden-cc.overlay-style": "panel",
      "golden-cc.overlay-origin": JSON.stringify({ x: 160, y: 120 }),
    },
  });
  await app.waitFor("琴女17");
  await app.waitUntil(() => app.accessibility("label:完整面板")?.pressed === "true");
  const controlsHeight = Math.round(findNode(app.layoutTree(), "overlay-controls")!.frame.height);

  await app.press("label:悬浮窗开关");
  const win = app.window("overlay");
  await app.waitUntil(() => {
    const state = win.state();
    return (
      state !== null &&
      Math.round(state.bounds.size.width) === 780 &&
      Math.round(state.bounds.origin.x) === 160 &&
      Math.round(state.bounds.origin.y) === 120
    );
  });

  await app.press("label:紧凑条");
  await app.waitUntil(() => app.accessibility("label:紧凑条")?.pressed === "true");
  await app.waitUntil(() => Math.round(win.state()!.bounds.size.width) === 520);
  const after = win.state()!;
  expect(Math.round(after.bounds.origin.x)).toBe(160);
  expect(Math.round(after.bounds.origin.y)).toBe(120);
  expect(app.storage()["golden-cc.overlay-style"]).toBe("strip");
  expect(Math.round(findNode(app.layoutTree(), "overlay-controls")!.frame.height)).toBe(controlsHeight);
});

test("悬浮窗：完整面板高度变化后窗口被拉回屏内", async () => {
  const app = await open("./OverlayHarness.tsx", {
    ...openOptions,
    network: richNetwork,
    height: 1000,
    storage: { "golden-cc.overlay-origin": JSON.stringify({ x: 5000, y: 5000 }) },
  });
  await app.waitFor("琴女17");
  await app.press("label:悬浮窗开关");
  const win = app.window("overlay");
  await app.waitUntil(() => win.state() !== null);
  const before = win.state()!;
  expect(Math.round(before.bounds.size.width)).toBe(520);
  expect(Math.round(before.bounds.origin.x)).toBeLessThan(5000);
  expect(Math.round(before.bounds.origin.y)).toBeLessThan(5000);

  await app.press("label:完整面板");
  await app.waitUntil(() => Math.round(win.state()!.bounds.size.width) === 780);
  await app.waitUntil(() => Math.round(win.state()!.bounds.origin.x) < Math.round(before.bounds.origin.x));
  const after = win.state()!;
  expect(Math.round(after.bounds.size.width)).toBe(780);
  expect(Math.round(after.bounds.origin.x)).toBeLessThan(Math.round(before.bounds.origin.x));
  expect(Math.round(after.bounds.origin.y)).toBeLessThanOrEqual(Math.round(before.bounds.origin.y));
  expect(Math.round(after.bounds.origin.y)).toBeGreaterThanOrEqual(0);
});

test("悬浮窗内容：云顶棋盘按站位接口与官方坐标画出英雄，变阵棋盘同样有头像", async () => {
  const app = await open("./TftOverlayHarness.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...tftNetwork() },
    height: 1200,
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null, { timeout: 30000 });
  await app.waitUntil(() => imagesUnder(app.layoutTree(), "overlay-board") >= 9, { timeout: 30000 });
  expect(imagesUnder(app.layoutTree(), "overlay-board")).toBeGreaterThanOrEqual(9);
  const board = findNode(app.layoutTree(), "overlay-board");
  const rows = new Map<number, number[]>();
  for (const node of typeNodes(board!, "image")) {
    if (node.frame.height < 30) continue;
    const center = Math.round(node.frame.y + node.frame.height / 2);
    rows.set(center, [...(rows.get(center) ?? []), node.frame.x]);
  }
  const bands = Array.from(rows.entries()).sort((left, right) => left[0] - right[0]);
  expect(bands.map((entry) => entry[1].length)).toEqual([6, 2, 1]);
  expect(bands[2][1][0]).toBeGreaterThan(Math.max(...bands[0][1]));
  const positionCalls = tftProxyCalls(app.requests()).filter(
    (call) => call.alias === "tft_lineup_position",
  );
  expect(positionCalls.length).toBeGreaterThanOrEqual(1);

  await app.press("label:变阵");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-groups") !== null, { timeout: 20000 });
  await app.waitUntil(() => imagesUnder(app.layoutTree(), "overlay-groups") >= 9, { timeout: 30000 });
  expect(imagesUnder(app.layoutTree(), "overlay-groups")).toBeGreaterThanOrEqual(9);
});
