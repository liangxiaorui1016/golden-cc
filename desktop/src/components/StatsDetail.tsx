import { resource, Scroll, Text, View } from "nsh";
import { Icon } from "nsh-ui";
import { activePlatform, platformHexCompsData, platformHexQuality } from "../data/platform";
import type {
  EquipStatsRow,
  HexStatsRow,
  OfficialSeason,
  RoundStat,
  TraitStatsRow,
  TraitTierStatsRow,
} from "../data/types";
import {
  equipDescriptionParts,
  equipEntry,
  equipRecipe,
  hexDescriptionParts,
  hexEntry,
  hexHeroes,
  traitDescriptionParts,
  traitHeroes,
  traitTierEntries,
  traitTiers,
  type StatDetailKind,
  type StatDetailRow,
  type StatTraitHero,
  type StatTraitTier,
} from "../data/statInfo";
import { formatCompact, formatNumber, formatPercent, formatPlayRate, pickRateMeter } from "../format";
import { Panel, SectionHeader } from "../ui/Panel";
import { MeterBar, StatStrip } from "../ui/StatStrip";
import { DetailHero } from "./DetailHero";
import { HeroGrid, type HeroItem } from "./HeroGrid";
import { HeroPortrait } from "./HeroPortrait";
import { ItemIcon } from "./ItemIcon";
import { TraitTierIcon } from "./TraitTierIcon";
import { VideoSection } from "./VideoSection";

function RoundBars(props: { stats: RoundStat[]; tone: string }) {
  return (
    <View class="flex-row flex-wrap gap-3">
      <Each of={props.stats} key={(point) => `${point.round}-${point.roundLabel}`}>
        {(point) => (
          <View
            class="min-w-[150px] flex-1 gap-1.5 rounded-xl border border-border bg-background p-3"
            accessibilityLabel={`阶段 ${point().roundLabel ?? "—"} 前四率 ${formatPercent(point().top4Rate)} ${formatCompact(point().sampleCount)} 场`}
          >
            <Text class="text-xs text-muted-foreground">{point().roundLabel ?? "—"}</Text>
            <Text class="text-xl font-semibold tabular-nums text-foreground">
              {formatPercent(point().top4Rate)}
            </Text>
            <MeterBar value={point().top4Rate} tone={props.tone} />
            <Text class="text-xs tabular-nums text-muted-foreground">
              {formatCompact(point().sampleCount)} 场
            </Text>
          </View>
        )}
      </Each>
    </View>
  );
}

interface TierRow extends StatTraitTier {
  stats: TraitTierStatsRow | null;
}

function TierList(props: { tiers: TierRow[] }) {
  const tiers = () => props.tiers;
  const showStats = () => tiers().some((tier) => !!tier.stats);
  return (
    <View class="gap-0">
      <Each of={tiers()} key={(tier) => `${tier.level}-${tier.threshold}`}>
        {(tier, index) => (
          <View
            class={`flex-row items-center gap-3 py-2.5 ${index() < tiers().length - 1 ? "border-b border-border" : ""}`}
          >
            <TraitTierIcon threshold={tier().threshold} color={tier().color} size={40} />
            <If when={tier().text}>
              <Text class="min-w-0 flex-1 text-sm leading-6 text-muted-foreground">{tier().text}</Text>
            </If>
            <If when={showStats()}>
              <View class="w-20 flex-none items-end gap-0.5">
                <If
                  when={!!tier().stats}
                  else={<Text class="text-xs text-muted-foreground">暂无数据</Text>}
                >
                  <Text class="text-sm font-semibold tabular-nums text-foreground">
                    {formatNumber(tier().stats?.avgPlacement)}
                  </Text>
                  <Text class="text-xs tabular-nums text-muted-foreground">
                    {`${formatCompact(tier().stats?.sampleCount)} 场`}
                  </Text>
                </If>
              </View>
            </If>
          </View>
        )}
      </Each>
    </View>
  );
}

function HexHeroGrid(props: { heroes: HeroItem[] }) {
  const heroes = () => props.heroes ?? [];
  return (
    <View class="flex-row flex-wrap justify-start gap-3">
      <Each of={heroes()} key={(hero) => hero.name}>
        {(hero) => (
          <View class="w-24 flex-none items-center gap-1">
            <HeroPortrait
              name={hero().name}
              picture={hero().picture}
              price={hero().price}
              size={60}
            />
            <Text class="w-full truncate text-center text-xs text-foreground">{hero().name}</Text>
          </View>
        )}
      </Each>
    </View>
  );
}

function HexHeroes(props: { hexId: string; season: OfficialSeason | null; accent: string }) {
  const comps = resource(
    () => props.hexId || undefined,
    async (hexId, { signal }) => platformHexCompsData(hexId, signal),
  );
  const list = () => comps() ?? [];
  const heroes = (): HeroItem[] => hexHeroes(list(), props.season);
  return (
    <If when={heroes().length > 0}>
      <Panel class="gap-3 p-4">
        <SectionHeader title="推荐英雄" accent={props.accent} />
        <HexHeroGrid heroes={heroes()} />
      </Panel>
    </If>
  );
}

export function StatsDetail(props: {
  kind: StatDetailKind;
  row: StatDetailRow;
  season: OfficialSeason | null;
  onBack: () => void;
  backLabel?: string;
  hexInfoId?: string;
}) {
  const kind = () => props.kind;
  const row = () => props.row;
  const season = () => props.season;
  const equip = () => row() as EquipStatsRow;
  const hex = () => row() as HexStatsRow;
  const trait = () => row() as TraitStatsRow;
  const label = () => (kind() === "equip" ? "装备" : kind() === "hex" ? "海克斯" : "羁绊");
  const tft = () => activePlatform() === "tft";
  const accent = () =>
    kind() === "equip" ? "bg-chart-4" : kind() === "hex" ? "bg-chart-3" : "bg-chart-2";
  const equipInfo = () => equipEntry(season(), equip().equipId, equip().name);
  const hexInfo = () => hexEntry(season(), props.hexInfoId ?? hex().hexId, hex().name);
  const traitRows = () => traitTierEntries(season(), trait().traitId, trait().name);
  const tiers = () => traitTiers(traitRows());
  const recipe = () => equipRecipe(season(), equipInfo());
  const heroes = (): HeroItem[] => {
    if (kind() === "equip") return equip().recommendedHeroes ?? [];
    if (kind() === "trait") return traitHeroes(season(), trait().traitId) as StatTraitHero[];
    return [];
  };
  const roundStats = () => (kind() === "hex" ? hex().roundStats ?? [] : []);

  const picture = () => {
    if (kind() === "equip") return equip().picture;
    if (kind() === "hex") return hexInfo()?.icon || hex().icon;
    return trait().picture;
  };

  const chip = () => {
    if (kind() === "equip") {
      const type = equipInfo()?.["type"];
      return typeof type === "string" && type ? type : "装备";
    }
    if (kind() === "hex") {
      return platformHexQuality(season(), props.hexInfoId ?? hex().hexId, hex().rarity, hex().name);
    }
    return tiers().length > 0 ? `${tiers().length} 档` : "羁绊";
  };

  const parts = () => {
    if (kind() === "equip") return { lines: equipDescriptionParts(equipInfo()), picks: [] as string[] };
    if (kind() === "hex") return { lines: hexDescriptionParts(hexInfo()), picks: [] as string[] };
    return traitDescriptionParts(traitRows());
  };

  const comparable = (value: string) =>
    value.split(/当前客串[：:]/)[0].replace(/[\s\u3000]+/g, "");
  const mainText = () => comparable(parts().lines.join(""));
  const tierText = (tier: StatTraitTier) => {
    if (tiers().length !== 1) return tier.text;
    const text = comparable(tier.text ?? "");
    return text && text === mainText() ? "" : tier.text;
  };

  const tierStats = (tier: StatTraitTier): TraitTierStatsRow | null => {
    if (!tier.id) return null;
    for (const row of trait().tiers ?? []) {
      if (String(row.traitTierId) === tier.id) return row;
    }
    return null;
  };

  const tierRows = (): TierRow[] =>
    tiers().map((tier) => ({ ...tier, text: tierText(tier), stats: tierStats(tier) }));

  const hasRecipe = () => kind() === "equip" && recipe().length > 0;
  const hasHeroes = () => kind() === "equip" && heroes().length > 0;

  return (
    <View class="min-h-0 min-w-0 flex-1">
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6 pt-4" fadingEdgeLength={12}>
        <DetailHero
          kind={kind()}
          name={row().name}
          chip={chip()}
          picture={picture()}
          heroes={kind() === "trait" ? heroes() : []}
          onBack={props.onBack}
          backLabel={props.backLabel ?? `返回${label()}列表`}
        />

        <If when={parts().lines.length > 0 || parts().picks.length > 0 || kind() !== "hex" || !tft()}>
          <Panel class="gap-3 p-4">
            <If
              when={parts().lines.length > 0}
              else={<Text class="text-[15px] leading-6 text-muted-foreground">暂无说明</Text>}
            >
              <View class="max-w-2xl gap-2">
                <Each of={parts().lines} key={(line, index) => `${index}-${line}`}>
                  {(line) => <Text class="text-[15px] leading-6 text-card-foreground">{line()}</Text>}
                </Each>
              </View>
            </If>
            <If when={parts().picks.length > 0}>
              <View class="flex-row flex-wrap items-center gap-2 border-t border-border pt-3">
                <Text class="text-xs font-medium text-muted-foreground">当前客串</Text>
                <Each of={parts().picks} key={(pick) => pick}>
                  {(pick) => (
                    <View class="rounded-full bg-muted px-2.5 py-0.5">
                      <Text class="text-xs font-medium text-card-foreground">{pick()}</Text>
                    </View>
                  )}
                </Each>
              </View>
            </If>
          </Panel>
        </If>

        <If when={!tft() || kind() !== "hex" || (row().sampleCount ?? 0) > 0}>
          <StatStrip
            items={[
              { label: "平均排名", value: formatNumber(row().avgPlacement) },
              {
                label: "前四率",
                value: formatPercent(row().top4Rate),
                meter: { value: row().top4Rate, tone: "bg-chart-1" },
              },
              {
                label: "登顶率",
                value: formatPercent(row().topRate),
                meter: { value: row().topRate, tone: "bg-chart-2" },
              },
              {
                label: "出场率",
                value: formatPlayRate(row().playRate),
                meter: { value: pickRateMeter(row().playRate), tone: "bg-chart-3" },
              },
              { label: "场次", value: formatCompact(row().sampleCount) },
            ]}
          />
        </If>

        <If when={kind() === "equip" && (hasRecipe() || hasHeroes())}>
          <View class="flex-row flex-wrap items-start gap-4">
            <If when={hasRecipe()}>
              <Panel class="min-w-[320px] flex-1 gap-3 p-4">
                <SectionHeader title="合成路径" accent={accent()} />
                <View class="items-center gap-1 self-start rounded-xl bg-background p-3">
                  <View class="flex-row items-center gap-3">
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
                  </View>
                  <Icon name="arrow-right" size="sm" class="text-muted-foreground" style={{ rotate: "90deg" }} />
                  <View class="items-center gap-1">
                    <ItemIcon name={equip().name} picture={equip().picture} size={56} />
                    <Text class="w-24 truncate text-center text-xs text-muted-foreground">
                      {equip().name}
                    </Text>
                  </View>
                </View>
              </Panel>
            </If>
            <If when={hasHeroes()}>
              <Panel class="min-w-[420px] flex-[2] gap-3 p-4">
                <SectionHeader title="推荐英雄" accent={accent()} />
                <HeroGrid heroes={heroes()} />
              </Panel>
            </If>
          </View>
        </If>

        <If when={kind() === "hex" && !tft()}>
          <HexHeroes hexId={String(hex().hexId ?? "")} season={season()} accent={accent()} />
        </If>

        <If when={kind() === "hex" && roundStats().length > 0}>
          <Panel class="gap-3 p-4">
            <SectionHeader title="适用阶段" accent={accent()} />
            <RoundBars stats={roundStats()} tone={accent()} />
          </Panel>
        </If>

        <If when={kind() === "hex" && roundStats().length === 0 && !tft()}>
          <View class="gap-2">
            <SectionHeader title="适用阶段" accent={accent()} />
            <Text class="text-sm text-muted-foreground">暂无阶段数据</Text>
          </View>
        </If>

        <If when={kind() === "trait" && tiers().length > 0}>
          <Panel class="gap-3 p-4">
            <SectionHeader title="激活档位" accent={accent()} />
            <TierList tiers={tierRows()} />
          </Panel>
        </If>

        <VideoSection kind={kind()} name={row().name} season={season()} />
      </Scroll>
    </View>
  );
}
