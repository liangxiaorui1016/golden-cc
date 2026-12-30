/** 羁绊图标：官方真实图标，缺图用首字占位。 */
import { Image, Text, View } from "nsh";
import { firstChar } from "../format";

export function TraitIcon(props: { name: string; picture?: string | null; size?: number }) {
  const size = () => props.size ?? 28;
  return (
    <View
      class="flex-none items-center justify-center overflow-hidden rounded-lg border border-border bg-trait-tile"
      style={{ width: size(), height: size() }}
    >
      <If
        when={props.picture}
        else={<Text class="text-xs font-semibold text-trait-tile-foreground">{firstChar(props.name)}</Text>}
      >
        {(src) => <Image src={src() ?? undefined} accessible={false} fadeDuration={120} class="h-full w-full" />}
      </If>
    </View>
  );
}
