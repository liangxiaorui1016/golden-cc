/** 抽卡概率计算器（手动版）：等级 / 金币 / 目标牌 → 商店与刷新命中率、期望刷新与期望金币。 */
import { computed, Scroll, signal, Text, View } from "nsh";
import { Button, Input, Select, type SelectItem } from "nsh-ui";
import { formatInt, formatNumber, formatPercent } from "../format";
import { computeOdds, DEFAULT_HERO_COUNTS, DEFAULT_POOL_BASE, type OddsTarget } from "../odds";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { Panel, SectionHeader } from "../ui/Panel";

const LEVEL_ITEMS: SelectItem[] = Array.from({ length: 10 }, (_, index) => ({
  value: String(index + 1),
  title: `${index + 1} 级`,
}));
const COST_ITEMS: SelectItem[] = Array.from({ length: 5 }, (_, index) => ({
  value: String(index + 1),
  title: `${index + 1} 费`,
}));

const POOL_TEXT = [1, 2, 3, 4, 5].map((cost) => DEFAULT_POOL_BASE[cost]).join("/");
const COUNT_TEXT = [1, 2, 3, 4, 5].map((cost) => DEFAULT_HERO_COUNTS[cost]).join("/");

function digitsOnly(value: string): string {
  return value.replace(/[^\d]/g, "");
}

function numeric(value: string): number {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : 0;
}

export function OddsPage() {
  const level = signal("7");
  const gold = signal("20");
  const rolls = signal("10");
  let nextTarget = 2;
  const targets = signal<OddsTarget[]>([{ id: "target-1", name: "目标牌", cost: 5, removed: 0 }]);

  const result = computed(() => {
    const goldValue = gold().trim() === "" ? undefined : Math.max(0, Math.trunc(numeric(gold())));
    return computeOdds({
      level: numeric(level()),
      targets: targets(),
      rolls: Math.max(1, Math.trunc(numeric(rolls()))),
      gold: goldValue,
    });
  });

  const addTarget = () => {
    targets.update((list) => [...list, { id: `target-${nextTarget}`, name: `目标${nextTarget}`, cost: 5, removed: 0 }]);
    nextTarget += 1;
  };
  const removeTarget = (id: string) => {
    targets.update((list) => list.filter((item) => item.id !== id));
  };
  const patchTarget = (id: string, patch: Partial<OddsTarget>) => {
    targets.update((list) => list.map((item) => (item.id === id ? { ...item, ...patch } : item)));
  };

  const hitText = (value: number | undefined | null, digits = 2) =>
    value === undefined || value === null ? "—" : formatPercent(value * 100, digits);

  return (
    <PageEnter>
      <PageHeader
        eyebrow="静态计算 · 不读取游戏"
        title="抽卡概率计算器"
        subtitle="按等级费用概率与共享牌池估算命中；手动输入等级、金币和目标牌，不修改游戏数据。"
      />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <View class="flex-row flex-wrap items-start gap-4">
          <Panel class="min-w-[360px] flex-1 gap-4 p-4">
            <SectionHeader title="手动输入" hint="等级 / 金币 / 目标牌" />

            <View class="flex-row flex-wrap gap-3">
              <View class="min-w-28 flex-1 gap-1">
                <Text class="text-xs text-muted-foreground">等级</Text>
                <Select
                  size="sm"
                  items={LEVEL_ITEMS}
                  value={level()}
                  onChange={({ value }) => value && level.set(value)}
                  accessibilityLabel="等级"
                />
              </View>
              <View class="min-w-24 flex-1 gap-1">
                <Text class="text-xs text-muted-foreground">金币</Text>
                <Input
                  size="sm"
                  placeholder="如 50"
                  accessibilityLabel="金币"
                  value={gold()}
                  onChange={({ value }) => gold.set(digitsOnly(value))}
                />
              </View>
              <View class="min-w-28 flex-1 gap-1">
                <Text class="text-xs text-muted-foreground">刷新次数</Text>
                <Input
                  size="sm"
                  placeholder="如 10"
                  accessibilityLabel="刷新次数"
                  value={rolls()}
                  onChange={({ value }) => rolls.set(digitsOnly(value))}
                />
              </View>
            </View>

            <View class="gap-2">
              <View class="flex-row items-center justify-between gap-2">
                <View class="flex-row items-baseline gap-2">
                  <Text class="text-xs font-medium text-muted-foreground">目标牌</Text>
                  <Text class="text-xs text-muted-foreground">已持有 + 已见 = 已移除张数</Text>
                </View>
                <Button variant="outline" size="xs" icon="plus" onPress={addTarget}>添加目标</Button>
              </View>
              <Each of={targets()} key={(item) => item.id}>
                {(item) => (
                  <View class="flex-row flex-wrap items-center gap-2 rounded-xl bg-background p-2">
                    <View class="min-w-24 flex-1">
                      <Input
                        size="sm"
                        placeholder="名称（可空）"
                        accessibilityLabel={`目标名称 ${item().name}`}
                        value={item().name}
                        onChange={({ value }) => patchTarget(item().id, { name: value })}
                      />
                    </View>
                    <View class="w-24">
                      <Select
                        size="sm"
                        items={COST_ITEMS}
                        value={String(item().cost)}
                        onChange={({ value }) => value && patchTarget(item().id, { cost: numeric(value) })}
                        accessibilityLabel={`目标费用 ${item().name}`}
                      />
                    </View>
                    <View class="w-28">
                      <Input
                        size="sm"
                        placeholder="已移除"
                        accessibilityLabel={`目标已移除 ${item().name}`}
                        value={String(item().removed)}
                        onChange={({ value }) => patchTarget(item().id, { removed: Math.max(0, Math.trunc(numeric(digitsOnly(value)))) })}
                      />
                    </View>
                    <Button
                      variant="ghost"
                      size="sm"
                      iconOnly
                      icon="trash-2"
                      accessibilityLabel={`移除目标 ${item().name}`}
                      disabled={targets().length <= 1}
                      onPress={() => removeTarget(item().id)}
                    />
                  </View>
                )}
              </Each>
            </View>

            <Text class="text-xs leading-relaxed text-muted-foreground">
              数值口径：云顶 S19 参考（每英雄牌池 {POOL_TEXT}，各费英雄数 {COUNT_TEXT}）。金铲铲国服数值尚未核对，以游戏内为准。
            </Text>
          </Panel>

          <Panel class="min-w-[360px] flex-1 gap-4 p-4">
            <SectionHeader
              title="计算结果"
              hint={result() ? `等级 ${result()!.level} · 目标剩余 ${formatInt(result()!.targetRemaining)} 张` : "等待输入"}
            />
            <If when={result()} else={<Text class="text-sm text-muted-foreground">请选择等级并至少保留一个目标牌。</Text>}>
              {(data) => (
                <View class="gap-4">
                  <View class="gap-2">
                    <View class="flex-row gap-2">
                      <View class="min-w-0 flex-1 gap-1 rounded-xl border border-border bg-background p-3">
                        <Text class="text-xs text-muted-foreground">当前商店至少出 1 张</Text>
                        <Text class="text-2xl font-semibold tabular-nums text-foreground">
                          {hitText(data().shopHitProbability)}
                        </Text>
                      </View>
                      <View class="min-w-0 flex-1 gap-1 rounded-xl border border-border bg-background p-3">
                        <Text class="text-xs text-muted-foreground">刷新 {data().rolls} 次至少出 1 张</Text>
                        <Text class="text-2xl font-semibold tabular-nums text-foreground">
                          {hitText(data().rollsHitProbability)}
                        </Text>
                      </View>
                    </View>
                    <View class="flex-row gap-2">
                      <View class="min-w-0 flex-1 gap-1 rounded-xl border border-border bg-background p-3">
                        <Text class="text-xs text-muted-foreground">期望刷新次数</Text>
                        <Text class="text-2xl font-semibold tabular-nums text-foreground">
                          {data().expectedRolls === null ? "—" : `${formatNumber(data().expectedRolls, 1)} 次`}
                        </Text>
                      </View>
                      <View class="min-w-0 flex-1 gap-1 rounded-xl border border-border bg-background p-3">
                        <Text class="text-xs text-muted-foreground">期望金币</Text>
                        <Text class="text-2xl font-semibold tabular-nums text-foreground">
                          {data().expectedGold === null ? "—" : `${formatNumber(data().expectedGold, 1)} 金`}
                        </Text>
                      </View>
                    </View>
                  </View>

                  <If when={data().gold !== undefined}>
                    <View class="flex-row flex-wrap items-center gap-2 rounded-xl bg-background p-3">
                      <Text class="text-xs text-muted-foreground">
                        当前金币 {formatInt(data().gold)} 可刷新 {formatInt(data().maxRollsWithGold)} 次 · 期间至少出 1 张
                      </Text>
                      <Text class="text-sm font-semibold tabular-nums text-foreground">
                        {hitText(data().goldRollsHitProbability)}
                      </Text>
                    </View>
                  </If>

                  <View class="gap-2">
                    <Text class="text-xs font-medium text-muted-foreground">各费用明细</Text>
                    <View class="gap-1.5">
                      <Each of={data().perCost} key={(row) => row.cost}>
                        {(row) => (
                          <View class="flex-row items-center gap-2 rounded-lg bg-background px-3 py-2">
                            <Text class="w-12 flex-none text-xs font-medium text-foreground">{row().cost} 费</Text>
                            <Text class="w-20 flex-none text-xs tabular-nums text-muted-foreground">
                              概率 {row().oddsPercent}%
                            </Text>
                            <Text class="w-24 flex-none text-xs tabular-nums text-muted-foreground">
                              目标剩余 {row().targetRemaining}
                            </Text>
                            <Text class="min-w-0 flex-1 text-right text-xs tabular-nums text-muted-foreground">
                              该费池剩余 {formatInt(row().costPoolRemaining)}
                            </Text>
                          </View>
                        )}
                      </Each>
                    </View>
                  </View>
                </View>
              )}
            </If>
          </Panel>
        </View>
      </Scroll>
    </PageEnter>
  );
}
