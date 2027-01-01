/** 六边形英雄头像：官方真实头像 + 费用色描边 + 星级圆点 + 装备角标，缺图回退首字。 */
import { Image, Text, View } from "nsh";
import { firstChar } from "../format";

export const HEX_CLIP = "polygon(50% 0%, 100% 25%, 100% 75%, 50% 100%, 0% 75%, 0% 25%)";
const HEX_RATIO = 1.1547;

export interface GearRef {
  key?: string;
  src?: string;
  name?: string;
}

export interface HeroPortraitProps {
  name: string;
  picture?: string | null;
  price?: number | null;
  star?: number | null;
  items?: GearRef[];
  size?: number;
  class?: string;
}

function costRing(price: number | null | undefined): string {
  if (price === 5) return "bg-cost-5";
  if (price === 4) return "bg-cost-4";
  if (price === 3) return "bg-cost-3";
  if (price === 2) return "bg-cost-2";
  if (price === 1) return "bg-cost-1";
  return "bg-border";
}

export function HeroPortrait(props: HeroPortraitProps) {
  const size = () => (props.size && props.size > 0 ? props.size : 44);
  const height = () => Math.round(size() * HEX_RATIO);
  const border = () => Math.max(2, Math.round(size() / 22));
  const stars = () => Math.max(0, Math.min(3, props.star ?? 0));
  const gear = () => props.items ?? [];
  return (
    <View class={`relative flex-none ${props.class ?? ""}`} style={{ width: size(), height: height() }}>
      <View
        style={{ position: "absolute", left: 0, top: 0, right: 0, bottom: 0, clipPath: HEX_CLIP }}
        class={costRing(props.price)}
      />
      <View
        style={{
          position: "absolute",
          left: border(),
          top: border(),
          right: border(),
          bottom: border(),
          clipPath: HEX_CLIP,
        }}
        class="items-center justify-center overflow-hidden bg-card"
      >
        <If
          when={props.picture}
          else={
            <Text class="text-sm font-semibold text-muted-foreground">{firstChar(props.name)}</Text>
          }
        >
          {(src) => (
            <Image
              src={src() ?? undefined}
              accessible={false}
              fadeDuration={120}
              class="h-full w-full"
            />
          )}
        </If>
      </View>
      <If when={stars() > 0}>
        <View
          class="absolute flex-row items-center justify-center gap-0.5"
          style={{ top: 1, left: 0, right: 0 }}
        >
          <Each of={[0, 1, 2]} key={(index) => index}>
            {(index) => (
              <If when={index() < stars()}>
                <View class="size-1.5 rounded-full bg-gold" />
              </If>
            )}
          </Each>
        </View>
      </If>
      <If when={gear().length > 0}>
        <View
          class="absolute flex-row items-center justify-center gap-0.5"
          style={{ bottom: 0, left: 0, right: 0 }}
        >
          <Each of={gear().slice(0, 3)} key={(item, index) => `${item.key ?? item.name ?? "gear"}-${index}`}>
            {(item) => (
              <View class="size-4 items-center justify-center overflow-hidden rounded-sm border border-border bg-muted">
                <If
                  when={item().src}
                  else={<Text class="text-xs text-muted-foreground">{firstChar(item().name ?? "装")}</Text>}
                >
                  {(src) => (
                    <Image src={src() ?? undefined} accessible={false} fadeDuration={80} class="h-full w-full" />
                  )}
                </If>
              </View>
            )}
          </Each>
        </View>
      </If>
    </View>
  );
}
