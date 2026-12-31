/** 抽卡概率：TS 核心与 CLI/MCP 同一组参考值，及手动版页面交互。 */
import { open, test } from "nsh/test";
import { expect } from "nsh/test";
import { computeOdds } from "./src/odds";
import { openOptions } from "./test-fixtures";

test(" odds 核心与 Python 参考值一致", () => {
  const result = computeOdds({
    level: 7,
    targets: [
      { id: "a", name: "A", cost: 4, removed: 3 },
      { id: "b", name: "B", cost: 5, removed: 1 },
    ],
    rolls: 10,
    gold: 50,
  })!;
  expect(result.shopHitProbability).toBeCloseTo(0.026298401831289953, 10);
  expect(result.rollsHitProbability).toBeCloseTo(0.23394698130426583, 10);
  expect(result.expectedRolls).toBeCloseTo(38.025124356043406, 9);
  expect(result.expectedGold).toBeCloseTo(76.05024871208681, 9);
  expect(result.goldRollsHitProbability).toBeCloseTo(0.48637391614466274, 10);
  expect(result.perCost.map((row) => [row.cost, row.targetRemaining, row.costPoolRemaining])).toEqual([
    [1, 0, 450],
    [2, 0, 450],
    [3, 0, 288],
    [4, 7, 217],
    [5, 8, 170],
  ]);
  expect(computeOdds({ level: 11, targets: [{ id: "a", name: "A", cost: 5, removed: 0 }] })).toBeNull();
});

test("概率计算器：默认结果、切换等级、添加与移除目标", async () => {
  const app = await open("./App.tsx", openOptions);
  await app.waitFor("琴女17");
  await app.press("role:button[概率计算器]");
  await app.waitFor("抽卡概率计算器");
  await app.waitFor("0.26%");
  await app.waitFor("380.4 次");
  await app.waitFor("760.7 金");
  await app.press("label:等级");
  await app.waitFor("9 级");
  await app.press("9 级");
  await app.waitFor("等级 9 · 目标剩余 9 张");
  await app.waitFor("2.61%");
  await app.press("role:button[添加目标]");
  await app.waitFor("移除目标 目标2");
  await app.press("label:移除目标 目标2");
  await app.waitFor("等级 9 · 目标剩余 9 张");
});
