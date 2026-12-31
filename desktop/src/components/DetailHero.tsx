import { Image, Text, View } from "nsh";
import { Button } from "nsh-ui";
import type { StatDetailKind } from "../data/statInfo";
import { firstChar } from "../format";
import { HeroPortrait } from "./HeroPortrait";
import type { HeroItem } from "./HeroGrid";

const RING: Record<StatDetailKind, string> = {
  equip: "border-chart-4",
  hex: "border-chart-3",
  trait: "border-chart-2",
};

const TILE: Record<StatDetailKind, string> = {
  equip: "bg-muted text-muted-foreground",
  hex: "bg-muted text-muted-foreground",
  trait: "bg-trait-tile text-trait-tile-foreground",
};

export function DetailHero(props: {
  kind: StatDetailKind;
  name: string;
  chip?: string;
  picture?: string | null;
  heroes?: HeroItem[];
  onBack: () => void;
  backLabel: string;
}) {
  const heroes = () => (props.heroes ?? []).slice(0, 8);
  const watermark = () => (heroes().length === 0 ? props.picture ?? "" : "");
  return (
    <View class="relative overflow-hidden rounded-2xl border border-hero-border bg-linear-to-br from-hero-from to-hero-to">
      <View class="absolute left-6 right-6 top-0 h-px bg-hero-accent/40" />
      <If when={watermark()}>
        {(src) => (
          <View
            class="absolute right-0 top-0 bottom-0 w-64 items-center justify-center"
            style={{ opacity: 0.15 }}
          >
            <Image src={src()} accessible={false} fadeDuration={120} class="h-[220px] w-[220px] object-contain" />
          </View>
        )}
      </If>
      <View class="relative flex-row flex-wrap items-center gap-4 px-4 py-5">
        <Button
          variant="ghost"
          iconOnly
          icon="chevron-left"
          accessibilityLabel={props.backLabel}
          onPress={props.onBack}
          class="flex-none rounded-full bg-hero-foreground hover:bg-hero-foreground/85 active:bg-hero-foreground/70"
          iconClass="text-hero-from"
        />
        <View class={`flex-none rounded-2xl border-2 p-1.5 ${RING[props.kind]}`}>
          <View
            class={`size-24 items-center justify-center overflow-hidden rounded-xl ${TILE[props.kind]}`}
          >
            <If
              when={props.picture}
              else={<Text class="text-2xl font-semibold">{firstChar(props.name)}</Text>}
            >
              {(src) => (
                <Image src={src() ?? undefined} accessible={false} fadeDuration={120} class="h-full w-full object-contain" />
              )}
            </If>
          </View>
        </View>
        <View class="min-w-[180px] flex-1 gap-1.5">
          <Text
            role="header"
            class="truncate font-heading text-2xl font-semibold leading-8 tracking-tight text-hero-foreground"
          >
            {props.name}
          </Text>
          <If when={props.chip}>
            <View class="self-start rounded-full bg-hero-accent/20 px-2.5 py-0.5">
              <Text class="text-xs font-semibold text-hero-accent">{props.chip}</Text>
            </View>
          </If>
        </View>
        <If when={heroes().length > 0}>
          <View class="max-w-[440px] flex-none gap-1.5">
            <Text class="text-xs font-medium tracking-wide text-hero-muted">所属英雄</Text>
            <View class="flex-row flex-wrap gap-2">
              <Each of={heroes()} key={(hero) => hero.name}>
                {(hero) => (
                  <View role="image" accessibilityLabel={hero().name} class="flex-none">
                    <HeroPortrait
                      name={hero().name}
                      picture={hero().picture}
                      price={hero().price}
                      size={48}
                    />
                  </View>
                )}
              </Each>
            </View>
          </View>
        </If>
      </View>
    </View>
  );
}
