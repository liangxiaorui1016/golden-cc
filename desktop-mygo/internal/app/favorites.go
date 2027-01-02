package app

import (
	"encoding/json"
	"sync"

	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"
)

const (
	FavoritesKey    = "golden-cc.favorites.v1"
	TftFavoritesKey = "golden-cc.favorites.tft.v1"
)

type FavoriteComp struct {
	CompID       string   `json:"compId"`
	GameVersion  string   `json:"gameVersion"`
	Name         string   `json:"name"`
	Tier         string   `json:"tier,omitempty"`
	AvgPlacement *float64 `json:"avgPlacement,omitempty"`
	Top4Rate     *float64 `json:"top4Rate,omitempty"`
	SampleCount  *float64 `json:"sampleCount,omitempty"`
}

type FavoriteOfficial struct {
	LineupID string `json:"lineupId"`
	Name     string `json:"name"`
}

type FavoriteList struct {
	Comps    []FavoriteComp     `json:"comps"`
	Official []FavoriteOfficial `json:"official"`
}

func emptyFavorites() FavoriteList {
	return FavoriteList{Comps: []FavoriteComp{}, Official: []FavoriteOfficial{}}
}

func normalizeFavorites(list FavoriteList) FavoriteList {
	out := emptyFavorites()
	for _, item := range list.Comps {
		if item.CompID == "" || item.Name == "" {
			continue
		}
		out.Comps = append(out.Comps, item)
	}
	for _, item := range list.Official {
		if item.LineupID == "" || item.Name == "" {
			continue
		}
		out.Official = append(out.Official, item)
	}
	return out
}

func ParseFavorites(raw string) FavoriteList {
	if raw == "" {
		return emptyFavorites()
	}
	var parsed FavoriteList
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return emptyFavorites()
	}
	return normalizeFavorites(parsed)
}

func (l FavoriteList) Count() int {
	return len(l.Comps) + len(l.Official)
}

type FavoriteKV interface {
	Get(key string, value any) bool
	Set(key string, value any) error
}

type preferencesFavoriteKV struct{}

func (preferencesFavoriteKV) Get(key string, value any) bool { return preferences.Get(key, value) }

func (preferencesFavoriteKV) Set(key string, value any) error { return preferences.Set(key, value) }

type FavoriteStore struct {
	mu   sync.Mutex
	kv   FavoriteKV
	key  func() string
	list FavoriteList
	sig  *ui.Signal[*FavoriteList]
}

func NewFavoriteStore(kv FavoriteKV) *FavoriteStore {
	if kv == nil {
		kv = preferencesFavoriteKV{}
	}
	store := &FavoriteStore{kv: kv}
	store.list = store.read()
	initial := store.list
	store.sig = ui.NewSignal(&initial)
	return store
}

func (s *FavoriteStore) read() FavoriteList {
	s.mu.Lock()
	kv := s.kv
	key := s.storageKey()
	s.mu.Unlock()
	var parsed FavoriteList
	if !kv.Get(key, &parsed) {
		return emptyFavorites()
	}
	return normalizeFavorites(parsed)
}

func (s *FavoriteStore) storageKey() string {
	if s.key == nil {
		return FavoritesKey
	}
	if key := s.key(); key != "" {
		return key
	}
	return FavoritesKey
}

func (s *FavoriteStore) BindPlatformKey(fn func() string) {
	s.mu.Lock()
	s.key = fn
	s.mu.Unlock()
	s.Reload()
}

func (s *FavoriteStore) Signal() *ui.Signal[*FavoriteList] {
	return s.sig
}

func (s *FavoriteStore) List() FavoriteList {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list
}

func (s *FavoriteStore) Count() int {
	return s.List().Count()
}

func (s *FavoriteStore) Reload() FavoriteList {
	next := s.read()
	return s.commit(next)
}

func (s *FavoriteStore) commit(next FavoriteList) FavoriteList {
	s.mu.Lock()
	s.list = next
	kv := s.kv
	key := s.storageKey()
	s.mu.Unlock()
	_ = kv.Set(key, next)
	snapshot := next
	s.sig.Set(&snapshot)
	return next
}

func (s *FavoriteStore) ContainsComp(compID string) bool {
	for _, item := range s.List().Comps {
		if item.CompID == compID {
			return true
		}
	}
	return false
}

func (s *FavoriteStore) ContainsOfficial(lineupID string) bool {
	for _, item := range s.List().Official {
		if item.LineupID == lineupID {
			return true
		}
	}
	return false
}

func (s *FavoriteStore) AddComp(entry FavoriteComp) FavoriteList {
	current := s.List()
	comps := make([]FavoriteComp, 0, len(current.Comps)+1)
	comps = append(comps, entry)
	for _, item := range current.Comps {
		if item.CompID != entry.CompID {
			comps = append(comps, item)
		}
	}
	return s.commit(FavoriteList{Comps: comps, Official: current.Official})
}

func (s *FavoriteStore) RemoveComp(compID string) FavoriteList {
	current := s.List()
	comps := make([]FavoriteComp, 0, len(current.Comps))
	for _, item := range current.Comps {
		if item.CompID != compID {
			comps = append(comps, item)
		}
	}
	return s.commit(FavoriteList{Comps: comps, Official: current.Official})
}

func (s *FavoriteStore) AddOfficial(entry FavoriteOfficial) FavoriteList {
	current := s.List()
	official := make([]FavoriteOfficial, 0, len(current.Official)+1)
	official = append(official, entry)
	for _, item := range current.Official {
		if item.LineupID != entry.LineupID {
			official = append(official, item)
		}
	}
	return s.commit(FavoriteList{Comps: current.Comps, Official: official})
}

func (s *FavoriteStore) RemoveOfficial(lineupID string) FavoriteList {
	current := s.List()
	official := make([]FavoriteOfficial, 0, len(current.Official))
	for _, item := range current.Official {
		if item.LineupID != lineupID {
			official = append(official, item)
		}
	}
	return s.commit(FavoriteList{Comps: current.Comps, Official: official})
}

func (s *FavoriteStore) ToggleComp(entry FavoriteComp) bool {
	if s.ContainsComp(entry.CompID) {
		s.RemoveComp(entry.CompID)
		return false
	}
	s.AddComp(entry)
	return true
}

func (s *FavoriteStore) ToggleOfficial(entry FavoriteOfficial) bool {
	if s.ContainsOfficial(entry.LineupID) {
		s.RemoveOfficial(entry.LineupID)
		return false
	}
	s.AddOfficial(entry)
	return true
}

var (
	favoritesOnce  sync.Once
	favoritesStore *FavoriteStore
)

func Favorites() *FavoriteStore {
	favoritesOnce.Do(func() {
		favoritesStore = NewFavoriteStore(preferencesFavoriteKV{})
	})
	return favoritesStore
}

func UseFavorites(kv FavoriteKV) *FavoriteStore {
	if kv == nil {
		kv = preferencesFavoriteKV{}
	}
	store := Favorites()
	store.mu.Lock()
	store.kv = kv
	store.mu.Unlock()
	store.Reload()
	return store
}
