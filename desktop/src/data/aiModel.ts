import { signal, Storage } from "nsh";

export interface AiModelConfig {
  baseUrl: string;
  apiKey: string;
  model: string;
}

export interface AiModelTestResult {
  ok: boolean;
  message: string;
  reason: string;
}

export const AI_MODEL_CONFIG_KEY = "golden-cc.ai.model.config";

const AI_MODEL_TEST_TIMEOUT_MS = 15000;
const AI_MODEL_TEST_CLIP = 120;
const AI_MODEL_EMPTY: AiModelConfig = { baseUrl: "", apiKey: "", model: "" };

export const aiModelConfig = signal<AiModelConfig>(AI_MODEL_EMPTY);

function textOf(value: unknown): string {
  return typeof value === "string" ? value : "";
}

function parseAiModelConfig(raw: string | null): AiModelConfig {
  if (!raw) return AI_MODEL_EMPTY;
  try {
    const parsed = JSON.parse(raw) as Partial<AiModelConfig> | null;
    if (!parsed || typeof parsed !== "object") return AI_MODEL_EMPTY;
    return {
      baseUrl: textOf(parsed.baseUrl),
      apiKey: textOf(parsed.apiKey),
      model: textOf(parsed.model),
    };
  } catch {
    return AI_MODEL_EMPTY;
  }
}

function clipText(text: string, limit: number): string {
  const trimmed = text.trim();
  const chars = Array.from(trimmed);
  if (limit <= 0 || chars.length <= limit) return trimmed;
  return `${chars.slice(0, limit).join("")}…`;
}

function testResult(ok: boolean, reason: string): AiModelTestResult {
  if (ok) return { ok: true, message: "连接成功", reason: "" };
  return { ok: false, message: `连接失败：${reason}`, reason };
}

export function trimAiModelConfig(config: AiModelConfig): AiModelConfig {
  return {
    baseUrl: config.baseUrl.trim(),
    apiKey: config.apiKey.trim(),
    model: config.model.trim(),
  };
}

export function aiModelFilled(config: AiModelConfig): boolean {
  const next = trimAiModelConfig(config);
  return next.baseUrl !== "" && next.apiKey !== "" && next.model !== "";
}

export function aiModelsUrl(baseUrl: string): string {
  return `${baseUrl.trim().replace(/\/+$/, "")}/models`;
}

export async function loadAiModelConfig(): Promise<AiModelConfig> {
  let raw: string | null = null;
  try {
    raw = await Storage.getItem(AI_MODEL_CONFIG_KEY);
  } catch {
    raw = null;
  }
  const next = parseAiModelConfig(raw);
  aiModelConfig.set(next);
  return next;
}

export async function saveAiModelConfig(config: AiModelConfig): Promise<boolean> {
  const next = trimAiModelConfig(config);
  try {
    await Storage.setItem(AI_MODEL_CONFIG_KEY, JSON.stringify(next));
  } catch {
    return false;
  }
  aiModelConfig.set(next);
  return true;
}

export async function testAiModelConfig(config: AiModelConfig): Promise<AiModelTestResult> {
  const next = trimAiModelConfig(config);
  if (!aiModelFilled(next)) return testResult(false, "请先填写接口地址、API Key 和模型");
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), AI_MODEL_TEST_TIMEOUT_MS);
  try {
    const response = await fetch(aiModelsUrl(next.baseUrl), {
      method: "GET",
      headers: { Accept: "application/json", Authorization: `Bearer ${next.apiKey}` },
      signal: controller.signal,
    });
    let body = "";
    try {
      body = await response.text();
    } catch {
      body = "";
    }
    if (response.status < 200 || response.status > 299) {
      return testResult(false, `接口返回 ${response.status}：${clipText(body, AI_MODEL_TEST_CLIP)}`);
    }
    return testResult(true, "");
  } catch (error) {
    if (controller.signal.aborted) return testResult(false, "请求超时");
    const message = error instanceof Error ? error.message : String(error);
    return testResult(false, clipText(message, AI_MODEL_TEST_CLIP) || "网络错误");
  } finally {
    clearTimeout(timer);
  }
}

void loadAiModelConfig();
