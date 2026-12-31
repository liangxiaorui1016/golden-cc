/** 页面标题区：标题、副标题与右侧操作。 */
import { Text, View, type JSX } from "nsh";

export function PageHeader(props: { title: string; subtitle?: string; actions?: JSX.Element; eyebrow?: string; meta?: string }) {
  return (
    <View class="flex-row flex-wrap items-end justify-between gap-4 px-6 pt-6 pb-4">
      <View class="min-w-0 flex-1 gap-1">
        <If when={props.eyebrow}>
          <Text class="text-xs font-medium leading-4 tracking-wider text-gold">{props.eyebrow}</Text>
        </If>
        <Text role="header" class="font-heading text-2xl font-semibold leading-8 tracking-tight text-foreground">{props.title}</Text>
        <If when={props.subtitle}>
          <Text class="text-[15px] leading-6 text-muted-foreground">{props.subtitle}</Text>
        </If>
      </View>
      <If when={props.meta || props.actions}>
        <View class="flex-row flex-none items-center gap-3">
          <If when={props.meta}>
            <Text class="text-xs tabular-nums text-muted-foreground">{props.meta}</Text>
          </If>
          <If when={props.actions}>
            <View class="flex-row flex-none items-center gap-2">{props.actions}</View>
          </If>
        </View>
      </If>
    </View>
  );
}
