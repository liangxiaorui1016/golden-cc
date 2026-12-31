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

const heroPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/s19_head_${name}.png`;
const equipPic = (name: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/${name}.png`;
const traitPic = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_frontman.png";

const richHeroes = {
  17553: { id: "17553", name: "娑娜", picture: heroPic("sona"), price: "5" },
  15563: { id: "15563", name: "盖伦", picture: heroPic("garen"), price: "4" },
  12563: { id: "12563", name: "蕾欧娜", picture: heroPic("leona"), price: "2" },
  11550: { id: "11550", name: "伊莉丝", picture: heroPic("elise"), price: "1" },
  13557: { id: "13557", name: "金克丝", picture: heroPic("jinx"), price: "3" },
  12550: { id: "12550", name: "纳尔", picture: heroPic("gnar"), price: "2" },
  13558: { id: "13558", name: "亚索", picture: heroPic("yasuo"), price: "3" },
  13559: { id: "13559", name: "卡莎", picture: heroPic("kaisa"), price: "4" },
  13560: { id: "13560", name: "阿狸", picture: heroPic("ahri"), price: "2" },
};

const richTraits = {
  85760102: { id: 85760102, name: "爵士乐", picture: traitPic },
  84770103: { id: 84770103, name: "护卫", picture: traitPic },
  85630101: { id: 85630101, name: "K/DA", picture: traitPic },
  85630104: { id: 85630104, name: "法师", picture: traitPic },
  85630105: { id: 85630105, name: "狙神", picture: traitPic },
  85630106: { id: 85630106, name: "秘术师", picture: traitPic },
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

test("悬浮窗页面：预览显示强势阵容棋盘与英雄图标", async () => {
  const app = await open("./OverlayHarness.tsx", openOptions);
  await app.waitFor("悬浮窗");
  await app.waitFor("强势阵容");
  await app.waitFor("琴女17");
  await app.waitFor("label:娑娜");
  await app.waitFor("label:爵士乐");
  await app.waitUntil(() => countType(app.layoutTree(), "image") > 3);
  expect(imagesUnder(app.layoutTree(), "overlay-heroes")).toBeGreaterThanOrEqual(3);
  expect(imagesUnder(app.layoutTree(), "overlay-traits")).toBeGreaterThanOrEqual(1);

  const dots = findNode(app.layoutTree(), "overlay-dots");
  expect(dots).not.toBeNull();
  expect(dots!.children.length).toBe(3);

  const buttons = namesByRole(app.accessibility(), "button");
  expect(buttons.filter((name) => name.includes("上一套"))).toEqual(["上一套阵容"]);
  expect(buttons.filter((name) => name.includes("下一套"))).toEqual(["下一套阵容"]);
  expect(buttons.some((name) => name.includes("关闭悬浮窗"))).toBe(false);

  await app.press("label:悬浮窗开关");
  await app.waitFor("琴女17");
  expect(app.texts().join(" ")).toContain("悬浮窗");
});

test("悬浮窗：下一套与上一套轮换阵容并换站位", async () => {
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

test("悬浮窗：满编九人时英雄行与羁绊行填满窗高", async () => {
  const app = await open("./OverlayHarness.tsx", { ...openOptions, network: richNetwork });
  await app.waitFor("琴女17");
  await app.waitFor("label:阿狸");
  await app.waitFor("label:秘术师");
  await app.waitUntil(() => imagesUnder(app.layoutTree(), "overlay-heroes") >= 12);

  const tree = app.layoutTree();
  const preview = findNode(tree, "overlay-preview");
  const traits = findNode(tree, "overlay-traits");
  expect(preview).not.toBeNull();
  expect(traits).not.toBeNull();
  const gap = preview!.frame.y + preview!.frame.height - (traits!.frame.y + traits!.frame.height);
  expect(gap).toBeLessThan(40);
  await app.screenshot("tmp/overlay-page.png");
});
