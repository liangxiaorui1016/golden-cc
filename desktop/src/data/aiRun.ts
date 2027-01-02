import { signal, Storage } from "nsh";
import { AI_SKILLS, type AiSkill } from "./ai";
import { aiModelConfig, aiModelFilled, trimAiModelConfig, type AiModelConfig } from "./aiModel";
import { compEnoughSamples, type CompRankResult } from "./dataj";
import {
  activePlatform,
  platformAiSkills,
  platformCompDetail,
  platformCompPiece,
  platformCompRank,
  platformCompTrends,
  platformVersion,
  type Platform,
  type PlatformOutcome,
} from "./platform";
import { rankTrends, type CompTrendsResult, type TrendRow } from "./trends";
import type { CompDetail, CompEquipsPiece, CompHexesPiece, CompSummary } from "./types";

export const AI_SKILL_KEY_PREFIX = "golden-cc.ai.skill.";
export const AI_HISTORY_KEY_PREFIX = "golden-cc.ai.history.";
export const AI_RESULT_LIMIT = 5;
export const AI_CONTEXT_LIMIT = 6000;
export const AI_TREND_RANK_LIMIT = 12;
export const AI_CHAT_TIMEOUT = 120000;
export const AI_CHAT_ERROR_CHARS = 200;
export const AI_DEFAULT_SCHEDULE_TIME = "08:00";
export const AI_SCHEDULE_INTERVAL = 30000;
export const AI_SUMMARY_CHARS = 40;
export const AI_DATE_CHARS = 10;
export const AI_CONTEXT_PERCENT_DIGITS = 1;
export const AI_CONTEXT_PLACE_DIGITS = 2;
export const AI_SYSTEM_PROMPT =
  "你是金铲铲之战（金铲铲国服）的数据分析助手，只依据给定数据回答，用简洁中文、要点式输出。";
export const AI_NO_CONFIG_MESSAGE = "请先在设置页配置 AI 模型";
export const AI_DATA_NOTE = "\n\n以下是当前数据：\n";
export const AI_TRUNCATE_NOTE = "（数据过长，已按行截断。）";
export const AI_EMPTY_CONTEXT_MESSAGE = "没有读到可用的数据";
export const AI_EMPTY_MESSAGES_MESSAGE = "没有可以发送的内容";
export const AI_CHAT_TIMEOUT_MESSAGE = "模型接口请求超时";

export const AI_SKILL_COMP_IDS = ["equip-plan", "hex-plan", "pacing"] as const;

export interface AiChatMessage {
  role: string;
  content: string;
}

export interface AiContextInput {
  skillId: string;
  compId?: string;
  compName?: string;
  handText?: string;
  reviewText?: string;
}

export interface AiRunResult {
  at: string;
  model: string;
  text: string;
  err: string;
  summary: string;
  prompt: string;
}

export interface AiRunOutcome {
  ok: boolean;
  text: string;
  err: string;
  result: AiRunResult;
}

export interface AiSkillSchedule {
  enabled: boolean;
  hhmm: string;
}

export interface AiSkillDraft {
  compId?: string;
  compName?: string;
  input?: string;
}

export interface AiSkillState {
  prompt: string;
  scheduleOn: boolean;
  scheduleTime: string;
  lastRunDate: string;
  compId: string;
  compName: string;
  input: string;
  results: AiRunResult[];
}

export interface AiKv {
  get(key: string): Promise<string | null> | string | null;
  set(key: string, value: string): Promise<void> | void;
}

export interface AiChatOutcome {
  ok: boolean;
  text: string;
  err: string;
}

export interface AiContextDeps {
  compRank: (signal?: AbortSignal) => Promise<CompRankResult>;
  compTrends: (signal?: AbortSignal) => Promise<CompTrendsResult>;
  compDetail: (compId: string, gameVersion: string, signal?: AbortSignal) => Promise<CompDetail>;
  compEquips: (compId: string, gameVersion: string, signal?: AbortSignal) => Promise<CompEquipsPiece>;
  compHexes: (compId: string, gameVersion: string, signal?: AbortSignal) => Promise<CompHexesPiece>;
  version: (signal?: AbortSignal) => Promise<string>;
  platform: () => Platform;
}

export interface AiContextOptions {
  signal?: AbortSignal;
  deps?: Partial<AiContextDeps>;
}

export interface AiRunOptions extends AiContextOptions {
  config?: AiModelConfig;
  kv?: AiKv;
  prompt?: string;
  now?: Date;
}

export const aiSkillsVersion = signal(0);

export function touchAiSkills(): void {
  aiSkillsVersion.set(aiSkillsVersion() + 1);
}

function textOf(value: unknown): string {
  return typeof value === "string" ? value : "";
}

function numericOf(value: number | null | undefined): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function pad2(value: number): string {
  return value < 10 ? `0${value}` : String(value);
}

function clipText(text: string, limit: number): string {
  const trimmed = text.trim();
  const chars = Array.from(trimmed);
  if (limit <= 0 || chars.length <= limit) return trimmed;
  return `${chars.slice(0, limit).join("")}…`;
}

function scrubKey(text: string, key: string): string {
  if (key === "") return text;
  return text.split(key).join("***");
}

async function aiTry<T>(task: () => Promise<T>): Promise<T | null> {
  try {
    return await task();
  } catch {
    return null;
  }
}

async function storageGet(key: string): Promise<string | null> {
  try {
    const raw = await Storage.getItem(key);
    return typeof raw === "string" ? raw : null;
  } catch {
    return null;
  }
}

async function storageSet(key: string, value: string): Promise<void> {
  try {
    await Storage.setItem(key, value);
  } catch {
    return;
  }
}

const aiStorageKv: AiKv = { get: storageGet, set: storageSet };

export function createMemoryAiKv(initial: Record<string, string> = {}): AiKv {
  const items = new Map<string, string>(Object.entries(initial));
  return {
    get: (key) => items.get(key) ?? null,
    set: (key, value) => {
      items.set(key, value);
    },
  };
}

export function aiSkillKey(id: string): string {
  return `${AI_SKILL_KEY_PREFIX}${id}`;
}

export function aiHistoryKey(id: string): string {
  return `${AI_HISTORY_KEY_PREFIX}${id}`;
}

export function aiEmptySkillState(): AiSkillState {
  return {
    prompt: "",
    scheduleOn: false,
    scheduleTime: AI_DEFAULT_SCHEDULE_TIME,
    lastRunDate: "",
    compId: "",
    compName: "",
    input: "",
    results: [],
  };
}

export function aiScheduleTimeValid(text: string): boolean {
  const trimmed = text.trim();
  if (!/^\d{2}:\d{2}$/.test(trimmed)) return false;
  const hours = Number(trimmed.slice(0, 2));
  const minutes = Number(trimmed.slice(3));
  return hours >= 0 && hours <= 23 && minutes >= 0 && minutes <= 59;
}

export function aiScheduleTimeText(text: string): string {
  const trimmed = text.trim();
  return aiScheduleTimeValid(trimmed) ? trimmed : AI_DEFAULT_SCHEDULE_TIME;
}

function runResultOf(raw: unknown): AiRunResult {
  const record = (raw && typeof raw === "object" ? raw : {}) as Record<string, unknown>;
  return {
    at: textOf(record["at"]),
    model: textOf(record["model"]),
    text: textOf(record["text"]),
    err: textOf(record["err"]),
    summary: textOf(record["summary"]),
    prompt: textOf(record["prompt"]),
  };
}

export function aiNormalizeSkillState(state: Partial<AiSkillState> | null | undefined): AiSkillState {
  const source = state ?? {};
  const results = Array.isArray(source.results)
    ? source.results.map(runResultOf).slice(0, AI_RESULT_LIMIT)
    : [];
  return {
    prompt: textOf(source.prompt),
    scheduleOn: source.scheduleOn === true,
    scheduleTime: aiScheduleTimeText(textOf(source.scheduleTime)),
    lastRunDate: textOf(source.lastRunDate),
    compId: textOf(source.compId),
    compName: textOf(source.compName),
    input: textOf(source.input),
    results,
  };
}

function parseJson(raw: string | null): unknown {
  if (!raw) return null;
  try {
    return JSON.parse(raw) as unknown;
  } catch {
    return null;
  }
}

export async function loadAiSkillState(id: string, kv: AiKv = aiStorageKv): Promise<AiSkillState> {
  const stored = parseJson(await kv.get(aiSkillKey(id)));
  const base = stored && typeof stored === "object"
    ? aiNormalizeSkillState(stored as Partial<AiSkillState>)
    : aiEmptySkillState();
  const history = parseJson(await kv.get(aiHistoryKey(id)));
  if (Array.isArray(history)) base.results = history.map(runResultOf).slice(0, AI_RESULT_LIMIT);
  return base;
}

export async function saveAiSkillState(
  id: string,
  state: AiSkillState,
  kv: AiKv = aiStorageKv,
): Promise<boolean> {
  const next = aiNormalizeSkillState(state);
  const stored = {
    prompt: next.prompt,
    scheduleOn: next.scheduleOn,
    scheduleTime: next.scheduleTime,
    lastRunDate: next.lastRunDate,
    compId: next.compId,
    compName: next.compName,
    input: next.input,
  };
  try {
    await kv.set(aiSkillKey(id), JSON.stringify(stored));
    await kv.set(aiHistoryKey(id), JSON.stringify(next.results));
  } catch {
    return false;
  }
  touchAiSkills();
  return true;
}

export function aiSkillById(id: string): AiSkill | null {
  for (const skill of platformAiSkills()) {
    if (skill.id === id) return skill;
  }
  for (const skill of AI_SKILLS) {
    if (skill.id === id) return skill;
  }
  return null;
}

function aiFallbackSkill(id: string): AiSkill {
  return { id, name: id, summary: "", prompt: "", art: { kind: "hero", name: "" } };
}

export function aiSkillPrompt(skill: AiSkill, state: AiSkillState): string {
  if (state.prompt.trim() === "") return skill.prompt;
  return state.prompt;
}

export async function saveAiSkillPrompt(
  id: string,
  prompt: string,
  kv: AiKv = aiStorageKv,
): Promise<boolean> {
  const state = await loadAiSkillState(id, kv);
  state.prompt = prompt.trim();
  return saveAiSkillState(id, state, kv);
}

export async function resetAiSkillPrompt(id: string, kv: AiKv = aiStorageKv): Promise<boolean> {
  return saveAiSkillPrompt(id, "", kv);
}

export function aiSkillSchedule(state: AiSkillState): AiSkillSchedule {
  return { enabled: state.scheduleOn === true, hhmm: aiScheduleTimeText(state.scheduleTime) };
}

export async function saveAiSkillSchedule(
  id: string,
  schedule: AiSkillSchedule,
  kv: AiKv = aiStorageKv,
): Promise<boolean> {
  const state = await loadAiSkillState(id, kv);
  state.scheduleOn = schedule.enabled === true;
  state.scheduleTime = aiScheduleTimeText(schedule.hhmm);
  return saveAiSkillState(id, state, kv);
}

export async function saveAiSkillDraft(
  id: string,
  draft: AiSkillDraft,
  kv: AiKv = aiStorageKv,
): Promise<boolean> {
  const state = await loadAiSkillState(id, kv);
  if (draft.compId !== undefined) state.compId = draft.compId;
  if (draft.compName !== undefined) state.compName = draft.compName;
  if (draft.input !== undefined) state.input = draft.input;
  return saveAiSkillState(id, state, kv);
}

export async function recordAiResult(
  id: string,
  result: AiRunResult,
  kv: AiKv = aiStorageKv,
): Promise<AiSkillState> {
  const state = await loadAiSkillState(id, kv);
  state.results = [result, ...state.results].slice(0, AI_RESULT_LIMIT);
  if (result.at.length >= AI_DATE_CHARS) state.lastRunDate = result.at.slice(0, AI_DATE_CHARS);
  await saveAiSkillState(id, state, kv);
  return state;
}

export function aiResultSummary(text: string): string {
  for (const line of text.split("\n")) {
    const trimmed = line.trim();
    if (trimmed === "") continue;
    const chars = Array.from(trimmed);
    if (chars.length > AI_SUMMARY_CHARS) return `${chars.slice(0, AI_SUMMARY_CHARS).join("")}…`;
    return trimmed;
  }
  return "";
}

export function aiRunStamp(now: Date): string {
  const date = `${now.getFullYear()}-${pad2(now.getMonth() + 1)}-${pad2(now.getDate())}`;
  return `${date} ${pad2(now.getHours())}:${pad2(now.getMinutes())}`;
}

export function aiDateStamp(now: Date): string {
  return `${now.getFullYear()}-${pad2(now.getMonth() + 1)}-${pad2(now.getDate())}`;
}

export function aiScheduleMinutes(now: Date): number {
  return now.getHours() * 60 + now.getMinutes();
}

function minutesOfDay(text: string): number | null {
  if (!aiScheduleTimeValid(text)) return null;
  const trimmed = text.trim();
  return Number(trimmed.slice(0, 2)) * 60 + Number(trimmed.slice(3));
}

export function dueAiSkills(
  now: Date,
  states: Record<string, AiSkillState>,
  ids?: readonly string[],
): string[] {
  const ordered = [...(ids ?? Object.keys(states))].sort();
  const today = aiDateStamp(now);
  const current = aiScheduleMinutes(now);
  const due: string[] = [];
  for (const id of ordered) {
    const state = states[id];
    if (!state || state.scheduleOn !== true) continue;
    const scheduled = minutesOfDay(state.scheduleTime) ?? minutesOfDay(AI_DEFAULT_SCHEDULE_TIME) ?? 0;
    if (current < scheduled) continue;
    if (state.lastRunDate === today) continue;
    due.push(id);
  }
  return due;
}

export async function aiSkillStates(
  kv: AiKv = aiStorageKv,
  skills: readonly AiSkill[] = platformAiSkills(),
): Promise<Record<string, AiSkillState>> {
  const states: Record<string, AiSkillState> = {};
  for (const skill of skills) {
    states[skill.id] = await loadAiSkillState(skill.id, kv);
  }
  return states;
}

export async function dueAiSkillsNow(
  now: Date,
  kv: AiKv = aiStorageKv,
): Promise<string[]> {
  const skills = platformAiSkills();
  const states = await aiSkillStates(kv, skills);
  return dueAiSkills(now, states, skills.map((skill) => skill.id));
}

export function aiSkillInput(skill: AiSkill, state: AiSkillState): AiContextInput {
  const input: AiContextInput = { skillId: skill.id };
  if ((AI_SKILL_COMP_IDS as readonly string[]).includes(skill.id)) {
    input.compId = state.compId;
    input.compName = state.compName;
    return input;
  }
  if (skill.id === "reverse-comp") {
    input.handText = state.input;
    return input;
  }
  if (skill.id === "review") {
    input.reviewText = state.input;
  }
  return input;
}

export function aiPercentText(value: number | null | undefined, digits: number): string {
  const number = numericOf(value);
  if (number === null) return "—";
  return `${number.toFixed(digits)}%`;
}

export function aiPickText(value: number | null | undefined, target: Platform = activePlatform()): string {
  const number = numericOf(value);
  if (number === null) return "—";
  if (target === "tft") return `${number.toFixed(AI_CONTEXT_PERCENT_DIGITS)}%`;
  return `${number.toFixed(AI_CONTEXT_PLACE_DIGITS)}/8`;
}

export function aiNumberText(value: number | null | undefined, digits: number): string {
  const number = numericOf(value);
  if (number === null) return "—";
  return number.toFixed(digits);
}

export function aiCountText(value: number | null | undefined): string {
  const number = numericOf(value);
  if (number === null) return "—";
  return number.toFixed(0);
}

function aiDeltaText(row: TrendRow | null | undefined, percent: boolean, digits: number): string {
  if (!row || row.hasDelta !== true) return "—";
  const value = numericOf(row.delta);
  if (value === null) return "—";
  let text = value.toFixed(digits);
  if (value > 0) text = `+${text}`;
  if (percent) text = `${text}%`;
  return text;
}

export function aiRankOrder(comps: readonly CompSummary[]): CompSummary[] {
  const kept = comps.filter((comp) => compEnoughSamples(comp));
  return kept.sort((left, right) => {
    const leftPlace = numericOf(left.avgPlacement);
    const rightPlace = numericOf(right.avgPlacement);
    const leftValid = leftPlace !== null;
    const rightValid = rightPlace !== null;
    if (leftValid !== rightValid) return leftValid ? -1 : 1;
    if (leftValid && rightValid && leftPlace !== rightPlace) return leftPlace - rightPlace;
    const leftTop4 = numericOf(left.top4Rate);
    const rightTop4 = numericOf(right.top4Rate);
    if (leftTop4 !== null && rightTop4 !== null && leftTop4 !== rightTop4) return rightTop4 - leftTop4;
    if (left.name === right.name) return 0;
    return left.name < right.name ? -1 : 1;
  });
}

function aiCompStatLine(comp: CompSummary, target: Platform): string {
  return [
    `场均排名 ${aiNumberText(comp.avgPlacement, AI_CONTEXT_PLACE_DIGITS)}`,
    `前四率 ${aiPercentText(comp.top4Rate, AI_CONTEXT_PERCENT_DIGITS)}`,
    `登顶率 ${aiPercentText(comp.topRate, AI_CONTEXT_PERCENT_DIGITS)}`,
    `出场率 ${aiPickText(comp.pickRate, target)}`,
    `场次 ${aiCountText(comp.sampleCount)}`,
  ].join(" | ");
}

export function aiCompRankLines(
  comps: readonly CompSummary[],
  target: Platform = activePlatform(),
): string[] {
  const ordered = aiRankOrder(comps);
  if (ordered.length === 0) return ["暂无阵容排行数据。"];
  const lines = [`共 ${ordered.length} 套阵容，按场均排名从强到弱：`];
  ordered.forEach((comp, index) => {
    lines.push(`${index + 1}. ${comp.name} | ${aiCompStatLine(comp, target)}`);
  });
  return lines;
}

export function aiTrendLines(
  result: CompTrendsResult,
  target: Platform = activePlatform(),
): string[] {
  const top4 = rankTrends(result, "top4", target);
  if (top4.length === 0) return ["暂无趋势数据。"];
  const pick = new Map(rankTrends(result, "pick", target).map((row) => [row.comp.compId, row]));
  const place = new Map(rankTrends(result, "place", target).map((row) => [row.comp.compId, row]));
  const lines = ["每套阵容：近 3 天对比前 3 天，正数表示变好。"];
  const pickPercent = target === "tft";
  const pickDigits = pickPercent ? AI_CONTEXT_PERCENT_DIGITS : AI_CONTEXT_PLACE_DIGITS;
  for (const row of top4.slice(0, AI_TREND_RANK_LIMIT)) {
    lines.push(
      `${row.comp.name} | 前四率Δ ${aiDeltaText(row, true, AI_CONTEXT_PERCENT_DIGITS)} | 出场率Δ ${aiDeltaText(pick.get(row.comp.compId), pickPercent, pickDigits)} | 场均排名Δ ${aiDeltaText(place.get(row.comp.compId), false, AI_CONTEXT_PLACE_DIGITS)}`,
    );
  }
  return lines;
}

export function aiHandLines(
  handText: string,
  comps: readonly CompSummary[],
  target: Platform = activePlatform(),
): string[] {
  const text = handText.trim();
  const lines = ["", "## 我的手牌", text];
  if (text === "") {
    lines.push("（我还没有填写手牌。）");
    return lines;
  }
  const matched: string[] = [];
  for (const comp of aiRankOrder(comps)) {
    const hits: string[] = [];
    for (const hero of comp.heroes ?? []) {
      if (hero.heroName !== "" && text.includes(hero.heroName)) hits.push(hero.heroName);
    }
    if (hits.length === 0) continue;
    matched.push(
      `${comp.name} | 命中英雄：${hits.join("、")} | 前四率 ${aiPercentText(comp.top4Rate, AI_CONTEXT_PERCENT_DIGITS)} | 场均排名 ${aiNumberText(comp.avgPlacement, AI_CONTEXT_PLACE_DIGITS)}`,
    );
  }
  if (matched.length === 0) {
    lines.push("", "## 手牌命中的阵容", "当前阵容排行里没有匹配到手牌英雄的阵容。");
    return lines;
  }
  lines.push("", "## 手牌命中的阵容", ...matched);
  return lines;
}

export function aiTruncateContext(lines: readonly string[], limit: number = AI_CONTEXT_LIMIT): string {
  let total = 0;
  const kept: string[] = [];
  for (const line of lines) {
    const size = Array.from(line).length + 1;
    if (limit > 0 && total + size > limit) {
      kept.push(AI_TRUNCATE_NOTE);
      break;
    }
    total += size;
    kept.push(line);
  }
  return kept.join("\n");
}

function aiHeroLines(detail: CompDetail): string[] {
  const labels: string[] = [];
  for (const hero of detail.heroes ?? []) {
    if (hero.heroName === "") continue;
    let label = hero.heroName;
    const price = numericOf(hero.price);
    if (price !== null) label += `(${price.toFixed(0)}费)`;
    if (hero.isCarry === true) label += "[主C]";
    else if (hero.isSubCarry === true) label += "[副C]";
    labels.push(label);
  }
  if (labels.length === 0) return [];
  return [`英雄：${labels.join("、")}`];
}

function aiFindComp(comps: readonly CompSummary[], input: AiContextInput): CompSummary | null {
  const compId = (input.compId ?? "").trim();
  const compName = (input.compName ?? "").trim();
  if (compId !== "") {
    for (const comp of comps) {
      if (String(comp.compId) === compId) return comp;
    }
  }
  if (compName !== "") {
    for (const comp of comps) {
      if (comp.name === compName) return comp;
    }
  }
  return null;
}

async function aiCompDetailLines(
  comp: CompSummary,
  version: string,
  deps: AiContextDeps,
  target: Platform,
  signal?: AbortSignal,
): Promise<string[]> {
  const lines: string[] = ["", `## 分析阵容：${comp.name}`, aiCompStatLine(comp, target)];
  const detail = await aiTry(() => deps.compDetail(comp.compId, version, signal));
  if (!detail) {
    lines.push("这套阵容的详情读取失败。");
    return lines;
  }
  lines.push(...aiHeroLines(detail));
  const traits = (detail.traits ?? []).map((trait) => trait.name).filter((name) => name !== "");
  if (traits.length > 0) lines.push(`羁绊：${traits.join("、")}`);
  const desc = textOf(detail.desc).replace(/\s+/g, " ").trim();
  if (desc !== "") lines.push(`说明：${desc}`);
  const equips = await aiTry(() => deps.compEquips(comp.compId, version, signal));
  const equipItems = equips?.equips ?? [];
  if (equipItems.length > 0) {
    lines.push("", "## 携带装备统计");
    for (const item of equipItems) {
      lines.push(
        `${item.name} | 阵内占比 ${aiPercentText(item.playRate, AI_CONTEXT_PLACE_DIGITS)} | 前四率 ${aiPercentText(item.top4Rate, AI_CONTEXT_PERCENT_DIGITS)} | 场均排名 ${aiNumberText(item.avgPlacement, AI_CONTEXT_PLACE_DIGITS)}`,
      );
    }
  }
  const hexes = await aiTry(() => deps.compHexes(comp.compId, version, signal));
  const hexItems = hexes?.hexes ?? [];
  if (hexItems.length > 0) {
    lines.push("", "## 海克斯统计");
    for (const item of hexItems) {
      const rounds = Array.isArray(item.rounds) ? item.rounds : [];
      const label = rounds.length > 0 ? `${item.name}(${rounds.join("/")})` : item.name;
      lines.push(
        `${label} | 阵内占比 ${aiPercentText(item.playRate, AI_CONTEXT_PLACE_DIGITS)} | 前四率 ${aiPercentText(item.top4Rate, AI_CONTEXT_PERCENT_DIGITS)} | 场均排名 ${aiNumberText(item.avgPlacement, AI_CONTEXT_PLACE_DIGITS)}`,
      );
    }
  }
  return lines;
}

function unwrap<T>(outcome: PlatformOutcome<T>): T {
  if (!outcome.supported) throw new Error(outcome.reason);
  return outcome.data;
}

const defaultContextDeps: AiContextDeps = {
  compRank: async (signal) => unwrap(await platformCompRank(signal, false)),
  compTrends: async (signal) => unwrap(await platformCompTrends(signal, false)),
  compDetail: async (compId, gameVersion, signal) =>
    unwrap(await platformCompDetail(compId, gameVersion, signal, false)),
  compEquips: async (compId, gameVersion, signal) =>
    unwrap(await platformCompPiece(compId, "equips", gameVersion, signal, false)),
  compHexes: async (compId, gameVersion, signal) =>
    unwrap(await platformCompPiece(compId, "hexes", gameVersion, signal, false)),
  version: async (signal) => unwrap(await platformVersion(signal)),
  platform: () => activePlatform(),
};

export async function buildAiContext(
  input: AiContextInput,
  options: AiContextOptions = {},
): Promise<string> {
  const deps: AiContextDeps = { ...defaultContextDeps, ...(options.deps ?? {}) };
  const signal = options.signal;
  const target = deps.platform();
  const lines: string[] = [];
  let rank: CompRankResult = { setId: 0, gameVersion: "", comps: [] };
  let rankFailed = false;
  try {
    rank = await deps.compRank(signal);
  } catch {
    rankFailed = true;
  }
  let version = rank.gameVersion ?? "";
  if (version === "") {
    const resolved = await aiTry(() => deps.version(signal));
    version = resolved ?? "";
  }
  if (version !== "") lines.push(`当前版本：${version}`);
  if (rankFailed) {
    lines.push("阵容排行读取失败。");
  } else {
    lines.push("", "## 阵容排行", ...aiCompRankLines(rank.comps ?? [], target));
  }
  const trends = await aiTry(() => deps.compTrends(signal));
  lines.push("", "## 近 3 天对比前 3 天");
  if (trends) lines.push(...aiTrendLines(trends, target));
  else lines.push("趋势数据读取失败。");
  const skillId = input.skillId ?? "";
  if ((AI_SKILL_COMP_IDS as readonly string[]).includes(skillId)) {
    const comp = aiFindComp(rank.comps ?? [], input);
    if (comp) {
      lines.push(...(await aiCompDetailLines(comp, version, deps, target, signal)));
    } else if ((input.compName ?? "").trim() !== "") {
      lines.push("", `## 分析阵容：${input.compName}`, "没有在阵容排行里找到这套阵容。");
    }
  } else if (skillId === "reverse-comp") {
    lines.push(...aiHandLines(input.handText ?? "", rank.comps ?? [], target));
  } else if (skillId === "review") {
    const reviewText = (input.reviewText ?? "").trim();
    lines.push("", "## 我的最近战绩", reviewText);
    if (reviewText === "") lines.push("（我还没有填写战绩。）");
  }
  const text = aiTruncateContext(lines, AI_CONTEXT_LIMIT);
  if (text.trim() === "") throw new Error(AI_EMPTY_CONTEXT_MESSAGE);
  return text;
}

export function aiChatUrl(baseUrl: string): string {
  return `${baseUrl.trim().replace(/\/+$/, "")}/chat/completions`;
}

function aiChatError(text: string, apiKey: string): string {
  return clipText(scrubKey(text, apiKey), AI_CHAT_ERROR_CHARS);
}

async function readBody(response: Response): Promise<string> {
  try {
    return await response.text();
  } catch {
    return "";
  }
}

function parseReply(body: string): { ok: boolean; value: unknown } {
  try {
    return { ok: true, value: JSON.parse(body) as unknown };
  } catch {
    return { ok: false, value: null };
  }
}

function replyTextOf(payload: unknown): string | null {
  if (!payload || typeof payload !== "object") return null;
  const choices = (payload as Record<string, unknown>)["choices"];
  if (!Array.isArray(choices) || choices.length === 0) return null;
  const first = choices[0];
  if (!first || typeof first !== "object") return null;
  const message = (first as Record<string, unknown>)["message"];
  if (!message || typeof message !== "object") return "";
  return textOf((message as Record<string, unknown>)["content"]);
}

export async function chatAiModel(
  messages: readonly AiChatMessage[],
  config: AiModelConfig,
  options: { signal?: AbortSignal } = {},
): Promise<AiChatOutcome> {
  const next = trimAiModelConfig(config);
  if (next.baseUrl === "" || next.model === "") {
    return { ok: false, text: "", err: AI_NO_CONFIG_MESSAGE };
  }
  if (messages.length === 0) return { ok: false, text: "", err: AI_EMPTY_MESSAGES_MESSAGE };
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), AI_CHAT_TIMEOUT);
  const external = options.signal;
  const abort = () => controller.abort();
  external?.addEventListener("abort", abort, { once: true });
  try {
    const response = await fetch(aiChatUrl(next.baseUrl), {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
        Authorization: `Bearer ${next.apiKey}`,
      },
      body: JSON.stringify({
        model: next.model,
        messages: messages.map((message) => ({ role: message.role, content: message.content })),
        stream: false,
      }),
      signal: controller.signal,
    });
    const body = await readBody(response);
    if (response.status < 200 || response.status > 299) {
      return {
        ok: false,
        text: "",
        err: `模型接口返回 ${response.status}：${aiChatError(body, next.apiKey)}`,
      };
    }
    const parsed = parseReply(body);
    if (!parsed.ok) {
      return {
        ok: false,
        text: "",
        err: `模型接口返回了无法解析的内容：${aiChatError(body, next.apiKey)}`,
      };
    }
    const content = replyTextOf(parsed.value);
    if (content === null) return { ok: false, text: "", err: "模型没有返回内容，请检查模型名称" };
    const text = content.trim();
    if (text === "") return { ok: false, text: "", err: "模型返回了空内容，请稍后再试" };
    return { ok: true, text, err: "" };
  } catch (error) {
    if (controller.signal.aborted) return { ok: false, text: "", err: AI_CHAT_TIMEOUT_MESSAGE };
    const message = error instanceof Error ? error.message : String(error);
    const clipped = clipText(scrubKey(message, next.apiKey), AI_CHAT_ERROR_CHARS) || "网络错误";
    return { ok: false, text: "", err: `模型接口请求失败：${clipped}` };
  } finally {
    clearTimeout(timer);
    external?.removeEventListener("abort", abort);
  }
}

function resolvePrompt(skill: AiSkill, state: AiSkillState, override?: string): string {
  const source = override === undefined ? aiSkillPrompt(skill, state) : override;
  const trimmed = source.trim();
  return trimmed === "" ? skill.prompt : trimmed;
}

export async function runAiSkill(
  id: string,
  input: AiContextInput,
  options: AiRunOptions = {},
): Promise<AiRunOutcome> {
  const skill = aiSkillById(id) ?? aiFallbackSkill(id);
  const kv = options.kv ?? aiStorageKv;
  const now = options.now ?? new Date();
  const state = await loadAiSkillState(id, kv);
  const config = trimAiModelConfig(options.config ?? aiModelConfig());
  const result: AiRunResult = {
    at: aiRunStamp(now),
    model: config.model,
    text: "",
    err: "",
    summary: "",
    prompt: resolvePrompt(skill, state, options.prompt),
  };
  if (!aiModelFilled(config)) {
    result.err = AI_NO_CONFIG_MESSAGE;
    return { ok: false, text: "", err: result.err, result };
  }
  const contextText = await aiTry(() =>
    buildAiContext({ ...input, skillId: input.skillId || id }, { signal: options.signal, deps: options.deps }),
  );
  const messages: AiChatMessage[] = [
    { role: "system", content: AI_SYSTEM_PROMPT },
    { role: "user", content: `${result.prompt}${AI_DATA_NOTE}${contextText ?? ""}` },
  ];
  const chat = await chatAiModel(messages, config, { signal: options.signal });
  if (chat.ok) {
    result.text = chat.text;
    result.summary = aiResultSummary(chat.text);
  } else {
    result.err = chat.err;
  }
  await recordAiResult(id, result, kv);
  return { ok: result.err === "", text: result.text, err: result.err, result };
}

const aiRunning = new Set<string>();

export function aiSkillBusy(id: string): boolean {
  return aiRunning.has(id);
}

export async function runDueAiSkills(
  now: Date,
  options: AiRunOptions = {},
): Promise<AiRunOutcome[]> {
  const kv = options.kv ?? aiStorageKv;
  const skills = platformAiSkills();
  const states = await aiSkillStates(kv, skills);
  const due = dueAiSkills(now, states, skills.map((skill) => skill.id));
  const outcomes: AiRunOutcome[] = [];
  for (const id of due) {
    const skill = aiSkillById(id);
    if (!skill || aiRunning.has(id)) continue;
    aiRunning.add(id);
    try {
      const state = states[id] ?? aiEmptySkillState();
      outcomes.push(
        await runAiSkill(id, aiSkillInput(skill, state), { ...options, kv, now, prompt: state.prompt }),
      );
    } finally {
      aiRunning.delete(id);
    }
  }
  return outcomes;
}

export function startAiSkillScheduler(options: AiRunOptions = {}): () => void {
  const timer = setInterval(() => {
    void runDueAiSkills(new Date(), options);
  }, AI_SCHEDULE_INTERVAL);
  return () => clearInterval(timer);
}
