/** 总览：当前赛季、强势阵容、资料榜单与官方公告的一页式入口。 */
import { computed, effect, resource, Scroll, signal, Text, untracked, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Badge,
  Button,
  Icon,
  type IconName,
} from "nsh-ui";
import {
  activePlatform,
  platformAugmentTask,
  platformCompRankData,
  platformNewsData,
  platformOverview,
  platformSeasonData,
  platformStatsData,
  platformStatsRowKey,
  platformSupports,
} from "../data/platform";
import { compsArtworkUrls, prefetchArtwork, statsArtworkUrls } from "../data/artwork";
import { compVisible } from "../data/dataj";
import type { EntityRef } from "../data/entity";
import type {
  EquipStatsRow,
  HeroStatsRow,
  HexStatsRow,
  OfficialSeason,
  StatsKind,
  StatsRowMap,
  TraitStatsRow,
} from "../data/types";
import { clockShort, formatCompact, formatNumber, formatPercent, formatPlayRate, timeShort } from "../format";
import { favorites } from "../favorites";
import { PageHeader } from "../ui/PageHeader";
import { Panel, SectionHeader } from "../ui/Panel";
import { LoadingCards } from "../ui/LoadingCards";
import { errorText } from "../ui/errorText";
import { newsBadge } from "../newsMeta";
import { CompCard } from "../components/CompCard";
import { EntityDialog } from "../components/EntityDialog";
import { EntityHover } from "../components/EntityHover";
import { HeroPortrait } from "../components/HeroPortrait";
import { GameIcon } from "../components/GameIcon";
import { TraitIcon } from "../components/TraitIcon";
import { buildCompView, compHeroPicture } from "../components/compView";
import {
  goComps,
  goExplorer,
  goFavorites,
  goNews,
  goOfficial,
  goStats,
  openComp,
  openNews,
} from "../store";
import { PageEnter } from "../ui/PageEnter";

type AnyRow = StatsRowMap[StatsKind];

function rowName(row: AnyRow): string {
  return (row as { name?: string }).name ?? "";
}

function rowMetric(row: AnyRow, key: string): number | null {
  const value = (row as unknown as Record<string, unknown>)[key];
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function topRows(kind: StatsKind, rows: AnyRow[] | undefined, limit = 5): AnyRow[] {
  const sorted = [...(rows ?? [])].sort(
    (left, right) => (rowMetric(right, "playRate") ?? -1) - (rowMetric(left, "playRate") ?? -1),
  );
  const seen = new Set<string>();
  const out: AnyRow[] = [];
  for (const row of sorted) {
    const name = rowName(row);
    if (!name || seen.has(name)) continue;
    seen.add(name);
    out.push(row);
    if (out.length >= limit) break;
  }
  return out;
}

function QuickTile(props: {
  icon: IconName;
  title: string;
  tone: string;
  ink: string;
  badge?: string;
  onPress: () => void;
}) {
  return (
    <Button
      variant="outline"
      size="md"
      accessibilityLabel={`打开${props.title}`}
      onPress={props.onPress}
      class="h-auto min-w-[210px] flex-1 flex-row items-center justify-start gap-3 rounded-2xl border-border bg-card px-3 py-3 text-left"
    >
      <View class={`size-10 flex-none items-center justify-center rounded-xl ${props.tone}`}>
        <Icon name={props.icon} size="md" class={props.ink} />
      </View>
      <View class="min-w-0 flex-1 gap-0.5">
        <View class="flex-row items-center gap-1.5">
          <Text class="flex-none text-sm font-semibold text-foreground">{props.title}</Text>
          <If when={props.badge}>
            <Badge variant="secondary" class="tabular-nums">
              {props.badge}
            </Badge>
          </If>
        </View>
      </View>
      <Icon name="chevron-right" size="sm" class="flex-none text-muted-foreground" />
    </Button>
  );
}

function HeroStat(props: { label: string; value: string }) {
  return (
    <View class="flex-row items-baseline gap-1.5 rounded-full bg-hero-foreground/10 px-3 py-1">
      <Text class="text-xs text-hero-muted">{props.label}</Text>
      <Text class="text-xs font-semibold tabular-nums text-hero-foreground">{props.value}</Text>
    </View>
  );
}

function TopPanel(props: {
  title: string;
  kind: StatsKind;
  rows: AnyRow[] | undefined;
  season: OfficialSeason | null;
  onMore: () => void;
}) {
  const top = () => topRows(props.kind, props.rows);
  const entityOf = (row: AnyRow): EntityRef => {
    if (props.kind === "hero") {
      const hero = row as HeroStatsRow;
      return { kind: "hero", id: String(hero.heroId ?? ""), name: hero.name, picture: hero.picture, price: hero.price };
    }
    if (props.kind === "equip") {
      const equip = row as EquipStatsRow;
      return { kind: "equip", id: String(equip.equipId ?? ""), name: equip.name, picture: equip.picture };
    }
    if (props.kind === "hex") {
      const hex = row as HexStatsRow;
      return { kind: "hex", id: String(hex.hexId ?? ""), name: hex.name, picture: hex.icon };
    }
    const trait = row as TraitStatsRow;
    return { kind: "trait", id: String(trait.traitId ?? ""), name: trait.name, picture: trait.picture };
  };
  const accent = () =>
    props.kind === "hero"
      ? "bg-chart-1"
      : props.kind === "equip"
        ? "bg-chart-4"
        : props.kind === "hex"
          ? "bg-chart-3"
          : "bg-chart-2";
  return (
    <Panel class="min-w-[250px] flex-1 gap-2 p-4">
      <SectionHeader
        title={props.title}
        accent={accent()}
        action={
          <Button variant="ghost" size="sm" accessibilityLabel={`查看全部${props.title}`} onPress={props.onMore}>
            全部
          </Button>
        }
      />
      <If
        when={top().length > 0}
        else={<Text class="py-4 text-center text-xs text-muted-foreground">暂无数据</Text>}
      >
        <View class="gap-1">
          <View class="flex-row items-center gap-2 border-b border-border pb-1">
            <View class="min-w-0 flex-1" />
            <Text class="w-16 flex-none text-right text-xs text-muted-foreground">前四率</Text>
            <Text class="w-14 flex-none text-right text-xs text-muted-foreground">出场率</Text>
          </View>
          <Each of={top()} key={(row) => platformStatsRowKey(props.kind, row)}>
            {(row, index) => (
              <View class="h-10 flex-row items-center gap-2">
                <Text class="w-4 flex-none text-xs tabular-nums text-muted-foreground">
                  {index() + 1}
                </Text>
                <EntityHover season={props.season} entity={entityOf(row())}>
                  <If when={props.kind === "hero"}>
                    <HeroPortrait
                      name={rowName(row())}
                      picture={(row() as HeroStatsRow).picture}
                      price={(row() as HeroStatsRow).price}
                      size={30}
                    />
                  </If>
                  <If when={props.kind === "equip"}>
                    <GameIcon name={rowName(row())} src={(row() as EquipStatsRow).picture} size={30} />
                  </If>
                  <If when={props.kind === "hex"}>
                    <GameIcon name={rowName(row())} src={(row() as HexStatsRow).icon} size={30} />
                  </If>
                  <If when={props.kind === "trait"}>
                    <TraitIcon name={rowName(row())} picture={(row() as TraitStatsRow).picture} size={30} />
                  </If>
                </EntityHover>
                <Text class="min-w-0 flex-1 truncate text-sm text-foreground">{rowName(row())}</Text>
                <Text class="w-16 flex-none text-right text-sm tabular-nums text-foreground">
                  {formatPercent(rowMetric(row(), "top4Rate"))}
                </Text>
                <Text class="w-14 flex-none text-right text-xs tabular-nums text-muted-foreground">
                  {formatPlayRate(rowMetric(row(), "playRate"))}
                </Text>
              </View>
            )}
          </Each>
        </View>
      </If>
    </Panel>
  );
}

export function Home() {
  const updatedAt = signal<string | null>(null);
  const regionLabel = () => (activePlatform() === "tft" ? "云顶之弈" : "金铲铲国服");
  const rankRes = resource(() => activePlatform(), async (_platform, { signal, refetching }) => {
    const result = await platformCompRankData(signal, refetching);
    updatedAt.set(clockShort());
    return result;
  });
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal, refetching }) =>
    platformSeasonData(signal, refetching),
  );
  const statsRes = resource(() => activePlatform(), async (_platform, { signal }) => {
    const withHex = platformSupports("statsHex");
    const [hero, equip, trait, hex] = await Promise.all([
      platformStatsData("hero", signal),
      platformStatsData("equip", signal),
      platformStatsData("trait", signal),
      withHex ? platformStatsData("hex", signal) : Promise.resolve([] as HexStatsRow[]),
    ]);
    updatedAt.set(clockShort());
    return { hero, equip, hex, trait };
  });
  const newsRes = resource(() => activePlatform(), async (_platform, { signal }) => {
    if (!platformSupports("news")) return null;
    const result = await platformNewsData(0, 4, signal);
    updatedAt.set(clockShort());
    return result;
  });
  const overviewRes = resource(() => activePlatform(), async (current, { signal }) =>
    current === "tft" ? platformOverview(signal) : null,
  );

  const overview = () => {
    const outcome = overviewRes();
    return outcome && outcome.supported ? outcome.data?.overview ?? null : null;
  };

  const topComps = computed(() => {
    const order: Record<string, number> = { S: 0, A: 1, B: 2, C: 3, D: 4 };
    const tierRank = (tier: string | null | undefined) => (tier ? (order[tier.toUpperCase()] ?? 9) : 10);
    return compVisible(rankRes()?.comps ?? [])
      .sort(
        (left, right) =>
          tierRank(left.tier) - tierRank(right.tier) || (left.avgPlacement ?? 99) - (right.avgPlacement ?? 99),
      )
      .slice(0, 4);
  });

  const compCount = computed(() => compVisible(rankRes()?.comps ?? []).length);

  const latestNews = computed(() =>
    (newsRes()?.items ?? []).slice(0, 4).map((item) => ({ id: item.id, item, badge: newsBadge(item.title) })),
  );

  const loadingRank = () => {
    const state = rankRes.state();
    return state === "unresolved" || state === "pending";
  };
  const loadingStats = () => {
    const state = statsRes.state();
    return state === "unresolved" || state === "pending";
  };
  const loadingNews = () => {
    const state = newsRes.state();
    return state === "unresolved" || state === "pending";
  };
  const refreshing = () =>
    rankRes.state() === "refreshing" || statsRes.state() === "refreshing" || newsRes.state() === "refreshing";

  const refreshAll = () => {
    rankRes.refetch();
    seasonRes.refetch();
    statsRes.refetch();
    newsRes.refetch();
  };

  const season = (): OfficialSeason | null => seasonRes() ?? null;

  const showHexPanel = () =>
    platformSupports("statsHex") && (activePlatform() === "jcc" || (statsRes()?.hex ?? []).length > 0);

  const augmentStamp = signal(untracked(() => platformAugmentTask().stamp));
  effect(() => {
    const stamp = platformAugmentTask().stamp;
    if (stamp > untracked(augmentStamp)) {
      augmentStamp.set(stamp);
      statsRes.refetch();
    }
  });

  effect(() => {
    const currentSeason = season();
    const urls: string[] = [];
    if (currentSeason) urls.push(...compsArtworkUrls(topComps(), currentSeason));
    const stats = statsRes();
    if (stats) {
      urls.push(
        ...statsArtworkUrls(topRows("hero", stats.hero, 8)),
        ...statsArtworkUrls(topRows("equip", stats.equip, 8)),
        ...statsArtworkUrls(topRows("hex", stats.hex, 8)),
        ...statsArtworkUrls(topRows("trait", stats.trait, 8)),
      );
    }
    if (urls.length > 0) prefetchArtwork(urls, { priority: "high" });
  });

  const heroArt = computed(() => {
    const comp = topComps()[0];
    if (!comp) return [];
    return buildCompView(comp)
      .sortedHeroes.slice(0, 4)
      .map((hero) => ({
        key: hero.id,
        id: hero.heroId,
        name: hero.heroName,
        picture: compHeroPicture(hero, season()),
        price: hero.price,
        star: hero.heroStarNum,
      }));
  });

  return (
    <PageEnter>
      <PageHeader
        title="总览"
        eyebrow={`${regionLabel()} · 当前版本`}
        meta={updatedAt() ? `更新于 ${updatedAt()}` : undefined}
        actions={
          <Button variant="ghost" size="sm" loading={refreshing()} onPress={refreshAll}>
            刷新全部
          </Button>
        }
      />

      <Scroll class="flex-1" contentClass="gap-6 px-6 pb-6 pt-4" fadingEdgeLength={12}>
        <View class="relative overflow-hidden rounded-2xl border border-hero-border bg-linear-to-br from-hero-from to-hero-to">
          <View class="absolute left-6 right-6 top-0 h-px bg-hero-accent/40" />
          <View class="flex-row flex-wrap items-center gap-5 px-6 py-6">
            <View class="min-w-[280px] flex-1 gap-1.5">
              <View class="flex-row items-center gap-2">
                <Text class="text-xs font-medium tracking-wide text-hero-muted">赛季概览</Text>
                <View class="rounded-full bg-hero-accent/20 px-2 py-0.5">
                  <Text class="text-xs font-semibold text-hero-accent">当前版本</Text>
                </View>
              </View>
              <Text class="font-heading text-2xl font-semibold leading-8 tracking-tight text-hero-foreground">
                {season()?.seasonName ?? "当前赛季"}
              </Text>
              <Text class="text-sm text-hero-muted">
                {regionLabel()} · {topComps()[0]?.name ?? "正在读取强势阵容"}
              </Text>
              <View class="flex-row flex-wrap gap-2 pt-1">
                <If when={overview()}>
                  {() => (
                    <HeroStat label="对局" value={formatCompact(overview()?.totalGames ?? null)} />
                  )}
                </If>
                <HeroStat label="阵容" value={rankRes() ? `${compCount()} 套` : "—"} />
                <HeroStat label="英雄" value={statsRes() ? `${statsRes()?.hero.length ?? 0} 位` : "—"} />
                <HeroStat label="装备" value={statsRes() ? `${statsRes()?.equip.length ?? 0} 件` : "—"} />
              </View>
            </View>
            <View class="flex-row flex-wrap items-center gap-5">
              <If when={heroArt().length > 0}>
                <View class="flex-row items-end gap-1.5">
                  <Each of={heroArt()} key={(hero) => hero.key}>
                    {(hero) => (
                      <EntityHover
                        season={season()}
                        entity={{ kind: "hero", id: hero().id, name: hero().name, picture: hero().picture, price: hero().price }}
                      >
                        <HeroPortrait
                          name={hero().name}
                          picture={hero().picture}
                          price={hero().price}
                          star={hero().star}
                          size={58}
                        />
                      </EntityHover>
                    )}
                  </Each>
                </View>
              </If>
              <Button variant="secondary" size="sm" onPress={goComps}>
                查看强势阵容
              </Button>
            </View>
          </View>
        </View>

        <View class="flex-row flex-wrap gap-2">
          <If when={platformSupports("explorer")}>
            <QuickTile
              icon="search"
              title="数据检索"
              tone="bg-chart-1/10"
              ink="text-chart-1"
              onPress={goExplorer}
            />
          </If>
          <If when={platformSupports("officialLineups")}>
            <QuickTile
              icon="archive"
              title="推荐阵容"
              tone="bg-chart-2/10"
              ink="text-chart-2"
              onPress={goOfficial}
            />
          </If>
          <If when={platformSupports("news")}>
            <QuickTile
              icon="info"
              title="公告"
              tone="bg-gold/10"
              ink="text-gold"
              onPress={goNews}
            />
          </If>
          <QuickTile
            icon="check"
            title="我的收藏"
            tone="bg-chart-3/10"
            ink="text-chart-3"
            badge={`${compVisible(favorites().comps).length + favorites().official.length}`}
            onPress={goFavorites}
          />
        </View>

        <View class="gap-3">
          <SectionHeader
            title="当前版本强势阵容"
            action={
              <Button variant="ghost" size="sm" onPress={goComps}>查看全部</Button>
            }
          />
          <If when={rankRes.error()}>
            {(error) => (
              <Alert variant="destructive" icon="octagon-x">
                <AlertTitle>阵容数据加载失败</AlertTitle>
                <AlertDescription>{errorText(error())}</AlertDescription>
                <AlertAction>
                  <Button variant="outline" size="sm" onPress={() => rankRes.refetch()}>重试</Button>
                </AlertAction>
              </Alert>
            )}
          </If>
          <If when={loadingRank() && !rankRes.error()}>
            <LoadingCards class="px-0 pb-0" />
          </If>
          <If when={!rankRes.error() && !loadingRank() && topComps().length > 0}>
            <View class="flex-row flex-wrap gap-4">
              <Each of={topComps()} key={(comp) => comp.compId}>
                {(comp) => (
                  <CompCard
                    comp={comp()}
                    season={season()}
                    onOpen={() => openComp(comp().compId, rankRes()?.gameVersion ?? "", comp().name)}
                  />
                )}
              </Each>
            </View>
          </If>
        </View>

        <View class="gap-3">
          <SectionHeader title="资料榜单" />
          <If when={statsRes.error()}>
            {(error) => (
              <Alert variant="destructive" icon="octagon-x">
                <AlertTitle>资料榜单加载失败</AlertTitle>
                <AlertDescription>{errorText(error())}</AlertDescription>
                <AlertAction>
                  <Button variant="outline" size="sm" onPress={() => statsRes.refetch()}>重试</Button>
                </AlertAction>
              </Alert>
            )}
          </If>
          <If when={loadingStats() && !statsRes.error()}>
            <LoadingCards class="px-0 pb-0" />
          </If>
          <If when={!!statsRes() && !statsRes.error()}>
            <View class="flex-row flex-wrap gap-4">
              <TopPanel title="英雄" kind="hero" rows={statsRes()?.hero as AnyRow[] | undefined} season={season()} onMore={() => goStats("hero")} />
              <TopPanel title="装备" kind="equip" rows={statsRes()?.equip as AnyRow[] | undefined} season={season()} onMore={() => goStats("equip")} />
              <If when={showHexPanel()}>
                <TopPanel title="海克斯" kind="hex" rows={statsRes()?.hex as AnyRow[] | undefined} season={season()} onMore={() => goStats("hex")} />
              </If>
              <TopPanel title="羁绊" kind="trait" rows={statsRes()?.trait as AnyRow[] | undefined} season={season()} onMore={() => goStats("trait")} />
            </View>
          </If>
        </View>

        <If when={platformSupports("news")}>
        <View class="gap-3">
          <SectionHeader
            title="最新公告"
            action={
              <Button variant="ghost" size="sm" onPress={goNews}>全部公告</Button>
            }
          />
          <If when={newsRes.error()}>
            {(error) => (
              <Alert variant="destructive" icon="octagon-x">
                <AlertTitle>公告加载失败</AlertTitle>
                <AlertDescription>{errorText(error())}</AlertDescription>
                <AlertAction>
                  <Button variant="outline" size="sm" onPress={() => newsRes.refetch()}>重试</Button>
                </AlertAction>
              </Alert>
            )}
          </If>
          <If when={loadingNews() && !newsRes.error()}>
            <LoadingCards class="px-0 pb-0" />
          </If>
          <If when={!newsRes.error() && !loadingNews()}>
            <Panel class="gap-1 p-2">
              <If
                when={latestNews().length > 0}
                else={<Text class="px-2 py-3 text-sm text-muted-foreground">暂无公告</Text>}
              >
                <Each of={latestNews()} key={(row) => row.id}>
                  {(row) => (
                    <Button
                      variant="ghost"
                      size="sm"
                      accessibilityLabel={`查看公告${row().item.title}`}
                      onPress={() => openNews(row().item.id, row().item.title)}
                      class="h-auto w-full flex-row items-center justify-start gap-3 rounded-lg px-2 py-2 text-left"
                    >
                      <Text class="w-20 flex-none text-xs tabular-nums text-muted-foreground">
                        {timeShort(row().item.publishTime || row().item.created).slice(0, 10)}
                      </Text>
                      <Badge
                        variant="outline"
                        class={`flex-none ${row().badge.rootClass}`}
                        labelClass={row().badge.labelClass}
                      >
                        {row().badge.label}
                      </Badge>
                      <Text class="min-w-0 flex-1 truncate text-sm text-foreground">{row().item.title}</Text>
                      <Icon name="chevron-right" size="xs" class="text-muted-foreground" />
                    </Button>
                  )}
                </Each>
              </If>
            </Panel>
          </If>
        </View>
        </If>

      </Scroll>

      <EntityDialog />
    </PageEnter>
  );
}
