import { expect, test } from "nsh/test";
import {
  AI_CONTEXT_LIMIT,
  AI_DEFAULT_SCHEDULE_TIME,
  AI_NO_CONFIG_MESSAGE,
  AI_RESULT_LIMIT,
  aiChatUrl,
  aiCompRankLines,
  aiEmptySkillState,
  aiHistoryKey,
  aiPickText,
  aiRankOrder,
  aiResultSummary,
  aiScheduleTimeValid,
  aiSkillById,
  aiSkillInput,
  aiSkillKey,
  aiSkillPrompt,
  aiSkillStates,
  aiSkillsVersion,
  aiTrendLines,
  aiTruncateContext,
  buildAiContext,
  chatAiModel,
  createMemoryAiKv,
  dueAiSkills,
  dueAiSkillsNow,
  loadAiSkillState,
  recordAiResult,
  resetAiSkillPrompt,
  runAiSkill,
  runDueAiSkills,
  saveAiSkillDraft,
  saveAiSkillPrompt,
  saveAiSkillSchedule,
  saveAiSkillState,
  type AiContextDeps,
  type AiSkillState,
} from "./src/data/aiRun";
import type { AiSkill } from "./src/data/ai";
import type { CompTrendsResult } from "./src/data/trends";
import type { CompDetail, CompEquipsPiece, CompHexesPiece, CompSummary, TrendPoint } from "./src/data/types";
import { DATAJ, compA, compEquips, compHexes, compNull, compS, detailA, detailS } from "./test-fixtures";

const AI_BASE = "https://ai.example.test/v1";
const AI_CONFIG = { baseUrl: AI_BASE, apiKey: "sk-test", model: "deepseek-chat" };
const NO_TRENDS: CompTrendsResult = { setId: 19, gameVersion: "19.2d", comps: [], failed: 0 };
const TREND_DATES = [
  "2026-12-26",
  "2026-12-27",
  "2026-12-28",
  "2026-12-29",
  "2026-12-30",
  "2026-12-31",
  "2027-01-01",
];

interface ChatCall {
  url: string;
  method: string;
  headers: Record<string, string>;
  body: string;
}

function stubChat(status: number, body: string): { calls: ChatCall[]; restore: () => void } {
  const calls: ChatCall[] = [];
  const realFetch = fetch;
  globalThis.fetch = (async (input: string | URL | Request, init?: RequestInit) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url;
    calls.push({
      url,
      method: String(init?.method ?? "GET"),
      headers: { ...((init?.headers ?? {}) as Record<string, string>) },
      body: typeof init?.body === "string" ? init.body : "",
    });
    return new Response(body, { status, headers: { "content-type": "application/json" } });
  }) as typeof fetch;
  return {
    calls,
    restore: () => {
      globalThis.fetch = realFetch;
    },
  };
}

function stubReply(content: string): { calls: ChatCall[]; restore: () => void } {
  return stubChat(200, JSON.stringify({ choices: [{ message: { role: "assistant", content } }] }));
}

function skillOf(id: string): AiSkill {
  const skill = aiSkillById(id);
  if (!skill) throw new Error(`缺少技能 ${id}`);
  return skill;
}

function pointOf(
  date: string,
  top4: number,
  place: number,
  pick: number,
  samples = 700,
): TrendPoint {
  return { date, top4Rate: top4, avgPlacement: place, playRate: pick, sampleCount: samples };
}

function trendPointsOf(
  top4Head: number,
  top4Tail: number,
  placeHead: number,
  placeTail: number,
  pickHead: number,
  pickTail: number,
): TrendPoint[] {
  return TREND_DATES.map((date, index) => {
    const tail = index >= TREND_DATES.length - 3;
    return pointOf(date, tail ? top4Tail : top4Head, tail ? placeTail : placeHead, tail ? pickTail : pickHead);
  });
}

function trendResultOf(comps: { comp: CompSummary; points: TrendPoint[] }[]): CompTrendsResult {
  return { setId: 19, gameVersion: "19.2d", comps, failed: 0 };
}

function depsOf(overrides: Partial<AiContextDeps> = {}): Partial<AiContextDeps> {
  return {
    compRank: async () => ({ setId: 19, gameVersion: "19.2d", comps: [compS as CompSummary, compA as CompSummary] }),
    compTrends: async () => NO_TRENDS,
    compDetail: async (compId) => (compId === "126" ? (detailA as CompDetail) : (detailS as CompDetail)),
    compEquips: async () => compEquips as CompEquipsPiece,
    compHexes: async () => compHexes as CompHexesPiece,
    version: async () => "19.2d",
    platform: () => "jcc",
    ...overrides,
  };
}

function stateOf(patch: Partial<AiSkillState>): AiSkillState {
  return { ...aiEmptySkillState(), ...patch };
}

test("AI 技能设置：提示词覆盖存在 golden-cc.ai.skill.<id>，恢复默认回落到技能自带提示词", async () => {
  const kv = createMemoryAiKv();
  const skill = skillOf("equip-plan");
  const empty = await loadAiSkillState("equip-plan", kv);
  expect(empty.scheduleTime).toBe(AI_DEFAULT_SCHEDULE_TIME);
  expect(empty.results).toEqual([]);
  expect(aiSkillPrompt(skill, empty)).toBe(skill.prompt);

  const version = aiSkillsVersion();
  expect(await saveAiSkillPrompt("equip-plan", "  只看前四率最高的三套  ", kv)).toBe(true);
  expect(aiSkillsVersion()).toBe(version + 1);
  expect(aiSkillKey("equip-plan")).toBe("golden-cc.ai.skill.equip-plan");
  expect(aiHistoryKey("equip-plan")).toBe("golden-cc.ai.history.equip-plan");

  const saved = await loadAiSkillState("equip-plan", kv);
  expect(saved.prompt).toBe("只看前四率最高的三套");
  expect(aiSkillPrompt(skill, saved)).toBe("只看前四率最高的三套");
  expect(String(await kv.get(aiSkillKey("equip-plan")))).toContain("只看前四率最高的三套");

  expect(await resetAiSkillPrompt("equip-plan", kv)).toBe(true);
  const reset = await loadAiSkillState("equip-plan", kv);
  expect(reset.prompt).toBe("");
  expect(aiSkillPrompt(skill, reset)).toBe(skill.prompt);
  expect(aiSkillById("nope")).toBe(null);
});

test("AI 技能设置：定时时间只认 HH:MM，非法值回落 08:00", async () => {
  const cases: [string, boolean][] = [
    ["08:00", true],
    ["23:59", true],
    [" 07:30", true],
    ["24:00", false],
    ["8:00", false],
    ["08:60", false],
    ["", false],
    ["abc", false],
  ];
  for (const [text, want] of cases) expect(aiScheduleTimeValid(text)).toBe(want);

  const kv = createMemoryAiKv();
  await saveAiSkillSchedule("pacing", { enabled: true, hhmm: " 07:30 " }, kv);
  const saved = await loadAiSkillState("pacing", kv);
  expect(saved.scheduleOn).toBe(true);
  expect(saved.scheduleTime).toBe("07:30");

  await saveAiSkillState("pacing", { ...saved, scheduleTime: "25:99" }, kv);
  expect((await loadAiSkillState("pacing", kv)).scheduleTime).toBe("08:00");
});

test("AI 技能草稿：阵容与手牌输入落库后读回", async () => {
  const kv = createMemoryAiKv();
  expect(await saveAiSkillDraft("equip-plan", { compId: "150", compName: "琴女17" }, kv)).toBe(true);
  await saveAiSkillDraft("equip-plan", { input: "娑娜、盖伦" }, kv);
  const state = await loadAiSkillState("equip-plan", kv);
  expect(state.compId).toBe("150");
  expect(state.compName).toBe("琴女17");
  expect(state.input).toBe("娑娜、盖伦");
  expect(state.scheduleTime).toBe(AI_DEFAULT_SCHEDULE_TIME);
});

test("AI 历史：只留最近 5 条，新的在前，最后运行日期跟着走", async () => {
  const kv = createMemoryAiKv();
  for (let index = 0; index < 7; index += 1) {
    await recordAiResult(
      "review",
      {
        at: `2027-01-0${index + 2} 08:00`,
        model: "deepseek-chat",
        text: `结果 ${index}`,
        err: "",
        summary: `结果 ${index}`,
        prompt: "提示词",
      },
      kv,
    );
  }
  const state = await loadAiSkillState("review", kv);
  expect(state.results.length).toBe(AI_RESULT_LIMIT);
  expect(state.results[0].at).toBe("2027-01-08 08:00");
  expect(state.results[4].at).toBe("2027-01-04 08:00");
  expect(state.lastRunDate).toBe("2027-01-08");
  const history = JSON.parse(String(await kv.get(aiHistoryKey("review")))) as unknown[];
  expect(history.length).toBe(AI_RESULT_LIMIT);
  expect(String(await kv.get(aiSkillKey("review")))).not.toContain("结果 6");
});

test("AI 历史：记录结果不丢提示词、定时与输入", async () => {
  const kv = createMemoryAiKv();
  await saveAiSkillState(
    "equip-plan",
    stateOf({
      prompt: "自定义",
      scheduleOn: true,
      scheduleTime: "09:15",
      compId: "150",
      compName: "琴女17",
      input: "娑娜、盖伦",
    }),
    kv,
  );
  await recordAiResult(
    "equip-plan",
    { at: "2027-01-02 09:15", model: "m", text: "结论", err: "", summary: "结论", prompt: "自定义" },
    kv,
  );
  const state = await loadAiSkillState("equip-plan", kv);
  expect(state.prompt).toBe("自定义");
  expect(state.scheduleOn).toBe(true);
  expect(state.scheduleTime).toBe("09:15");
  expect(state.compId).toBe("150");
  expect(state.compName).toBe("琴女17");
  expect(state.input).toBe("娑娜、盖伦");
  expect(state.lastRunDate).toBe("2027-01-02");
  expect(state.results.length).toBe(1);
  expect(state.results[0].text).toBe("结论");
});

test("AI 定时：到点且今天没跑才算到期，同日不重复", () => {
  const now = new Date(2027, 0, 2, 8, 0);
  const today = "2027-01-02";
  const cases: [string, Partial<AiSkillState>, boolean][] = [
    ["到点未跑", { scheduleOn: true, scheduleTime: "08:00" }, true],
    ["早于定时", { scheduleOn: true, scheduleTime: "08:01" }, false],
    ["已过定时", { scheduleOn: true, scheduleTime: "07:00" }, true],
    ["今天已跑", { scheduleOn: true, scheduleTime: "07:00", lastRunDate: today }, false],
    ["昨天跑的", { scheduleOn: true, scheduleTime: "07:00", lastRunDate: "2027-01-01" }, true],
    ["开关关闭", { scheduleOn: false, scheduleTime: "07:00" }, false],
    ["时间留空用默认", { scheduleOn: true }, true],
    ["时间非法用默认", { scheduleOn: true, scheduleTime: "99:99" }, true],
    ["开关关闭且已过点", { scheduleOn: false, scheduleTime: "00:01", lastRunDate: "2026-12-31" }, false],
  ];
  for (const [name, patch, want] of cases) {
    const due = dueAiSkills(now, { pacing: stateOf(patch) });
    expect({ name, due: due.length === 1 }).toEqual({ name, due: want });
  }

  const states = {
    "meta-comps": stateOf({ scheduleOn: true, scheduleTime: "08:00" }),
    "equip-plan": stateOf({ scheduleOn: true, scheduleTime: "08:00", lastRunDate: today }),
    "hex-plan": stateOf({ scheduleOn: false, scheduleTime: "08:00" }),
    "reverse-comp": stateOf({ scheduleOn: true, scheduleTime: "08:00" }),
  };
  expect(dueAiSkills(now, states)).toEqual(["meta-comps", "reverse-comp"]);
  expect(dueAiSkills(now, {})).toEqual([]);
});

test("AI 定时：按技能清单读状态，只返回到期技能 id", async () => {
  const kv = createMemoryAiKv({
    [aiSkillKey("review")]: JSON.stringify({ prompt: "", scheduleOn: true, scheduleTime: "08:00" }),
    [aiSkillKey("pacing")]: JSON.stringify({ prompt: "", scheduleOn: true, scheduleTime: "09:00" }),
  });
  const states = await aiSkillStates(kv);
  expect(Object.keys(states).length).toBe(6);
  expect(states["review"].scheduleOn).toBe(true);
  expect(states["equip-plan"].scheduleOn).toBe(false);
  expect(await dueAiSkillsNow(new Date(2027, 0, 2, 8, 30), kv)).toEqual(["review"]);
});

test("AI 定时：到期技能跑一次并记下今天，同日调度不再重复", async () => {
  const stub = stubReply("结论\n细节");
  try {
    const kv = createMemoryAiKv({
      [aiSkillKey("equip-plan")]: JSON.stringify({
        prompt: "",
        scheduleOn: true,
        scheduleTime: "08:00",
        lastRunDate: "",
        compId: "150",
        compName: "琴女17",
        input: "",
      }),
    });
    const now = new Date(2027, 0, 2, 8, 0);
    const outcomes = await runDueAiSkills(now, { config: AI_CONFIG, kv, deps: depsOf() });
    expect(outcomes.length).toBe(1);
    expect(outcomes[0].ok).toBe(true);
    expect(outcomes[0].text).toBe("结论\n细节");
    expect(stub.calls.length).toBe(1);
    const body = JSON.parse(stub.calls[0].body) as { messages: { content: string }[] };
    expect(body.messages[1].content).toContain("## 分析阵容：琴女17");

    const state = await loadAiSkillState("equip-plan", kv);
    expect(state.lastRunDate).toBe("2027-01-02");
    expect(state.results.length).toBe(1);

    expect((await runDueAiSkills(now, { config: AI_CONFIG, kv, deps: depsOf() })).length).toBe(0);
    expect(stub.calls.length).toBe(1);
    expect((await runDueAiSkills(new Date(2027, 0, 3, 7, 59), { config: AI_CONFIG, kv, deps: depsOf() })).length).toBe(0);
    expect(stub.calls.length).toBe(1);
    expect((await runDueAiSkills(new Date(2027, 0, 3, 8, 0), { config: AI_CONFIG, kv, deps: depsOf() })).length).toBe(1);
  } finally {
    stub.restore();
  }
});

test("AI 技能输入：阵容类带阵容，手牌反查带手牌，复盘带战绩，强势阵容不带输入", () => {
  const state = stateOf({ compId: "150", compName: "琴女17", input: "娑娜、盖伦" });
  expect(aiSkillInput(skillOf("equip-plan"), state)).toEqual({
    skillId: "equip-plan",
    compId: "150",
    compName: "琴女17",
  });
  expect(aiSkillInput(skillOf("pacing"), state)).toEqual({
    skillId: "pacing",
    compId: "150",
    compName: "琴女17",
  });
  expect(aiSkillInput(skillOf("reverse-comp"), state)).toEqual({
    skillId: "reverse-comp",
    handText: "娑娜、盖伦",
  });
  expect(aiSkillInput(skillOf("review"), state)).toEqual({
    skillId: "review",
    reviewText: "娑娜、盖伦",
  });
  expect(aiSkillInput(skillOf("meta-comps"), state)).toEqual({ skillId: "meta-comps" });
});

test("阵容排行行：9 场阵容不进排行，10 场及以上保留，排序按场均排名", () => {
  const short = { ...compS, compId: "910", name: "九场阵容", sampleCount: 9, avgPlacement: 3.4 };
  const enough = { ...compS, compId: "911", name: "十场阵容", sampleCount: 10, avgPlacement: 4.1 };
  const lines = aiCompRankLines([short as CompSummary, enough as CompSummary], "jcc");
  expect(lines[0]).toBe("共 1 套阵容，按场均排名从强到弱：");
  expect(lines[1]).toContain("1. 十场阵容");
  expect(lines.join("\n")).not.toContain("九场阵容");
  expect(aiRankOrder([short as CompSummary, enough as CompSummary]).map((comp) => comp.name)).toEqual([
    "十场阵容",
  ]);

  const weak = { ...compS, compId: "1", name: "弱的", avgPlacement: 4.6, sampleCount: 500 };
  const strong = { ...compS, compId: "2", name: "强的", avgPlacement: 3.7, sampleCount: 500 };
  const unknown = { ...compS, compId: "3", name: "没有数据", avgPlacement: undefined, sampleCount: 500 };
  expect(
    aiRankOrder([weak, unknown, strong] as CompSummary[]).map((comp) => comp.name),
  ).toEqual(["强的", "弱的", "没有数据"]);
});

test("BuildAiContext：版本 + 阵容排行 + 近 3 天趋势，不带输入的技能不拼阵容详情", async () => {
  const text = await buildAiContext(
    { skillId: "meta-comps" },
    {
      deps: depsOf({
        compTrends: async () =>
          trendResultOf([
            { comp: compS as CompSummary, points: trendPointsOf(50, 56, 4.0, 3.7, 0.1, 0.2) },
            { comp: compA as CompSummary, points: trendPointsOf(60, 61, 4.2, 4.1, 0.1, 0.11) },
          ]),
      }),
    },
  );
  expect(text).toContain("当前版本：19.2d");
  expect(text).toContain("## 阵容排行");
  expect(text).toContain("共 2 套阵容，按场均排名从强到弱：");
  expect(text).toContain("1. 琴女17 | 场均排名 3.70 | 前四率 60.7% | 登顶率 42.3% | 出场率 0.26/8 | 场次 4471");
  expect(text).toContain("2. 6护卫");
  expect(text).toContain("## 近 3 天对比前 3 天");
  expect(text).toContain("每套阵容：近 3 天对比前 3 天，正数表示变好。");
  expect(text).toContain("琴女17 | 前四率Δ +6.0% | 出场率Δ +0.10 | 场均排名Δ +0.30");
  expect(text).not.toContain("出场率Δ +0.10%");
  expect(text).not.toContain("## 分析阵容");
});

test("BuildAiContext：指定阵容按 id 命中，拼详情、英雄、羁绊、装备与海克斯统计", async () => {
  const text = await buildAiContext(
    { skillId: "equip-plan", compId: "150", compName: "琴女17" },
    { deps: depsOf() },
  );
  expect(text).toContain("暂无趋势数据。");
  expect(text).toContain("## 分析阵容：琴女17");
  expect(text).toContain("场均排名 3.70 | 前四率 60.7% | 登顶率 42.3% | 出场率 0.26/8 | 场次 4471");
  expect(text).toContain("英雄：娑娜(5费)[主C]、盖伦(4费)");
  expect(text).toContain("羁绊：爵士乐");
  expect(text).toContain("说明：测试阵容说明");
  expect(text).toContain("## 携带装备统计");
  expect(text).toContain("蓝霸符 | 阵内占比 59.83% | 前四率 63.4% | 场均排名 3.53");
  expect(text).toContain("## 海克斯统计");
  expect(text).toContain("升级咯！(2-1) | 阵内占比 25.12% | 前四率 61.4% | 场均排名 3.74");
});

test("BuildAiContext：阵容按名字命中，找不到时说明且不整体报错", async () => {
  const deps = depsOf();
  const byName = await buildAiContext({ skillId: "pacing", compName: "6护卫" }, { deps });
  expect(byName).toContain("## 分析阵容：6护卫");
  expect(byName).toContain("羁绊：护卫");

  const missing = await buildAiContext({ skillId: "hex-plan", compName: "不存在的阵容" }, { deps });
  expect(missing).toContain("## 分析阵容：不存在的阵容");
  expect(missing).toContain("没有在阵容排行里找到这套阵容。");
});

test("BuildAiContext：手牌反查命中英雄，复盘带战绩文本", async () => {
  const deps = depsOf();
  const hand = await buildAiContext({ skillId: "reverse-comp", handText: "娑娜、盖伦 / 蓝霸符" }, { deps });
  expect(hand).toContain("## 我的手牌");
  expect(hand).toContain("娑娜、盖伦 / 蓝霸符");
  expect(hand).toContain("## 手牌命中的阵容");
  expect(hand).toContain("琴女17 | 命中英雄：娑娜、盖伦 | 前四率 60.7% | 场均排名 3.70");
  expect(hand).not.toContain("6护卫 | 命中英雄");

  const noHand = await buildAiContext({ skillId: "reverse-comp", handText: "  " }, { deps });
  expect(noHand).toContain("（我还没有填写手牌。）");
  expect(noHand).not.toContain("## 手牌命中的阵容");

  const noMatch = await buildAiContext({ skillId: "reverse-comp", handText: "纳尔 / 反曲之弓" }, { deps });
  expect(noMatch).toContain("## 手牌命中的阵容");
  expect(noMatch).toContain("当前阵容排行里没有匹配到手牌英雄的阵容。");

  const review = await buildAiContext({ skillId: "review", reviewText: "1-娑娜95、3-琴女17" }, { deps });
  expect(review).toContain("## 我的最近战绩");
  expect(review).toContain("1-娑娜95、3-琴女17");

  const blank = await buildAiContext({ skillId: "review" }, { deps });
  expect(blank).toContain("（我还没有填写战绩。）");
});

test("BuildAiContext：排行与趋势读取失败仍保留能拿到的部分", async () => {
  const text = await buildAiContext(
    { skillId: "review", reviewText: "1-娑娜95" },
    {
      deps: {
        compRank: async () => {
          throw new Error("排行挂了");
        },
        compTrends: async () => {
          throw new Error("趋势挂了");
        },
        version: async () => "19.2d",
      },
    },
  );
  expect(text).toContain("当前版本：19.2d");
  expect(text).toContain("阵容排行读取失败。");
  expect(text).toContain("趋势数据读取失败。");
  expect(text).toContain("1-娑娜95");
});

test("BuildAiContext：超过 6000 字按行截断并加说明", async () => {
  const many: CompSummary[] = [];
  for (let index = 0; index < 200; index += 1) {
    many.push({
      ...(compS as CompSummary),
      compId: `9${index}`,
      name: `长名字阵容${index}`,
      avgPlacement: 1 + index / 1000,
    });
  }
  const text = await buildAiContext(
    { skillId: "meta-comps" },
    { deps: depsOf({ compRank: async () => ({ setId: 19, gameVersion: "19.2d", comps: many }) }) },
  );
  expect(Array.from(text).length <= AI_CONTEXT_LIMIT + 20).toBe(true);
  expect(text).toContain("已按行截断");
  expect(text).toContain("## 阵容排行");
  expect(text).not.toContain("长名字阵容199");
  expect(AI_CONTEXT_LIMIT).toBe(6000);

  const lines = Array.from({ length: 200 }, () => "数".repeat(60));
  const truncated = aiTruncateContext(lines, AI_CONTEXT_LIMIT);
  expect(Array.from(truncated).length <= AI_CONTEXT_LIMIT + 20).toBe(true);
  expect(truncated).toContain("（数据过长，已按行截断。）");
  expect(aiTruncateContext(["第一行", "第二行"], 6000)).toBe("第一行\n第二行");
});

test("上下文口径：金铲铲出场率 2 位小数 /8，云顶 1 位小数百分比且不出现 /8", () => {
  expect(aiPickText(0.26, "jcc")).toBe("0.26/8");
  expect(aiPickText(12.34, "tft")).toBe("12.3%");
  expect(aiPickText(undefined, "jcc")).toBe("—");
  expect(aiPickText(null, "tft")).toBe("—");

  const dates = [
    "2027-01-01",
    "2027-01-02",
    "2027-01-03",
    "2027-01-04",
    "2027-01-05",
    "2027-01-06",
    "2027-01-07",
    "2027-01-08",
  ];
  const points = dates.map((date, index) => pointOf(date, 60, 4, 31 + index, 500));
  const result = trendResultOf([
    { comp: { ...(compS as CompSummary), compId: "901", name: "云顶阵容", sampleCount: 4200 }, points },
  ]);
  const tftLines = aiTrendLines(result, "tft").join("\n");
  expect(tftLines).toContain("云顶阵容 | 前四率Δ 0.0% | 出场率Δ +5.0% | 场均排名Δ 0.00");
  expect(tftLines).not.toContain("/8");
  expect(aiTrendLines(result, "jcc").join("\n")).toContain("出场率Δ —");
});

test("BuildAiContext：默认取数走 dataj 接口，拼出排行与趋势行", async () => {
  const realFetch = fetch;
  const routes: Record<string, string> = {
    [`${DATAJ}/gamedata/gameVersion?setId=19`]: JSON.stringify({
      code: 200,
      data: [{ gameVersion: "19.2d", startTime: "2026-12-24T01:00:00.000Z" }],
    }),
    [`${DATAJ}/comp/rank?setId=19&gameVersion=19.2d`]: JSON.stringify({
      code: 200,
      data: [compS, compA, compNull],
    }),
    [`${DATAJ}/comp/150/trend`]: JSON.stringify({
      code: 200,
      data: { compId: "150", trend: trendPointsOf(50, 56, 4.0, 3.7, 0.1, 0.2) },
    }),
    [`${DATAJ}/comp/126/trend`]: JSON.stringify({
      code: 200,
      data: { compId: "126", trend: trendPointsOf(60, 61, 4.2, 4.1, 0.1, 0.11) },
    }),
    [`${DATAJ}/comp/777/trend`]: JSON.stringify({
      code: 200,
      data: { compId: "777", trend: trendPointsOf(55, 55, 4.4, 4.4, 0.1, 0.1) },
    }),
  };
  globalThis.fetch = (async (input: string | URL | Request) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url;
    const body = routes[url];
    if (!body) return new Response("not found", { status: 404 });
    return new Response(body, { status: 200, headers: { "content-type": "application/json" } });
  }) as typeof fetch;
  try {
    const text = await buildAiContext({ skillId: "meta-comps" });
    expect(text).toContain("当前版本：19.2d");
    expect(text).toContain("1. 琴女17 | 场均排名 3.70 | 前四率 60.7% | 登顶率 42.3% | 出场率 0.26/8 | 场次 4471");
    expect(text).toContain("琴女17 | 前四率Δ +6.0% | 出场率Δ +0.10 | 场均排名Δ +0.30");
    expect(text).toContain("6护卫");
    expect(text).toContain("未定级样本");
  } finally {
    globalThis.fetch = realFetch;
  }
});

test("AI 请求：POST {接口地址}/chat/completions，Bearer 鉴权、非流式、两条 messages", async () => {
  const stub = stubReply("主C 娑娜先做蓝霸符。");
  try {
    const outcome = await chatAiModel(
      [
        { role: "system", content: "系统提示" },
        { role: "user", content: "用户提问" },
      ],
      { baseUrl: " https://ai.example.test/v1/ ", apiKey: " sk-test ", model: " deepseek-chat " },
    );
    expect(outcome.ok).toBe(true);
    expect(outcome.text).toBe("主C 娑娜先做蓝霸符。");
    expect(outcome.err).toBe("");
    expect(stub.calls.length).toBe(1);
    const call = stub.calls[0];
    expect(call.url).toBe("https://ai.example.test/v1/chat/completions");
    expect(call.method).toBe("POST");
    expect(call.headers["Authorization"]).toBe("Bearer sk-test");
    expect(call.headers["Content-Type"]).toBe("application/json");
    expect(call.headers["Accept"]).toBe("application/json");
    const body = JSON.parse(call.body) as {
      model: string;
      stream: boolean;
      messages: { role: string; content: string }[];
    };
    expect(body.model).toBe("deepseek-chat");
    expect(body.stream).toBe(false);
    expect(body.messages.length).toBe(2);
    expect(body.messages[0].role).toBe("system");
    expect(body.messages[1].content).toBe("用户提问");
    expect(body.messages[1].content).not.toContain("sk-test");
    expect(aiChatUrl("https://api.openai.com/v1/")).toBe("https://api.openai.com/v1/chat/completions");
    expect(aiChatUrl(" http://127.0.0.1:3425/v1 ")).toBe("http://127.0.0.1:3425/v1/chat/completions");
  } finally {
    stub.restore();
  }
});

test("AI 请求：状态码、非 JSON、空 choices 与空内容都给中文提示且不回显 API Key", async () => {
  const config = { baseUrl: AI_BASE, apiKey: "sk-secret", model: "deepseek-chat" };
  const messages = [{ role: "user", content: "你好" }];

  const failed = stubChat(500, `服务炸了 sk-secret ${"服务炸了".repeat(60)}`);
  try {
    const outcome = await chatAiModel(messages, config);
    expect(outcome.ok).toBe(false);
    expect(outcome.text).toBe("");
    expect(outcome.err.startsWith("模型接口返回 500：")).toBe(true);
    expect(outcome.err).toContain("…");
    expect(outcome.err.length).toBeLessThan(260);
    expect(outcome.err).not.toContain("sk-secret");
  } finally {
    failed.restore();
  }

  const broken = stubChat(200, "这不是 JSON");
  try {
    const outcome = await chatAiModel(messages, config);
    expect(outcome.err.startsWith("模型接口返回了无法解析的内容：")).toBe(true);
  } finally {
    broken.restore();
  }

  const empty = stubChat(200, JSON.stringify({ choices: [] }));
  try {
    expect((await chatAiModel(messages, config)).err).toBe("模型没有返回内容，请检查模型名称");
  } finally {
    empty.restore();
  }

  const blank = stubChat(200, JSON.stringify({ choices: [{ message: { content: "   " } }] }));
  try {
    expect((await chatAiModel(messages, config)).err).toBe("模型返回了空内容，请稍后再试");
  } finally {
    blank.restore();
  }

  const untouched = stubChat(200, "{}");
  try {
    expect((await chatAiModel(messages, { baseUrl: "", apiKey: "k", model: "m" })).err).toBe(
      AI_NO_CONFIG_MESSAGE,
    );
    expect(
      (await chatAiModel(messages, { baseUrl: AI_BASE, apiKey: "k", model: "" })).err,
    ).toBe(AI_NO_CONFIG_MESSAGE);
    expect((await chatAiModel([], config)).err).toBe("没有可以发送的内容");
    expect(untouched.calls.length).toBe(0);
  } finally {
    untouched.restore();
  }
});

test("AI 请求：网络异常给中文提示且不回显 API Key", async () => {
  const realFetch = fetch;
  globalThis.fetch = (async () => {
    throw new Error("网络不可达 sk-secret");
  }) as typeof fetch;
  try {
    const outcome = await chatAiModel([{ role: "user", content: "你好" }], {
      baseUrl: AI_BASE,
      apiKey: "sk-secret",
      model: "deepseek-chat",
    });
    expect(outcome.ok).toBe(false);
    expect(outcome.err.startsWith("模型接口请求失败：")).toBe(true);
    expect(outcome.err).not.toContain("sk-secret");
  } finally {
    globalThis.fetch = realFetch;
  }
});

test("runAiSkill：未配置模型给中文引导，不发请求也不写历史", async () => {
  const stub = stubChat(200, "{}");
  try {
    const kv = createMemoryAiKv();
    const outcome = await runAiSkill(
      "meta-comps",
      { skillId: "meta-comps" },
      { kv, config: { baseUrl: "", apiKey: "", model: "" }, now: new Date(2027, 0, 2, 8, 0) },
    );
    expect(outcome.ok).toBe(false);
    expect(outcome.err).toBe(AI_NO_CONFIG_MESSAGE);
    expect(AI_NO_CONFIG_MESSAGE).toBe("请先在设置页配置 AI 模型");
    expect(stub.calls.length).toBe(0);
    const state = await loadAiSkillState("meta-comps", kv);
    expect(state.results.length).toBe(0);
    expect(state.lastRunDate).toBe("");
  } finally {
    stub.restore();
  }
});

test("runAiSkill：成功写历史，用户消息是提示词 + 数据说明 + 上下文", async () => {
  const stub = stubReply("第一行结论\n细节");
  try {
    const kv = createMemoryAiKv();
    const outcome = await runAiSkill(
      "review",
      { skillId: "review", reviewText: "1-娑娜95" },
      {
        kv,
        config: AI_CONFIG,
        prompt: "自定义提示词",
        now: new Date(2027, 0, 2, 9, 5),
        deps: depsOf(),
      },
    );
    expect(outcome.ok).toBe(true);
    expect(outcome.err).toBe("");
    expect(outcome.text).toBe("第一行结论\n细节");
    expect(outcome.result.model).toBe("deepseek-chat");
    expect(outcome.result.at).toBe("2027-01-02 09:05");
    expect(outcome.result.prompt).toBe("自定义提示词");
    expect(outcome.result.summary).toBe("第一行结论");

    const body = JSON.parse(stub.calls[0].body) as { messages: { role: string; content: string }[] };
    expect(body.messages[0].role).toBe("system");
    expect(body.messages[0].content).toContain("金铲铲");
    expect(body.messages[1].content.startsWith("自定义提示词")).toBe(true);
    expect(body.messages[1].content).toContain("以下是当前数据");
    expect(body.messages[1].content).toContain("1-娑娜95");

    const state = await loadAiSkillState("review", kv);
    expect(state.results.length).toBe(1);
    expect(state.results[0].text).toBe("第一行结论\n细节");
    expect(state.lastRunDate).toBe("2027-01-02");
    expect(String(await kv.get(aiSkillKey("review")))).not.toContain("sk-test");
  } finally {
    stub.restore();
  }
});

test("runAiSkill：模型报错写进历史并记下日期，避免每 30 秒重试", async () => {
  const stub = stubChat(502, "上游挂了");
  try {
    const kv = createMemoryAiKv();
    const outcome = await runAiSkill(
      "pacing",
      { skillId: "pacing" },
      { kv, config: AI_CONFIG, now: new Date(2027, 0, 2, 8, 30), deps: depsOf() },
    );
    expect(outcome.ok).toBe(false);
    expect(outcome.text).toBe("");
    expect(outcome.err).toContain("502");
    const state = await loadAiSkillState("pacing", kv);
    expect(state.results.length).toBe(1);
    expect(state.results[0].err).toContain("502");
    expect(state.lastRunDate).toBe("2027-01-02");
  } finally {
    stub.restore();
  }
});

test("runAiSkill：空提示词回落到技能自带提示词，摘要取首行并截断", async () => {
  const stub = stubReply("结论");
  try {
    const kv = createMemoryAiKv();
    const outcome = await runAiSkill(
      "meta-comps",
      { skillId: "meta-comps" },
      { kv, config: AI_CONFIG, prompt: "   ", deps: depsOf() },
    );
    expect(outcome.ok).toBe(true);
    expect(outcome.result.prompt).toBe(skillOf("meta-comps").prompt);
    expect(outcome.result.summary).toBe("结论");

    expect(aiResultSummary("\n\n  第一行结论  \n第二行\n")).toBe("第一行结论");
    expect(aiResultSummary("   \n  ")).toBe("");
    const long = aiResultSummary("字".repeat(60));
    expect(Array.from(long).length).toBe(41);
    expect(long.endsWith("…")).toBe(true);
  } finally {
    stub.restore();
  }
});
