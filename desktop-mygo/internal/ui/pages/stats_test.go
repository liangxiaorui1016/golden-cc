package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func openStats(t *testing.T, kind app.StatsKind, routes map[string]stubReply) *ui.Tester {
	t.Helper()
	useNetwork(t, routes)
	a := app.New()
	return pageTester(t, func() {
		a.Stats(kind)
		Stats(a)
	})
}

func TestStatsHeroList(t *testing.T) {
	tester := openStats(t, app.StatsHero, fixtureRoutes())
	waitText(t, tester, "3 条")
	waitText(t, tester, "资料库 · 棋子")
	waitText(t, tester, "更新于")
	waitText(t, tester, "搜索英雄")
	waitText(t, tester, "娑娜")
	waitText(t, tester, "5 费")
	waitText(t, tester, "蕾欧娜")
	waitText(t, tester, "盖伦")
	for _, want := range []string{"均排", "前四", "登顶", "出场", "场次", "推荐装备"} {
		waitText(t, tester, want)
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("刷新"); err != nil {
		t.Fatalf("refresh click: %v", err)
	}
	waitText(t, tester, "娑娜")
}

func TestStatsEquipSortAndSearch(t *testing.T) {
	tester := openStats(t, app.StatsEquip, fixtureRoutes())
	waitText(t, tester, "2 条")
	waitText(t, tester, "蓝霸符")
	waitText(t, tester, "鬼索的狂暴之刃")
	waitText(t, tester, "推荐英雄")
	if err := tester.Click("排序方式"); err != nil {
		t.Fatalf("sort select: %v", err)
	}
	waitText(t, tester, "场次（高→低）")
	if err := tester.Click("场次（高→低）"); err != nil {
		t.Fatalf("pick sort: %v", err)
	}
	waitText(t, tester, "蓝霸符")
	if err := tester.Focus("搜索装备"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tester.Type("狂暴")
	waitGone(t, tester, "蓝霸符")
	waitText(t, tester, "鬼索的狂暴之刃")
	tester.Type("无此装备")
	waitText(t, tester, "没有匹配“狂暴无此装备”的装备")
	waitText(t, tester, "换一个关键词，或清除搜索条件。")
	if err := tester.Click("清除搜索"); err != nil {
		t.Fatalf("clear search: %v", err)
	}
	waitText(t, tester, "蓝霸符")
	waitText(t, tester, "2 条")
}

func TestStatsEquipDetailAndBack(t *testing.T) {
	tester := openStats(t, app.StatsEquip, fixtureRoutes())
	waitText(t, tester, "蓝霸符")
	if err := tester.Click("查看蓝霸符"); err != nil {
		t.Fatalf("open detail: %v", err)
	}
	for _, want := range []string{"平均排名", "前四率", "登顶率", "出场率", "场次", "暂无说明", "返回装备列表"} {
		waitText(t, tester, want)
	}
	if tester.HasText("视频讲解") {
		t.Errorf("video section shown without videos, texts %q", tester.Texts())
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("返回装备列表"); err != nil {
		t.Fatalf("back click: %v", err)
	}
	waitGone(t, tester, "暂无说明")
	waitText(t, tester, "2 条")
	waitText(t, tester, "鬼索的狂暴之刃")
}

func TestStatsTraitList(t *testing.T) {
	tester := openStats(t, app.StatsTrait, fixtureRoutes())
	waitText(t, tester, "2 条")
	waitText(t, tester, "资料库 · 羁绊")
	waitText(t, tester, "爵士乐")
	waitText(t, tester, "护卫")
	if err := tester.Click("查看爵士乐"); err != nil {
		t.Fatalf("open trait detail: %v", err)
	}
	waitText(t, tester, "返回羁绊列表")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
}

func TestJccHexStatsKeepsRoundsList(t *testing.T) {
	tester := openStats(t, app.StatsHex, fixtureRoutes())
	waitText(t, tester, "2 条")
	waitText(t, tester, "升级咯！")
	waitText(t, tester, "杖之工匠")
	waitText(t, tester, "阶段未知")
	for _, banned := range []string{"强化符文排行", "开始统计", "重新统计"} {
		if tester.HasText(banned) {
			t.Errorf("金铲铲海克斯页不应出现云顶统计入口 %q：%q", banned, tester.Texts())
		}
	}
	if err := tester.Click("查看升级咯！"); err != nil {
		t.Fatalf("open hex detail: %v", err)
	}
	waitText(t, tester, "返回海克斯列表")
	if tester.HasText("强化符文") {
		t.Errorf("金铲铲海克斯详情不应显示云顶文案：%q", tester.Texts())
	}
}
