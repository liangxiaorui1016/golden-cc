import { open, test } from "nsh/test";
import { openOptions } from "./test-fixtures";

const NOTE = "跟随系统时随 Windows 的浅色或深色设置自动切换，另外两项立即生效并记在本机。";

async function openSettings(options: Parameters<typeof open>[1]) {
  const app = await open("./App.tsx", options);
  await app.waitFor("琴女17");
  await app.press("role:button[设置]");
  await app.waitFor("外观");
  return app;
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
