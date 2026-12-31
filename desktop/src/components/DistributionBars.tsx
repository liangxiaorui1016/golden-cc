/** 名次分布条形图：宽度按各名次样本数相对最大值，颜色用 8 个 rank token，不靠颜色单独表意。 */
import { Text, View } from "nsh";
import type { PlaceDistEntry } from "../data/types";
import { formatInt, formatPercent } from "../format";

function rankBg(rank: number): string {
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

export function DistributionBars(props: { entries?: PlaceDistEntry[] | null; sampleCount?: number | null }) {
  const rows = () => {
    const list = [...(props.entries ?? [])].sort((a, b) => a.ranking - b.ranking);
    const total = list.reduce((sum, item) => sum + (item.count ?? 0), 0) || (props.sampleCount ?? 0);
    const max = Math.max(1, ...list.map((item) => item.count ?? 0));
    return list.map((item) => ({
      ...item,
      percent: total > 0 ? ((item.count ?? 0) / total) * 100 : 0,
      width: item.count ? Math.max(3, ((item.count ?? 0) / max) * 100) : 0,
    }));
  };
  return (
    <If when={rows().length > 0} else={<Text class="text-sm text-muted-foreground">暂无名次分布数据</Text>}>
      <View class="gap-1.5">
        <Each of={rows()} key={(item) => item.ranking}>
          {(item) => (
            <View class="flex-row items-center gap-2">
              <Text class="w-12 flex-none text-xs text-muted-foreground">第 {item().ranking} 名</Text>
              <View class="h-3 min-w-0 flex-1 overflow-hidden rounded-full bg-muted">
                <View
                  class={`h-full rounded-full ${rankBg(item().ranking)}`}
                  style={{ width: `${item().width.toFixed(1)}%` as `${number}%` }}
                />
              </View>
              <Text class="w-12 flex-none text-right text-xs font-medium tabular-nums text-foreground">
                {formatPercent(item().percent)}
              </Text>
              <Text class="w-14 flex-none text-right text-xs tabular-nums text-muted-foreground">
                {formatInt(item().count)}
              </Text>
            </View>
          )}
        </Each>
      </View>
    </If>
  );
}
