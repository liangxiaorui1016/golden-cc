package pages

import (
	"testing"
	"time"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func TestCompListTierFilter(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "3 套阵容")
	waitText(t, tester, "琴女17")
	waitText(t, tester, "6护卫")
	waitText(t, tester, "未定级阵")
	if err := tester.Click("梯队筛选"); err != nil {
		t.Fatalf("tier select: %v", err)
	}
	waitText(t, tester, "A 级阵容")
	waitText(t, tester, "未定级阵容")
	if err := tester.Click("A 级阵容"); err != nil {
		t.Fatalf("pick tier: %v", err)
	}
	waitText(t, tester, "6护卫")
	waitGone(t, tester, "琴女17")
	if err := tester.Click("梯队筛选"); err != nil {
		t.Fatalf("tier select again: %v", err)
	}
	waitText(t, tester, "未定级阵容")
	if err := tester.Click("未定级阵容"); err != nil {
		t.Fatalf("pick none tier: %v", err)
	}
	waitText(t, tester, "未定级阵")
	waitGone(t, tester, "6护卫")
	if err := tester.Click("梯队筛选"); err != nil {
		t.Fatalf("tier select third: %v", err)
	}
	waitText(t, tester, "全部梯队")
	if err := tester.Click("全部梯队"); err != nil {
		t.Fatalf("pick all tier: %v", err)
	}
	waitText(t, tester, "琴女17")
}

func TestCompListTableViewAndSearch(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "3 套阵容")
	waitText(t, tester, "琴女17")
	if err := tester.Click("表格"); err != nil {
		t.Fatalf("table view: %v", err)
	}
	waitText(t, tester, "均排")
	waitText(t, tester, "前四")
	waitText(t, tester, "6护卫")
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("卡片"); err != nil {
		t.Fatalf("card view: %v", err)
	}
	waitText(t, tester, "平均排名")
	if err := tester.Focus("搜索阵容"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tester.Type("不存在")
	waitText(t, tester, "没有匹配的阵容")
	waitText(t, tester, "换一个关键词或清除筛选条件再看看。")
	if err := tester.Click("清除筛选"); err != nil {
		t.Fatalf("clear filters: %v", err)
	}
	waitText(t, tester, "琴女17")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
}

func TestCompListSortOrder(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "3 套阵容")
	if err := tester.Click("排序方式"); err != nil {
		t.Fatalf("sort select: %v", err)
	}
	waitText(t, tester, "场次（高→低）")
	if err := tester.Click("场次（高→低）"); err != nil {
		t.Fatalf("pick sort: %v", err)
	}
	waitText(t, tester, "琴女17")
	if err := tester.Click("刷新"); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	waitText(t, tester, "琴女17")
}
