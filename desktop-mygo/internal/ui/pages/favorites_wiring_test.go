package pages

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func TestCompDetailFavoritesToggle(t *testing.T) {
	store := app.UseFavorites(newFavoritePageKV())
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("150", fixtureVersion, "琴女17")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitText(t, tester, "收藏")
	if err := tester.Click("收藏"); err != nil {
		t.Fatalf("favorite: %v", err)
	}
	waitText(t, tester, "取消收藏")
	if !store.ContainsComp("150") {
		t.Fatalf("store misses the comp: %+v", store.List())
	}
	entry := store.List().Comps[0]
	if entry.Name != "琴女17" || entry.GameVersion != fixtureVersion || entry.Tier != "S" {
		t.Errorf("entry = %+v", entry)
	}
	if entry.AvgPlacement == nil || *entry.AvgPlacement != 3.7 {
		t.Errorf("avg placement = %v", entry.AvgPlacement)
	}
	if entry.Top4Rate == nil || *entry.Top4Rate != 60.7 {
		t.Errorf("top4 rate = %v", entry.Top4Rate)
	}
	if entry.SampleCount == nil || *entry.SampleCount != 4471 {
		t.Errorf("sample count = %v", entry.SampleCount)
	}
	if err := tester.Click("取消收藏"); err != nil {
		t.Fatalf("unfavorite: %v", err)
	}
	waitGone(t, tester, "取消收藏")
	waitText(t, tester, "收藏")
	if store.ContainsComp("150") {
		t.Errorf("store still holds the comp")
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
}

func TestHomeFavoritesBadgeShowsCount(t *testing.T) {
	store := app.UseFavorites(newFavoritePageKV())
	store.AddComp(favoriteNumbers(3.7, 60.7, 4471))
	store.AddOfficial(app.FavoriteOfficial{LineupID: "9001", Name: "爵士拼多多"})
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		Home(a)
	})
	waitText(t, tester, "我的收藏")
	waitText(t, tester, "2 套")
	if err := tester.Click("打开我的收藏"); err != nil {
		t.Fatalf("open favorites: %v", err)
	}
	if current := a.Current(); current.Name != app.NavFavorites {
		t.Errorf("route = %+v", current)
	}
}

func TestHomeFavoritesBadgeHiddenWhenEmpty(t *testing.T) {
	app.UseFavorites(newFavoritePageKV())
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		Home(a)
	})
	waitText(t, tester, "我的收藏")
	waitGone(t, tester, "0 套")
}
