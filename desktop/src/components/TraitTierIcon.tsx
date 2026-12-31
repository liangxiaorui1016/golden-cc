import { Image, Text, View } from "nsh";
import tierBronze from "../../assets/trait-tier-bronze.png";
import tierGold from "../../assets/trait-tier-gold.png";
import tierPrismatic from "../../assets/trait-tier-prismatic.png";
import tierSilver from "../../assets/trait-tier-silver.png";
import { firstChar } from "../format";

const TONES = {
  bronze: {
    ring: "border-bronze",
    label: "青铜",
    art: tierBronze,
    number: "text-[#fff5e0]",
  },
  silver: {
    ring: "border-silver",
    label: "白银",
    art: tierSilver,
    number: "text-[#fff5e0]",
  },
  gold: {
    ring: "border-gold",
    label: "黄金",
    art: tierGold,
    number: "text-[#fff5e0]",
  },
  prismatic: {
    ring: "border-prismatic",
    label: "棱彩",
    art: tierPrismatic,
    number: "text-[#1c1c1c]",
  },
} as const;

export function traitTierTone(color?: string | null): keyof typeof TONES {
  const value = (color ?? "").trim();
  if (value === "1") return "bronze";
  if (value === "2") return "silver";
  if (value === "3") return "gold";
  return "prismatic";
}

export function traitTierLabel(color?: string | null): string {
  return TONES[traitTierTone(color)].label;
}

export function TraitTierBadge(props: { threshold: string; color?: string | null }) {
  const tone = () => TONES[traitTierTone(props.color)];
  return (
    <View class="relative mt-1 flex-none items-center justify-center" style={{ width: 28, height: 32 }}>
      <Image src={tone().art} accessible={false} fadeDuration={120} class="absolute h-full w-full" />
      <Text class={`relative text-xs font-semibold tabular-nums ${tone().number}`}>{props.threshold}</Text>
    </View>
  );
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
