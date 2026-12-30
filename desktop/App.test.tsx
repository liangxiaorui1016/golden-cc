/** 行为测试（桩数据）：阵容排行/详情、官方阵容、四个资料库与错误重试。 */
import { expect, open, test } from "nsh/test";
import { compA, compS, DATAJ, network, openOptions } from "./test-fixtures";

test("阵容排行：加载、梯队筛选（含未定级）、搜索空态与清除、视图切换、刷新", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.waitFor("6护卫");
  await app.waitFor("未定级样本");
  await app.waitFor("dataj 19.2d · 共 3 套阵容 · 赛季 19 · 官方 19.19.4");
  await app.wait(300);

  await app.press("label:梯队筛选");
  await app.waitFor("A 级");
  await app.press("A 级");
  await app.waitFor("6护卫");
  await app.waitFor("琴女17", { state: "gone" });
  await app.press("label:梯队筛选");
  await app.waitFor("未定级");
  await app.press("未定级");
  await app.waitFor("未定级样本");

  await app.press("label:梯队筛选");
  await app.waitFor("全部梯队");
  await app.press("全部梯队");
  await app.waitFor("琴女17");

  await app.press("label:表格");
  await app.waitFor("均排");
  await app.waitFor("前四");
  await app.press("label:卡片");
  await app.waitFor("查看详情");

  await app.type("label:搜索阵容", "不存在");
  await app.waitFor("没有匹配的阵容");
  await app.press("role:button[清除筛选]");
  await app.waitFor("琴女17");

  await app.press("role:button[刷新]");
  await app.waitFor("琴女17");
});

test("阵容详情：站位、关键指标、名次分布、阵容码与补充数据，返回列表", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[查看琴女17]");

  await app.waitFor("站位棋盘");
  await app.waitFor("平均排名");
  await app.waitFor("名次分布");
  await app.waitFor("第 1 名");
  await app.waitFor("42.3% · 1,890");
  await app.waitFor("阵容码");
  await app.waitFor("【阵容码】#琴女17#TEST");
  await app.waitFor("英雄与装备");
  await app.waitFor("海克斯推荐");
  await app.waitFor("升级咯！");
  await app.waitFor("蓝霸符");
  await app.waitFor("近况趋势");
  await app.waitFor("英雄数据");

  await app.press("label:返回阵容排行");
  await app.waitFor("dataj 19.2d · 共 3 套阵容 · 赛季 19 · 官方 19.19.4");
  await app.waitFor("role:button[查看琴女17]");
});

test("官方阵容：列表 → 详情 → 切换阶段 → 复制阵容码 → 返回", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[官方阵容库]");
  await app.waitFor("爵士拼多多-金克丝");
  await app.waitFor("护卫过渡");
  await app.press("role:button[查看爵士拼多多-金克丝]");

  await app.waitFor("阶段站位");
  await app.waitFor("海克斯推荐");
  await app.waitFor("杖之工匠");
  await app.waitFor("运营攻略");
  await app.waitFor("前期过渡");
  await app.waitFor("当前 9 级 · 2 名英雄；装备图标挂在英雄头像下方。");
  await app.press("6 级");
  await app.waitFor("当前 6 级 · 1 名英雄；装备图标挂在英雄头像下方。");

  await app.press("label:复制官方阵容码");
  await app.waitFor("已复制阵容码");
  expect(app.clipboard()).toBe("3oIYfN");

  await app.press("label:返回官方阵容库");
  await app.waitFor("腾讯官方 · 共 2 套 · 赛季 棱彩音乐盛典 · 官方 19.19.4");
});

test("四个资料库：逐个打开、搜索并排序", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");

  await app.press("role:button[英雄]");
  await app.waitFor("资料库 · 棋子");
  await app.waitFor("娑娜");
  await app.type("label:搜索英雄", "娑娜");
  await app.waitFor("娑娜");
  await app.waitFor("蕾欧娜", { state: "gone" });
  await app.press("label:排序方式");
  await app.waitFor("样本（高→低）");
  await app.press("样本（高→低）");
  await app.waitFor("搜索英雄");

  await app.press("role:button[装备]");
  await app.waitFor("资料库 · 成装");
  await app.waitFor("蓝霸符");
  await app.type("label:搜索装备", "蓝霸符");
  await app.waitFor("蓝霸符");

  await app.press("role:button[海克斯]");
  await app.waitFor("资料库 · 强化符文");
  await app.waitFor("升级咯！");
  await app.type("label:搜索海克斯", "升级咯！");
  await app.waitFor("升级咯！");

  await app.press("role:button[羁绊]");
  await app.waitFor("资料库 · 羁绊");
  await app.waitFor("爵士乐");
  await app.type("label:搜索羁绊", "爵士乐");
  await app.waitFor("爵士乐");
});

test("加载失败显示错误，重试后恢复", async () => {
  let rankCalls = 0;
  const flakyNetwork = {
    ...network,
    [`GET ${DATAJ}/comp/rank?setId=19&gameVersion=19.2d`]: () => {
      rankCalls += 1;
      if (rankCalls === 1) return { status: 404, body: "not found" };
      return { body: { code: 200, data: [compS, compA] } };
    },
  };
  const app = await open("./App.tsx", { ...openOptions, network: flakyNetwork });
  await app.waitFor("阵容排行加载失败");
  await app.press("role:button[重试]");
  await app.waitFor("琴女17");
  expect(rankCalls).toBe(2);
});
