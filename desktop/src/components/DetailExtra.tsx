/** 阵容详情的补充数据区块：/battle-builds、/trend 与英雄装备总览。 */
import { resource, Text, View } from "nsh";
import type { BattleBuild, CompDetail, OfficialSeason } from "../data/types";
import {
  activePlatform,
  platformCompBattleBuildsData,
  platformCompTrendData,
  platformHeroEntry,
} from "../data/platform";
import { formatCompact, formatPercent } from "../format";
import { Panel, SectionHeader } from "../ui/Panel";
import { EmptyHint } from "../ui/EmptyHint";
import { EntityHover } from "./EntityHover";
import { HeroPortrait } from "./HeroPortrait";
import { TrendBars } from "./TrendBars";
import { compHeroPicture, heroGears } from "./compView";
import { SectionFailed, SectionLoading } from "./DetailSections";

function BuildRow(props: { build: BattleBuild; season: OfficialSeason | null }) {
  const heroes = () => (props.build.heroes ?? []).slice(0, 8);
  return (
    <View class="flex-row items-center gap-2 rounded-lg bg-background p-2">
      <View class="min-w-0 flex-1 flex-row flex-wrap items-end gap-1">
        <Each of={heroes()} key={(hero, index) => `${hero.heroId}-${index}`}>
          {(hero) => {
            const entry = () => platformHeroEntry(props.season, hero().heroId);
            const price = () => {
              const raw = entry()?.price;
              const value = typeof raw === "number" ? raw : Number(raw ?? 0);
              return Number.isFinite(value) && value > 0 ? value : undefined;
            };
            return (
              <EntityHover
                season={props.season}
                entity={{
                  kind: "hero",
                  id: String(hero().heroId),
                  name: entry()?.name,
                  picture: entry()?.picture || entry()?.icon,
                  price: price(),
                }}
              >
                <HeroPortrait
                  name={entry()?.name ?? `英雄 ${hero().heroId}`}
                  picture={entry()?.picture || entry()?.icon}
                  price={price()}
                  star={hero().heroStarNum}
                  size={28}
                />
              </EntityHover>
            );
          }}
        </Each>
      </View>
      <View class="flex-none items-end gap-0.5">
        <Text class="text-sm font-semibold tabular-nums text-foreground">
          {formatPercent(props.build.winRate ?? props.build.top4Rate)}
        </Text>
        <Text class="text-xs text-muted-foreground">{formatCompact(props.build.sampleCount)} 场</Text>
      </View>
    </View>
  );
}

export function CompBattleBuilds(props: { compId: string; gameVersion: string; season: OfficialSeason | null }) {
  const res = resource(() => activePlatform(), async (_platform, { signal, refetching }) =>
    platformCompBattleBuildsData(props.compId, props.gameVersion, signal, refetching),
  );
  const groups = () => {
    const all = res() ?? [];
    const withBuilds = all.filter((group) => (group.builds ?? []).length > 0);
    const filtered = withBuilds.filter((group) => (group.peopleNum ?? 0) >= 6);
    const chosen = filtered.length > 0 ? filtered : withBuilds;
    return chosen
      .sort((a, b) => (b.peopleNum ?? 0) - (a.peopleNum ?? 0))
      .slice(0, 4)
      .map((group) => ({
        ...group,
        top: [...(group.builds ?? [])]
          .sort((a, b) => (b.sampleCount ?? 0) - (a.sampleCount ?? 0))
          .slice(0, 2),
      }));
  };
  return (
    <Panel class="min-w-[340px] flex-1 gap-3 p-4">
      <SectionHeader title="阶段构筑" />
      <If when={res.state() === "unresolved" || res.state() === "pending"}>
        <SectionLoading />
      </If>
      <If when={res.error()}>
        <SectionFailed message="阶段构筑暂不可用" onRetry={() => res.refetch()} />
      </If>
      <If when={!!res() && !res.error()}>
        <If when={groups().length > 0} else={<EmptyHint text="这个阵容暂时没有阶段构筑" />}>
          <View class="gap-3">
            <Each of={groups()} key={(group) => group.peopleNum}>
              {(group) => (
                <View class="gap-1.5">
                  <View class="flex-row items-center justify-between">
                    <Text class="text-sm font-medium text-foreground">{group().peopleNum} 人成型</Text>
                    <Text class="text-xs text-muted-foreground">{group().top.length} 套构筑</Text>
                  </View>
                  <Each of={group().top} key={(build) => build.id}>
                    {(build) => <BuildRow build={build()} season={props.season} />}
                  </Each>
                </View>
              )}
            </Each>
          </View>
        </If>
      </If>
    </Panel>
  );
}

export function CompTrend(props: { compId: string }) {
  const res = resource(() => activePlatform(), async (_platform, { signal, refetching }) =>
    platformCompTrendData(props.compId, signal, refetching),
  );
  const visible = () => activePlatform() !== "tft";
  return (
    <If when={visible()}>
      <Panel class="gap-3 p-4">
        <SectionHeader title="近况趋势" />
        <If when={res.state() === "unresolved" || res.state() === "pending"}>
          <SectionLoading />
        </If>
        <If when={res.error()}>
          <SectionFailed message="趋势数据暂不可用" onRetry={() => res.refetch()} />
        </If>
        <If when={!!res() && !res.error()}>
          <TrendBars points={res()?.trend ?? []} />
        </If>
      </Panel>
    </If>
  );
}

export function Roster(props: { comp: CompDetail; season: OfficialSeason | null }) {
  const gearMap = () => {
    const map = new Map<string, string[]>();
    for (const equip of props.comp.equips ?? []) {
      const key = equip.compHeroId || equip.heroId;
      const list = map.get(key) ?? [];
      if (!list.includes(equip.equipId)) list.push(equip.equipId);
      map.set(key, list);
    }
    return map;
  };
  return (
    <Panel class="gap-3 p-4">
      <SectionHeader title="英雄与装备" />
      <View class="flex-row flex-wrap gap-2">
        <Each of={props.comp.heroes} key={(hero) => hero.id}>
          {(hero) => {
            const gears = () => heroGears(hero(), gearMap(), props.season);
            return (
              <View class="min-w-[190px] flex-1 flex-row items-center gap-2 rounded-lg bg-background p-2">
                <EntityHover
                  season={props.season}
                  entity={{ kind: "hero", id: hero().heroId, name: hero().heroName, price: hero().price }}
                >
                  <HeroPortrait
                    name={hero().heroName}
                    picture={compHeroPicture(hero(), props.season)}
                    price={hero().price}
                    star={hero().heroStarNum}
                    items={gears()}
                    size={44}
                  />
                </EntityHover>
                <View class="min-w-0 flex-1 gap-0.5">
                  <Text class="truncate text-sm font-medium text-foreground">{hero().heroName}</Text>
                  <View class="flex-row items-center gap-1.5">
                    <Text class="text-xs text-muted-foreground">{hero().price ?? "—"}费</Text>
                    <If when={hero().heroStarNum}>
                      <Text class="text-xs text-muted-foreground">{hero().heroStarNum}星</Text>
                    </If>
                    <If when={hero().isCarry}>
                      <Text class="text-xs font-semibold text-gold">主C</Text>
                    </If>
                    <If when={hero().isSubCarry && !hero().isCarry}>
                      <Text class="text-xs font-semibold text-muted-foreground">副C</Text>
                    </If>
                  </View>
                  <Text class="truncate text-xs text-muted-foreground">
                    {gears().map((gear) => gear.name).join(" · ") || "暂无推荐装备"}
                  </Text>
                </View>
              </View>
            );
          }}
        </Each>
      </View>
    </Panel>
  );
}
