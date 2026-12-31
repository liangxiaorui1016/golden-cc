/** 卡片表面：所有页面共用的圆角/边框/内边距。 */
import { Text, View, type JSX } from "nsh";

export function Panel(props: { children?: JSX.Element; class?: string }) {
  return (
    <View class={`rounded-2xl border border-border bg-card ${props.class ?? ""}`}>
      {props.children}
    </View>
  );
}

export function SectionHeader(props: { title: string; hint?: string; action?: JSX.Element; accent?: string }) {
  return (
    <View class="flex-row items-center justify-between gap-3">
      <View class="min-w-0 flex-1 flex-row items-center gap-2">
        <View class={`h-3.5 w-1 flex-none rounded-full ${props.accent ?? "bg-primary"}`} />
        <View class="min-w-0 flex-1 flex-row items-baseline gap-2">
          <Text role="header" class="flex-none text-sm font-semibold leading-tight tracking-wide text-foreground">
            {props.title}
          </Text>
          <If when={props.hint}>
            <Text class="truncate text-xs text-muted-foreground">{props.hint}</Text>
          </If>
        </View>
      </View>
      <If when={props.action}>
        <View class="flex-none flex-row items-center">{props.action}</View>
      </If>
    </View>
  );
}
