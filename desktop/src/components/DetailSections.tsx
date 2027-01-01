/** 阵容详情的补充数据区块：/heroes、/hexes、/equips，各自独立降级。 */
import { effect, resource, Text, View } from "nsh";
import { Spinner } from "nsh-ui";
import {
  Button,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "nsh-ui";
import {
  activePlatform,
  platformCompEquipsData,
  platformCompHeroesData,
  platformCompHexesData,
} from "../data/platform";
import { prefetchArtwork, statsArtworkUrls } from "../data/artwork";
import type { OfficialSeason } from "../data/types";
import { formatCompact, formatNumber, formatPercent } from "../format";
import { Panel, SectionHeader } from "../ui/Panel";
import { EmptyHint } from "../ui/EmptyHint";
import { EntityHover } from "./EntityHover";
import { HeroPortrait } from "./HeroPortrait";
import { GameIcon } from "./GameIcon";
import { compHeroPicture } from "./compView";

export function SectionLoading() {
  return (
    <View class="items-center justify-center py-6" accessibilityLabel="区块加载中" accessibilityState={{ busy: true }}>
      <Spinner size="md" />
    </View>
  );
}

export function SectionFailed(props: { message: string; onRetry: () => void }) {
  return (
    <EmptyHint
      text={props.message}
      action={<Button variant="outline" size="xs" onPress={props.onRetry}>重试</Button>}
    />
  );
}

const HERO_TOP = 6;

export function CompHeroStats(props: { compId: string; gameVersion: string; season: OfficialSeason | null }) {
  const res = resource(() => activePlatform(), async (_platform, { signal, refetching }) =>
    platformCompHeroesData(props.compId, props.gameVersion, signal, refetching),
  );
  const rows = () =>
    [...(res()?.heroes ?? [])]
      .sort((a, b) => (b.sampleCount ?? 0) - (a.sampleCount ?? 0))
      .slice(0, HERO_TOP);
  return (
    <Panel class="min-w-[340px] flex-1 gap-3 p-4">
      <SectionHeader title="英雄数据" />
      <If when={res.state() === "unresolved" || res.state() === "pending"}>
        <SectionLoading />
      </If>
      <If when={res.error()}>
        <SectionFailed message="英雄统计暂不可用" onRetry={() => res.refetch()} />
      </If>
      <If when={!!res() && !res.error()}>
        <If when={rows().length > 0} else={<EmptyHint text="这个阵容暂时没有英雄统计" />}>
          <Table size="xs" accessibilityLabel="阵容英雄数据">
            <TableHeader>
              <TableRow>
                <TableHead class="min-w-0 flex-1">英雄</TableHead>
                <TableHead class="w-16 flex-none items-end">场次</TableHead>
                <TableHead class="w-16 flex-none items-end">出场</TableHead>
                <TableHead class="w-14 flex-none items-end">均排</TableHead>
                <TableHead class="w-14 flex-none items-end">前四</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <Each of={rows()} key={(hero) => hero.id}>
                {(hero) => (
                  <TableRow>
                    <TableCell class="min-w-0 flex-1">
                      <View class="flex-row items-center gap-2">
                        <EntityHover
                          season={props.season}
                          entity={{ kind: "hero", id: hero().heroId, name: hero().heroName, price: hero().price }}
                        >
                          <HeroPortrait
                            name={hero().heroName}
                            picture={compHeroPicture(hero(), props.season)}
                            price={hero().price}
                            star={hero().heroStarNum}
                            size={30}
                          />
                        </EntityHover>
                        <View class="min-w-0 flex-1 gap-0.5">
                          <Text class="truncate text-sm text-foreground">{hero().heroName}</Text>
                          <Text class="text-xs text-muted-foreground">
                            {hero().isCarry ? "主C" : hero().isSubCarry ? "副C" : hero().isCore ? "核心" : "挂件"} · {hero().price ?? "—"}费
                          </Text>
                        </View>
                      </View>
                    </TableCell>
                    <TableCell class="w-16 flex-none items-end tabular-nums">
                      {formatCompact(hero().sampleCount)}
                    </TableCell>
                    <TableCell class="w-16 flex-none items-end tabular-nums">
                      {formatPercent(hero().playRate)}
                    </TableCell>
                    <TableCell class="w-14 flex-none items-end tabular-nums">
                      {formatNumber(hero().avgPlacement)}
                    </TableCell>
                    <TableCell class="w-14 flex-none items-end tabular-nums">
                      {formatPercent(hero().top4Rate)}
                    </TableCell>
                  </TableRow>
                )}
              </Each>
            </TableBody>
          </Table>
        </If>
      </If>
    </Panel>
  );
}

export function CompHexStats(props: { compId: string; gameVersion: string; season?: OfficialSeason | null }) {
  const res = resource(() => activePlatform(), async (_platform, { signal, refetching }) =>
    platformCompHexesData(props.compId, props.gameVersion, signal, refetching),
  );
  effect(() => {
    prefetchArtwork(statsArtworkUrls(res()?.hexes), { priority: "high" });
  });
  const rows = () =>
    [...(res()?.hexes ?? [])]
      .sort((a, b) => (b.sampleCount ?? 0) - (a.sampleCount ?? 0))
      .slice(0, 8);
  return (
    <Panel class="min-w-[340px] flex-1 gap-3 p-4">
      <SectionHeader title="海克斯推荐" />
      <If when={res.state() === "unresolved" || res.state() === "pending"}>
        <SectionLoading />
      </If>
      <If when={res.error()}>
        <SectionFailed message="海克斯推荐暂不可用" onRetry={() => res.refetch()} />
      </If>
      <If when={!!res() && !res.error()}>
        <If when={rows().length > 0} else={<EmptyHint text="这个阵容暂时没有海克斯推荐" />}>
          <View class="flex-row flex-wrap gap-2">
            <Each of={rows()} key={(hex) => String(hex.hexId)}>
              {(hex) => (
                <EntityHover
                  season={props.season ?? null}
                  entity={{ kind: "hex", id: String(hex().hexId), name: hex().name }}
                  triggerClass="min-w-[250px] flex-1"
                >
                  <View class="w-full flex-row items-center gap-2 rounded-lg bg-background p-2">
                    <GameIcon name={hex().name} src={hex().icon} size={36} />
                    <View class="min-w-0 flex-1 gap-0.5">
                      <Text class="truncate text-sm font-medium text-foreground">{hex().name}</Text>
                      <Text class="truncate text-xs text-muted-foreground">
                        {hex().rounds?.join(" / ") || "阶段未知"} · 均排 {formatNumber(hex().avgPlacement)}
                      </Text>
                    </View>
                    <View class="flex-none items-end gap-0.5">
                      <Text class="text-sm font-semibold tabular-nums text-foreground">
                        {formatPercent(hex().playRate)}
                      </Text>
                      <Text class="text-xs text-muted-foreground">出场率</Text>
                    </View>
                  </View>
                </EntityHover>
              )}
            </Each>
          </View>
        </If>
      </If>
    </Panel>
  );
}

export function CompEquipStats(props: { compId: string; gameVersion: string; season: OfficialSeason | null }) {
  const res = resource(() => activePlatform(), async (_platform, { signal, refetching }) =>
    platformCompEquipsData(props.compId, props.gameVersion, signal, refetching),
  );
  effect(() => {
    prefetchArtwork(statsArtworkUrls(res()?.equips), { priority: "high" });
  });
  const rows = () =>
    [...(res()?.equips ?? [])]
      .sort((a, b) => (b.sampleCount ?? 0) - (a.sampleCount ?? 0))
      .slice(0, 8);
  return (
    <Panel class="min-w-[340px] flex-1 gap-3 p-4">
      <SectionHeader title="装备排行" />
      <If when={res.state() === "unresolved" || res.state() === "pending"}>
        <SectionLoading />
      </If>
      <If when={res.error()}>
        <SectionFailed message="装备排行暂不可用" onRetry={() => res.refetch()} />
      </If>
      <If when={!!res() && !res.error()}>
        <If when={rows().length > 0} else={<EmptyHint text="这个阵容暂时没有装备排行" />}>
          <View class="flex-row flex-wrap gap-2">
            <Each of={rows()} key={(equip) => String(equip.equipId)}>
              {(equip) => (
                <EntityHover
                  season={props.season}
                  entity={{ kind: "equip", id: String(equip().equipId), name: equip().name }}
                  triggerClass="min-w-[250px] flex-1"
                >
                  <View class="w-full flex-row items-center gap-2 rounded-lg bg-background p-2">
                    <GameIcon name={equip().name} src={equip().picture} size={36} />
                    <View class="min-w-0 flex-1 gap-0.5">
                      <Text class="truncate text-sm font-medium text-foreground">{equip().name}</Text>
                      <Text class="truncate text-xs text-muted-foreground">
                        {equip().type || "装备"} · 均排 {formatNumber(equip().avgPlacement)}
                      </Text>
                    </View>
                    <View class="flex-none items-end gap-0.5">
                      <Text class="text-sm font-semibold tabular-nums text-foreground">
                        {formatPercent(equip().playRate)}
                      </Text>
                      <Text class="text-xs text-muted-foreground">{formatCompact(equip().sampleCount)} 场</Text>
                    </View>
                  </View>
                </EntityHover>
              )}
            </Each>
          </View>
        </If>
      </If>
    </Panel>
  );
}
