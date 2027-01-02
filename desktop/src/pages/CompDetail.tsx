/** 阵容详情：站位棋盘、名次分布、阵容码、羁绊、装备与补充数据区块。 */
import { Clipboard, effect, resource, Scroll, Text, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Button,
  Spinner,
  toast,
} from "nsh-ui";
import { activePlatform, platformCompDetailData, platformSeasonData } from "../data/platform";
import { compShortSamples } from "../data/dataj";
import { compsArtworkUrls, prefetchArtwork } from "../data/artwork";
import { formatCompact, formatNumber, formatPercent, formatPlayRate } from "../format";
import { Panel, SectionHeader } from "../ui/Panel";
import { EmptyHint } from "../ui/EmptyHint";
import { StatStrip } from "../ui/StatStrip";
import { errorText } from "../ui/errorText";
import { Board } from "../components/Board";
import { EntityDialog } from "../components/EntityDialog";
import { EntityHover } from "../components/EntityHover";
import { TierBadge } from "../components/TierBadge";
import { TraitIcon } from "../components/TraitIcon";
import { DistributionBars } from "../components/DistributionBars";
import { CompBattleBuilds, CompTrend, Roster } from "../components/DetailExtra";
import { CompEquipStats, CompHeroStats, CompHexStats } from "../components/DetailSections";
import { boardUnitsFromComp, compTraitPicture } from "../components/compView";
import { isFavoriteComp, toggleFavoriteComp } from "../favorites";
import { backFromComp, compBackLabel } from "../store";
import { PageEnter } from "../ui/PageEnter";

function avgTone(value: number | null | undefined): "default" | "up" | "down" {
  if (value === null || value === undefined || Number.isNaN(value)) return "default";
  if (value < 3.5) return "up";
  if (value > 4.5) return "down";
  return "default";
}

export function CompDetail(props: { compId: string; gameVersion: string; title: string }) {
  const detail = resource(() => activePlatform(), async (_platform, { signal, refetching }) =>
    platformCompDetailData(props.compId, props.gameVersion, signal, refetching),
  );
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) =>
    platformSeasonData(signal),
  );

  effect(() => {
    const current = detail();
    const season = seasonRes() ?? null;
    if (current && season) {
      prefetchArtwork(compsArtworkUrls([current], season), { priority: "high" });
    }
  });

  const comp = () => detail();
  const season = () => seasonRes() ?? null;
  const hasBoard = () =>
    activePlatform() === "tft" ? (comp()?.heroes ?? []).some((hero) => !!hero.position) : true;
  const hasDistribution = () =>
    activePlatform() === "tft" ? (comp()?.placementDistribution ?? []).length > 0 : true;

  const meta = () => {
    if (!comp()) return "正在读取阵容详情…";
    return `${formatCompact(comp()?.sampleCount)} 场`;
  };

  const copyCode = async () => {
    const code = comp()?.gameCode;
    if (!code) return;
    try {
      const result = await Clipboard.writeText(code);
      toast(result === "failed" ? "复制失败，请手动选择阵容码" : "已复制阵容码");
    } catch {
      toast("复制失败，请手动选择阵容码");
    }
  };

  return (
    <PageEnter>
      <View class="flex-row items-center gap-2 border-b border-border px-6 py-4">
        <Button
          variant="ghost"
          iconOnly
          icon="chevron-left"
          accessibilityLabel={compBackLabel()}
          onPress={backFromComp}
        />
        <View class="min-w-0 flex-1 gap-0.5">
          <View class="flex-row items-center gap-2">
            <Text role="header" class="truncate text-xl font-semibold text-foreground">
              {comp()?.name ?? props.title}
            </Text>
            <If when={comp()}>{(item) => <TierBadge tier={item().tier} />}</If>
          </View>
          <Text class="text-sm text-muted-foreground">{meta()}</Text>
        </View>
        <If when={seasonRes.error()}>
          <Text class="text-xs text-muted-foreground">图标加载失败，已用首字占位</Text>
        </If>
        <If when={comp()?.gameCode}>
          <Button
            variant="outline"
            size="sm"
            icon="copy"
            accessibilityLabel="复制阵容码"
            onPress={copyCode}
          >
            复制阵容码
          </Button>
        </If>
        <If when={comp()}>
          {(item) => (
            <Button
              variant="outline"
              size="sm"
              icon={isFavoriteComp(props.compId) ? "check" : "plus"}
              accessibilityLabel={isFavoriteComp(props.compId) ? "取消收藏阵容" : "收藏阵容"}
              onPress={() => {
                const added = toggleFavoriteComp({
                  compId: props.compId,
                  gameVersion: props.gameVersion,
                  name: item().name,
                  tier: item().tier,
                  avgPlacement: item().avgPlacement,
                  top4Rate: item().top4Rate,
                  sampleCount: item().sampleCount,
                });
                toast(added ? "已收藏阵容" : "已取消收藏");
              }}
            >
              {isFavoriteComp(props.compId) ? "已收藏" : "收藏"}
            </Button>
          )}
        </If>
      </View>

      <If when={detail.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mt-4 w-auto">
            <AlertTitle>阵容详情加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => detail.refetch()}>重试</Button>
            </AlertAction>
          </Alert>
        )}
      </If>

      <If when={detail.state() === "unresolved" || detail.state() === "pending"}>
        <View class="flex-1 items-center justify-center gap-3" accessibilityLabel="阵容详情加载中" accessibilityState={{ busy: true }}>
          <Spinner size="lg" />
          <Text class="text-sm text-muted-foreground">正在读取阵容详情…</Text>
        </View>
      </If>

      <If when={comp()}>
        {(item) => (
          <Scroll class="flex-1" contentClass="gap-4 p-6 pt-4" fadingEdgeLength={12}>
            <If when={compShortSamples(item().sampleCount)}>
              <Alert variant="warning" icon="triangle-alert" class="w-auto">
                <AlertTitle>
                  {`样本不足（仅 ${formatCompact(item().sampleCount)} 场），已从榜单隐藏`}
                </AlertTitle>
              </Alert>
            </If>
            <StatStrip
              items={[
                { label: "平均排名", value: formatNumber(item().avgPlacement), tone: avgTone(item().avgPlacement) },
                { label: "前四率", value: formatPercent(item().top4Rate) },
                { label: "登顶率", value: formatPercent(item().topRate) },
                { label: "出场率", value: formatPlayRate(item().pickRate) },
                { label: "场次", value: formatCompact(item().sampleCount) },
              ]}
            />

            <View class="flex-row flex-wrap gap-4">
              <View class="min-w-[420px] flex-1 gap-4">
                <If when={hasBoard()}>
                  <Panel class="gap-3 p-4">
                    <SectionHeader title="站位棋盘" />
                    <Board units={boardUnitsFromComp(item(), season())} season={season()} />
                    <Text class="text-xs text-muted-foreground">
                      描边表示费用 · 角标为推荐装备
                    </Text>
                  </Panel>
                </If>
                <Roster comp={item()} season={season()} />
              </View>

              <View class="w-72 flex-none gap-4">
                <Panel class="gap-2.5 p-4">
                  <SectionHeader title="羁绊" />
                  <If when={item().traits.length > 0} else={<EmptyHint text="暂无羁绊数据" />}>
                    <View class="flex-row flex-wrap gap-2">
                      <Each of={item().traits} key={(trait) => trait.id}>
                        {(trait) => (
                          <EntityHover season={season()} entity={{ kind: "trait", id: trait().id, name: trait().name }}>
                            <View class="flex-row items-center gap-1.5 rounded-full border border-border bg-background px-2 py-1">
                              <TraitIcon name={trait().name} picture={compTraitPicture(trait().id, season())} size={22} />
                              <Text class="text-xs text-foreground">{trait().name}</Text>
                            </View>
                          </EntityHover>
                        )}
                      </Each>
                    </View>
                  </If>
                </Panel>

                <If when={hasDistribution()}>
                  <Panel class="gap-2 p-4">
                    <SectionHeader title="名次分布" />
                    <DistributionBars
                      entries={item().placementDistribution}
                      sampleCount={item().sampleCount}
                    />
                  </Panel>
                </If>

                <If when={item().gameCode}>
                  <Panel class="gap-2 p-4">
                    <SectionHeader
                      title="阵容码"
                      action={
                        <Button
                          variant="outline"
                          size="xs"
                          icon="copy"
                          accessibilityLabel="复制文本区阵容码"
                          onPress={copyCode}
                        >
                          复制
                        </Button>
                      }
                    />
                    <View selectable class="rounded-lg border border-border bg-background px-3 py-2">
                      <Text class="font-mono text-sm text-card-foreground">{item().gameCode}</Text>
                    </View>
                  </Panel>
                </If>
              </View>
            </View>

            <View class="flex-row flex-wrap gap-4">
              <CompHeroStats compId={props.compId} gameVersion={props.gameVersion} season={season()} />
              <CompHexStats compId={props.compId} gameVersion={props.gameVersion} season={season()} />
            </View>

            <View class="flex-row flex-wrap gap-4">
              <CompEquipStats compId={props.compId} gameVersion={props.gameVersion} season={season()} />
              <CompBattleBuilds compId={props.compId} gameVersion={props.gameVersion} season={season()} />
            </View>

            <CompTrend compId={props.compId} />

            <If when={item().desc}>
              <Panel class="gap-2 p-4">
                <SectionHeader title="阵容说明" />
                <Text class="text-sm text-muted-foreground">{item().desc}</Text>
              </Panel>
            </If>
          </Scroll>
        )}
      </If>

      <EntityDialog />
    </PageEnter>
  );
}
