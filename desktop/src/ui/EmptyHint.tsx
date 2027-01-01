/** 区块内的小空态（不抢整页 Empty 的视觉重量）。 */
import { Text, View, type JSX } from "nsh";

export function EmptyHint(props: { text: string; action?: JSX.Element }) {
  return (
    <View class="items-center justify-center gap-2 rounded-2xl border border-dashed border-border bg-muted/30 px-4 py-6">
      <Text class="text-sm text-muted-foreground">{props.text}</Text>
      {props.action}
    </View>
  );
}
