package pages

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

const newsListRouteKey = "https://apps.game.qq.com/cmc/cross*"

func TestNewsListBadgesAndSearch(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		NewsList(a)
	})
	waitText(t, tester, "2 条")
	waitText(t, tester, "版本更新 19.2d")
	waitText(t, tester, "活动")
	waitText(t, tester, "《金铲铲之战》19.2d版本 12月24日更新公告")
	waitText(t, tester, "版本活动公告")
	waitText(t, tester, "2026-12-23")
	waitText(t, tester, "10:00")
	waitText(t, tester, "更新于")
	if err := tester.Focus("搜索公告"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tester.Type("活动公告")
	waitText(t, tester, "版本活动公告")
	waitGone(t, tester, "19.2d版本")
	tester.Type("不存在的")
	waitText(t, tester, "没有匹配的公告")
	waitText(t, tester, "换一个关键词，或清空搜索框。")
	if err := tester.Click("清空搜索"); err != nil {
		t.Fatalf("clear search: %v", err)
	}
	waitText(t, tester, "《金铲铲之战》19.2d版本 12月24日更新公告")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("查看公告版本活动公告"); err != nil {
		t.Fatalf("open news: %v", err)
	}
	if current := a.Current(); current.Name != app.NavNewsDetail || current.DocID != "5258702461095106343" {
		t.Errorf("route = %+v", current)
	}
}

func TestNewsListFailureThenRetry(t *testing.T) {
	routes := fixtureRoutes()
	routes[newsListRouteKey] = stubReply{status: 404, body: "missing"}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		NewsList(a)
	})
	waitText(t, tester, "公告加载失败")
	waitText(t, tester, "请检查网络连接后重试。")
	routes[newsListRouteKey] = stubReply{body: fixtureNews}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry: %v", err)
	}
	waitText(t, tester, "2 条")
	waitText(t, tester, "版本活动公告")
}
