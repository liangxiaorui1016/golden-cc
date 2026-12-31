/** 名次分布卡：2 列 × 4 行名次格，色块徽章 + 百分比 + 场次，不用条形图。 */
import { Text, View } from "nsh";
import type { PlaceDistEntry } from "../data/types";
import { formatInt, formatPercent } from "../format";

function rankBg(rank: number): string {
  switch (rank) {
    case 1: return "bg-rank-1/15 border-rank-1/30";
    case 2: return "bg-rank-2/15 border-rank-2/30";
    case 3: return "bg-rank-3/15 border-rank-3/30";
    case 4: return "bg-rank-4/15 border-rank-4/30";
    case 5: return "bg-rank-5/15 border-rank-5/30";
    case 6: return "bg-rank-6/15 border-rank-6/30";
    case 7: return "bg-rank-7/15 border-rank-7/30";
    default: return "bg-rank-8/15 border-rank-8/30";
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
  const row = (list: ReturnType<typeof rows>, offset: number) => list.slice(offset, offset + 2);
  return (
    <If when={(props.entries ?? []).length > 0} else={<Text class="text-sm text-muted-foreground">暂无名次分布数据</Text>}>
      <View class="gap-2">
        <Each of={[0, 2, 4, 6]} key={(offset) => offset}>
          {(offset) => (
            <View class="flex-row gap-2">
              <Each of={row(rows(), offset())} key={(item) => item.ranking}>
                {(item) => (
                  <View
                    class={`min-w-0 flex-1 flex-row items-center gap-2 rounded-xl border p-2 ${
                      item().count > 0 ? rankBg(item().ranking) : "border-border bg-background opacity-55"
                    }`}
                    accessibilityLabel={`第 ${item().ranking} 名 ${formatPercent(item().percent)} ${formatInt(item().count)} 场`}
                  >
                    <View
                      class={`size-7 flex-none items-center justify-center rounded-lg ${
                        item().count > 0 ? `bg-background/70 ${rankInk(item().ranking)}` : "bg-muted text-muted-foreground"
                      }`}
                    >
                      <Text class="text-sm font-bold tabular-nums">{item().ranking}</Text>
                    </View>
                    <View class="min-w-0 flex-1 gap-0.5">
                      <Text class="truncate text-xs text-muted-foreground">第 {item().ranking} 名</Text>
                      <View class="flex-row items-baseline gap-1">
                        <Text class="text-sm font-semibold tabular-nums text-foreground">
                          {formatPercent(item().percent)}
                        </Text>
                        <Text class="text-[11px] tabular-nums text-muted-foreground">{formatInt(item().count)}</Text>
                      </View>
                    </View>
                  </View>
                )}
              </Each>
            </View>
          )}
        </Each>
      </View>
    </If>
  );
}
