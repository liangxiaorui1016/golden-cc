/** 趋势柱图：每日前四率（高度按 0–100% 缩放），下方标注日期与平均排名。 */
import { Text, View } from "nsh";
import type { TrendPoint } from "../data/types";
import { dateShort } from "../format";

export function TrendBars(props: { points?: TrendPoint[] | null }) {
  const points = () => (props.points ?? []).slice(-10);
  const max = () => Math.max(1, ...points().map((point) => point.top4Rate ?? 0));
  const barHeight = (value: number | null | undefined) => {
    if (value === null || value === undefined || Number.isNaN(value)) return 4;
    const ratio = Math.max(0, Math.min(1, value / max()));
    return Math.max(6, Math.round(6 + ratio * 82));
  };
  return (
    <If when={points().length > 0} else={<Text class="text-sm text-muted-foreground">暂无趋势数据</Text>}>
      <View class="gap-2">
        <View class="flex-row items-center gap-3">
          <View class="flex-row items-center gap-1">
            <View class="size-2 rounded-full bg-chart-1" />
            <Text class="text-xs text-muted-foreground">前四率</Text>
          </View>
          <Text class="text-xs text-muted-foreground">柱越高越稳</Text>
        </View>
        <View class="h-28 flex-row items-end gap-1.5 border-b border-border pb-1">
          <Each of={points()} key={(point) => point.date}>
            {(point) => (
              <View class="min-w-0 flex-1 items-center justify-end gap-1">
                <Text class="text-xs tabular-nums text-muted-foreground">
                  {point().top4Rate === null || point().top4Rate === undefined ? "—" : `${(point().top4Rate ?? 0).toFixed(0)}%`}
                </Text>
                <View class="w-full items-center justify-end" style={{ height: 86 }}>
                  <View class="w-3/4 rounded-t-md bg-chart-1" style={{ height: barHeight(point().top4Rate) }} />
                </View>
              </View>
            )}
          </Each>
        </View>
        <View class="flex-row gap-1.5">
          <Each of={points()} key={(point) => `label-${point.date}`}>
            {(point) => (
              <View class="min-w-0 flex-1 items-center gap-0.5">
                <Text class="text-xs text-muted-foreground">{dateShort(point().date).slice(5)}</Text>
                <Text class="text-xs tabular-nums text-muted-foreground">
                  {point().avgPlacement === null || point().avgPlacement === undefined ? "—" : `均 ${point().avgPlacement!.toFixed(2)}`}
                </Text>
              </View>
            )}
          </Each>
        </View>
      </View>
    </If>
  );
}
