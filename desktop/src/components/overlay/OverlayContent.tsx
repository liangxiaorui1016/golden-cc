import { effect, Image, resource, Text, View } from "nsh";
import { Button, Spinner } from "nsh-ui";
import { fetchCompDetail, fetchCompRank } from "../../data/dataj";
import { loadOfficialSeason } from "../../data/official";
import { favorites } from "../../favorites";
import {
  favoriteComps,
  nextComp,
  overlayComps,
  overlayCount,
  overlayIndex,
  overlaySource,
  prevComp,
  rankComps,
  stopOverlay,
} from "../../overlay";
import { EmptyHint } from "../../ui/EmptyHint";
import { Board, type BoardUnit } from "../Board";
import { boardUnitsFromComp, compTraitPicture } from "../compView";
import { HeroPortrait } from "../HeroPortrait";
import { ItemIcon } from "../ItemIcon";
import { TraitIcon } from "../TraitIcon";
import logo from "../../../assets/jcc-logo.png";

function detailKey(compId: string, gameVersion: string): string {
  return `${gameVersion}\u0000${compId}`;
}

function splitDetailKey(key: string): { compId: string; gameVersion: string } {
  const at = key.indexOf("\u0000");
  if (at < 0) return { compId: key, gameVersion: "" };
  return { gameVersion: key.slice(0, at), compId: key.slice(at + 1) };
}

function HeroCell(props: { unit: BoardUnit }) {
  const gear = () => props.unit.items ?? [];
  return (
    <View class="items-center gap-1" accessibilityLabel={props.unit.name}>
      <HeroPortrait
        name={props.unit.name}
        picture={props.unit.picture}
        price={props.unit.price}
        star={props.unit.star}
        size={44}
      />
      <View class="h-4 flex-row items-center gap-0.5">
        <Each of={gear().slice(0, 3)} key={(item, index) => `${item.key ?? item.name ?? "gear"}-${index}`}>
          {(item) => <ItemIcon name={item().name ?? "装"} picture={item().src} size={16} />}
        </Each>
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

  const index = () => {
    const count = total();
    if (count === 0) return 0;
    const current = overlayIndex();
    return current > count - 1 ? count - 1 : current;
  };

  const current = () => list()[index()] ?? null;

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

  const traits = () => comp()?.traits ?? [];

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
      <View class="flex-row items-center gap-2">
        <Image src={logo} accessible={false} class="size-6 flex-none rounded-md object-contain" />
        <Text class="min-w-0 flex-1 truncate text-sm font-semibold text-foreground">
          {current()?.name ?? ""}
        </Text>
        <View class="flex-none flex-row items-center gap-0.5 rounded-full border border-border bg-background p-0.5">
          <Button
            variant="ghost"
            size="xs"
            iconOnly
            icon="chevron-left"
            accessibilityLabel="上一套阵容"
            onPress={prevComp}
          />
          <Button
            variant="ghost"
            size="xs"
            iconOnly
            icon="chevron-right"
            accessibilityLabel="下一套阵容"
            onPress={nextComp}
          />
        </View>
        <Button
          variant="ghost"
          size="xs"
          iconOnly
          icon="x"
          accessibilityLabel="关闭悬浮窗"
          onPress={stopOverlay}
        />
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
          <View class="w-full">
            <Board units={units()} season={season()} interactive={false} />
          </View>
          <View
            testID="overlay-heroes"
            class="min-h-0 w-full flex-1 flex-row flex-wrap content-start items-start gap-1.5 border-t border-border pt-2"
          >
            <Each of={units()} key={(unit) => unit.key}>
              {(unit) => <HeroCell unit={unit()} />}
            </Each>
          </View>
          <View
            testID="overlay-traits"
            class="w-full flex-row flex-wrap items-center gap-1.5 border-t border-border pt-2"
          >
            <Each of={traits()} key={(trait) => trait.id}>
              {(trait) => (
                <View accessibilityLabel={trait().name}>
                  <TraitIcon
                    name={trait().name}
                    picture={compTraitPicture(trait().id, season())}
                    size={26}
                  />
                </View>
              )}
            </Each>
          </View>
        </If>
      </If>
    </View>
  );
}
