/** 我的收藏：本地保存的阵容与推荐阵容，可回看详情或取消收藏。 */
import { Scroll, Text, View } from "nsh";
import { Button } from "nsh-ui";
import { compVisible } from "../data/dataj";
import {
  favorites,
  toggleFavoriteComp,
  toggleFavoriteOfficial,
} from "../favorites";
import { formatCompact, formatNumber, formatPercent } from "../format";
import { PageHeader } from "../ui/PageHeader";
import { Panel, SectionHeader } from "../ui/Panel";
import { EmptyHint } from "../ui/EmptyHint";
import { TierBadge } from "../components/TierBadge";
import { goComps, goOfficial, openComp, openOfficial } from "../store";
import { PageEnter } from "../ui/PageEnter";

export function Favorites() {
  const comps = () => compVisible(favorites().comps);
  const official = () => favorites().official;

  return (
    <PageEnter>
      <PageHeader
        title="我的收藏"
        eyebrow="本地保存 · 跨次启动保留"
        subtitle={`已收藏 ${comps().length + official().length} 套阵容`}
      />

      <Scroll class="flex-1" contentClass="gap-5 px-6 pb-6 pt-4" fadingEdgeLength={12}>
        <Panel class="gap-3 p-4">
          <SectionHeader
            title="收藏的阵容"
            action={
              <Button variant="ghost" size="sm" onPress={goComps}>去阵容排行</Button>
            }
          />
          <If
            when={comps().length > 0}
            else={<EmptyHint text="还没有收藏阵容。打开阵容详情，点右上角「收藏」即可保存。" />}
          >
            <View class="gap-2">
              <Each of={comps()} key={(item) => item.compId}>
                {(item) => (
                  <View class="flex-row items-center gap-3 rounded-lg bg-background px-3 py-2.5">
                    <TierBadge tier={item().tier ?? null} />
                    <View class="min-w-0 flex-1 gap-0.5">
                      <Text class="truncate text-sm font-medium text-foreground">{item().name}</Text>
                      <Text class="text-xs text-muted-foreground">
                        均排 {formatNumber(item().avgPlacement)} · 前四 {formatPercent(item().top4Rate)} · {formatCompact(item().sampleCount)} 场
                      </Text>
                    </View>
                    <Button
                      variant="outline"
                      size="sm"
                      accessibilityLabel={`查看收藏阵容${item().name}`}
                      onPress={() => openComp(item().compId, item().gameVersion, item().name)}
                    >
                      查看
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      accessibilityLabel={`取消收藏${item().name}`}
                      onPress={() => {
                        toggleFavoriteComp(item());
                      }}
                    >
                      取消收藏
                    </Button>
                  </View>
                )}
              </Each>
            </View>
          </If>
        </Panel>

        <Panel class="gap-3 p-4">
          <SectionHeader
            title="收藏的推荐阵容"
            action={
              <Button variant="ghost" size="sm" onPress={goOfficial}>去推荐阵容</Button>
            }
          />
          <If
            when={official().length > 0}
            else={<EmptyHint text="还没有收藏推荐阵容。在推荐阵容详情页点「收藏」即可保存。" />}
          >
            <View class="gap-2">
              <Each of={official()} key={(item) => item.lineupId}>
                {(item) => (
                  <View class="flex-row items-center gap-3 rounded-lg bg-background px-3 py-2.5">
                    <View class="min-w-0 flex-1 gap-0.5">
                      <Text class="truncate text-sm font-medium text-foreground">{item().name}</Text>
                      <Text class="text-xs text-muted-foreground">推荐阵容</Text>
                    </View>
                    <Button
                      variant="outline"
                      size="sm"
                      accessibilityLabel={`查看收藏推荐阵容${item().name}`}
                      onPress={() => openOfficial(item().lineupId, item().name)}
                    >
                      查看
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      accessibilityLabel={`取消收藏${item().name}`}
                      onPress={() => {
                        toggleFavoriteOfficial(item());
                      }}
                    >
                      取消收藏
                    </Button>
                  </View>
                )}
              </Each>
            </View>
          </If>
        </Panel>
      </Scroll>
    </PageEnter>
  );
}
