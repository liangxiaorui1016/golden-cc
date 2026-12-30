/** 金铲铲助手 v2：NSH 原生桌面壳。侧边栏分组导航 + 页面切换。 */
import { mount, View } from "nsh";
import { Window } from "nsh/desktop";
import { setTranslator, Toaster } from "nsh-ui";
import { Sidebar } from "./src/components/Sidebar";
import { CompList } from "./src/pages/CompList";
import { CompDetail } from "./src/pages/CompDetail";
import { OfficialLineups } from "./src/pages/OfficialLineups";
import { OfficialLineupDetail } from "./src/pages/OfficialLineupDetail";
import { StatsPage } from "./src/pages/StatsPage";
import { currentRoute } from "./src/store";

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
  const statsKind = () => {
    const route = currentRoute();
    return route.name === "stats" ? route.kind : null;
  };
  // 页面切换必须在 JSX 绑定里读取路由（组件体只运行一次）。
  return (
    <View class="min-h-0 min-w-0 flex-1">
      {compRoute() ? (
        <CompDetail compId={compRoute()!.compId} gameVersion={compRoute()!.gameVersion} title={compRoute()!.title} />
      ) : officialRoute() ? (
        <OfficialLineups />
      ) : officialDetailRoute() ? (
        <OfficialLineupDetail lineupId={officialDetailRoute()!.lineupId} title={officialDetailRoute()!.title} />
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
  return (
    <View class="min-h-0 flex-1 flex-row bg-background">
      <Sidebar />
      <View class="min-h-0 min-w-0 flex-1">
        <CurrentPage />
      </View>
      <Toaster />
    </View>
  );
}

mount(() => (
  <Window id="main" title="金铲铲助手" defaultSize={{ width: 1280, height: 820 }} minSize={{ width: 1024, height: 680 }}>
    <App />
  </Window>
));
