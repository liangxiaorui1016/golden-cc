import { effect, Image, resource, Scroll, Text, View } from "nsh";
import { Button, Kbd, KbdGroup, ToggleGroup, ToggleGroupItem } from "nsh-ui";
import { fetchCompDetail, fetchCompRank } from "../data/dataj";
import { loadOfficialSeason } from "../data/official";
import type { OfficialSeason } from "../data/types";
import { favorites } from "../favorites";
import {
  NEXT_SHORTCUT,
  TOGGLE_SHORTCUT,
  favoriteComps,
  nextComp,
  overlayComps,
  overlayCount,
  overlayHotkeys,
  overlayIndex,
  overlayOn,
  overlaySize,
  overlaySource,
  overlayStyle,
  overlayWindowOk,
  prevComp,
  rankComps,
  registerHotkeys,
  setOverlaySource,
  setOverlayStyle,
  shortcutCaps,
  startOverlay,
  stopOverlay,
  type OverlayComp,
} from "../overlay";
import { OverlayContent } from "../components/overlay/OverlayContent";
import { boardUnitsFromComp } from "../components/compView";
import { HeroPortrait } from "../components/HeroPortrait";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { Panel } from "../ui/Panel";
import logo from "../../assets/jcc-logo.png";

const TOGGLE_CAPS = shortcutCaps(TOGGLE_SHORTCUT);
const NEXT_CAPS = shortcutCaps(NEXT_SHORTCUT);
const CARD_HEROES = 10;
const CARD_HERO_COLUMNS = 5;
const CARD_HERO_SIZE = 26;
const CARD_HERO_HEIGHT = 64;
const CARD_MIN_WIDTH = 260;

function OverlayCompCard(props: {
  comp: OverlayComp;
  position: number;
  active: boolean;
  season: OfficialSeason | null;
  onSelect: () => void;
}) {
  const detailRes = resource(async ({ signal }) =>
    fetchCompDetail(props.comp.compId, props.comp.gameVersion, undefined, signal),
  );
  const units = () => {
    const detail = detailRes();
    return detail ? boardUnitsFromComp(detail, props.season) : [];
  };
  return (
    <Button
      variant="ghost"
      size="sm"
      accessibilityLabel={`第 ${props.position + 1} 套 ${props.comp.name}`}
      onPress={props.onSelect}
      class={`h-auto w-full flex-col items-start justify-start gap-2 rounded-2xl border ${
        props.active ? "border-gold bg-gold/10" : "border-border bg-card"
      } p-3 text-left transition-colors duration-150 hover:border-gold/50 hover:bg-muted/40 active:opacity-90 motion-reduce:transition-none`}
    >
      <Text class="w-full truncate text-sm font-semibold text-foreground">{props.comp.name}</Text>
      <View
        testID="overlay-card-heroes"
        class="w-full"
        style={{
          display: "grid",
          gridTemplateColumns: `repeat(${CARD_HERO_COLUMNS}, 1fr)`,
          columnGap: 4,
          rowGap: 4,
          height: CARD_HERO_HEIGHT,
        }}
      >
        <Each of={units().slice(0, CARD_HEROES)} key={(unit) => unit.key}>
          {(unit) => (
            <View class="items-center justify-start">
              <HeroPortrait
                name={unit().name}
                picture={unit().picture}
                price={unit().price}
                star={unit().star}
                size={CARD_HERO_SIZE}
              />
            </View>
          )}
        </Each>
      </View>
    </Button>
  );
}

function HotkeyCaps(props: { caps: string[] }) {
  return (
    <KbdGroup>
      <Kbd>{props.caps[0] ?? ""}</Kbd>
      <If when={props.caps.length > 1}>
        <Text class="text-xs text-muted-foreground">+</Text>
        <Kbd>{props.caps[1] ?? ""}</Kbd>
      </If>
      <If when={props.caps.length > 2}>
        <Text class="text-xs text-muted-foreground">+</Text>
        <Kbd>{props.caps[2] ?? ""}</Kbd>
      </If>
    </KbdGroup>
  );
}

export function OverlayPage() {
  effect(() => {
    void registerHotkeys();
  });

  const toggle = () => {
    if (overlayOn()) stopOverlay();
    else startOverlay();
  };

  const statusText = () => {
    if (!overlayWindowOk()) return "悬浮窗不可用";
    const state = overlayHotkeys();
    if (state.toggle === false || state.next === false) return "热键被占用";
    return "";
  };

  const rankRes = resource(async ({ signal }) => fetchCompRank(signal));
  const seasonRes = resource(async ({ signal }) => loadOfficialSeason(signal));

  const season = () => seasonRes() ?? null;

  const comps = () => {
    const rank = rankRes();
    return overlayComps(
      overlaySource(),
      rank ? rankComps(rank.comps, rank.gameVersion) : [],
      favoriteComps(favorites().comps),
    );
  };

  return (
    <PageEnter>
      <PageHeader title="悬浮窗" eyebrow="工具" />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <View class="flex-row flex-wrap items-stretch gap-4">
          <Panel class="min-w-[320px] flex-1 justify-between gap-4 p-5">
            <View class="flex-row items-center gap-3">
              <Image src={logo} accessible={false} class="size-10 flex-none rounded-lg object-contain" />
              <View class="min-w-0 flex-1">
                <Text class="truncate text-sm font-semibold text-foreground">对局悬浮窗</Text>
              </View>
              <Button
                icon={overlayOn() ? "eye-off" : "eye"}
                accessibilityLabel="悬浮窗开关"
                onPress={toggle}
              >
                {overlayOn() ? "关闭悬浮窗" : "开启悬浮窗"}
              </Button>
            </View>
            <If when={statusText()}>
              <Text class="text-xs text-muted-foreground">{statusText()}</Text>
            </If>
            <View class="gap-2">
              <View class="flex-row items-center gap-3">
                <Text class="w-16 text-xs text-muted-foreground">显示/隐藏</Text>
                <HotkeyCaps caps={TOGGLE_CAPS} />
              </View>
              <View class="flex-row items-center gap-3">
                <Text class="w-16 text-xs text-muted-foreground">下一套</Text>
                <HotkeyCaps caps={NEXT_CAPS} />
              </View>
            </View>
            <View class="flex-row flex-wrap items-center gap-2">
              <ToggleGroup
                variant="outline"
                size="sm"
                class="flex-row"
                value={[overlayStyle()]}
                onChange={({ value }) => {
                  const next = value[0];
                  if (next === "strip" || next === "panel") setOverlayStyle(next);
                }}
                accessibilityLabel="悬浮窗样式"
              >
                <ToggleGroupItem value="strip" accessibilityLabel="紧凑条">
                  紧凑条
                </ToggleGroupItem>
                <ToggleGroupItem value="panel" accessibilityLabel="完整面板">
                  完整面板
                </ToggleGroupItem>
              </ToggleGroup>
              <ToggleGroup
                variant="outline"
                size="sm"
                class="flex-row"
                value={[overlaySource()]}
                onChange={({ value }) => {
                  const next = value[0];
                  if (next === "rank" || next === "favorites") setOverlaySource(next);
                }}
                accessibilityLabel="悬浮窗阵容来源"
              >
                <ToggleGroupItem value="rank" accessibilityLabel="强势阵容">
                  强势阵容
                </ToggleGroupItem>
                <ToggleGroupItem value="favorites" accessibilityLabel="我的收藏">
                  我的收藏
                </ToggleGroupItem>
              </ToggleGroup>
              <Button
                variant="outline"
                size="sm"
                icon="chevron-left"
                accessibilityLabel="上一套阵容"
                disabled={overlayCount() < 2}
                onPress={prevComp}
              >
                上一套
              </Button>
              <Button
                variant="outline"
                size="sm"
                icon="chevron-right"
                accessibilityLabel="下一套阵容"
                disabled={overlayCount() < 2}
                onPress={nextComp}
              >
                下一套
              </Button>
            </View>
          </Panel>
          <View testID="overlay-preview-col" class="flex-none flex-col justify-end gap-2">
            <Text class="text-xs font-medium leading-4 tracking-wider text-gold">预览</Text>
            <View
              testID="overlay-preview"
              class="flex-none"
              style={{ width: overlaySize().width, height: overlaySize().height }}
            >
              <OverlayContent />
            </View>
          </View>
        </View>
        <If when={comps().length > 0}>
          <View
            testID="overlay-comps"
            class="w-full gap-3"
            style={{
              display: "grid",
              gridTemplateColumns: `repeat(auto-fill, minmax(${CARD_MIN_WIDTH}px, 1fr))`,
            }}
          >
            <Each of={comps()} key={(comp, index) => `${comp.compId}-${index}`}>
              {(comp, index) => (
                <OverlayCompCard
                  comp={comp()}
                  position={index()}
                  active={index() === overlayIndex()}
                  season={season()}
                  onSelect={() => overlayIndex.set(index())}
                />
              )}
            </Each>
          </View>
        </If>
      </Scroll>
    </PageEnter>
  );
}
