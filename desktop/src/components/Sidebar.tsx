/** 分组侧边栏：导航分组、当前页高亮与页脚数据源说明。品牌位于顶部自绘标题栏。 */
import { Text, View } from "nsh";
import { Button, type IconName } from "nsh-ui";
import { activeNav, goComps, goExplorer, goFavorites, goHome, goNews, goOfficial, goStats } from "../store";

interface NavItem {
  key: string;
  label: string;
  icon: IconName;
  onPress: () => void;
}

interface NavGroup {
  label: string;
  items: NavItem[];
}

const GROUPS: NavGroup[] = [
  {
    label: "主页",
    items: [{ key: "home", label: "总览", icon: "layout-dashboard", onPress: goHome }],
  },
  {
    label: "阵容",
    items: [
      { key: "comps", label: "阵容排行", icon: "activity", onPress: goComps },
      { key: "explorer", label: "数据检索", icon: "search", onPress: goExplorer },
      { key: "official", label: "官方阵容库", icon: "archive", onPress: goOfficial },
    ],
  },
  {
    label: "资料库",
    items: [
      { key: "stats:hero", label: "英雄", icon: "user", onPress: () => goStats("hero") },
      { key: "stats:equip", label: "装备", icon: "tag", onPress: () => goStats("equip") },
      { key: "stats:hex", label: "海克斯", icon: "folder", onPress: () => goStats("hex") },
      { key: "stats:trait", label: "羁绊", icon: "layout-dashboard", onPress: () => goStats("trait") },
    ],
  },
  {
    label: "资讯与收藏",
    items: [
      { key: "news", label: "官方公告", icon: "info", onPress: goNews },
      { key: "favorites", label: "我的收藏", icon: "check", onPress: goFavorites },
    ],
  },
];

export function Sidebar() {
  return (
    <View class="w-52 flex-none border-r border-sidebar-border bg-sidebar">
      <View class="flex-1 gap-3 px-3 pt-3 pb-3">
        <View class="gap-3">
          <Each of={GROUPS} key={(group) => group.label}>
            {(group) => (
              <View class="gap-1">
                <View class="flex-row items-center gap-2 px-2">
                  <Text class="text-xs font-semibold tracking-wide text-muted-foreground">{group().label}</Text>
                  <View class="h-px flex-1 bg-sidebar-border" />
                </View>
                <Each of={group().items} key={(item) => item.key}>
                  {(item) => {
                    const active = () => activeNav() === item().key;
                    return (
                      <Button
                        variant="ghost"
                        size="md"
                        selected={active()}
                        icon={item().icon}
                        iconClass={active() ? "text-primary" : "text-muted-foreground"}
                        onPress={item().onPress}
                        class={`w-full justify-start gap-2 ${active() ? "bg-sidebar-accent" : ""}`}
                      >
                        <Text class={active() ? "font-semibold text-sidebar-accent-foreground" : "text-muted-foreground"}>
                          {item().label}
                        </Text>
                      </Button>
                    );
                  }}
                </Each>
              </View>
            )}
          </Each>
        </View>
      </View>
      <View class="gap-1 border-t border-sidebar-border px-4 py-3">
        <Text class="text-xs text-muted-foreground">数据源</Text>
        <Text class="text-xs text-sidebar-foreground">dataj.cc · 腾讯官方</Text>
        <Text class="text-xs text-muted-foreground">v0.3.0 · 国服</Text>
      </View>
    </View>
  );
}
