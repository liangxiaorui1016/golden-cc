import { effect, Image, resource, signal, Text, View } from "nsh";
import { currentWindow } from "nsh/desktop";
import { Spinner } from "nsh-ui";
import {
  activePlatform,
  platformCompBattleBuildsData,
  platformCompDetailData,
  platformCompEquipsData,
  platformCompHeroesData,
  platformCompPositionData,
  platformCompRankData,
  platformEquipEntry,
  platformEquipImage,
  platformHeroEntry,
  platformHeroTraits,
  platformHexEntry,
  platformHexImage,
  platformSeasonData,
  platformTraitMatches,
  platformTraitRow,
} from "../../data/platform";
import { tftPositionCells } from "../../data/tft";
import { traitTierEntries, traitTiers } from "../../data/statInfo";
import type {
  BattleBuildGroup,
  BattleBuildHero,
  CompDetail,
  CompEquipStat,
  CompHeroStat,
  EquipRef,
  HeroRef,
  OfficialSeason,
  OfficialSeasonEntry,
} from "../../data/types";
import { favorites } from "../../favorites";
import { formatNumber, formatPercent, formatPlayRate } from "../../format";
import {
  OVERLAY_WINDOW_ID,
  applyOverlayHeight,
  favoriteComps,
  overlayComps,
  overlayIndex,
  overlaySource,
  overlayStyle,
  overlayTab,
  rankComps,
  setOverlayTab,
  syncOverlayComps,
  type OverlayTab,
} from "../../overlay";
import { EmptyHint } from "../../ui/EmptyHint";
import { Board, type BoardUnit } from "../Board";
import {
  boardUnitsFromComp,
  compHeroPicture,
  compTraitPicture,
  heroSort,
  withBoardPositions,
} from "../compView";
import { DistributionBars } from "../DistributionBars";
import { GameIcon } from "../GameIcon";
import { HeroPortrait } from "../HeroPortrait";
import { ItemIcon } from "../ItemIcon";
import { TierBadge } from "../TierBadge";
import { TraitIcon } from "../TraitIcon";
import logo from "../../../assets/jcc-logo.png";

const DOT_LIMIT = 8;
const HERO_SIZE = 42;
const CORE_SIZE = 40;
const CORE_LIMIT = 10;
const GEAR_SIZE = 12;
const TRAIT_SIZE = 26;
const MARK_LIMIT = 4;
const MARK_SIZE = 20;
const BADGE_SIZE = 20;
const PRIORITY_LIMIT = 8;
const PRIORITY_SIZE = 24;
const UNIT_SIZE = 26;
const CARRY_SIZE = 30;
const CARRY_GEAR = 16;
const GROUP_LIMIT = 4;
const GROUP_BOARD = 20;
const QUICK_LEFT_WIDTH = 348;
const QUICK_COLUMN_GAP = 16;
const QUICK_BLOCK_GAP = 8;
const QUICK_BUILD_GAP = 12;
const QUICK_BUILD_HERO = 28;
const QUICK_BUILD_HERO_LIMIT = 10;
const QUICK_BUILD_HERO_GAP = 4;
const QUICK_WIN_COLUMNS = 3;
const QUICK_WIN_GAP = 6;
const QUICK_WIN_ICON = 26;
const QUICK_WIN_CARD_HEIGHT = 40;
const QUICK_PRIORITY_COLUMNS = 5;
const QUICK_PRIORITY_LIMIT = 10;
const QUICK_PRIORITY_GAP = 6;
const QUICK_PRIORITY_ICON = 32;
const QUICK_PRIORITY_LABEL_LINE = 12;
const QUICK_PRIORITY_TILE = QUICK_PRIORITY_LABEL_LINE + QUICK_PRIORITY_ICON;
const QUICK_GEAR = 16;
const QUICK_CARRY = 44;
const QUICK_CARRY_COLUMNS = 2;
const QUICK_LOWER_COLUMNS = 2;
const QUICK_LEVELING_COLUMNS = 8;
const QUICK_LEVELING_GAP = 4;
const QUICK_LEVELING_GOLD_LINE = 12;
const RATE_MAX = 100;
const STAR_PLAY_RATE = 1;
const PRIORITY_SKIP = ["基础装备", "转职纹章"];
const SYNTHESIS_FIELDS = ["synthesis1", "synthesis2"];
const CARRY_ROLE_MAIN = "主C";
const CARRY_ROLE_SUB = "副C";
const EQUIP_CARRY_LIMIT = 3;
const LEVELING_ROWS: { level: number; round: string; gold: number }[] = [
  { level: 2, round: "1-3", gold: 0 },
  { level: 3, round: "1-4", gold: 2 },
  { level: 4, round: "2-1", gold: 8 },
  { level: 5, round: "2-5", gold: 18 },
  { level: 6, round: "3-2", gold: 32 },
  { level: 7, round: "3-5", gold: 52 },
  { level: 8, round: "4-2", gold: 88 },
  { level: 9, round: "5-1", gold: 136 },
];

const TAB_LABELS: Record<OverlayTab, string> = {
  quick: "速览",
  items: "装备",
  units: "英雄",
  comps: "变阵",
  conditions: "条件",
};

interface TraitTick {
  value: string;
  active: boolean;
}

interface OverlayTrait {
  id: string;
  name: string;
  picture?: string;
  count: number;
  step: number;
  ticks: TraitTick[];
}

export interface OverlayStat {
  label: string;
  value: string;
}

interface OverlayMark {
  id: string;
  name: string;
  picture?: string;
}

interface OverlayRosterRow {
  key: string;
  hero: HeroRef;
  picture?: string;
  marks: string[];
}

interface OverlayHex {
  id: string;
  name: string;
  icon?: string;
}

interface PriorityBasic {
  id: string;
  name: string;
  picture?: string;
  count: number;
}

interface QuickCarry {
  unit: BoardUnit;
  role: string;
}

function detailKey(compId: string, gameVersion: string): string {
  return `${gameVersion}\u0000${compId}`;
}

function splitDetailKey(key: string): { compId: string; gameVersion: string } {
  const at = key.indexOf("\u0000");
  if (at < 0) return { compId: key, gameVersion: "" };
  return { gameVersion: key.slice(0, at), compId: key.slice(at + 1) };
}

function heroMarks(season: OfficialSeason | null, heroId: string): string[] {
  return platformHeroTraits(season, heroId);
}

function traitCount(detail: CompDetail, season: OfficialSeason | null, mark: string): number {
  let count = 0;
  for (const hero of detail.heroes) {
    if (platformTraitMatches(season, mark, heroMarks(season, hero.heroId))) count += 1;
  }
  return count;
}

function traitRow(season: OfficialSeason | null, id: string): OfficialSeasonEntry | undefined {
  return platformTraitRow(season, id);
}

function buildTrait(
  ref: { id: string; name: string },
  detail: CompDetail,
  season: OfficialSeason | null,
): OverlayTrait {
  const row = traitRow(season, ref.id);
  const mark = String(row?.["checkId"] ?? "").trim() || String(ref.id);
  const tiers = traitTierEntries(season, mark, ref.name);
  const thresholds = traitTiers(tiers)
    .map((tier) => String(tier.threshold ?? "").trim())
    .filter((value) => Number(value) > 0);
  const fallback = Number(row?.["num"] ?? 0) || 0;
  const counted = traitCount(detail, season, mark);
  const count = counted > 0 ? counted : fallback;
  const values = thresholds.length > 0 ? thresholds : count > 0 ? [String(count)] : [];
  let step = -1;
  values.forEach((value, index) => {
    if (Number(value) <= count) step = index;
  });
  return {
    id: String(ref.id),
    name: ref.name,
    picture: compTraitPicture(ref.id, season),
    count,
    step,
    ticks: values.map((value, index) => ({ value, active: index === step })),
  };
}

function traitNoise(trait: OverlayTrait): boolean {
  return trait.ticks.length === 1 && Number(trait.ticks[0].value) <= 1;
}

function overlayTraits(detail: CompDetail | null, season: OfficialSeason | null): OverlayTrait[] {
  if (!detail) return [];
  return detail.traits
    .map((ref) => buildTrait(ref, detail, season))
    .filter((trait) => trait.step >= 0 && !traitNoise(trait))
    .map((trait, index) => ({ trait, index }))
    .sort(
      (left, right) =>
        right.trait.step - left.trait.step ||
        right.trait.count - left.trait.count ||
        left.index - right.index,
    )
    .map((entry) => entry.trait);
}

function overlayMarks(
  detail: CompDetail | null,
  traits: OverlayTrait[],
  season: OfficialSeason | null,
): OverlayMark[] {
  const list: OverlayMark[] = [];
  const push = (id: string, name: string, picture?: string) => {
    if (list.length >= MARK_LIMIT || list.some((item) => item.id === id)) return;
    list.push({ id, name, picture });
  };
  for (const trait of traits) push(trait.id, trait.name, trait.picture);
  for (const ref of detail?.traits ?? []) push(String(ref.id), ref.name, compTraitPicture(ref.id, season));
  return list;
}

export function overlayStats(detail: CompDetail | null): OverlayStat[] {
  if (!detail) return [];
  const stats: OverlayStat[] = [];
  const place = detail.avgPlacement;
  if (typeof place === "number" && Number.isFinite(place)) {
    stats.push({ label: "均排", value: formatNumber(place) });
  }
  const top4 = detail.top4Rate;
  if (typeof top4 === "number" && Number.isFinite(top4)) {
    stats.push({ label: "前四", value: formatPercent(top4) });
  }
  const top = detail.topRate;
  if (typeof top === "number" && Number.isFinite(top)) {
    stats.push({ label: "登顶", value: formatPercent(top) });
  }
  const pick = detail.pickRate;
  if (typeof pick === "number" && Number.isFinite(pick)) {
    stats.push({ label: "登场", value: formatPlayRate(pick) });
  }
  return stats;
}

function itemPriority(equips: CompEquipStat[], limit = PRIORITY_LIMIT): CompEquipStat[] {
  const typed = equips.filter((equip) => !PRIORITY_SKIP.includes(String(equip.type ?? "")));
  const list = typed.length > 0 ? typed : equips;
  return [...list].sort((a, b) => (b.sampleCount ?? 0) - (a.sampleCount ?? 0)).slice(0, limit);
}

function equipIdOrder(left: string, right: string): number {
  const diff = Number(left) - Number(right);
  return Number.isFinite(diff) && diff !== 0 ? diff : left.localeCompare(right);
}

function priorityBasics(season: OfficialSeason | null, equips: EquipRef[]): PriorityBasic[] {
  if (!season) return [];
  const counts = new Map<string, number>();
  for (const equip of equips) {
    const entry = platformEquipEntry(season, equip.equipId);
    if (!entry) continue;
    for (const field of SYNTHESIS_FIELDS) {
      const id = String(entry[field] ?? "").trim();
      if (!id || id === "0") continue;
      counts.set(id, (counts.get(id) ?? 0) + 1);
    }
  }
  return [...counts.entries()]
    .map(([id, count]) => ({
      id,
      count,
      name: platformEquipEntry(season, id)?.name ?? `装备 ${id}`,
      picture: platformEquipImage(season, id),
    }))
    .sort((left, right) => right.count - left.count || equipIdOrder(left.id, right.id));
}

function starMarks(stat: CompHeroStat | undefined): string[] {
  const rows = (stat?.starBreakdown ?? [])
    .filter((row) => (row.playRate ?? 0) >= STAR_PLAY_RATE || row.starLevel === 1)
    .sort((a, b) => a.starLevel - b.starLevel);
  const placed = rows
    .filter((row) => typeof row.avgPlacement === "number" && Number.isFinite(row.avgPlacement))
    .slice(0, 3);
  if (placed.length > 0) {
    return placed.map((row) => `${row.starLevel}★ ${formatNumber(row.avgPlacement)}`);
  }
  const best = rows
    .filter((row) => typeof row.playRate === "number" && Number.isFinite(row.playRate))
    .sort((a, b) => (b.playRate ?? 0) - (a.playRate ?? 0))[0];
  return best ? [`${best.starLevel}★ ${formatPercent(best.playRate)}`] : [];
}

function gearCarries(detail: CompDetail): string[] {
  const counts = new Map<string, number>();
  const count = (key: string) => counts.set(key, (counts.get(key) ?? 0) + 1);
  for (const equip of detail.equips ?? []) {
    const compHero = String(equip.compHeroId ?? "");
    if (compHero) count(`c:${compHero}`);
    else if (equip.heroId) count(`r:${String(equip.heroId)}`);
  }
  return detail.heroes
    .map((hero, index) => ({
      id: hero.id,
      index,
      count: counts.get(`c:${hero.id}`) ?? counts.get(`r:${String(hero.heroId)}`) ?? 0,
    }))
    .filter((row) => row.count > 0)
    .sort((left, right) => right.count - left.count || left.index - right.index)
    .slice(0, EQUIP_CARRY_LIMIT)
    .map((row) => row.id);
}

function conditionHexes(detail: CompDetail | null, season: OfficialSeason | null): OverlayHex[] {
  const rows: OverlayHex[] = [];
  for (const raw of detail?.conditions ?? []) {
    if (!raw || typeof raw !== "object") continue;
    const record = raw as Record<string, unknown>;
    if (String(record["type"] ?? "") !== "hex") continue;
    const id = String(record["value"] ?? "").trim();
    if (!id) continue;
    const entry = platformHexEntry(season, id);
    rows.push({ id, name: entry?.name ?? id, icon: platformHexImage(season, id) });
  }
  return rows;
}

function buildGroups(groups: BattleBuildGroup[]): BattleBuildGroup[] {
  return groups
    .filter((group) => (group.builds ?? []).length > 0)
    .sort((a, b) => (b.peopleNum ?? 0) - (a.peopleNum ?? 0))
    .slice(0, GROUP_LIMIT);
}

function readyLabel(groups: BattleBuildGroup[]): string {
  const counts = groups.map((group) => group.peopleNum ?? 0).filter((value) => value > 0);
  if (counts.length === 0) return "";
  return `${Math.max(...counts)} 人成型`;
}

function buildHeroEntry(
  season: OfficialSeason | null,
  hero: BattleBuildHero,
): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const direct = platformHeroEntry(season, hero.heroId);
  if (direct) return direct;
  return hero.heroBaseId === undefined ? undefined : platformHeroEntry(season, hero.heroBaseId);
}

function groupUnits(
  group: BattleBuildGroup,
  season: OfficialSeason | null,
  positions: Record<string, string>,
): BoardUnit[] {
  const best = [...(group.builds ?? [])].sort(
    (a, b) => (b.sampleCount ?? 0) - (a.sampleCount ?? 0),
  )[0];
  if (!best) return [];
  const units: BoardUnit[] = (best.heroes ?? []).map((hero, index) => {
    const entry = buildHeroEntry(season, hero);
    const price = Number(entry?.price ?? 0);
    return {
      key: `${hero.heroId}-${index}`,
      id: String(hero.heroId),
      position: hero.position,
      name: entry?.name ?? String(hero.heroId),
      picture: entry?.picture || entry?.icon,
      price: Number.isFinite(price) && price > 0 ? price : undefined,
      star: hero.heroStarNum ?? undefined,
    };
  });
  return withBoardPositions(units, positions);
}

function inOverlayWindow(): boolean {
  try {
    return currentWindow().id === OVERLAY_WINDOW_ID;
  } catch {
    return false;
  }
}

function finite(value: number | null | undefined): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function equipRate(value: number | null | undefined): string {
  const rate = finite(value);
  if (rate === null) return "";
  const bounded = rate < 0 ? 0 : rate > RATE_MAX ? RATE_MAX : rate;
  return `${Math.round(bounded)}%`;
}

function HeroCell(props: { unit: BoardUnit; named: boolean; size?: number }) {
  const gear = () => props.unit.items ?? [];
  const size = () => props.size ?? HERO_SIZE;
  return (
    <View class="w-11 flex-none items-center gap-0.5" accessibilityLabel={props.unit.name}>
      <HeroPortrait
        name={props.unit.name}
        picture={props.unit.picture}
        price={props.unit.price}
        star={props.unit.star}
        size={size()}
      />
      <If when={props.named}>
        <Text class="w-11 truncate text-center text-[11px] leading-4 text-muted-foreground">
          {props.unit.name}
        </Text>
      </If>
      <View class="h-3 flex-row items-center justify-center gap-0.5">
        <Each of={gear().slice(0, 3)} key={(item, index) => `${item.key ?? item.name ?? "gear"}-${index}`}>
          {(item) => <ItemIcon name={item().name ?? "装"} picture={item().src} size={GEAR_SIZE} />}
        </Each>
      </View>
    </View>
  );
}

function TraitCell(props: { trait: OverlayTrait }) {
  const trait = () => props.trait;
  return (
    <View
      class="flex-none flex-row items-center gap-1"
      accessibilityLabel={`${trait().name} 激活 ${trait().count}`}
    >
      <TraitIcon name={trait().name} picture={trait().picture} size={TRAIT_SIZE} />
      <View class="items-start gap-0.5">
        <Text testID="trait-count" class="text-sm font-semibold leading-4 tabular-nums text-gold">
          {trait().count}
        </Text>
        <View class="flex-row items-center gap-1">
          <Each of={trait().ticks} key={(tick) => tick.value}>
            {(tick) => (
              <Text
                testID={tick().active ? "trait-tick-on" : "trait-tick-off"}
                class={`text-xs leading-4 tabular-nums ${
                  tick().active ? "font-semibold text-gold" : "text-muted-foreground"
                }`}
              >
                {tick().value}
              </Text>
            )}
          </Each>
        </View>
      </View>
    </View>
  );
}

function StatCell(props: { stat: OverlayStat }) {
  return (
    <View testID="overlay-stat" class="w-14 flex-none items-center gap-0.5">
      <Text class="text-xs leading-4 text-muted-foreground">{props.stat.label}</Text>
      <Text class="text-sm font-semibold leading-4 tabular-nums text-gold">{props.stat.value}</Text>
    </View>
  );
}

function OverlayTopBar(props: {
  name: string;
  dots: number[];
  active: number;
  panel: boolean;
  tier: string | null;
  ready: string;
  marks: OverlayMark[];
}) {
  return (
    <View
      testID="overlay-drag"
      class="w-full flex-none flex-row items-center gap-2"
      desktop={{ windowDrag: inOverlayWindow() }}
    >
      <If
        when={props.panel}
        else={<Image src={logo} accessible={false} class="size-5 flex-none rounded object-contain" />}
      >
        <TierBadge tier={props.tier} size={BADGE_SIZE} />
      </If>
      <Text class="min-w-0 flex-1 truncate text-sm font-semibold text-foreground">{props.name}</Text>
      <If when={props.panel}>
        <If when={props.ready}>
          <Text testID="overlay-ready" class="flex-none text-xs leading-4 text-muted-foreground">
            {props.ready}
          </Text>
        </If>
        <View testID="overlay-marks" class="flex-none flex-row items-center gap-1">
          <Each of={props.marks} key={(mark) => mark.id}>
            {(mark) => <TraitIcon name={mark().name} picture={mark().picture} size={MARK_SIZE} />}
          </Each>
        </View>
      </If>
      <If when={props.dots.length > 0}>
        <View testID="overlay-dots" class="flex-none flex-row items-center gap-1">
          <Each of={props.dots} key={(index) => index}>
            {(index) => (
              <View class={`size-1.5 rounded-full ${index() === props.active ? "bg-gold" : "bg-muted"}`} />
            )}
          </Each>
        </View>
      </If>
    </View>
  );
}

function HeroRow(props: {
  units: BoardUnit[];
  named: boolean;
  size?: number;
  limit?: number;
  nowrap?: boolean;
}) {
  const units = () => (props.limit ? props.units.slice(0, props.limit) : props.units);
  return (
    <View
      testID="overlay-heroes"
      class={`w-full flex-none flex-row items-center gap-1 ${props.nowrap ? "" : "flex-wrap"}`}
    >
      <Each of={units()} key={(unit) => unit.key}>
        {(unit) => <HeroCell unit={unit()} named={props.named} size={props.size} />}
      </Each>
    </View>
  );
}

function CoreBand(props: { units: BoardUnit[]; stats: OverlayStat[] }) {
  return (
    <View testID="overlay-core" class="w-full flex-none flex-row items-center gap-3 pb-2">
      <View class="min-w-0 flex-1">
        <HeroRow units={props.units} named size={CORE_SIZE} limit={CORE_LIMIT} nowrap />
      </View>
      <View testID="overlay-core-stats" class="flex-none flex-row items-center gap-2">
        <Each of={props.stats} key={(stat) => stat.label}>
          {(stat) => <StatCell stat={stat()} />}
        </Each>
      </View>
    </View>
  );
}

function TraitRow(props: { traits: OverlayTrait[] }) {
  return (
    <View
      testID="overlay-traits"
      class="w-full flex-none flex-row flex-wrap items-center gap-x-2 gap-y-1 border-t border-border pt-2"
    >
      <Each of={props.traits} key={(trait) => trait.id}>
        {(trait) => <TraitCell trait={trait()} />}
      </Each>
    </View>
  );
}

function PanelTabs(props: { tabs: OverlayTab[]; active: OverlayTab }) {
  return (
    <View
      testID="overlay-tabs"
      class="w-full flex-none flex-row items-center gap-1 border-b border-border pb-1"
    >
      <Each of={props.tabs} key={(tab) => tab}>
        {(tab) => (
          <View
            testID={`overlay-tab-${tab()}`}
            role="button"
            accessibilityLabel={TAB_LABELS[tab()]}
            onPress={() => setOverlayTab(tab())}
            class={`flex-none items-center rounded-lg px-2 py-1 ${
              tab() === props.active ? "bg-muted" : ""
            }`}
          >
            <Text
              class={`text-sm leading-5 ${
                tab() === props.active ? "font-semibold text-foreground" : "text-muted-foreground"
              }`}
            >
              {TAB_LABELS[tab()]}
            </Text>
          </View>
        )}
      </Each>
    </View>
  );
}

function BuildSummary(props: { group: BattleBuildGroup; season: OfficialSeason | null }) {
  const roster = () => groupUnits(props.group, props.season, {});
  const units = () => roster().slice(0, QUICK_BUILD_HERO_LIMIT);
  const extra = () => roster().length - units().length;
  return (
    <View
      testID="overlay-quick-build"
      class="w-full flex-none flex-col gap-1"
      accessibilityLabel={`${props.group.peopleNum} 人成型变阵`}
    >
      <View class="w-full flex-row items-center gap-1.5">
        <Text
          testID="overlay-quick-build-people"
          class="flex-none text-xs font-semibold leading-4 tabular-nums text-foreground"
        >
          {`${props.group.peopleNum} 人成型`}
        </Text>
      </View>
      <View
        testID="overlay-quick-build-heroes"
        class="w-full flex-none flex-row items-center"
        style={{ gap: QUICK_BUILD_HERO_GAP }}
      >
        <Each of={units()} key={(unit) => unit.key}>
          {(unit) => (
            <HeroPortrait
              name={unit().name}
              picture={unit().picture}
              price={unit().price}
              star={unit().star}
              size={QUICK_BUILD_HERO}
            />
          )}
        </Each>
        <If when={extra() > 0}>
          <Text
            testID="overlay-quick-build-extra"
            class="flex-none text-[10px] font-semibold leading-4 tabular-nums text-muted-foreground"
          >
            {`+${extra()}`}
          </Text>
        </If>
      </View>
    </View>
  );
}

function WinHexCard(props: { hex: OverlayHex }) {
  return (
    <View
      testID="overlay-quick-hex"
      class="min-w-0 flex-row items-center gap-1.5 rounded-lg border border-border bg-background px-1.5"
      style={{ height: QUICK_WIN_CARD_HEIGHT }}
      accessibilityLabel={props.hex.name}
    >
      <GameIcon name={props.hex.name} src={props.hex.icon} size={QUICK_WIN_ICON} />
      <Text class="min-w-0 flex-1 truncate text-[11px] leading-4 text-foreground">{props.hex.name}</Text>
    </View>
  );
}

function WinTraitCard(props: { trait: OverlayTrait }) {
  const trait = () => props.trait;
  return (
    <View
      testID="overlay-quick-trait"
      class="min-w-0 flex-row items-center gap-1.5 rounded-lg border border-border bg-background px-1.5"
      style={{ height: QUICK_WIN_CARD_HEIGHT }}
      accessibilityLabel={`${trait().name} 激活 ${trait().count}`}
    >
      <TraitIcon name={trait().name} picture={trait().picture} size={QUICK_WIN_ICON} />
      <View class="min-w-0 flex-1 items-start">
        <Text
          testID="trait-count"
          class="text-[11px] font-semibold leading-4 tabular-nums text-gold"
        >
          {trait().count}
        </Text>
        <Text class="w-full truncate text-[11px] leading-4 text-muted-foreground">
          {trait().name}
        </Text>
      </View>
    </View>
  );
}

function QuickPriorityCell(props: { basic: PriorityBasic }) {
  return (
    <View
      testID="overlay-quick-priority-item"
      class="min-w-0 flex-col items-start"
      style={{ height: QUICK_PRIORITY_TILE }}
      accessibilityLabel={props.basic.name}
    >
      <Text
        testID="overlay-quick-priority-count"
        class="w-full flex-none truncate text-[10px] font-semibold leading-3 tabular-nums text-foreground"
        style={{ height: QUICK_PRIORITY_LABEL_LINE }}
      >
        {`×${props.basic.count}`}
      </Text>
      <View testID="overlay-quick-priority-icon" class="flex-none">
        <ItemIcon name={props.basic.name} picture={props.basic.picture} size={QUICK_PRIORITY_ICON} />
      </View>
    </View>
  );
}

function QuickCarryCell(props: { carry: QuickCarry }) {
  const gear = () => props.carry.unit.items ?? [];
  const main = () => props.carry.role === CARRY_ROLE_MAIN;
  return (
    <View
      testID="overlay-quick-carry"
      class="min-w-0 w-full flex-col items-center gap-0.5 rounded-lg bg-background p-1"
      accessibilityLabel={`${props.carry.unit.name} ${props.carry.role}`}
    >
      <HeroPortrait
        name={props.carry.unit.name}
        picture={props.carry.unit.picture}
        price={props.carry.unit.price}
        star={props.carry.unit.star}
        size={QUICK_CARRY}
      />
      <Text class="w-full truncate text-center text-[11px] leading-4 text-foreground">
        {props.carry.unit.name}
      </Text>
      <View class="h-4 w-full flex-row items-center justify-center">
        <Text
          testID="overlay-quick-carry-role"
          class={`flex-none text-[10px] font-semibold leading-4 ${main() ? "text-gold" : "text-muted-foreground"}`}
        >
          {props.carry.role}
        </Text>
      </View>
      <View class="h-5 w-full flex-row items-center justify-center gap-0.5">
        <Each of={gear().slice(0, 3)} key={(item, index) => `${item.key ?? item.name ?? "gear"}-${index}`}>
          {(item) => <ItemIcon name={item().name ?? "装"} picture={item().src} size={QUICK_GEAR} />}
        </Each>
      </View>
    </View>
  );
}

function QuickLeveling() {
  return (
    <View testID="overlay-quick-leveling" class="w-full flex-none flex-col items-center gap-1">
      <View class="w-full flex-col items-center gap-0.5">
        <Text
          testID="overlay-quick-leveling-title"
          class="text-xs font-semibold leading-4 text-foreground"
        >
          升级
        </Text>
      </View>
      <View
        testID="overlay-leveling-row"
        class="w-full flex-none"
        style={{
          display: "grid",
          gridTemplateColumns: `repeat(${QUICK_LEVELING_COLUMNS}, minmax(0, 1fr))`,
          gap: QUICK_LEVELING_GAP,
        }}
      >
        <Each of={LEVELING_ROWS} key={(row) => row.level}>
          {(row) => (
            <View testID="overlay-leveling-cell" class="min-w-0 flex-col items-center gap-0.5">
              <Text
                testID="overlay-leveling-level"
                class="flex-none text-[11px] leading-4 text-muted-foreground"
              >
                {`${row().level} 级`}
              </Text>
              <Text
                testID="overlay-leveling-round"
                class="flex-none text-[11px] font-semibold leading-4 tabular-nums text-foreground"
              >
                {row().round}
              </Text>
              <If
                when={row().gold > 0}
                else={
                  <View class="w-full flex-none" style={{ height: QUICK_LEVELING_GOLD_LINE }} />
                }
              >
                <View
                  class="flex-row items-center justify-center gap-0.5"
                  style={{ height: QUICK_LEVELING_GOLD_LINE }}
                >
                  <View class="size-2 flex-none rounded-full bg-gold" />
                  <Text
                    testID="overlay-leveling-gold"
                    class="flex-none text-[10px] font-semibold leading-3 tabular-nums text-gold"
                  >
                    {String(row().gold)}
                  </Text>
                </View>
              </If>
            </View>
          )}
        </Each>
      </View>
    </View>
  );
}

function QuickBuilds(props: { groups: BattleBuildGroup[]; season: OfficialSeason | null }) {
  return (
    <View
      testID="overlay-quick-builds"
      class="w-full flex-none flex-col"
      style={{ gap: QUICK_BUILD_GAP }}
    >
      <Text class="text-xs font-semibold leading-4 text-foreground">变阵</Text>
      <Each of={props.groups} key={(group) => group.peopleNum}>
        {(group) => <BuildSummary group={group()} season={props.season} />}
      </Each>
    </View>
  );
}

function QuickWinConditions(props: { hexes: OverlayHex[]; traits: OverlayTrait[] }) {
  return (
    <View
      testID="overlay-quick-win"
      class="w-full flex-none flex-col gap-1.5 border-t border-border pt-2"
    >
      <View class="w-full flex-col gap-0.5">
        <Text class="text-xs font-semibold leading-4 text-foreground">海克斯与羁绊</Text>
      </View>
      <If when={props.hexes.length > 0}>
        <View
          testID="overlay-quick-hexes"
          class="w-full flex-none"
          style={{
            display: "grid",
            gridTemplateColumns: `repeat(${QUICK_WIN_COLUMNS}, minmax(0, 1fr))`,
            gap: QUICK_WIN_GAP,
          }}
        >
          <Each of={props.hexes} key={(hex) => hex.id}>
            {(hex) => <WinHexCard hex={hex()} />}
          </Each>
        </View>
      </If>
      <If when={props.traits.length > 0}>
        <View
          testID="overlay-traits"
          class="w-full flex-none"
          style={{
            display: "grid",
            gridTemplateColumns: `repeat(${QUICK_WIN_COLUMNS}, minmax(0, 1fr))`,
            gap: QUICK_WIN_GAP,
          }}
        >
          <Each of={props.traits} key={(trait) => trait.id}>
            {(trait) => <WinTraitCard trait={trait()} />}
          </Each>
        </View>
      </If>
    </View>
  );
}

function QuickPriority(props: { basics: PriorityBasic[] }) {
  return (
    <View testID="overlay-quick-priority" class="min-w-0 flex-col gap-1">
      <View class="w-full flex-col gap-0.5">
        <Text
          testID="overlay-quick-priority-title"
          class="text-xs font-semibold leading-4 text-foreground"
        >
          装备
        </Text>
      </View>
      <View
        testID="overlay-quick-priority-row"
        class="w-full flex-none"
        style={{
          display: "grid",
          gridTemplateColumns: `repeat(${QUICK_PRIORITY_COLUMNS}, minmax(0, 1fr))`,
          gap: QUICK_PRIORITY_GAP,
        }}
      >
        <Each of={props.basics} key={(basic) => basic.id}>
          {(basic) => <QuickPriorityCell basic={basic()} />}
        </Each>
      </View>
    </View>
  );
}

function QuickCarries(props: { carries: QuickCarry[] }) {
  const columns = () => (props.carries.length < QUICK_CARRY_COLUMNS ? props.carries.length : QUICK_CARRY_COLUMNS);
  return (
    <View testID="overlay-quick-carries-block" class="min-w-0 flex-col gap-1">
      <View class="w-full flex-col gap-0.5">
        <Text
          testID="overlay-quick-carries-title"
          class="text-xs font-semibold leading-4 text-foreground"
        >
          主C
        </Text>
      </View>
      <View
        testID="overlay-quick-carries"
        class="w-full flex-none"
        style={{
          display: "grid",
          gridTemplateColumns: `repeat(${columns()}, minmax(0, 1fr))`,
          gap: QUICK_BLOCK_GAP,
        }}
      >
        <Each of={props.carries} key={(carry) => carry.unit.key}>
          {(carry) => <QuickCarryCell carry={carry()} />}
        </Each>
      </View>
    </View>
  );
}

function QuickLower(props: { basics: PriorityBasic[]; carries: QuickCarry[] }) {
  const columns = () =>
    props.basics.length > 0 && props.carries.length > 0 ? QUICK_LOWER_COLUMNS : 1;
  return (
    <View
      testID="overlay-quick-lower"
      class="w-full flex-none"
      style={{
        display: "grid",
        gridTemplateColumns: `repeat(${columns()}, minmax(0, 1fr))`,
        gap: QUICK_BLOCK_GAP,
      }}
    >
      <If when={props.basics.length > 0}>
        <QuickPriority basics={props.basics} />
      </If>
      <If when={props.carries.length > 0}>
        <QuickCarries carries={props.carries} />
      </If>
    </View>
  );
}

function QuickSection(props: {
  units: BoardUnit[];
  traits: OverlayTrait[];
  season: OfficialSeason | null;
  groups: BattleBuildGroup[];
  hexes: OverlayHex[];
  basics: PriorityBasic[];
  carries: QuickCarry[];
}) {
  const win = () => props.hexes.length > 0 || props.traits.length > 0;
  return (
    <View
      testID="overlay-quick"
      class="w-full flex-none flex-row items-start"
      style={{ gap: QUICK_COLUMN_GAP }}
    >
      <View
        testID="overlay-quick-left"
        class="flex-none flex-col"
        style={{ width: QUICK_LEFT_WIDTH, gap: QUICK_BLOCK_GAP }}
      >
        <If when={props.groups.length > 0}>
          <QuickBuilds groups={props.groups} season={props.season} />
        </If>
        <If when={win()}>
          <QuickWinConditions hexes={props.hexes} traits={props.traits} />
        </If>
      </View>
      <View
        testID="overlay-quick-right"
        class="min-w-0 flex-1 flex-col"
        style={{ gap: QUICK_BLOCK_GAP }}
      >
        <View testID="overlay-board" class="w-full flex-none">
          <Board units={props.units} season={props.season} interactive={false} />
        </View>
        <QuickLeveling />
        <QuickLower basics={props.basics} carries={props.carries} />
      </View>
    </View>
  );
}

function PriorityCell(props: { equip: CompEquipStat }) {
  return (
    <View
      testID="overlay-priority"
      class="flex-none flex-row items-center gap-1 rounded-lg bg-background p-1"
      accessibilityLabel={props.equip.name}
    >
      <ItemIcon name={props.equip.name} picture={props.equip.picture} size={PRIORITY_SIZE} />
      <View class="items-start">
        <Text class="w-16 truncate text-[11px] leading-4 text-foreground">{props.equip.name}</Text>
        <Text
          testID="overlay-priority-rate"
          class="text-[11px] font-semibold leading-4 tabular-nums text-gold"
        >
          {equipRate(props.equip.playRate)}
        </Text>
      </View>
    </View>
  );
}

function CarryCell(props: { unit: BoardUnit }) {
  const gear = () => props.unit.items ?? [];
  return (
    <View
      testID="overlay-carry"
      class="flex-none flex-row items-center gap-1.5 rounded-lg bg-background px-1.5 py-1"
      accessibilityLabel={props.unit.name}
    >
      <HeroPortrait
        name={props.unit.name}
        picture={props.unit.picture}
        price={props.unit.price}
        star={props.unit.star}
        size={CARRY_SIZE}
      />
      <Text class="flex-none text-xs text-foreground">{props.unit.name}</Text>
      <Each of={gear().slice(0, 3)} key={(item, index) => `${item.key ?? item.name ?? "gear"}-${index}`}>
        {(item) => <ItemIcon name={item().name ?? "装"} picture={item().src} size={CARRY_GEAR} />}
      </Each>
    </View>
  );
}

function ItemsSection(props: { priority: CompEquipStat[]; carries: BoardUnit[] }) {
  return (
    <View testID="overlay-items" class="w-full flex-none flex-col gap-2">
      <If when={props.priority.length > 0}>
        <View
          testID="overlay-priority-row"
          class="w-full flex-none flex-row flex-wrap items-center gap-1.5"
        >
          <Each of={props.priority} key={(equip) => String(equip.equipId)}>
            {(equip) => <PriorityCell equip={equip()} />}
          </Each>
        </View>
      </If>
      <If when={props.carries.length > 0}>
        <View testID="overlay-carries" class="w-full flex-none flex-row flex-wrap items-center gap-1.5">
          <Each of={props.carries} key={(unit) => unit.key}>
            {(unit) => <CarryCell unit={unit()} />}
          </Each>
        </View>
      </If>
    </View>
  );
}

function UnitRow(props: { row: OverlayRosterRow }) {
  return (
    <View testID="overlay-unit" class="min-w-0 flex-row items-center gap-1.5">
      <HeroPortrait
        name={props.row.hero.heroName}
        picture={props.row.picture}
        price={props.row.hero.price}
        star={props.row.hero.heroStarNum}
        size={UNIT_SIZE}
      />
      <Text class="min-w-0 flex-1 truncate text-xs text-foreground">{props.row.hero.heroName}</Text>
      <Each of={props.row.marks} key={(mark) => mark}>
        {(mark) => (
          <Text testID="overlay-star" class="flex-none text-xs tabular-nums text-muted-foreground">
            {mark()}
          </Text>
        )}
      </Each>
    </View>
  );
}

function UnitsSection(props: { rows: OverlayRosterRow[] }) {
  return (
    <View
      testID="overlay-units"
      class="w-full flex-none"
      style={{
        display: "grid",
        gridTemplateColumns: "repeat(2, minmax(0, 1fr))",
        columnGap: 16,
        rowGap: 6,
      }}
    >
      <Each of={props.rows} key={(row) => row.key}>
        {(row) => <UnitRow row={row()} />}
      </Each>
    </View>
  );
}

function GroupCard(props: {
  group: BattleBuildGroup;
  season: OfficialSeason | null;
  positions: Record<string, string>;
  zoom: boolean;
  onZoom: () => void;
  onCollapse: () => void;
}) {
  return (
    <View
      testID="overlay-group"
      role={props.zoom ? undefined : "button"}
      accessibilityLabel={`${props.group.peopleNum} 人变阵`}
      onPress={props.zoom ? undefined : props.onZoom}
      class={`flex-none flex-col gap-1 rounded-xl border border-border bg-background p-2 ${
        props.zoom ? "w-full" : ""
      }`}
    >
      <View class="w-full flex-row items-center gap-1.5">
        <Text class="flex-none text-xs font-semibold tabular-nums text-gold">
          {`${props.group.peopleNum} 人`}
        </Text>
        <If when={props.zoom}>
          <View class="min-w-0 flex-1 flex-row items-center justify-end">
            <View
              testID="overlay-group-collapse"
              role="button"
              accessibilityLabel="收起"
              onPress={() => props.onCollapse()}
              class="flex-none items-center rounded-lg bg-muted px-2 py-1"
            >
              <Text class="text-sm font-semibold leading-5 text-foreground">收起</Text>
            </View>
          </View>
        </If>
      </View>
      <Board
        units={groupUnits(props.group, props.season, props.positions)}
        size={props.zoom ? undefined : GROUP_BOARD}
        interactive={false}
      />
    </View>
  );
}

function CompsSection(props: {
  groups: BattleBuildGroup[];
  season: OfficialSeason | null;
  positions: Record<string, string>;
}) {
  const zoom = signal<number | null>(null);
  const keys = () =>
    props.groups
      .map((group) => `${group.peopleNum}:${group.builds?.[0]?.buildKey ?? ""}`)
      .join("|");
  effect(() => {
    keys();
    zoom.set(null);
  });
  const shown = () => {
    const hit = zoom();
    if (hit === null) return props.groups;
    const found = props.groups.find((group) => group.peopleNum === hit);
    return found ? [found] : props.groups;
  };
  return (
    <View testID="overlay-groups" class="w-full flex-none flex-row flex-wrap items-start gap-2">
      <Each of={shown()} key={(group) => group.peopleNum}>
        {(group) => (
          <GroupCard
            group={group()}
            season={props.season}
            positions={props.positions}
            zoom={zoom() !== null}
            onZoom={() => zoom.set(group().peopleNum ?? null)}
            onCollapse={() => zoom.set(null)}
          />
        )}
      </Each>
    </View>
  );
}

function ConditionCell(props: { hex: OverlayHex }) {
  return (
    <View
      testID="overlay-condition"
      class="flex-none flex-row items-center gap-1 rounded-lg bg-background p-1"
      accessibilityLabel={props.hex.name}
    >
      <GameIcon name={props.hex.name} src={props.hex.icon} size={MARK_SIZE} />
      <Text class="text-xs text-foreground">{props.hex.name}</Text>
    </View>
  );
}

function ConditionsSection(props: {
  hexes: OverlayHex[];
  dist: CompDetail["placementDistribution"];
  sampleCount: number | null | undefined;
}) {
  return (
    <View testID="overlay-conditions" class="w-full flex-none flex-col gap-2">
      <If when={props.hexes.length > 0}>
        <View testID="overlay-condition-row" class="w-full flex-none flex-row flex-wrap items-center gap-1.5">
          <Each of={props.hexes} key={(hex) => hex.id}>
            {(hex) => <ConditionCell hex={hex()} />}
          </Each>
        </View>
      </If>
      <If when={(props.dist ?? []).length > 0}>
        <View testID="overlay-dist" class="w-full flex-none">
          <DistributionBars entries={props.dist} sampleCount={props.sampleCount} />
        </View>
      </If>
    </View>
  );
}

function OverlayStrip(props: { units: BoardUnit[]; traits: OverlayTrait[] }) {
  return (
    <View testID="overlay-strip" class="w-full flex-none flex-col gap-2">
      <HeroRow units={props.units} named={false} />
      <If when={props.traits.length > 0}>
        <TraitRow traits={props.traits} />
      </If>
    </View>
  );
}

function OverlayPanel(props: {
  units: BoardUnit[];
  traits: OverlayTrait[];
  stats: OverlayStat[];
  season: OfficialSeason | null;
  tabs: OverlayTab[];
  tab: OverlayTab;
  priority: CompEquipStat[];
  quickBasics: PriorityBasic[];
  carries: BoardUnit[];
  carryCards: QuickCarry[];
  roster: OverlayRosterRow[];
  groups: BattleBuildGroup[];
  positions: Record<string, string>;
  hexes: OverlayHex[];
  dist: CompDetail["placementDistribution"];
  sampleCount: number | null | undefined;
}) {
  return (
    <View testID="overlay-panel" class="w-full flex-none flex-col gap-2">
      <CoreBand units={props.units} stats={props.stats} />
      <PanelTabs tabs={props.tabs} active={props.tab} />
      <If when={props.tab === "quick"}>
        <QuickSection
          units={props.units}
          traits={props.traits}
          season={props.season}
          groups={props.groups}
          hexes={props.hexes}
          basics={props.quickBasics}
          carries={props.carryCards}
        />
      </If>
      <If when={props.tab === "items"}>
        <ItemsSection priority={props.priority} carries={props.carries} />
      </If>
      <If when={props.tab === "units"}>
        <UnitsSection rows={props.roster} />
      </If>
      <If when={props.tab === "comps"}>
        <CompsSection groups={props.groups} season={props.season} positions={props.positions} />
      </If>
      <If when={props.tab === "conditions"}>
        <ConditionsSection hexes={props.hexes} dist={props.dist} sampleCount={props.sampleCount} />
      </If>
    </View>
  );
}

export function OverlayContent() {
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) => platformSeasonData(signal));
  const rankRes = resource(() => activePlatform(), async (_platform, { signal }) => platformCompRankData(signal));

  const season = () => seasonRes() ?? null;

  const list = () => {
    const rank = rankRes();
    return overlayComps(
      overlaySource(),
      rank ? rankComps(rank.comps, rank.gameVersion) : [],
      favoriteComps(favorites().comps),
    );
  };

  const total = () => list().length;

  const at = () => {
    const count = total();
    if (count === 0) return 0;
    const current = overlayIndex();
    return current > count - 1 ? count - 1 : current;
  };

  const dots = () => {
    const count = total();
    if (count < 2 || count > DOT_LIMIT) return [];
    return Array.from({ length: count }, (_, slot) => slot);
  };

  const current = () => list()[at()] ?? null;

  const key = () => {
    const item = current();
    return item ? detailKey(item.compId, item.gameVersion) : null;
  };

  const pieceKey = () => (overlayStyle() === "panel" ? key() : null);

  const detailRes = resource(key, (value, info) => {
    const target = splitDetailKey(value);
    return platformCompDetailData(target.compId, target.gameVersion, info.signal);
  });

  const equipsRes = resource(pieceKey, (value, info) => {
    const target = splitDetailKey(value);
    return platformCompEquipsData(target.compId, target.gameVersion, info.signal);
  });

  const heroesRes = resource(pieceKey, (value, info) => {
    const target = splitDetailKey(value);
    return platformCompHeroesData(target.compId, target.gameVersion, info.signal);
  });

  const buildsRes = resource(pieceKey, (value, info) => {
    const target = splitDetailKey(value);
    return platformCompBattleBuildsData(target.compId, target.gameVersion, info.signal);
  });

  const positionRes = resource(pieceKey, (value, info) => {
    const target = splitDetailKey(value);
    return platformCompPositionData(target.compId, info.signal);
  });

  const comp = () => detailRes() ?? null;

  const positions = () => {
    const result = positionRes();
    return result ? tftPositionCells(result) : {};
  };

  const units = () => {
    const detail = comp();
    return detail ? withBoardPositions(boardUnitsFromComp(detail, season()), positions()) : [];
  };

  const traits = () => overlayTraits(comp(), season());

  const priority = () => itemPriority(equipsRes()?.equips ?? []);

  const quickBasics = () =>
    priorityBasics(season(), comp()?.equips ?? []).slice(0, QUICK_PRIORITY_LIMIT);

  const carries = () => {
    const detail = comp();
    if (!detail) return [];
    const flagged = detail.heroes
      .filter((hero) => hero.isCarry || hero.isSubCarry)
      .map((hero) => hero.id);
    const wanted = flagged.length > 0 ? flagged : gearCarries(detail);
    const byKey = new Map(units().map((unit) => [unit.key, unit]));
    return wanted.map((key) => byKey.get(key)).filter((unit): unit is BoardUnit => unit !== undefined);
  };

  const carryCards = () => {
    const roles = new Map<string, string>();
    for (const hero of comp()?.heroes ?? []) {
      if (hero.isCarry) roles.set(hero.id, CARRY_ROLE_MAIN);
      else if (hero.isSubCarry) roles.set(hero.id, CARRY_ROLE_SUB);
    }
    const role = (unit: BoardUnit) => roles.get(unit.key) ?? CARRY_ROLE_MAIN;
    const list = carries();
    const main = list.filter((unit) => role(unit) === CARRY_ROLE_MAIN);
    const sub = list.filter((unit) => role(unit) === CARRY_ROLE_SUB);
    return [...main, ...sub].map((unit) => ({ unit, role: role(unit) }));
  };

  const roster = () => {
    const detail = comp();
    if (!detail) return [];
    const stats = heroesRes()?.heroes ?? [];
    return heroSort(detail.heroes).map((hero) => ({
      key: hero.id,
      hero,
      picture: compHeroPicture(hero, season()),
      marks: starMarks(stats.find((row) => String(row.heroId) === String(hero.heroId))),
    }));
  };

  const groups = () => buildGroups(buildsRes() ?? []);

  const hexes = () => conditionHexes(comp(), season());

  const dist = () => comp()?.placementDistribution ?? [];

  const tabs = () => {
    const list2: OverlayTab[] = ["quick"];
    if (priority().length > 0 || carries().length > 0) list2.push("items");
    if ((comp()?.heroes ?? []).length > 0) list2.push("units");
    if (groups().length > 0) list2.push("comps");
    if (hexes().length > 0 || dist().length > 0) list2.push("conditions");
    return list2;
  };

  const tab = () => {
    const want = overlayTab();
    return tabs().includes(want) ? want : "quick";
  };

  const loading = () => (overlaySource() === "rank" ? rankRes.loading() : false);

  const emptyText = () => (overlaySource() === "favorites" ? "还没有收藏阵容" : "暂无阵容");

  effect(() => {
    syncOverlayComps(list());
  });

  effect(() => {
    const want = overlayTab();
    if (want === "quick") return;
    if (tabs().includes(want)) return;
    if (
      detailRes.loading() ||
      equipsRes.loading() ||
      heroesRes.loading() ||
      buildsRes.loading()
    ) {
      return;
    }
    setOverlayTab("quick");
  });

  return (
    <View
      testID="overlay-card"
      class="min-w-0 w-full flex-col gap-2 rounded-2xl border border-border bg-card p-3"
      selectable={false}
      onLayout={(event) => applyOverlayHeight(Math.round(event.bounds.size.height))}
    >
      <OverlayTopBar
        name={current()?.name ?? ""}
        dots={dots()}
        active={at()}
        panel={overlayStyle() === "panel"}
        tier={comp()?.tier ?? null}
        ready={readyLabel(buildsRes() ?? [])}
        marks={overlayMarks(comp(), traits(), season())}
      />
      <If
        when={current()}
        else={
          <View class="w-full h-28 items-center justify-center">
            <If when={loading()} else={<EmptyHint text={emptyText()} />}>
              <Spinner size="lg" />
            </If>
          </View>
        }
      >
        <If
          when={comp()}
          else={
            <View class="w-full h-28 items-center justify-center">
              <If when={detailRes.error()} else={<Spinner size="lg" />}>
                <Text class="text-sm text-muted-foreground">加载失败</Text>
              </If>
            </View>
          }
        >
          <If
            when={overlayStyle() === "panel"}
            else={<OverlayStrip units={units()} traits={traits()} />}
          >
            <OverlayPanel
              units={units()}
              traits={traits()}
              stats={overlayStats(comp())}
              season={season()}
              tabs={tabs()}
              tab={tab()}
              priority={priority()}
              quickBasics={quickBasics()}
              carries={carries()}
              carryCards={carryCards()}
              roster={roster()}
              groups={groups()}
              positions={positions()}
              hexes={hexes()}
              dist={dist()}
              sampleCount={comp()?.sampleCount ?? null}
            />
          </If>
        </If>
      </If>
    </View>
  );
}
