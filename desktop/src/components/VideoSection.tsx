import { Image, resource, signal, Text, Video, View, openUrl } from "nsh";
import {
  Button,
  Dialog,
  DialogContent,
  Skeleton,
  Spinner,
} from "nsh-ui";
import {
  activePlatform,
  platformVideoPlayback,
  platformVideos,
  platformSupports,
  type MediaKind,
  type VideoHit,
  type VideoPlayback,
} from "../data/platform";
import type { OfficialSeason } from "../data/types";
import { formatCompact } from "../format";
import { Panel, SectionHeader } from "../ui/Panel";

function PlayGlyph() {
  return (
    <View
      class="bg-current"
      style={{ width: 9, height: 11, clipPath: "polygon(0% 0%, 100% 50%, 0% 100%)" }}
    />
  );
}

function VideoPane(props: { url: string; poster: string; pageUrl: string }) {
  const loading = signal(true);
  const failed = signal(false);
  return (
    <View class="relative h-[428px] w-[760px] overflow-hidden rounded-xl border border-border bg-muted">
      <If when={!failed()}>
        <Video
          src={props.url}
          poster={props.poster}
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
      <If when={loading() && !failed()}>
        <View class="absolute inset-0 items-center justify-center gap-2 bg-background/80">
          <Spinner size="lg" />
          <Text class="text-sm text-muted-foreground">视频加载中…</Text>
        </View>
      </If>
      <If when={failed()}>
        <View class="absolute inset-0 items-center justify-center gap-3 bg-background/90 p-6">
          <Text class="text-sm text-foreground">视频无法加载</Text>
          <Text class="text-xs text-muted-foreground">请检查网络，或改用浏览器打开。</Text>
          <BrowserFallback url={props.pageUrl} />
        </View>
      </If>
    </View>
  );
}

function BrowserFallback(props: { url: string }) {
  const browserFailed = signal(false);
  const openExternal = async () => {
    browserFailed.set(false);
    try {
      const result = await openUrl(props.url);
      if (!result.opened) browserFailed.set(true);
    } catch (_error) {
      browserFailed.set(true);
    }
  };
  return (
    <View class="items-center gap-2">
      <Button
        variant="outline"
        size="sm"
        accessibilityLabel="在浏览器打开"
        onPress={openExternal}
      >
        在浏览器打开
      </Button>
      <If when={browserFailed()}>
        <Text class="text-center text-xs text-muted-foreground">
          未能打开浏览器，请手动访问：{props.url}
        </Text>
      </If>
    </View>
  );
}

function VideoPlayerDialog(props: { video: VideoHit; onClose: () => void }) {
  const playback = resource(() => props.video.bvid, async (bvid, { signal }) => {
    const outcome = await platformVideoPlayback(bvid, signal);
    return outcome.supported ? (outcome.data as VideoPlayback) : null;
  });
  const loading = () => {
    const state = playback.state();
    return state === "unresolved" || state === "pending";
  };
  return (
    <Dialog open accessibilityLabel="视频" onOpenChange={({ open }) => { if (!open) props.onClose(); }}>
      <DialogContent class="max-w-[860px]">
        <View class="w-[760px] max-w-full gap-2">
          <If when={loading()}>
            <View class="h-[428px] w-full items-center justify-center gap-3 rounded-xl border border-border bg-muted">
              <Spinner size="lg" />
              <Text class="text-sm text-muted-foreground">正在准备视频…</Text>
            </View>
          </If>
          <If when={!!playback.error()}>
            <View class="h-[428px] w-full items-center justify-center gap-3 rounded-xl border border-border bg-muted p-6">
              <Text class="text-sm text-foreground">视频无法加载</Text>
              <Text class="text-xs text-muted-foreground">请检查网络，或改用浏览器打开。</Text>
              <BrowserFallback url={props.video.pageUrl} />
            </View>
          </If>
          <If when={playback()}>
            {(target) => (
              <VideoPane
                url={target().url}
                poster={props.video.cover}
                pageUrl={target().pageUrl}
              />
            )}
          </If>
        </View>
      </DialogContent>
    </Dialog>
  );
}

function VideoCard(props: { video: VideoHit; onPlay: () => void }) {
  return (
    <Button
      variant="ghost"
      size="sm"
      accessibilityLabel={`播放视频：${props.video.title}`}
      onPress={props.onPlay}
      class="h-auto w-full flex-col items-stretch justify-start gap-2 rounded-2xl border border-border bg-card p-2 text-left transition-colors duration-150 hover:border-gold/50 hover:bg-muted/60 active:opacity-90 motion-reduce:transition-none"
    >
      <View class="relative aspect-video w-full overflow-hidden rounded-xl bg-muted">
        <Image src={props.video.cover} accessible={false} fadeDuration={120} class="h-full w-full object-cover" />
        <View class="absolute inset-0 items-center justify-center">
          <View class="h-10 w-10 items-center justify-center rounded-full bg-background/90 text-foreground shadow-md">
            <PlayGlyph />
          </View>
        </View>
        <If when={props.video.duration}>
          <View class="absolute right-2 bottom-2 rounded-md bg-foreground/80 px-1.5 py-0.5">
            <Text class="text-xs tabular-nums text-background">{props.video.duration}</Text>
          </View>
        </If>
      </View>
      <View class="w-full gap-1 px-1 pb-1">
        <Text class="line-clamp-2 text-sm font-medium leading-snug text-foreground">
          {props.video.title}
        </Text>
        <Text class="truncate text-xs text-muted-foreground">
          {props.video.author} · {formatCompact(props.video.playCount)} 播放
        </Text>
      </View>
    </Button>
  );
}

export function VideoSection(props: {
  kind: MediaKind;
  name: string;
  season?: OfficialSeason | null;
}) {
  const videos = resource(
    () =>
      platformSupports("videos")
        ? ([
            props.kind,
            props.name,
            props.season?.seasonName ?? "",
            props.season?.seasonStartAt ?? "",
            (props.season?.oldSeasonNames ?? []).join("|"),
            activePlatform(),
          ] as const)
        : null,
    async ([kind, name], { signal }) => {
      const outcome = await platformVideos(kind, name, props.season ?? null, signal);
      return outcome.supported ? outcome.data : [];
    },
  );
  const selected = signal<VideoHit | null>(null);
  const accent = () =>
    props.kind === "equip" ? "bg-chart-4" : props.kind === "hex" ? "bg-chart-3" : "bg-chart-2";
  const loading = () => {
    const state = videos.state();
    return state === "unresolved" || state === "pending";
  };
  const list = () => videos() ?? [];
  const visible = () =>
    platformSupports("videos") && (loading() || !!videos.error() || list().length > 0);
  return (
    <If when={visible()}>
      <View class="gap-3">
        <SectionHeader title="视频讲解" accent={accent()} />

        <If when={loading()}>
          <View
            class="grid grid-cols-2 gap-4 xl:grid-cols-3"
            accessibilityLabel="视频加载中"
            accessibilityState={{ busy: true }}
          >
            <Each of={[0, 1, 2]} key={(index) => `video-skeleton-${index}`}>
              {() => (
                <View class="gap-2 rounded-2xl border border-border bg-card p-2">
                  <Skeleton class="aspect-video w-full rounded-xl" />
                  <Skeleton class="h-4 w-3/4 rounded" />
                  <Skeleton class="h-3 w-1/2 rounded" />
                </View>
              )}
            </Each>
          </View>
        </If>

        <If when={!loading() && !!videos.error()}>
          <Panel class="items-center gap-2 p-6">
            <Text class="text-sm text-foreground">视频加载失败</Text>
            <Text class="text-xs text-muted-foreground">请检查网络连接后重试。</Text>
            <Button variant="outline" size="sm" onPress={() => videos.refetch()}>
              重试
            </Button>
          </Panel>
        </If>

        <If when={!loading() && !videos.error() && list().length > 0}>
          <View class="grid grid-cols-2 gap-4 xl:grid-cols-3">
            <Each of={list()} key={(video) => video.bvid}>
              {(video) => (
                <VideoCard video={video()} onPlay={() => selected.set(video())} />
              )}
            </Each>
          </View>
        </If>

        <If when={selected()}>
          {(video) => (
            <VideoPlayerDialog video={video()} onClose={() => selected.set(null)} />
          )}
        </If>
      </View>
    </If>
  );
}
