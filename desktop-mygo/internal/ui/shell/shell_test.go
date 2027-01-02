package shell

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func TestNavPages(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	a := app.New()
	tt := ui.NewTester(Root(a), 1280, 820)
	cases := []struct {
		label   string
		nav     string
		name    app.RouteName
		title   string
		eyebrow string
	}{
		{"总览", "home", app.NavHome, "总览", "金铲铲国服 · 当前版本"},
		{"阵容排行", "comps", app.NavComps, "阵容排行", "金铲铲国服 · 当前版本"},
		{"阵容趋势", "trend", app.NavTrend, "阵容趋势", "金铲铲国服 · 当前版本"},
		{"数据检索", "explorer", app.NavExplorer, "数据检索", "按手牌反查阵容"},
		{"推荐阵容", "official", app.NavOfficial, "推荐阵容", "金铲铲国服"},
		{"英雄", "stats:hero", app.NavStats, "英雄", "资料库 · 棋子"},
		{"装备", "stats:equip", app.NavStats, "装备", "资料库 · 成装"},
		{"海克斯", "stats:hex", app.NavStats, "海克斯", "资料库 · 强化符文"},
		{"羁绊", "stats:trait", app.NavStats, "羁绊", "资料库 · 羁绊"},
		{"装备速查", "equip-quick", app.NavEquipQuick, "装备速查", "工具"},
		{"悬浮窗", "overlay", app.NavOverlay, "悬浮窗", "工具"},
		{"Skills", "ai-skills", app.NavAiSkills, "AI Skills", "AI · 技能"},
		{"MCP", "ai-mcp", app.NavAiMcp, "MCP", "AI · 工具"},
		{"版本变动", "changes", app.NavChanges, "版本变动", "两个版本的差异"},
		{"公告", "news", app.NavNews, "公告", "版本与活动"},
		{"我的收藏", "favorites", app.NavFavorites, "我的收藏", "本地保存 · 跨次启动保留"},
		{"设置", "settings", app.NavSettings, "设置", "更多"},
		{"关于", "about", app.NavAbout, "关于", "更多"},
		{"登录", "profile", app.NavProfile, "我的数据", "我的数据"},
	}
	for _, c := range cases {
		navClick(t, tt, c.label)
		tt.Advance(300 * time.Millisecond)
		if got := a.ActiveNav(); got != c.nav {
			t.Errorf("click %q: activeNav = %q, want %q", c.label, got, c.nav)
		}
		if got := a.Current().Name; got != c.name {
			t.Errorf("click %q: route = %v, want %v", c.label, got, c.name)
		}
		if !tt.HasExactText(c.title) {
			t.Errorf("click %q: page title %q missing, texts %q", c.label, c.title, tt.Texts())
		}
		if !tt.HasExactText(c.eyebrow) {
			t.Errorf("click %q: eyebrow %q missing, texts %q", c.label, c.eyebrow, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Logf("untracked reads: %v", u)
	}
}

func navClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err == nil {
		return
	}
	navScroll(tt, -600)
	if err := tt.Click(label); err == nil {
		return
	}
	navScroll(tt, 600)
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v (texts %q)", label, err, tt.Texts())
	}
}

func navScroll(tt *ui.Tester, dy float32) {
	tt.Scroll(ui.Point{X: SidebarWidth / 2, Y: 420}, 0, dy)
	tt.Advance(300 * time.Millisecond)
}

func TestDetailPages(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	a := app.New()
	tt := ui.NewTester(Root(a), 1280, 820)
	cases := []struct {
		go_   func()
		title string
	}{
		{func() { a.OpenComp("c1", "19.2d", "天选骑士") }, "天选骑士"},
		{func() { a.OpenOfficial("l1", "官方阵容") }, "官方阵容"},
		{func() { a.OpenNews("d1", "版本公告") }, "版本公告"},
		{func() { a.OpenHexDetail("h1", "珠光莲花") }, "珠光莲花"},
	}
	for _, c := range cases {
		c.go_()
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		if !tt.HasExactText(c.title) {
			t.Errorf("detail title %q missing, texts %q", c.title, tt.Texts())
		}
	}
}

func TestAppearanceLivesInSettings(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	a := app.New()
	a.Dark().Set(false)
	tt := ui.NewTester(Root(a), 1280, 820)
	if a.Dark().Peek() {
		t.Fatal("default appearance should be light")
	}
	if _, ok := tt.Find("切换外观"); ok {
		t.Fatal("title bar still shows an appearance toggle")
	}
	a.Settings()
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("深色"); err != nil {
		t.Fatalf("click 深色: %v (texts %q)", err, tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if !a.Dark().Peek() {
		t.Fatalf("dark = %v after picking 深色, texts %q", a.Dark().Peek(), tt.Texts())
	}
	if !app.SavedDark() {
		t.Fatal("appearance not saved to preferences")
	}
	if b := app.New(); !b.Dark().Peek() {
		t.Fatal("appearance not read back on start")
	}
	settleLook(tt)
	if err := tt.Click("浅色"); err != nil {
		t.Fatalf("click 浅色: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if a.Dark().Peek() {
		t.Fatal("dark = true after picking 浅色")
	}
	if app.SavedDark() {
		t.Fatal("appearance not saved back to light")
	}
}

func settleLook(tt *ui.Tester) {
	for i := 0; i < 10; i++ {
		tt.Advance(50 * time.Millisecond)
	}
}

func TestBrandLogoCollapsesSidebar(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	a := app.New()
	tt := ui.NewTester(Root(a), 1280, 820)
	if _, ok := tt.Find("资料库"); !ok {
		t.Fatalf("sidebar group missing when expanded, texts %q", tt.Texts())
	}
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("click brand logo: %v (texts %q)", err, tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if !a.Collapsed().Peek() {
		t.Fatalf("sidebar = %v after clicking the logo", a.Collapsed().Peek())
	}
	if _, ok := tt.Find("资料库"); ok {
		t.Fatal("sidebar still draws its groups when collapsed")
	}
	if err := tt.Hover("展开侧边栏"); err != nil {
		t.Fatalf("brand logo gone after collapsing: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("展开侧边栏"); err != nil {
		t.Fatalf("click brand logo again: %v (texts %q)", err, tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if a.Collapsed().Peek() {
		t.Fatal("sidebar still collapsed after clicking the logo again")
	}
	navClick(t, tt, "设置")
	tt.Advance(300 * time.Millisecond)
	if got := a.ActiveNav(); got != "settings" {
		t.Errorf("nav = %q after expanding, want settings", got)
	}
	tt.Resize(1024, 680)
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("click brand logo after shrinking: %v (texts %q)", err, tt.Texts())
	}
	tt.Resize(1600, 900)
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("展开侧边栏"); err != nil {
		t.Fatalf("click brand logo after growing: %v (texts %q)", err, tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if a.Collapsed().Peek() {
		t.Fatal("sidebar collapsed after resizing")
	}
}

func TestTitleBarHidesAppName(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { _ = preferences.Delete("view.platform") })
	a := app.New()
	tt := ui.NewTester(Root(a), 1280, 820)
	for _, p := range []app.Platform{app.PlatformJcc, app.PlatformTft} {
		a.SetPlatform(p)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		if tt.HasText("金铲铲助手") {
			t.Errorf("title bar still shows the app name on %s, texts %q", p, tt.Texts())
		}
		if _, ok := tt.Find("收起侧边栏"); !ok {
			t.Errorf("brand logo missing on %s, texts %q", p, tt.Texts())
		}
		if !tt.DragRegionAt(ui.Point{X: 600, Y: TitleBarHeight / 2}) {
			t.Errorf("title bar is not draggable on %s", p)
		}
	}
}
