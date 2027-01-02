import { computed, effect, resource, Scroll, signal, Text, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Button,
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
  Icon,
  ToggleGroup,
  ToggleGroupItem,
} from "nsh-ui";
import { activePlatform, platformCompTrendsData, platformSeasonData } from "../data/platform";
import { rankTrends, type TrendMetric, type TrendRow } from "../data/trends";
import { compsArtworkUrls, prefetchArtwork } from "../data/artwork";
import type { CompSummary, OfficialSeason } from "../data/types";
import { clockShort, formatDelta, formatNumber, formatPercent, formatPlayRate } from "../format";
import { PageHeader } from "../ui/PageHeader";
import { PageEnter } from "../ui/PageEnter";
import { LoadingCards } from "../ui/LoadingCards";
import { errorText } from "../ui/errorText";
import { EntityHover } from "../components/EntityHover";
import { HeroPortrait } from "../components/HeroPortrait";
import { ItemIcon } from "../components/ItemIcon";
import { EntityDialog } from "../components/EntityDialog";
import { buildCompView, compHeroPicture, heroGears } from "../components/compView";
import { openComp, setTrendMetric, trendMetric } from "../store";

const METRICS: TrendMetric[] = ["top4", "pick", "place"];

const METRIC_LABELS: Record<TrendMetric, string> = {
  top4: "前四率",
  pick: "出场率",
  place: "场均排名",
};

const METRIC_ACTION_LABELS: Record<TrendMetric, string> = {
  top4: "按前四率",
  pick: "按出场率",
  place: "按场均排名",
};

const TREND_HERO_LIMIT = 6;
const TREND_HERO_SIZE = 46;
const TREND_GEAR_SIZE = 20;

interface RankedRow {
  rank: number;
  row: TrendRow;
}

function metricOf(value: string | undefined): TrendMetric | null {
  return value === "top4" || value === "pick" || value === "place" ? value : null;
}

function firstLabel(metric: TrendMetric): string {
  return metric === "place" ? METRIC_LABELS.top4 : METRIC_LABELS[metric];
}

function deltaLabel(metric: TrendMetric): string {
  return `${METRIC_LABELS[metric]}变化`;
}

function firstText(row: TrendRow, metric: TrendMetric): string {
  const value = metric === "pick" ? row.pick : row.top4;
  if (value === 0) return "—";
  if (metric === "pick") return formatPlayRate(value);
  return formatPercent(value, 1);
}

function placementText(row: TrendRow): string {
  if (row.placement === 0) return "—";
  return formatNumber(row.placement, 2);
}

function deltaText(row: TrendRow, metric: TrendMetric): string {
  if (!row.hasDelta) return "—";
  if (metric === "pick") {
    return activePlatform() === "tft" ? `${formatDelta(row.delta, 1)}%` : formatDelta(row.delta, 2);
  }
  if (metric === "place") return formatDelta(row.delta, 2);
  return `${formatDelta(row.delta, 1)}%`;
}

function deltaClass(row: TrendRow): string {
  if (!row.hasDelta || row.delta === 0) return "text-muted-foreground";
  return row.delta > 0 ? "text-up" : "text-down";
}

function TrendHeroes(props: { comp: CompSummary; season: OfficialSeason | null }) {
  const view = () => buildCompView(props.comp);
  const heroes = () => view().sortedHeroes.slice(0, TREND_HERO_LIMIT);
  return (
    <View class="flex-row flex-wrap items-start gap-1.5">
      <Each of={heroes()} key={(hero) => hero.id}>
        {(hero) => {
          const gears = () => heroGears(hero(), view().gearMap, props.season).slice(0, 3);
          return (
            <View class="w-16 flex-none items-center gap-1">
              <EntityHover
                season={props.season}
                entity={{ kind: "hero", id: hero().heroId, name: hero().heroName, price: hero().price }}
              >
                <HeroPortrait
                  name={hero().heroName}
                  picture={compHeroPicture(hero(), props.season)}
                  price={hero().price}
                  star={hero().heroStarNum}
                  size={TREND_HERO_SIZE}
                />
              </EntityHover>
              <If when={gears().length > 0}>
                <View class="flex-row items-center justify-center gap-0.5">
                  <Each of={gears()} key={(gear, index) => `${gear.key ?? gear.name ?? "gear"}-${index}`}>
                    {(gear) => <ItemIcon name={gear().name ?? "装备"} picture={gear().src} size={TREND_GEAR_SIZE} />}
                  </Each>
                </View>
              </If>
            </View>
          );
        }}
      </Each>
    </View>
  );
}

function TrendHeaderRow(props: { metric: TrendMetric }) {
  return (
    <View class="flex-row items-center gap-4 rounded-2xl border border-transparent px-4 py-4">
      <View class="w-7 flex-none" />
      <View class="min-w-0 flex-1" />
      <Text class="w-[88px] flex-none text-left text-xs text-muted-foreground">{firstLabel(props.metric)}</Text>
      <Text class="w-[88px] flex-none text-left text-xs text-muted-foreground">{METRIC_LABELS.place}</Text>
      <Text class="w-[88px] flex-none text-left text-xs text-muted-foreground">{deltaLabel(props.metric)}</Text>
    </View>
  );
}

function TrendRowView(props: {
  rank: number;
  row: TrendRow;
  metric: TrendMetric;
  season: OfficialSeason | null;
  gameVersion: string;
}) {
  const row = () => props.row;
  return (
    <View
      accessibilityLabel={`查看${row().comp.name}`}
      onPress={() => openComp(String(row().comp.compId), props.gameVersion, row().comp.name)}
      class="w-full flex-row items-center gap-4 rounded-2xl border border-border bg-card px-4 py-4 transition-colors duration-150 hover:border-gold/50 hover:bg-muted/60 active:opacity-90 motion-reduce:transition-none"
    >
      <Text class="w-7 flex-none text-left text-[13px] font-semibold tabular-nums text-muted-foreground">
        {props.rank}
      </Text>
      <View class="min-w-0 flex-1 gap-2">
        <Text class="truncate text-sm font-medium text-foreground">{row().comp.name}</Text>
        <TrendHeroes comp={row().comp} season={props.season} />
      </View>
      <Text class="w-[88px] flex-none text-left text-sm font-semibold tabular-nums text-foreground">
        {firstText(row(), props.metric)}
      </Text>
      <Text class="w-[88px] flex-none text-left text-sm font-semibold tabular-nums text-foreground">
        {placementText(row())}
      </Text>
      <Text class={`w-[88px] flex-none text-left text-sm font-semibold tabular-nums ${deltaClass(row())}`}>
        {deltaText(row(), props.metric)}
      </Text>
    </View>
  );
}

export function TrendsPage() {
  const updatedAt = signal<string | null>(null);
  const data = resource(() => activePlatform(), async (_platform, { signal, refetching }) => {
    const result = await platformCompTrendsData(signal, refetching);
    updatedAt.set(clockShort());
    return result;
  });
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) =>
    platformSeasonData(signal),
  );
  const metric = () => trendMetric();
  const rows = computed<RankedRow[]>(() => {
    const result = data();
    if (!result) return [];
    return rankTrends(result, metric(), activePlatform()).map((row, index) => ({ rank: index + 1, row }));
  });
  const count = computed(() => {
    const result = data();
    if (!result) return 0;
    return rankTrends(result, "top4", activePlatform()).length;
  });

  effect(() => {
    const season = seasonRes() ?? null;
    const list = rows().map((item) => item.row.comp);
    if (season && list.length > 0) {
      prefetchArtwork(compsArtworkUrls(list.slice(0, 40), season), { priority: "high" });
    }
  });

  const regionLabel = () => (activePlatform() === "tft" ? "云顶之弈" : "金铲铲国服");
  const loading = () => {
    const state = data.state();
    return state === "unresolved" || state === "pending";
  };
  const subtitle = () => (data.error() || !data() ? "正在读取趋势…" : "近 3 天对比前 3 天");
  const meta = () =>
    data.error() || !data() ? undefined : `${count()} 套阵容 · 更新于 ${updatedAt() ?? clockShort()}`;

  return (
    <PageEnter>
      <PageHeader
        title="阵容趋势"
        subtitle={subtitle()}
        eyebrow={`${regionLabel()} · 当前版本`}
        meta={meta()}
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
          <ToggleGroup
            variant="outline"
            size="sm"
            value={[metric()]}
            onChange={({ value }) => {
              const next = metricOf(value[0]);
              if (next) setTrendMetric(next);
            }}
            accessibilityLabel="趋势指标"
          >
            <Each of={METRICS} key={(item) => item}>
              {(item) => (
                <ToggleGroupItem value={item()} accessibilityLabel={METRIC_ACTION_LABELS[item()]}>
                  {METRIC_LABELS[item()]}
                </ToggleGroupItem>
              )}
            </Each>
          </ToggleGroup>
        </View>
      </View>

      <If when={data.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4 w-auto">
            <AlertTitle>阵容趋势加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => data.refetch()}>
                重试
              </Button>
            </AlertAction>
          </Alert>
        )}
      </If>

      <If when={loading()}>
        <LoadingCards />
      </If>

      <If when={!loading() && !data.error() && !!data()}>
        <If
          when={rows().length > 0}
          else={
            <View class="px-6">
              <Empty class="border border-dashed border-border">
                <EmptyHeader>
                  <EmptyMedia variant="icon">
                    <Icon name="activity" />
                  </EmptyMedia>
                  <EmptyTitle>暂无趋势数据</EmptyTitle>
                  <EmptyDescription>换一个指标或稍后再看看。</EmptyDescription>
                </EmptyHeader>
              </Empty>
            </View>
          }
        >
          <Scroll class="flex-1" contentClass="gap-2 px-6 pb-6" fadingEdgeLength={12}>
            <TrendHeaderRow metric={metric()} />
            <Each of={rows()} key={(item) => item.row.comp.compId}>
              {(item) => (
                <TrendRowView
                  rank={item().rank}
                  row={item().row}
                  metric={metric()}
                  season={seasonRes() ?? null}
                  gameVersion={data()?.gameVersion ?? ""}
                />
              )}
            </Each>
          </Scroll>
        </If>
      </If>

      <EntityDialog />
    </PageEnter>
  );
}
