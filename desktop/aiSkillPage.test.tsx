import { expect, open, test, type StubResponse } from "nsh/test";
import { openOptions } from "./test-fixtures";
import { tftNetwork } from "./tft-network";

const AI_BASE = "https://ai.example.test/v1";
const CHAT_URL = `${AI_BASE}/chat/completions`;
const AI_CONFIG_KEY = "golden-cc.ai.model.config";
const AI_CONFIG = JSON.stringify({ baseUrl: AI_BASE, apiKey: "sk-local-test", model: "deepseek-chat" });
const NO_CONFIG_TEXT = "请先在设置页配置 AI 模型";
const REPLY = "主C 娑娜先做蓝霸符。\n副C 盖伦补狂徒。";
const SKILL_NAMES = ["版本强势阵容", "装备分配", "海克斯选择", "过渡与节奏", "手牌反查", "对局复盘"];
const EQUIP_PLAN_PROMPT =
  "根据当前版本的数据，为这套阵容排出主C、副C和前排的装备优先级，并说明每件装备适合谁、为什么。";

function skillKey(id: string): string {
  return `golden-cc.ai.skill.${id}`;
}

function historyKey(id: string): string {
  return `golden-cc.ai.history.${id}`;
}

function storedObject(app: { storage: () => Record<string, string> }, key: string): Record<string, unknown> {
  const raw = app.storage()[key];
  if (!raw) return {};
  return JSON.parse(raw) as Record<string, unknown>;
}

function storedList(app: { storage: () => Record<string, string> }, key: string): Record<string, unknown>[] {
  const raw = app.storage()[key];
  if (!raw) return [];
  return JSON.parse(raw) as Record<string, unknown>[];
}

function reply(content: string): StubResponse {
  return { body: { choices: [{ message: { content } }] } };
}

const okChat: Record<string, StubResponse> = { [`POST ${CHAT_URL}`]: reply(REPLY) };
const failChat: Record<string, StubResponse> = { [`POST ${CHAT_URL}`]: { status: 500, body: { error: "boom" } } };

function withAi(extra: Record<string, StubResponse>, storage: Record<string, string> = {}) {
  return {
    ...openOptions,
    network: { ...openOptions.network, ...extra },
    storage: { [AI_CONFIG_KEY]: AI_CONFIG, ...storage },
  };
}

function textOf(app: { texts: () => string[] }): string {
  return app.texts().join("\n");
}

async function openSkills(options: Parameters<typeof open>[1]) {
  const app = await open("./App.tsx", options);
  await app.waitFor("阵容排行");
  await app.press("role:button[Skills]");
  await app.waitFor("AI Skills");
  return app;
}

async function openSkill(options: Parameters<typeof open>[1], name: string) {
  const app = await openSkills(options);
  await app.waitFor(name);
  await app.press(`label:进入${name}技能页`);
  await app.waitFor(name);
  await app.waitFor("技能提示词");
  return app;
}

test("AI Skills：六张卡点开进入技能页，不再复制提示词", async () => {
  const app = await openSkills(withAi(okChat));
  for (const name of SKILL_NAMES) {
    await app.waitFor(name);
  }
  await app.waitFor("主C / 副C / 前排装备优先级");
  expect(textOf(app)).not.toContain("复制提示词");
  expect(textOf(app)).not.toContain("点一下卡片");

  await app.press("label:进入装备分配技能页");
  await app.waitFor("装备分配");
  await app.waitFor("技能提示词");
  expect(app.clipboard()).toBe(null);

  await app.press("label:返回 AI Skills");
  await app.waitFor("AI Skills");
  await app.waitFor("版本强势阵容");

  await app.press("label:进入手牌反查技能页");
  await app.waitFor("我的手牌");

  await app.press("label:返回 AI Skills");
  await app.waitFor("AI Skills");
  await app.press("label:进入对局复盘技能页");
  await app.waitFor("我的最近战绩");
});

test("AI Skills：悬浮卡片只预览技能名与提示词", async () => {
  const app = await openSkills(withAi(okChat));
  await app.waitFor("版本强势阵容");
  await app.hover("label:进入版本强势阵容技能页");
  await app.waitUntil(() => textOf(app).includes("核心英雄、主C装备、成型人口"), { timeout: 15000 });
  expect(textOf(app)).not.toContain("点击卡片");
  expect(textOf(app)).not.toContain("复制提示词");
});

test("技能页：提示词保存与恢复默认", async () => {
  const app = await openSkill(withAi(okChat), "装备分配");
  await app.waitFor(EQUIP_PLAN_PROMPT);

  await app.press("role:button[保存提示词]");
  await app.waitFor("已保存提示词");
  expect(storedObject(app, skillKey("equip-plan")).prompt ?? "").toBe("");

  await app.clear("label:技能提示词");
  await app.type("label:技能提示词", "只讲主C装备");
  await app.press("role:button[保存提示词]");
  await app.waitUntil(() => storedObject(app, skillKey("equip-plan")).prompt === "只讲主C装备");

  await app.press("role:button[恢复默认]");
  await app.waitFor("已恢复默认提示词");
  await app.waitUntil(() => storedObject(app, skillKey("equip-plan")).prompt === "");
  await app.waitFor(EQUIP_PLAN_PROMPT);
});

test("技能页：按技能显示输入区，阵容默认选中当前最强", async () => {
  const app = await openSkill(withAi(okChat), "版本强势阵容");
  await app.waitFor("立即分析");
  expect(textOf(app)).not.toContain("分析输入");

  await app.press("label:返回 AI Skills");
  await app.waitFor("AI Skills");
  await app.waitFor("过渡与节奏");
  await app.press("label:进入过渡与节奏技能页");
  await app.waitFor("分析输入");
  await app.waitFor("琴女17");
  await app.waitUntil(() => storedObject(app, skillKey("pacing")).compName === "琴女17", { timeout: 15000 });
  expect(storedObject(app, skillKey("pacing")).compId).toBe("150");

  await app.press("label:返回 AI Skills");
  await app.waitFor("AI Skills");
  await app.press("label:进入手牌反查技能页");
  await app.waitFor("我的手牌");
  await app.waitFor("我的英雄和装备");
  expect(textOf(app)).not.toContain("我的最近战绩");

  await app.press("label:返回 AI Skills");
  await app.waitFor("AI Skills");
  await app.press("label:进入对局复盘技能页");
  await app.waitFor("我的最近战绩");
  await app.waitFor("最近几局的名次和阵容");
  await app.type("label:我的最近战绩", "1-娑娜95、3-琴女17");
  await app.waitUntil(() => storedObject(app, skillKey("review")).input === "1-娑娜95、3-琴女17");
});

test("技能页：立即分析成功后显示结果与历史记录", async () => {
  const app = await openSkill(withAi(okChat), "装备分配");
  await app.waitFor("琴女17");
  await app.waitFor("暂无分析结果");

  await app.press("role:button[立即分析]");
  await app.waitUntil(() => textOf(app).includes("主C 娑娜先做蓝霸符。"), { timeout: 15000 });
  await app.waitFor("最近一次结果");
  await app.waitUntil(() => storedList(app, historyKey("equip-plan")).length === 1);
  const first = storedList(app, historyKey("equip-plan"))[0];
  expect(first.model).toBe("deepseek-chat");
  expect(String(first.text)).toContain("副C 盖伦补狂徒。");
  expect(String(storedObject(app, skillKey("equip-plan")).lastRunDate ?? "")).not.toBe("");

  const call = app.requests().find((item) => item.url === CHAT_URL);
  expect(call?.body ?? "").toContain("以下是当前数据");
  expect(call?.body ?? "").toContain("琴女17");
  expect(call?.body ?? "").not.toContain("sk-local-test");

  await app.waitUntil(() => app.enabled("role:button[立即分析]"), { timeout: 15000 });
  await app.press("role:button[立即分析]");
  await app.waitUntil(() => storedList(app, historyKey("equip-plan")).length === 2, { timeout: 15000 });
  await app.waitFor("历史记录");
  await app.waitFor("label:历史记录 1");
  await app.waitFor("label:历史记录 2");
});

test("技能页：手牌写进分析请求", async () => {
  const app = await openSkill(withAi(okChat), "手牌反查");
  await app.type("label:我的手牌", "娑娜、盖伦");
  await app.waitUntil(() => storedObject(app, skillKey("reverse-comp")).input === "娑娜、盖伦");

  await app.press("role:button[立即分析]");
  await app.waitUntil(() => textOf(app).includes("主C 娑娜先做蓝霸符。"), { timeout: 15000 });
  const call = app.requests().find((item) => item.url === CHAT_URL);
  expect(call?.body ?? "").toContain("我的手牌");
  expect(call?.body ?? "").toContain("娑娜、盖伦");
});

test("技能页：分析失败给出错误提示并记入历史", async () => {
  const app = await openSkill(withAi(failChat), "对局复盘");
  await app.press("role:button[立即分析]");
  await app.waitUntil(() => textOf(app).includes("模型接口返回 500"), { timeout: 15000 });
  await app.waitUntil(() => storedList(app, historyKey("review")).length === 1);
  const failed = storedList(app, historyKey("review"))[0];
  expect(String(failed.err)).toContain("模型接口返回 500");
  expect(String(failed.text)).toBe("");

  await app.waitUntil(() => app.enabled("role:button[立即分析]"), { timeout: 15000 });
  await app.press("role:button[立即分析]");
  await app.waitUntil(() => storedList(app, historyKey("review")).length === 2, { timeout: 15000 });
  await app.waitFor("历史记录");
  expect(textOf(app)).toContain("模型接口返回 500");
});

test("技能页：每天定时开关与时间保存", async () => {
  const app = await openSkill(withAi(okChat), "海克斯选择");
  await app.waitFor("定时分析");
  await app.waitFor("今日未分析");

  await app.press("label:每天定时分析");
  await app.waitUntil(() => storedObject(app, skillKey("hex-plan")).scheduleOn === true);
  expect(storedObject(app, skillKey("hex-plan")).scheduleTime).toBe("08:00");

  await app.clear("label:定时时间");
  await app.type("label:定时时间", "07:30");
  await app.waitUntil(() => storedObject(app, skillKey("hex-plan")).scheduleTime === "07:30");
  expect(storedObject(app, skillKey("hex-plan")).scheduleOn).toBe(true);

  await app.press("label:每天定时分析");
  await app.waitUntil(() => storedObject(app, skillKey("hex-plan")).scheduleOn === false);
  expect(storedObject(app, skillKey("hex-plan")).scheduleTime).toBe("07:30");
});

test("技能页：定时分析的技能卡片显示每天时间与上次分析", async () => {
  const app = await open("./App.tsx", withAi(okChat));
  await app.waitFor("阵容排行");
  await app.press("role:button[Skills]");
  await app.waitFor("AI Skills");
  await app.press("label:进入过渡与节奏技能页");
  await app.waitFor("定时分析");
  await app.press("label:每天定时分析");
  await app.waitUntil(() => storedObject(app, skillKey("pacing")).scheduleOn === true);
  await app.press("label:返回 AI Skills");
  await app.waitFor("AI Skills");
  await app.waitUntil(() => app.texts().some((text) => text.startsWith("每天 08:00")), { timeout: 15000 });
});

test("技能页：未配置模型时给提示、不产生结果并能去设置", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...okChat },
  });
  await app.waitFor("阵容排行");
  await app.press("role:button[Skills]");
  await app.waitFor("AI Skills");
  await app.press("label:进入版本强势阵容技能页");
  await app.waitFor("立即分析");
  await app.waitFor(NO_CONFIG_TEXT);
  await app.waitFor("暂无分析结果");
  expect(textOf(app)).not.toContain("分析输入");

  await app.press("role:button[立即分析]");
  await app.waitUntil(() => textOf(app).includes(NO_CONFIG_TEXT));
  expect(storedList(app, historyKey("meta-comps")).length).toBe(0);

  await app.press("label:去设置");
  await app.waitFor("AI 模型");
  expect(textOf(app)).not.toContain("sk-");
});

test("技能页：云顶平台也能打开技能页并分析", async () => {
  const app = await open("./App.tsx", {
    ...openOptions,
    network: { ...openOptions.network, ...tftNetwork(), ...okChat },
    storage: { [AI_CONFIG_KEY]: AI_CONFIG, "golden-cc.platform": "tft" },
  });
  await app.waitFor("阵容排行");
  await app.press("role:button[Skills]");
  await app.waitFor("AI Skills");
  await app.waitFor("强化符文选择", { timeout: 60000 });
  await app.press("label:进入版本强势阵容技能页");
  await app.waitFor("版本强势阵容");
  await app.waitFor("立即分析");
  await app.press("role:button[立即分析]");
  await app.waitUntil(() => textOf(app).includes("主C 娑娜先做蓝霸符。"), { timeout: 60000 });
  await app.waitUntil(() => storedList(app, historyKey("meta-comps")).length === 1, { timeout: 15000 });
});
