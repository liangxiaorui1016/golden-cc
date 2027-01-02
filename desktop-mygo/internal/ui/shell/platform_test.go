package shell

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func TestSettingsPlatformSwitchGatesSidebar(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { _ = preferences.Delete("view.platform") })
	a := app.New()
	tt := ui.NewTester(Root(a), 1280, 820)
	if a.Platform().Peek() != app.PlatformJcc {
		t.Fatalf("start platform = %q, want %q", a.Platform().Peek(), app.PlatformJcc)
	}
	for _, label := range []string{"版本变动", "登录"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("jcc sidebar misses %q, texts %q", label, tt.Texts())
		}
	}

	navClick(t, tt, "设置")
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("云顶之弈"); err != nil {
		t.Fatalf("click 云顶之弈: %v (texts %q)", err, tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if got := a.Platform().Peek(); got != app.PlatformTft {
		t.Fatalf("platform = %q, want %q", got, app.PlatformTft)
	}
	var saved string
	if !preferences.Get("view.platform", &saved) || saved != "tft" {
		t.Fatalf("preference = %q, want tft", saved)
	}
	if _, ok := tt.Find("版本变动"); ok {
		t.Error("tft sidebar still shows 版本变动")
	}
	if _, ok := tt.Find("登录"); ok {
		t.Error("tft sidebar still shows the login footer")
	}
	for _, label := range []string{"总览", "阵容排行", "阵容趋势", "数据检索", "推荐阵容", "英雄", "装备", "海克斯", "羁绊", "装备速查", "悬浮窗", "公告", "我的收藏", "设置", "关于"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("tft sidebar misses %q", label)
		}
	}

	navClick(t, tt, "数据检索")
	tt.Advance(300 * time.Millisecond)
	if got := a.Current().Name; got != app.NavExplorer {
		t.Fatalf("route = %v, want %v", got, app.NavExplorer)
	}
	if tt.HasText("云顶之弈的数据还在接入，先切回金铲铲之战查看") {
		t.Errorf("explorer still shows the placeholder, texts %q", tt.Texts())
	}
	if !tt.HasExactText("数据检索") {
		t.Errorf("explorer title missing on tft, texts %q", tt.Texts())
	}

	navClick(t, tt, "阵容趋势")
	tt.Advance(300 * time.Millisecond)
	if got := a.Current().Name; got != app.NavTrend {
		t.Fatalf("route = %v, want %v", got, app.NavTrend)
	}
	if tt.HasText("云顶之弈的数据还在接入，先切回金铲铲之战查看") {
		t.Errorf("trend still shows the placeholder, texts %q", tt.Texts())
	}
	if !tt.HasExactText("阵容趋势") {
		t.Errorf("trend title missing on tft, texts %q", tt.Texts())
	}
	if !tt.HasExactText("云顶之弈 · 当前版本") {
		t.Errorf("trend eyebrow missing on tft, texts %q", tt.Texts())
	}

	navClick(t, tt, "设置")
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("金铲铲之战"); err != nil {
		t.Fatalf("click 金铲铲之战: %v (texts %q)", err, tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if got := a.Platform().Peek(); got != app.PlatformJcc {
		t.Fatalf("platform = %q, want %q", got, app.PlatformJcc)
	}
	if !preferences.Get("view.platform", &saved) || saved != "jcc" {
		t.Fatalf("preference = %q, want jcc", saved)
	}
	for _, label := range []string{"版本变动", "登录"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("jcc sidebar misses %q after switching back", label)
		}
	}
	navClick(t, tt, "数据检索")
	tt.Advance(300 * time.Millisecond)
	if got := a.Current().Name; got != app.NavExplorer {
		t.Fatalf("route = %v, want %v", got, app.NavExplorer)
	}
	if tt.HasText("云顶之弈的数据还在接入，先切回金铲铲之战查看") {
		t.Error("explorer still shows the placeholder on jcc")
	}
	if !tt.HasExactText("数据检索") {
		t.Errorf("explorer title missing on jcc, texts %q", tt.Texts())
	}
}

func TestPlatformRestoredFromPreferences(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	if err := preferences.Set("view.platform", "tft"); err != nil {
		t.Fatalf("set preference: %v", err)
	}
	t.Cleanup(func() { _ = preferences.Delete("view.platform") })
	a := app.New()
	tt := ui.NewTester(Root(a), 1280, 820)
	if a.Platform().Peek() != app.PlatformTft {
		t.Fatalf("platform = %q, want %q", a.Platform().Peek(), app.PlatformTft)
	}
	if _, ok := tt.Find("版本变动"); ok {
		t.Error("restored tft sidebar still shows 版本变动")
	}
	if _, ok := tt.Find("登录"); ok {
		t.Error("restored tft sidebar still shows the login footer")
	}
	if tt.HasText("云顶之弈的数据还在接入，先切回金铲铲之战查看") {
		t.Errorf("startup page under tft is still the placeholder, texts %q", tt.Texts())
	}
	if !tt.HasExactText("阵容排行") {
		t.Errorf("startup page under tft is not the comp list, texts %q", tt.Texts())
	}
	a.SetPlatform(app.PlatformJcc)
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.Find("版本变动"); !ok {
		t.Errorf("jcc sidebar misses 版本变动, texts %q", tt.Texts())
	}
}

func TestPlatformSwitchRebuildsCurrentPage(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { _ = preferences.Delete("view.platform") })
	a := app.New()
	tt := ui.NewTester(Root(a), 1280, 820)
	if !tt.HasText("金铲铲国服 · 当前版本") {
		t.Fatalf("金铲铲页头缺失, texts %q", tt.Texts())
	}
	a.SetPlatform(app.PlatformTft)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("云顶之弈 · 当前版本") {
		t.Fatalf("页面未随平台重建, texts %q", tt.Texts())
	}
	a.SetPlatform(app.PlatformJcc)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("金铲铲国服 · 当前版本") {
		t.Fatalf("切回金铲铲后页面未重建, texts %q", tt.Texts())
	}
}
