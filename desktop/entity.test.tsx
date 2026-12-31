import { expect, open, test } from "nsh/test";
import { changesOpenOptions } from "./changes-fixtures";
import { openOptions } from "./test-fixtures";
import { resolveEntity } from "./src/data/entity";
import type { OfficialSeason } from "./src/data/types";

const season: OfficialSeason = {
  mode: "19",
  season: "S20",
  channel: "11",
  officialVersion: "19.19.4",
  seasonName: "测试赛季",
  heroes: {
    "17553": {
      id: "17553",
      name: "娑娜",
      picture: "p.png",
      price: 5,
      skillName: "狂舞之音",
      skillDesc: "治疗附近队友。",
      class: "364",
    },
  },
  equips: {
    "2022": {
      id: "2022",
      name: "蓝霸符",
      picture: "e.png",
      type: "成型装备",
      basicDesc: "+50 法力值",
      desc: "携带者施放技能后回复 20 法力值。",
      synthesis1: "1004",
      synthesis2: "1004",
    },
    "1004": { id: "1004", name: "女神之泪", picture: "t.png", type: "基础装备" },
  },
  traits: {
    "85760102": {
      id: "85760102",
      checkId: "364",
      name: "爵士乐",
      level: 2,
      num: "3",
      numList: "2|3|4",
      prefix: "每拥有 1 个激活羁绊，队伍获得额外生命与伤害加成。",
      realDesc: "(3)获得 1.5% 生命与伤害加成。",
    },
  },
  hexes: {
    "3008": { id: "3008", name: "升级咯！", icon: "h.png", level: "3", desc: "获得经验。" },
  },
};

test("实体解析：四类实体、双 id 口径、名称兜底与空赛季回退", async () => {
  const hero = resolveEntity(season, { kind: "hero", id: "7553" });
  expect(hero?.name).toBe("娑娜");
  expect(hero?.price).toBe(5);
  expect(hero?.category).toBe("5 费 · 爵士乐");
  expect(hero?.description).toBe("狂舞之音：治疗附近队友。");

  const heroDirect = resolveEntity(season, { kind: "hero", id: "17553" });
  expect(heroDirect?.name).toBe("娑娜");

  const heroByName = resolveEntity(season, { kind: "hero", name: "娑娜" });
  expect(heroByName?.id).toBe("17553");

  const equip = resolveEntity(season, { kind: "equip", id: "2022" });
  expect(equip?.category).toBe("成型装备");
  expect(equip?.description).toBe("+50 法力值。携带者施放技能后回复 20 法力值。");
  expect(equip?.recipe.map((part) => part.name)).toEqual(["女神之泪", "女神之泪"]);

  const hex = resolveEntity(season, { kind: "hex", id: "3008" });
  expect(hex?.category).toBe("强化等级 3");
  expect(hex?.description).toBe("获得经验。");
  expect(hex?.level).toBe("3");

  const trait = resolveEntity(season, { kind: "trait", id: "85760102" });
  expect(trait?.name).toBe("爵士乐");
  expect(trait?.category).toBe("激活档位 2 / 3 / 4");
  expect(trait?.description).toBe("每拥有 1 个激活羁绊，队伍获得额外生命与伤害加成。");
  expect(trait?.tiers).toHaveLength(1);
  expect(trait?.tiers[0].threshold).toBe("3");
  expect(trait?.tiers[0].text).toBe("获得 1.5% 生命与伤害加成。");
  expect(trait?.traitHeroes.map((hero) => hero.name)).toEqual(["娑娜"]);

  expect(resolveEntity(null, { kind: "hero", id: "7553" })).toBeNull();
  expect(resolveEntity(season, { kind: "hero", id: "9999" })?.category).toBe("英雄");
  expect(resolveEntity(season, { kind: "equip", id: "9999", name: "不存在的装备" })?.description).toBe("");
});

test("阵容卡片：英雄与羁绊悬停简介，点击图标只开弹窗不跳转", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.hover("label:预览娑娜 >> nth=0");
  await app.waitFor("点击查看完整资料", { timeout: 15000 });
  await app.waitFor("5 费");
  await app.wait(200);
  await app.press("label:预览娑娜 >> nth=0");
  await app.waitFor("关闭", { timeout: 15000 });
  await app.waitFor("3 套阵容");
  await app.waitFor("站位棋盘", { state: "gone" });
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });

  await app.hover("label:预览爵士乐 >> nth=0");
  await app.waitFor("每拥有 1 个激活羁绊，队伍获得额外生命与伤害加成。", { timeout: 15000 });
  await app.waitFor("激活档位 2 / 3 / 4");
});

test("阵容详情：棋盘、海克斯、装备、羁绊四类实体的悬停与弹窗，ESC 与关闭按钮", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[查看琴女17]");
  await app.waitFor("站位棋盘");

  await app.hover("label:预览娑娜 >> nth=0");
  await app.waitFor("主C · 点击查看完整资料", { timeout: 15000 });
  await app.wait(200);
  await app.press("label:预览娑娜 >> nth=0");
  await app.waitFor("关闭", { timeout: 15000 });
  await app.waitFor("站位棋盘");
  await app.keyboard.press("escape");
  await app.waitFor("关闭", { state: "gone" });

  await app.hover("label:预览升级咯！");
  await app.waitFor("点击查看完整资料", { timeout: 15000 });
  await app.wait(200);
  await app.press("label:预览升级咯！");
  await app.waitFor("强化等级 3", { timeout: 15000 });
  await app.waitFor("即刻获得 8 经验值，购买经验时额外获得 2 经验值。");
  await app.keyboard.press("escape");
  await app.waitFor("关闭", { state: "gone" });

  await app.hover("label:预览蓝霸符");
  await app.waitFor("点击查看完整资料", { timeout: 15000 });
  await app.wait(200);
  await app.press("label:预览蓝霸符");
  await app.waitFor("合成路径", { timeout: 15000 });
  await app.waitFor("女神之泪");
  await app.waitFor("成型装备");
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });

  await app.hover("label:预览爵士乐");
  await app.waitFor("点击查看完整资料", { timeout: 15000 });
  await app.wait(200);
  await app.press("label:预览爵士乐");
  await app.waitFor("激活档位 2 / 3 / 4", { timeout: 15000 });
  await app.waitFor("获得 1.5% 生命与伤害加成。");
  await app.waitFor("所属英雄");
  await app.waitFor("伊莉丝");
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });
});

test("表格行：点击英雄图标弹窗且不跳转阵容详情", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("label:表格");
  await app.waitFor("均排");
  await app.press("label:预览蕾欧娜 >> nth=0");
  await app.waitFor("关闭", { timeout: 15000 });
  await app.waitFor("2 费");
  await app.waitFor("3 套阵容");
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });
});

test("总览：榜单图标悬停简介与点击弹窗", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[总览]");
  await app.waitFor("资料榜单");
  await app.waitFor("蓝霸符", { timeout: 15000 });
  await app.hover("label:预览蓝霸符 >> nth=0");
  await app.waitFor("点击查看完整资料", { timeout: 15000 });
  await app.press("label:预览蓝霸符 >> nth=0");
  await app.waitFor("合成路径", { timeout: 15000 });
  await app.waitFor("成型装备");
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });
});

test("推荐阵容：卡片英雄悬停简介与点击弹窗", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[推荐阵容]");
  await app.waitFor("爵士拼多多-金克丝");
  await app.hover("label:预览伊莉丝");
  await app.waitFor("主C · 点击查看完整资料", { timeout: 15000 });
  await app.waitFor("1 费 · 爵士乐");
  await app.wait(200);
  await app.press("label:预览伊莉丝");
  await app.waitFor("关闭", { timeout: 15000 });
  await app.waitFor("1 费 · 爵士乐");
  await app.waitFor("2 套阵容");
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });
});

test("版本变动：卡片图标悬停显示简介卡，点击仍开变动详情", async () => {
  const app = await open("./App.tsx", changesOpenOptions);
  await app.waitFor("阵容排行");
  await app.press("role:button[版本变动]");
  await app.waitFor("安妮");
  await app.press("label:查看安妮的变动");
  await app.waitFor("关闭", { timeout: 15000 });
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });
  await app.wait(300);
  await app.hover("label:预览安妮 >> nth=0");
  await app.waitFor("点击查看变动详情", { timeout: 15000 });
  await app.waitFor("获得持续4秒的300(【法术加成】)护盾。", { timeout: 15000 });
  await app.waitFor("2 费");
});

test("我的数据：常用英雄悬停简介与点击弹窗", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("label:登录");
  await app.waitFor("微信扫码登录");
  await app.press("role:button[微信扫码登录]");
  await app.waitFor("测试玩家", { timeout: 15000 });
  await app.waitFor("常用英雄");
  await app.hover("label:预览娑娜 >> nth=0");
  await app.waitFor("点击查看完整资料", { timeout: 15000 });
  await app.press("label:预览娑娜 >> nth=0");
  await app.waitFor("关闭", { timeout: 15000 });
  await app.waitFor("5 费");
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });
});
