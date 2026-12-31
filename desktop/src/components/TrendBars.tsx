/** 近况趋势：每日前四率折线小图（NSH Plot），悬停显示日期、前四率与平均排名。 */
import { signal, Text, View } from "nsh";
import { Area, Grid, Line, Plot, PlotAxis } from "nsh/base/plot";
import type { TrendPoint } from "../data/types";
import { dateShort, formatPercent } from "../format";

export function TrendBars(props: { points?: TrendPoint[] | null }) {
  const points = () =>
    (props.points ?? [])
      .slice(-10)
      .filter((point) => point.top4Rate !== null && point.top4Rate !== undefined && Number.isFinite(point.top4Rate));
  const hovered = signal<number | null>(null);
  const hoverText = () => {
    const index = hovered();
    const point = index === null ? null : points()[index];
    if (!point) return "前四率";
    const avg = point.avgPlacement === null || point.avgPlacement === undefined ? "—" : point.avgPlacement.toFixed(2);
    return `${dateShort(point.date).slice(5)} · 前四 ${formatPercent(point.top4Rate)} · 均排 ${avg}`;
  };
  return (
    <If when={points().length > 0} else={<Text class="text-sm text-muted-foreground">暂无趋势数据</Text>}>
      <View class="gap-2">
        <View class="flex-row items-center gap-1">
          <View class="size-2 rounded-full bg-chart-1" />
          <Text class="text-xs text-muted-foreground">前四率（每日）</Text>
        </View>
        <View class="pb-7 pl-10 pr-4">
          <Plot
            data={points()}
            x={(_, index) => index}
            y="top4Rate"
            xScale={{ type: "point" }}
            yScale={{ type: "linear", domain: [0, 100] }}
            class="h-40 w-full"
            accessibilityLabel="近况趋势：每日前四率"
            onHoverChange={({ index }) => hovered.set(index)}
            crossLineClass="w-px bg-border"
            dotClass="size-2.5 rounded-full bg-chart-1 border-2 border-card"
            tooltipPlacement="pointer"
            motion={{ appear: { duration: 420 } }}
            appearGeneration={points().map((point) => point.date).join(",")}
            tooltipContent={
              <View class="rounded-lg border border-border bg-popover px-2.5 py-1.5">
                <Text class="text-xs text-popover-foreground">{hoverText()}</Text>
              </View>
            }
          >
            <Grid y={[0, 50, 100]} class="stroke-border" style={{ strokeWidth: 1 }} />
            <Area
              curve="natural"
              y0={0}
              backgroundClass="bg-linear-to-b from-chart-1/20 to-transparent"
            />
            <Line
              curve="natural"
              dot
              class="stroke-chart-1"
              style={{ strokeWidth: 2 }}
              dotClass="size-2.5 rounded-full bg-chart-1 border-2 border-card"
            />
            <PlotAxis
              placement="left"
              tickValues={[0, 50, 100]}
              format={(value) => `${value}%`}
              labelClass="text-xs tabular-nums text-muted-foreground"
              tickClass="w-1.5 h-px bg-border"
              lineClass="w-px bg-border"
            />
            <PlotAxis
              placement="bottom"
              ticks={5}
              format={(value) => {
                const point = points()[value];
                return point ? dateShort(point.date).slice(5) : "";
              }}
              labelClass="text-xs tabular-nums text-muted-foreground"
              tickClass="h-1.5 w-px bg-border"
              lineClass="h-px bg-border"
            />
          </Plot>
        </View>
      </View>
    </If>
  );
}
