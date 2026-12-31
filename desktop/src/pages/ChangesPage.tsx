/** 版本变动：当前官方版本 vs 上一版本的结构化差异（新增/移除/调整，不做解读）。 */
import { computed, resource, Scroll, signal, Text, View } from "nsh";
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
  Icon,
  Input,
  Select,
  type SelectItem,
} from "nsh-ui";
import {
  CHANGE_CATEGORIES,
  CHANGE_LABELS,
  DIRECTION_LABELS,
  filterChangeItems,
  groupChangeItems,
  loadVersionChanges,
  type ChangeGroup,
} from "../data/changes";
import type { ChangeCategory, ChangeDirection, VersionChangeItem } from "../data/types";
import { clockShort } from "../format";
import { LoadingRows } from "../ui/LoadingCards";
import { PageEnter } from "../ui/PageEnter";
import { PageHeader } from "../ui/PageHeader";
import { Panel, SectionHeader } from "../ui/Panel";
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

function DirectionTone(direction: ChangeDirection): string {
  if (direction === "buff") return "text-up";
  if (direction === "nerf") return "text-down";
  if (direction === "mixed") return "text-gold";
  return "text-muted-foreground";
}

function sourceText(item: VersionChangeItem): string {
  const parts = item.sources.map((source) => {
    if (source.kind === "announcement") {
      const label = source.versionLabel ? ` ${source.versionLabel}` : "";
      const id = source.announcementId ? ` #${source.announcementId}` : "";
      const date = source.date ? ` · ${source.date}` : "";
      return `公告${label}${id}${date}`;
    }
    const file = source.file ? ` ${source.file}` : "";
    const version = source.version ? ` · ${source.version}` : "";
    const date = source.date ? ` · ${source.date}` : "";
    return `版本数据${file}${version}${date}`;
  });
  return parts.length > 0 ? parts.join("；") : "—";
}

function ChangeRow(props: { item: VersionChangeItem }) {
  return (
    <View class="gap-1.5 border-t border-border px-4 py-3">
      <View class="flex-row flex-wrap items-center gap-2">
        <Text class="text-sm font-medium text-foreground">{props.item.name}</Text>
        <If when={props.item.change === "adjusted"}>
          <Text
            class={`rounded-full border border-border px-2 py-0.5 text-[11px] leading-none ${DirectionTone(
              props.item.direction,
            )}`}
          >
            {DIRECTION_LABELS[props.item.direction]}
          </Text>
        </If>
        <If when={props.item.confidence === "pending"}>
          <Text class="rounded-full border border-gold/50 px-2 py-0.5 text-[11px] leading-none text-gold">
            待确认
          </Text>
        </If>
      </View>
      <If when={props.item.changes.length > 0}>
        <View class="gap-1">
          <Each of={props.item.changes} key={(change, index) => `${change.text}-${index}`}>
            {(change) => (
              <Text class="text-sm leading-relaxed text-muted-foreground">{change().text}</Text>
            )}
          </Each>
        </View>
      </If>
      <Text class="text-xs text-muted-foreground">来源：{sourceText(props.item)}</Text>
    </View>
  );
}

function groupSections(group: ChangeGroup): { key: string; label: string; items: VersionChangeItem[] }[] {
  const sections: { key: string; label: string; items: VersionChangeItem[] }[] = [];
  for (const key of ["added", "removed", "adjusted"] as const) {
    if (group[key].length > 0) {
      sections.push({ key, label: CHANGE_LABELS[key], items: group[key] });
    }
  }
  return sections;
}

export function ChangesPage() {
  const updatedAt = signal<string | null>(null);
  const category = signal<ChangeCategory | "all">("all");
  const only = signal<"all" | "buff" | "nerf">("all");
  const keyword = signal("");

  const data = resource(async ({ signal }) => {
    const result = await loadVersionChanges(signal);
    updatedAt.set(clockShort());
    return result;
  });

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
      { label: "数值调整", value: String(list.filter((item) => item.change === "adjusted").length) },
      {
        label: "待确认",
        value: String(
          list.filter(
            (item) =>
              item.confidence === "pending" ||
              (item.change === "adjusted" && item.direction === "unknown"),
          ).length,
        ),
      },
    ];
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
        <Scroll class="flex-1" contentClass="gap-4 px-6 pb-6" fadingEdgeLength={12}>
          <If when={(data()?.warnings.length ?? 0) > 0}>
            <Panel class="gap-1 border-gold/40 bg-gold/5 p-4">
              <Text class="text-sm font-medium text-gold">解析提示</Text>
              <Each of={data()?.warnings ?? []} key={(warning, index) => `${index}-${warning}`}>
                {(warning) => (
                  <Text class="text-xs leading-relaxed text-muted-foreground">{warning()}</Text>
                )}
              </Each>
            </Panel>
          </If>

          <StatStrip items={summary()} />

          <If when={groups().length === 0} else={<View class="gap-4"><GroupsView groups={groups()} /></View>}>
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

          <View class="gap-1.5">
            <Each of={data()?.notes ?? []} key={(note, index) => `${index}-${note}`}>
              {(note) => (
                <Text class="text-xs leading-relaxed text-muted-foreground">* {note()}</Text>
              )}
            </Each>
          </View>
        </Scroll>
      </If>
    </PageEnter>
  );
}

function GroupsView(props: { groups: ChangeGroup[] }) {
  return (
    <Each of={props.groups} key={(group) => group.category}>
      {(group) => (
        <Panel class="overflow-hidden">
          <View class="border-b border-border px-4 py-3">
            <SectionHeader title={group().label} hint={`${group().total} 条`} />
          </View>
          <Each of={groupSections(group())} key={(section) => section.key}>
            {(section) => (
              <View>
                <Text class="px-4 pt-3 text-xs font-semibold tracking-wide text-muted-foreground">
                  {section().label}（{section().items.length}）
                </Text>
                <Each of={section().items} key={(item) => item.id}>
                  {(item) => <ChangeRow item={item()} />}
                </Each>
              </View>
            )}
          </Each>
        </Panel>
      )}
    </Each>
  );
}
