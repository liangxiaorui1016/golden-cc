/** 卡片内的紧凑指标：标签在上，数值在下，数字等宽。 */
import { Text, View } from "nsh";

export function MiniStat(props: { label: string; value: string; tone?: "default" | "up" | "down" }) {
  const toneClass = () =>
    props.tone === "up" ? "text-up" : props.tone === "down" ? "text-down" : "text-foreground";
  return (
    <View class="min-w-16 gap-0.5">
      <Text class="text-xs text-muted-foreground">{props.label}</Text>
      <Text class={`text-sm font-semibold tabular-nums ${toneClass()}`}>{props.value}</Text>
    </View>
  );
}
