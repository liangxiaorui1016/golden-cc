package data

import (
	"context"
	"errors"
	"testing"
)

func stubJccHooks(t *testing.T) {
	compRank, compDetail, compHeroes := platformCompRankJcc, platformCompDetailJcc, platformCompHeroesJcc
	compHexes, compEquips, compBuilds, compTrend := platformCompHexesJcc, platformCompEquipsJcc, platformCompBuildsJcc, platformCompTrendJcc
	compTrends := platformCompTrendsJcc
	heroStats, equipStats, traitStats, hexStats := platformHeroStatsJcc, platformEquipStatsJcc, platformTraitStatsJcc, platformHexStatsJcc
	explorer, lineups, season := platformExplorerJcc, platformLineupsJcc, platformSeasonJcc
	news, newsDetail := platformNewsJcc, platformNewsDetailJcc
	t.Cleanup(func() {
		platformCompRankJcc, platformCompDetailJcc, platformCompHeroesJcc = compRank, compDetail, compHeroes
		platformCompHexesJcc, platformCompEquipsJcc = compHexes, compEquips
		platformCompBuildsJcc, platformCompTrendJcc = compBuilds, compTrend
		platformCompTrendsJcc = compTrends
		platformHeroStatsJcc, platformEquipStatsJcc = heroStats, equipStats
		platformTraitStatsJcc, platformHexStatsJcc = traitStats, hexStats
		platformExplorerJcc, platformLineupsJcc, platformSeasonJcc = explorer, lineups, season
		platformNewsJcc, platformNewsDetailJcc = news, newsDetail
		SetPlatformSource(nil)
	})
}

func TestPlatformSignal(t *testing.T) {
	stubJccHooks(t)
	SetPlatformSource(nil)
	if got := CurrentPlatform(); got != PlatformJcc {
		t.Fatalf("默认平台应为金铲铲：%s", got)
	}
	SetPlatformSource(func() Platform { return PlatformTft })
	if got := CurrentPlatform(); got != PlatformTft {
		t.Fatalf("信号应切到云顶：%s", got)
	}
	SetPlatformSource(func() Platform { return Platform("unknown") })
	if got := CurrentPlatform(); got != PlatformJcc {
		t.Fatalf("未知信号应回落金铲铲：%s", got)
	}
	if got := ParsePlatformSignal("tft"); got != PlatformTft {
		t.Fatalf("解析错误：%s", got)
	}
	if got := ParsePlatformSignal("jcc"); got != PlatformJcc {
		t.Fatalf("解析错误：%s", got)
	}
	if got := ParsePlatformSignal(""); got != PlatformJcc {
		t.Fatalf("空串应回落金铲铲：%s", got)
	}
	SetPlatformSource(func() Platform { return PlatformJcc })
	if got := resolvePlatform(PlatformTft); got != PlatformTft {
		t.Fatalf("显式参数应覆盖信号：%s", got)
	}
	if got := resolvePlatform(""); got != PlatformJcc {
		t.Fatalf("无显式参数应取信号：%s", got)
	}
	query := PlatformQuery{}
	if got := query.setID(); got != DefaultSetID {
		t.Fatalf("默认 setId 错误：%d", got)
	}
	if got := (PlatformQuery{SetID: 21}).setID(); got != 21 {
		t.Fatalf("显式 setId 错误：%d", got)
	}
	window := PlatformQuery{Version: "16.24", Date: "2026-12-20"}.window()
	if window.Version != "16.24" || window.Date != "2026-12-20" {
		t.Fatalf("窗口映射错误：%+v", window)
	}
}

func TestPlatformCompRankRouting(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_rank", `{"result":0,"data":[`+tftRankRowA+`]}`)
	ctx := context.Background()

	SetPlatformSource(func() Platform { return PlatformTft })
	tftResult, err := PlatformCompRank(ctx, PlatformQuery{Date: "2026-12-20"})
	if err != nil {
		t.Fatalf("云顶阵容排行失败：%v", err)
	}
	if tftResult.Platform != string(PlatformTft) || tftResult.Version != "16.24" ||
		tftResult.MinSampleSize != 10 || tftResult.Total != 1 {
		t.Fatalf("云顶排行字段错误：%+v", tftResult)
	}
	if tftResult.Comps[0].Title != "烬 · 运营" || tftResult.Comps[0].Params != "100593,100602,100639|10516,2|100602|10560,2" {
		t.Fatalf("云顶排行阵容错误：%+v", tftResult.Comps[0])
	}

	platformCompRankJcc = func(ctx context.Context, setId int, force bool) (CompRankResult, error) {
		if setId != 19 {
			t.Fatalf("金铲铲 setId 错误：%d", setId)
		}
		return CompRankResult{
			SetID:       setId,
			GameVersion: "19.19.4",
			Comps: []CompSummary{{
				CompID:       "90001",
				Name:         "琴女17",
				Heroes:       []HeroRef{{ID: "7559", HeroName: "娑娜"}},
				Traits:       []TraitRef{{ID: "507", Name: "K/DA"}},
				Equips:       []EquipRef{},
				Top4Rate:     Num(55.5),
				SampleCount:  Num(1200),
				AvgPlacement: Num(4.35),
				DataMode:     "jcc",
			}},
		}, nil
	}
	jccResult, err := PlatformCompRank(ctx, PlatformQuery{Platform: PlatformJcc})
	if err != nil {
		t.Fatalf("金铲铲阵容排行失败：%v", err)
	}
	if jccResult.Platform != string(PlatformJcc) || jccResult.SetID != 19 ||
		jccResult.GameVersion != "19.19.4" || jccResult.Total != 1 {
		t.Fatalf("金铲铲排行字段错误：%+v", jccResult)
	}
	comp := jccResult.Comps[0]
	if string(comp.CompID) != "90001" || comp.Title != "琴女17" || comp.Name != "琴女17" ||
		comp.Params != "90001" || comp.SampleCount.Float() != 1200 || comp.DataMode != "jcc" {
		t.Fatalf("金铲铲排行转换错误：%+v", comp)
	}
	if comp.AvgRankDelta.Valid || comp.Score.Valid {
		t.Fatalf("金铲铲不应带云顶专属指标：%+v", comp)
	}
	platformCompRankJcc = func(ctx context.Context, setId int, force bool) (CompRankResult, error) {
		return CompRankResult{}, errors.New("金铲铲上游失败")
	}
	if _, err := PlatformCompRank(ctx, PlatformQuery{Platform: PlatformJcc}); err == nil ||
		err.Error() != "金铲铲上游失败" {
		t.Fatalf("金铲铲错误应原样透传：%v", err)
	}
}

func TestPlatformStatsRouting(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setAlias("tft_hero_rank", `{"result":0,"data":[{"avg_rank":"4.061","unit_id":"100593","unit_rate":"0.383","unit_s":"1000","top4_cnt":"600","top1_cnt":"150"}]}`)
	stub.setAlias("tft_equip_rank", `{"result":0,"data":[{"avg_rank":"3.5","item_id":"DA_Deathblade","build_rate":"0.5","build_s":"1000","top4_cnt":"600","top1_cnt":"200"}]}`)
	stub.setAlias("tft_trait_rank", `{"result":0,"data":[{"avg_rank":"3.0","trait_id":"10516,2","trait_rate":"0.4","trait_s":"1000","top4_cnt":"600","top1_cnt":"150"}]}`)
	stub.setAlias("tft_match_overview", `{"result":0,"data":[{"total_games":"100","top4_cnt":"60","top1_cnt":"10","avg_rank":"4.0","avg_level":"8.0"}]}`)
	ctx := context.Background()

	SetPlatformSource(func() Platform { return PlatformTft })
	heroes, err := PlatformHeroStats(ctx, PlatformQuery{Date: "2026-12-20"})
	if err != nil || len(heroes) != 1 || heroes[0].Name != "加里奥" || heroes[0].Top4Rate.Float() != 60 {
		t.Fatalf("云顶英雄榜失败：%v %+v", err, heroes)
	}
	equips, err := PlatformEquipStats(ctx, PlatformQuery{Date: "2026-12-20"})
	if err != nil || len(equips) != 1 || equips[0].Name != "死亡之刃" || equips[0].TopRate.Float() != 20 {
		t.Fatalf("云顶装备榜失败：%v %+v", err, equips)
	}
	traits, err := PlatformTraitStats(ctx, PlatformQuery{Date: "2026-12-20"})
	if err != nil || len(traits) != 1 || traits[0].Name != "爵士乐" || traits[0].Top4Rate.Float() != 60 {
		t.Fatalf("云顶羁绊榜失败：%v %+v", err, traits)
	}
	hexRows, err := PlatformHexStats(ctx, PlatformQuery{Date: "2026-12-20"})
	if err != nil {
		t.Fatalf("云顶海克斯榜无缓存时应返回空列表：%v", err)
	}
	if len(hexRows) != 0 {
		t.Fatalf("云顶海克斯榜无缓存时应为空：%+v", hexRows)
	}
	overview, err := PlatformOverview(ctx, PlatformQuery{Date: "2026-12-20"})
	if err != nil || overview.Overview.TotalGames != 100 || overview.Overview.Top4Rate.Float() != 60 {
		t.Fatalf("云顶概览失败：%v %+v", err, overview.Overview)
	}

	platformHeroStatsJcc = func(ctx context.Context, setId int) ([]HeroStatsRow, error) {
		return []HeroStatsRow{{HeroID: "7559", Name: "娑娜", RowMetrics: RowMetrics{SampleCount: Num(500)}}}, nil
	}
	platformEquipStatsJcc = func(ctx context.Context, setId int) ([]EquipStatsRow, error) {
		return []EquipStatsRow{{EquipID: "1001", Name: "无尽之刃"}}, nil
	}
	platformTraitStatsJcc = func(ctx context.Context, setId int) ([]TraitStatsRow, error) {
		return []TraitStatsRow{{TraitID: "507", Name: "K/DA"}}, nil
	}
	platformHexStatsJcc = func(ctx context.Context, setId int) ([]HexStatsRow, error) {
		return []HexStatsRow{{HexID: "900", Name: "泰坦"}}, nil
	}
	jccHeroes, err := PlatformHeroStats(ctx, PlatformQuery{Platform: PlatformJcc})
	if err != nil || len(jccHeroes) != 1 || jccHeroes[0].Name != "娑娜" {
		t.Fatalf("金铲铲英雄榜路由错误：%v %+v", err, jccHeroes)
	}
	jccEquips, err := PlatformEquipStats(ctx, PlatformQuery{Platform: PlatformJcc})
	if err != nil || len(jccEquips) != 1 || jccEquips[0].Name != "无尽之刃" {
		t.Fatalf("金铲铲装备榜路由错误：%v %+v", err, jccEquips)
	}
	jccTraits, err := PlatformTraitStats(ctx, PlatformQuery{Platform: PlatformJcc})
	if err != nil || len(jccTraits) != 1 || jccTraits[0].Name != "K/DA" {
		t.Fatalf("金铲铲羁绊榜路由错误：%v %+v", err, jccTraits)
	}
	jccHexes, err := PlatformHexStats(ctx, PlatformQuery{Platform: PlatformJcc})
	if err != nil || len(jccHexes) != 1 || jccHexes[0].Name != "泰坦" {
		t.Fatalf("金铲铲海克斯榜路由错误：%v %+v", err, jccHexes)
	}
	if _, err := PlatformOverview(ctx, PlatformQuery{Platform: PlatformJcc}); err == nil ||
		err.Error() != "金铲铲暂无对局概览数据" {
		t.Fatalf("金铲铲概览应明确不支持：%v", err)
	}
}

func TestPlatformDetailRouting(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_all_detail", tftDetailEnvelope)
	ctx := context.Background()
	params := TftDetailParams{Champions: "100593,100602", MainTraits: "10516,2", Carry: "100602", Minors: "10560,2"}

	SetPlatformSource(func() Platform { return PlatformTft })
	tftDetail, err := PlatformCompDetail(ctx, PlatformQuery{}, PlatformDetailRequest{Params: params})
	if err != nil {
		t.Fatalf("云顶阵容详情失败：%v", err)
	}
	if !tftDetail.Found || tftDetail.Detail.Name != "爵士乐 烬" || len(tftDetail.Pieces.Equips.Equips) != 2 ||
		len(tftDetail.Pieces.BattleBuilds) != 1 || tftDetail.CompID != FlexID(tftDetail.Params) {
		t.Fatalf("云顶阵容详情内容错误：%+v", tftDetail)
	}

	calls := 0
	platformCompDetailJcc = func(ctx context.Context, compID string, gameVersion string, setId int, force bool) (CompDetail, error) {
		calls++
		if compID != "90001" {
			t.Fatalf("金铲铲详情入参错误：%s", compID)
		}
		return CompDetail{CompSummary: CompSummary{CompID: "90001", Name: "琴女17", DataMode: "jcc"}, Desc: "说明"}, nil
	}
	platformCompHeroesJcc = func(ctx context.Context, compID string, gameVersion string, force bool) (CompHeroesPiece, error) {
		return CompHeroesPiece{CompID: "90001", Heroes: []CompHeroStat{{HeroRef: HeroRef{ID: "7559", HeroName: "娑娜"}}}}, nil
	}
	platformCompHexesJcc = func(ctx context.Context, compID string, gameVersion string, force bool) (CompHexesPiece, error) {
		return CompHexesPiece{CompID: "90001", Hexes: []CompHexStat{{HexID: "900", Name: "泰坦"}}}, nil
	}
	platformCompEquipsJcc = func(ctx context.Context, compID string, gameVersion string, force bool) (CompEquipsPiece, error) {
		return CompEquipsPiece{CompID: "90001", Equips: []CompEquipStat{{EquipID: "1001", Name: "无尽之刃"}}}, nil
	}
	platformCompBuildsJcc = func(ctx context.Context, compID string, gameVersion string, force bool) ([]BattleBuildGroup, error) {
		return []BattleBuildGroup{{PeopleNum: 8}}, nil
	}
	platformCompTrendJcc = func(ctx context.Context, compID string, force bool) (CompTrendPiece, error) {
		return CompTrendPiece{CompID: "90001", Trend: []TrendPoint{{Date: "2026-12-20"}}}, nil
	}
	jccDetail, err := PlatformCompDetail(ctx, PlatformQuery{Platform: PlatformJcc, SetID: 21}, PlatformDetailRequest{
		CompID:      "90001",
		GameVersion: "19.19.4",
	})
	if err != nil {
		t.Fatalf("金铲铲阵容详情失败：%v", err)
	}
	if calls != 1 {
		t.Fatalf("金铲铲详情应只取一次：%d", calls)
	}
	if stub.lastProxyParams("tft_lineup_all_detail")["mc_champion_id"] != "100602" {
		t.Fatalf("云顶详情参数不应被金铲铲分支覆盖：%v", stub.lastProxyParams("tft_lineup_all_detail"))
	}
	if !jccDetail.Found || jccDetail.Detail.Name != "琴女17" || string(jccDetail.CompID) != "90001" ||
		len(jccDetail.Pieces.Heroes.Heroes) != 1 || len(jccDetail.Pieces.Hexes.Hexes) != 1 ||
		len(jccDetail.Pieces.Equips.Equips) != 1 || len(jccDetail.Pieces.BattleBuilds) != 1 ||
		len(jccDetail.Pieces.Trend.Trend) != 1 {
		t.Fatalf("金铲铲详情内容错误：%+v", jccDetail)
	}
	platformCompTrendJcc = func(ctx context.Context, compID string, force bool) (CompTrendPiece, error) {
		return CompTrendPiece{}, errors.New("趋势失败")
	}
	if _, err := PlatformCompDetail(ctx, PlatformQuery{Platform: PlatformJcc}, PlatformDetailRequest{CompID: "90001"}); err == nil ||
		err.Error() != "趋势失败" {
		t.Fatalf("金铲铲分片错误应透传：%v", err)
	}
}

func TestPlatformExplorerRouting(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_rank", `{"result":0,"data":[`+tftRankRowA+`]}`)
	ctx := context.Background()
	SetPlatformSource(func() Platform { return PlatformTft })
	selection := ExplorerSelection{Heroes: []ExplorerTarget{{ID: "100593", Name: "加里奥"}}}
	tftExplorer, err := PlatformExplorer(ctx, PlatformQuery{Date: "2026-12-20"}, selection)
	if err != nil {
		t.Fatalf("云顶检索失败：%v", err)
	}
	if tftExplorer.GameVersion != "16.24" || len(tftExplorer.Comps) != 1 || tftExplorer.Overview == nil {
		t.Fatalf("云顶检索字段错误：%+v", tftExplorer)
	}
	if tftExplorer.Comps[0].Name != "烬 · 运营" || tftExplorer.Comps[0].DataMode != "tft" {
		t.Fatalf("云顶检索阵容转换错误：%+v", tftExplorer.Comps[0])
	}
	if got := stub.lastProxyParams("tft_lineup_rank")["filterOptions"]; got != `[{"type":"hero","key":"100593"}]` {
		t.Fatalf("云顶检索筛选参数错误：%q", got)
	}
	platformExplorerJcc = func(ctx context.Context, selection ExplorerSelection) (ExplorerResult, error) {
		return ExplorerResult{SetID: 19, GameVersion: "19.19.4", Comps: []CompSummary{{CompID: "90001", Name: "琴女17"}}}, nil
	}
	jccExplorer, err := PlatformExplorer(ctx, PlatformQuery{Platform: PlatformJcc}, selection)
	if err != nil || jccExplorer.SetID != 19 || len(jccExplorer.Comps) != 1 || jccExplorer.Comps[0].Name != "琴女17" {
		t.Fatalf("金铲铲检索路由错误：%v %+v", err, jccExplorer)
	}
}

func TestPlatformLineupAndSeasonRouting(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setFile("/lineup", `{"lineup_list":[
{"id":"10","detail":{"line_name":"【爵士95】","shareCode":"sc-1"},"lineupauthor_data":{"name":"作者A"}},
{"id":"11","detail":{"line_name":"【护卫95】"}}]}`)
	ctx := context.Background()
	SetPlatformSource(func() Platform { return PlatformTft })

	lineups, err := PlatformOfficialLineups(ctx, "")
	if err != nil {
		t.Fatalf("云顶官方阵容失败：%v", err)
	}
	if len(lineups.Items) != 2 || lineups.Items[0].Name != "【爵士95】" || lineups.Items[1].Name != "【护卫95】" {
		t.Fatalf("云顶官方阵容内容错误：%+v", lineups.Items)
	}
	found, err := PlatformOfficialLineup(ctx, "", "10")
	if err != nil || found == nil || found.Name != "【爵士95】" {
		t.Fatalf("云顶官方阵容详情失败：%v %v", found, err)
	}
	if missing, err := PlatformOfficialLineup(ctx, "", "99"); err != nil || missing != nil {
		t.Fatalf("云顶未知阵容应为空：%v %v", missing, err)
	}

	platformLineupsJcc = func(ctx context.Context) (LineupResult, error) {
		return LineupResult{URL: "https://jcc", Items: []OfficialLineup{{ID: "77", Name: "金铲铲阵容", ShareCode: "jcc-1"}}}, nil
	}
	jccLineups, err := PlatformOfficialLineups(ctx, PlatformJcc)
	if err != nil || len(jccLineups.Items) != 1 || jccLineups.Items[0].Name != "金铲铲阵容" {
		t.Fatalf("金铲铲官方阵容路由错误：%v %+v", err, jccLineups)
	}
	jccFound, err := PlatformOfficialLineup(ctx, PlatformJcc, "77")
	if err != nil || jccFound == nil || jccFound.ShareCode != "jcc-1" {
		t.Fatalf("金铲铲官方阵容详情路由错误：%v %v", jccFound, err)
	}
	if jccMissing, err := PlatformOfficialLineup(ctx, PlatformJcc, "78"); err != nil || jccMissing != nil {
		t.Fatalf("金铲铲未知阵容应为空：%v %v", jccMissing, err)
	}

	tftSeason, err := PlatformSeason(ctx, PlatformQuery{})
	if err != nil {
		t.Fatalf("云顶赛季路由失败：%v", err)
	}
	if tftSeason.Mode != "tft" || tftSeason.SeasonName != "音乐赛季" {
		t.Fatalf("云顶赛季内容错误：%+v", tftSeason)
	}
	platformSeasonJcc = func(ctx context.Context, force bool) (*OfficialSeason, error) {
		return &OfficialSeason{Mode: "19", Season: "S20", SeasonName: "金铲铲赛季"}, nil
	}
	jccSeason, err := PlatformSeason(ctx, PlatformQuery{Platform: PlatformJcc})
	if err != nil || jccSeason.Mode != "19" || jccSeason.SeasonName != "金铲铲赛季" {
		t.Fatalf("金铲铲赛季路由错误：%v %+v", err, jccSeason)
	}
}

func TestPlatformNewsRouting(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setFile("/newslist", `{"data":{"total":1,"items":[{"iDocID":"1001","sTitle":"云顶公告"}]}}`)
	stub.setFile("/newsdetail", `{"data":{"sTitle":"云顶公告","sContent":"<p>正文</p>"}}`)
	ctx := context.Background()
	SetPlatformSource(func() Platform { return PlatformTft })
	list, err := PlatformNews(ctx, "", 0, 20)
	if err != nil || len(list.Items) != 1 || list.Items[0].Title != "云顶公告" {
		t.Fatalf("云顶公告路由失败：%v %+v", err, list)
	}
	detail, err := PlatformNewsDetail(ctx, "", "1001")
	if err != nil || detail.Title != "云顶公告" || detail.Text == "" {
		t.Fatalf("云顶公告详情路由失败：%v %+v", err, detail)
	}
	platformNewsJcc = func(ctx context.Context, start int, limit int) (OfficialNewsResult, error) {
		return OfficialNewsResult{Start: start, Limit: limit, Items: []OfficialNewsItem{{ID: "283", Title: "金铲铲公告"}}}, nil
	}
	platformNewsDetailJcc = func(ctx context.Context, docID string) (OfficialNewsDetail, error) {
		return OfficialNewsDetail{ID: docID, Title: "金铲铲公告详情", Text: "正文"}, nil
	}
	jccList, err := PlatformNews(ctx, PlatformJcc, 1, 5)
	if err != nil || len(jccList.Items) != 1 || jccList.Items[0].Title != "金铲铲公告" {
		t.Fatalf("金铲铲公告路由错误：%v %+v", err, jccList)
	}
	jccDetail, err := PlatformNewsDetail(ctx, PlatformJcc, "283")
	if err != nil || jccDetail.Title != "金铲铲公告详情" || jccDetail.ID != "283" {
		t.Fatalf("金铲铲公告详情路由错误：%v %+v", err, jccDetail)
	}
}

func TestPlatformCompPositionRouting(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_position", tftPositionEnvelope)
	ctx := context.Background()
	params := "100593,100602|10516,2|100602|10560,2"

	SetPlatformSource(func() Platform { return PlatformJcc })
	empty, err := PlatformCompPosition(ctx, PlatformQuery{}, params)
	if err != nil {
		t.Fatalf("金铲铲站位不该报错：%v", err)
	}
	if len(empty.Positions) != 0 || len(empty.FinalPositions) != 0 || len(empty.Excessive) != 0 {
		t.Fatalf("金铲铲没有站位接口：%+v", empty)
	}
	if calls := stub.proxyParams("tft_lineup_position"); len(calls) != 0 {
		t.Fatalf("金铲铲不该请求站位接口：%v", calls)
	}

	SetPlatformSource(func() Platform { return PlatformTft })
	result, err := PlatformCompPosition(ctx, PlatformQuery{}, params)
	if err != nil {
		t.Fatalf("云顶站位失败：%v", err)
	}
	if calls := stub.proxyParams("tft_lineup_position"); len(calls) != 1 {
		t.Fatalf("云顶应请求一次站位接口：%v", calls)
	}
	if got := stub.lastProxyParams("tft_lineup_position")["time_type"]; got != "d_grouping_v3" {
		t.Fatalf("站位查询参数错误：%q", got)
	}
	cells := TftPositionCells(result)
	if len(cells) != 3 || cells["100593"] != "2,5" || cells["100639"] != "3,7" || cells["100611"] != "2,2" {
		t.Fatalf("站位坐标分配错误：%v", cells)
	}
}

func TestPlatformCompTrendsRouting(t *testing.T) {
	stubJccHooks(t)
	stub := newTftStub(t)
	days := tftTrendRisingDays()
	tftTrendStubDays(t, stub, days)
	ctx := context.Background()

	SetPlatformSource(func() Platform { return PlatformTft })
	tftResult, err := PlatformCompTrends(ctx, PlatformQuery{Date: "2026-12-20"})
	if err != nil {
		t.Fatalf("云顶阵容趋势失败：%v", err)
	}
	if len(tftResult.Comps) != 1 || len(tftResult.Comps[0].Points) != 7 {
		t.Fatalf("云顶趋势点数错误：%+v", tftResult)
	}
	if calls := len(stub.proxyParams("tft_lineup_rank")); calls != 7 {
		t.Fatalf("云顶趋势应逐日请求 7 次，实际 %d", calls)
	}

	platformCompTrendsJcc = func(ctx context.Context, setId int, force bool) (CompTrendsResult, error) {
		if setId != 21 || !force {
			t.Fatalf("金铲铲趋势参数错误：setId=%d force=%v", setId, force)
		}
		return CompTrendsResult{
			SetID:       setId,
			GameVersion: "19.19.4",
			Comps:       []CompTrend{{Comp: CompSummary{CompID: "90001", Name: "琴女17"}}},
		}, nil
	}
	jccResult, err := PlatformCompTrends(ctx, PlatformQuery{Platform: PlatformJcc, SetID: 21, Force: true})
	if err != nil {
		t.Fatalf("金铲铲阵容趋势失败：%v", err)
	}
	if jccResult.SetID != 21 || jccResult.GameVersion != "19.19.4" ||
		len(jccResult.Comps) != 1 || jccResult.Comps[0].Comp.Name != "琴女17" {
		t.Fatalf("金铲铲趋势内容错误：%+v", jccResult)
	}
	platformCompTrendsJcc = func(ctx context.Context, setId int, force bool) (CompTrendsResult, error) {
		return CompTrendsResult{}, errors.New("金铲铲趋势失败")
	}
	if _, err := PlatformCompTrends(ctx, PlatformQuery{Platform: PlatformJcc}); err == nil ||
		err.Error() != "金铲铲趋势失败" {
		t.Fatalf("金铲铲错误应原样透传：%v", err)
	}
}
