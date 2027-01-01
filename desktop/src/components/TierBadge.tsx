/** 梯度徽章：v2 哑光六边形单字母徽章（外圈梯队色环 + 哑光纯色内牌 + 粗体单字母）。 */
import { Text, View } from "nsh";

const BADGE_CLIP = "polygon(50% 0%, 93% 25%, 93% 75%, 50% 100%, 7% 75%, 7% 25%)";
const DEFAULT_SIZE = 44;

const TIER_STYLES = {
  S: { ring: "bg-tier-s-ring", plate: "bg-tier-s-plate", ink: "text-tier-s-ink" },
  A: { ring: "bg-tier-a-ring", plate: "bg-tier-a-plate", ink: "text-tier-a-ink" },
  B: { ring: "bg-tier-b-ring", plate: "bg-tier-b-plate", ink: "text-tier-b-ink" },
  C: { ring: "bg-tier-c-ring", plate: "bg-tier-c-plate", ink: "text-tier-c-ink" },
  D: { ring: "bg-tier-d-ring", plate: "bg-tier-d-plate", ink: "text-tier-d-ink" },
} as const;

const NEUTRAL_STYLE = { ring: "bg-border", plate: "bg-muted", ink: "text-muted-foreground" } as const;

function normalizeTier(tier: string | null | undefined): keyof typeof TIER_STYLES | "" {
  const value = (tier ?? "").trim().toUpperCase();
  if (value === "S" || value === "A" || value === "B" || value === "C" || value === "D") return value;
  return "";
}

export function TierBadge(props: { tier?: string | null; size?: number; class?: string }) {
  const tier = () => normalizeTier(props.tier);
  const styles = () => (tier() ? TIER_STYLES[tier() as keyof typeof TIER_STYLES] : NEUTRAL_STYLE);
  const letter = () => tier() || "—";
  const label = () => (tier() ? `${tier()} 级` : "未定级");
  const size = () => (props.size && props.size > 0 ? props.size : DEFAULT_SIZE);
  const height = () => Math.round(size() * 1.12);
  const inset = () => Math.max(1.5, Math.round(size() * 0.05));
  const fontSize = () => Math.round(size() * 0.5);

  return (
    <View
      class={`relative flex-none ${styles().ring} ${props.class ?? ""}`}
      style={{ width: size(), height: height(), clipPath: BADGE_CLIP }}
      role="image"
      accessibilityLabel={label()}
    >
      <View
        class={`items-center justify-center ${styles().plate}`}
        style={{
          position: "absolute",
          left: inset(),
          top: inset(),
          right: inset(),
          bottom: inset(),
          clipPath: BADGE_CLIP,
        }}
      >
        <Text
          class={styles().ink}
          style={{ fontSize: fontSize(), lineHeight: fontSize(), fontWeight: 800, textAlign: "center" }}
        >
          {letter()}
        </Text>
      </View>
    </View>
  );
}
