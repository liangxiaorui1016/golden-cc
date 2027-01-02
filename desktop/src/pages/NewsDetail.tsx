/** 官方公告正文：纯文本段落阅读，带返回、重试与空态。 */
import { computed, resource, Scroll, Text, View } from "nsh";
import { Alert, AlertAction, AlertDescription, AlertTitle, Button, Spinner } from "nsh-ui";
import { activePlatform, platformNewsDetailData } from "../data/platform";
import { timeShort } from "../format";
import { goNews } from "../store";
import { errorText } from "../ui/errorText";
import { PageEnter } from "../ui/PageEnter";

export function NewsDetail(props: { docId: string; title: string }) {
  const data = resource(
    () => `${activePlatform()}:${props.docId}`,
    async (_key, { signal }) => platformNewsDetailData(props.docId, signal),
  );

  const paragraphs = computed(() => {
    const text = data()?.text ?? "";
    return text
      .split(/\n+/)
      .map((line) => line.trim())
      .filter((line) => line.length > 0)
      .map((line, index) => ({ key: String(index), text: line }));
  });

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
          accessibilityLabel="返回公告"
          onPress={goNews}
        />
        <View class="min-w-0 flex-1 gap-0.5">
          <Text role="header" class="truncate text-xl font-semibold text-foreground">
            {data()?.title || props.title}
          </Text>
          <Text class="text-sm text-muted-foreground">
            {data()
              ? timeShort(data()?.publishTime || data()?.created)
              : "读取公告正文…"}
          </Text>
        </View>
      </View>

      <If when={data.error()}>
        {(error) => (
          <Alert variant="destructive" icon="octagon-x" class="mx-6 mt-4 w-auto">
            <AlertTitle>公告正文加载失败</AlertTitle>
            <AlertDescription>{errorText(error())}</AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onPress={() => data.refetch()}>重试</Button>
            </AlertAction>
          </Alert>
        )}
      </If>

      <If when={loading()}>
        <View class="flex-1 items-center justify-center gap-3" accessibilityLabel="公告正文加载中" accessibilityState={{ busy: true }}>
          <Spinner size="lg" />
          <Text class="text-sm text-muted-foreground">正在读取公告正文…</Text>
        </View>
      </If>

      <If when={!loading() && !data.error() && !!data()}>
        <Scroll class="flex-1" contentClass="p-6 pt-4" fadingEdgeLength={12}>
          <View class="max-w-2xl gap-3 rounded-2xl border border-border bg-card p-6">
            <If
              when={paragraphs().length > 0}
              else={<Text class="text-sm text-muted-foreground">这份公告没有可读取的文本内容。</Text>}
            >
              <Each of={paragraphs()} key={(line) => line.key}>
                {(line) => (
                  <Text class="text-[15px] leading-6 text-foreground">{line().text}</Text>
                )}
              </Each>
            </If>
          </View>
        </Scroll>
      </If>
    </PageEnter>
  );
}
