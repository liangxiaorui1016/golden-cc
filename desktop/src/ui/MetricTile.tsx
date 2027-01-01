/** 小指标卡：标签 + 数值 + 可选说明，数字用 tabular。 */
import { Text, View } from "nsh";

export function MetricTile(props: {
  label: string;
  value: string;
  hint?: string;
  tone?: "default" | "up" | "down";
  class?: string;
  /** 放在已经带边框的面板里时去掉自身的边框与底色，避免卡片套卡片。 */
  plain?: boolean;
}) {
  const valueClass = () =>
    props.tone === "up"
      ? "text-up"
      : props.tone === "down"
        ? "text-down"
        : "text-card-foreground";
  return (
    <View
      class={`min-w-28 flex-1 gap-0.5 px-3 py-2.5 ${
        props.plain ? "" : "rounded-2xl border border-border bg-card"
      } ${props.class ?? ""}`}
    >
      <Text class="text-xs text-muted-foreground">{props.label}</Text>
      <Text class={`text-xl font-semibold tabular-nums ${valueClass()}`}>{props.value}</Text>
      <If when={props.hint}>
        <Text class="truncate text-xs text-muted-foreground">{props.hint}</Text>
      </If>
    </View>
  );
}
