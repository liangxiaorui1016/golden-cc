/** 条目旁的视频讲解入口：已核实的直链视频优先，未命中落到 B 站搜索页（应用内 WebView）。 */
import { signal, Text, Video, View, WebView, openUrl } from "nsh";
import {
  Button,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "nsh-ui";
import { videoFor, type MediaKind, type MediaTarget } from "../data/media";

/** nsh-ui 0.2.1 的 IconName 没有播放图标，用主题前景色画一个几何三角形。 */
function PlayGlyph() {
  return (
    <View
      class="bg-current"
      style={{ width: 9, height: 11, clipPath: "polygon(0% 0%, 100% 50%, 0% 100%)" }}
    />
  );
}

export interface VideoButtonProps {
  kind: MediaKind;
  name: string;
  /** 条目的游戏内 id；命中按 id 映射的视频时优先使用。 */
  id?: string;
  /** 已解析好的目标；不传则按 kind / name / id 从内置表解析。 */
  target?: MediaTarget;
}

export function VideoButton(props: VideoButtonProps) {
  const target = () => props.target ?? videoFor(props.kind, props.name, props.id);
  const title = () => props.name + " · 视频讲解";
  return (
    <Dialog
      trigger={
        <Button
          variant="outline"
          size="sm"
          accessibilityLabel={"视频讲解：" + props.name}
        >
          <PlayGlyph />
          看视频
        </Button>
      }
    >
      <DialogContent class="max-w-[860px]">
        <DialogHeader>
          <DialogTitle>{title()}</DialogTitle>
          <DialogDescription>
            {target().mode === "video"
              ? "当前赛季官方 / 精选视频"
              : "在应用内打开 B 站搜索结果，选择视频播放"}
          </DialogDescription>
        </DialogHeader>
        {target().mode === "video" ? (
          <VideoPane target={target()} />
        ) : (
          <WebPagePane target={target()} />
        )}
      </DialogContent>
    </Dialog>
  );
}

function VideoPane(props: { target: MediaTarget }) {
  const started = signal(false);
  const loading = signal(false);
  const failed = signal(false);
  const browserFailed = signal(false);
  const openExternal = async () => {
    browserFailed.set(false);
    try {
      const result = await openUrl(props.target.url);
      if (!result.opened) browserFailed.set(true);
    } catch (_error) {
      browserFailed.set(true);
    }
  };
  return (
    <View class="gap-2">
      <View class="h-[428px] w-[760px] overflow-hidden rounded-xl border border-border bg-muted">
        <If when={!started()}>
          <View class="h-full w-full items-center justify-center gap-3 p-6">
            <Text class="text-sm text-muted-foreground">点击播放后加载视频</Text>
            <Button
              variant="outline"
              size="sm"
              accessibilityLabel={"播放：" + props.target.title}
              onPress={() => {
                started.set(true);
                loading.set(true);
                failed.set(false);
              }}
            >
              <PlayGlyph />
              播放
            </Button>
          </View>
        </If>
        <If when={started()}>
          <Video
            src={props.target.url}
            poster={props.target.poster}
            controls
            paused={false}
            class="h-full w-full"
            onLoadStart={() => {
              loading.set(true);
              failed.set(false);
            }}
            onLoad={() => loading.set(false)}
            onBuffer={(event) => loading.set(event.isBuffering)}
            onError={() => {
              loading.set(false);
              failed.set(true);
            }}
          />
        </If>
        <If when={started() && loading() && !failed()}>
          <View class="absolute inset-0 items-center justify-center bg-background/80">
            <Text class="text-sm text-muted-foreground">视频加载中…</Text>
          </View>
        </If>
        <If when={started() && failed()}>
          <View class="absolute inset-0 items-center justify-center gap-3 bg-background/90 p-6">
            <Text class="text-sm text-foreground">视频无法加载</Text>
            <Text class="text-xs text-muted-foreground">
              请检查网络，或改用系统浏览器打开。
            </Text>
            <Button
              variant="outline"
              size="sm"
              accessibilityLabel="在浏览器打开"
              onPress={openExternal}
            >
              在浏览器打开
            </Button>
            <If when={browserFailed()}>
              <Text class="text-xs text-muted-foreground">
                未能打开浏览器，请手动访问：{props.target.url}
              </Text>
            </If>
          </View>
        </If>
      </View>
      <View class="flex-row items-center justify-between gap-3">
        <Text class="text-xs text-muted-foreground">点击播放后开始播放</Text>
        <Text class="text-xs text-muted-foreground">
          {props.target.source ?? "官方 / 精选视频"}
        </Text>
      </View>
    </View>
  );
}

function WebPagePane(props: { target: MediaTarget }) {
  const failed = signal(false);
  const browserFailed = signal(false);
  const openExternal = async () => {
    browserFailed.set(false);
    try {
      const result = await openUrl(props.target.url);
      if (!result.opened) browserFailed.set(true);
    } catch (_error) {
      browserFailed.set(true);
    }
  };
  return (
    <View class="gap-2">
      <If when={!failed()}>
        <View class="h-[428px] w-[760px] overflow-hidden rounded-xl border border-border bg-background">
          <WebView
            src={props.target.url}
            scrollable
            class="h-full w-full"
            onError={() => failed.set(true)}
          />
        </View>
      </If>
      <If when={failed()}>
        <View class="h-[300px] w-[760px] items-center justify-center gap-3 rounded-xl border border-border bg-muted p-6">
          <Text class="text-sm text-foreground">无法在应用内打开</Text>
          <Text class="text-xs text-muted-foreground">
            可以改用系统浏览器打开 B 站搜索页。
          </Text>
          <Button
            variant="outline"
            size="sm"
            accessibilityLabel="在浏览器打开"
            onPress={openExternal}
          >
            在浏览器打开
          </Button>
          <If when={browserFailed()}>
            <Text class="text-xs text-muted-foreground">
              未能打开浏览器，请手动访问：{props.target.url}
            </Text>
          </If>
        </View>
      </If>
      <Text class="text-xs text-muted-foreground">
        来源：{props.target.source ?? "B 站搜索"}
      </Text>
    </View>
  );
}
