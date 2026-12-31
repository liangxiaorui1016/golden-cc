import { Image, Text, View } from "nsh";
import tierBronze from "../../assets/trait-tier-bronze.png";
import tierGold from "../../assets/trait-tier-gold.png";
import tierPrismatic from "../../assets/trait-tier-prismatic.png";
import tierSilver from "../../assets/trait-tier-silver.png";

const TONES = {
  bronze: {
    label: "青铜",
    art: tierBronze,
    number: "text-hero-foreground",
  },
  silver: {
    label: "白银",
    art: tierSilver,
    number: "text-hero-foreground",
  },
  gold: {
    label: "黄金",
    art: tierGold,
    number: "text-hero-foreground",
  },
  prismatic: {
    label: "棱彩",
    art: tierPrismatic,
    number: "text-hero-from",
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

export function TraitTierIcon(props: { threshold: string; color?: string | null; size?: number }) {
  const height = () => props.size ?? 40;
  const tone = () => TONES[traitTierTone(props.color)];
  return (
    <View
      class="relative flex-none items-center justify-center"
      style={{ width: Math.round(height() * 0.875), height: height() }}
      role="image"
      accessibilityLabel={`${tone().label}档`}
    >
      <Image src={tone().art} accessible={false} fadeDuration={120} class="absolute h-full w-full" />
      <Text class={`relative text-sm font-semibold tabular-nums ${tone().number}`}>{props.threshold}</Text>
    </View>
  );
}
