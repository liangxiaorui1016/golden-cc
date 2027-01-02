package pages

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

type favoritePageKV struct {
	mu   sync.Mutex
	data map[string]string
}

func newFavoritePageKV() *favoritePageKV {
	return &favoritePageKV{data: map[string]string{}}
}

func (k *favoritePageKV) Get(key string, value any) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, ok := k.data[key]
	if !ok {
		return false
	}
	target, ok := value.(*app.FavoriteList)
	if !ok {
		return false
	}
	var list app.FavoriteList
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return false
	}
	*target = list
	return true
}

func (k *favoritePageKV) Set(key string, value any) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	k.data[key] = string(raw)
	return nil
}

func favoriteNumbers(avg float64, top4 float64, count float64) app.FavoriteComp {
	return app.FavoriteComp{
		CompID:       "150",
		GameVersion:  fixtureVersion,
		Name:         "琴女17",
		Tier:         "S",
		AvgPlacement: &avg,
		Top4Rate:     &top4,
		SampleCount:  &count,
	}
}

func TestFavoritesPageRowsAndRemoval(t *testing.T) {
	kv := newFavoritePageKV()
	store := app.UseFavorites(kv)
	store.AddComp(favoriteNumbers(3.7, 60.7, 4471))
	store.AddOfficial(app.FavoriteOfficial{LineupID: "9001", Name: "爵士拼多多"})
	a := app.New()
	tester := pageTester(t, func() {
		Favorites(a)
	})
	waitText(t, tester, "我的收藏")
	waitText(t, tester, "已收藏 2 套阵容")
	waitText(t, tester, "收藏的阵容")
	waitText(t, tester, "收藏的推荐阵容")
	waitText(t, tester, "琴女17")
	waitText(t, tester, "均排 3.70 · 前四 60.7% · 4,471 场")
	waitText(t, tester, "爵士拼多多")
	waitText(t, tester, "推荐阵容")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("取消收藏琴女17"); err != nil {
		t.Fatalf("remove comp: %v", err)
	}
	waitGone(t, tester, "均排 3.70 · 前四 60.7% · 4,471 场")
	waitText(t, tester, "已收藏 1 套阵容")
	waitText(t, tester, "还没有收藏阵容。打开阵容详情，点右上角「收藏」即可保存。")
	if store.ContainsComp("150") {
		t.Errorf("store still holds the comp")
	}
	if err := tester.Click("查看收藏推荐阵容爵士拼多多"); err != nil {
		t.Fatalf("open official: %v", err)
	}
	if current := a.Current(); current.Name != app.NavOfficialDetail || current.LineupID != "9001" {
		t.Errorf("route = %+v", current)
	}
}

func TestFavoritesPageHidesShortSamples(t *testing.T) {
	store := app.UseFavorites(newFavoritePageKV())
	store.AddComp(app.FavoriteComp{
		CompID:       "910",
		GameVersion:  fixtureVersion,
		Name:         "九场阵容",
		Tier:         "C",
		AvgPlacement: ptrFloat(3.6),
		Top4Rate:     ptrFloat(60.1),
		SampleCount:  ptrFloat(9),
	})
	store.AddComp(favoriteNumbers(3.7, 60.7, 10))
	a := app.New()
	tester := pageTester(t, func() {
		Favorites(a)
	})
	waitText(t, tester, "我的收藏")
	waitText(t, tester, "已收藏 1 套阵容")
	waitText(t, tester, "均排 3.70 · 前四 60.7% · 10 场")
	waitGone(t, tester, "九场阵容")
	waitGone(t, tester, "已收藏 2 套阵容")
}

func ptrFloat(value float64) *float64 {
	return &value
}

func TestFavoritesPageEmptyAndShortcuts(t *testing.T) {
	app.UseFavorites(newFavoritePageKV())
	a := app.New()
	tester := pageTester(t, func() {
		Favorites(a)
	})
	waitText(t, tester, "已收藏 0 套阵容")
	waitText(t, tester, "还没有收藏阵容。打开阵容详情，点右上角「收藏」即可保存。")
	waitText(t, tester, "还没有收藏推荐阵容。在推荐阵容详情页点「收藏」即可保存。")
	if err := tester.Click("去阵容排行"); err != nil {
		t.Fatalf("go comps: %v", err)
	}
	if current := a.Current(); current.Name != app.NavComps {
		t.Errorf("route = %+v", current)
	}
	if err := tester.Click("去推荐阵容"); err != nil {
		t.Fatalf("go official: %v", err)
	}
	if current := a.Current(); current.Name != app.NavOfficial {
		t.Errorf("route = %+v", current)
	}
}

func TestFavoritesPageOpensComp(t *testing.T) {
	store := app.UseFavorites(newFavoritePageKV())
	store.AddComp(favoriteNumbers(3.7, 60.7, 4471))
	a := app.New()
	tester := pageTester(t, func() {
		Favorites(a)
	})
	waitText(t, tester, "琴女17")
	if err := tester.Click("查看收藏阵容琴女17"); err != nil {
		t.Fatalf("open comp: %v", err)
	}
	current := a.Current()
	if current.Name != app.NavComp || current.CompID != "150" || current.GameVersion != fixtureVersion {
		t.Errorf("route = %+v", current)
	}
	if current.Title != "琴女17" {
		t.Errorf("title = %q", current.Title)
	}
}
