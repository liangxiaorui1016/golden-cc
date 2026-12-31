/** 梯队徽章 v2：单字母文本、无「级」内部文本、可访问名称与回退态。 */
import { expect, open, test } from "nsh/test";

test("TierBadge：S–D 显示单字母，内部不含「级」，未定级回退为 —", async () => {
  const app = await open("./TierBadgeHarness.tsx", {
    width: 1280,
    height: 900,
    platform: "windows",
  });

  for (const tier of ["S", "A", "B", "C", "D"]) {
    await app.waitFor(`label:${tier} 级`);
    const innerTexts = app.texts(`label:${tier} 级`);
    expect(innerTexts).toContain(tier);
    expect(innerTexts).not.toContain(`${tier} 级`);
  }

  const texts = app.texts();
  expect(texts).toContain("—");
  expect(texts).not.toContain("S 级");
  expect(texts).not.toContain("未定级");
  expect(app.count("label:未定级")).toBeGreaterThan(0);

  const sBox = app.layout("label:S 级 >> nth=0");
  expect(sBox).not.toBeNull();
  if (sBox) {
    expect(Math.round(sBox.width)).toBe(54);
    expect(Math.round(sBox.height)).toBe(60);
  }
});
