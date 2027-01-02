package overlayui

import (
	"context"
	"math"
	"strconv"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/overlay"
)

const (
	cardPadding float32 = 12
	cardGap     float32 = 8
	cardRadius  float32 = 16
	cardRim     float32 = 1

	stripInner float32 = app.OverlayStripWidth - 2*cardPadding - 2*cardRim
	panelInner float32 = app.OverlayPanelWidth - 2*cardPadding - 2*cardRim

	dotLimit          = 8
	dotSize   float32 = 6
	heroSize  float32 = 42
	coreSize  float32 = 40
	coreLimit         = 10
	gearSize  float32 = 12

	traitSize     float32 = 26
	markLimit             = 4
	markSize      float32 = 20
	badgeSize     float32 = 20
	logoSize      float32 = 20
	statCellWidth float32 = 56
	topBarHigh    float32 = 28
	blankHeight   float32 = 112

	prioritySize  float32 = 24
	unitSize      float32 = 26
	carrySize     float32 = 30
	carryGear     float32 = 16
	priorityWidth float32 = 64
	rateMax               = 100

	quickLeft     float32 = 348
	quickGap      float32 = 16
	quickRight    float32 = panelInner - quickLeft - quickGap
	blockGap      float32 = 8
	buildGap      float32 = 12
	buildHero     float32 = 28
	buildLimit            = 10
	buildHeroGap  float32 = 4
	winColumns            = 3
	winGap        float32 = 6
	winIcon       float32 = 26
	winCard       float32 = 40
	basicColumns          = 5
	basicLimit            = 10
	basicGap      float32 = 6
	basicIcon     float32 = 32
	basicLabel    float32 = 12
	basicTile     float32 = basicLabel + basicIcon
	quickGearSize float32 = 16
	quickCarry    float32 = 44
	carryColumns          = 2
	lowerColumns          = 2
	levelColumns          = 8
	levelGap      float32 = 4
	levelGoldLine float32 = 12

	groupPad     float32 = 8
	groupRim     float32 = 1
	groupGap     float32 = 8
	groupCardGap float32 = 4
	groupInner   float32 = panelInner - 2*groupPad - 2*groupRim
	groupBoard   float32 = 20
)

const (
	textEmptyRank   = "暂无阵容"
	textEmptyFav    = "还没有收藏阵容"
	textFailed      = "加载失败"
	textLoading     = "加载中"
	textPeople      = " 人"
	textPeopleReady = " 人成型"
	textLevel       = " 级"
	textGear        = "装"
	textCollapse    = "收起"
	textQuickBuilds = "变阵"
	textWin         = "海克斯与羁绊"
	textQuickGear   = "装备"
	textQuickCarry  = "主C"
	textUpgrade     = "升级"
	textTabQuick    = "速览"
	textTabItems    = "装备"
	textTabUnits    = "英雄"
	textTabComps    = "变阵"
	textTabCond     = "条件"
	textTraitActive = " 激活 "
	textTabTail     = "页签"
	textGroupTail   = "变阵"
	carryRoleMain   = "主C"
)

var (
	fetchRank   = data.FetchCompRank
	fetchDetail = data.FetchCompDetail
	fetchEquips = data.FetchCompEquips
	fetchHeroes = data.FetchCompHeroes
	fetchBuilds = data.FetchCompBattleBuilds
	loadSeason  = data.LoadOfficialSeason

	fetchTftRank = func(ctx context.Context) (data.PlatformCompRankResult, error) {
		return data.PlatformCompRank(ctx, data.PlatformQuery{})
	}
	fetchTftDetail = func(ctx context.Context, request data.PlatformDetailRequest) (data.PlatformCompDetailResult, error) {
		return data.PlatformCompDetail(ctx, data.PlatformQuery{}, request)
	}
	fetchTftPosition = func(ctx context.Context, params string) (data.TftCompPositionResult, error) {
		return data.PlatformCompPosition(ctx, data.PlatformQuery{}, params)
	}
	fetchTftSeason = func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	}
)

func overlayTft() bool {
	return data.CurrentPlatform() == data.PlatformTft
}

func overlayRankResult(ctx context.Context) (data.CompRankResult, error) {
	if !overlayTft() {
		return fetchRank(ctx, data.DefaultSetID, false)
	}
	result, err := fetchTftRank(ctx)
	if err != nil {
		return data.CompRankResult{}, err
	}
	comps := make([]data.CompSummary, 0, len(result.Comps))
	for _, comp := range result.Comps {
		comps = append(comps, comp.CompSummary)
	}
	return data.CompRankResult{SetID: result.SetID, GameVersion: result.Version, Comps: comps}, nil
}

func overlaySeasonResult(ctx context.Context) (*data.OfficialSeason, error) {
	if !overlayTft() {
		return loadSeason(ctx, false)
	}
	return fetchTftSeason(ctx)
}

func overlayDetailRequest(compID string, gameVersion string) data.PlatformDetailRequest {
	return data.PlatformDetailRequest{
		CompID:      compID,
		GameVersion: gameVersion,
		Params:      data.TftParseParamsKey(compID).TftDetailParams,
	}
}

func overlayDetail(ctx context.Context, compID string, gameVersion string) (data.CompDetail, error) {
	if !overlayTft() {
		return fetchDetail(ctx, compID, gameVersion, data.DefaultSetID, false)
	}
	result, err := fetchTftDetail(ctx, overlayDetailRequest(compID, gameVersion))
	if err != nil {
		return data.CompDetail{}, err
	}
	return result.Detail, nil
}

func overlayEquips(ctx context.Context, compID string, gameVersion string) (data.CompEquipsPiece, error) {
	if !overlayTft() {
		return fetchEquips(ctx, compID, gameVersion, false)
	}
	result, err := fetchTftDetail(ctx, overlayDetailRequest(compID, gameVersion))
	if err != nil {
		return data.CompEquipsPiece{}, err
	}
	return result.Pieces.Equips, nil
}

func overlayHeroes(ctx context.Context, compID string, gameVersion string) (data.CompHeroesPiece, error) {
	if !overlayTft() {
		return fetchHeroes(ctx, compID, gameVersion, false)
	}
	result, err := fetchTftDetail(ctx, overlayDetailRequest(compID, gameVersion))
	if err != nil {
		return data.CompHeroesPiece{}, err
	}
	return result.Pieces.Heroes, nil
}

func overlayBuilds(ctx context.Context, compID string, gameVersion string) ([]data.BattleBuildGroup, error) {
	if !overlayTft() {
		return fetchBuilds(ctx, compID, gameVersion, false)
	}
	result, err := fetchTftDetail(ctx, overlayDetailRequest(compID, gameVersion))
	if err != nil {
		return nil, err
	}
	return result.Pieces.BattleBuilds, nil
}

func overlayPositionCells(ctx context.Context, compID string) (map[string]string, error) {
	result, err := fetchTftPosition(ctx, compID)
	if err != nil {
		return nil, err
	}
	return data.TftPositionCells(result), nil
}

var (
	logoMu     sync.RWMutex
	logoRaw    []byte
	logoBitmap *ui.Bitmap
)

func SetLogoAsset(raw []byte) {
	logoMu.Lock()
	logoRaw = raw
	logoBitmap = nil
	logoMu.Unlock()
}

func logoImage() *ui.Bitmap {
	logoMu.RLock()
	cached, raw := logoBitmap, logoRaw
	logoMu.RUnlock()
	if cached != nil {
		return cached
	}
	if len(raw) == 0 {
		return nil
	}
	bitmap, err := ui.DecodeBitmap(raw)
	if err != nil {
		return nil
	}
	logoMu.Lock()
	logoBitmap = bitmap
	logoMu.Unlock()
	return bitmap
}

type resource[T any] struct {
	value   *ui.Signal[*T]
	failure *ui.Signal[error]
	pending *ui.Signal[bool]
	fetch   func(ctx context.Context) (T, error)
}

func newResource[T any](fetch func(ctx context.Context) (T, error)) *resource[T] {
	r := &resource[T]{
		value:   ui.NewSignal[*T](nil),
		failure: ui.NewSignal[error](nil),
		pending: ui.NewSignal(true),
		fetch:   fetch,
	}
	r.start()
	return r
}

func (r *resource[T]) reload() {
	r.pending.Set(true)
	r.start()
}

func (r *resource[T]) start() {
	host := ui.Current()
	fetch := r.fetch
	go func() {
		value, err := fetch(context.Background())
		host.Post(func() {
			r.pending.Set(false)
			if err != nil {
				r.failure.Set(err)
				return
			}
			r.failure.Set(nil)
			r.value.Set(&value)
		})
	}()
}

func (r *resource[T]) loaded() *T {
	if r == nil {
		return nil
	}
	return r.value.Get()
}

func (r *resource[T]) failed() error {
	if r == nil {
		return nil
	}
	return r.failure.Get()
}

func (r *resource[T]) refreshing() bool {
	if r == nil {
		return false
	}
	return r.pending.Get()
}

type seasonBox struct {
	season *data.OfficialSeason
}

type liveKey struct {
	Source      app.OverlaySource
	Style       app.OverlayStyle
	Index       int
	Count       int
	CompID      string
	GameVersion string
	Name        string
	Loading     bool
}

type cardState struct {
	Key       liveKey
	Tab       app.OverlayTab
	Season    *data.OfficialSeason
	Detail    *data.CompDetail
	Failed    bool
	Equips    *data.CompEquipsPiece
	Heroes    *data.CompHeroesPiece
	Builds    *[]data.BattleBuildGroup
	Positions *map[string]string
}

func View() ui.Element {
	ov := app.Overlay()
	return ui.Box().Style(s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Transparent),
		s.Align(s.Start),
	)).Children(func() {
		ui.DynamicOn(ov.On().Get, func(on bool) {
			if !on {
				return
			}
			overlayLive(ov)
		})
	})
}

func currentComp(list []app.OverlayComp, index int) app.OverlayComp {
	if len(list) == 0 {
		return app.OverlayComp{}
	}
	if index < 0 {
		index = 0
	}
	if index > len(list)-1 {
		index = len(list) - 1
	}
	return list[index]
}

func overlayLive(ov *app.OverlayState) {
	rank := newResource(func(ctx context.Context) (data.CompRankResult, error) {
		return overlayRankResult(ctx)
	})
	season := newResource(func(ctx context.Context) (seasonBox, error) {
		loaded, err := overlaySeasonResult(ctx)
		return seasonBox{season: loaded}, err
	})
	comps := func() []app.OverlayComp {
		var rankList []app.OverlayComp
		if loaded := rank.loaded(); loaded != nil {
			rankList = overlay.RankList(loaded.Comps, loaded.GameVersion)
		}
		var favoriteList []app.OverlayComp
		if list := app.Favorites().Signal().Get(); list != nil {
			favoriteList = overlay.FavoriteList(list.Comps)
		}
		return overlay.Comps(ov.Source().Get(), rankList, favoriteList)
	}
	ui.WatchFunc(func() []app.OverlayComp {
		return comps()
	}, func(list []app.OverlayComp, _ []app.OverlayComp) {
		ov.SyncComps(list)
	}, app.SameOverlayComps)
	ui.DynamicOn(func() liveKey {
		list := comps()
		index := ov.Index().Get()
		item := currentComp(list, index)
		source := ov.Source().Get()
		return liveKey{
			Source:      source,
			Style:       ov.Style().Get(),
			Index:       index,
			Count:       len(list),
			CompID:      item.CompID,
			GameVersion: item.GameVersion,
			Name:        item.Name,
			Loading:     source == app.OverlaySourceRank && rank.refreshing(),
		}
	}, func(key liveKey) {
		overlayComp(ov, key, season)
	})
}

func overlayComp(ov *app.OverlayState, key liveKey, season *resource[seasonBox]) {
	var detail *resource[data.CompDetail]
	var equips *resource[data.CompEquipsPiece]
	var heroes *resource[data.CompHeroesPiece]
	var builds *resource[[]data.BattleBuildGroup]
	var position *resource[map[string]string]
	if key.Count > 0 {
		detail = newResource(func(ctx context.Context) (data.CompDetail, error) {
			return overlayDetail(ctx, key.CompID, key.GameVersion)
		})
	}
	if key.Count > 0 && overlayTft() {
		position = newResource(func(ctx context.Context) (map[string]string, error) {
			return overlayPositionCells(ctx, key.CompID)
		})
	}
	if key.Count > 0 && key.Style == app.OverlayStylePanel {
		equips = newResource(func(ctx context.Context) (data.CompEquipsPiece, error) {
			return overlayEquips(ctx, key.CompID, key.GameVersion)
		})
		heroes = newResource(func(ctx context.Context) (data.CompHeroesPiece, error) {
			return overlayHeroes(ctx, key.CompID, key.GameVersion)
		})
		builds = newResource(func(ctx context.Context) ([]data.BattleBuildGroup, error) {
			return overlayBuilds(ctx, key.CompID, key.GameVersion)
		})
	}
	ui.DynamicOn(func() cardState {
		state := cardState{
			Key:    key,
			Tab:    ov.Tab().Get(),
			Season: derefSeason(season.loaded()),
		}
		if detail != nil {
			state.Detail = detail.loaded()
			state.Failed = detail.failed() != nil
		}
		state.Equips = equips.loaded()
		state.Heroes = heroes.loaded()
		state.Builds = builds.loaded()
		state.Positions = position.loaded()
		return state
	}, func(state cardState) {
		renderCard(ov, state)
	})
}

func positionCells(state cardState) map[string]string {
	if state.Positions == nil {
		return nil
	}
	return *state.Positions
}

func derefSeason(box *seasonBox) *data.OfficialSeason {
	if box == nil {
		return nil
	}
	return box.season
}

func equipsOf(state cardState) []data.CompEquipStat {
	if state.Equips == nil {
		return nil
	}
	return state.Equips.Equips
}

func buildsOf(state cardState) []data.BattleBuildGroup {
	if state.Builds == nil {
		return nil
	}
	return *state.Builds
}

func heroTotal(detail *data.CompDetail) int {
	if detail == nil {
		return 0
	}
	return len(detail.Heroes)
}

func emptyText(source app.OverlaySource) string {
	if source == app.OverlaySourceFavorites {
		return textEmptyFav
	}
	return textEmptyRank
}

func tabLabel(tab app.OverlayTab) string {
	switch tab {
	case app.OverlayTabItems:
		return textTabItems
	case app.OverlayTabUnits:
		return textTabUnits
	case app.OverlayTabComps:
		return textTabComps
	case app.OverlayTabConditions:
		return textTabCond
	}
	return textTabQuick
}

func resolveTab(ov *app.OverlayState, want app.OverlayTab, tabs []app.OverlayTab) app.OverlayTab {
	for _, tab := range tabs {
		if tab == want {
			return want
		}
	}
	ui.Watch(func() bool {
		current := ov.Tab().Get()
		for _, tab := range tabs {
			if tab == current {
				return true
			}
		}
		return false
	}, func(ok bool, _ bool) {
		if !ok {
			ov.SetTab(app.OverlayTabQuick)
		}
	})
	return app.OverlayTabQuick
}

func equipRate(value *float64) string {
	if value == nil || math.IsNaN(*value) {
		return ""
	}
	rate := min(max(*value, 0), rateMax)
	return strconv.FormatFloat(math.Round(rate), 'f', 0, 64) + "%"
}
