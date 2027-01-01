/** 分组侧边栏：导航分组、当前页高亮与底部登录入口。品牌位于顶部自绘标题栏。 */
import { Scroll, Text, View } from "nsh";
import { Button, ToggleGroup, ToggleGroupItem, type IconName } from "nsh-ui";
import {
  activeNav,
  goAbout,
  goAiMcp,
  goAiSkills,
  goChanges,
  goComps,
  goEquipQuick,
  goExplorer,
  goFavorites,
  goOverlay,
  goHome,
  goNews,
  goOfficial,
  goProfile,
  goSettings,
  goStats,
  platform,
  setPlatform,
  sidebarCollapsed,
} from "../store";
import { platformFeatures, platformSupports, type PlatformFeature } from "../data/platform";
import { binding, session } from "../profile";

interface NavItem {
  key: string;
  label: string;
  icon: IconName;
  onPress: () => void;
  feature?: PlatformFeature;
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
      { key: "comps", label: "阵容排行", icon: "file", onPress: goComps },
      { key: "explorer", label: "数据检索", icon: "search", onPress: goExplorer, feature: "explorer" },
      { key: "official", label: "推荐阵容", icon: "archive", onPress: goOfficial, feature: "officialLineups" },
    ],
  },
  {
    label: "资料库",
    items: [
      { key: "stats:hero", label: "英雄", icon: "user", onPress: () => goStats("hero") },
      { key: "stats:equip", label: "装备", icon: "tag", onPress: () => goStats("equip") },
      { key: "stats:hex", label: "海克斯", icon: "folder", onPress: () => goStats("hex"), feature: "statsHex" },
      { key: "stats:trait", label: "羁绊", icon: "layout-dashboard", onPress: () => goStats("trait") },
    ],
  },
  {
    label: "工具",
    items: [
      { key: "equip-quick", label: "装备速查", icon: "tag", onPress: goEquipQuick },
      { key: "overlay", label: "悬浮窗", icon: "eye", onPress: goOverlay },
    ],
  },
  {
    label: "AI",
    items: [
      { key: "ai-skills", label: "Skills", icon: "activity", onPress: goAiSkills },
      { key: "ai-mcp", label: "MCP", icon: "settings", onPress: goAiMcp },
    ],
  },
  {
    label: "更多",
    items: [
      { key: "changes", label: "版本变动", icon: "file", onPress: goChanges, feature: "changes" },
      { key: "news", label: "公告", icon: "calendar", onPress: goNews, feature: "news" },
      { key: "favorites", label: "我的收藏", icon: "check", onPress: goFavorites },
      { key: "settings", label: "设置", icon: "settings", onPress: goSettings },
      { key: "about", label: "关于", icon: "info", onPress: goAbout },
    ],
  },
];

function visibleGroups(): NavGroup[] {
  const features = platformFeatures();
  const out: NavGroup[] = [];
  for (const group of GROUPS) {
    const items = group.items.filter((item) => !item.feature || features[item.feature]);
    if (items.length > 0) out.push({ label: group.label, items });
  }
  return out;
}

function PlatformSwitch() {
  return (
    <View testID="platform-switch" class="flex-col gap-1 rounded-xl border border-sidebar-border bg-background/40 p-1.5">
      <ToggleGroup
        variant="outline"
        size="sm"
        class="flex-row"
        value={[platform()]}
        onChange={({ value }) => {
          const next = value[0];
          if (next === "jcc" || next === "tft") setPlatform(next);
        }}
        accessibilityLabel="平台切换"
      >
        <ToggleGroupItem value="jcc" accessibilityLabel="金铲铲" class="flex-1">
          金铲铲
        </ToggleGroupItem>
        <ToggleGroupItem value="tft" accessibilityLabel="云顶之弈" class="flex-1">
          云顶之弈
        </ToggleGroupItem>
      </ToggleGroup>
    </View>
  );
}

export function Sidebar() {
  return (
    <View
      class={`flex-none overflow-hidden border-r border-sidebar-border bg-sidebar ${
        sidebarCollapsed() ? "w-0 border-r-0" : "w-52"
      }`}
    >
      <View class="h-full w-52 flex-col">
        <View class="flex-none px-3 pt-3">
          <PlatformSwitch />
        </View>
        <Scroll class="min-h-0 flex-1" contentClass="px-3 pt-3 pb-3">
          <View class="gap-3">
            <Each of={visibleGroups()} key={(group) => group.label}>
              {(group) => (
                <View class="gap-1">
                  <View class="flex-row items-center gap-2 px-2">
                    <View class="size-1.5 flex-none rounded-full bg-gold" />
                    <Text class="text-xs font-semibold tracking-wider text-sidebar-foreground">
                      {group().label}
                    </Text>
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
                          iconClass={active() ? "text-gold" : "text-muted-foreground"}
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
        </Scroll>
        <If when={platformSupports("profile")}>
          <View class="border-t border-sidebar-border p-2">
            <Button
              variant={session() ? "ghost" : "outline"}
              size="md"
              icon="user"
              selected={activeNav() === "profile"}
              accessibilityLabel={session() ? "我的数据" : "登录"}
              onPress={goProfile}
              class="w-full justify-start gap-2"
            >
              <Text class="truncate text-muted-foreground">
                {session() ? binding()?.gameNickName || "我的数据" : "登录"}
              </Text>
            </Button>
          </View>
        </If>
      </View>
    </View>
  );
}
