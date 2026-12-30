/** 梯度徽章：S/A/B/C/D 各有语义 token，null 显示“未定级”，不丢数据也不崩布局。 */
import { Text, View } from "nsh";

function tierClasses(tier: string | null | undefined): string {
  const value = (tier ?? "").trim().toUpperCase();
  if (value === "S") return "border-tier-s-border bg-tier-s-soft text-tier-s";
  if (value === "A") return "border-tier-a-border bg-tier-a-soft text-tier-a";
  if (value === "B") return "border-tier-b-border bg-tier-b-soft text-tier-b";
  if (value === "C") return "border-tier-c-border bg-tier-c-soft text-tier-c";
  if (value === "D") return "border-tier-d-border bg-tier-d-soft text-tier-d";
  return "border-border bg-muted text-muted-foreground";
}

export function TierBadge(props: { tier?: string | null; size?: number; class?: string }) {
  const label = () => {
    const value = (props.tier ?? "").trim();
    return value ? `${value.toUpperCase()} 级` : "未定级";
  };
  const size = () => props.size ?? 34;
  return (
    <View
      class={`flex-none items-center justify-center rounded-lg border px-2 ${tierClasses(props.tier)} ${props.class ?? ""}`}
      style={{ minWidth: size(), height: size() }}
    >
      <Text class="text-sm font-semibold">{label()}</Text>
    </View>
  );
}
