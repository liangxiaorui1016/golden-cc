/** 资料库指标条形图：前四率 / 登顶率 / 出场率按 0–100% 显示，文字与数字同时表意。 */
import { Text, View } from "nsh";
import { formatPercent } from "../format";

function clampPercent(value: number | null | undefined): number {
  if (value === null || value === undefined || Number.isNaN(value)) return 0;
  return Math.max(0, Math.min(100, value));
}

export function RateBars(props: {
  top4Rate?: number | null;
  topRate?: number | null;
  playRate?: number | null;
  /** 在等高并排面板中撑满剩余高度，让三行指标均匀分布。 */
  fill?: boolean;
}) {
  const rows = () => [
    { key: "top4", label: "前四率", value: props.top4Rate, tone: "bg-chart-1" },
    { key: "top", label: "登顶率", value: props.topRate, tone: "bg-chart-2" },
    { key: "play", label: "出场率", value: props.playRate, tone: "bg-chart-3" },
  ];
  return (
    <View class={`gap-2 ${props.fill ? "flex-1 justify-around" : ""}`}>
      <Each of={rows()} key={(row) => row.key}>
        {(row) => (
          <View class="flex-row items-center gap-2">
            <Text class="w-14 flex-none text-xs text-muted-foreground">{row().label}</Text>
            <View class="h-2.5 min-w-0 flex-1 overflow-hidden rounded-full bg-muted">
              <View
                class={`h-full rounded-full ${row().tone}`}
                style={{ width: `${clampPercent(row().value).toFixed(1)}%` as `${number}%` }}
              />
            </View>
            <Text class="w-14 flex-none text-right text-xs tabular-nums text-foreground">
              {formatPercent(row().value)}
            </Text>
          </View>
        )}
      </Each>
    </View>
  );
}
