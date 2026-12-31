import { Image, Text, View } from "nsh";
import { firstChar } from "../format";

const TONES = {
  bronze: {
    ring: "border-bronze",
    badge: "border-bronze/45 bg-bronze/12 text-bronze",
    label: "青铜",
  },
  silver: {
    ring: "border-silver",
    badge: "border-silver/45 bg-silver/12 text-silver",
    label: "白银",
  },
  gold: {
    ring: "border-gold",
    badge: "border-gold/45 bg-gold/12 text-gold",
    label: "黄金",
  },
  prismatic: {
    ring: "border-prismatic",
    badge: "border-prismatic/45 bg-prismatic/12 text-prismatic",
    label: "棱彩",
  },
} as const;

export function traitTierTone(color?: string | null): keyof typeof TONES {
  const value = (color ?? "").trim();
  if (value === "1") return "bronze";
  if (value === "2") return "silver";
  if (value === "3") return "gold";
  return "prismatic";
}

export function traitTierBadgeClass(color?: string | null): string {
  return TONES[traitTierTone(color)].badge;
}

export function traitTierLabel(color?: string | null): string {
  return TONES[traitTierTone(color)].label;
}

export function TraitTierIcon(props: {
  name: string;
  picture?: string | null;
  color?: string | null;
  size?: number;
}) {
  const size = () => props.size ?? 40;
  const tone = () => TONES[traitTierTone(props.color)];
  return (
    <View
      class={`flex-none items-center justify-center overflow-hidden rounded-xl border-2 bg-trait-tile ${tone().ring}`}
      style={{ width: size(), height: size() }}
      role="image"
      accessibilityLabel={`${tone().label}档`}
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
