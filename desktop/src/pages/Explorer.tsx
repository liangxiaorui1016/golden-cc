/** 数据检索：按英雄 / 装备 / 羁绊 / 海克斯多选反查阵容（AND），展示命中指标与阵容卡片。 */
import { computed, effect, resource, signal, Scroll, Text, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Button,
  Combobox,
  Icon,
  type SelectItem,
} from "nsh-ui";
import {
  activePlatform,
  platformExplorerChoices,
  platformExplorerData,
  platformSeasonData,
  platformStatsData,
} from "../data/platform";
import { compsArtworkUrls, prefetchArtwork } from "../data/artwork";
import { compVisible } from "../data/dataj";
import { errorText } from "../ui/errorText";
import type {
  CompSummary,
  EquipStatsRow,
  ExplorerResult,
  ExplorerSelection,
  ExplorerTarget,
  HeroStatsRow,
  HexStatsRow,
  StatsKind,
  StatsRowMap,
  TraitStatsRow,
} from "../data/types";
import { formatCompact, formatNumber, formatPercent } from "../format";
import { PageHeader } from "../ui/PageHeader";
import { Panel, SectionHeader } from "../ui/Panel";
import { LoadingCards } from "../ui/LoadingCards";
import { EmptyHint } from "../ui/EmptyHint";
import { StatStrip } from "../ui/StatStrip";
import { CompCard } from "../components/CompCard";
import { EntityDialog } from "../components/EntityDialog";
import { openComp } from "../store";
import { PageEnter } from "../ui/PageEnter";

type PickKind = "hero" | "equip" | "trait" | "hex";
type AnyRow = StatsRowMap[StatsKind];

function hexLabel(): string {
  return activePlatform() === "tft" ? "强化符文" : "海克斯";
}

function kinds(): { kind: PickKind; label: string; placeholder: string }[] {
  const hex = hexLabel();
  return [
    { kind: "hero", label: "英雄", placeholder: "选择英雄（可多选）…" },
    { kind: "equip", label: "装备", placeholder: "选择装备（可多选）…" },
    { kind: "trait", label: "羁绊", placeholder: "选择羁绊（可多选）…" },
    { kind: "hex", label: hex, placeholder: `选择${hex}（可多选）…` },
  ];
}

function toChoiceItems(choices: { key: string; name: string }[]): SelectItem[] {
  return choices.map((choice) => ({ value: choice.key, title: choice.name }));
}

function resultStats(ready: ExplorerResult): { label: string; value: string }[] {
  const items = [{ label: "命中阵容", value: `${ready.comps.length} 套` }];
  if (!ready.overview && activePlatform() === "tft") return items;
  return [
    ...items,
    { label: "相关对局", value: formatCompact(ready.overview?.battleCount) },
    { label: "平均排名", value: formatNumber(ready.overview?.avgPlacement) },
    { label: "前四率", value: formatPercent(ready.overview?.top4Rate) },
    { label: "登顶率", value: formatPercent(ready.overview?.topRate) },
  ];
}

function rowName(row: AnyRow): string {
  return (row as { name?: string }).name ?? "";
}

function explorerPickScale(comp: CompSummary): CompSummary {
  if (activePlatform() === "tft") return comp;
  const value = comp.pickRate;
  if (typeof value !== "number" || !Number.isFinite(value)) return comp;
  return { ...comp, pickRate: value * 8 };
}

function rowSamples(row: AnyRow): number {
  const value = (row as unknown as Record<string, unknown>)["sampleCount"];
  return typeof value === "number" ? value : 0;
}

function rowId(kind: PickKind, row: AnyRow): string {
  if (kind === "hero") return String((row as HeroStatsRow).heroId ?? "");
  if (kind === "equip") return String((row as EquipStatsRow).equipId ?? "");
  if (kind === "hex") return String((row as HexStatsRow).hexId ?? "");
  const trait = row as TraitStatsRow;
  return String(trait.traitTierId ?? trait.traitId ?? "");
}

/** 同名条目只保留场次最多的一行（与 CLI 名称解析口径一致），选项按场次倒序。 */
function toSelectItems(kind: PickKind, rows: AnyRow[]): SelectItem[] {
  const byName = new Map<string, { value: string; samples: number }>();
  for (const row of rows) {
    const title = rowName(row).trim();
    const value = rowId(kind, row);
    if (!title || !value) continue;
    const samples = rowSamples(row);
    const previous = byName.get(title);
    if (!previous || samples > previous.samples) byName.set(title, { value, samples });
  }
  return [...byName.entries()]
    .sort((left, right) => right[1].samples - left[1].samples)
    .map(([title, entry]) => ({ value: entry.value, title }));
}

export function Explorer() {
  const statsRes = resource(() => activePlatform(), async (current, { signal }) => {
    if (current === "tft") {
      const season = await platformSeasonData(signal);
      const choices = platformExplorerChoices(season);
      return {
        hero: toChoiceItems(choices.hero),
        equip: toChoiceItems(choices.equip),
        trait: toChoiceItems(choices.trait),
        hex: toChoiceItems(choices.augment),
      } as Record<PickKind, SelectItem[]>;
    }
    const [heroes, equips, traits, hexes] = await Promise.all([
      platformStatsData("hero", signal),
      platformStatsData("equip", signal),
      platformStatsData("trait", signal),
      platformStatsData("hex", signal),
    ]);
    return {
      hero: toSelectItems("hero", heroes as AnyRow[]),
      equip: toSelectItems("equip", equips as AnyRow[]),
      trait: toSelectItems("trait", traits as AnyRow[]),
      hex: toSelectItems("hex", hexes as AnyRow[]),
    } as Record<PickKind, SelectItem[]>;
  });
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) =>
    platformSeasonData(signal),
  );

  const picks = signal<Record<PickKind, string[]>>({ hero: [], equip: [], trait: [], hex: [] });
  const requested = signal<ExplorerSelection | null>(null);
  const result = resource(() => requested(), async (selection, { signal }) =>
    selection ? platformExplorerData(selection, signal) : null,
  );

  const optionItems = (kind: PickKind): SelectItem[] => statsRes()?.[kind] ?? [];
  const pickedOf = (kind: PickKind): string[] => {
    const items = optionItems(kind);
    const chosen = picks()[kind];
    if (items.length === 0) return chosen;
    return chosen.filter((value) => items.some((item) => item.value === value));
  };
  const totalPicked = () => {
    const current = picks();
    return (
      pickedOf("hero").length +
      pickedOf("equip").length +
      pickedOf("trait").length +
      pickedOf("hex").length
    );
  };
  const setPick = (kind: PickKind, value: string[]) => {
    picks.set({ ...picks(), [kind]: value });
  };
  const searching = () => result.state() === "pending" || result.state() === "refreshing";

  const startSearch = () => {
    const items = statsRes();
    if (!items) return;
    const target = (kind: PickKind): ExplorerTarget[] =>
      pickedOf(kind).map((value) => ({
        id: value,
        name: items[kind].find((item) => item.value === value)?.title ?? value,
      }));
    requested.set({
      heroes: target("hero"),
      equips: target("equip"),
      traits: target("trait"),
      hexes: target("hex"),
    });
  };

  const clearAll = () => {
    picks.set({ hero: [], equip: [], trait: [], hex: [] });
    requested.set(null);
  };

  const resultsReady = computed(() => {
    const current = result();
    if (!current || !current.comps) return null;
    return { ...current, comps: compVisible(current.comps).map(explorerPickScale) };
  });

  effect(() => {
    const ready = resultsReady();
    const season = seasonRes() ?? null;
    if (ready && season) {
      prefetchArtwork(compsArtworkUrls(ready.comps.slice(0, 30), season), { priority: "high" });
    }
  });

  return (
    <PageEnter>
      <PageHeader
        title="数据检索"
        eyebrow="按手牌反查阵容"
        subtitle={`选择已有的英雄、装备、羁绊或${hexLabel()}，多个条件按「同时满足」匹配可用阵容。`}
      />

      <If when={statsRes.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4 w-auto">
            <AlertTitle>检索条件加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => statsRes.refetch()}>重试</Button>
            </AlertAction>
          </Alert>
        )}
      </If>

      <If when={!statsRes.error()}>
        <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
          <Panel class="gap-3 p-4">
            <SectionHeader title="检索条件" />
            <If when={!statsRes()}>
              <View class="flex-row flex-wrap gap-3">
                <View class="min-w-[220px] flex-1 gap-1.5">
                  <View class="h-4 w-12 rounded bg-muted" />
                  <View class="h-8 w-full rounded-lg bg-muted" />
                </View>
                <View class="min-w-[220px] flex-1 gap-1.5">
                  <View class="h-4 w-12 rounded bg-muted" />
                  <View class="h-8 w-full rounded-lg bg-muted" />
                </View>
                <View class="min-w-[220px] flex-1 gap-1.5">
                  <View class="h-4 w-12 rounded bg-muted" />
                  <View class="h-8 w-full rounded-lg bg-muted" />
                </View>
                <View class="min-w-[220px] flex-1 gap-1.5">
                  <View class="h-4 w-12 rounded bg-muted" />
                  <View class="h-8 w-full rounded-lg bg-muted" />
                </View>
              </View>
            </If>
            <If when={!!statsRes()}>
              <View class="flex-row flex-wrap gap-3">
                <Each of={kinds()} key={(entry) => entry.kind}>
                  {(entry) => (
                    <View class="min-w-[220px] flex-1 gap-1.5">
                      <Text class="text-xs font-medium text-muted-foreground">{entry().label}</Text>
                      <Combobox
                        multiple
                        size="sm"
                        items={optionItems(entry().kind)}
                        value={pickedOf(entry().kind)}
                        onChange={({ value }) => setPick(entry().kind, value)}
                        placeholder={entry().placeholder}
                        accessibilityLabel={`选择${entry().label}`}
                      />
                    </View>
                  )}
                </Each>
              </View>
            </If>
            <View class="flex-row flex-wrap items-center gap-2">
              <Button
                size="sm"
                icon="search"
                loading={searching()}
                disabled={totalPicked() === 0 || !statsRes()}
                onPress={startSearch}
              >
                开始检索
              </Button>
              <Button variant="outline" size="sm" onPress={clearAll}>清空条件</Button>
              <Text class="text-xs text-muted-foreground">已选 {totalPicked()} 项 · 多条件为「同时满足」</Text>
            </View>
          </Panel>

          <If when={!requested() && !searching()}>
            <Panel class="items-center gap-2 px-6 py-8">
              <View class="size-11 items-center justify-center rounded-2xl bg-background">
                <Icon name="search" size="md" class="text-muted-foreground" />
              </View>
              <Text class="text-sm font-medium text-foreground">从手牌开始反查</Text>
              <Text class="text-center text-xs text-muted-foreground">
                {`选择至少一个英雄、装备、羁绊或${hexLabel()}，再点「开始检索」。`}
              </Text>
            </Panel>
          </If>

          <If when={result.error()}>
            {(error) => (
              <Alert variant="destructive" icon="octagon-x">
                <AlertTitle>检索失败</AlertTitle>
                <AlertDescription>{errorText(error())}</AlertDescription>
                <AlertAction>
                  <Button variant="outline" size="sm" onPress={() => result.refetch()}>重试</Button>
                </AlertAction>
              </Alert>
            )}
          </If>

          <If when={searching()}>
            <LoadingCards class="px-0 pb-0" />
          </If>

          <If when={requested() && !searching() && !result.error() ? resultsReady() : null}>
            {(ready) => (
              <View class="gap-3">
                <SectionHeader title="检索结果" />
                <StatStrip items={resultStats(ready())} />
                <If
                  when={ready().comps.length > 0}
                  else={<EmptyHint text="没有同时满足这些条件的阵容，去掉一个条件再试一次。" />}
                >
                  <View class="flex-row flex-wrap gap-4">
                    <Each of={ready().comps} key={(comp) => comp.compId}>
                      {(comp) => (
                        <CompCard
                          comp={comp()}
                          season={seasonRes() ?? null}
                          onOpen={() => openComp(comp().compId, ready().gameVersion, comp().name)}
                        />
                      )}
                    </Each>
                  </View>
                </If>
              </View>
            )}
          </If>
        </Scroll>
      </If>

      <EntityDialog />
    </PageEnter>
  );
}
