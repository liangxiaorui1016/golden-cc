/** 推荐阵容详情：阶段站位（4~9 级）、海克斯推荐、阵容码与分区运营攻略。 */
import { Clipboard, effect, linkedSignal, resource, Scroll, signal, Text, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Button,
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
  HoverCard,
  Icon,
  Spinner,
  toast,
  ToggleGroup,
  ToggleGroupItem,
} from "nsh-ui";
import { activePlatform, platformLineupsData, platformSeasonData } from "../data/platform";
import { officialLineupsArtworkUrls, prefetchArtwork } from "../data/artwork";
import { hexDescription, hexEntry, shortenText } from "../data/statInfo";
import type { OfficialSeason } from "../data/types";
import { formatInt, timeShort } from "../format";
import { Panel, SectionHeader } from "../ui/Panel";
import { errorText } from "../ui/errorText";
import { Board } from "../components/Board";
import { EntityDialog } from "../components/EntityDialog";
import { GameIcon } from "../components/GameIcon";
import {
  boardUnitsFromOfficial,
  lineupHexIds,
  lineupLevels,
  lineupReplaceHexIds,
  officialHexIcon,
  officialHexName,
} from "../components/compView";
import { isFavoriteOfficial, toggleFavoriteOfficial } from "../favorites";
import { goOfficial, openHexDetail } from "../store";
import { PageEnter } from "../ui/PageEnter";

function StrategyCard(props: { title: string; text?: string }) {
  const open = signal(false);
  const body = () => props.text?.trim() ?? "";
  const hasBody = () => body().length > 0;
  const summary = () => {
    const first = body().split(/\r?\n/).map((line) => line.trim()).find((line) => line.length > 0) ?? "";
    const stop = first.search(/[。！？!?]/);
    const sentence = stop >= 0 ? first.slice(0, stop + 1) : first;
    return sentence.length > 48 ? `${sentence.slice(0, 48)}…` : sentence;
  };
  const toggle = () => open.update((value) => !value);
  return (
    <Panel class="min-w-[320px] flex-1 gap-2 p-4">
      <View class="flex-row items-center gap-2">
        <Text role="header" class="min-w-0 flex-1 truncate text-sm font-semibold text-foreground">
          {props.title}
        </Text>
        <If when={hasBody()}>
          <Button
            variant="ghost"
            size="xs"
            icon={open() ? "chevron-up" : "chevron-down"}
            expandable
            expanded={open()}
            accessibilityLabel={open() ? `收起${props.title}` : `展开${props.title}`}
            onPress={toggle}
            class="flex-none"
          >
            {open() ? "收起" : "展开"}
          </Button>
        </If>
      </View>
      <If
        when={hasBody()}
        else={<Text class="text-[15px] leading-6 text-muted-foreground">暂未填写这一节。</Text>}
      >
        <Text
          class={open() ? "text-[15px] leading-6 text-muted-foreground" : "truncate text-sm text-muted-foreground"}
        >
          {open() ? body() : summary()}
        </Text>
      </If>
    </Panel>
  );
}

function hexKindLabel(): string {
  return activePlatform() === "tft" ? "强化符文" : "海克斯";
}

function HexPreview(props: { id: string; season: OfficialSeason | null }) {
  const season = () => props.season;
  const entry = () => hexEntry(season(), props.id);
  const name = () => entry()?.name ?? officialHexName(season(), props.id);
  const level = () => {
    const value = entry()?.["level"];
    return value !== undefined && value !== "" ? `强化等级 ${value}` : hexKindLabel();
  };
  const description = () => hexDescription(entry());
  return (
    <View class="w-full gap-2.5">
      <View class="flex-row items-center gap-3">
        <GameIcon name={name()} src={entry()?.icon || entry()?.picture} size={48} />
        <View class="min-w-0 flex-1 gap-0.5">
          <Text class="truncate text-sm font-semibold text-foreground">{name()}</Text>
          <Text class="truncate text-xs text-muted-foreground">{level()}</Text>
        </View>
      </View>
      <If when={shortenText(description(), 96).length > 0 || activePlatform() !== "tft"}>
        <Text class="w-full text-xs leading-relaxed text-muted-foreground">
          {shortenText(description(), 96) || "暂无说明"}
        </Text>
      </If>
      <Text class="text-xs text-muted-foreground">点击查看完整数据</Text>
    </View>
  );
}

function HexGroup(props: {
  title: string;
  ids: string[];
  season: OfficialSeason | null;
  onOpen: (id: string) => void;
}) {
  const visible = () => props.ids.length > 0 || activePlatform() !== "tft";
  return (
    <If when={visible()}>
      <View class="gap-2">
        <Text class="text-xs font-medium text-muted-foreground">{props.title}</Text>
        <If when={props.ids.length > 0} else={<Text class="text-xs text-muted-foreground">暂无</Text>}>
          <View class="flex-row flex-wrap gap-2">
            <Each of={props.ids} key={(id) => id}>
              {(id) => {
                const name = () => officialHexName(props.season, id());
                return (
                  <HoverCard
                    class="w-80"
                    openDelay={180}
                    closeDelay={120}
                    placement="left"
                    align="start"
                    trigger={
                      <Button
                        variant="ghost"
                        size="xs"
                        accessibilityLabel={`查看${hexKindLabel()}${name()}`}
                        onPress={() => props.onOpen(id())}
                        class="h-auto flex-row items-center gap-1.5 rounded-lg border border-border bg-background p-1.5 transition-colors duration-150 hover:bg-muted/50 active:opacity-90 motion-reduce:transition-none"
                      >
                        <GameIcon name={name()} src={officialHexIcon(props.season, id())} size={28} />
                        <Text class="max-w-24 truncate text-xs text-foreground">{name()}</Text>
                      </Button>
                    }
                  >
                    <HexPreview id={id()} season={props.season} />
                  </HoverCard>
                );
              }}
            </Each>
          </View>
        </If>
      </View>
    </If>
  );
}

export function OfficialLineupDetail(props: { lineupId: string; title: string }) {
  const data = resource(
    () => `${activePlatform()}:${props.lineupId}`,
    async (_key, { signal }) => platformLineupsData(signal),
  );
  const seasonRes = resource(() => activePlatform(), async (_platform, { signal }) =>
    platformSeasonData(signal),
  );
  const lineup = () => data()?.items.find((item) => item.id === props.lineupId);
  const season = () => seasonRes() ?? null;
  const subtitle = () => {
    const item = lineup();
    if (!item) return "正在读取阵容详情…";
    const tft = activePlatform() === "tft";
    const parts: string[] = [];
    const time = timeShort(item.rel_time);
    if (time !== "—" || !tft) parts.push(time);
    if (tft && item.author) parts.push(item.author);
    const likes = Number(item.like ?? 0);
    if (!tft || likes > 0) parts.push(`赞 ${formatInt(likes)}`);
    return parts.join(" · ");
  };
  const strategyCards = () => {
    const item = lineup();
    if (!item) return [];
    const cards = [
      { title: "前期过渡", text: item.detail.early_info ?? "" },
      { title: "运营节奏", text: item.detail.d_time ?? "" },
      {
        title: "站位与对位",
        text: [item.detail.location_info, item.detail.enemy_info].filter(Boolean).join("\n\n"),
      },
      {
        title: "海克斯与装备",
        text: [item.detail.hex_info, item.detail.equipment_info].filter(Boolean).join("\n\n"),
      },
    ];
    if (activePlatform() !== "tft") return cards;
    return cards.filter((card) => card.text.trim().length > 0);
  };
  const showCode = () => {
    const item = lineup();
    if (!item) return false;
    return activePlatform() !== "tft" || item.shareCode.trim().length > 0;
  };
  const emptyBoardHint = () =>
    showCode()
      ? "这套阵容还没有提供分阶段站位，可以先看下方的阵容码与右侧的海克斯推荐。"
      : "这套阵容还没有提供分阶段站位，可以先看右侧的海克斯推荐。";

  effect(() => {
    const current = lineup();
    const currentSeason = season();
    if (current && currentSeason) {
      prefetchArtwork(officialLineupsArtworkUrls([current], currentSeason), { priority: "high" });
    }
  });

  const levels = () => (lineup() ? lineupLevels(lineup()!) : []);
  const availableLevels = () => levels().filter((item) => item.units.length > 0);
  const defaultLevel = () => {
    const list = availableLevels();
    return list.length > 0 ? list[list.length - 1].level : "9";
  };
  const level = linkedSignal(() => defaultLevel());
  const currentUnits = () => {
    const list = availableLevels();
    const found = list.find((item) => item.level === level()) ?? list[0];
    return found?.units ?? [];
  };
  const openHex = (id: string) => openHexDetail(id, officialHexName(season(), id));

  const copyCode = async () => {
    const code = lineup()?.shareCode;
    if (!code) return;
    try {
      const result = await Clipboard.writeText(code);
      toast(result === "failed" ? "复制失败，请手动选择阵容码" : "已复制阵容码");
    } catch {
      toast("复制失败，请手动选择阵容码");
    }
  };

  const loading = () => {
    const state = data.state();
    return state === "unresolved" || state === "pending";
  };

  return (
    <PageEnter>
      <View class="flex-row items-center gap-2 border-b border-border px-6 py-4">
        <Button
          variant="ghost"
          iconOnly
          icon="chevron-left"
          accessibilityLabel="返回推荐阵容"
          onPress={goOfficial}
        />
        <View class="min-w-0 flex-1 gap-0.5">
          <Text role="header" class="truncate text-xl font-semibold text-foreground">
            {lineup()?.name ?? props.title}
          </Text>
          <Text class="text-sm text-muted-foreground">
            {subtitle()}
          </Text>
        </View>
        <If when={lineup()?.shareCode}>
          <Button variant="outline" size="sm" icon="copy" accessibilityLabel="复制阵容码" onPress={copyCode}>
            复制阵容码
          </Button>
        </If>
        <If when={lineup()}>
          {(item) => (
            <Button
              variant="outline"
              size="sm"
              icon={isFavoriteOfficial(props.lineupId) ? "check" : "plus"}
              accessibilityLabel={isFavoriteOfficial(props.lineupId) ? "取消收藏阵容" : "收藏阵容"}
              onPress={() => {
                const added = toggleFavoriteOfficial({ lineupId: props.lineupId, name: item().name });
                toast(added ? "已收藏阵容" : "已取消收藏");
              }}
            >
              {isFavoriteOfficial(props.lineupId) ? "已收藏" : "收藏"}
            </Button>
          )}
        </If>
      </View>

      <If when={data.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mt-4 w-auto">
            <AlertTitle>阵容加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => data.refetch()}>重试</Button>
            </AlertAction>
          </Alert>
        )}
      </If>

      <If when={loading()}>
        <View class="flex-1 items-center justify-center gap-3" accessibilityLabel="阵容加载中" accessibilityState={{ busy: true }}>
          <Spinner size="lg" />
          <Text class="text-sm text-muted-foreground">正在读取阵容…</Text>
        </View>
      </If>

      <If when={!loading() && !data.error() && !!data() && !lineup()}>
        <Empty class="border border-dashed border-border">
          <EmptyHeader>
            <EmptyTitle>没有找到这套阵容</EmptyTitle>
            <EmptyDescription>它可能已从推荐阵容中移除。</EmptyDescription>
          </EmptyHeader>
          <EmptyContent>
            <Button variant="outline" size="sm" onPress={goOfficial}>返回推荐阵容</Button>
          </EmptyContent>
        </Empty>
      </If>

      <If when={lineup()}>
        {(item) => (
          <Scroll class="flex-1" contentClass="gap-4 p-6 pt-4" fadingEdgeLength={12}>
            <View class="flex-row flex-wrap items-start gap-4">
              <View class="min-w-[420px] flex-1 gap-4">
              <Panel class="gap-3 p-4">
                <SectionHeader
                  title="阶段站位"
                  action={
                    <If when={availableLevels().length > 0}>
                      <ToggleGroup
                        variant="outline"
                        size="xs"
                        value={[level()]}
                        onChange={({ value }) => value[0] && level.set(value[0])}
                        accessibilityLabel="阶段选择"
                      >
                        <Each of={availableLevels()} key={(item) => item.level}>
                          {(item) => <ToggleGroupItem value={item().level}>{`${item().level} 级`}</ToggleGroupItem>}
                        </Each>
                      </ToggleGroup>
                    </If>
                  }
                />
                <If
                  when={currentUnits().length > 0}
                  else={
                    <Empty class="border border-dashed border-border py-2">
                      <EmptyHeader>
                        <EmptyMedia variant="icon">
                          <Icon name="layout-dashboard" />
                        </EmptyMedia>
                        <EmptyTitle>暂无阶段站位</EmptyTitle>
                        <EmptyDescription>{emptyBoardHint()}</EmptyDescription>
                      </EmptyHeader>
                    </Empty>
                  }
                >
                  <Board units={boardUnitsFromOfficial(currentUnits(), season())} season={season()} />
                </If>
                <If when={currentUnits().length > 0}>
                  <Text class="text-xs text-muted-foreground">
                    当前 {level()} 级 · {currentUnits().length} 名英雄
                  </Text>
                </If>
              </Panel>
                <If when={showCode()}>
                  <Panel class="gap-2 p-4">
                    <SectionHeader
                      title="阵容码"
                      action={
                        <Button
                          variant="outline"
                          size="xs"
                          icon="copy"
                          accessibilityLabel="复制文本区阵容码"
                          onPress={copyCode}
                        >
                          复制
                        </Button>
                      }
                    />
                    <View selectable class="rounded-lg border border-border bg-background px-3 py-2">
                      <Text class="font-mono text-sm text-card-foreground">{item().shareCode || "—"}</Text>
                    </View>
                    <Text class="text-xs text-muted-foreground">在游戏内阵容导入处粘贴使用。</Text>
                  </Panel>
                </If>
              </View>

              <View class="w-72 flex-none gap-4">
                <Panel class="gap-3 p-4">
                  <SectionHeader title="海克斯推荐" />
                  <HexGroup title="推荐" ids={lineupHexIds(item())} season={season()} onOpen={openHex} />
                  <HexGroup
                    title="可替换"
                    ids={lineupReplaceHexIds(item())}
                    season={season()}
                    onOpen={openHex}
                  />
                </Panel>
              </View>
            </View>

            <If when={strategyCards().length > 0}>
              <View class="gap-2">
                <SectionHeader title="运营攻略" />
                <View class="flex-row flex-wrap gap-4">
                  <Each of={strategyCards()} key={(card) => card.title}>
                    {(card) => <StrategyCard title={card().title} text={card().text} />}
                  </Each>
                </View>
              </View>
            </If>
          </Scroll>
        )}
      </If>

      <EntityDialog />
    </PageEnter>
  );
}
