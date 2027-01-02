import { expect, open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";

const NOTE = "跟随系统时随 Windows 的浅色或深色设置自动切换，另外两项立即生效并记在本机。";

const AI_CONFIG_KEY = "golden-cc.ai.model.config";
const AI_BASE = "https://ai.example.test/v1";
const AI_DOWN = "https://ai-down.example.test/v1";
const AI_KEY = "sk-local-test";
const AI_MODEL = "deepseek-chat";
const AI_MISSING = "连接失败：请先填写接口地址、API Key 和模型";
const AI_DOWN_TEXT = "连接失败：接口返回 500：服务炸了";

const aiOptions = {
  ...openOptions,
  network: {
    ...openOptions.network,
    [`GET ${AI_BASE}/models`]: { body: { object: "list", data: [{ id: AI_MODEL }] }, delay: 400 },
    [`GET ${AI_DOWN}/models`]: { status: 500, body: "服务炸了" },
  },
};

async function openSettings(options: Parameters<typeof open>[1]) {
  const app = await open("./App.tsx", options);
  await app.waitFor("琴女17");
  await app.press("role:button[设置]");
  await app.waitFor("外观");
  return app;
}

async function openAiSettings(options: Parameters<typeof open>[1]) {
  const app = await openSettings(options);
  await app.waitFor("AI 模型");
  return app;
}

async function fillAiModel(app: Awaited<ReturnType<typeof open>>, baseUrl: string) {
  await app.type("label:接口地址", baseUrl);
  await app.type("label:API Key", AI_KEY);
  await app.type("label:模型", AI_MODEL);
}

test("设置：外观三选一立即生效并写入本机", async () => {
  const app = await openSettings(openOptions);
  const textColor = () => app.spanStyle(`text:${NOTE}`).color;
  const light = textColor();

  await app.press("label:深色");
  await app.waitUntil(() => textColor() !== light);
  const dark = textColor();
  await app.waitUntil(() => app.storage().appearance === "dark");

  await app.press("label:浅色");
  await app.waitUntil(() => textColor() === light);
  await app.waitUntil(() => app.storage().appearance === "light");

  await app.press("label:深色");
  await app.waitUntil(() => textColor() === dark);

  await app.press("label:跟随系统");
  await app.waitUntil(() => !("appearance" in app.storage()));
  await app.waitUntil(() => textColor() === light);
});

test("设置：跟随系统时随系统外观切换", async () => {
  const app = await openSettings(openOptions);
  const textColor = () => app.spanStyle(`text:${NOTE}`).color;
  const light = textColor();

  await app.press("label:深色");
  await app.waitUntil(() => textColor() !== light);
  const dark = textColor();

  await app.press("label:跟随系统");
  await app.waitUntil(() => textColor() === light);

  await app.setColorScheme("dark");
  await app.waitUntil(() => textColor() === dark);

  await app.setColorScheme("light");
  await app.waitUntil(() => textColor() === light);
});

test("设置：重新打开后恢复上次选的外观", async () => {
  const first = await openSettings(openOptions);
  await first.press("label:深色");
  await first.waitUntil(() => first.storage().appearance === "dark");
  const dark = first.spanStyle(`text:${NOTE}`).color;
  const saved = first.storage();
  first.dispose();

  const app = await open("./App.tsx", { ...openOptions, storage: saved });
  await app.waitFor("琴女17");
  await app.press("role:button[设置]");
  await app.waitFor("外观");
  await app.waitUntil(() => app.spanStyle(`text:${NOTE}`).color === dark);
});

test("设置：AI 模型保存后重开仍在", async () => {
  const first = await openAiSettings(aiOptions);
  await first.waitFor("未配置");
  await fillAiModel(first, AI_BASE);
  expect(first.value("label:接口地址")).toBe(AI_BASE);
  expect(first.value("label:API Key")).toBe(AI_KEY);
  expect(first.value("label:模型")).toBe(AI_MODEL);

  await first.press("role:button[保存]");
  await first.waitFor("已保存");
  await first.waitFor("已配置");
  await first.waitUntil(() => first.storage()[AI_CONFIG_KEY] !== undefined);
  const saved = first.storage();
  expect(JSON.parse(saved[AI_CONFIG_KEY] ?? "{}")).toEqual({ baseUrl: AI_BASE, apiKey: AI_KEY, model: AI_MODEL });
  first.dispose();

  const app = await openAiSettings({ ...aiOptions, storage: saved });
  await app.waitFor("已配置");
  expect(app.value("label:接口地址")).toBe(AI_BASE);
  expect(app.value("label:API Key")).toBe(AI_KEY);
  expect(app.value("label:模型")).toBe(AI_MODEL);
  expect(app.texts().join(" ")).not.toContain(AI_KEY);
});

test("设置：测试按钮用当前输入探连通性，成功与失败都有提示", async () => {
  const app = await openAiSettings(aiOptions);

  await app.press("role:button[测试]");
  await app.waitFor(AI_MISSING);

  await fillAiModel(app, `${AI_BASE}/`);
  await app.press("role:button[测试]");
  expect(app.enabled("role:button[测试]")).toBe(false);
  expect(app.shows("测试中…")).toBe(true);
  await app.waitFor("连接成功");
  await app.waitUntil(() => app.enabled("role:button[测试]"));

  const sent = app.requests().filter((request) => request.url.includes("ai.example.test"));
  expect(sent).toHaveLength(1);
  expect(sent[0].method).toBe("GET");
  expect(sent[0].url).toBe(`${AI_BASE}/models`);
  expect(sent[0].headers["authorization"]).toBe(`Bearer ${AI_KEY}`);
  expect(sent[0].headers["accept"]).toBe("application/json");

  expect(AI_CONFIG_KEY in app.storage()).toBe(false);
  expect(app.texts().join(" ")).toContain("未配置");

  await app.clear("label:接口地址");
  await app.type("label:接口地址", AI_DOWN);
  await app.press("role:button[测试]");
  await app.waitFor(AI_DOWN_TEXT);
  expect(app.texts().join(" ")).not.toContain(AI_KEY);
});

test("设置：切到云顶之弈后 AI 模型面板照常保存与测试", async () => {
  const app = await openAiSettings(aiOptions);
  await app.press("label:云顶之弈");
  await app.waitUntil(() => app.storage()["golden-cc.platform"] === "tft");
  await app.waitFor("AI 模型");

  await fillAiModel(app, AI_BASE);
  await app.press("role:button[测试]");
  await app.waitFor("连接成功");
  await app.press("role:button[保存]");
  await app.waitFor("已保存");
  await app.waitFor("已配置");
  await app.waitUntil(() => app.storage()[AI_CONFIG_KEY] !== undefined);
  expect(JSON.parse(app.storage()[AI_CONFIG_KEY] ?? "{}")).toEqual({
    baseUrl: AI_BASE,
    apiKey: AI_KEY,
    model: AI_MODEL,
  });
});

test("设置页截图：浅色与深色", async () => {
  for (const colorScheme of ["light", "dark"] as const) {
    const app = await openSettings({ ...openOptions, colorScheme });
    await app.press(`label:${colorScheme === "light" ? "浅色" : "深色"}`);
    await app.wait(600);
    await app.screenshot(`tmp/round6/settings-${colorScheme}.png`);
    await app.hover(`label:${colorScheme === "light" ? "深色" : "浅色"}`);
    await app.wait(400);
    await app.screenshot(`tmp/round6/settings-${colorScheme}-hover.png`);
  }
});
