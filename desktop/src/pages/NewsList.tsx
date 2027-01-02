/** 官方公告列表：搜索、发布时间的列表、加载/错误/空态。 */
import { computed, resource, Scroll, signal, Text, View } from "nsh";
import {
  Alert,
  AlertAction,
  AlertDescription,
  AlertTitle,
  Badge,
  Button,
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
  Icon,
  Input,
} from "nsh-ui";
import { activePlatform, platformNewsData } from "../data/platform";
import { clockShort, timeShort } from "../format";
import { PageHeader } from "../ui/PageHeader";
import { LoadingRows } from "../ui/LoadingCards";
import { Panel } from "../ui/Panel";
import { errorText } from "../ui/errorText";
import { newsBadge } from "../newsMeta";
import { newsQuery, openNews } from "../store";
import { PageEnter } from "../ui/PageEnter";

export function NewsList() {
  const updatedAt = signal<string | null>(null);
  const data = resource(() => activePlatform(), async (_platform, { signal }) => {
    const result = await platformNewsData(0, 30, signal);
    updatedAt.set(clockShort());
    return result;
  });

  const items = computed(() => {
    const q = newsQuery().trim().toLowerCase();
    const all = data()?.items ?? [];
    if (!q) return all;
    return all.filter((item) => item.title.toLowerCase().includes(q));
  });

  const rows = computed(() => items().map((item) => ({ id: item.id, item, badge: newsBadge(item.title) })));

  const loading = () => {
    const state = data.state();
    return state === "unresolved" || state === "pending";
  };

  const subtitle = () => {
    const result = data();
    if (!result) return "正在读取公告…";
    return `${result.total ?? result.items.length} 条`;
  };

  return (
    <PageEnter>
      <PageHeader
        title="公告"
        eyebrow="版本与活动"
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
        <View class="min-w-48 flex-1">
          <Input
            size="sm"
            placeholder="搜索公告标题…"
            accessibilityLabel="搜索公告"
            value={newsQuery()}
            onChange={({ value }) => newsQuery.set(value)}
          />
        </View>
      </View>

      <If when={data.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mb-4 w-auto">
            <AlertTitle>公告加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => data.refetch()}>重试</Button>
            </AlertAction>
          </Alert>
        )}
      </If>

      <If when={loading()}>
        <LoadingRows />
      </If>

      <If when={!loading() && !data.error() && !!data()}>
        <Scroll class="flex-1" contentClass="px-6 pb-6" fadingEdgeLength={12}>
          <If
            when={rows().length > 0}
            else={
              <Empty class="border border-dashed border-border">
                <EmptyHeader>
                  <EmptyMedia variant="icon">
                    <Icon name="search" />
                  </EmptyMedia>
                  <EmptyTitle>没有匹配的公告</EmptyTitle>
                  <EmptyDescription>换一个关键词，或清空搜索框。</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                  <Button variant="outline" size="sm" onPress={() => newsQuery.set("")}>清空搜索</Button>
                </EmptyContent>
              </Empty>
            }
          >
            <Panel class="overflow-hidden">
              <Each of={rows()} key={(row) => row.id}>
                {(row, index) => (
                  <Button
                    variant="ghost"
                    size="sm"
                    accessibilityLabel={`查看公告${row().item.title}`}
                    onPress={() => openNews(row().item.id, row().item.title)}
                    class={
                      index() < rows().length - 1
                        ? "h-auto w-full flex-row items-center justify-start gap-3 rounded-none border-b border-border px-4 py-3 text-left transition-colors duration-150 hover:bg-muted/50 active:opacity-90 motion-reduce:transition-none"
                        : "h-auto w-full flex-row items-center justify-start gap-3 rounded-none px-4 py-3 text-left transition-colors duration-150 hover:bg-muted/50 active:opacity-90 motion-reduce:transition-none"
                    }
                  >
                    <View class="w-20 flex-none gap-0.5">
                      <Text class="text-xs tabular-nums text-muted-foreground">
                        {timeShort(row().item.publishTime || row().item.created).slice(0, 10)}
                      </Text>
                      <Text class="text-xs tabular-nums text-muted-foreground">
                        {timeShort(row().item.publishTime || row().item.created).slice(11, 16)}
                      </Text>
                    </View>
                    <Badge
                      variant="outline"
                      class={`flex-none ${row().badge.rootClass}`}
                      labelClass={row().badge.labelClass}
                    >
                      {row().badge.label}
                    </Badge>
                    <Text class="min-w-0 flex-1 truncate text-sm font-medium text-foreground">
                      {row().item.title}
                    </Text>
                    <Icon name="chevron-right" size="xs" class="text-muted-foreground/70" />
                  </Button>
                )}
              </Each>
            </Panel>
          </If>
        </Scroll>
      </If>
    </PageEnter>
  );
}
