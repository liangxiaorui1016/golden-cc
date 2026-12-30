/** 小指标卡：标签 + 数值 + 可选说明，数字用 tabular。 */
import { Text, View } from "nsh";

export function MetricTile(props: { label: string; value: string; hint?: string; tone?: "default" | "up" | "down"; class?: string }) {
  const valueClass = () =>
    props.tone === "up"
      ? "text-up"
      : props.tone === "down"
        ? "text-down"
        : "text-card-foreground";
  return (
    <View class={`min-w-28 flex-1 gap-0.5 rounded-xl border border-border bg-card px-3 py-2.5 ${props.class ?? ""}`}>
      <Text class="text-xs text-muted-foreground">{props.label}</Text>
      <Text class={`text-xl font-semibold tabular-nums ${valueClass()}`}>{props.value}</Text>
      <If when={props.hint}>
        <Text class="truncate text-xs text-muted-foreground">{props.hint}</Text>
      </If>
    </View>
  );
}
