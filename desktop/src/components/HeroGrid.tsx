/** 资料库详情里的英雄网格：统一列宽、放大头像，名称/样本条/数字对齐在同一列宽内，窄宽度自动换行。 */
import { Text, View } from "nsh";
import { formatCompact } from "../format";
import { HeroPortrait } from "./HeroPortrait";

export interface HeroItem {
  name: string;
  picture?: string | null;
  price?: number | null;
  sampleCount?: number | null;
}

const CELL = "w-24 flex-none items-center gap-1";

export function HeroGrid(props: { heroes: HeroItem[] }) {
  const heroes = () => props.heroes ?? [];
  return (
    <View class="flex-row flex-wrap justify-start gap-3">
      <Each of={heroes()} key={(hero) => hero.name}>
        {(hero) => (
          <View class={CELL}>
            <HeroPortrait
              name={hero().name}
              picture={hero().picture}
              price={hero().price}
              size={60}
            />
            <Text class="w-full truncate text-center text-xs text-foreground">{hero().name}</Text>
            <If when={hero().sampleCount !== undefined && hero().sampleCount !== null}>
              <Text class="w-full text-center text-xs font-medium tabular-nums text-muted-foreground">
                样本 {formatCompact(hero().sampleCount)}
              </Text>
            </If>
          </View>
        )}
      </Each>
    </View>
  );
}
