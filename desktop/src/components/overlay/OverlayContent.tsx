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
import { Board } from "../Board";
import { boardUnitsFromComp } from "../compView";
import logo from "../../../assets/jcc-logo.png";

function detailKey(compId: string, gameVersion: string): string {
  return `${gameVersion}\u0000${compId}`;
}

function splitDetailKey(key: string): { compId: string; gameVersion: string } {
  const at = key.indexOf("\u0000");
  if (at < 0) return { compId: key, gameVersion: "" };
  return { gameVersion: key.slice(0, at), compId: key.slice(at + 1) };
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
    <View class="min-h-0 min-w-0 h-full w-full flex-1 flex-col gap-3 rounded-2xl border border-border bg-card p-3">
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
        <View class="min-h-0 w-full flex-1 items-center justify-center">
          <If when={comp()} else={<Spinner size="lg" />}>
            <View class="w-full">
              <Board units={units()} season={season()} interactive={false} />
            </View>
          </If>
        </View>
      </If>
    </View>
  );
}
