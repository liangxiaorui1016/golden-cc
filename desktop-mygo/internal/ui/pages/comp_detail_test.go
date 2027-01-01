package pages

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func TestCompDetailPage(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("150", fixtureVersion, "琴女17")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitText(t, tester, "平均排名")
	waitText(t, tester, "42.3%")
	waitText(t, tester, "名次分布")
	waitText(t, tester, "阵容码")
	waitText(t, tester, "【阵容码】#琴女17#TEST")
	waitText(t, tester, "英雄与装备")
	waitText(t, tester, "海克斯推荐")
	waitText(t, tester, "升级咯！")
	waitText(t, tester, "蓝霸符")
	waitText(t, tester, "近况趋势")
	waitText(t, tester, "英雄数据")
	waitText(t, tester, "阶段构筑")
	waitText(t, tester, "测试阵容说明")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("复制阵容码"); err != nil {
		t.Fatalf("copy click: %v", err)
	}
	waitText(t, tester, "已复制阵容码")
	if got := tester.Clipboard(); got != "【阵容码】#琴女17#TEST" {
		t.Errorf("clipboard = %q", got)
	}
}

func TestCompDetailFailureThenRetry(t *testing.T) {
	routes := fixtureRoutes()
	routes[detailURL("404")] = stubReply{status: 404, body: "not found"}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("404", fixtureVersion, "缺失阵容")
		CompDetail(a)
	})
	waitText(t, tester, "阵容详情加载失败")
	routes[detailURL("404")] = stubReply{body: datajBody(fixtureDetailS)}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry click: %v", err)
	}
	waitText(t, tester, "站位棋盘")
	waitText(t, tester, "琴女17")
}

func TestCompDetailBackToComps(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("150", fixtureVersion, "琴女17")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	if err := tester.Click("返回阵容排行"); err != nil {
		t.Fatalf("back click: %v", err)
	}
	if got := a.Current().Name; got != app.NavComps {
		t.Errorf("route = %v, want %v", got, app.NavComps)
	}
}
