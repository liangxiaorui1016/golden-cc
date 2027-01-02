/** 阵容排行表格行：适合横向对比，仍保留头像、装备与羁绊图标。 */
import { Text, View } from "nsh";
import { Button } from "nsh-ui";
import type { CompSummary, OfficialSeason } from "../data/types";
import { TableCell, TableRow } from "nsh-ui";
import { formatCompact, formatNumber, formatPercent, formatPlayRate } from "../format";
import { buildCompView, compHeroPicture, compTraitPicture, heroGears } from "./compView";
import { EntityHover } from "./EntityHover";
import { HeroPortrait } from "./HeroPortrait";
import { ItemIcon } from "./ItemIcon";
import { TierBadge } from "./TierBadge";
import { TraitIcon } from "./TraitIcon";

function avgTone(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "text-muted-foreground";
  if (value < 3.5) return "text-up";
  if (value > 4.5) return "text-down";
  return "text-foreground";
}

function rateToneClass(value: number | null | undefined, upAt: number, downAt: number): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "text-foreground";
  if (value >= upAt) return "text-up";
  if (value < downAt) return "text-down";
  return "text-foreground";
}

export function CompTableRow(props: {
  comp: CompSummary;
  season: OfficialSeason | null;
  onOpen: () => void;
}) {
  const view = () => buildCompView(props.comp);
  return (
    <View onPress={props.onOpen} class="w-full">
      <TableRow>
      <TableCell class="w-16 flex-none">
        <TierBadge tier={props.comp.tier} size={30} />
      </TableCell>
      <TableCell class="w-40 flex-none">
        <View class="gap-0.5">
          <Text class="truncate text-sm font-medium text-foreground">{props.comp.name}</Text>
          <Text class="text-xs text-muted-foreground">{formatCompact(props.comp.sampleCount)} 场</Text>
        </View>
      </TableCell>
      <TableCell class="min-w-0 flex-1">
        <View class="flex-row items-start gap-1">
          <Each of={view().sortedHeroes.slice(0, 6)} key={(hero) => hero.id}>
            {(hero) => {
              const gear = () => heroGears(hero(), view().gearMap, props.season);
              return (
                <View class="w-[46px] flex-none items-center gap-1">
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
                  <If when={gear().length > 0}>
                    <View class="flex-row items-center justify-center gap-0.5">
                      <Each of={gear().slice(0, 3)} key={(item, index) => `${item.key ?? item.name ?? "gear"}-${index}`}>
                        {(item) => (
                          <ItemIcon name={item().name ?? "装"} picture={item().src} size={14} />
                        )}
                      </Each>
                    </View>
                  </If>
                </View>
              );
            }}
          </Each>
        </View>
      </TableCell>
      <TableCell class="w-24 flex-none">
        <View class="flex-row items-center gap-1">
          <Each of={props.comp.traits.slice(0, 3)} key={(trait) => trait.id}>
            {(trait) => (
              <EntityHover
                season={props.season}
                entity={{ kind: "trait", id: trait().id, name: trait().name }}
              >
                <TraitIcon name={trait().name} picture={compTraitPicture(trait().id, props.season)} size={22} />
              </EntityHover>
            )}
          </Each>
        </View>
      </TableCell>
      <TableCell class="w-16 flex-none items-end tabular-nums">
        <Text class={`text-sm font-semibold ${avgTone(props.comp.avgPlacement)}`}>
          {formatNumber(props.comp.avgPlacement)}
        </Text>
      </TableCell>
      <TableCell class="w-16 flex-none items-end tabular-nums">
        <Text class={`text-sm ${rateToneClass(props.comp.top4Rate, 55, 45)}`}>
          {formatPercent(props.comp.top4Rate)}
        </Text>
      </TableCell>
      <TableCell class="w-16 flex-none items-end tabular-nums">
        <Text class={`text-sm ${rateToneClass(props.comp.topRate, 15, 8)}`}>
          {formatPercent(props.comp.topRate)}
        </Text>
      </TableCell>
      <TableCell class="w-16 flex-none items-end tabular-nums">
        <Text class="text-sm text-foreground">{formatPlayRate(props.comp.pickRate)}</Text>
      </TableCell>
      <TableCell class="w-10 flex-none items-end">
        <Button
          variant="ghost"
          size="xs"
          iconOnly
          icon="chevron-right"
          accessibilityLabel={`查看${props.comp.name}`}
          onPress={props.onOpen}
        />
      </TableCell>
      </TableRow>
    </View>
  );
}
