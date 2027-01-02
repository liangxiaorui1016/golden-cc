package data

import (
	"context"
	"errors"
	"time"
)

type Platform string

const (
	PlatformJcc Platform = "jcc"
	PlatformTft Platform = "tft"
)

var (
	platformSource        func() Platform
	platformCompRankJcc   = FetchCompRank
	platformCompDetailJcc = FetchCompDetail
	platformCompHeroesJcc = FetchCompHeroes
	platformCompHexesJcc  = FetchCompHexes
	platformCompEquipsJcc = FetchCompEquips
	platformCompBuildsJcc = FetchCompBattleBuilds
	platformCompTrendJcc  = FetchCompTrend
	platformCompTrendsJcc = FetchCompTrends
	platformHeroStatsJcc  = FetchHeroStats
	platformEquipStatsJcc = FetchEquipStats
	platformTraitStatsJcc = FetchTraitStats
	platformHexStatsJcc   = FetchHexStats
	platformExplorerJcc   = FetchExplorer
	platformLineupsJcc    = LoadOfficialLineups
	platformSeasonJcc     = LoadOfficialSeason
	platformNewsJcc       = FetchOfficialNews
	platformNewsDetailJcc = FetchOfficialNewsDetail
)

func SetPlatformSource(fn func() Platform) {
	platformSource = fn
}

func ParsePlatformSignal(raw string) Platform {
	if raw == string(PlatformTft) {
		return PlatformTft
	}
	return PlatformJcc
}

func CurrentPlatform() Platform {
	if platformSource == nil {
		return PlatformJcc
	}
	return ParsePlatformSignal(string(platformSource()))
}

func resolvePlatform(explicit Platform) Platform {
	if explicit != "" {
		return ParsePlatformSignal(string(explicit))
	}
	return CurrentPlatform()
}

type PlatformQuery struct {
	Platform      Platform
	SetID         int
	Force         bool
	Version       string
	Date          string
	Limit         int
	MinSampleSize int
}

func (q PlatformQuery) resolved() Platform {
	return resolvePlatform(q.Platform)
}

func (q PlatformQuery) setID() int {
	if q.SetID <= 0 {
		return DefaultSetID
	}
	return q.SetID
}

func (q PlatformQuery) window() TftWindowOptions {
	return TftWindowOptions{Version: q.Version, Date: q.Date}
}

type PlatformCompRankResult struct {
	Platform      string           `json:"platform"`
	Version       string           `json:"version"`
	Date          string           `json:"date"`
	StartDate     string           `json:"startDate"`
	EndDate       string           `json:"endDate"`
	Note          *string          `json:"note"`
	GameVersion   string           `json:"gameVersion"`
	SetID         int              `json:"setId"`
	MinSampleSize int              `json:"minSampleSize"`
	Total         int              `json:"total"`
	Comps         []TftCompSummary `json:"comps"`
}

func tftCompSummaryOfJcc(comp CompSummary) TftCompSummary {
	title := comp.Name
	if title == "" {
		title = string(comp.CompID)
	}
	return TftCompSummary{
		CompSummary: comp,
		Title:       title,
		Params:      string(comp.CompID),
	}
}

func PlatformCompRank(ctx context.Context, query PlatformQuery) (PlatformCompRankResult, error) {
	if query.resolved() == PlatformTft {
		result, err := TftCompRank(ctx, TftCompRankOptions{
			TftWindowOptions: query.window(),
			Limit:            query.Limit,
			MinSampleSize:    query.MinSampleSize,
		})
		if err != nil {
			return PlatformCompRankResult{}, err
		}
		return PlatformCompRankResult{
			Platform:      string(PlatformTft),
			Version:       result.Version,
			Date:          result.Date,
			StartDate:     result.StartDate,
			EndDate:       result.EndDate,
			Note:          result.Note,
			MinSampleSize: result.MinSampleSize,
			Total:         result.Total,
			Comps:         result.Comps,
		}, nil
	}
	result, err := platformCompRankJcc(ctx, query.setID(), query.Force)
	if err != nil {
		return PlatformCompRankResult{}, err
	}
	comps := make([]TftCompSummary, 0, len(result.Comps))
	for _, comp := range result.Comps {
		comps = append(comps, tftCompSummaryOfJcc(comp))
	}
	return PlatformCompRankResult{
		Platform:    string(PlatformJcc),
		GameVersion: result.GameVersion,
		SetID:       result.SetID,
		Total:       len(comps),
		Comps:       comps,
	}, nil
}

type PlatformDetailRequest struct {
	CompID      string
	GameVersion string
	Params      TftDetailParams
}

type PlatformPieces struct {
	Heroes       CompHeroesPiece    `json:"heroes"`
	Hexes        CompHexesPiece     `json:"hexes"`
	Equips       CompEquipsPiece    `json:"equips"`
	BattleBuilds []BattleBuildGroup `json:"battle-builds"`
	Trend        CompTrendPiece     `json:"trend"`
}

type PlatformCompDetailResult struct {
	CompID FlexID         `json:"compId"`
	Params string         `json:"params"`
	Found  bool           `json:"found"`
	Detail CompDetail     `json:"detail"`
	Pieces PlatformPieces `json:"pieces"`
}

func PlatformCompDetail(ctx context.Context, query PlatformQuery, request PlatformDetailRequest) (PlatformCompDetailResult, error) {
	if query.resolved() == PlatformTft {
		result, err := TftCompDetail(withTftBurst(ctx), TftDetailRequestOf(request.Params))
		if err != nil {
			return PlatformCompDetailResult{}, err
		}
		return PlatformCompDetailResult{
			CompID: FlexID(result.Params),
			Params: result.Params,
			Found:  result.Found,
			Detail: result.Detail,
			Pieces: PlatformPieces{
				Heroes:       result.Pieces.Heroes,
				Hexes:        result.Pieces.Hexes,
				Equips:       result.Pieces.Equips,
				BattleBuilds: result.Pieces.BattleBuilds,
				Trend:        result.Pieces.Trend,
			},
		}, nil
	}
	detail, err := platformCompDetailJcc(ctx, request.CompID, request.GameVersion, query.setID(), query.Force)
	if err != nil {
		return PlatformCompDetailResult{}, err
	}
	heroes, err := platformCompHeroesJcc(ctx, request.CompID, request.GameVersion, query.Force)
	if err != nil {
		return PlatformCompDetailResult{}, err
	}
	hexes, err := platformCompHexesJcc(ctx, request.CompID, request.GameVersion, query.Force)
	if err != nil {
		return PlatformCompDetailResult{}, err
	}
	equips, err := platformCompEquipsJcc(ctx, request.CompID, request.GameVersion, query.Force)
	if err != nil {
		return PlatformCompDetailResult{}, err
	}
	builds, err := platformCompBuildsJcc(ctx, request.CompID, request.GameVersion, query.Force)
	if err != nil {
		return PlatformCompDetailResult{}, err
	}
	trend, err := platformCompTrendJcc(ctx, request.CompID, query.Force)
	if err != nil {
		return PlatformCompDetailResult{}, err
	}
	return PlatformCompDetailResult{
		CompID: detail.CompID,
		Params: string(detail.CompID),
		Found:  true,
		Detail: detail,
		Pieces: PlatformPieces{
			Heroes:       heroes,
			Hexes:        hexes,
			Equips:       equips,
			BattleBuilds: builds,
			Trend:        trend,
		},
	}, nil
}

func PlatformCompPosition(ctx context.Context, query PlatformQuery, params string) (TftCompPositionResult, error) {
	if query.resolved() != PlatformTft {
		return TftCompPositionResult{}, nil
	}
	return TftCompPosition(withTftBurst(ctx), TftDetailRequestOf(TftParseParamsKey(params).TftDetailParams))
}

func PlatformCompTrends(ctx context.Context, query PlatformQuery) (CompTrendsResult, error) {
	if query.resolved() == PlatformTft {
		return TftCompTrends(ctx, TftCompTrendsOptions{
			TftWindowOptions: query.window(),
			Force:            query.Force,
		})
	}
	return platformCompTrendsJcc(ctx, query.setID(), query.Force)
}

func PlatformHeroStats(ctx context.Context, query PlatformQuery) ([]HeroStatsRow, error) {
	if query.resolved() == PlatformTft {
		return TftHeroStats(ctx, query.window())
	}
	return platformHeroStatsJcc(ctx, query.setID())
}

func PlatformEquipStats(ctx context.Context, query PlatformQuery) ([]EquipStatsRow, error) {
	if query.resolved() == PlatformTft {
		return TftEquipStats(ctx, query.window())
	}
	return platformEquipStatsJcc(ctx, query.setID())
}

func PlatformTraitStats(ctx context.Context, query PlatformQuery) ([]TraitStatsRow, error) {
	if query.resolved() == PlatformTft {
		return TftTraitStats(ctx, query.window())
	}
	return platformTraitStatsJcc(ctx, query.setID())
}

func PlatformHexStats(ctx context.Context, query PlatformQuery) ([]HexStatsRow, error) {
	if query.resolved() == PlatformTft {
		return TftAugmentCache(), nil
	}
	return platformHexStatsJcc(ctx, query.setID())
}

func PlatformOverview(ctx context.Context, query PlatformQuery) (TftOverviewResult, error) {
	if query.resolved() != PlatformTft {
		return TftOverviewResult{}, errors.New("金铲铲暂无对局概览数据")
	}
	return TftOverview(ctx, query.window())
}

func PlatformExplorer(ctx context.Context, query PlatformQuery, selection ExplorerSelection) (ExplorerResult, error) {
	if query.resolved() == PlatformTft {
		result, err := TftExplorer(ctx, selection, query.window())
		if err != nil {
			return ExplorerResult{}, err
		}
		comps := make([]CompSummary, 0, len(result.Comps))
		for _, comp := range result.Comps {
			comps = append(comps, comp.CompSummary)
		}
		return ExplorerResult{
			SetID:       result.SetID,
			GameVersion: result.GameVersion,
			Overview:    result.Overview,
			Comps:       comps,
		}, nil
	}
	return platformExplorerJcc(ctx, selection)
}

func PlatformOfficialLineups(ctx context.Context, explicit Platform) (LineupResult, error) {
	if resolvePlatform(explicit) == PlatformTft {
		return TftOfficialLineups(ctx)
	}
	return platformLineupsJcc(ctx)
}

func PlatformOfficialLineup(ctx context.Context, explicit Platform, lineupID string) (*OfficialLineup, error) {
	if resolvePlatform(explicit) == PlatformTft {
		return TftOfficialLineup(ctx, lineupID)
	}
	result, err := platformLineupsJcc(ctx)
	if err != nil {
		return nil, err
	}
	id := jsString(lineupID)
	for i := range result.Items {
		if string(result.Items[i].ID) == id {
			lineup := result.Items[i]
			return &lineup, nil
		}
	}
	return nil, nil
}

func PlatformSeason(ctx context.Context, query PlatformQuery) (*OfficialSeason, error) {
	if query.resolved() == PlatformTft {
		result, err := TftSeason(ctx, query.Force)
		if err != nil {
			return nil, err
		}
		return &result.OfficialSeason, nil
	}
	return platformSeasonJcc(ctx, query.Force)
}

func PlatformNews(ctx context.Context, explicit Platform, start int, limit int) (OfficialNewsResult, error) {
	if resolvePlatform(explicit) == PlatformTft {
		return TftNewsList(ctx, start, limit)
	}
	return platformNewsJcc(ctx, start, limit)
}

func PlatformNewsDetail(ctx context.Context, explicit Platform, docID string) (OfficialNewsDetail, error) {
	if resolvePlatform(explicit) == PlatformTft {
		return TftNewsDetail(ctx, docID)
	}
	return platformNewsDetailJcc(ctx, docID)
}

func SetTftMinInterval(d time.Duration) {
	tftMinInterval = d
}

func PlatformSeasonEntryOf(season *OfficialSeason, kind SeasonKind, id any) OfficialSeasonEntry {
	if season == nil || CurrentPlatform() != PlatformTft {
		return nil
	}
	return TftSeasonEntry(season, kind, id)
}
