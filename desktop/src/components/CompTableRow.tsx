/** 阵容排行表格行：适合横向对比，仍保留头像、装备与羁绊图标。 */
import { Text, View } from "nsh";
import { Button, Tooltip } from "nsh-ui";
import type { CompSummary, OfficialSeason } from "../data/types";
import { TableCell, TableRow } from "nsh-ui";
import { formatCompact, formatNumber, formatPercent } from "../format";
import { buildCompView, compHeroPicture, compTraitPicture, heroGears } from "./compView";
import { HeroPortrait } from "./HeroPortrait";
import { TierBadge } from "./TierBadge";
import { TraitIcon } from "./TraitIcon";

function avgTone(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "text-muted-foreground";
  if (value < 3.5) return "text-up";
  if (value > 4.5) return "text-down";
  return "text-foreground";
}

export function CompTableRow(props: {
  comp: CompSummary;
  season: OfficialSeason | null;
  onOpen: () => void;
}) {
  const view = () => buildCompView(props.comp);
  return (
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
        <View class="flex-row items-center gap-1.5">
          <Each of={view().sortedHeroes.slice(0, 6)} key={(hero) => hero.id}>
            {(hero) => (
              <HeroPortrait
                name={hero().heroName}
                picture={compHeroPicture(hero(), props.season)}
                price={hero().price}
                star={hero().heroStarNum}
                items={heroGears(hero(), view().gearMap, props.season)}
                size={30}
              />
            )}
          </Each>
        </View>
      </TableCell>
      <TableCell class="w-24 flex-none">
        <View class="flex-row items-center gap-1">
          <Each of={props.comp.traits.slice(0, 3)} key={(trait) => trait.id}>
            {(trait) => (
              <View tooltip={<Tooltip>{trait().name}</Tooltip>}>
                <TraitIcon name={trait().name} picture={compTraitPicture(trait().id, props.season)} size={22} />
              </View>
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
        <Text class="text-sm text-foreground">{formatPercent(props.comp.top4Rate)}</Text>
      </TableCell>
      <TableCell class="w-16 flex-none items-end tabular-nums">
        <Text class="text-sm text-foreground">{formatPercent(props.comp.topRate)}</Text>
      </TableCell>
      <TableCell class="w-16 flex-none items-end tabular-nums">
        <Text class="text-sm text-foreground">{formatPercent(props.comp.pickRate)}</Text>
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
  );
}
