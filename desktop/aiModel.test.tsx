import { expect, test } from "nsh/test";
import { aiModelFilled, aiModelsUrl, testAiModelConfig } from "./src/data/aiModel";

interface FetchCall {
  url: string;
  method: string;
  headers: Record<string, string>;
}

function stubFetch(status: number, body: string): { calls: FetchCall[]; restore: () => void } {
  const calls: FetchCall[] = [];
  const realFetch = fetch;
  globalThis.fetch = (async (input: string | URL | Request, init?: RequestInit) => {
    const url = typeof input === "string" ? input : input instanceof URL ? input.toString() : input.url;
    calls.push({
      url,
      method: String(init?.method ?? "GET"),
      headers: { ...((init?.headers ?? {}) as Record<string, string>) },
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

test("AI 模型：接口地址拼 /models，去空格与末尾斜杠", () => {
  expect(aiModelsUrl("https://api.openai.com/v1")).toBe("https://api.openai.com/v1/models");
  expect(aiModelsUrl("https://api.openai.com/v1/")).toBe("https://api.openai.com/v1/models");
  expect(aiModelsUrl(" https://api.openai.com/v1/// ")).toBe("https://api.openai.com/v1/models");
  expect(aiModelsUrl("http://127.0.0.1:3425/v1")).toBe("http://127.0.0.1:3425/v1/models");
});

test("AI 模型：接口地址、API Key、模型都填才算已配置", () => {
  expect(aiModelFilled({ baseUrl: "https://a.test/v1", apiKey: "sk-test", model: "deepseek-chat" })).toBe(true);
  expect(aiModelFilled({ baseUrl: " https://a.test/v1 ", apiKey: " sk-test ", model: " deepseek-chat " })).toBe(true);
  expect(aiModelFilled({ baseUrl: "", apiKey: "sk-test", model: "deepseek-chat" })).toBe(false);
  expect(aiModelFilled({ baseUrl: "https://a.test/v1", apiKey: " ", model: "deepseek-chat" })).toBe(false);
  expect(aiModelFilled({ baseUrl: "https://a.test/v1", apiKey: "sk-test", model: "" })).toBe(false);
  expect(aiModelFilled({ baseUrl: " ", apiKey: " ", model: " " })).toBe(false);
});

test("AI 模型测试：GET {接口地址}/models 带 Bearer 鉴权，成功返回连接成功", async () => {
  const stub = stubFetch(200, JSON.stringify({ object: "list", data: [{ id: "deepseek-chat" }] }));
  try {
    const result = await testAiModelConfig({
      baseUrl: " https://api.example.test/v1/ ",
      apiKey: " sk-test ",
      model: "deepseek-chat",
    });
    expect(result.ok).toBe(true);
    expect(result.message).toBe("连接成功");
    expect(result.reason).toBe("");
    expect(stub.calls).toHaveLength(1);
    expect(stub.calls[0].url).toBe("https://api.example.test/v1/models");
    expect(stub.calls[0].method).toBe("GET");
    expect(stub.calls[0].headers["Authorization"]).toBe("Bearer sk-test");
    expect(stub.calls[0].headers["Accept"]).toBe("application/json");
  } finally {
    stub.restore();
  }
});

test("AI 模型测试：接口非 2xx 报状态码与截断后的响应体，不回传 API Key", async () => {
  const body = "服务炸了".repeat(80);
  const stub = stubFetch(500, body);
  try {
    const result = await testAiModelConfig({
      baseUrl: "https://api.example.test/v1",
      apiKey: "sk-test",
      model: "deepseek-chat",
    });
    expect(result.ok).toBe(false);
    expect(result.message.startsWith("连接失败：接口返回 500：")).toBe(true);
    expect(result.message).toContain("…");
    expect(result.message.length).toBeLessThan(200);
    expect(result.message).not.toContain("sk-test");
    expect(result.reason.startsWith("接口返回 500：")).toBe(true);
  } finally {
    stub.restore();
  }
});

test("AI 模型测试：三项没填全不发请求，提示先填写", async () => {
  const stub = stubFetch(200, "{}");
  try {
    for (const config of [
      { baseUrl: "", apiKey: "sk-test", model: "deepseek-chat" },
      { baseUrl: "https://api.example.test/v1", apiKey: "", model: "deepseek-chat" },
      { baseUrl: "https://api.example.test/v1", apiKey: "sk-test", model: "" },
      { baseUrl: " ", apiKey: " ", model: " " },
    ]) {
      const result = await testAiModelConfig(config);
      expect(result.ok).toBe(false);
      expect(result.message).toBe("连接失败：请先填写接口地址、API Key 和模型");
    }
    expect(stub.calls).toHaveLength(0);
  } finally {
    stub.restore();
  }
});

test("AI 模型测试：请求失败给出连接失败提示", async () => {
  const realFetch = fetch;
  globalThis.fetch = (async () => {
    throw new Error("网络不可达");
  }) as typeof fetch;
  try {
    const result = await testAiModelConfig({
      baseUrl: "https://api.example.test/v1",
      apiKey: "sk-test",
      model: "deepseek-chat",
    });
    expect(result.ok).toBe(false);
    expect(result.message).toBe("连接失败：网络不可达");
  } finally {
    globalThis.fetch = realFetch;
  }
});
