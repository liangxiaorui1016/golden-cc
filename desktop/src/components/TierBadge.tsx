/** 梯度徽章：S 级用金属金渐变，A/B/C/D 各有语义 token，null 显示“未定级”。 */
import { Text, View } from "nsh";

function tierClasses(tier: string | null | undefined): string {
  const value = (tier ?? "").trim().toUpperCase();
  if (value === "A") return "border-tier-a-border bg-tier-a-soft text-tier-a";
  if (value === "B") return "border-tier-b-border bg-tier-b-soft text-tier-b";
  if (value === "C") return "border-tier-c-border bg-tier-c-soft text-tier-c";
  if (value === "D") return "border-tier-d-border bg-tier-d-soft text-tier-d";
  return "border-border bg-muted text-muted-foreground";
}

export function TierBadge(props: { tier?: string | null; size?: number; class?: string }) {
  const value = () => (props.tier ?? "").trim().toUpperCase();
  const label = () => (value() ? `${value()} 级` : "未定级");
  const size = () => props.size ?? 34;
  if (value() === "S") {
    return (
      <View
        class={`relative flex-none items-center justify-center overflow-hidden rounded-lg border border-tier-s-border bg-linear-to-br from-tier-s-from to-tier-s-to px-2.5 ${props.class ?? ""}`}
        style={{ minWidth: size(), height: size() }}
      >
        <View class="absolute left-1 right-1 top-1 h-px rounded-full bg-tier-s-highlight" />
        <Text class="text-sm font-bold text-tier-s-foreground">{label()}</Text>
      </View>
    );
  }
  return (
    <View
      class={`flex-none items-center justify-center rounded-lg border px-2 ${tierClasses(props.tier)} ${props.class ?? ""}`}
      style={{ minWidth: size(), height: size() }}
    >
      <Text class="text-sm font-semibold">{label()}</Text>
    </View>
  );
}
