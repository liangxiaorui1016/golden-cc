import { effect, Image, resource, Text, View } from "nsh";
import { Spinner } from "nsh-ui";
import { fetchCompDetail, fetchCompRank } from "../../data/dataj";
import { loadOfficialSeason, officialHeroId } from "../../data/official";
import { traitTierEntries } from "../../data/statInfo";
import type { CompDetail, OfficialSeason } from "../../data/types";
import { favorites } from "../../favorites";
import {
  favoriteComps,
  overlayComps,
  overlayCount,
  overlayIndex,
  overlaySource,
  rankComps,
} from "../../overlay";
import { EmptyHint } from "../../ui/EmptyHint";
import type { BoardUnit } from "../Board";
import { boardUnitsFromComp, compTraitPicture } from "../compView";
import { HeroPortrait } from "../HeroPortrait";
import { ItemIcon } from "../ItemIcon";
import { TraitIcon } from "../TraitIcon";
import logo from "../../../assets/jcc-logo.png";

const DOT_LIMIT = 8;
const HERO_SIZE = 46;
const GEAR_SIZE = 14;
const TRAIT_SIZE = 28;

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

function buildTrait(
  ref: { id: string; name: string },
  detail: CompDetail,
  season: OfficialSeason | null,
): OverlayTrait {
  const row = season?.traits[String(ref.id)];
  const mark = String(row?.["checkId"] ?? "").trim() || String(ref.id);
  const tiers = traitTierEntries(season, mark, ref.name);
  const fallback = Number(row?.["num"] ?? 0) || 0;
  const counted = traitCount(detail, season, mark);
  const count = counted > 0 ? counted : fallback;
  const values = tiers
    .map((entry) => String(entry["num"] ?? "").trim())
    .filter((value) => Number(value) > 0);
  const thresholds = values.length > 0 ? values : count > 0 ? [String(count)] : [];
  let step = -1;
  thresholds.forEach((value, index) => {
    if (Number(value) <= count) step = index;
  });
  if (step < 0 && tiers.length > 0) {
    const level = Number(row?.["level"] ?? 0) || 0;
    step = level > 0 ? Math.min(level - 1, thresholds.length - 1) : 0;
  }
  return {
    id: String(ref.id),
    name: ref.name,
    picture: compTraitPicture(ref.id, season),
    count,
    step,
    ticks: thresholds.map((value, index) => ({ value, active: index === step })),
  };
}

function overlayTraits(detail: CompDetail | null, season: OfficialSeason | null): OverlayTrait[] {
  if (!detail) return [];
  return detail.traits
    .map((ref) => buildTrait(ref, detail, season))
    .filter((trait) => trait.count > 0)
    .map((trait, index) => ({ trait, index }))
    .sort(
      (left, right) =>
        right.trait.step - left.trait.step ||
        right.trait.count - left.trait.count ||
        left.index - right.index,
    )
    .map((entry) => entry.trait);
}

function HeroCell(props: { unit: BoardUnit }) {
  const gear = () => props.unit.items ?? [];
  return (
    <View class="w-12 flex-none items-center gap-0.5" accessibilityLabel={props.unit.name}>
      <HeroPortrait
        name={props.unit.name}
        picture={props.unit.picture}
        price={props.unit.price}
        star={props.unit.star}
        size={HERO_SIZE}
      />
      <View class="h-3.5 flex-row items-center gap-0.5">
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
      <View class="items-start">
        <Text class="text-sm font-semibold tabular-nums text-gold">{trait().count}</Text>
        <View class="flex-row items-center gap-1">
          <Each of={trait().ticks} key={(tick) => tick.value}>
            {(tick) => (
              <Text
                class={`text-xs tabular-nums ${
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
    <View class="min-h-0 min-w-0 h-full w-full flex-1 flex-col gap-2 rounded-2xl border border-border bg-card p-3">
      <View class="flex-none flex-row items-center gap-2">
        <Image src={logo} accessible={false} class="size-5 flex-none rounded object-contain" />
        <Text class="min-w-0 flex-1 truncate text-sm font-semibold text-foreground">
          {current()?.name ?? ""}
        </Text>
        <If when={dots().length > 0}>
          <View testID="overlay-dots" class="flex-none flex-row items-center gap-1">
            <Each of={dots()} key={(index) => index}>
              {(index) => (
                <View class={`size-1.5 rounded-full ${index() === at() ? "bg-gold" : "bg-muted"}`} />
              )}
            </Each>
          </View>
        </If>
      </View>
      <If
        when={current()}
        else={
          <View class="min-h-0 flex-1 items-center justify-center">
            <If when={loading()} else={<EmptyHint text={emptyText()} />}>
              <Spinner size="lg" />
            </If>
          </View>
        }
      >
        <If when={comp()} else={<View class="min-h-0 flex-1 items-center justify-center"><Spinner size="lg" /></View>}>
          <View
            testID="overlay-heroes"
            class="w-full flex-none flex-row flex-wrap items-center gap-1"
          >
            <Each of={units()} key={(unit) => unit.key}>
              {(unit) => <HeroCell unit={unit()} />}
            </Each>
          </View>
          <If when={traits().length > 0}>
            <View
              testID="overlay-traits"
              class="min-h-0 w-full flex-1 flex-row flex-wrap content-center items-center gap-x-2 gap-y-1 border-t border-border pt-2"
            >
              <Each of={traits()} key={(trait) => trait.id}>
                {(trait) => <TraitCell trait={trait()} />}
              </Each>
            </View>
          </If>
        </If>
      </If>
    </View>
  );
}
