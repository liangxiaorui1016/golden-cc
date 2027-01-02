/** 阵容卡片：整卡可点（语义 Button），以英雄头像、装备角标、羁绊图标与指标为主体。 */
import { Text, View } from "nsh";
import { Button } from "nsh-ui";
import type { CompSummary, OfficialSeason } from "../data/types";
import { formatCompact, formatNumber, formatPercent, formatPlayRate } from "../format";
import { buildCompView, compHeroPicture, compTraitPicture, heroGears } from "./compView";
import { EntityHover } from "./EntityHover";
import { HeroPortrait } from "./HeroPortrait";
import { TierBadge } from "./TierBadge";
import { TraitIcon } from "./TraitIcon";
import { MiniStat } from "./MiniStat";

const CARD_MIN_WIDTH = 480;
const CARD_PADDING = 16;
const CARD_CONTENT_WIDTH = CARD_MIN_WIDTH - CARD_PADDING * 2;
const HERO_SIZE = 56;
const HERO_HEX_RATIO = 1.1547;
const HERO_HEIGHT = Math.round(HERO_SIZE * HERO_HEX_RATIO);
const HERO_GAP = 6;
const MORE_SIZE = HERO_SIZE;
const HERO_VISIBLE = Math.floor((CARD_CONTENT_WIDTH + HERO_GAP) / (HERO_SIZE + HERO_GAP)) - 1;
const TRAIT_SIZE = 28;

function avgTone(value: number | null | undefined): string {
  if (value === null || value === undefined || Number.isNaN(value)) return "text-muted-foreground";
  if (value < 3.5) return "text-up";
  if (value > 4.5) return "text-down";
  return "text-foreground";
}

function rateTone(value: number | null | undefined, upAt: number, downAt: number): "default" | "up" | "down" {
  if (value === null || value === undefined || Number.isNaN(value)) return "default";
  if (value >= upAt) return "up";
  if (value < downAt) return "down";
  return "default";
}

function tierBorder(tier: string | null | undefined): string {
  const value = (tier ?? "").trim().toUpperCase();
  if (value === "S") return "border-tier-s-border";
  if (value === "A") return "border-tier-a-border";
  if (value === "B") return "border-tier-b-border";
  if (value === "C") return "border-tier-c-border";
  if (value === "D") return "border-tier-d-border";
  return "border-border";
}

export function CompCard(props: {
  comp: CompSummary;
  season: OfficialSeason | null;
  onOpen: () => void;
}) {
  const view = () => buildCompView(props.comp);
  const heroes = () => view().sortedHeroes;
  const traitEntries = () => props.comp.traits.slice(0, 4);
  return (
    <Button
      variant="ghost"
      size="sm"
      testID="comp-card"
      accessibilityLabel={`查看${props.comp.name}`}
      onPress={props.onOpen}
      class={`h-auto min-w-[480px] flex-1 flex-col items-stretch justify-start gap-3 rounded-2xl border ${tierBorder(props.comp.tier)} bg-card p-4 text-left transition-colors duration-150 hover:border-gold/50 hover:bg-muted/60 active:opacity-90 motion-reduce:transition-none`}
    >
      <View class="w-full flex-row items-center gap-3">
        <TierBadge tier={props.comp.tier} />
        <View class="min-w-0 flex-1 gap-0.5">
          <Text class="truncate text-base font-semibold text-foreground">{props.comp.name}</Text>
          <Text class="text-xs text-muted-foreground">
            {heroes().length} 名英雄 · {formatCompact(props.comp.sampleCount)} 场
          </Text>
        </View>
        <View class="flex-none items-end gap-0.5">
          <Text class="text-xs text-muted-foreground">平均排名</Text>
          <Text class={`text-2xl font-semibold tabular-nums ${avgTone(props.comp.avgPlacement)}`}>
            {formatNumber(props.comp.avgPlacement)}
          </Text>
        </View>
      </View>

      <View class="w-full flex-row items-end" style={{ gap: HERO_GAP }} testID="comp-heroes">
        <Each of={heroes().slice(0, HERO_VISIBLE)} key={(hero) => hero.id}>
          {(hero) => (
            <EntityHover
              season={props.season}
              entity={{ kind: "hero", id: hero().heroId, name: hero().heroName, price: hero().price }}
            >
              <HeroPortrait
                name={hero().heroName}
                picture={compHeroPicture(hero(), props.season)}
                price={hero().price}
                star={hero().heroStarNum}
                items={heroGears(hero(), view().gearMap, props.season)}
                size={HERO_SIZE}
              />
            </EntityHover>
          )}
        </Each>
        <If when={heroes().length > HERO_VISIBLE}>
          <View
            testID="comp-more"
            class="flex-none items-center justify-center rounded-lg border border-dashed border-border bg-muted/40"
            style={{ width: MORE_SIZE, height: HERO_HEIGHT }}
          >
            <Text class="text-sm font-semibold text-muted-foreground">+{heroes().length - HERO_VISIBLE}</Text>
          </View>
        </If>
      </View>

      <View class="w-full flex-row items-end justify-between gap-3 border-t border-border pt-3">
        <View class="min-w-0 flex-1 gap-1.5">
          <View class="flex-row items-center gap-1" testID="comp-traits">
            <Each of={traitEntries()} key={(trait) => trait.id}>
              {(trait) => (
                <EntityHover
                  season={props.season}
                  entity={{ kind: "trait", id: trait().id, name: trait().name }}
                >
                  <TraitIcon name={trait().name} picture={compTraitPicture(trait().id, props.season)} size={TRAIT_SIZE} />
                </EntityHover>
              )}
            </Each>
            <If when={props.comp.traits.length > 4}>
              <Text class="text-xs text-muted-foreground">+{props.comp.traits.length - 4}</Text>
            </If>
          </View>
          <Text class="truncate text-xs text-muted-foreground">
            {props.comp.traits.map((trait) => trait.name).slice(0, 3).join(" · ") || "无羁绊数据"}
          </Text>
        </View>
        <View class="flex-row items-end gap-2">
          <MiniStat
            label="前四率"
            value={formatPercent(props.comp.top4Rate)}
            tone={rateTone(props.comp.top4Rate, 55, 45)}
          />
          <MiniStat label="登顶率" value={formatPercent(props.comp.topRate)} tone={rateTone(props.comp.topRate, 15, 8)} />
          <MiniStat label="出场率" value={formatPlayRate(props.comp.pickRate)} />
        </View>
      </View>

    </Button>
  );
}
