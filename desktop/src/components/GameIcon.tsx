/** 通用游戏美术资源图标（海克斯/装备/羁绊等），缺图回退首字。 */
import { Image, Text, View } from "nsh";
import { firstChar } from "../format";

export function GameIcon(props: { name: string; src?: string | null; size?: number; class?: string }) {
  const size = () => props.size ?? 28;
  return (
    <View
      class={`flex-none items-center justify-center overflow-hidden rounded-lg border border-border bg-muted ${props.class ?? ""}`}
      style={{ width: size(), height: size() }}
    >
      <If
        when={props.src}
        else={<Text class="text-xs font-semibold text-muted-foreground">{firstChar(props.name)}</Text>}
      >
        {(src) => <Image src={src() ?? undefined} accessible={false} fadeDuration={120} class="h-full w-full" />}
      </If>
    </View>
  );
}
