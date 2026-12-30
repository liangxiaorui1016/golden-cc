/** 装备/海克斯/羁绊详情：大图、合成图、英雄头像、阶段柱图与档位，文字只做辅助。 */
import { Scroll, Text, View } from "nsh";
import { Button, Icon } from "nsh-ui";
import type {
  EquipStatsRow,
  HexStatsRow,
  OfficialSeason,
  RoundStat,
  TraitStatsRow,
} from "../data/types";
import {
  equipDescription,
  equipEntry,
  equipRecipe,
  hexDescription,
  hexEntry,
  traitDescription,
  traitHeroes,
  traitTierEntries,
  traitTiers,
  type StatDetailKind,
  type StatDetailRow,
  type StatTraitHero,
  type StatTraitTier,
} from "../data/statInfo";
import { formatCompact, formatNumber, formatPercent } from "../format";
import { Panel, SectionHeader } from "../ui/Panel";
import { StatStrip } from "../ui/StatStrip";
import { GameIcon } from "./GameIcon";
import { HeroGrid, type HeroItem } from "./HeroGrid";
import { ItemIcon } from "./ItemIcon";
import { RateBars } from "./RateBars";
import { TraitIcon } from "./TraitIcon";
import { VideoButton } from "./VideoButton";

function RoundBars(props: { stats?: RoundStat[] | null }) {
  const points = () => props.stats ?? [];
  const height = (value: number | null | undefined) =>
    Math.max(8, Math.round(8 + (Math.max(0, Math.min(100, value ?? 0)) / 100) * 66));
  return (
    <If when={points().length > 0} else={<Text class="text-sm text-muted-foreground">暂无阶段数据</Text>}>
      <View class="gap-2">
        <View class="h-28 flex-row items-end gap-2 border-b border-border pb-1">
          <Each of={points()} key={(point) => `${point.round}-${point.roundLabel}`}>
            {(point) => (
              <View class="min-w-0 flex-1 items-center justify-end gap-1">
                <Text class="text-xs tabular-nums text-muted-foreground">
                  {formatPercent(point().top4Rate)}
                </Text>
                <View
                  class="w-3/4 rounded-t-md bg-chart-4"
                  style={{ height: height(point().sampleCount) }}
                />
              </View>
            )}
          </Each>
        </View>
        <View class="flex-row gap-2">
          <Each of={points()} key={(point) => `label-${point.round}-${point.roundLabel}`}>
            {(point) => (
              <View class="min-w-0 flex-1 items-center gap-0.5">
                <Text class="text-xs text-muted-foreground">{point().roundLabel ?? "—"}</Text>
                <Text class="text-xs tabular-nums text-muted-foreground">
                  {formatCompact(point().sampleCount)}
                </Text>
              </View>
            )}
          </Each>
        </View>
        <Text class="text-xs text-muted-foreground">柱高为前四率，下方数字为样本量</Text>
      </View>
    </If>
  );
}

function TierList(props: { tiers: StatTraitTier[] }) {
  return (
    <View class="gap-0">
      <Each of={props.tiers} key={(tier) => `${tier.level}-${tier.threshold}`}>
        {(tier) => (
          <View class="flex-row items-start gap-3 border-b border-border py-2.5">
            <View class="h-7 min-w-9 flex-none items-center justify-center rounded-full border border-border bg-background px-2">
              <Text class="text-xs font-semibold tabular-nums text-foreground">{tier().threshold}</Text>
            </View>
            <Text class="min-w-0 flex-1 text-xs leading-relaxed text-muted-foreground">
              {tier().text || "这一档暂无说明"}
            </Text>
          </View>
        )}
      </Each>
    </View>
  );
}

export function StatsDetail(props: {
  kind: StatDetailKind;
  row: StatDetailRow;
  season: OfficialSeason | null;
  onBack: () => void;
  backLabel?: string;
  /** 海克斯详情：官方资料按这个 id 取名称/图标/说明（统计行可能是同名不同等级的 id）。 */
  hexInfoId?: string;
}) {
  const kind = () => props.kind;
  const row = () => props.row;
  const season = () => props.season;
  const equip = () => row() as EquipStatsRow;
  const hex = () => row() as HexStatsRow;
  const trait = () => row() as TraitStatsRow;
  const label = () => (kind() === "equip" ? "装备" : kind() === "hex" ? "海克斯" : "羁绊");
  const accent = () =>
    kind() === "equip" ? "bg-chart-4" : kind() === "hex" ? "bg-chart-3" : "bg-chart-2";
  const equipInfo = () => equipEntry(season(), equip().equipId, equip().name);
  const hexInfo = () => hexEntry(season(), props.hexInfoId ?? hex().hexId, hex().name);
  const traitRows = () => traitTierEntries(season(), trait().traitId, trait().name);

  const meta = () => {
    if (kind() === "equip") {
      const type = equipInfo()?.["type"];
      return typeof type === "string" && type ? type : "装备";
    }
    if (kind() === "hex") {
      const level = hexInfo()?.["level"];
      return level !== undefined && level !== "" ? `强化等级 ${level}` : "海克斯";
    }
    const nums = traitRows()[0]?.["numList"];
    return typeof nums === "string" && nums ? `激活档位 ${nums.split("|").join(" / ")}` : "羁绊";
  };

  const description = () => {
    if (kind() === "equip") return equipDescription(equipInfo());
    if (kind() === "hex") return hexDescription(hexInfo());
    return traitDescription(traitRows());
  };

  const recipe = () => equipRecipe(season(), equipInfo());
  const heroes = (): HeroItem[] => {
    if (kind() === "equip") return equip().recommendedHeroes ?? [];
    if (kind() === "trait") return traitHeroes(season(), trait().traitId) as StatTraitHero[];
    return [];
  };
  const tiers = () => traitTiers(traitRows());
  const rounds = () => (kind() === "hex" ? hex().rounds ?? [] : []);
  const videoId = () => {
    const value =
      kind() === "equip"
        ? equip().equipId
        : kind() === "hex"
          ? props.hexInfoId ?? hex().hexId
          : trait().traitId;
    return value === undefined || value === null ? undefined : String(value);
  };

  return (
    <View class="min-h-0 min-w-0 flex-1">
      <View class="flex-row items-center gap-2 border-b border-border px-6 py-4">
        <Button
          variant="ghost"
          iconOnly
          icon="chevron-left"
          accessibilityLabel={props.backLabel ?? `返回${label()}列表`}
          onPress={props.onBack}
        />
        <View class="min-w-0 flex-1 flex-row items-center gap-3">
          <If when={kind() === "equip"}>
            <GameIcon name={equip().name} src={equip().picture} size={56} />
          </If>
          <If when={kind() === "hex"}>
            <GameIcon name={hex().name} src={hexInfo()?.icon || hex().icon} size={56} />
          </If>
          <If when={kind() === "trait"}>
            <TraitIcon name={trait().name} picture={trait().picture} size={56} />
          </If>
          <View class="min-w-0 flex-1 gap-0.5">
            <Text role="header" class="truncate text-xl font-semibold tracking-tight text-foreground">
              {row().name}
            </Text>
            <Text class="truncate text-sm text-muted-foreground">{meta()}</Text>
          </View>
        </View>
        <View class="flex-none">
          <VideoButton kind={kind()} name={row().name} id={videoId()} />
        </View>
      </View>

      <Scroll class="flex-1" contentClass="gap-4 p-6 pt-4" fadingEdgeLength={12}>
        <Panel class="gap-3 p-4">
          <If
            when={description()}
            else={<Text class="text-[15px] leading-6 text-muted-foreground">暂无说明</Text>}
          >
            <Text class="max-w-2xl text-[15px] leading-6 text-card-foreground">{description()}</Text>
          </If>
          <If when={kind() === "equip" && recipe().length > 0}>
            <View class="gap-2 border-t border-border pt-3">
              <Text class="text-xs font-medium text-muted-foreground">合成路径</Text>
              <View class="flex-row items-center gap-3 self-start rounded-lg bg-background p-3">
                <View class="items-center gap-1">
                  <ItemIcon name={recipe()[0].name} picture={recipe()[0].picture} size={52} />
                  <Text class="w-24 truncate text-center text-xs text-muted-foreground">
                    {recipe()[0].name}
                  </Text>
                </View>
                <If when={recipe().length > 1}>
                  <Icon name="plus" size="sm" class="text-muted-foreground" />
                  <View class="items-center gap-1">
                    <ItemIcon name={recipe()[1].name} picture={recipe()[1].picture} size={52} />
                    <Text class="w-24 truncate text-center text-xs text-muted-foreground">
                      {recipe()[1].name}
                    </Text>
                  </View>
                </If>
                <Icon name="arrow-right" size="sm" class="text-muted-foreground" />
                <View class="items-center gap-1">
                  <ItemIcon name={equip().name} picture={equip().picture} size={56} />
                  <Text class="w-24 truncate text-center text-xs text-muted-foreground">
                    {equip().name}
                  </Text>
                </View>
              </View>
            </View>
          </If>
        </Panel>

        <StatStrip
          items={[
            { label: "平均排名", value: formatNumber(row().avgPlacement) },
            { label: "前四率", value: formatPercent(row().top4Rate) },
            { label: "登顶率", value: formatPercent(row().topRate) },
            { label: "出场率", value: formatPercent(row().playRate) },
            { label: "样本", value: formatCompact(row().sampleCount) },
          ]}
        />

        <If when={kind() === "equip"}>
          <View class="flex-row flex-wrap items-stretch gap-4">
            <Panel class="min-w-[220px] flex-1 gap-3 p-4">
              <SectionHeader title="核心占比" hint="按 0–100% 绘制" accent={accent()} />
              <RateBars
                top4Rate={row().top4Rate}
                topRate={row().topRate}
                playRate={row().playRate}
              />
            </Panel>
            <Panel class="min-w-[440px] flex-[2] gap-3 p-4">
              <SectionHeader title="推荐英雄" hint={`${heroes().length} 名`} accent={accent()} />
              <If
                when={heroes().length > 0}
                else={<Text class="text-sm text-muted-foreground">暂无推荐英雄</Text>}
              >
                <HeroGrid heroes={heroes()} />
              </If>
            </Panel>
          </View>
        </If>

        <If when={kind() === "hex"}>
          <View class="flex-row flex-wrap items-stretch gap-4">
            <Panel class="min-w-[280px] flex-1 gap-3 p-4">
              <SectionHeader title="核心占比" hint="按 0–100% 绘制" accent={accent()} />
              <RateBars
                top4Rate={row().top4Rate}
                topRate={row().topRate}
                playRate={row().playRate}
              />
            </Panel>
            <Panel class="min-w-[280px] flex-1 gap-3 p-4">
              <SectionHeader title="适用阶段" hint={rounds().join(" / ") || undefined} accent={accent()} />
              <RoundBars stats={hex().roundStats} />
            </Panel>
          </View>
        </If>

        <If when={kind() === "trait"}>
          <View class="gap-4">
            <View class="flex-row flex-wrap items-start gap-4">
              <Panel class="min-w-[280px] flex-1 gap-3 p-4">
                <SectionHeader title="核心占比" hint="按 0–100% 绘制" accent={accent()} />
                <RateBars
                  top4Rate={row().top4Rate}
                  topRate={row().topRate}
                  playRate={row().playRate}
                />
              </Panel>
              <Panel class="min-w-[420px] flex-[2] gap-3 p-4">
                <SectionHeader title="激活档位" hint={`${tiers().length} 档`} accent={accent()} />
                <If
                  when={tiers().length > 0}
                  else={<Text class="text-sm text-muted-foreground">暂无档位数据</Text>}
                >
                  <TierList tiers={tiers()} />
                </If>
              </Panel>
            </View>
            <Panel class="gap-3 p-4">
              <SectionHeader title="所属英雄" hint={`${heroes().length} 名`} accent={accent()} />
              <If
                when={heroes().length > 0}
                else={<Text class="text-sm text-muted-foreground">暂无英雄</Text>}
              >
                <HeroGrid heroes={heroes()} />
              </If>
            </Panel>
          </View>
        </If>
      </Scroll>
    </View>
  );
}
