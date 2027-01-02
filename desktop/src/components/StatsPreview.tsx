/** 资料库悬浮预览：大图 + 一句话说明 + 关键数字，详细信息在点开后的详情页。 */
import { Text, View } from "nsh";
import type {
  EquipStatsRow,
  HexStatsRow,
  OfficialSeason,
  TraitStatsRow,
} from "../data/types";
import {
  equipDescription,
  equipEntry,
  hexDescription,
  hexEntry,
  shortenText,
  traitDescription,
  traitTierEntries,
  type StatDetailKind,
  type StatDetailRow,
} from "../data/statInfo";
import { activePlatform, platformHexQuality } from "../data/platform";
import { formatNumber, formatPercent, formatPlayRate } from "../format";
import { GameIcon } from "./GameIcon";
import { TraitIcon } from "./TraitIcon";

function MiniMetric(props: { label: string; value: string }) {
  return (
    <View class="min-w-0 flex-1 gap-0.5">
      <Text class="text-xs text-muted-foreground">{props.label}</Text>
      <Text class="text-sm font-semibold tabular-nums text-foreground">{props.value}</Text>
    </View>
  );
}

export function StatsPreview(props: {
  kind: StatDetailKind;
  row: StatDetailRow;
  season: OfficialSeason | null;
}) {
  const kind = () => props.kind;
  const row = () => props.row;
  const season = () => props.season;
  const equip = () => row() as EquipStatsRow;
  const hex = () => row() as HexStatsRow;
  const trait = () => row() as TraitStatsRow;
  const equipInfo = () => equipEntry(season(), equip().equipId, equip().name);
  const hexInfo = () => hexEntry(season(), hex().hexId, hex().name);
  const traitRows = () => traitTierEntries(season(), trait().traitId, trait().name);

  const meta = () => {
    if (kind() === "equip") {
      const type = equipInfo()?.["type"];
      return typeof type === "string" && type ? type : "装备";
    }
    if (kind() === "hex") {
      return platformHexQuality(season(), hex().hexId, hex().rarity, hex().name);
    }
    const nums = traitRows()[0]?.["numList"];
    return typeof nums === "string" && nums ? `激活档位 ${nums.split("|").join(" / ")}` : "羁绊";
  };

  const description = () => {
    if (kind() === "equip") return equipDescription(equipInfo());
    if (kind() === "hex") return hexDescription(hexInfo());
    return traitDescription(traitRows());
  };

  return (
    <View class="w-full gap-2.5">
      <View class="flex-row items-center gap-3">
        <If when={kind() === "equip"}>
          <GameIcon name={equip().name} src={equip().picture} size={52} />
        </If>
        <If when={kind() === "hex"}>
          <GameIcon name={hex().name} src={hex().icon} size={52} />
        </If>
        <If when={kind() === "trait"}>
          <TraitIcon name={trait().name} picture={trait().picture} size={52} />
        </If>
        <View class="min-w-0 flex-1 gap-0.5">
          <Text class="truncate text-sm font-semibold text-foreground">{row().name}</Text>
          <Text class="truncate text-xs text-muted-foreground">{meta()}</Text>
        </View>
      </View>
      <If when={!!shortenText(description(), 72) || kind() !== "hex" || activePlatform() === "jcc"}>
        <Text class="w-full text-xs leading-relaxed text-muted-foreground">
          {shortenText(description(), 72) || "暂无说明"}
        </Text>
      </If>
      <View class="flex-row items-center gap-2 border-t border-border pt-2">
        <MiniMetric label="均排" value={formatNumber(row().avgPlacement)} />
        <MiniMetric label="前四" value={formatPercent(row().top4Rate)} />
        <MiniMetric label="登场" value={formatPlayRate(row().playRate)} />
      </View>
    </View>
  );
}
