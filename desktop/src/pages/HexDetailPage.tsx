/** 海克斯详情：从推荐阵容的海克斯推荐进入，复用资料库详情；没有统计数据时回退到说明。 */
import { computed, resource, Text, View } from "nsh";
import { Alert, AlertAction, AlertDescription, AlertTitle, Button, Spinner } from "nsh-ui";
import { activePlatform, platformSeasonData, platformStatsData, platformSupports } from "../data/platform";
import { hexEntry } from "../data/statInfo";
import type { HexStatsRow } from "../data/types";
import { StatsDetail } from "../components/StatsDetail";
import { backFromHexDetail, goComps } from "../store";
import { errorText } from "../ui/errorText";
import { PageEnter } from "../ui/PageEnter";

export function HexDetailPage(props: { hexId: string; name: string }) {
  const hexId = () => props.hexId;
  const supported = () => platformSupports("statsHex");
  const seasonRes = resource(
    () => (supported() ? activePlatform() : null),
    async (_platform, { signal }) => platformSeasonData(signal),
  );
  const statsRes = resource(
    () => (supported() ? activePlatform() : null),
    async (_platform, { signal }) => platformStatsData("hex", signal),
  );
  const season = () => seasonRes() ?? null;
  const statsRow = computed(() => {
    const rows = statsRes() ?? [];
    const byId = rows.find((row) => String(row.hexId) === hexId());
    if (byId) return byId;
    // 同一海克斯的不同强化等级在统计里可能只保留一个 id，按名称兜底匹配。
    const name = hexEntry(season(), hexId(), props.name)?.name || props.name;
    return name ? rows.find((row) => row.name === name) ?? null : null;
  });
  const row = (): HexStatsRow => {
    const found = statsRow();
    if (found) return found;
    const entry = hexEntry(season(), hexId(), props.name);
    return {
      hexId: hexId(),
      name: entry?.name || props.name || `海克斯 ${hexId()}`,
      icon: entry?.icon || entry?.picture,
      sampleCount: null,
      playRate: null,
      avgPlacement: null,
      top4Rate: null,
      topRate: null,
    };
  };
  const loading = () => {
    if (!supported()) return false;
    const a = seasonRes.state();
    const b = statsRes.state();
    return a === "unresolved" || a === "pending" || b === "unresolved" || b === "pending";
  };
  const failed = () => supported() && !!seasonRes.error() && !!statsRes.error();

  return (
    <PageEnter>
      <If when={!supported()}>
        <View class="flex-1 items-center justify-center gap-3 p-6">
          <Text class="text-sm text-muted-foreground">海克斯资料在云顶模式不可用。</Text>
          <Button variant="outline" size="sm" onPress={goComps}>
            返回阵容排行
          </Button>
        </View>
      </If>

      <If when={loading()}>
        <View
          class="flex-1 items-center justify-center gap-3"
          accessibilityLabel="海克斯详情加载中"
          accessibilityState={{ busy: true }}
        >
          <Spinner size="lg" />
          <Text class="text-sm text-muted-foreground">正在读取海克斯详情…</Text>
        </View>
      </If>

      <If when={!loading() && failed()}>
        <Alert variant="destructive" icon="octagon-x" class="mx-6 mt-4 w-auto">
          <AlertTitle>海克斯详情加载失败</AlertTitle>
          <AlertDescription>{errorText(seasonRes.error() ?? statsRes.error())}</AlertDescription>
          <AlertAction>
            <Button
              variant="outline"
              size="sm"
              onPress={() => {
                seasonRes.refetch();
                statsRes.refetch();
              }}
            >
              重试
            </Button>
          </AlertAction>
        </Alert>
      </If>

      <If when={supported() && !loading() && !failed()}>
        <StatsDetail
          kind="hex"
          row={row()}
          season={season()}
          onBack={backFromHexDetail}
          backLabel="返回推荐阵容"
          hexInfoId={hexId()}
        />
      </If>
    </PageEnter>
  );
}
