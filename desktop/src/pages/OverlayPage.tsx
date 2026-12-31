import { effect, Image, Scroll, Text, View } from "nsh";
import { Button, Kbd, KbdGroup, ToggleGroup, ToggleGroupItem } from "nsh-ui";
import {
  NEXT_SHORTCUT,
  OVERLAY_SIZE,
  TOGGLE_SHORTCUT,
  nextComp,
  overlayCount,
  overlayHotkeys,
  overlayOn,
  overlaySource,
  overlayWindowOk,
  prevComp,
  registerHotkeys,
  setOverlaySource,
  shortcutCaps,
  startOverlay,
  stopOverlay,
} from "../overlay";
import { OverlayContent } from "../components/overlay/OverlayContent";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { Panel } from "../ui/Panel";
import logo from "../../assets/jcc-logo.png";

const TOGGLE_CAPS = shortcutCaps(TOGGLE_SHORTCUT);
const NEXT_CAPS = shortcutCaps(NEXT_SHORTCUT);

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

  return (
    <PageEnter>
      <PageHeader title="悬浮窗" eyebrow="工具" />
      <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
        <View class="flex-row flex-wrap items-start gap-4">
          <Panel class="min-w-[320px] flex-1 gap-4 p-5">
            <View class="flex-row items-center gap-3">
              <Image src={logo} accessible={false} class="size-10 flex-none rounded-lg object-contain" />
              <View class="min-w-0 flex-1 gap-0.5">
                <Text class="text-sm font-semibold text-foreground">对局悬浮窗</Text>
                <Text class="truncate text-xs text-muted-foreground">对局中按热键呼出站位棋盘</Text>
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
          <View class="flex-none gap-2">
            <Text class="text-xs font-medium leading-4 tracking-wider text-gold">预览</Text>
            <View
              testID="overlay-preview"
              class="flex-none"
              style={{ width: OVERLAY_SIZE.width, height: OVERLAY_SIZE.height }}
            >
              <OverlayContent />
            </View>
          </View>
        </View>
      </Scroll>
    </PageEnter>
  );
}
