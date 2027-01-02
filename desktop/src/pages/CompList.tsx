/** 阵容排行（默认页）：卡片/表格双视图、梯队筛选、搜索、排序、刷新与完整状态。 */
import { computed, effect, resource, Scroll, signal, Text, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Button,
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
  Icon,
  Input,
  Select,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  ToggleGroup,
  ToggleGroupItem,
  type SelectItem,
} from "nsh-ui";
import { activePlatform, platformCompRankData, platformSeasonData } from "../data/platform";
import { compVisible } from "../data/dataj";
import { compsArtworkUrls, prefetchArtwork } from "../data/artwork";
import type { CompSummary } from "../data/types";
import { clockShort } from "../format";
import { PageHeader } from "../ui/PageHeader";
import { LoadingCards } from "../ui/LoadingCards";
import { errorText } from "../ui/errorText";
import { CompCard } from "../components/CompCard";
import { CompTableRow } from "../components/CompTableRow";
import { EntityDialog } from "../components/EntityDialog";
import { compQuery, compSort, compTier, compView, openComp } from "../store";
import { PageEnter } from "../ui/PageEnter";

const TIER_ORDER = ["S", "A", "B", "C", "D"];

const SORT_OPTIONS: SelectItem[] = [
  { value: "avgPlacement", title: "平均排名（低→高）" },
  { value: "top4Rate", title: "前四率（高→低）" },
  { value: "topRate", title: "登顶率（高→低）" },
  { value: "pickRate", title: "出场率（高→低）" },
  { value: "sampleCount", title: "场次（高→低）" },
];

function sortValue(comp: CompSummary, key: string): number {
  if (key === "top4Rate") return comp.top4Rate ?? -1;
  if (key === "topRate") return comp.topRate ?? -1;
  if (key === "pickRate") return comp.pickRate ?? -1;
  if (key === "sampleCount") return comp.sampleCount ?? -1;
  return comp.avgPlacement ?? 99;
}

export function CompList() {
  const updatedAt = signal<string | null>(null);
  const regionLabel = () => (activePlatform() === "tft" ? "云顶之弈" : "金铲铲国服");
  const data = resource(() => activePlatform(), async (_platform, { signal, refetching }) => {
    const result = await platformCompRankData(signal, refetching);
    updatedAt.set(clockShort());
    return result;
  });
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) =>
    platformSeasonData(signal),
  );

  const tierItems = computed<SelectItem[]>(() => {
    const tiers = new Set<string>();
    let hasNull = false;
    for (const comp of compVisible(data()?.comps ?? [])) {
      if (comp.tier) tiers.add(comp.tier.toUpperCase());
      else hasNull = true;
    }
    const sorted = Array.from(tiers).sort((left, right) => {
      const li = TIER_ORDER.indexOf(left);
      const ri = TIER_ORDER.indexOf(right);
      return (li === -1 ? TIER_ORDER.length : li) - (ri === -1 ? TIER_ORDER.length : ri);
    });
    const items: SelectItem[] = [{ value: "all", title: "全部梯队" }];
    for (const tier of sorted) items.push({ value: tier, title: `${tier} 级阵容` });
    if (hasNull) items.push({ value: "none", title: "未定级阵容" });
    return items;
  });

  const rows = computed(() => {
    const all = compVisible(data()?.comps ?? []);
    const query = compQuery().trim().toLowerCase();
    const tier = compTier();
    const key = compSort();
    let list = all.filter((comp) => {
      if (tier !== "all") {
        const compTierValue = comp.tier ? comp.tier.toUpperCase() : "none";
        if (compTierValue !== tier) return false;
      }
      if (!query) return true;
      if (comp.name.toLowerCase().includes(query)) return true;
      if (comp.heroes.some((hero) => hero.heroName.toLowerCase().includes(query))) return true;
      return comp.traits.some((trait) => trait.name.toLowerCase().includes(query));
    });
    list = [...list].sort((left, right) => {
      const l = sortValue(left, key);
      const r = sortValue(right, key);
      if (l === r) return left.name.localeCompare(right.name);
      return key === "avgPlacement" ? l - r : r - l;
    });
    return list;
  });

  effect(() => {
    const season = seasonRes() ?? null;
    const list = rows();
    if (season && list.length > 0) {
      prefetchArtwork(compsArtworkUrls(list.slice(0, 40), season), { priority: "high" });
    }
  });

  const loading = () => {
    const state = data.state();
    return state === "unresolved" || state === "pending";
  };

  const subtitle = () => {
    const result = data();
    if (!result) return "正在读取阵容…";
    return `${compVisible(result.comps).length} 套阵容`;
  };

  const clearFilters = () => {
    compQuery.set("");
    compTier.set("all");
  };

  return (
    <PageEnter>
      <PageHeader
        title="阵容排行"
        subtitle={subtitle()}
        eyebrow={`${regionLabel()} · 当前版本`}
        meta={updatedAt() ? `更新于 ${updatedAt()}` : undefined}
        actions={
          <Button
            variant="ghost"
            size="sm"
            loading={data.state() === "refreshing"}
            onPress={() => data.refetch()}
          >
            刷新
          </Button>
        }
      />

      <View class="px-6 pb-4">
        <View class="flex-row flex-wrap items-center gap-2 rounded-2xl border border-border bg-card p-3">
          <View class="min-w-48 flex-1">
            <Input
              size="sm"
              placeholder="搜索阵容、英雄或羁绊…"
              accessibilityLabel="搜索阵容"
              value={compQuery()}
              onChange={({ value }) => compQuery.set(value)}
            />
          </View>
          <Select
            class="w-32"
            size="sm"
            items={tierItems()}
            value={compTier()}
            onChange={({ value }) => compTier.set(value ?? "all")}
            accessibilityLabel="梯队筛选"
          />
          <Select
            class="w-48"
            size="sm"
            items={SORT_OPTIONS}
            value={compSort()}
            onChange={({ value }) => compSort.set(value ?? "avgPlacement")}
            accessibilityLabel="排序方式"
          />
          <ToggleGroup
            variant="outline"
            size="sm"
            value={[compView()]}
            onChange={({ value }) => value[0] && compView.set(value[0])}
            accessibilityLabel="视图切换"
          >
            <ToggleGroupItem value="card" accessibilityLabel="卡片">卡片</ToggleGroupItem>
            <ToggleGroupItem value="table" accessibilityLabel="表格">表格</ToggleGroupItem>
          </ToggleGroup>
        </View>
      </View>

      <If when={data.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4 w-auto">
            <AlertTitle>阵容排行加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => data.refetch()}>重试</Button>
            </AlertAction>
          </Alert>
        )}
      </If>

      <If when={loading()}>
        <LoadingCards />
      </If>

      <If when={!loading() && !data.error() && !!data()}>
        <Scroll class="flex-1" contentClass="px-6 pb-6" fadingEdgeLength={12}>
          <If
            when={rows().length > 0}
            else={
              <Empty class="border border-dashed border-border">
                <EmptyHeader>
                  <EmptyMedia variant="icon">
                    <Icon name="search" />
                  </EmptyMedia>
                  <EmptyTitle>没有匹配的阵容</EmptyTitle>
                  <EmptyDescription>换一个关键词或清除筛选条件再看看。</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                  <Button variant="outline" size="sm" onPress={clearFilters}>清除筛选</Button>
                </EmptyContent>
              </Empty>
            }
          >
            <If
              when={compView() === "card"}
              else={
                <Table size="sm" accessibilityLabel="阵容梯队表">
                  <TableHeader sticky>
                    <TableRow>
                      <TableHead class="w-16 flex-none">梯队</TableHead>
                      <TableHead class="w-40 flex-none">阵容</TableHead>
                      <TableHead class="min-w-0 flex-1">英雄</TableHead>
                      <TableHead class="w-24 flex-none">羁绊</TableHead>
                      <TableHead class="w-16 flex-none items-end">均排</TableHead>
                      <TableHead class="w-16 flex-none items-end">前四</TableHead>
                      <TableHead class="w-16 flex-none items-end">登顶</TableHead>
                      <TableHead class="w-16 flex-none items-end">出场</TableHead>
                      <TableHead class="w-10 flex-none" />
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    <Each of={rows()} key={(comp) => comp.compId}>
                      {(comp) => (
                        <CompTableRow
                          comp={comp()}
                          season={seasonRes() ?? null}
                          onOpen={() =>
                            openComp(comp().compId, data()?.gameVersion ?? "", comp().name)
                          }
                        />
                      )}
                    </Each>
                  </TableBody>
                </Table>
              }
            >
              <View class="flex-row flex-wrap gap-4">
                <Each of={rows()} key={(comp) => comp.compId}>
                  {(comp) => (
                    <CompCard
                      comp={comp()}
                      season={seasonRes() ?? null}
                      onOpen={() => openComp(comp().compId, data()?.gameVersion ?? "", comp().name)}
                    />
                  )}
                </Each>
              </View>
            </If>
          </If>
        </Scroll>
      </If>

      <EntityDialog />
    </PageEnter>
  );
}
