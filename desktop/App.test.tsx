/** 行为测试（桩数据）：阵容排行/详情、推荐阵容、四个资料库、公告、检索、收藏与错误重试。 */
import { expect, open, test, type StubRequest } from "nsh/test";
import { compA, compS, DATAJ, network, openOptions } from "./test-fixtures";
import { initTray } from "./src/tray";

test("阵容排行：加载、梯队筛选（含未定级）、搜索空态与清除、视图切换、刷新", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("阵容排行");
  await app.waitFor("琴女17");
  await app.waitFor("6护卫");
  await app.waitFor("未定级样本");
  await app.waitFor("3 套阵容");
  expect(/dataj|腾讯|数据源|官方/.test(app.texts().join(" "))).toBe(false);
  await app.wait(300);

  await app.press("label:梯队筛选");
  await app.waitFor("A 级阵容");
  await app.press("A 级阵容");
  await app.wait(250);
  await app.waitFor("6护卫");
  await app.waitFor("琴女17", { state: "gone" });
  await app.wait(250);
  await app.press("label:梯队筛选");
  await app.waitFor("未定级阵容");
  await app.press("未定级阵容");
  await app.wait(250);
  await app.waitFor("未定级样本");

  await app.wait(250);
  await app.press("label:梯队筛选");
  await app.waitFor("全部梯队");
  await app.press("全部梯队");
  await app.wait(250);
  await app.waitFor("琴女17");

  await app.press("label:表格");
  await app.waitFor("均排");
  await app.waitFor("前四");
  await app.press("text:琴女17");
  await app.waitFor("站位棋盘");
  await app.press("label:返回阵容排行");
  await app.waitFor("3 套阵容");
  await app.waitFor("均排");
  await app.press("label:卡片");
  await app.waitFor("琴女17");
  await app.waitFor("平均排名");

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
  await app.waitFor("42.3%");
  await app.waitFor("阵容码");
  await app.waitFor("【阵容码】#琴女17#TEST");
  await app.press("label:复制阵容码");
  await app.waitFor("已复制阵容码");
  expect(app.clipboard()).toBe("【阵容码】#琴女17#TEST");
  await app.waitFor("英雄与装备");
  await app.waitFor("海克斯推荐");
  await app.waitFor("升级咯！");
  await app.waitFor("蓝霸符");
  await app.waitFor("近况趋势");
  await app.waitFor("英雄数据");

  await app.press("label:返回阵容排行");
  await app.waitFor("3 套阵容");
  await app.waitFor("role:button[查看琴女17]");
});

test("阵容详情返回：阵容排行与我的收藏来源的文案与去向", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");

  await app.press("role:button[查看琴女17]");
  await app.waitFor("站位棋盘");
  await app.press("label:收藏阵容");
  await app.waitFor("已收藏");
  await app.press("label:返回阵容排行");
  await app.waitFor("3 套阵容");
  await app.waitFor("role:button[查看琴女17]");

  await app.press("role:button[我的收藏]");
  await app.waitFor("已收藏 1 套阵容");
  await app.press("label:查看收藏阵容琴女17");
  await app.waitFor("站位棋盘");
  await app.press("label:返回我的收藏");
  await app.waitFor("已收藏 1 套阵容");
  await app.waitFor("收藏的阵容");

  await app.press("label:取消收藏琴女17");
  await app.waitFor("还没有收藏阵容。打开阵容详情，点右上角「收藏」即可保存。");
});

test("阵容详情返回：总览与数据检索来源的文案与去向", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");

  await app.press("role:button[总览]");
  await app.waitFor("当前版本强势阵容");
  await app.press("role:button[查看琴女17]");
  await app.waitFor("站位棋盘");
  await app.press("label:返回总览");
  await app.waitFor("赛季概览");
  await app.waitFor("当前版本强势阵容");

  await app.press("label:打开数据检索");
  await app.waitFor("检索条件");
  await app.waitFor("从手牌开始反查");
  await app.waitFor("label:选择英雄", { timeout: 15000 });
  await app.wait(400);
  await app.press("label:选择英雄");
  await app.waitFor("娑娜", { timeout: 15000 });
  await app.wait(200);
  await app.press("娑娜");
  await app.keyboard.press("escape");
  await app.waitFor("已选 1 项 · 多条件为「同时满足」", { timeout: 10000 });
  await app.press("role:button[开始检索]");
  await app.waitFor("命中阵容");
  await app.press("role:button[查看琴女17]");
  await app.waitFor("站位棋盘");
  await app.press("label:返回数据检索");
  await app.waitFor("检索条件");
  await app.waitFor("从手牌开始反查");
});

test("推荐阵容：列表 → 详情 → 切换阶段 → 复制阵容码 → 返回", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[推荐阵容]");
  await app.waitFor("爵士拼多多-金克丝");
  await app.waitFor("护卫过渡");
  expect(app.texts().join(" ")).not.toContain("作者");
  expect(app.texts().join(" ")).not.toContain("测试作者");
  await app.press("role:button[查看爵士拼多多-金克丝]");

  await app.waitFor("阶段站位");
  await app.waitFor("海克斯推荐");
  await app.waitFor("杖之工匠");
  await app.waitFor("运营攻略");
  await app.waitFor("前期过渡");
  expect(app.texts().join(" ")).not.toContain("作者");
  // 只有带站位的等级才出现在切换条里。
  await app.waitFor("4 级", { state: "gone" });
  await app.waitFor("5 级", { state: "gone" });
  await app.waitFor("7 级", { state: "gone" });
  await app.waitFor("6 级");
  await app.waitFor("当前 9 级 · 2 名英雄");
  await app.press("6 级");
  await app.waitFor("当前 6 级 · 1 名英雄");

  // 海克斯推荐：悬浮有介绍，点击进入详情再返回。
  await app.hover("label:查看海克斯杖之工匠");
  await app.waitFor("获得一件随机法术装备。", { timeout: 15000 });
  await app.press("label:查看海克斯杖之工匠");
  await app.waitFor("强化等级 2");
  await app.waitFor("适用阶段");
  await app.waitFor("杖之工匠");
  await app.press("label:返回推荐阵容");
  await app.waitFor("阶段站位");
  await app.waitFor("当前 9 级 · 2 名英雄");

  // 没有统计数据的海克斯也能打开，回退到说明与空指标。
  await app.hover("label:查看海克斯耐心学习");
  await app.waitFor("每回合获得额外经验。", { timeout: 15000 });
  await app.press("label:查看海克斯耐心学习");
  await app.waitFor("暂无阶段数据");
  await app.waitFor("耐心学习");
  await app.press("label:返回推荐阵容");
  await app.waitFor("阶段站位");

  await app.press("label:复制阵容码");
  await app.waitFor("已复制阵容码");
  expect(app.clipboard()).toBe("3oIYfN");

  await app.press("label:返回推荐阵容");
  await app.waitFor("2 套阵容");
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
  await app.wait(200);
  await app.press("label:排序方式");
  await app.waitFor("场次（高→低）");
  await app.press("场次（高→低）");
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

test("总览：赛季概览、强势阵容、资料榜单与公告", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[总览]");
  await app.waitFor("赛季概览");
  await app.waitUntil(() => app.texts().some((text) => text.startsWith("更新于 ")));
  await app.waitFor("棱彩音乐盛典");
  await app.waitFor("当前版本强势阵容");
  await app.waitFor("资料榜单");
  await app.waitFor("数据检索");
  await app.waitFor("英雄");
  await app.waitFor("琴女17");
  await app.waitFor("最新公告");
  await app.waitFor("《金铲铲之战》19.2d版本 12月24日更新公告");
  expect(/dataj|腾讯|数据源|官方/.test(app.texts().join(" "))).toBe(false);
});

test("数据检索：选择英雄后按 AND 条件检索并查看结果", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[数据检索]");
  await app.waitFor("检索条件");
  await app.waitFor("从手牌开始反查");
  await app.waitFor("label:选择英雄", { timeout: 15000 });
  await app.wait(400);
  await app.press("label:选择英雄");
  await app.waitFor("娑娜", { timeout: 15000 });
  await app.wait(200);
  await app.press("娑娜");
  await app.keyboard.press("escape");
  await app.waitFor("已选 1 项 · 多条件为「同时满足」", { timeout: 10000 });
  await app.press("role:button[开始检索]");
  await app.waitFor("命中阵容");
  await app.waitFor("1 套");
  await app.waitFor("1,234");
  await app.waitFor("琴女17");
  await app.press("role:button[清空条件]");
  await app.waitFor("从手牌开始反查");
});

test("公告：列表 → 正文 → 返回", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[公告]");
  await app.waitFor("版本与活动");
  await app.waitFor("《金铲铲之战》19.2d版本 12月24日更新公告");
  expect(app.texts().join(" ")).not.toContain("作者");
  await app.press("label:查看公告《金铲铲之战》19.2d版本 12月24日更新公告");
  await app.waitFor("亲爱的弈士：");
  await app.waitFor("本次更新调整了部分羁绊与英雄强度。");
  expect(app.texts().join(" ")).not.toContain("作者");
  await app.press("label:返回公告");
  await app.waitFor("版本与活动");
});

test("资料库：装备/海克斯/羁绊悬浮简介、点开详情与返回", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");

  await app.press("role:button[装备]");
  await app.waitFor("资料库 · 成装");
  await app.waitFor("蓝霸符");
  await app.hover("label:预览蓝霸符");
  await app.waitFor("+50 法力值。携带者施放技能后回复 20 法力值。", { timeout: 15000 });
  await app.press("role:button[查看蓝霸符]");
  await app.waitFor("合成路径");
  await app.waitFor("女神之泪");
  await app.waitFor("推荐英雄");
  await app.waitFor("娑娜");
  await app.waitFor("平均排名");
  expect(app.texts().join(" ")).not.toContain("作者");
  await app.press("label:返回装备列表");
  await app.waitFor("资料库 · 成装");

  await app.press("role:button[海克斯]");
  await app.waitFor("资料库 · 强化符文");
  await app.waitFor("升级咯！");
  await app.hover("label:预览升级咯！");
  await app.waitFor("即刻获得 8 经验值，购买经验时额外获得 2 经验值。", { timeout: 15000 });
  await app.press("role:button[查看升级咯！]");
  await app.waitFor("适用阶段");
  await app.waitFor("强化等级 3");
  await app.waitFor("3-2");
  await app.press("label:返回海克斯列表");
  await app.waitFor("资料库 · 强化符文");

  await app.press("role:button[羁绊]");
  await app.waitFor("资料库 · 羁绊");
  await app.waitFor("爵士乐");
  await app.hover("label:预览爵士乐");
  await app.waitFor("每拥有 1 个激活羁绊，队伍获得额外生命与伤害加成。", { timeout: 15000 });
  await app.press("role:button[查看爵士乐]");
  await app.waitFor("激活档位");
  await app.waitFor("所属英雄");
  await app.waitFor("伊莉丝");
  await app.waitFor("获得 1.5% 生命与伤害加成。");
  await app.press("label:返回羁绊列表");
  await app.waitFor("资料库 · 羁绊");

  await app.waitFor("K/DA");
  await app.press("role:button[查看K/DA]");
  await app.waitFor("激活档位");
  await app.waitFor("施放技能所消耗的法力值降低8%。");
  await app.waitFor("8%【生命上限】护盾值，持续8秒。");
  await app.waitFor("在8秒内衰减的45%【攻击速度】。");
  await app.press("label:返回羁绊列表");
  await app.waitFor("资料库 · 羁绊");
});

test("收藏：详情页收藏 → 我的收藏 → 取消收藏", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[查看琴女17]");
  await app.waitFor("站位棋盘");
  await app.press("label:收藏阵容");
  await app.waitFor("已收藏");
  await app.press("role:button[我的收藏]");
  await app.waitFor("已收藏 1 套阵容");
  await app.waitFor("查看收藏阵容琴女17");
  await app.press("label:取消收藏琴女17");
  await app.waitFor("还没有收藏阵容。打开阵容详情，点右上角「收藏」即可保存。");
});

test("登录：左侧登录 → 微信扫码 → 个人数据图表 → 退出登录", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("label:登录");
  await app.waitFor("微信扫码登录");
  await app.press("role:button[微信扫码登录]");
  await app.waitFor("测试玩家", { timeout: 15000 });
  await app.waitFor("总场次");
  await app.waitFor("23");
  await app.waitFor("名次分布");
  await app.waitFor("最近对局");
  await app.waitFor("常用英雄");
  await app.waitFor("近期对局");
  await app.waitFor("前四率");
  await app.waitFor("吃鸡率");
  expect(app.texts().join(" ")).not.toContain("作者");
  await app.press("role:button[退出登录]");
  await app.waitFor("微信扫码登录");
});

test("登录后未自动识别角色：搜索并绑定", async () => {
  const bindNetwork = {
    ...network,
    "POST https://mlol.qt.qq.com/go/mine/card/get_list": (request: StubRequest) => {
      const body = JSON.parse(String(request.body ?? "{}")) as { uuid?: string };
      if (body.uuid === "UID-1") return { body: { result: 0, data: {} } };
      return {
        body: {
          result: 0,
          data: {
            jgCard: {
              gameNickName: "测试玩家",
              areaName: "IOS一区",
              areaId: 1,
              level: 60,
              fullRankTitle: "钻石 I",
              intent: "qtpage://jgame/battle?scene=SCENE2",
              gameId: "jgame",
            },
          },
        },
      };
    },
    "GET https://mlol.qt.qq.com/go/customize_search/search_type_keyword*": {
      body: {
        result: 0,
        data: {
          userList: [{ userId: "UID-2", userName: "测试玩家", userAppNum: "12345", userDesc: "IOS一区" }],
        },
      },
    },
  };
  const app = await open("./App.tsx", { ...openOptions, network: bindNetwork });
  await app.waitFor("琴女17");
  await app.press("label:登录");
  await app.waitFor("微信扫码登录");
  await app.press("role:button[微信扫码登录]");
  await app.waitFor("绑定角色", { timeout: 15000 });
  await app.type("label:搜索账号", "测试玩家");
  await app.press("role:button[搜索]");
  await app.waitFor("选择测试玩家", { timeout: 10000 });
  await app.press("role:button[选择测试玩家]");
  await app.waitFor("总场次", { timeout: 15000 });
  await app.waitFor("测试玩家");
  await app.waitFor("名次分布");
});

test("侧边栏 AI 分组与关于：Skills / MCP / 关于", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");

  await app.press("role:button[Skills]");
  await app.waitFor("AI Skills");
  await app.waitFor("版本强势阵容");
  await app.waitFor("去 MCP");
  await app.hover("label:复制版本强势阵容提示词");
  await app.waitFor("点击卡片复制提示词", { timeout: 15000 });
  await app.press("label:复制版本强势阵容提示词");
  await app.waitFor("已复制提示词");
  expect(app.clipboard()).toContain("当前版本最强势的 5 套阵容");
  expect(/dataj|腾讯|数据源|官方/.test(app.texts().join(" "))).toBe(false);

  await app.press("role:button[MCP]");
  await app.waitFor("jcc MCP");
  await app.waitFor("统计与检索");
  await app.waitFor("复制 MCP 配置");
  await app.press("label:复制 MCP 配置");
  await app.waitFor("已复制 MCP 配置");
  expect(app.clipboard()).toContain("jcc_cli.mcp");
  await app.press("label:查看 MCP 配置");
  await app.waitFor("MCP 接入配置");
  expect(app.texts().join(" ")).toContain("jcc_cli.mcp");
  await app.press("role:button[复制配置]");
  await app.waitFor("已复制 MCP 配置");
  await app.keyboard.press("escape");
  await app.waitFor("MCP 接入配置", { state: "gone" });
  expect(/dataj|腾讯|数据源|官方/.test(app.texts().join(" "))).toBe(false);

  await app.press("role:button[关于]");
  await app.waitFor("0.3.0");
  await app.waitFor("金铲铲助手");
  expect(/dataj|腾讯|数据源|官方/.test(app.texts().join(" "))).toBe(false);
});

test("标题栏：图标切换侧边栏收起与展开", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.waitFor("总览");
  await app.press("label:收起侧边栏");
  await app.waitFor("总览", { state: "gone" });
  await app.waitFor("label:展开侧边栏");
  await app.press("label:展开侧边栏");
  await app.waitFor("总览");
  await app.waitFor("label:收起侧边栏");
});

test("托盘：启动注册图标且无桌面环境不抛错", async () => {
  expect(() => initTray()).not.toThrow();
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("阵容排行");
  await app.waitFor("琴女17");
});
