import { Text, View } from "nsh";

export interface StatStripMeter {
  value?: number | null;
  tone: string;
}

export interface StatStripItem {
  label: string;
  value: string;
  hint?: string;
  tone?: "default" | "up" | "down";
  meter?: StatStripMeter;
}

function clamp(value: number | null | undefined): number {
  if (value === null || value === undefined || Number.isNaN(value)) return 0;
  return Math.max(0, Math.min(100, value));
}

export function MeterBar(props: { value?: number | null; tone?: string; class?: string }) {
  const percent = () => Math.round(clamp(props.value));
  return (
    <View class={`h-1 w-full overflow-hidden rounded-full bg-muted ${props.class ?? ""}`}>
      <View class={`h-full rounded-full ${props.tone ?? "bg-primary"}`} style={{ width: `${percent()}%` }} />
    </View>
  );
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
              <If when={item().meter}>
                {(meter) => <MeterBar value={meter().value} tone={meter().tone} class="mt-1" />}
              </If>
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
