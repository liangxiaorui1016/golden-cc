/** 占比刻度：大数字 + 20 格分段刻度，替代横向进度条。 */
import { Text, View } from "nsh";
import { formatPercent, formatPlayRate, pickRateMeter } from "../format";

const SEGMENTS = 20;

function clampPercent(value: number | null | undefined): number {
  if (value === null || value === undefined || Number.isNaN(value)) return 0;
  return Math.max(0, Math.min(100, value));
}

export function SegmentMeter(props: {
  label: string;
  value?: number | null;
  text?: string;
  /** 填充格的颜色 token，如 bg-chart-1。 */
  tone: string;
}) {
  const filled = () => Math.round(clampPercent(props.value) / 100 * SEGMENTS);
  const pctText = () => props.text ?? formatPercent(props.value);
  return (
    <View class="gap-1.5" accessibilityLabel={`${props.label} ${pctText()}`}>
      <View class="flex-row items-baseline justify-between gap-2">
        <Text class="text-xs text-muted-foreground">{props.label}</Text>
        <Text class="text-sm font-semibold tabular-nums text-foreground">{pctText()}</Text>
      </View>
      <View class="flex-row gap-0.5">
        <Each of={Array.from({ length: SEGMENTS }, (_, i) => i)} key={(i) => i}>
          {(i) => (
            <View
              class={`h-1.5 min-w-0 flex-1 rounded-full ${i() < filled() ? props.tone : "bg-muted"}`}
            />
          )}
        </Each>
      </View>
    </View>
  );
}

export function RateBars(props: {
  top4Rate?: number | null;
  topRate?: number | null;
  playRate?: number | null;
  /** 在等高并排面板中撑满剩余高度，让三行指标均匀分布。 */
  fill?: boolean;
}) {
  const rows = () => [
    { key: "top4", label: "前四率", value: props.top4Rate, text: undefined, tone: "bg-chart-1" },
    { key: "top", label: "登顶率", value: props.topRate, text: undefined, tone: "bg-chart-2" },
    {
      key: "play",
      label: "出场率",
      value: pickRateMeter(props.playRate),
      text: formatPlayRate(props.playRate),
      tone: "bg-chart-3",
    },
  ];
  return (
    <View class={`gap-3 ${props.fill ? "flex-1 justify-around" : ""}`}>
      <Each of={rows()} key={(row) => row.key}>
        {(row) => <SegmentMeter label={row().label} value={row().value} text={row().text} tone={row().tone} />}
      </Each>
    </View>
  );
}
