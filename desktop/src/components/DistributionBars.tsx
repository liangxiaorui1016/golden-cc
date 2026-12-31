/** 名次分布：nsh-ui Item 组件构成的 2 列 × 4 行名次格，只展示名次与占比。 */
import { Text, View } from "nsh";
import { Item, ItemContent, ItemDescription, ItemMedia, ItemTitle } from "nsh-ui";
import type { PlaceDistEntry } from "../data/types";
import { formatPercent } from "../format";

function rankBg(rank: number): string {
  switch (rank) {
    case 1: return "bg-rank-1/10";
    case 2: return "bg-rank-2/10";
    case 3: return "bg-rank-3/10";
    case 4: return "bg-rank-4/10";
    case 5: return "bg-rank-5/10";
    case 6: return "bg-rank-6/10";
    case 7: return "bg-rank-7/10";
    default: return "bg-rank-8/10";
  }
}

function rankInk(rank: number): string {
  switch (rank) {
    case 1: return "text-rank-1";
    case 2: return "text-rank-2";
    case 3: return "text-rank-3";
    case 4: return "text-rank-4";
    case 5: return "text-rank-5";
    case 6: return "text-rank-6";
    case 7: return "text-rank-7";
    default: return "text-rank-8";
  }
}

export function DistributionBars(props: { entries?: PlaceDistEntry[] | null; sampleCount?: number | null }) {
  const rows = () => {
    const byRank = new Map<number, number>();
    for (const item of props.entries ?? []) byRank.set(item.ranking, item.count ?? 0);
    const list = Array.from({ length: 8 }, (_, i) => {
      const ranking = i + 1;
      return { ranking, count: byRank.get(ranking) ?? 0 };
    });
    const total = list.reduce((sum, item) => sum + item.count, 0) || (props.sampleCount ?? 0);
    return list.map((item) => ({
      ...item,
      percent: total > 0 ? (item.count / total) * 100 : 0,
    }));
  };
  const row = (list: ReturnType<typeof rows>, offset: number) => list.slice(offset, offset + 2);
  return (
    <If when={(props.entries ?? []).length > 0} else={<Text class="text-sm text-muted-foreground">暂无名次分布数据</Text>}>
      <View class="gap-2">
        <Each of={[0, 2, 4, 6]} key={(offset) => offset}>
          {(offset) => (
            <View class="flex-row gap-2">
              <Each of={row(rows(), offset())} key={(item) => item.ranking}>
                {(item) => (
                  <Item
                    variant="outline"
                    size="sm"
                    class={`min-w-0 flex-1 ${item().count > 0 ? rankBg(item().ranking) : "opacity-55"}`}
                    accessibilityLabel={`第 ${item().ranking} 名 ${formatPercent(item().percent)}`}
                  >
                    <ItemMedia variant="icon">
                      <View class={item().count > 0 ? rankInk(item().ranking) : "text-muted-foreground"}>
                        <Text class="text-sm font-bold tabular-nums">{item().ranking}</Text>
                      </View>
                    </ItemMedia>
                    <ItemContent>
                      <ItemTitle>{`第 ${item().ranking} 名`}</ItemTitle>
                      <ItemDescription class="text-base font-semibold tabular-nums text-foreground">
                        {formatPercent(item().percent)}
                      </ItemDescription>
                    </ItemContent>
                  </Item>
                )}
              </Each>
            </View>
          )}
        </Each>
      </View>
    </If>
  );
}
