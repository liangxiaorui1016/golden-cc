import { expect, open, test, type AccessibilityNode } from "nsh/test";
import { GTIMG_JS, network, openOptions } from "./test-fixtures";

const equipPic = (file: string) => `https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/${file}.png`;

const BASIC_NAMES = [
  "暴风之剑",
  "反曲之弓",
  "无用大棒",
  "女神之泪",
  "锁子甲",
  "负极斗篷",
  "巨人腰带",
  "金铲铲",
  "拳套",
  "金锅锅",
];

const item = (id: string, name: string, file: string, type: string) => ({
  id,
  name,
  picture: equipPic(file),
  type,
  basicDesc: "",
  desc: "",
});

const basic = (id: string, name: string, file: string) => item(id, name, file, "基础装备");

const forged = (id: string, name: string, file: string, first: string, second: string) => ({
  ...item(id, name, file, "成型装备"),
  synthesis1: first,
  synthesis2: second,
});

const equipPayload = {
  version: "19.19.4",
  season: "S20",
  data: {
    1001: basic("1001", "暴风之剑", "1001"),
    1002: basic("1002", "反曲之弓", "1002"),
    1003: basic("1003", "无用大棒", "1003"),
    1004: basic("1004", "女神之泪", "1004"),
    1005: basic("1005", "锁子甲", "1005"),
    1006: basic("1006", "负极斗篷", "1006"),
    1007: basic("1007", "巨人腰带", "1007"),
    1008: basic("1008", "金铲铲", "1008"),
    1009: basic("1009", "拳套", "1009"),
    1010: basic("1010", "金锅锅", "frying_pan"),
    2045: forged("2045", "锐利之刃", "2045", "1001", "1001"),
    2046: forged("2046", "巨人捕手", "2046", "1001", "1002"),
    2009: forged("2009", "红霸符", "2009", "1002", "1002"),
    2036: forged("2036", "金铲铲冠冕", "2036", "1008", "1008"),
    2050: item("2050", "中娅悖论", "3610", "神器装备"),
    3001: item("3001", "英雄复制器", "3701", "-1"),
  },
};

const REAL_PAIRS: [string, string, string, string, string][] = [
  ["2045", "锐利之刃", "2045", "1001", "1001"],
  ["2046", "巨人捕手", "2046", "1001", "1002"],
  ["2003", "海克斯科技枪刃", "2003", "1001", "1003"],
  ["2004", "朔极之矛", "2004", "1001", "1004"],
  ["2005", "夜之锋刃", "2005", "1001", "1005"],
  ["2006", "汲取剑", "2006", "1001", "1006"],
  ["2007", "斯特拉克的挑战护手", "steraksgage", "1001", "1007"],
  ["41909", "五杀乐队纹章", "41909", "1008", "1001"],
  ["2001", "无尽之刃", "2001", "1001", "1009"],
  ["41917", "音乐制作人纹章", "41917", "1010", "1001"],
  ["2009", "红霸符", "2009", "1002", "1002"],
  ["2010", "鬼索的狂暴之刃", "2010", "1002", "1003"],
  ["2011", "虚空之杖", "voidstaff", "1002", "1004"],
  ["2012", "泰坦的坚决", "2052", "1002", "1005"],
  ["2013", "海妖之怒", "krakensfury", "1002", "1006"],
  ["2014", "纳什之牙", "nashorstooth", "1002", "1007"],
  ["41902", "古典乐纹章", "41902", "1008", "1002"],
  ["2037", "最后的轻语", "2053", "1002", "1009"],
  ["41922", "迅击鼓手纹章", "41922", "1010", "1002"],
  ["2016", "班克斯的魔法帽", "2016", "1003", "1003"],
  ["2017", "大天使之杖", "2017", "1003", "1004"],
  ["2018", "冕卫", "crownguard", "1003", "1005"],
  ["2019", "离子火花", "2019", "1003", "1006"],
  ["2020", "莫雷洛秘典", "2020", "1003", "1007"],
  ["41908", "K/DA纹章", "41908", "1008", "1003"],
  ["2038", "珠光护手", "2038", "1003", "1009"],
  ["41912", "法师纹章", "41912", "1010", "1003"],
  ["2022", "蓝霸符", "2222", "1004", "1004"],
  ["2023", "圣盾使的誓约", "2023", "1004", "1005"],
  ["2024", "适应性头盔", "adaptivehelm", "1004", "1006"],
  ["2025", "振奋盔甲", "spiritvisage", "1004", "1007"],
  ["41901", "海之歌纹章", "41901", "1008", "1004"],
  ["2039", "正义之手", "2039", "1004", "1009"],
  ["41923", "天才纹章", "41923", "1010", "1004"],
  ["2027", "棘刺背心", "2054", "1005", "1005"],
  ["2028", "石像鬼石板甲", "2248", "1005", "1006"],
  ["2029", "日炎斗篷", "2329", "1005", "1007"],
  ["41903", "心之钢纹章", "41903", "1008", "1005"],
  ["2040", "坚定之心", "nightharvester", "1005", "1009"],
  ["41913", "护卫纹章", "41913", "1010", "1005"],
  ["2031", "巨龙之爪", "2031", "1006", "1006"],
  ["2032", "薄暮法袍", "evenshroud", "1006", "1007"],
  ["41906", "离子火花纹章", "41906", "1008", "1006"],
  ["2041", "水银", "2041", "1006", "1009"],
  ["41921", "舞者纹章", "41921", "1010", "1006"],
  ["2034", "狂徒铠甲", "2034", "1007", "1007"],
  ["41905", "大触打击乐纹章", "41905", "1008", "1007"],
  ["2042", "强袭者的链枷", "strikersflail", "1007", "1009"],
  ["41916", "主唱纹章", "41916", "1010", "1007"],
  ["2036", "金铲铲冠冕", "2036", "1008", "1008"],
  ["41910", "摇滚恶魔纹章", "41910", "1008", "1009"],
  ["2048", "金锅铲冠冕", "tactician_s_cape", "1010", "1008"],
  ["2044", "秘法手套", "2044", "1009", "1009"],
  ["41920", "非主流纹章", "41920", "1010", "1009"],
  ["2047", "金锅锅冠冕", "tactician_s_shield", "1010", "1010"],
];

const realEquipData: Record<string, unknown> = {
  1001: basic("1001", "暴风之剑", "1001"),
  1002: basic("1002", "反曲之弓", "1002"),
  1003: basic("1003", "无用大棒", "1003"),
  1004: basic("1004", "女神之泪", "1004"),
  1005: basic("1005", "锁子甲", "1005"),
  1006: basic("1006", "负极斗篷", "1006"),
  1007: basic("1007", "巨人腰带", "1007"),
  1008: basic("1008", "金铲铲", "1008"),
  1009: basic("1009", "拳套", "1009"),
  1010: basic("1010", "金锅锅", "frying_pan"),
};

for (const [id, name, file, first, second] of REAL_PAIRS) {
  realEquipData[id] = forged(id, name, file, first, second);
}

const realNetwork = {
  ...network,
  [`GET ${GTIMG_JS}/19/19.19.4-S20/equip.js`]: {
    body: { version: "19.19.4", season: "S20", data: realEquipData },
  },
};

const realOptions = { ...openOptions, network: realNetwork };

const equipNetwork = {
  ...network,
  [`GET ${GTIMG_JS}/19/19.19.4-S20/equip.js`]: { body: equipPayload },
};

const options = { ...openOptions, network: equipNetwork, height: 800 };
const defaultWindow = { ...realOptions, width: 1280, height: 820 };
const minWindow = { ...realOptions, width: 1024, height: 680 };
const maxWindow = { ...realOptions, width: 1920, height: 1080 };

function collectLabels(node: AccessibilityNode | null): string[] {
  if (!node) return [];
  const own = node.label ? [node.label] : [];
  return [...own, ...node.children.flatMap((child) => collectLabels(child))];
}

function labelCount(app: Awaited<ReturnType<typeof open>>, region: string, name: string): number {
  return collectLabels(app.accessibility(`id:${region}`)).filter((label) => label === name).length;
}

function expectBasics(app: Awaited<ReturnType<typeof open>>) {
  for (const name of BASIC_NAMES) {
    expect(labelCount(app, "equip-matrix", name)).toBe(2);
    expect(labelCount(app, "equip-cards", name)).toBe(1);
  }
}

async function openQuick(extra?: Parameters<typeof open>[1]) {
  const app = await open("./EquipQuickHarness.tsx", extra ?? options);
  await app.waitFor("装备速查");
  await app.waitFor("label:暴风之剑");
  return app;
}

const barTexts = (app: Awaited<ReturnType<typeof open>>) => app.texts("id:equip-result").join("|");

test("装备速查：10×10 合成矩阵缩小，右栏卡片与矩阵并排同屏", async () => {
  const app = await openQuick();
  expectBasics(app);
  const labels = collectLabels(app.accessibility());
  const forgedLabels = labels.filter((label) => label.includes("合成"));
  expect(forgedLabels.sort()).toEqual(
    [
      "暴风之剑加暴风之剑合成锐利之刃",
      "暴风之剑加反曲之弓合成巨人捕手",
      "反曲之弓加暴风之剑合成巨人捕手",
      "反曲之弓加反曲之弓合成红霸符",
      "金铲铲加金铲铲合成金铲铲冠冕",
    ].sort(),
  );
  expect(app.count("id:equip-card")).toBe(16);
  expect(app.texts()).toContain("中娅悖论");
  expect(app.texts()).toContain("英雄复制器");
  const matrix = app.layout("id:equip-matrix");
  const cards = app.layout("id:equip-cards");
  const bar = app.layout("id:equip-result");
  const columns = app.layout("id:equip-columns");
  expect(matrix).not.toBeNull();
  expect(cards).not.toBeNull();
  expect(bar).not.toBeNull();
  expect(columns).not.toBeNull();
  expect((matrix?.width ?? 0) as number).toBeLessThan(640);
  expect((matrix?.width ?? 0) as number).toBeGreaterThan(480);
  expect((cards?.x ?? 0) - ((matrix?.x ?? 0) + (matrix?.width ?? 0))).toBeGreaterThanOrEqual(8);
  expect((bar?.y ?? 0) - ((matrix?.y ?? 0) + (matrix?.height ?? 0))).toBeLessThanOrEqual(24);
  expect((columns?.y ?? 0) + (columns?.height ?? 0) - ((bar?.y ?? 0) + (bar?.height ?? 0))).toBeLessThanOrEqual(12);
});

test("装备速查：默认窗口与最小窗口两栏放得下且整页不滚动", async () => {
  for (const view of [defaultWindow, minWindow]) {
    const app = await open("./EquipQuickHarness.tsx", view);
    await app.waitFor("label:暴风之剑");
    const matrix = app.layout("id:equip-matrix");
    const bar = app.layout("id:equip-result");
    const cards = app.layout("id:equip-cards");
    const list = app.layout("id:equip-list");
    const columns = app.layout("id:equip-columns");
    expect(matrix && bar && cards && list && columns).toBeTruthy();
    if (!matrix || !bar || !cards || !list || !columns) return;
    expect(matrix.width).toBeLessThan(640);
    expect(matrix.width).toBeGreaterThan(320);
    expect(cards.x - (matrix.x + matrix.width)).toBeGreaterThanOrEqual(8);
    expect(Math.round(list.x + list.width)).toBeLessThanOrEqual(view.width - 24);
    expect(list.width).toBeGreaterThan(300);
    expect(Math.round(columns.y + columns.height)).toBeLessThanOrEqual(view.height - 24);
    expect(Math.round(list.y + list.height)).toBeLessThanOrEqual(view.height - 24);
    expect(Math.round(bar.y + bar.height)).toBeLessThanOrEqual(view.height - 24);
    expect(Math.round(columns.y + columns.height - (bar.y + bar.height))).toBeLessThanOrEqual(12);
    expect(list.clipped).toBe(false);
    expect(bar.clipped).toBe(false);
    app.dispose();
  }
});

test("装备速查：点选基础装备出等式，同件合成也能出结果，成品可进详情", async () => {
  const app = await openQuick();
  expect(barTexts(app)).not.toContain("巨人捕手");

  await app.press("label:暴风之剑加反曲之弓合成巨人捕手");
  await app.waitFor("label:查看巨人捕手");
  expect(barTexts(app)).toContain("巨人捕手");
  expect(barTexts(app)).not.toContain("红霸符");

  await app.press("label:反曲之弓加反曲之弓合成红霸符");
  await app.waitFor("label:查看红霸符");
  expect(barTexts(app)).toContain("红霸符");
  expect(barTexts(app)).not.toContain("巨人捕手");

  await app.press("label:查看红霸符");
  await app.waitFor("合成路径");
  expect(app.texts()).toContain("成型装备");
  await app.press("role:button[关闭]");
  await app.waitFor("合成路径", { state: "gone" });
});

test("装备速查：成品格 hover 显示成品名", async () => {
  const app = await openQuick();
  const before = app.texts().filter((text) => text === "金铲铲冠冕").length;
  await app.hover("label:金铲铲加金铲铲合成金铲铲冠冕");
  await app.waitUntil(() => app.texts().filter((text) => text === "金铲铲冠冕").length > before);
  expect(app.texts().filter((text) => text === "金铲铲冠冕").length).toBeGreaterThan(before);
});

test("装备速查：分类 Tabs 切换与搜索过滤卡片", async () => {
  const app = await openQuick();
  expect(app.count("id:equip-card")).toBe(16);

  await app.press("label:神器装备");
  await app.waitUntil(() => app.count("id:equip-card") === 1);
  expect(app.texts()).toContain("中娅悖论");
  expect(app.texts()).not.toContain("巨人捕手");

  await app.press("label:其他");
  await app.waitUntil(() => app.count("id:equip-card") === 1);
  expect(app.texts()).toContain("英雄复制器");

  await app.press("label:成型装备");
  await app.waitUntil(() => app.count("id:equip-card") === 4);
  expect(app.texts()).toContain("红霸符");

  await app.press("label:全部");
  await app.waitUntil(() => app.count("id:equip-card") === 16);

  await app.type("label:搜索装备", "霸符");
  await app.waitUntil(() => app.count("id:equip-card") === 1);
  expect(app.texts()).toContain("红霸符");
  expect(app.texts()).not.toContain("巨人捕手");

  await app.press("id:equip-card");
  await app.waitFor("合成路径");
  await app.press("role:button[关闭]");
  await app.waitFor("合成路径", { state: "gone" });

  await app.clear("label:搜索装备");
  await app.type("label:搜索装备", "不存在的装备");
  await app.waitFor("没有匹配的装备");
  expect(app.count("id:equip-card")).toBe(0);
});

test("装备速查：真实赛季 55 组成品铺满 10×10 矩阵，卡片随分类变化", async () => {
  const app = await open("./EquipQuickHarness.tsx", { ...realOptions, height: 800 });
  await app.waitFor("label:暴风之剑");
  expectBasics(app);
  const forgedLabels = collectLabels(app.accessibility()).filter((label) => label.includes("合成"));
  expect(forgedLabels).toHaveLength(100);
  expect(forgedLabels).toContain("暴风之剑加反曲之弓合成巨人捕手");
  expect(forgedLabels).toContain("反曲之弓加反曲之弓合成红霸符");
  expect(forgedLabels).toContain("金铲铲加金铲铲合成金铲铲冠冕");
  expect(forgedLabels).toContain("金锅锅加金锅锅合成金锅锅冠冕");
  expect(app.count("id:equip-card")).toBe(65);

  await app.press("label:成型装备");
  await app.waitUntil(() => app.count("id:equip-card") === 55);
  await app.press("label:基础装备");
  await app.waitUntil(() => app.count("id:equip-card") === 10);
  await app.press("label:全部");
  await app.waitUntil(() => app.count("id:equip-card") === 65);

  await app.press("label:暴风之剑加反曲之弓合成巨人捕手");
  await app.waitFor("label:查看巨人捕手");
  await app.press("label:锁子甲加锁子甲合成棘刺背心");
  await app.waitFor("label:查看棘刺背心");
});

test("装备速查：浅色与深色截图", async () => {
  for (const shot of [
    { ...defaultWindow, colorScheme: "light" as const, file: "tmp/equip-quick-r3-light.png" },
    { ...defaultWindow, colorScheme: "dark" as const, file: "tmp/equip-quick-r3-dark.png" },
    { ...minWindow, colorScheme: "light" as const, file: "tmp/equip-quick-r3-min.png" },
    { ...maxWindow, colorScheme: "light" as const, file: "tmp/equip-quick-r3-max.png" },
  ]) {
    const app = await open("./EquipQuickHarness.tsx", shot);
    await app.waitFor("label:暴风之剑");
    await app.press("label:暴风之剑加反曲之弓合成巨人捕手");
    await app.waitFor("label:查看巨人捕手");
    await app.hover("装备速查");
    await app.wait(400);
    await app.screenshot(shot.file);
    app.dispose();
  }
});
