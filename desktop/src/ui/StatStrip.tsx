/** 指标条：一组同名指标放在同一张表面里，用细分隔线代替嵌套小卡片。 */
import { Text, View } from "nsh";

export interface StatStripItem {
  label: string;
  value: string;
  hint?: string;
  tone?: "default" | "up" | "down";
}

export function StatStrip(props: { items: StatStripItem[]; class?: string; plain?: boolean }) {
  return (
    <View
      class={`flex-row overflow-hidden ${
        props.plain ? "" : "rounded-2xl border border-border bg-card"
      } ${props.class ?? ""}`}
    >
      <Each of={props.items} key={(item, index) => `${item.label}-${index}`}>
        {(item, index) => {
          const valueClass = () =>
            item().tone === "up"
              ? "text-up"
              : item().tone === "down"
                ? "text-down"
                : "text-card-foreground";
          return (
            <View
              class={`min-w-0 flex-1 gap-0.5 px-4 py-3 ${index() > 0 ? "border-l border-border" : ""}`}
            >
              <Text class="text-xs text-muted-foreground">{item().label}</Text>
              <Text class={`truncate text-xl font-semibold tracking-tight tabular-nums ${valueClass()}`}>
                {item().value}
              </Text>
              <If when={item().hint}>
                <Text class="truncate text-xs text-muted-foreground">{item().hint}</Text>
              </If>
            </View>
          );
        }}
      </Each>
    </View>
  );
}
