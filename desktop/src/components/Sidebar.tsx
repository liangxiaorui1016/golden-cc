/** 分组侧边栏：当前页高亮、页脚数据源说明。 */
import { Text, View } from "nsh";
import { Button, type IconName } from "nsh-ui";
import { activeNav, goComps, goOfficial, goStats } from "../store";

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
    label: "阵容",
    items: [
      { key: "comps", label: "阵容排行", icon: "activity", onPress: goComps },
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
];

export function Sidebar() {
  return (
    <View class="w-52 flex-none border-r border-sidebar-border bg-sidebar">
      <View class="flex-1 gap-4 px-3 pt-4 pb-3">
        <View class="flex-row items-center gap-2.5 px-1">
          <View
            class="items-center justify-center bg-primary"
            style={{ width: 34, height: 38, clipPath: "polygon(50% 0%, 100% 25%, 100% 75%, 50% 100%, 0% 75%, 0% 25%)" }}
          >
            <Text class="text-base font-semibold text-primary-foreground">铲</Text>
          </View>
          <View class="min-w-0 flex-1 gap-0.5">
            <Text class="truncate text-base font-semibold text-sidebar-foreground">金铲铲助手</Text>
            <Text class="text-xs text-muted-foreground">阵容 · 数据 · 官方库</Text>
          </View>
        </View>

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
        <Text class="text-xs text-muted-foreground">v0.2.0 · 国服</Text>
      </View>
    </View>
  );
}
