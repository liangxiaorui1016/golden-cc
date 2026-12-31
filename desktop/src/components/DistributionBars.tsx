/** 名次分布：8 行横条，名次序号 + 占比条 + 右对齐百分比（单行不换行）。 */
import { Text, View } from "nsh";
import type { PlaceDistEntry } from "../data/types";
import { formatPercent } from "../format";

function rankTone(rank: number): string {
  switch (rank) {
    case 1: return "bg-rank-1";
    case 2: return "bg-rank-2";
    case 3: return "bg-rank-3";
    case 4: return "bg-rank-4";
    case 5: return "bg-rank-5";
    case 6: return "bg-rank-6";
    case 7: return "bg-rank-7";
    default: return "bg-rank-8";
  }
}

function rankInk(rank: number): string {
  switch (rank) {
    case 1: return "text-rank-1";
    case 2: return "text-rank-2";
    case 3: return "text-rank-3";
    case 4: return "text-rank-4";
    case 5: return "text-rank-5";
    case 6: return "text-rank-6";
    case 7: return "text-rank-7";
    default: return "text-rank-8";
  }
}

export function DistributionBars(props: { entries?: PlaceDistEntry[] | null; sampleCount?: number | null }) {
  const rows = () => {
    const byRank = new Map<number, number>();
    for (const item of props.entries ?? []) byRank.set(item.ranking, item.count ?? 0);
    const list = Array.from({ length: 8 }, (_, i) => {
      const ranking = i + 1;
      return { ranking, count: byRank.get(ranking) ?? 0 };
    });
    const total = list.reduce((sum, item) => sum + item.count, 0) || (props.sampleCount ?? 0);
    return list.map((item) => ({
      ...item,
      percent: total > 0 ? (item.count / total) * 100 : 0,
    }));
  };
  return (
    <If when={(props.entries ?? []).length > 0} else={<Text class="text-sm text-muted-foreground">暂无名次分布数据</Text>}>
      <View class="gap-2">
        <View class="h-2.5 flex-row overflow-hidden rounded-full bg-muted">
          <Each of={rows().filter((item) => item.count > 0)} key={(item) => item.ranking}>
            {(item) => (
              <View
                class={`h-full flex-none ${rankTone(item().ranking)}`}
                style={{ width: `${item().percent}%` }}
              />
            )}
          </Each>
        </View>
        <View class="grid grid-cols-4 gap-x-1.5 gap-y-1">
          <Each of={rows()} key={(item) => item.ranking}>
            {(item) => (
              <View
                class={`flex-row items-center gap-1 ${item().count > 0 ? "" : "opacity-50"}`}
                accessibilityLabel={`第 ${item().ranking} 名 ${formatPercent(item().percent)}`}
              >
                <View class={`size-1.5 flex-none rounded-full ${rankTone(item().ranking)}`} />
                <Text class={`flex-none text-xs font-semibold tabular-nums ${rankInk(item().ranking)}`}>
                  {item().ranking}
                </Text>
                <Text class="flex-none text-xs tabular-nums text-foreground">
                  {formatPercent(item().percent)}
                </Text>
              </View>
            )}
          </Each>
        </View>
      </View>
    </If>
  );
}
