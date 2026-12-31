import { expect, open, test } from "nsh/test";
import { changesNetwork, changesOpenOptions } from "./changes-fixtures";
import {
  artMapOf,
  classifyDirection,
  diffVersionData,
  localMechanicArt,
  lookupArtByName,
  mechanicArt,
  mechanicKey,
  parseAnnouncement,
  type ChangeArt,
} from "./src/data/changes";
import type { ChangeCategory } from "./src/data/types";

const MECHANIC_NAMES = ["皮尔特沃夫秩序钥匙", "斯莫德", "解锁天梯", "纹章之书 II", "贪欲恶魔 I", "贪欲恶魔 II"];

test("版本变动：机制条目的官方美术匹配规则", async () => {
  expect(mechanicKey("纹章之书 II")).toBe("纹章之书");
  expect(mechanicKey("贪欲恶魔I")).toBe("贪欲恶魔");
  expect(mechanicKey("皮尔特沃夫秩序密钥")).toBe("皮尔特沃夫秩序钥匙");
  expect(mechanicKey("打捞桶+")).toBe("打捞桶");

  for (const name of MECHANIC_NAMES) expect(localMechanicArt(name)).toBeTruthy();
  expect(localMechanicArt("贪欲恶魔 I")).not.toBe(localMechanicArt("贪欲恶魔 II"));
  expect(localMechanicArt("未收录的机制条目")).toBeUndefined();

  const equipPic = "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/3505.png";
  const equipMap = artMapOf({ 3505: { id: "3505", name: "纹章之书", picture: equipPic } });
  expect(lookupArtByName(equipMap, "纹章之书 II")?.picture).toBe(equipPic);
  expect(lookupArtByName(equipMap, "贪欲恶魔 I")).toBeUndefined();

  const tierPic = "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/hex/tier2.png";
  const tierMap = artMapOf({
    1: { id: "1", name: "装备百宝袋I", picture: "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/hex/tier1.png" },
    2: { id: "2", name: "装备百宝袋II", picture: tierPic },
  });
  expect(lookupArtByName(tierMap, "装备百宝袋 II")?.picture).toBe(tierPic);
  expect(lookupArtByName(tierMap, "装备百宝袋")?.picture).toBeTruthy();

  const maps = new Map<ChangeCategory, Map<string, ChangeArt>>([["equip", equipMap]]);
  expect(mechanicArt("纹章之书 II", maps).picture).not.toBe(equipPic);
  expect(mechanicArt("纹章之书 III", maps).picture).toBe(equipPic);
  expect(mechanicArt("未收录的机制条目", maps).picture).toBeUndefined();
});

test("版本变动：公告解析、方向判定与版本数据差异", async () => {
  const parsed = parseAnnouncement(
    "【棱彩音乐盛典·平衡性调整】\n——英雄调整\n安妮\n护盾值：325 ⇒ 300\n" +
      "——强化符文调整\n测试符文\n生命值：100 ⇒ 120，护甲：50 ⇒ 60\n" +
      "【大橘大利·调整】\n——卡牌新增\n一步到位\n3-5阶段你所有的资源会被转化。\n",
  );
  const annie = parsed.items.find((item) => item.name === "安妮");
  expect(annie?.category).toBe("hero");
  expect(annie?.direction).toBe("nerf");
  expect(annie?.confidence).toBe("confirmed");
  const multi = parsed.items.find((item) => item.name === "测试符文");
  expect(multi?.confidence).toBe("pending");
  const added = parsed.items.find((item) => item.name === "一步到位");
  expect(added?.change).toBe("added");
  expect(added?.category).toBe("mechanic");

  expect(classifyDirection("护盾值", "325", "300")).toBe("nerf");
  expect(classifyDirection("伤害", "100", "120")).toBe("buff");
  expect(classifyDirection("阶段", "4-3", "4-1")).toBe("unknown");
  expect(classifyDirection("初始/最大法力值", "30/70", "30/65")).toBe("buff");

  const items = diffVersionData(
    "chess",
    { "1": { id: "1", name: "甲", skillDesc: "造成100伤害" } },
    { "1": { id: "1", name: "甲", skillDesc: "造成120伤害" }, "2": { id: "2", name: "乙", skillDesc: "新英雄" } },
  );
  const adjusted = items.find((item) => item.name === "甲");
  const addedHero = items.find((item) => item.name === "乙");
  expect(adjusted?.change).toBe("adjusted");
  expect(adjusted?.numeric).toBe(true);
  expect(adjusted?.changes.some((change) => change.old === "100" && change.new === "120")).toBe(true);
  expect(addedHero?.change).toBe("added");
});

test("版本变动页：当前版 vs 上一版、筛选与待确认", async () => {
  const app = await open("./App.tsx", changesOpenOptions);
  await app.waitFor("阵容排行");
  await app.press("role:button[版本变动]");
  await app.waitFor("两个版本的差异");
  await app.waitUntil(() => app.texts().some((text) => text.startsWith("19.19.3 → 19.19.4")));
  await app.waitFor("安妮");
  await app.waitFor("测试符文");
  await app.waitFor("待确认");
  await app.waitFor("一步到位");
  await app.waitFor("调整");
  await app.waitUntil(() => !app.texts().some((text) => text.includes("方向待确认")));
  await app.waitUntil(() => !app.texts().some((text) => text.includes("来源：")));

  // 卡片上只给一行摘要；点击后打开详情卡片，关闭后详情消失。
  await app.press("label:查看安妮的变动");
  await app.waitFor("关闭");
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });

  await app.press("label:筛选增强或削弱");
  await app.waitFor("仅削弱");
  await app.press("仅削弱");
  await app.wait(200);
  await app.waitFor("安妮");
  await app.waitFor("一步到位", { state: "gone" });

  await app.press("label:筛选增强或削弱");
  await app.waitFor("全部变化");
  await app.press("全部变化");
  await app.wait(200);

  await app.press("label:筛选类别");
  await app.waitFor("英雄类别");
  await app.press("英雄类别");
  await app.wait(200);
  await app.waitFor("安妮");
  await app.waitFor("护卫", { state: "gone" });

  await app.type("label:搜索版本变动", "萨勒芬妮");
  await app.waitFor("萨勒芬妮");
  await app.waitFor("安妮", { state: "gone" });
});

test("版本变动页：机制条目卡片与详情弹窗都用官方美术", async () => {
  const app = await open("./App.tsx", changesOpenOptions);
  await app.waitFor("阵容排行");
  await app.press("role:button[版本变动]");
  await app.waitFor("机制");
  for (const name of MECHANIC_NAMES) await app.waitFor(name);
  await app.press("label:查看贪欲恶魔 II的变动");
  await app.waitFor("生效时机：3-3 ⇒ 3-1");
  await app.waitFor("机制 · 19.19.3 → 19.19.4");
  await app.press("关闭");
  await app.waitFor("关闭", { state: "gone" });
});

test("版本变动页：未找到更新公告时显示解析提示", async () => {
  const app = await open("./App.tsx", {
    ...changesOpenOptions,
    network: {
      ...changesNetwork,
      "GET https://apps.game.qq.com/cmc/cross*": { body: { status: 0, data: { total: 0, items: [] } } },
    },
  });
  await app.waitFor("阵容排行");
  await app.press("role:button[版本变动]");
  await app.waitFor("解析提示");
  await app.waitFor("未找到当前版本对应的官方更新公告，仅比较官方版本数据");
  await app.waitFor("无畏护符");
});
