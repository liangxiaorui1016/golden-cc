/** 推荐阵容：卡片为主，一次取到明细并直接展示英雄头像、时间、赞与 shareCode。 */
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
} from "nsh-ui";
import { loadOfficialLineups, loadOfficialSeason } from "../data/official";
import { officialLineupsArtworkUrls, prefetchArtwork } from "../data/artwork";
import type { OfficialLineup, OfficialSeason } from "../data/types";
import { clockShort, formatInt, timeShort } from "../format";
import { PageHeader } from "../ui/PageHeader";
import { LoadingCards } from "../ui/LoadingCards";
import { errorText } from "../ui/errorText";
import { HeroPortrait } from "../components/HeroPortrait";
import { EntityDialog } from "../components/EntityDialog";
import { EntityHover } from "../components/EntityHover";
import { boardUnitsFromOfficial, lineupMainUnits } from "../components/compView";
import { officialQuery, openOfficial } from "../store";
import { PageEnter } from "../ui/PageEnter";

function LineupCard(props: { lineup: OfficialLineup; season: OfficialSeason | null; onOpen: () => void }) {
  const units = () => boardUnitsFromOfficial(lineupMainUnits(props.lineup), props.season);
  return (
    <Button
      variant="ghost"
      size="sm"
      accessibilityLabel={`查看${props.lineup.name}`}
      onPress={props.onOpen}
      class="h-auto min-w-[420px] flex-1 flex-col items-stretch justify-start gap-3 rounded-2xl border border-border bg-card p-4 text-left transition-colors duration-150 hover:border-gold/50 hover:bg-muted/60 active:opacity-90 motion-reduce:transition-none"
    >
      <View class="w-full flex-row items-start gap-3">
        <View class="min-w-0 flex-1 gap-1">
          <Text class="text-base font-semibold text-foreground">{props.lineup.name}</Text>
          <View class="flex-row flex-wrap items-center gap-x-2 gap-y-1">
            <Text class="text-xs text-muted-foreground">{timeShort(props.lineup.rel_time)}</Text>
            <Text class="text-xs text-muted-foreground">·</Text>
            <Text class="text-xs text-muted-foreground">赞 {formatInt(Number(props.lineup.like ?? 0))}</Text>
            <Text class="text-xs text-muted-foreground">·</Text>
            <Text class="text-xs text-muted-foreground">
              {units().length > 0 ? `${units().length} 名英雄` : "站位数据待补充"}
            </Text>
          </View>
        </View>
        <View class="flex-none rounded-lg bg-muted px-2 py-1">
          <Text class="font-mono text-xs text-muted-foreground">{props.lineup.shareCode || "无阵容码"}</Text>
        </View>
      </View>

      <View class="w-full flex-row flex-wrap items-end gap-1.5">
        <Each of={units().slice(0, 10)} key={(unit) => unit.key}>
          {(unit) => (
            <EntityHover
              season={props.season}
              entity={{ kind: "hero", id: unit().id, name: unit().name, picture: unit().picture, price: unit().price }}
              hint={unit().isCarry ? "主C · 点击查看完整资料" : "点击查看完整资料"}
            >
              <HeroPortrait
                name={unit().name}
                picture={unit().picture}
                price={unit().price}
                items={unit().items}
                size={38}
              />
            </EntityHover>
          )}
        </Each>
      </View>

    </Button>
  );
}

export function OfficialLineups() {
  const updatedAt = signal<string | null>(null);
  const data = resource(async ({ signal }) => {
    const result = await loadOfficialLineups(signal);
    updatedAt.set(clockShort());
    return result;
  });
  const seasonRes = resource(async ({ signal }) => loadOfficialSeason(signal));

  const items = computed(() => {
    const q = officialQuery().trim().toLowerCase();
    const all = data()?.items ?? [];
    if (!q) return all;
    return all.filter((lineup) => {
      if (lineup.name.toLowerCase().includes(q)) return true;
      return lineup.shareCode.toLowerCase().includes(q);
    });
  });

  effect(() => {
    const season = seasonRes() ?? null;
    const list = items();
    if (season && list.length > 0) {
      prefetchArtwork(officialLineupsArtworkUrls(list.slice(0, 20), season), { priority: "high" });
    }
  });

  const loading = () => {
    const state = data.state();
    return state === "unresolved" || state === "pending";
  };

  const subtitle = () => {
    const result = data();
    if (!result) return "正在读取阵容…";
    return `${result.items.length} 套阵容`;
  };

  return (
    <PageEnter>
      <PageHeader
        title="推荐阵容"
        eyebrow="金铲铲国服"
        subtitle={subtitle()}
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

      <View class="flex-row flex-wrap items-center gap-2 px-6 pb-4">
        <View class="min-w-48 flex-1">
          <Input
            size="sm"
            placeholder="搜索阵容名或阵容码…"
            accessibilityLabel="搜索推荐阵容"
            value={officialQuery()}
            onChange={({ value }) => officialQuery.set(value)}
          />
        </View>
      </View>

      <If when={data.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4">
            <AlertTitle>推荐阵容加载失败</AlertTitle>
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
            when={items().length > 0}
            else={
              <Empty class="border border-dashed border-border">
                <EmptyHeader>
                  <EmptyMedia variant="icon">
                    <Icon name="search" />
                  </EmptyMedia>
                  <EmptyTitle>没有匹配的阵容</EmptyTitle>
                  <EmptyDescription>换一个关键词，或清空搜索框。</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                  <Button variant="outline" size="sm" onPress={() => officialQuery.set("")}>清空搜索</Button>
                </EmptyContent>
              </Empty>
            }
          >
            <View class="flex-row flex-wrap gap-4">
              <Each of={items()} key={(lineup) => lineup.id}>
                {(lineup) => (
                  <LineupCard
                    lineup={lineup()}
                    season={seasonRes() ?? null}
                    onOpen={() => openOfficial(lineup().id, lineup().name)}
                  />
                )}
              </Each>
            </View>
          </If>
        </Scroll>
      </If>

      <EntityDialog />
    </PageEnter>
  );
}
