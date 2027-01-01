import { effect, Image, resource, Text, View } from "nsh";
import { currentWindow } from "nsh/desktop";
import { Spinner } from "nsh-ui";
import { fetchCompDetail, fetchCompRank } from "../../data/dataj";
import { loadOfficialSeason, officialHeroId } from "../../data/official";
import { traitTierEntries, traitTiers } from "../../data/statInfo";
import type { CompDetail, OfficialSeason, OfficialSeasonEntry } from "../../data/types";
import { favorites } from "../../favorites";
import { formatNumber, formatPercent } from "../../format";
import {
  OVERLAY_WINDOW_ID,
  applyOverlayHeight,
  favoriteComps,
  overlayComps,
  overlayCount,
  overlayIndex,
  overlaySource,
  overlayStyle,
  rankComps,
} from "../../overlay";
import { EmptyHint } from "../../ui/EmptyHint";
import { Board, type BoardUnit } from "../Board";
import { boardUnitsFromComp, compTraitPicture } from "../compView";
import { HeroPortrait } from "../HeroPortrait";
import { ItemIcon } from "../ItemIcon";
import { TraitIcon } from "../TraitIcon";
import logo from "../../../assets/jcc-logo.png";

const DOT_LIMIT = 8;
const HERO_SIZE = 42;
const GEAR_SIZE = 12;
const TRAIT_SIZE = 26;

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

interface OverlayStat {
  label: string;
  value: string;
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
  const entry = season?.heroes[officialHeroId(heroId)];
  if (!entry) return [];
  const raw = [entry["class"], entry["species"]];
  const marks: string[] = [];
  for (const value of raw) {
    for (const part of String(value ?? "").split("|")) {
      const mark = part.trim();
      if (mark && !marks.includes(mark)) marks.push(mark);
    }
  }
  return marks;
}

function traitCount(detail: CompDetail, season: OfficialSeason | null, mark: string): number {
  let count = 0;
  for (const hero of detail.heroes) {
    if (heroMarks(season, hero.heroId).includes(mark)) count += 1;
  }
  return count;
}

function traitRow(season: OfficialSeason | null, id: string): OfficialSeasonEntry | undefined {
  if (!season) return undefined;
  const key = String(id ?? "").trim();
  if (!key) return undefined;
  const direct = season.traits[key];
  if (direct) return direct;
  return Object.values(season.traits).find((entry) => String(entry["checkId"] ?? "") === key);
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

function overlayStats(detail: CompDetail | null): OverlayStat[] {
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
  const pick = detail.pickRate;
  if (typeof pick === "number" && Number.isFinite(pick)) {
    stats.push({ label: "登场", value: formatPercent(pick) });
  }
  return stats;
}

function inOverlayWindow(): boolean {
  try {
    return currentWindow().id === OVERLAY_WINDOW_ID;
  } catch {
    return false;
  }
}

function HeroCell(props: { unit: BoardUnit }) {
  const gear = () => props.unit.items ?? [];
  return (
    <View class="w-11 flex-none items-center gap-0.5" accessibilityLabel={props.unit.name}>
      <HeroPortrait
        name={props.unit.name}
        picture={props.unit.picture}
        price={props.unit.price}
        star={props.unit.star}
        size={HERO_SIZE}
      />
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
    <View testID="overlay-stat" class="flex-none items-end gap-0.5">
      <Text class="text-xs leading-4 text-muted-foreground">{props.stat.label}</Text>
      <Text class="text-sm font-semibold leading-4 tabular-nums text-gold">{props.stat.value}</Text>
    </View>
  );
}

function OverlayTopBar(props: { name: string; dots: number[]; active: number; stats: OverlayStat[] }) {
  return (
    <View
      testID="overlay-drag"
      class="w-full flex-none flex-row items-center gap-2"
      desktop={{ windowDrag: inOverlayWindow() }}
    >
      <Image src={logo} accessible={false} class="size-5 flex-none rounded object-contain" />
      <Text class="min-w-0 flex-1 truncate text-sm font-semibold text-foreground">{props.name}</Text>
      <Each of={props.stats} key={(stat) => stat.label}>
        {(stat) => <StatCell stat={stat()} />}
      </Each>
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

function HeroRow(props: { units: BoardUnit[] }) {
  return (
    <View testID="overlay-heroes" class="w-full flex-none flex-row flex-wrap items-center gap-1">
      <Each of={props.units} key={(unit) => unit.key}>
        {(unit) => <HeroCell unit={unit()} />}
      </Each>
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

function OverlayStrip(props: { units: BoardUnit[]; traits: OverlayTrait[] }) {
  return (
    <View testID="overlay-strip" class="w-full flex-none flex-col gap-2">
      <HeroRow units={props.units} />
      <If when={props.traits.length > 0}>
        <TraitRow traits={props.traits} />
      </If>
    </View>
  );
}

function OverlayPanel(props: {
  units: BoardUnit[];
  traits: OverlayTrait[];
  season: OfficialSeason | null;
}) {
  return (
    <View testID="overlay-panel" class="w-full flex-none flex-col gap-2">
      <HeroRow units={props.units} />
      <View testID="overlay-board" class="w-full flex-none border-t border-border pt-2">
        <Board units={props.units} season={props.season} interactive={false} />
      </View>
      <If when={props.traits.length > 0}>
        <TraitRow traits={props.traits} />
      </If>
    </View>
  );
}

export function OverlayContent() {
  const seasonRes = resource(async ({ signal }) => loadOfficialSeason(signal));
  const rankRes = resource(async ({ signal }) => fetchCompRank(signal));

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

  const detailRes = resource(key, (value, info) => {
    const target = splitDetailKey(value);
    return fetchCompDetail(target.compId, target.gameVersion, undefined, info.signal);
  });

  const comp = () => detailRes() ?? null;

  const units = () => {
    const detail = comp();
    return detail ? boardUnitsFromComp(detail, season()) : [];
  };

  const traits = () => overlayTraits(comp(), season());

  const stats = () => (overlayStyle() === "panel" ? overlayStats(comp()) : []);

  const loading = () => (overlaySource() === "rank" ? rankRes.loading() : false);

  const emptyText = () => (overlaySource() === "favorites" ? "还没有收藏阵容" : "暂无阵容");

  effect(() => {
    overlayCount.set(total());
  });

  effect(() => {
    const count = total();
    if (count > 0 && overlayIndex() > count - 1) overlayIndex.set(count - 1);
  });

  return (
    <View
      testID="overlay-card"
      class="min-w-0 w-full flex-col gap-2 rounded-2xl border border-border bg-card p-3"
      selectable={false}
      onLayout={(event) => applyOverlayHeight(Math.round(event.bounds.size.height))}
    >
      <OverlayTopBar name={current()?.name ?? ""} dots={dots()} active={at()} stats={stats()} />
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
            <OverlayPanel units={units()} traits={traits()} season={season()} />
          </If>
        </If>
      </If>
    </View>
  );
}
