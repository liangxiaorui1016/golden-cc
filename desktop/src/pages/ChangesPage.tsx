/** 版本变动：当前官方版本 vs 上一版本，以美术资源卡片 + 详情卡片呈现差异。 */
import { computed, resource, Scroll, signal, Text, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Button,
  Dialog,
  DialogClose,
  DialogContent,
  DialogFooter,
  DialogTitle,
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
  Icon,
  Input,
  Select,
  type SelectItem,
} from "nsh-ui";
import {
  CATEGORY_LABELS,
  CHANGE_CATEGORIES,
  filterChangeItems,
  groupChangeItems,
  loadVersionChanges,
  type ChangeGroup,
} from "../data/changes";
import type { ChangeCategory, OfficialSeason, VersionChangeItem } from "../data/types";
import type { EntityKind, EntityRef } from "../data/entity";
import { loadOfficialSeason } from "../data/official";
import { GameIcon } from "../components/GameIcon";
import { HeroPortrait } from "../components/HeroPortrait";
import { TraitIcon } from "../components/TraitIcon";
import { EntityHover } from "../components/EntityHover";
import { clockShort } from "../format";
import logo from "../../assets/jcc-logo.png";
import { LoadingRows } from "../ui/LoadingCards";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { SectionHeader } from "../ui/Panel";
import { StatStrip } from "../ui/StatStrip";
import { errorText } from "../ui/errorText";

const CATEGORY_ITEMS: SelectItem[] = [
  { value: "all", title: "全部类别" },
  ...CHANGE_CATEGORIES.map((item) => ({ value: item.key, title: `${item.label}类别` })),
];

const ONLY_ITEMS: SelectItem[] = [
  { value: "all", title: "全部变化" },
  { value: "buff", title: "仅增强" },
  { value: "nerf", title: "仅削弱" },
];

/** 卡片/详情上的标签：新增、移除、增强、削弱、混合变化；判断不出方向的中性条目统称「调整」。 */
function changeLabel(item: VersionChangeItem): string {
  if (item.change === "added") return "新增";
  if (item.change === "removed") return "移除";
  if (item.direction === "buff") return "增强";
  if (item.direction === "nerf") return "削弱";
  if (item.direction === "mixed") return "混合变化";
  return "调整";
}

function pillTone(item: VersionChangeItem): string {
  if (item.change === "added") return "border-primary/30 bg-primary/10 text-primary";
  if (item.change === "removed") return "border-border bg-muted text-muted-foreground";
  if (item.direction === "buff") return "border-up/30 bg-up/10 text-up";
  if (item.direction === "nerf") return "border-down/30 bg-down/10 text-down";
  if (item.direction === "mixed") return "border-gold/40 bg-gold/10 text-gold";
  return "border-border bg-muted text-muted-foreground";
}

function cardBorder(item: VersionChangeItem): string {
  if (item.change === "added") return "border-primary/30";
  if (item.change === "removed") return "border-border";
  if (item.direction === "buff") return "border-up/30";
  if (item.direction === "nerf") return "border-down/30";
  if (item.direction === "mixed") return "border-gold/40";
  return "border-border";
}

function changeEntityKind(category: ChangeCategory): EntityKind | null {
  if (category === "hero") return "hero";
  if (category === "equip") return "equip";
  if (category === "trait") return "trait";
  if (category === "augment") return "hex";
  return null;
}

function changeEntity(item: VersionChangeItem): EntityRef | null {
  const kind = changeEntityKind(item.category);
  return kind ? { kind, name: item.name, picture: item.picture, price: item.price } : null;
}

function summaryText(item: VersionChangeItem): string {
  if (item.changes.length > 0) {
    const first = item.changes[0].text;
    return item.changes.length > 1 ? `${first} · 另有 ${item.changes.length - 1} 项` : first;
  }
  if (item.detail) return item.detail;
  if (item.change === "added") return "本版本新增";
  if (item.change === "removed") return "本版本移除";
  return "公告未给出具体数值";
}

function detailText(item: VersionChangeItem): string {
  if (item.detail) return item.detail;
  if (item.change === "added") return "本版本新增条目。";
  if (item.change === "removed") return "本版本移除条目。";
  return "公告未给出具体调整数值。";
}

/** 英雄头像 / 装备与海克斯图标 / 羁绊图标 / 机制图标。 */
function ChangeArt(props: { item: VersionChangeItem; size: number }) {
  const item = () => props.item;
  return (
    <View class="flex-none items-center justify-center" style={{ width: props.size }}>
      <If when={item().category === "hero"}>
        <HeroPortrait name={item().name} picture={item().picture} price={item().price} size={props.size} />
      </If>
      <If when={item().category === "trait"}>
        <TraitIcon name={item().name} picture={item().picture} size={props.size} />
      </If>
      <If when={item().category === "equip" || item().category === "augment"}>
        <GameIcon name={item().name} src={item().picture} size={props.size} />
      </If>
      <If when={item().category === "mechanic"}>
        <GameIcon name={item().name} src={item().picture || logo.url} size={props.size} />
      </If>
    </View>
  );
}

function ChangePill(props: { item: VersionChangeItem }) {
  return (
    <Text
      class={`flex-none rounded-full border px-2 py-0.5 text-[11px] font-medium leading-none ${pillTone(
        props.item,
      )}`}
    >
      {changeLabel(props.item)}
    </Text>
  );
}

function PendingPill() {
  return (
    <Text class="flex-none rounded-full border border-gold/50 bg-gold/10 px-2 py-0.5 text-[11px] font-medium leading-none text-gold">
      待确认
    </Text>
  );
}

function ChangeCard(props: {
  item: VersionChangeItem;
  season: OfficialSeason | null;
  onOpen: () => void;
}) {
  const item = () => props.item;
  const entity = () => changeEntity(item());
  return (
    <Button
      variant="ghost"
      size="sm"
      accessibilityLabel={`查看${item().name}的变动`}
      onPress={props.onOpen}
      class={`h-auto min-w-[360px] flex-1 flex-row items-center justify-start gap-3 rounded-2xl border ${cardBorder(
        item(),
      )} bg-card px-3.5 py-3 text-left transition-colors duration-150 hover:border-gold/50 hover:bg-muted/60 active:opacity-90 motion-reduce:transition-none`}
    >
      <If when={entity()} else={<ChangeArt item={item()} size={48} />}>
        {(ref) => (
          <EntityHover season={props.season} entity={ref()} hint="点击查看变动详情">
            <ChangeArt item={item()} size={48} />
          </EntityHover>
        )}
      </If>
      <View class="min-w-0 flex-1 gap-1">
        <View class="flex-row flex-wrap items-center gap-1.5">
          <Text class="truncate text-sm font-semibold text-foreground">{item().name}</Text>
          <ChangePill item={item()} />
          <If when={item().confidence === "pending"}>
            <PendingPill />
          </If>
        </View>
        <Text class="truncate text-xs text-muted-foreground">{summaryText(item())}</Text>
      </View>
      <Icon name="chevron-right" size="sm" class="text-muted-foreground" />
    </Button>
  );
}

function groupItems(group: ChangeGroup): VersionChangeItem[] {
  return [...group.added, ...group.removed, ...group.adjusted];
}

function GroupsView(props: {
  groups: ChangeGroup[];
  season: OfficialSeason | null;
  onSelect: (item: VersionChangeItem) => void;
}) {
  return (
    <Each of={props.groups} key={(group) => group.category}>
      {(group) => (
        <View class="gap-2">
          <SectionHeader title={group().label} hint={`${group().total} 项`} />
          <View class="flex-row flex-wrap gap-3">
            <Each of={groupItems(group())} key={(item) => item.id}>
              {(item) => (
                <ChangeCard item={item()} season={props.season} onOpen={() => props.onSelect(item())} />
              )}
            </Each>
          </View>
        </View>
      )}
    </Each>
  );
}

function ChangeDetailDialog(props: {
  item: VersionChangeItem | null;
  versions: string;
  onClose: () => void;
}) {
  return (
    <Dialog
      open={props.item !== null}
      onOpenChange={({ open }) => {
        if (!open) props.onClose();
      }}
    >
      <DialogContent class="max-w-lg">
        <If when={props.item}>
          {(current) => (
            <View class="gap-4">
              <View class="flex-row items-center gap-4">
                <ChangeArt item={current()} size={64} />
                <View class="min-w-0 flex-1 gap-1.5">
                  <DialogTitle>{current().name}</DialogTitle>
                  <View class="flex-row flex-wrap items-center gap-1.5">
                    <ChangePill item={current()} />
                    <If when={current().confidence === "pending"}>
                      <PendingPill />
                    </If>
                  </View>
                  <Text class="text-xs text-muted-foreground">
                    {CATEGORY_LABELS[current().category]} · {props.versions}
                  </Text>
                </View>
              </View>

              <If
                when={current().changes.length > 0}
                else={
                  <Text class="text-sm leading-relaxed text-muted-foreground">{detailText(current())}</Text>
                }
              >
                <View class="gap-2">
                  <Each of={current().changes} key={(change, index) => `${index}-${change.text}`}>
                    {(change) => (
                      <View class="rounded-xl border border-border bg-background px-3 py-2">
                        <Text class="text-sm leading-relaxed text-foreground">{change().text}</Text>
                      </View>
                    )}
                  </Each>
                </View>
              </If>

              <DialogFooter>
                <DialogClose>关闭</DialogClose>
              </DialogFooter>
            </View>
          )}
        </If>
      </DialogContent>
    </Dialog>
  );
}

export function ChangesPage() {
  const updatedAt = signal<string | null>(null);
  const category = signal<ChangeCategory | "all">("all");
  const only = signal<"all" | "buff" | "nerf">("all");
  const keyword = signal("");
  const selected = signal<VersionChangeItem | null>(null);

  const data = resource(async ({ signal }) => {
    const result = await loadVersionChanges(signal);
    updatedAt.set(clockShort());
    return result;
  });
  const seasonRes = resource(async ({ signal }) => loadOfficialSeason(signal));
  const season = (): OfficialSeason | null => seasonRes() ?? null;

  const items = computed(() =>
    filterChangeItems(data()?.items ?? [], {
      category: category(),
      keyword: keyword(),
      only: only(),
    }),
  );
  const groups = computed(() => groupChangeItems(items()));
  const summary = computed(() => {
    const list = items();
    return [
      { label: "全部", value: String(list.length) },
      { label: "新增", value: String(list.filter((item) => item.change === "added").length) },
      { label: "移除", value: String(list.filter((item) => item.change === "removed").length) },
      {
        label: "增强",
        value: String(list.filter((item) => item.change === "adjusted" && item.direction === "buff").length),
        tone: "up" as const,
      },
      {
        label: "削弱",
        value: String(list.filter((item) => item.change === "adjusted" && item.direction === "nerf").length),
        tone: "down" as const,
      },
    ];
  });
  const versions = computed(() => {
    const result = data();
    return result ? `${result.from.version} → ${result.to.version}` : "";
  });
  const loading = () => {
    const state = data.state();
    return state === "unresolved" || state === "pending";
  };
  const subtitle = () => {
    const result = data();
    if (!result) return "正在读取两个版本的官方数据…";
    return `${result.from.version} → ${result.to.version} · ${items().length} 条`;
  };
  const clearFilters = () => {
    category.set("all");
    only.set("all");
    keyword.set("");
  };

  return (
    <PageEnter>
      <PageHeader
        title="版本变动"
        eyebrow="两个版本的差异"
        subtitle={subtitle()}
        meta={updatedAt() ? `更新于 ${updatedAt()}` : undefined}
        actions={
          <Button
            variant="ghost"
            size="sm"
            loading={data.state() === "refreshing"}
            onPress={() => data.refetch()}
          >
            刷新
          </Button>
        }
      />

      <View class="flex-row flex-wrap items-center gap-2 px-6 pb-4">
        <View class="min-w-56 flex-1">
          <Input
            size="sm"
            placeholder="搜索名称或调整内容…"
            accessibilityLabel="搜索版本变动"
            value={keyword()}
            onChange={({ value }) => keyword.set(value)}
          />
        </View>
        <View class="w-36">
          <Select
            size="sm"
            items={CATEGORY_ITEMS}
            value={category()}
            onChange={({ value }) => value && category.set(value as ChangeCategory | "all")}
            accessibilityLabel="筛选类别"
          />
        </View>
        <View class="w-32">
          <Select
            size="sm"
            items={ONLY_ITEMS}
            value={only()}
            onChange={({ value }) => value && only.set(value as "all" | "buff" | "nerf")}
            accessibilityLabel="筛选增强或削弱"
          />
        </View>
      </View>

      <If when={data.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4">
            <AlertTitle>版本变动加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => data.refetch()}>
                重试
              </Button>
            </AlertAction>
          </Alert>
        )}
      </If>

      <If when={loading()}>
        <LoadingRows />
      </If>

      <If when={!loading() && !data.error() && !!data()}>
        <Scroll class="flex-1" contentClass="gap-5 px-6 pb-6" fadingEdgeLength={12}>
          <If when={(data()?.warnings.length ?? 0) > 0}>
            <View class="gap-1 rounded-2xl border border-gold/40 bg-gold/5 p-4">
              <Text class="text-sm font-medium text-gold">解析提示</Text>
              <Each of={data()?.warnings ?? []} key={(warning, index) => `${index}-${warning}`}>
                {(warning) => (
                  <Text class="text-xs leading-relaxed text-muted-foreground">{warning()}</Text>
                )}
              </Each>
            </View>
          </If>

          <StatStrip items={summary()} />

          <If
            when={groups().length === 0}
            else={
              <View class="gap-6">
                <GroupsView groups={groups()} season={season()} onSelect={(item) => selected.set(item)} />
              </View>
            }
          >
            <Empty class="border border-dashed border-border">
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <Icon name="search" />
                </EmptyMedia>
                <EmptyTitle>没有匹配的变更</EmptyTitle>
                <EmptyDescription>换一个关键词，或清空筛选条件。</EmptyDescription>
              </EmptyHeader>
              <EmptyContent>
                <Button variant="outline" size="sm" onPress={clearFilters}>
                  清除筛选
                </Button>
              </EmptyContent>
            </Empty>
          </If>
        </Scroll>
      </If>

      <ChangeDetailDialog
        item={selected()}
        versions={versions()}
        onClose={() => selected.set(null)}
      />
    </PageEnter>
  );
}
