package app

import (
	"encoding/json"
	"sync"
	"testing"
)

type favoriteTestKV struct {
	mu   sync.Mutex
	data map[string]string
}

func newFavoriteTestKV() *favoriteTestKV {
	return &favoriteTestKV{data: map[string]string{}}
}

func (k *favoriteTestKV) Get(key string, value any) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, ok := k.data[key]
	if !ok {
		return false
	}
	list := ParseFavorites(raw)
	switch typed := value.(type) {
	case *FavoriteList:
		*typed = list
		return true
	case *string:
		*typed = raw
		return true
	}
	return false
}

func (k *favoriteTestKV) Set(key string, value any) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	k.data[key] = string(raw)
	return nil
}

func TestParseFavoritesFiltersBrokenEntries(t *testing.T) {
	list := ParseFavorites(`{"comps":[{"compId":"150","name":"琴女17","gameVersion":"19.2d","avgPlacement":3.7,"top4Rate":60.7,"sampleCount":4471},{"compId":"","name":"空编号"},{"compId":"126"},{"name":"缺编号"}],"official":[{"lineupId":"9001","name":"爵士拼多多"},{"lineupId":"9002"},{"name":"缺编号"}]}`)
	if len(list.Comps) != 1 || list.Comps[0].CompID != "150" {
		t.Fatalf("comps = %+v", list.Comps)
	}
	if list.Comps[0].AvgPlacement == nil || *list.Comps[0].AvgPlacement != 3.7 {
		t.Errorf("avgPlacement = %v", list.Comps[0].AvgPlacement)
	}
	if len(list.Official) != 1 || list.Official[0].LineupID != "9001" {
		t.Fatalf("official = %+v", list.Official)
	}
	if broken := ParseFavorites("{not json"); len(broken.Comps) != 0 || len(broken.Official) != 0 {
		t.Errorf("broken json kept %+v", broken)
	}
	if empty := ParseFavorites(""); empty.Comps == nil || empty.Official == nil {
		t.Errorf("empty parse returned nil slices")
	}
	if empty := ParseFavorites(""); empty.Count() != 0 {
		t.Errorf("empty count = %d", empty.Count())
	}
}

func TestFavoriteStoreToggleCompPersists(t *testing.T) {
	kv := newFavoriteTestKV()
	store := NewFavoriteStore(kv)
	avg := 3.7
	top4 := 60.7
	entry := FavoriteComp{CompID: "150", GameVersion: "19.2d", Name: "琴女17", Tier: "S", AvgPlacement: &avg, Top4Rate: &top4}
	if store.ContainsComp("150") {
		t.Fatalf("store starts with the comp")
	}
	if added := store.ToggleComp(entry); !added {
		t.Fatalf("first toggle should add")
	}
	if !store.ContainsComp("150") {
		t.Fatalf("comp missing after add")
	}
	if store.Count() != 1 {
		t.Errorf("count = %d, want 1", store.Count())
	}
	if _, ok := kv.data[FavoritesKey]; !ok {
		t.Fatalf("nothing written under %q", FavoritesKey)
	}
	reopened := NewFavoriteStore(kv)
	if !reopened.ContainsComp("150") || reopened.Count() != 1 {
		t.Fatalf("reopened store = %+v", reopened.List())
	}
	if got := reopened.List().Comps[0].Name; got != "琴女17" {
		t.Errorf("name = %q", got)
	}
	if removed := reopened.ToggleComp(entry); removed {
		t.Fatalf("second toggle should remove")
	}
	if reopened.ContainsComp("150") || reopened.Count() != 0 {
		t.Errorf("comp still stored: %+v", reopened.List())
	}
	if third := NewFavoriteStore(kv); third.Count() != 0 {
		t.Errorf("removal not persisted: %+v", third.List())
	}
}

func TestFavoriteStoreOfficialAndSignal(t *testing.T) {
	kv := newFavoriteTestKV()
	store := NewFavoriteStore(kv)
	before := store.Signal().Peek()
	if added := store.ToggleOfficial(FavoriteOfficial{LineupID: "9001", Name: "爵士拼多多"}); !added {
		t.Fatalf("first toggle should add")
	}
	if store.Signal().Peek() == before {
		t.Errorf("signal kept the same snapshot")
	}
	if !store.ContainsOfficial("9001") {
		t.Fatalf("official missing after add")
	}
	store.AddOfficial(FavoriteOfficial{LineupID: "9002", Name: "护卫"})
	store.AddOfficial(FavoriteOfficial{LineupID: "9001", Name: "爵士拼多多"})
	list := store.List()
	if len(list.Official) != 2 {
		t.Fatalf("official = %+v", list.Official)
	}
	if list.Official[0].LineupID != "9001" {
		t.Errorf("newest official first: %+v", list.Official)
	}
	store.RemoveOfficial("9001")
	if store.ContainsOfficial("9001") || store.Count() != 1 {
		t.Errorf("official removal failed: %+v", store.List())
	}
	if reopened := NewFavoriteStore(kv); reopened.Count() != 1 || reopened.List().Official[0].LineupID != "9002" {
		t.Errorf("reopened = %+v", reopened.List())
	}
}

func TestFavoriteStoreCompOrderAndReload(t *testing.T) {
	kv := newFavoriteTestKV()
	store := NewFavoriteStore(kv)
	store.AddComp(FavoriteComp{CompID: "150", Name: "琴女17", GameVersion: "19.2d"})
	store.AddComp(FavoriteComp{CompID: "126", Name: "6护卫", GameVersion: "19.2d"})
	store.AddComp(FavoriteComp{CompID: "150", Name: "琴女17", GameVersion: "19.2d"})
	list := store.List()
	if len(list.Comps) != 2 {
		t.Fatalf("comps = %+v", list.Comps)
	}
	if list.Comps[0].CompID != "150" || list.Comps[1].CompID != "126" {
		t.Errorf("order = %+v", list.Comps)
	}
	kv.data[FavoritesKey] = `{"comps":[{"compId":"777","name":"未定级阵","gameVersion":"19.2d"}],"official":[]}`
	reloaded := store.Reload()
	if len(reloaded.Comps) != 1 || reloaded.Comps[0].CompID != "777" {
		t.Errorf("reload = %+v", reloaded)
	}
	if !store.ContainsComp("777") || store.ContainsComp("150") {
		t.Errorf("reload did not replace the list")
	}
	store.RemoveComp("777")
	if store.Count() != 0 {
		t.Errorf("remove comp left %+v", store.List())
	}
}

func TestFavoritesSingletonUsesInjectedKV(t *testing.T) {
	kv := newFavoriteTestKV()
	store := UseFavorites(kv)
	if store != Favorites() {
		t.Fatalf("UseFavorites returned another store")
	}
	store.AddOfficial(FavoriteOfficial{LineupID: "9001", Name: "爵士拼多多"})
	if Favorites().Count() != 1 {
		t.Errorf("singleton count = %d", Favorites().Count())
	}
	UseFavorites(newFavoriteTestKV())
	if Favorites().Count() != 0 {
		t.Errorf("singleton not reset: %+v", Favorites().List())
	}
}

func TestFavoritesBucketPerPlatform(t *testing.T) {
	kv := newFavoriteTestKV()
	store := UseFavorites(kv)
	platformTestApp(t)
	platform := PlatformJcc
	store.BindPlatformKey(func() string {
		if platform == PlatformTft {
			return TftFavoritesKey
		}
		return FavoritesKey
	})
	store.AddComp(FavoriteComp{CompID: "150", Name: "琴女17"})
	platform = PlatformTft
	store.Reload()
	if store.Count() != 0 {
		t.Fatalf("云顶收藏桶不空：%+v", store.List())
	}
	store.AddComp(FavoriteComp{CompID: "100593", Name: "烬 · 运营"})
	if !store.ContainsComp("100593") {
		t.Fatalf("云顶收藏未写入：%+v", store.List())
	}
	if store.ContainsComp("150") {
		t.Errorf("云顶桶混入金铲铲收藏：%+v", store.List())
	}
	platform = PlatformJcc
	store.Reload()
	if !store.ContainsComp("150") || store.ContainsComp("100593") {
		t.Errorf("切回金铲铲收藏桶错误：%+v", store.List())
	}
	var saved string
	if !kv.Get(TftFavoritesKey, &saved) {
		t.Errorf("云顶收藏未落到 %q", TftFavoritesKey)
	}
	if raw := kv.data[FavoritesKey]; raw == "" {
		t.Errorf("金铲铲收藏未落到 %q", FavoritesKey)
	}
}
