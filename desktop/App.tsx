/** 金铲铲助手：NSH 原生桌面壳。自绘标题栏 + 侧边栏分组导航 + 页面切换。 */
import { effect, mount, View } from "nsh";
import { Window } from "nsh/desktop";
import { setTranslator, Toaster } from "nsh-ui";
import { AppTitleBar } from "./src/components/AppTitleBar";
import { Sidebar } from "./src/components/Sidebar";
import { Home } from "./src/pages/Home";
import { CompList } from "./src/pages/CompList";
import { TrendsPage } from "./src/pages/TrendsPage";
import { CompDetail } from "./src/pages/CompDetail";
import { Explorer } from "./src/pages/Explorer";
import { OfficialLineups } from "./src/pages/OfficialLineups";
import { OfficialLineupDetail } from "./src/pages/OfficialLineupDetail";
import { HexDetailPage } from "./src/pages/HexDetailPage";
import { NewsList } from "./src/pages/NewsList";
import { NewsDetail } from "./src/pages/NewsDetail";
import { ChangesPage } from "./src/pages/ChangesPage";
import { Favorites } from "./src/pages/Favorites";
import { StatsPage } from "./src/pages/StatsPage";
import { ProfilePage } from "./src/pages/ProfilePage";
import { AiSkillsPage } from "./src/pages/AiSkillsPage";
import { AiSkillPage } from "./src/pages/AiSkillPage";
import { AiMcpPage } from "./src/pages/AiMcpPage";
import { AboutPage } from "./src/pages/AboutPage";
import { SettingsPage } from "./src/pages/SettingsPage";
import { EquipQuickPage } from "./src/pages/EquipQuickPage";
import { OverlayPage } from "./src/pages/OverlayPage";
import { currentRoute, initAppearance } from "./src/store";
import { loadFavorites } from "./src/favorites";
import { initProfile } from "./src/profile";
import { initArtwork } from "./src/data/artwork";
import { startAiSkillScheduler } from "./src/data/aiRun";
import { initTray } from "./src/tray";
import { registerHotkeys } from "./src/overlay";

setTranslator((key) => {
  const labels: Record<string, string> = {
    loading: "加载中…",
    close: "关闭",
    back: "返回",
    search: "搜索",
    "no-items": "没有匹配项",
    clear: "清除",
    remove: "移除",
    cancel: "取消",
    apply: "应用",
    done: "完成",
    create: "新建",
    "select-row": "选择行",
    "select-all": "全选",
    "clear-selection": "清除选择",
    "show-password": "显示密码",
    "close-tab-hint": "按 Delete 关闭",
    previous: "上一页",
    next: "下一页",
    "go-to-previous-page": "上一页",
    "go-to-next-page": "下一页",
    pagination: "分页",
    time: "时间",
    date: "日期",
    "pick-a-date": "选择日期",
    "start-date": "开始日期",
    "end-date": "结束日期",
    "value-range": "数值范围",
    "previous-month": "上个月",
    "next-month": "下个月",
    "month-1": "1 月",
    "month-2": "2 月",
    "month-3": "3 月",
    "month-4": "4 月",
    "month-5": "5 月",
    "month-6": "6 月",
    "month-7": "7 月",
    "month-8": "8 月",
    "month-9": "9 月",
    "month-10": "10 月",
    "month-11": "11 月",
    "month-12": "12 月",
    "weekday-0": "周日",
    "weekday-1": "周一",
    "weekday-2": "周二",
    "weekday-3": "周三",
    "weekday-4": "周四",
    "weekday-5": "周五",
    "weekday-6": "周六",
    "command-palette": "命令面板",
    "count-selected": "已选",
    "step-of": "第 {current} 步，共 {total} 步",
    "step-of-completed": "第 {current} 步，共 {total} 步",
    "more-tabs": "更多",
  };
  return labels[key] ?? null;
});

function CurrentPage() {
  const compRoute = () => {
    const route = currentRoute();
    return route.name === "comp" ? route : null;
  };
  const officialRoute = () => {
    const route = currentRoute();
    return route.name === "official" ? route : null;
  };
  const officialDetailRoute = () => {
    const route = currentRoute();
    return route.name === "official-detail" ? route : null;
  };
  const hexDetailRoute = () => {
    const route = currentRoute();
    return route.name === "hex-detail" ? route : null;
  };
  const newsDetailRoute = () => {
    const route = currentRoute();
    return route.name === "news-detail" ? route : null;
  };
  const statsKind = () => {
    const route = currentRoute();
    return route.name === "stats" ? route.kind : null;
  };
  const aiSkillRoute = () => {
    const route = currentRoute();
    return route.name === "ai-skill" ? route : null;
  };
  const page = () => currentRoute().name;
  // 页面切换必须在 JSX 绑定里读取路由（组件体只运行一次）。
  return (
    <View class="min-h-0 min-w-0 flex-1">
      {page() === "home" ? (
        <Home />
      ) : page() === "trend" ? (
        <TrendsPage />
      ) : compRoute() ? (
        <CompDetail compId={compRoute()!.compId} gameVersion={compRoute()!.gameVersion} title={compRoute()!.title} />
      ) : page() === "explorer" ? (
        <Explorer />
      ) : officialRoute() ? (
        <OfficialLineups />
      ) : officialDetailRoute() ? (
        <OfficialLineupDetail lineupId={officialDetailRoute()!.lineupId} title={officialDetailRoute()!.title} />
      ) : hexDetailRoute() ? (
        <HexDetailPage hexId={hexDetailRoute()!.hexId} name={hexDetailRoute()!.title} />
      ) : page() === "news" ? (
        <NewsList />
      ) : page() === "changes" ? (
        <ChangesPage />
      ) : newsDetailRoute() ? (
        <NewsDetail docId={newsDetailRoute()!.docId} title={newsDetailRoute()!.title} />
      ) : page() === "favorites" ? (
        <Favorites />
      ) : page() === "profile" ? (
        <ProfilePage />
      ) : page() === "ai-skills" ? (
        <AiSkillsPage />
      ) : aiSkillRoute() ? (
        <AiSkillPage />
      ) : page() === "ai-mcp" ? (
        <AiMcpPage />
      ) : page() === "about" ? (
        <AboutPage />
      ) : page() === "settings" ? (
        <SettingsPage />
      ) : page() === "equip-quick" ? (
        <EquipQuickPage />
      ) : page() === "overlay" ? (
        <OverlayPage />
      ) : statsKind() === "hero" ? (
        <StatsPage kind="hero" />
      ) : statsKind() === "equip" ? (
        <StatsPage kind="equip" />
      ) : statsKind() === "hex" ? (
        <StatsPage kind="hex" />
      ) : statsKind() === "trait" ? (
        <StatsPage kind="trait" />
      ) : (
        <CompList />
      )}
    </View>
  );
}

function App() {
  effect(() => {
    initTray();
    void registerHotkeys();
  });
  effect(() => {
    const stop = startAiSkillScheduler();
    return () => stop();
  });
  return (
    <View class="min-h-0 flex-1 flex-col bg-background">
      <AppTitleBar />
      <View class="min-h-0 min-w-0 flex-1 flex-row">
        <Sidebar />
        <View class="min-h-0 min-w-0 flex-1">
          <CurrentPage />
        </View>
        <Toaster />
      </View>
    </View>
  );
}

void loadFavorites();
void initProfile();
void initArtwork();
void initAppearance();

mount(() => (
  <Window
    id="main"
    title="金铲铲助手"
    titleBar={{ style: "hidden", height: 40, controls: "app" }}
    defaultSize={{ width: 1280, height: 820 }}
    minSize={{ width: 1024, height: 680 }}
  >
    <App />
  </Window>
));
