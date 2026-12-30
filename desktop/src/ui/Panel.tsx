/** 卡片表面：所有页面共用的圆角/边框/内边距。 */
import { Text, View, type JSX } from "nsh";

export function Panel(props: { children?: JSX.Element; class?: string }) {
  return (
    <View class={`rounded-xl border border-border bg-card ${props.class ?? ""}`}>
      {props.children}
    </View>
  );
}

export function SectionHeader(props: { title: string; hint?: string; action?: JSX.Element }) {
  return (
    <View class="flex-row items-center justify-between gap-3">
      <View class="min-w-0 flex-1 flex-row items-baseline gap-2">
        <Text role="header" class="text-sm font-semibold text-foreground">{props.title}</Text>
        <If when={props.hint}>
          <Text class="truncate text-xs text-muted-foreground">{props.hint}</Text>
        </If>
      </View>
      {props.action}
    </View>
  );
}
