import { expect, open, test, type AccessibilityNode, type LayoutTreeNode } from "nsh/test";
import { DATAJ, GTIMG_JS, network, openOptions } from "./test-fixtures";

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
  const preview = findNode(nodes, "overlay-preview");
  const traits = findNode(nodes, "overlay-traits");
  if (!preview || !traits) return -1;
  return preview.frame.y + preview.frame.height - (traits.frame.y + traits.frame.height);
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
  { id: "9001", heroId: "7553", heroName: "娑娜", price: 5, heroStarNum: 2, isCarry: true, position: "4,3", compHeroId: "9001", heroKey: "7553" },
  { id: "9002", heroId: "5563", heroName: "盖伦", price: 4, heroStarNum: 2, isCarry: false, position: "1,4", compHeroId: "9002", heroKey: "5563" },
  { id: "9003", heroId: "2563", heroName: "蕾欧娜", price: 2, heroStarNum: 3, isCarry: false, position: "1,2", compHeroId: "9003", heroKey: "2563" },
  { id: "9004", heroId: "1550", heroName: "伊莉丝", price: 1, heroStarNum: 2, isCarry: false, position: "1,6", compHeroId: "9004", heroKey: "1550" },
  { id: "9005", heroId: "3557", heroName: "金克丝", price: 3, heroStarNum: 2, isCarry: false, position: "3,5", compHeroId: "9005", heroKey: "3557" },
  { id: "9006", heroId: "2550", heroName: "纳尔", price: 2, heroStarNum: 2, isCarry: false, position: "2,3", compHeroId: "9006", heroKey: "2550" },
  { id: "9007", heroId: "3558", heroName: "亚索", price: 3, heroStarNum: 2, isCarry: false, position: "2,7", compHeroId: "9007", heroKey: "3558" },
  { id: "9008", heroId: "3559", heroName: "卡莎", price: 4, heroStarNum: 2, isCarry: true, position: "4,6", compHeroId: "9008", heroKey: "3559" },
  { id: "9009", heroId: "3560", heroName: "阿狸", price: 2, heroStarNum: 2, isCarry: false, position: "3,1", compHeroId: "9009", heroKey: "3560" },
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
    isSubCarry: false,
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
    { heroId: "7553", equipId: "2022", compHeroId: "9001" },
    { heroId: "7553", equipId: "2010", compHeroId: "9001" },
    { heroId: "7553", equipId: "1004", compHeroId: "9001" },
    { heroId: "3559", equipId: "2022", compHeroId: "9008" },
    { heroId: "3559", equipId: "2010", compHeroId: "9008" },
    { heroId: "3559", equipId: "1002", compHeroId: "9008" },
    { heroId: "5563", equipId: "2010", compHeroId: "9002" },
    { heroId: "2563", equipId: "1002", compHeroId: "9003" },
    { heroId: "3557", equipId: "2022", compHeroId: "9005" },
  ],
  conditions: [],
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
    body: {
      version: "19.19.4",
      season: "S20",
      data: {
        2022: { id: "2022", name: "蓝霸符", picture: equipPic("2222") },
        2010: { id: "2010", name: "鬼索的狂暴之刃", picture: equipPic("2010") },
        1004: { id: "1004", name: "女神之泪", picture: equipPic("1004") },
        1002: { id: "1002", name: "反曲之弓", picture: equipPic("1002") },
      },
    },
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

test("悬浮窗页面：预览显示阵容名、英雄头像与激活羁绊", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("悬浮窗");
  await app.waitFor("强势阵容");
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
  const preview = findNode(app.layoutTree(), "overlay-preview");
  expect(preview).not.toBeNull();
  expect(Math.round(preview!.frame.width)).toBe(520);
  expect(Math.round(preview!.frame.height)).toBeLessThan(244);

  const buttons = namesByRole(app.accessibility(), "button");
  expect(buttons.filter((name) => name.includes("上一套"))).toEqual(["上一套阵容"]);
  expect(buttons.filter((name) => name.includes("下一套"))).toEqual(["下一套阵容"]);
  expect(buttons.some((name) => name.includes("关闭悬浮窗"))).toBe(false);

  await app.press("label:悬浮窗开关");
  await app.waitFor("琴女17");
  expect(app.texts().join(" ")).toContain("悬浮窗");
});

test("悬浮窗：下一套与上一套轮换阵容", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.waitUntil(() => app.accessibility("label:下一套阵容")?.disabled === false);

  await app.press("label:下一套阵容");
  await app.waitFor("6护卫");
  const urls = app.requests().map((item) => item.url);
  expect(urls.some((url) => url.includes("/comp/126?"))).toBe(true);

  await app.press("label:下一套阵容");
  await app.waitFor("未定级样本");

  await app.press("label:下一套阵容");
  await app.waitFor("琴女17");

  await app.press("label:上一套阵容");
  await app.waitFor("未定级样本");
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

  await app.press("label:我的收藏");
  await app.waitFor("6护卫");

  await app.press("label:强势阵容");
  await app.waitFor("琴女17");
});

test("悬浮窗：收藏为空时显示空态", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("label:我的收藏");
  await app.waitFor("还没有收藏阵容");
});

test("悬浮窗：九人阵容的羁绊按激活档位排序并带激活数与档位刻度", async () => {
  const app = await open("./OverlayHarness.tsx", { ...openOptions, network: richNetwork });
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
  const heroes = findNode(tree, "overlay-heroes");
  const traits = findNode(tree, "overlay-traits");
  expect(heroes).not.toBeNull();
  expect(traits).not.toBeNull();
  expect(imagesUnder(tree, "overlay-heroes")).toBeGreaterThanOrEqual(18);
  expect(imagesUnder(tree, "overlay-traits")).toBe(3);

  const preview = findNode(tree, "overlay-preview");
  expect(preview).not.toBeNull();
  expect(bottomGap(tree)).toBeGreaterThanOrEqual(12);
  expect(bottomGap(tree)).toBeLessThanOrEqual(15);
  expect(heroes!.frame.y + heroes!.frame.height).toBeLessThanOrEqual(traits!.frame.y);

  const heroNames = ["娑娜", "盖伦", "蕾欧娜", "伊莉丝", "金克丝", "纳尔", "亚索", "卡莎", "阿狸"];
  const boxes = heroNames.map((name) => app.layout(`label:${name}`));
  expect(boxes.every((box) => box !== null)).toBe(true);
  expect(boxes.map((box) => Math.round(box!.y))).toEqual(Array(9).fill(Math.round(boxes[0]!.y)));
  expect(boxes[8]!.x + boxes[8]!.width).toBeLessThanOrEqual(
    preview!.frame.x + preview!.frame.width - 12,
  );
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

  await app.screenshot("tmp/overlay-r3.png");
});

test("悬浮窗：十人阵容单行不出窗，多行羁绊撑高窗口不被裁掉", async () => {
  const app = await open("./OverlayHarness.tsx", { ...openOptions, network: wideNetwork, height: 1400 });
  await app.waitFor("琴女17");
  await app.waitFor("label:狂战士 激活 2");
  await app.waitFor("label:猎人 激活 2");

  const heroNames = ["娑娜", "盖伦", "蕾欧娜", "伊莉丝", "金克丝", "纳尔", "亚索", "卡莎", "阿狸", "瑟提"];
  await app.waitUntil(() => heroNames.every((name) => app.layout(`label:${name}`) !== null));

  const tree = app.layoutTree();
  const preview = findNode(tree, "overlay-preview");
  const traits = findNode(tree, "overlay-traits");
  expect(preview).not.toBeNull();
  expect(traits).not.toBeNull();

  const boxes = heroNames.map((name) => app.layout(`label:${name}`)!);
  expect(boxes.map((box) => Math.round(box.y))).toEqual(Array(10).fill(Math.round(boxes[0]!.y)));
  expect(boxes[9]!.x + boxes[9]!.width).toBeLessThanOrEqual(preview!.frame.x + preview!.frame.width - 12);

  const cells = traits!.children ?? [];
  expect(cells).toHaveLength(15);
  const rows = new Set(cells.map((cell) => Math.round(cell.frame.y)));
  expect(rows.size).toBeGreaterThanOrEqual(3);
  expect(bottomGap(tree)).toBeGreaterThanOrEqual(12);
  expect(bottomGap(tree)).toBeLessThanOrEqual(15);
  for (const cell of cells) {
    expect(cell.frame.y + cell.frame.height).toBeLessThanOrEqual(
      preview!.frame.y + preview!.frame.height - 12 + 1,
    );
    expect(cell.frame.x + cell.frame.width).toBeLessThanOrEqual(
      preview!.frame.x + preview!.frame.width - 12 + 1,
    );
  }

  await app.screenshot("tmp/overlay-r3-wide.png");

  await app.press("label:完整面板");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.waitUntil(() => {
    const now = app.layoutTree();
    const box = findNode(now, "overlay-preview");
    const content = findNode(now, "overlay-card");
    if (!box || !content) return false;
    return Math.round(box.frame.height) === Math.round(content.frame.height);
  });
  const panelTree = app.layoutTree();
  const panelPreview = findNode(panelTree, "overlay-preview")!;
  const panelCard = findNode(panelTree, "overlay-card")!;
  const panelBoard = findNode(panelTree, "overlay-board")!;
  expect(panelPreview).not.toBeNull();
  expect(panelCard.clipped).toBe(false);
  expect(panelBoard.clipped).toBe(false);
  expect(panelBoard.frame.x + panelBoard.frame.width).toBeLessThanOrEqual(
    panelPreview.frame.x + panelPreview.frame.width - 11,
  );
  for (const image of typeNodes(panelCard, "image")) {
    expect(image.frame.x).toBeGreaterThanOrEqual(panelPreview.frame.x + 11);
    expect(image.frame.x + image.frame.width).toBeLessThanOrEqual(
      panelPreview.frame.x + panelPreview.frame.width - 11,
    );
    expect(image.frame.y + image.frame.height).toBeLessThanOrEqual(
      panelPreview.frame.y + panelPreview.frame.height - 11,
    );
  }
  expect(findNode(panelTree, "overlay-traits")).not.toBeNull();
});

test("悬浮窗：阵容卡片等宽栅格，卡片头像不越界", async () => {
  const app = await open("./OverlayHarness.tsx", { ...openOptions, network: wideNetwork, height: 1400 });
  await app.waitFor("琴女17");
  const labels = ["第 1 套 琴女17", "第 2 套 6护卫", "第 3 套 未定级样本"];
  await app.waitUntil(() => labels.every((label) => app.layout(`label:${label}`) !== null));

  const tree = app.layoutTree();
  const comps = findNode(tree, "overlay-comps");
  expect(comps).not.toBeNull();
  const cards = labels.map((label) => app.layout(`label:${label}`)!);
  expect(cards.every((card) => card !== null)).toBe(true);

  expect(new Set(cards.map((card) => Math.round(card.width))).size).toBe(1);
  expect(new Set(cards.map((card) => Math.round(card.height))).size).toBe(1);
  const previewBox = findNode(tree, "overlay-preview")!;
  expect(Math.round(cards[0]!.x)).toBeGreaterThanOrEqual(Math.round(previewBox.frame.x + previewBox.frame.width));
  cards.forEach((card) => {
    expect(card.x + card.width).toBeLessThanOrEqual(comps!.frame.x + comps!.frame.width + 1);
    expect(card.x).toBeGreaterThanOrEqual(comps!.frame.x - 1);
  });

  const blocks = collect(tree, "overlay-card-heroes");
  expect(blocks).toHaveLength(cards.length);
  blocks.forEach((block, index) => {
    const card = cards[index]!;
    expect(block.frame.x).toBeGreaterThanOrEqual(card.x);
    expect(block.frame.x + block.frame.width).toBeLessThanOrEqual(card.x + card.width + 1);
    expect(block.frame.y + block.frame.height).toBeLessThanOrEqual(card.y + card.height + 1);
    for (const image of typeNodes(block, "image")) {
      expect(Math.round(image.frame.width)).toBeLessThanOrEqual(28);
      expect(image.frame.x).toBeGreaterThanOrEqual(card.x);
      expect(image.frame.x + image.frame.width).toBeLessThanOrEqual(card.x + card.width + 1);
      expect(image.frame.y + image.frame.height).toBeLessThanOrEqual(card.y + card.height + 1);
    }
  });
  expect(typeNodes(blocks[0]!, "image")).toHaveLength(10);
  expect(typeNodes(blocks[1]!, "image")).toHaveLength(1);
  expect(typeNodes(blocks[2]!, "image")).toHaveLength(1);

  await app.setViewport(1024, 900);
  await app.waitUntil(() => {
    const grid = findNode(app.layoutTree(), "overlay-comps");
    const last = app.layout("label:第 3 套 未定级样本");
    if (!grid || !last) return false;
    return Math.round(grid.frame.width) < 1000 && last.x + last.width <= grid.frame.x + grid.frame.width + 1;
  });
  const grid = findNode(app.layoutTree(), "overlay-comps")!;
  const narrow = labels.map((label) => app.layout(`label:${label}`)!);
  expect(new Set(narrow.map((card) => Math.round(card.width))).size).toBe(1);
  expect(new Set(narrow.map((card) => Math.round(card.height))).size).toBe(1);
  for (const card of narrow) {
    expect(card.x + card.width).toBeLessThanOrEqual(grid.frame.x + grid.frame.width + 1);
  }

  const narrowTree = app.layoutTree();
  const narrowRow = findNode(narrowTree, "overlay-body")!;
  const narrowControls = findNode(narrowTree, "overlay-controls")!;
  const narrowCol = findNode(narrowTree, "overlay-preview-col")!;
  const narrowPreview = findNode(narrowTree, "overlay-preview")!;
  expect(Math.round(narrowCol.frame.y)).toBeGreaterThanOrEqual(Math.round(bottom(narrowControls)));
  expect(Math.round(narrowRow.frame.y)).toBeGreaterThanOrEqual(Math.round(bottom(narrowControls)));
  expect(narrowCol.frame.x + narrowCol.frame.width).toBeLessThanOrEqual(narrowRow.frame.x + narrowRow.frame.width + 1);
  expect(narrowRow.frame.x + narrowRow.frame.width).toBeLessThanOrEqual(1024 - 24 + 1);
  expect(Math.round(narrowPreview.frame.width)).toBe(520);
  expect(narrowPreview.clipped).toBe(false);
  expect(narrowCol.clipped).toBe(false);
  expect(Math.round(grid.frame.y)).toBeGreaterThanOrEqual(Math.round(bottom(narrowPreview)));
  const narrowTraits = findNode(narrowTree, "overlay-traits");
  expect(narrowTraits).not.toBeNull();
  expect(narrowTraits!.frame.y + narrowTraits!.frame.height).toBeLessThanOrEqual(
    narrowPreview.frame.y + narrowPreview.frame.height - 11,
  );
  expect(narrowTraits!.frame.x + narrowTraits!.frame.width).toBeLessThanOrEqual(
    narrowPreview.frame.x + narrowPreview.frame.width - 11,
  );
  await app.screenshot("tmp/overlay-r5-page.png");
});

test("悬浮窗：阵容详情请求失败时给短提示而不是一直转圈", async () => {
  const failing = {
    ...network,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { status: 404, body: "not found" },
  };
  const app = await open("./OverlayHarness.tsx", { ...openOptions, network: failing, height: 1400 });
  await app.waitFor("琴女17");
  await app.waitFor("加载失败");
  expect(findNode(app.layoutTree(), "overlay-heroes")).toBeNull();
});

test("悬浮窗：完整面板带顶栏统计与分区选项条，切分区各区块到位并记住样式", async () => {
  const app = await open("./OverlayHarness.tsx", { ...openOptions, network: richNetwork, height: 1000 });
  await app.waitFor("琴女17");
  await app.waitFor("label:爵士乐 激活 3");

  const stripTree = app.layoutTree();
  expect(findNode(stripTree, "overlay-strip")).not.toBeNull();
  expect(findNode(stripTree, "overlay-panel")).toBeNull();
  expect(findNode(stripTree, "overlay-board")).toBeNull();
  expect(findNode(stripTree, "overlay-tabs")).toBeNull();
  expect(findNode(stripTree, "overlay-drag")).not.toBeNull();
  expect(app.texts("id:overlay-stat")).toEqual([]);
  const stripPreview = findNode(stripTree, "overlay-preview")!;
  expect(stripPreview).not.toBeNull();
  expect(Math.round(stripPreview.frame.width)).toBe(520);
  const controls = findNode(stripTree, "overlay-controls")!;
  expect(controls).not.toBeNull();
  const controlsHeight = Math.round(controls.frame.height);
  await app.screenshot("tmp/overlay-r5-strip.png");

  const detailCalls = () => app.requests().filter((item) => item.url.includes("/comp/150?")).length;
  const fetched = detailCalls();
  expect(fetched).toBeGreaterThanOrEqual(1);

  await app.press("label:完整面板");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-tabs") !== null);
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.waitFor("label:爵士乐 激活 3");
  expect(detailCalls()).toBe(fetched);

  const tree = app.layoutTree();
  expect(findNode(tree, "overlay-strip")).toBeNull();
  expect(findNode(tree, "overlay-panel")).not.toBeNull();
  expect(findNode(tree, "overlay-quick")).not.toBeNull();
  expect(app.texts("id:overlay-stat")).toEqual(["均排3.70", "前四60.7%", "登顶42.3%", "登场0.3%"]);
  expect(app.texts("id:overlay-ready")).toEqual(["4 人成型"]);
  expect(imagesUnder(tree, "overlay-marks")).toBeGreaterThanOrEqual(1);
  expect(findNode(tree, "overlay-dots")!.children.length).toBe(3);
  expect(imagesUnder(tree, "overlay-heroes")).toBeGreaterThanOrEqual(18);
  expect(imagesUnder(tree, "overlay-traits")).toBe(3);
  expect(Math.round(findNode(tree, "overlay-controls")!.frame.height)).toBe(controlsHeight);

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
  expect(card).not.toBeNull();
  expect(drag).not.toBeNull();
  expect(drag.frame.width).toBeGreaterThan(card.frame.width - 26);
  expect(Math.abs(drag.frame.x - (card.frame.x + 12))).toBeLessThanOrEqual(1);
  expect(Math.abs(drag.frame.y - (card.frame.y + 12))).toBeLessThanOrEqual(1);

  const preview = findNode(tree, "overlay-preview")!;
  const board = findNode(tree, "overlay-board")!;
  const heroes = findNode(tree, "overlay-heroes")!;
  const traits = findNode(tree, "overlay-traits")!;
  expect(Math.round(preview.frame.width)).toBe(780);
  await app.waitUntil(() => {
    const now = app.layoutTree();
    const box = findNode(now, "overlay-preview");
    const content = findNode(now, "overlay-card");
    if (!box || !content) return false;
    return Math.round(box.frame.height) === Math.round(content.frame.height);
  });
  expect(Math.round(preview.frame.height)).toBeGreaterThan(Math.round(stripPreview.frame.height) + 80);
  expect(heroes.frame.y + heroes.frame.height).toBeLessThanOrEqual(board.frame.y + 1);
  expect(board.frame.y + board.frame.height).toBeLessThanOrEqual(traits.frame.y + 1);
  expect(board.frame.x).toBeGreaterThanOrEqual(preview.frame.x + 11);
  expect(board.frame.x + board.frame.width).toBeLessThanOrEqual(preview.frame.x + preview.frame.width - 11);
  expect(board.clipped).toBe(false);
  expect(traits.frame.y + traits.frame.height).toBeLessThanOrEqual(
    preview.frame.y + preview.frame.height - 11,
  );
  expect(app.storage()["golden-cc.overlay-style"]).toBe("panel");
  await app.screenshot("tmp/overlay-r5-panel-quick.png");

  await app.press("label:装备");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-items") !== null);
  const itemsTree = app.layoutTree();
  expect(findNode(itemsTree, "overlay-quick")).toBeNull();
  expect(findNode(itemsTree, "overlay-priority-row")!.children.length).toBe(4);
  expect(app.texts("id:overlay-priority").join(" ")).toContain("×2,675");
  expect(app.texts("id:overlay-priority").join(" ")).not.toContain("反曲之弓");
  expect(findNode(itemsTree, "overlay-carries")!.children.length).toBe(2);
  expect(imagesUnder(itemsTree, "overlay-items")).toBeGreaterThanOrEqual(10);
  await app.screenshot("tmp/overlay-r5-panel-items.png");

  await app.press("label:变阵");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-groups") !== null);
  const compsTree = app.layoutTree();
  expect(findNode(compsTree, "overlay-items")).toBeNull();
  expect(findNode(compsTree, "overlay-groups")!.children.length).toBe(1);
  expect(app.texts("id:overlay-win-rate")).toEqual(["79.6%"]);
  expect(imagesUnder(compsTree, "overlay-groups")).toBeGreaterThanOrEqual(2);
  await app.screenshot("tmp/overlay-r5-panel-comps.png");

  await app.press("label:条件");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-dist") !== null);
  expect(findNode(app.layoutTree(), "overlay-groups")).toBeNull();

  await app.press("label:英雄");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-units") !== null);
  const unitsTree = app.layoutTree();
  expect(findNode(unitsTree, "overlay-dist")).toBeNull();
  expect(collect(unitsTree, "overlay-unit")).toHaveLength(9);
  expect(app.texts("id:overlay-star")).toEqual(["1★ 5.44"]);

  await app.press("label:紧凑条");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-strip") !== null);
  expect(findNode(app.layoutTree(), "overlay-panel")).toBeNull();
  expect(findNode(app.layoutTree(), "overlay-tabs")).toBeNull();
  expect(app.texts("id:overlay-stat")).toEqual([]);
  expect(Math.round(findNode(app.layoutTree(), "overlay-preview")!.frame.width)).toBe(520);
  expect(app.storage()["golden-cc.overlay-style"]).toBe("strip");
});

test("悬浮窗：分区空数据时不出现对应选项", async () => {
  const sparseDetail = { ...richDetail, conditions: [], placementDistribution: [] };
  const sparseNetwork = {
    ...richNetwork,
    [`GET ${DATAJ}/comp/150?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: sparseDetail } },
    [`GET ${DATAJ}/comp/150/battle-builds?setId=19&gameVersion=19.2d`]: { body: { code: 200, data: [] } },
  };
  const app = await open("./OverlayHarness.tsx", {
    ...openOptions,
    network: sparseNetwork,
    height: 1000,
    storage: { "golden-cc.overlay-style": "panel" },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-tabs") !== null);
  await app.waitUntil(
    () => (findNode(app.layoutTree(), "overlay-tabs")?.children ?? []).length >= 3,
  );
  const tabs = (findNode(app.layoutTree(), "overlay-tabs")?.children ?? []).map((node) => node.testID);
  expect(tabs).toEqual(["overlay-tab-quick", "overlay-tab-items", "overlay-tab-units"]);
  expect(app.accessibility("label:变阵")).toBeNull();
  expect(app.accessibility("label:条件")).toBeNull();
  expect(app.texts("id:overlay-ready")).toEqual([]);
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
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-tabs") !== null);
  await app.waitUntil(() => Math.round(win.state()!.bounds.origin.x) < Math.round(before.bounds.origin.x));
  const after = win.state()!;
  expect(Math.round(after.bounds.size.width)).toBe(780);
  expect(Math.round(after.bounds.origin.x)).toBeLessThan(Math.round(before.bounds.origin.x));
  expect(Math.round(after.bounds.origin.y)).toBeLessThanOrEqual(Math.round(before.bounds.origin.y));
  expect(Math.round(after.bounds.origin.y)).toBeGreaterThanOrEqual(0);
});

test("悬浮窗：样式与位置从存储恢复，切换样式不动窗口位置", async () => {
  const app = await open("./OverlayHarness.tsx", {
    ...openOptions,
    network: richNetwork,
    height: 1000,
    storage: {
      "golden-cc.overlay-style": "panel",
      "golden-cc.overlay-origin": JSON.stringify({ x: 160, y: 120 }),
    },
  });
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-board") !== null);
  await app.waitFor("琴女17");
  expect(findNode(app.layoutTree(), "overlay-strip")).toBeNull();

  await app.press("label:悬浮窗开关");
  const win = app.window("overlay");
  await app.waitUntil(() => {
    const state = win.state();
    return state !== null && Math.round(state.bounds.origin.x) === 160 && Math.round(state.bounds.origin.y) === 120;
  });
  const opened = win.state()!;
  expect(Math.round(opened.bounds.origin.x)).toBe(160);
  expect(Math.round(opened.bounds.origin.y)).toBe(120);

  await app.press("label:紧凑条");
  await app.waitUntil(() => findNode(app.layoutTree(), "overlay-strip") !== null);
  const after = win.state()!;
  expect(Math.round(after.bounds.origin.x)).toBe(160);
  expect(Math.round(after.bounds.origin.y)).toBe(120);
});
