package pages

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func TestHomeHidesShortSamples(t *testing.T) {
	data.ResetCompTrendCache()
	t.Cleanup(data.ResetCompTrendCache)
	routes := fixtureRoutes()
	routes[rankURL()] = stubReply{body: datajBody(`[` + fixtureCompNine + `,` + fixtureCompTen + `]`)}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		Home(a)
	})
	waitText(t, tester, "当前版本强势阵容")
	waitText(t, tester, "十场阵容")
	waitGone(t, tester, "九场阵容")
	waitText(t, tester, "金铲铲国服 · 十场阵容")
	waitText(t, tester, "1 套")
}

func TestHomeOverview(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		Home(a)
	})
	waitText(t, tester, "总览")
	waitText(t, tester, "金铲铲国服 · 当前版本")
	waitText(t, tester, "赛季概览")
	waitText(t, tester, "更新于")
	waitText(t, tester, "当前版本强势阵容")
	waitText(t, tester, "资料榜单")
	waitText(t, tester, "数据检索")
	waitText(t, tester, "推荐阵容")
	waitText(t, tester, "我的收藏")
	waitText(t, tester, "琴女17")
	waitText(t, tester, "6护卫")
	waitText(t, tester, "资料榜单")
	waitText(t, tester, "前四率")
	waitText(t, tester, "最新公告")
	waitText(t, tester, "《金铲铲之战》19.2d版本 12月24日更新公告")
	waitText(t, tester, "版本更新 19.2d")
	waitText(t, tester, "3 套")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("查看强势阵容"); err != nil {
		t.Fatalf("comps button: %v", err)
	}
	if got := a.Current().Name; got != app.NavComps {
		t.Errorf("route = %v, want %v", got, app.NavComps)
	}
}

func TestHomeQuickTilesAndNews(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		Home(a)
	})
	waitText(t, tester, "琴女17")
	if err := tester.Click("打开公告"); err != nil {
		t.Fatalf("news tile: %v", err)
	}
	if got := a.Current().Name; got != app.NavNews {
		t.Errorf("route = %v, want %v", got, app.NavNews)
	}
	if err := tester.Click("打开数据检索"); err != nil {
		t.Fatalf("quick tile: %v", err)
	}
	if got := a.Current().Name; got != app.NavExplorer {
		t.Errorf("route = %v, want %v", got, app.NavExplorer)
	}
	if err := tester.Click("刷新全部"); err != nil {
		t.Fatalf("refresh all: %v", err)
	}
	waitText(t, tester, "琴女17")
}

func TestHomeNewsFailure(t *testing.T) {
	routes := fixtureRoutes()
	routes["https://apps.game.qq.com/cmc/cross*"] = stubReply{status: 404, body: "not found"}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		Home(a)
	})
	waitText(t, tester, "公告加载失败")
	waitText(t, tester, "请检查网络连接后重试。")
	waitText(t, tester, "琴女17")
	if tester.HasText("《金铲铲之战》19.2d版本 12月24日更新公告") {
		t.Errorf("news rows shown while the news request failed, texts %q", tester.Texts())
	}
}
