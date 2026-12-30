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
  const max = () => Math.max(1, ...heroes().map((hero) => hero.sampleCount ?? 0));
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
              <View class="h-1 w-full overflow-hidden rounded-full bg-muted">
                <View
                  class="h-full rounded-full bg-chart-1"
                  style={{
                    width: `${Math.max(4, Math.min(100, ((hero().sampleCount ?? 0) / max()) * 100)).toFixed(0)}%` as `${number}%`,
                  }}
                />
              </View>
              <Text class="w-full text-center text-xs tabular-nums text-muted-foreground">
                {formatCompact(hero().sampleCount)}
              </Text>
            </If>
          </View>
        )}
      </Each>
    </View>
  );
}
