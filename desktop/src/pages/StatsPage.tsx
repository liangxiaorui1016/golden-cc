/** 英雄/装备/海克斯/羁绊资料库：真实图片 + 虚拟化数据表、搜索、排序与独立状态；装备/海克斯/羁绊支持悬浮预览与详情。 */
import { computed, effect, linkedSignal, List, resource, signal, Text, untracked, View, type JSX } from "nsh";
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
  HoverCard,
  Icon,
  Input,
  Select,
  type SelectItem,
} from "nsh-ui";
import { activePlatform, platformAugmentBoard, platformAugmentTask, platformHexQuality, platformSeasonData, platformStatsData, platformStatsRowKey } from "../data/platform";
import { prefetchArtwork, statsArtworkUrls } from "../data/artwork";
import { traitTierEntries, type StatDetailKind, type StatDetailRow } from "../data/statInfo";
import { errorText } from "../ui/errorText";
import { Panel, SectionHeader } from "../ui/Panel";
import { MeterBar } from "../ui/StatStrip";
import type {
  EquipStatsRow,
  HeroStatsRow,
  HexStatsRow,
  OfficialSeason,
  StatsKind,
  StatsRowMap,
  TraitStatsRow,
} from "../data/types";
import { clockShort, formatCompact, formatNumber, formatPercent, formatPlayRate } from "../format";
import { PageHeader } from "../ui/PageHeader";
import { LoadingRows } from "../ui/LoadingCards";
import { GameIcon } from "../components/GameIcon";
import { HeroPortrait } from "../components/HeroPortrait";
import { ItemIcon } from "../components/ItemIcon";
import { StatsDetail } from "../components/StatsDetail";
import { StatsPreview } from "../components/StatsPreview";
import { TraitIcon } from "../components/TraitIcon";
import { PageEnter } from "../ui/PageEnter";

type AnyRow = StatsRowMap[StatsKind];

const META: Record<StatsKind, { title: string; eyebrow: string; placeholder: string; noun: string }> = {
  hero: { title: "英雄", eyebrow: "资料库 · 棋子", placeholder: "搜索英雄…", noun: "英雄" },
  equip: { title: "装备", eyebrow: "资料库 · 成装", placeholder: "搜索装备…", noun: "装备" },
  hex: { title: "海克斯", eyebrow: "资料库 · 强化符文", placeholder: "搜索海克斯…", noun: "海克斯" },
  trait: { title: "羁绊", eyebrow: "资料库 · 羁绊", placeholder: "搜索羁绊…", noun: "羁绊" },
};

const SORT_OPTIONS: SelectItem[] = [
  { value: "avgPlacement", title: "平均排名（低→高）" },
  { value: "top4Rate", title: "前四率（高→低）" },
  { value: "topRate", title: "登顶率（高→低）" },
  { value: "playRate", title: "出场率（高→低）" },
  { value: "sampleCount", title: "场次（高→低）" },
];

function rowId(row: AnyRow, kind: StatsKind): string {
  return platformStatsRowKey(kind, row);
}

function rowName(row: AnyRow): string {
  return (row as { name?: string }).name ?? "";
}

function searchText(row: AnyRow): string {
  const parts = [rowName(row)];
  const hero = row as HeroStatsRow;
  if (Array.isArray(hero.recommendedEquips)) {
    for (const equip of hero.recommendedEquips) parts.push(equip.name);
  }
  const equip = row as EquipStatsRow;
  if (Array.isArray(equip.recommendedHeroes)) {
    for (const item of equip.recommendedHeroes) parts.push(item.name);
  }
  const hex = row as HexStatsRow;
  if (Array.isArray(hex.rounds)) parts.push(...hex.rounds);
  return parts.join(" ").toLowerCase();
}

function metric(row: AnyRow, key: string): number | null {
  const value = (row as unknown as Record<string, unknown>)[key];
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function MetricCell(props: { value: string; label?: string; class?: string }) {
  return (
    <View class={`items-end justify-center gap-0.5 ${props.class ?? ""}`}>
      <Text class="text-sm tabular-nums text-foreground">{props.value}</Text>
      <If when={props.label}>
        <Text class="text-xs text-muted-foreground">{props.label}</Text>
      </If>
    </View>
  );
}

function StatsIdentity(props: {
  row: AnyRow;
  kind: StatsKind;
  season: OfficialSeason | null;
  iconSlot?: (content: JSX.Element) => JSX.Element;
}) {
  const row = () => props.row;
  const hero = () => row() as HeroStatsRow;
  const equip = () => row() as EquipStatsRow;
  const hex = () => row() as HexStatsRow;
  const trait = () => row() as TraitStatsRow;
  const icon = (content: JSX.Element) => {
    const slot = props.iconSlot;
    return slot ? slot(content) : content;
  };
  const hexMeta = () => {
    const rounds = hex().rounds?.join(" / ") ?? "";
    if (rounds) return rounds;
    if (activePlatform() === "tft") return platformHexQuality(props.season, hex().hexId, hex().rarity, hex().name);
    return "阶段未知";
  };
  const traitThresholds = () => {
    const entries = traitTierEntries(props.season, trait().traitId, trait().name);
    const first = entries[0];
    if (!first) return "";
    const list = first["numList"];
    if (typeof list === "string" && list.trim()) {
      return list
        .split("|")
        .map((part) => part.trim())
        .filter(Boolean)
        .join(" / ");
    }
    const num = first["num"];
    return num === undefined || num === null ? "" : String(num);
  };
  return (
    <View class="min-w-0 flex-1 flex-row items-center gap-2.5">
      <If when={props.kind === "hero"}>
        <HeroPortrait
          name={hero().name}
          picture={hero().picture}
          price={hero().price}
          size={36}
        />
      </If>
      <If when={props.kind === "equip"}>
        {icon(<GameIcon name={equip().name} src={equip().picture} size={36} />)}
      </If>
      <If when={props.kind === "hex"}>
        {icon(<GameIcon name={hex().name} src={hex().icon} size={36} />)}
      </If>
      <If when={props.kind === "trait"}>
        {icon(<TraitIcon name={trait().name} picture={trait().picture} size={36} />)}
      </If>
      <View class="min-w-0 flex-1 gap-0.5">
        <Text class="truncate text-sm font-medium text-foreground">{rowName(row())}</Text>
        <If when={props.kind === "hero"}>
          <Text class="text-xs text-muted-foreground">{(hero().price ?? "—")} 费</Text>
        </If>
        <If when={props.kind === "hex" && !!hexMeta()}>
          <Text class="truncate text-xs text-muted-foreground">{hexMeta()}</Text>
        </If>
        <If when={props.kind === "trait" && !!traitThresholds()}>
          <Text class="truncate text-xs text-muted-foreground">{`激活 ${traitThresholds()}`}</Text>
        </If>
      </View>
    </View>
  );
}

function Recommended(props: { row: AnyRow; kind: StatsKind }) {
  const hero = () => props.row as HeroStatsRow;
  const equip = () => props.row as EquipStatsRow;
  return (
    <View class="w-24 flex-none flex-row items-center justify-end gap-1">
      <If when={props.kind === "hero"}>
        <Each of={(hero().recommendedEquips ?? []).slice(0, 3)} key={(item) => String(item.equipId)}>
          {(item) => <ItemIcon name={item().name} picture={item().picture} size={20} />}
        </Each>
      </If>
      <If when={props.kind === "equip"}>
        <Each of={(equip().recommendedHeroes ?? []).slice(0, 3)} key={(item) => String(item.heroId)}>
          {(item) => <HeroPortrait name={item().name} picture={item().picture} size={24} />}
        </Each>
      </If>
    </View>
  );
}

function StatsHeader(props: { kind: StatsKind }) {
  return (
    <View class="mx-2 flex-row items-center gap-2 border-b border-border px-2 pt-3 pb-2">
      <View class="min-w-0 flex-1">
        <Text class="text-xs text-muted-foreground">
          {props.kind === "hero" ? "英雄" : props.kind === "equip" ? "装备" : props.kind === "hex" ? "海克斯" : "羁绊"}
        </Text>
      </View>
      <View class="w-24 flex-none items-end">
        <Text class="text-xs text-muted-foreground">
          {props.kind === "hero" ? "推荐装备" : props.kind === "equip" ? "推荐英雄" : ""}
        </Text>
      </View>
      <Text class="w-12 flex-none text-right text-xs text-muted-foreground">均排</Text>
      <Text class="w-14 flex-none text-right text-xs text-muted-foreground">前四</Text>
      <Text class="w-14 flex-none text-right text-xs text-muted-foreground">登顶</Text>
      <Text class="w-14 flex-none text-right text-xs text-muted-foreground">出场</Text>
      <Text class="w-16 flex-none text-right text-xs text-muted-foreground">场次</Text>
    </View>
  );
}

function StatsRowContent(props: {
  row: AnyRow;
  kind: StatsKind;
  season?: OfficialSeason | null;
  iconSlot?: (content: JSX.Element) => JSX.Element;
}) {
  const row = () => props.row;
  return (
    <View class="w-full flex-row items-center gap-2">
      <StatsIdentity row={row()} kind={props.kind} season={props.season ?? null} iconSlot={props.iconSlot} />
      <Recommended row={row()} kind={props.kind} />
      <Text class="w-12 flex-none text-right text-sm font-semibold tabular-nums text-foreground">
        {formatNumber(metric(row(), "avgPlacement"))}
      </Text>
      <Text class="w-14 flex-none text-right text-sm tabular-nums text-foreground">
        {formatPercent(metric(row(), "top4Rate"))}
      </Text>
      <Text class="w-14 flex-none text-right text-sm tabular-nums text-foreground">
        {formatPercent(metric(row(), "topRate"))}
      </Text>
      <Text class="w-14 flex-none text-right text-sm tabular-nums text-foreground">
        {formatPlayRate(metric(row(), "playRate"))}
      </Text>
      <Text class="w-16 flex-none text-right text-sm tabular-nums text-muted-foreground">
        {formatCompact(metric(row(), "sampleCount"))}
      </Text>
    </View>
  );
}

function StatsRow(props: {
  row: AnyRow;
  kind: StatsKind;
  season: OfficialSeason | null;
  onOpen?: () => void;
}) {
  const row = () => props.row;
  const triggerIcon = (content: JSX.Element) => (
    <HoverCard
      class="w-96"
      openDelay={180}
      closeDelay={120}
      placement="right"
      align="start"
      trigger={
        <View class="flex-none" accessibilityLabel={`预览${rowName(row())}`}>
          {content}
        </View>
      }
    >
      <StatsPreview
        kind={props.kind as StatDetailKind}
        row={row() as StatDetailRow}
        season={props.season}
      />
    </HoverCard>
  );
  return (
    <If
      when={props.kind === "hero"}
      else={
        <Button
          variant="ghost"
          size="sm"
          accessibilityLabel={`查看${rowName(row())}`}
          onPress={() => props.onOpen?.()}
          class="h-14 w-full flex-row items-center justify-start gap-2 rounded-none border-b border-border px-2 text-left transition-colors duration-150 hover:bg-muted/40 active:opacity-90 motion-reduce:transition-none"
        >
          <StatsRowContent row={row()} kind={props.kind} season={props.season} iconSlot={triggerIcon} />
        </Button>
      }
    >
      <View class="h-14 flex-row items-center gap-2 border-b border-border px-2">
        <StatsRowContent row={row()} kind={props.kind} season={props.season} />
      </View>
    </If>
  );
}

export function StatsPage(props: { kind: StatsKind }) {
  const kind = () => props.kind;
  const meta = () => META[kind()];
  const updatedAt = signal<string | null>(null);
  const data = resource(() => `${activePlatform()}:${kind()}`, async (key, { signal }) => {
    const current = kind();
    const result = await platformStatsData(current, signal);
    updatedAt.set(clockShort());
    return result;
  });
  const seasonRes = resource(() => `${activePlatform()}:${kind()}`, async (_key, { signal }) =>
    kind() === "hero" ? null : platformSeasonData(signal),
  );
  const season = () => seasonRes() ?? null;
  const query = signal("");
  const sortKey = signal("avgPlacement");
  const selectedId = linkedSignal<string | null>(() => {
    kind();
    return null;
  });
  const tftHex = () => activePlatform() === "tft" && kind() === "hex";
  const augment = () => platformAugmentTask();
  const startAugment = () => {
    void platformAugmentBoard().catch(() => undefined);
  };

  const rows = computed(() => {
    const current = kind();
    const q = query().trim().toLowerCase();
    const key = sortKey();
    let list = [...(data() ?? [])].filter((row) => !q || searchText(row).includes(q));
    list.sort((left, right) => {
      const l = metric(left, key);
      const r = metric(right, key);
      const lv = l === null ? (key === "avgPlacement" ? 999 : -1) : l;
      const rv = r === null ? (key === "avgPlacement" ? 999 : -1) : r;
      if (lv === rv) return rowName(left).localeCompare(rowName(right));
      return key === "avgPlacement" ? lv - rv : rv - lv;
    });
    return list;
  });

  effect(() => {
    const current = rows();
    if (current.length > 0) {
      prefetchArtwork(statsArtworkUrls(current.slice(0, 80)), { priority: "high" });
    }
  });

  const augmentStamp = signal(untracked(() => augment().stamp));
  effect(() => {
    const stamp = augment().stamp;
    if (stamp > untracked(augmentStamp)) {
      augmentStamp.set(stamp);
      data.refetch();
    }
  });

  const selectedRow = computed(() => {
    const id = selectedId();
    if (!id) return null;
    return (data() ?? []).find((row) => rowId(row, kind()) === id) ?? null;
  });

  const loading = () => {
    const state = data.state();
    return state === "unresolved" || state === "pending";
  };

  const subtitle = () => {
    const result = data();
    if (!result) return "正在读取统计…";
    return `${result.length} 条`;
  };

  const emptyText = () => {
    const q = query().trim();
    return q ? `没有匹配“${q}”的${meta().noun}` : `暂无${meta().noun}数据`;
  };

  const clear = () => query.set("");

  const showAugment = () =>
    tftHex() && !loading() && !data.error() && (data() ?? []).length === 0;

  const augmentPercent = () => {
    const task = augment();
    if (task.total <= 0) return 0;
    return (task.done / task.total) * 100;
  };

  return (
    <PageEnter>
      <If when={selectedRow()}>
        {(row) => (
          <StatsDetail
            kind={kind() as StatDetailKind}
            row={row() as StatDetailRow}
            season={season()}
            onBack={() => selectedId.set(null)}
          />
        )}
      </If>

      <If when={!selectedRow()}>
        <PageHeader
          title={meta().title}
          eyebrow={meta().eyebrow}
          subtitle={subtitle()}
          meta={updatedAt() ? `更新于 ${updatedAt()}` : undefined}
          actions={
            <View class="flex-row items-center gap-2">
              <If when={tftHex() && (data() ?? []).length > 0}>
                <Button
                  variant="ghost"
                  size="sm"
                  loading={augment().running}
                  onPress={startAugment}
                >
                  重新统计
                </Button>
              </If>
              <Button
                variant="ghost"
                size="sm"
                loading={data.state() === "refreshing"}
                onPress={() => data.refetch()}
              >
                刷新
              </Button>
            </View>
          }
        />

        <If when={!showAugment()}>
          <View class="px-6 pb-4">
            <View class="flex-row flex-wrap items-center gap-2 rounded-2xl border border-border bg-card p-3">
              <View class="min-w-48 flex-1">
                <Input
                  size="sm"
                  placeholder={meta().placeholder}
                  accessibilityLabel={`搜索${meta().noun}`}
                  value={query()}
                  onChange={({ value }) => query.set(value)}
                />
              </View>
              <Select
                class="w-48"
                size="sm"
                items={SORT_OPTIONS}
                value={sortKey()}
                onChange={({ value }) => sortKey.set(value ?? "avgPlacement")}
                accessibilityLabel="排序方式"
              />
            </View>
          </View>
        </If>

        <If when={data.error()}>
          {(error) => (
            <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4 w-auto">
              <AlertTitle>{meta().noun}数据加载失败</AlertTitle>
              <AlertDescription>{errorText(error())}</AlertDescription>
              <AlertAction>
                <Button variant="outline" size="sm" onPress={() => data.refetch()}>重试</Button>
              </AlertAction>
            </Alert>
          )}
        </If>

        <If when={loading()}>
          <LoadingRows />
        </If>

        <If when={showAugment()}>
          <Panel class="mx-6 mb-6 gap-3 p-5">
            <SectionHeader title="强化符文排行" accent="bg-chart-3" />
            <If when={augment().running}>
              <Text class="text-sm leading-6 text-muted-foreground">
                {`正在统计 ${augment().done}/${augment().total} 个强化符文，首次约 9 分钟。可以先去其它页面，回到这里会接着显示进度，统计完成自动出榜。`}
              </Text>
              <MeterBar value={augmentPercent()} tone="bg-chart-3" />
            </If>
            <If when={!augment().running}>
              <Text class="text-sm leading-6 text-muted-foreground">
                云顶没有现成的强化符文排行接口，需要按当前版本逐个统计每个强化符文的对局数据，首次约 9 分钟。结果按版本和日期记在本机，24 小时内再次打开可直接查看。
              </Text>
              <View class="flex-row items-center gap-2">
                <Button size="sm" onPress={startAugment}>
                  开始统计
                </Button>
              </View>
            </If>
            <If when={!!augment().error}>
              <View class="gap-1">
                <Text class="text-sm font-medium text-down">统计中断</Text>
                <Text class="text-sm text-muted-foreground">{errorText(augment().error)}</Text>
              </View>
            </If>
          </Panel>
        </If>

        <If when={!loading() && !data.error() && !!data() && !showAugment()}>
          <If
            when={rows().length > 0}
            else={
              <Empty class="mx-6 mb-6 border border-dashed border-border">
                <EmptyHeader>
                  <EmptyMedia variant="icon">
                    <Icon name="search" />
                  </EmptyMedia>
                  <EmptyTitle>{emptyText()}</EmptyTitle>
                  <EmptyDescription>换一个关键词，或清除搜索条件。</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                  <Button variant="outline" size="sm" onPress={clear}>清除搜索</Button>
                </EmptyContent>
              </Empty>
            }
          >
            <View class="mx-6 mb-6 min-h-0 flex-1 flex-col overflow-hidden rounded-2xl border border-border bg-card">
              <StatsHeader kind={kind()} />
              <List
                each={rows()}
                keyExtractor={(row) => rowId(row, kind())}
                estimatedItemSize={58}
                contentClass="px-2 pb-2"
                class="min-h-0 flex-1"
              >
                {(row) => (
                  <StatsRow
                    row={row()}
                    kind={kind()}
                    season={season()}
                    onOpen={() => selectedId.set(rowId(row(), kind()))}
                  />
                )}
              </List>
            </View>
          </If>
        </If>
      </If>
    </PageEnter>
  );
}
