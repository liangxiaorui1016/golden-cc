package data

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

func tftAnyList(value any) []any {
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	return items
}

func tftSplitPart(value string, index int) any {
	parts := strings.Split(value, ",")
	if index < len(parts) {
		return parts[index]
	}
	return nil
}

type TftCompSummary struct {
	CompSummary
	Title        string `json:"title"`
	Tag          string `json:"tag"`
	Params       string `json:"params"`
	AvgRankDelta Number `json:"avgRankDelta,omitempty"`
	FinalLevel   Number `json:"finalLevel,omitempty"`
	Total        Number `json:"total,omitempty"`
	Score        Number `json:"score,omitempty"`
}

type TftCompRankResult struct {
	Version       string           `json:"version"`
	Date          string           `json:"date"`
	StartDate     string           `json:"startDate"`
	EndDate       string           `json:"endDate"`
	Note          *string          `json:"note"`
	MinSampleSize int              `json:"minSampleSize"`
	Total         int              `json:"total"`
	Comps         []TftCompSummary `json:"comps"`
}

type TftCompRankOptions struct {
	TftWindowOptions
	Limit         int
	MinSampleSize int
}

func tftCompSummaryOf(index *tftStaticIndex, row map[string]any) TftCompSummary {
	lineup := tftRecord(row["lineup"])
	sample, hasSample := tftIntValue(row["comp_s"])
	carry := jsString(lineup["main_c_chess_id"])
	assist := jsString(row["assist_chess_id"])
	secondAssist := jsString(row["second_assist_chess_id"])
	params := tftBuildDetailParams(row["champion_content_id_num"], row["main_traits_num"], row["minor_traits_num"], row["mc_champion_id_num"])
	key := TftParamsKey(params)
	mainTraits := make([]TraitRef, 0, 4)
	for _, item := range tftRecords(row["main_traits"]) {
		mainTraits = append(mainTraits, tftTraitRefOf(index, item))
	}
	minorTraits := make([]TraitRef, 0, 4)
	for _, item := range tftRecords(row["minor_traits"]) {
		minorTraits = append(minorTraits, tftTraitRefOf(index, item))
	}
	tag := tftCleanText(row["lineup_tag"])
	carryName := ""
	if carry != "" {
		carryName = carry
		if info, ok := tftHeroInfoOf(index, carry); ok {
			carryName = info.Name
		}
	}
	traitNames := make([]string, 0, len(mainTraits))
	for _, trait := range mainTraits {
		traitNames = append(traitNames, trait.Name)
	}
	title := tag
	if carryName != "" && tag != "" {
		title = carryName + " · " + tag
	}
	if title == "" {
		parts := make([]string, 0, 2)
		if joined := strings.Join(traitNames, "+"); joined != "" {
			parts = append(parts, joined)
		}
		if carryName != "" {
			parts = append(parts, carryName)
		}
		title = strings.Join(parts, " ")
	}
	if title == "" {
		title = key
	}
	heroes := make([]HeroRef, 0, 9)
	for _, item := range tftAnyList(lineup["chess_ids"]) {
		id := jsString(item)
		heroes = append(heroes, tftHeroRefOf(index, id, func(ref *HeroRef) {
			if id == carry {
				ref.IsCarry = true
			}
			if id == assist {
				ref.IsSubCarry = true
			}
		}))
	}
	equips := make([]EquipRef, 0, 9)
	for _, item := range tftAnyList(row["main_c_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(item, carry))
	}
	for _, item := range tftAnyList(row["assist_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(item, assist))
	}
	for _, item := range tftAnyList(row["second_assist_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(item, secondAssist))
	}
	traits := make([]TraitRef, 0, len(mainTraits)+len(minorTraits))
	traits = append(traits, mainTraits...)
	traits = append(traits, minorTraits...)
	top4Rate, hasTop4 := tftRate(row["top4_cnt"], sample)
	topRate, hasTop := tftRate(row["top1_cnt"], sample)
	pickRate, hasPick := tftPercent(row["comp_rate"])
	avgPlacement, hasAvg := tftFloatDigits(row["avg_rank"], 3)
	avgRankDelta, hasDelta := tftFloatDigits(row["avg_rank_delta"], 3)
	finalLevel, hasFinalLevel := tftIntValue(row["final_level"])
	total, hasTotal := tftIntValue(row["total"])
	score, hasScore := tftFloatDigits(row["score"], 4)
	return TftCompSummary{
		CompSummary: CompSummary{
			CompID:       FlexID(key),
			Name:         title,
			Heroes:       heroes,
			Traits:       traits,
			Equips:       equips,
			Top4Rate:     tftNum(top4Rate, hasTop4),
			TopRate:      tftNum(topRate, hasTop),
			PickRate:     tftNum(pickRate, hasPick),
			AvgPlacement: tftNum(avgPlacement, hasAvg),
			SampleCount:  tftNum(sample, hasSample),
			Tier:         jsString(row["tier"]),
			DataMode:     "tft",
		},
		Title:        title,
		Tag:          tag,
		Params:       key,
		AvgRankDelta: tftNum(avgRankDelta, hasDelta),
		FinalLevel:   tftNum(finalLevel, hasFinalLevel),
		Total:        tftNum(total, hasTotal),
		Score:        tftNum(score, hasScore),
	}
}

func TftCompRank(ctx context.Context, options TftCompRankOptions) (TftCompRankResult, error) {
	window, err := TftResolveWindow(ctx, options.TftWindowOptions)
	if err != nil {
		return TftCompRankResult{}, err
	}
	minSample := options.MinSampleSize
	if minSample <= 0 {
		minSample = 10
	}
	limit := options.Limit
	if limit <= 0 {
		limit = 100
	}
	params := tftWithParams(tftCubeParams(window.Version, window.Date, window.Date), map[string]string{
		"minSampleSize": strconv.Itoa(minSample),
		"limit":         strconv.Itoa(limit),
	})
	data, err := tftCachedProxy(ctx, TftAliasLineupRank, params, tftStatTTL, TftVersionID)
	if err != nil {
		return TftCompRankResult{}, err
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftCompRankResult{}, err
	}
	rows := tftRecords(data)
	comps := make([]TftCompSummary, 0, len(rows))
	for _, row := range rows {
		comps = append(comps, tftCompSummaryOf(index, row))
	}
	return TftCompRankResult{
		Version:       window.Version,
		Date:          window.Date,
		StartDate:     window.StartDate,
		EndDate:       window.EndDate,
		Note:          window.Note,
		MinSampleSize: minSample,
		Total:         len(comps),
		Comps:         comps,
	}, nil
}

type TftCompPieces struct {
	Heroes       CompHeroesPiece    `json:"heroes"`
	Hexes        CompHexesPiece     `json:"hexes"`
	Equips       CompEquipsPiece    `json:"equips"`
	BattleBuilds []BattleBuildGroup `json:"battle-builds"`
	Trend        CompTrendPiece     `json:"trend"`
}

type TftCompDetailResult struct {
	Params string        `json:"params"`
	Found  bool          `json:"found"`
	Detail CompDetail    `json:"detail"`
	Pieces TftCompPieces `json:"pieces"`
}

func tftEmptyPieces(compID string) TftCompPieces {
	return TftCompPieces{
		Heroes:       CompHeroesPiece{CompID: FlexID(compID), Heroes: []CompHeroStat{}},
		Hexes:        CompHexesPiece{CompID: FlexID(compID), Hexes: []CompHexStat{}},
		Equips:       CompEquipsPiece{CompID: FlexID(compID), Equips: []CompEquipStat{}},
		BattleBuilds: []BattleBuildGroup{},
		Trend:        CompTrendPiece{CompID: FlexID(compID), Trend: []TrendPoint{}},
	}
}

func tftDetailHeroes(index *tftStaticIndex, data map[string]any, compID string, carry string) CompHeroesPiece {
	rows := tftRecords(data["key_champion_data"])
	heroes := make([]CompHeroStat, 0, len(rows))
	for _, item := range rows {
		chessID := jsString(item["chess_id"])
		info := tftRecord(item["info"])
		oneStar, hasOne := tftPercent(info["1_star_percent"])
		twoStar, hasTwo := tftPercent(info["2_star_percent"])
		threeStar, hasThree := tftPercent(info["3_star_percent"])
		stars := []StarBreakdown{
			{StarLevel: 1, PlayRate: tftNum(oneStar, hasOne)},
			{StarLevel: 2, PlayRate: tftNum(twoStar, hasTwo)},
			{StarLevel: 3, PlayRate: tftNum(threeStar, hasThree)},
		}
		ref := tftHeroRefOf(index, chessID, func(out *HeroRef) {
			if chessID == carry {
				out.IsCarry = true
			}
		})
		playRate, hasPlay := tftPercent(info["use_rate"])
		avgPlacement, hasAvg := tftFloatDigits(info["avg_rank"], 3)
		top4Rate, hasTop4 := tftPercent(info["top_4_rate"])
		topRate, hasTop := tftPercent(info["top_1_rate"])
		stat := CompHeroStat{
			HeroRef:       ref,
			PlayRate:      tftNum(playRate, hasPlay),
			AvgPlacement:  tftNum(avgPlacement, hasAvg),
			Top4Rate:      tftNum(top4Rate, hasTop4),
			TopRate:       tftNum(topRate, hasTop),
			StarBreakdown: stars,
		}
		stat.IsCore = true
		heroes = append(heroes, stat)
	}
	return CompHeroesPiece{CompID: FlexID(compID), Heroes: heroes}
}

type tftEquipAccumulator struct {
	sample  float64
	totals  map[string]float64
	weights map[string]float64
}

var tftEquipWeightedFields = []string{"avgPlacement", "top4Rate", "topRate", "playRate"}

func tftCollectEquipRow(buckets map[string]*tftEquipAccumulator, order *[]string, equipID string, sample Number, values map[string]Number) {
	if equipID == "" {
		return
	}
	bucket, ok := buckets[equipID]
	if !ok {
		bucket = &tftEquipAccumulator{totals: map[string]float64{}, weights: map[string]float64{}}
		buckets[equipID] = bucket
		*order = append(*order, equipID)
	}
	if sample.Valid {
		bucket.sample += sample.Value
	}
	weight := 0.0
	if sample.Valid && sample.Value > 0 {
		weight = sample.Value
	}
	if weight <= 0 {
		return
	}
	for _, field := range tftEquipWeightedFields {
		value, ok := values[field]
		if !ok || !value.Valid {
			continue
		}
		bucket.totals[field] += value.Value * weight
		bucket.weights[field] += weight
	}
}

func tftDetailEquips(index *tftStaticIndex, data map[string]any, compID string) CompEquipsPiece {
	buckets := map[string]*tftEquipAccumulator{}
	order := make([]string, 0, 12)
	for _, group := range tftRecords(data["equip_data"]) {
		for _, sub := range tftRecords(group["list"]) {
			info := tftRecord(sub["info"])
			equipID := jsString(info["equip_id"])
			for _, row := range tftRecords(sub["list"]) {
				sample, hasSample := tftIntValue(row["use_num"])
				avgPlacement, hasAvg := tftFloatDigits(row["avg_rank"], 3)
				top4Rate, hasTop4 := tftPercent(row["top_4_rate"])
				topRate, hasTop := tftPercent(row["top_1_rate"])
				playRate, hasPlay := tftPercent(row["use_rate"])
				tftCollectEquipRow(buckets, &order, equipID, tftNum(sample, hasSample), map[string]Number{
					"avgPlacement": tftNum(avgPlacement, hasAvg),
					"top4Rate":     tftNum(top4Rate, hasTop4),
					"topRate":      tftNum(topRate, hasTop),
					"playRate":     tftNum(playRate, hasPlay),
				})
			}
		}
	}
	for _, item := range tftRecords(data["key_champion_units_data"]) {
		for _, equip := range tftRecords(item["equip_list"]) {
			sample, hasSample := tftIntValue(equip["use_num"])
			avgPlacement, hasAvg := tftFloatDigits(equip["avg_rank"], 3)
			playRate, hasPlay := tftPercent(equip["use_rate"])
			tftCollectEquipRow(buckets, &order, jsString(equip["equip_id"]), tftNum(sample, hasSample), map[string]Number{
				"avgPlacement": tftNum(avgPlacement, hasAvg),
				"playRate":     tftNum(playRate, hasPlay),
			})
		}
	}
	equips := make([]CompEquipStat, 0, len(order))
	for _, equipID := range order {
		bucket := buckets[equipID]
		info, hasInfo := tftEquipInfoOf(index, equipID)
		stat := CompEquipStat{EquipID: FlexID(equipID), Name: equipID, SampleCount: Num(bucket.sample)}
		if hasInfo {
			stat.Name = info.Name
			stat.Picture = info.Picture
		} else {
			stat.Name = tftEmblemName(index, equipID)
		}
		for _, field := range tftEquipWeightedFields {
			weight := bucket.weights[field]
			if weight <= 0 {
				continue
			}
			value := Num(tftRound(bucket.totals[field]/weight, 4))
			switch field {
			case "avgPlacement":
				stat.AvgPlacement = value
			case "top4Rate":
				stat.Top4Rate = value
			case "topRate":
				stat.TopRate = value
			case "playRate":
				stat.PlayRate = value
			}
		}
		equips = append(equips, stat)
	}
	sort.SliceStable(equips, func(i, j int) bool {
		return equips[j].SampleCount.Float() < equips[i].SampleCount.Float()
	})
	return CompEquipsPiece{CompID: FlexID(compID), Equips: equips}
}

func tftDetailHexes(index *tftStaticIndex, data map[string]any, compID string) CompHexesPiece {
	rows := tftRecords(data["augment_data"])
	hexes := make([]CompHexStat, 0, len(rows))
	for _, item := range rows {
		runeID := jsString(item["rune_id"])
		info := tftRecord(item["info"])
		meta, hasMeta := tftHexInfoOf(index, runeID)
		level, hasLevel := tftIntValue(info["rune_id_rank"])
		sample, hasSample := tftIntValue(info["use_num"])
		playRate, hasPlay := tftPercent(info["use_rate"])
		avgPlacement, hasAvg := tftFloatDigits(info["avg_rank"], 3)
		stat := CompHexStat{
			HexID:        FlexID(runeID),
			Name:         runeID,
			Level:        tftNum(level, hasLevel),
			SampleCount:  tftNum(sample, hasSample),
			PlayRate:     tftNum(playRate, hasPlay),
			AvgPlacement: tftNum(avgPlacement, hasAvg),
		}
		if hasMeta {
			stat.Name = meta.Name
			stat.Icon = meta.Picture
		}
		hexes = append(hexes, stat)
	}
	return CompHexesPiece{CompID: FlexID(compID), Hexes: hexes}
}

func tftDetailBattleBuilds(index *tftStaticIndex, data map[string]any, compID string) []BattleBuildGroup {
	entries := tftRecords(data["level_change_lineup_data"])
	groups := make([]BattleBuildGroup, 0, len(entries))
	for _, entry := range entries {
		level, hasLevel := tftIntValue(entry["level"])
		rows := tftRecords(entry["list"])
		builds := make([]BattleBuild, 0, len(rows))
		for _, row := range rows {
			params := tftBuildDetailParams(row["lineup"], row["main_trait_list"], row["sub_trait_list"], row["main_c_chess"])
			key := TftParamsKey(params)
			heroes := make([]BattleBuildHero, 0, 9)
			for _, item := range tftAnyList(row["lineup"]) {
				id := jsString(item)
				hero := BattleBuildHero{HeroID: FlexID(id)}
				if info, ok := tftHeroInfoOf(index, id); ok && info.Price.Valid {
					hero.HeroType = info.Price
				}
				heroes = append(heroes, hero)
			}
			sample, hasSample := tftIntValue(row["use_num"])
			avgPlacement, hasAvg := tftFloatDigits(row["avg_rank"], 3)
			top4Rate, hasTop4 := tftPercent(row["top_4_rate"])
			topRate, hasTop := tftPercent(row["top_1_rate"])
			rank, hasRank := tftIntValue(row["rank"])
			builds = append(builds, BattleBuild{
				ID:           FlexID(key),
				PeopleNum:    tftNum(level, hasLevel),
				SampleCount:  tftNum(sample, hasSample),
				AvgPlacement: tftNum(avgPlacement, hasAvg),
				Top4Rate:     tftNum(top4Rate, hasTop4),
				TopRate:      tftNum(topRate, hasTop),
				BuildKey:     key,
				Heroes:       heroes,
				Rank:         tftNum(rank, hasRank),
			})
		}
		groups = append(groups, BattleBuildGroup{PeopleNum: tftNumberOr(tftNum(level, hasLevel), 0), Builds: builds})
	}
	sort.SliceStable(groups, func(i, j int) bool {
		return groups[i].PeopleNum < groups[j].PeopleNum
	})
	return groups
}

func tftDetailOf(index *tftStaticIndex, data map[string]any, request TftDetailRequest) CompDetail {
	lineup := tftRecord(data["lineup_data"])
	compID := TftParamsKey(request.TftDetailParams)
	title := tftDetailTitle(index, request)
	carry := request.Carry
	assistIDs := make([]string, 0, 4)
	for _, item := range tftAnyList(lineup["assist_chess"]) {
		assistIDs = append(assistIDs, jsString(item))
	}
	secondAssist := jsString(lineup["second_assist_chess"])
	heroes := make([]HeroRef, 0, 9)
	for _, item := range tftAnyList(lineup["core_chess"]) {
		id := jsString(item)
		heroes = append(heroes, tftHeroRefOf(index, id, func(ref *HeroRef) {
			ref.IsCore = true
			if id == carry {
				ref.IsCarry = true
			}
		}))
	}
	equips := make([]EquipRef, 0, 9)
	assistHero := ""
	if len(assistIDs) > 0 {
		assistHero = assistIDs[0]
	}
	for _, item := range tftAnyList(lineup["main_c_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(item, carry))
	}
	for _, item := range tftAnyList(lineup["assist_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(item, assistHero))
	}
	for _, item := range tftAnyList(lineup["second_assist_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(item, secondAssist))
	}
	traits := make([]TraitRef, 0, 8)
	for _, item := range strings.Split(request.MainTraits, ";") {
		if item == "" {
			continue
		}
		traits = append(traits, tftTraitRefOf(index, map[string]any{
			"trait_id":  tftTraitCore(item),
			"chess_num": tftSplitPart(item, 1),
		}))
	}
	for _, item := range strings.Split(request.Minors, ";") {
		if item == "" {
			continue
		}
		traits = append(traits, tftTraitRefOf(index, map[string]any{
			"trait_id":  tftTraitCore(item),
			"chess_num": tftSplitPart(item, 1),
		}))
	}
	sample, hasSample := tftIntValue(lineup["use_num"])
	top4Rate, hasTop4 := tftPercent(lineup["top_4_rate"])
	topRate, hasTop := tftPercent(lineup["top_1_rate"])
	pickRate, hasPick := tftPercent(lineup["use_rate"])
	avgPlacement, hasAvg := tftFloatDigits(lineup["avg_rank"], 3)
	return CompDetail{
		CompSummary: CompSummary{
			CompID:       FlexID(compID),
			Name:         title,
			Heroes:       heroes,
			Traits:       traits,
			Equips:       equips,
			Top4Rate:     tftNum(top4Rate, hasTop4),
			TopRate:      tftNum(topRate, hasTop),
			PickRate:     tftNum(pickRate, hasPick),
			AvgPlacement: tftNum(avgPlacement, hasAvg),
			SampleCount:  tftNum(sample, hasSample),
			DataMode:     "tft",
		},
	}
}

func TftCompDetail(ctx context.Context, request TftDetailRequest) (TftCompDetailResult, error) {
	compID := TftParamsKey(request.TftDetailParams)
	if strings.TrimSpace(request.Champions) == "" || strings.TrimSpace(request.MainTraits) == "" || strings.TrimSpace(request.Carry) == "" {
		return TftCompDetailResult{}, tftErrorCode(100, "缺少阵容详情必要参数：champions / mainTraits / carry")
	}
	query := tftDetailQuery(request)
	data, err := tftCachedProxy(ctx, TftAliasAllDetail, query, tftStatTTL, TftVersionID)
	if err != nil {
		return TftCompDetailResult{}, err
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftCompDetailResult{}, err
	}
	empty := tftEmptyPieces(compID)
	payload := tftRecord(data)
	if strings.TrimSpace(jsString(payload["id"])) == "" {
		return TftCompDetailResult{
			Params: compID,
			Found:  false,
			Detail: CompDetail{CompSummary: CompSummary{
				CompID:   FlexID(compID),
				Name:     tftDetailTitle(index, request),
				Heroes:   []HeroRef{},
				Traits:   []TraitRef{},
				Equips:   []EquipRef{},
				DataMode: "tft",
			}},
			Pieces: empty,
		}, nil
	}
	detail := tftDetailOf(index, payload, request)
	pieces := TftCompPieces{
		Heroes:       tftDetailHeroes(index, payload, compID, request.Carry),
		Hexes:        tftDetailHexes(index, payload, compID),
		Equips:       tftDetailEquips(index, payload, compID),
		BattleBuilds: tftDetailBattleBuilds(index, payload, compID),
		Trend:        CompTrendPiece{CompID: FlexID(compID), Trend: []TrendPoint{}},
	}
	return TftCompDetailResult{Params: compID, Found: true, Detail: detail, Pieces: pieces}, nil
}

func TftCompPiecesOf(ctx context.Context, request TftDetailRequest) (TftCompPieces, error) {
	result, err := TftCompDetail(ctx, request)
	if err != nil {
		return TftCompPieces{}, err
	}
	return result.Pieces, nil
}

func TftCompPiece(ctx context.Context, request TftDetailRequest, piece PieceKind) (any, error) {
	pieces, err := TftCompPiecesOf(ctx, request)
	if err != nil {
		return nil, err
	}
	switch piece {
	case PieceHeroes:
		return pieces.Heroes, nil
	case PieceHexes:
		return pieces.Hexes, nil
	case PieceEquips:
		return pieces.Equips, nil
	case PieceBattleBuilds:
		return pieces.BattleBuilds, nil
	case PieceTrend:
		return pieces.Trend, nil
	}
	return nil, tftErrorCode(100, "未知的阵容详情分片：%s", piece)
}

func TftCompPosition(ctx context.Context, request TftDetailRequest) (TftCompPositionResult, error) {
	compID := TftParamsKey(request.TftDetailParams)
	query := tftDetailQuery(request)
	data, err := tftCachedProxy(ctx, TftAliasPosition, query, tftStatTTL, TftVersionID)
	if err != nil {
		return TftCompPositionResult{}, err
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftCompPositionResult{}, err
	}
	payload := tftRecord(data)
	positionRows := tftRecords(payload["content_pos_data"])
	positions := make([]TftChampionPosition, 0, len(positionRows))
	for _, item := range positionRows {
		heroID := jsString(item["chess_id"])
		info, hasInfo := tftHeroInfoOf(index, heroID)
		spotRows := tftRecords(item["position_data"])
		spots := make([]TftPositionSpot, 0, len(spotRows))
		for _, spot := range spotRows {
			position := tftRecord(spot["position"])
			rank, hasRank := tftIntValue(spot["rank"])
			x, hasX := tftIntValue(position["x"])
			y, hasY := tftIntValue(position["y"])
			useRate, hasUse := tftPercent(spot["use_rate"])
			winRate, hasWin := tftPercent(spot["win_rate"])
			score, hasScore := tftFloatDigits(spot["score"], 4)
			spots = append(spots, TftPositionSpot{
				Rank:    tftNum(rank, hasRank),
				X:       tftNum(x, hasX),
				Y:       tftNum(y, hasY),
				UseRate: tftNum(useRate, hasUse),
				WinRate: tftNum(winRate, hasWin),
				Score:   tftNum(score, hasScore),
			})
		}
		row := TftChampionPosition{HeroID: FlexID(heroID), Name: heroID, Spots: spots}
		if hasInfo {
			row.Name = info.Name
			row.Price = info.Price
			row.Picture = info.Picture
		}
		positions = append(positions, row)
	}
	finalRows := tftRecords(payload["final_pos_data"])
	finalPositions := make([]TftFinalPosition, 0, len(finalRows))
	for _, item := range finalRows {
		heroID := jsString(item["chess_id"])
		name := heroID
		if info, ok := tftHeroInfoOf(index, heroID); ok {
			name = info.Name
		}
		rank, hasRank := tftIntValue(item["rank"])
		x, hasX := tftIntValue(item["x"])
		y, hasY := tftIntValue(item["y"])
		score, hasScore := tftFloatDigits(item["score"], 4)
		finalPositions = append(finalPositions, TftFinalPosition{
			HeroID: FlexID(heroID),
			Name:   name,
			Rank:   tftNum(rank, hasRank),
			X:      tftNum(x, hasX),
			Y:      tftNum(y, hasY),
			Score:  tftNum(score, hasScore),
		})
	}
	excessiveRows := tftRecords(payload["excessive_content_data"])
	excessive := make([]TftExcessLineup, 0, len(excessiveRows))
	for _, item := range excessiveRows {
		heroes := make([]HeroRef, 0, 9)
		for _, id := range tftAnyList(item["lineup"]) {
			heroes = append(heroes, tftHeroRefOf(index, id, nil))
		}
		degree, hasDegree := tftIntValue(item["degree"])
		useRate, hasUse := tftPercent(item["use_rate"])
		winRate, hasWin := tftPercent(item["win_rate"])
		excessive = append(excessive, TftExcessLineup{
			Degree:  tftNum(degree, hasDegree),
			Heroes:  heroes,
			UseRate: tftNum(useRate, hasUse),
			WinRate: tftNum(winRate, hasWin),
		})
	}
	return TftCompPositionResult{Params: compID, Positions: positions, FinalPositions: finalPositions, Excessive: excessive}, nil
}

type TftDistEntry struct {
	Key   string  `json:"key"`
	Count float64 `json:"count"`
}

type TftOverviewStats struct {
	TotalGames float64        `json:"totalGames"`
	Top4Count  Number         `json:"top4Count,omitempty"`
	Top1Count  Number         `json:"top1Count,omitempty"`
	Top4Rate   Number         `json:"top4Rate,omitempty"`
	Top1Rate   Number         `json:"top1Rate,omitempty"`
	AvgRank    Number         `json:"avgRank,omitempty"`
	AvgLevel   Number         `json:"avgLevel,omitempty"`
	RankDist   []TftDistEntry `json:"rankDist"`
	LevelDist  []TftDistEntry `json:"levelDist"`
}

type TftOverviewResult struct {
	TftWindow
	Overview TftOverviewStats `json:"overview"`
}

func tftParseDist(raw any) []TftDistEntry {
	items := tftAnyList(raw)
	if text, ok := raw.(string); ok {
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			return []TftDistEntry{}
		}
		var parsed any
		if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
			return []TftDistEntry{}
		}
		items = tftAnyList(parsed)
	}
	if items == nil {
		return []TftDistEntry{}
	}
	out := make([]TftDistEntry, 0, len(items))
	for _, item := range items {
		parts := strings.Split(jsString(item), ",")
		if len(parts) < 2 {
			continue
		}
		count, ok := tftIntValue(parts[1])
		if !ok {
			count = 0
		}
		out = append(out, TftDistEntry{Key: parts[0], Count: count})
	}
	return out
}

func TftOverview(ctx context.Context, options TftWindowOptions) (TftOverviewResult, error) {
	window, err := TftResolveWindow(ctx, options)
	if err != nil {
		return TftOverviewResult{}, err
	}
	params := tftCubeParams(window.Version, window.Date, window.Date)
	data, err := tftCachedProxy(ctx, TftAliasMatchOverview, params, tftStatTTL, TftVersionID)
	if err != nil {
		return TftOverviewResult{}, err
	}
	row := map[string]any{}
	if rows := tftRecords(data); len(rows) > 0 {
		row = rows[0]
	} else if record, ok := data.(map[string]any); ok {
		row = record
	}
	total, hasTotal := tftIntValue(row["total_games"])
	if !hasTotal {
		total = 0
	}
	top4Count, hasTop4Count := tftIntValue(row["top4_cnt"])
	top1Count, hasTop1Count := tftIntValue(row["top1_cnt"])
	top4Rate, hasTop4Rate := tftRate(row["top4_cnt"], total)
	top1Rate, hasTop1Rate := tftRate(row["top1_cnt"], total)
	avgRank, hasAvgRank := tftFloatDigits(row["avg_rank"], 3)
	avgLevel, hasAvgLevel := tftFloatDigits(row["avg_level"], 3)
	return TftOverviewResult{
		TftWindow: window,
		Overview: TftOverviewStats{
			TotalGames: total,
			Top4Count:  tftNum(top4Count, hasTop4Count),
			Top1Count:  tftNum(top1Count, hasTop1Count),
			Top4Rate:   tftNum(top4Rate, hasTop4Rate),
			Top1Rate:   tftNum(top1Rate, hasTop1Rate),
			AvgRank:    tftNum(avgRank, hasAvgRank),
			AvgLevel:   tftNum(avgLevel, hasAvgLevel),
			RankDist:   tftParseDist(row["rank_dist"]),
			LevelDist:  tftParseDist(row["level_dist"]),
		},
	}, nil
}

func tftStatParams(window TftWindow) map[string]string {
	return tftWithParams(tftCubeParams(window.Version, window.Date, window.Date), map[string]string{"limit": "100"})
}

func TftHeroStats(ctx context.Context, options TftWindowOptions) ([]HeroStatsRow, error) {
	window, err := TftResolveWindow(ctx, options)
	if err != nil {
		return nil, err
	}
	data, err := tftCachedProxy(ctx, TftAliasHeroRank, tftStatParams(window), tftStatTTL, TftVersionID)
	if err != nil {
		return nil, err
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return nil, err
	}
	rows := tftRecords(data)
	out := make([]HeroStatsRow, 0, len(rows))
	for _, row := range rows {
		rawID := jsString(row["unit_id"])
		info, hasInfo := tftHeroInfoOf(index, rawID)
		sample, hasSample := tftIntValue(row["unit_s"])
		playRate, hasPlay := tftPercent(row["unit_rate"])
		avgPlacement, hasAvg := tftFloatDigits(row["avg_rank"], 3)
		top4Rate, hasTop4 := tftRate(row["top4_cnt"], sample)
		topRate, hasTop := tftRate(row["top1_cnt"], sample)
		item := HeroStatsRow{
			RowMetrics: RowMetrics{
				SampleCount:  tftNum(sample, hasSample),
				PlayRate:     tftNum(playRate, hasPlay),
				AvgPlacement: tftNum(avgPlacement, hasAvg),
				Top4Rate:     tftNum(top4Rate, hasTop4),
				TopRate:      tftNum(topRate, hasTop),
			},
			HeroID: FlexID(rawID),
			Name:   rawID,
		}
		if hasInfo {
			item.Name = info.Name
			item.Picture = info.Picture
			item.Price = info.Price
		}
		out = append(out, item)
	}
	return NormalizeStatsRows[HeroStatsRow, *HeroStatsRow](StatsHero, out), nil
}

func TftEquipStats(ctx context.Context, options TftWindowOptions) ([]EquipStatsRow, error) {
	window, err := TftResolveWindow(ctx, options)
	if err != nil {
		return nil, err
	}
	data, err := tftCachedProxy(ctx, TftAliasEquipRank, tftStatParams(window), tftStatTTL, TftVersionID)
	if err != nil {
		return nil, err
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return nil, err
	}
	rows := tftRecords(data)
	out := make([]EquipStatsRow, 0, len(rows))
	for _, row := range rows {
		rawID := jsString(row["item_id"])
		info, hasInfo := tftEquipInfoOf(index, rawID)
		sample, hasSample := tftIntValue(row["build_s"])
		playRate, hasPlay := tftPercent(row["build_rate"])
		avgPlacement, hasAvg := tftFloatDigits(row["avg_rank"], 3)
		top4Rate, hasTop4 := tftRate(row["top4_cnt"], sample)
		topRate, hasTop := tftRate(row["top1_cnt"], sample)
		item := EquipStatsRow{
			RowMetrics: RowMetrics{
				SampleCount:  tftNum(sample, hasSample),
				PlayRate:     tftNum(playRate, hasPlay),
				AvgPlacement: tftNum(avgPlacement, hasAvg),
				Top4Rate:     tftNum(top4Rate, hasTop4),
				TopRate:      tftNum(topRate, hasTop),
			},
			EquipID: FlexID(rawID),
			Name:    rawID,
		}
		if hasInfo {
			item.Name = info.Name
			item.Picture = info.Picture
		} else {
			item.Name = tftEmblemName(index, rawID)
		}
		out = append(out, item)
	}
	return NormalizeStatsRows[EquipStatsRow, *EquipStatsRow](StatsEquip, out), nil
}

func TftTraitStats(ctx context.Context, options TftWindowOptions) ([]TraitStatsRow, error) {
	window, err := TftResolveWindow(ctx, options)
	if err != nil {
		return nil, err
	}
	data, err := tftCachedProxy(ctx, TftAliasTraitRank, tftStatParams(window), tftStatTTL, TftVersionID)
	if err != nil {
		return nil, err
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return nil, err
	}
	rows := tftRecords(data)
	out := make([]TraitStatsRow, 0, len(rows))
	for _, row := range rows {
		rawID := jsString(row["trait_id"])
		core := tftTraitCore(rawID)
		info, hasInfo := tftTraitInfoOf(index, core)
		sample, hasSample := tftIntValue(row["trait_s"])
		playRate, hasPlay := tftPercent(row["trait_rate"])
		avgPlacement, hasAvg := tftFloatDigits(row["avg_rank"], 3)
		top4Rate, hasTop4 := tftRate(row["top4_cnt"], sample)
		topRate, hasTop := tftRate(row["top1_cnt"], sample)
		item := TraitStatsRow{
			RowMetrics: RowMetrics{
				SampleCount:  tftNum(sample, hasSample),
				PlayRate:     tftNum(playRate, hasPlay),
				AvgPlacement: tftNum(avgPlacement, hasAvg),
				Top4Rate:     tftNum(top4Rate, hasTop4),
				TopRate:      tftNum(topRate, hasTop),
			},
			TraitTierID: FlexID(rawID),
			TraitID:     FlexID(core),
			Name:        core,
		}
		if hasInfo {
			item.Name = info.Name
			item.Picture = info.Picture
		}
		out = append(out, item)
	}
	return NormalizeStatsRows[TraitStatsRow, *TraitStatsRow](StatsTrait, out), nil
}

func TftAugmentStats(ctx context.Context) ([]HexStatsRow, error) {
	return nil, tftErrorCode(101, "tft_augment_rank 访问受限（result=101）：白名单未放开")
}

type TftGroupAugment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Rank Number `json:"rank,omitempty"`
	Icon string `json:"icon,omitempty"`
}

type TftGroupStarDist struct {
	HeroID    FlexID `json:"heroId"`
	OneStar   Number `json:"oneStar,omitempty"`
	TwoStar   Number `json:"twoStar,omitempty"`
	ThreeStar Number `json:"threeStar,omitempty"`
}

type TftGroupDesignateEquip struct {
	EquipID     FlexID `json:"equipId"`
	Name        string `json:"name"`
	EquipRank   Number `json:"equipRank,omitempty"`
	SampleCount Number `json:"sampleCount,omitempty"`
	TopHeroID   FlexID `json:"topHeroId"`
}

type TftGroupUnit struct {
	ID              string                   `json:"id"`
	Rank            Number                   `json:"rank,omitempty"`
	AvgRank         Number                   `json:"avgRank,omitempty"`
	AvgRankDelta    Number                   `json:"avgRankDelta,omitempty"`
	Top4Rate        Number                   `json:"top4Rate,omitempty"`
	Top1Rate        Number                   `json:"top1Rate,omitempty"`
	PlayRate        Number                   `json:"playRate,omitempty"`
	SampleCount     Number                   `json:"sampleCount,omitempty"`
	Population      Number                   `json:"population,omitempty"`
	Unpopular       bool                     `json:"unpopular"`
	Heroes          []HeroRef                `json:"heroes"`
	CoreHeroes      []HeroRef                `json:"coreHeroes"`
	FreeHeroes      []HeroRef                `json:"freeHeroes"`
	MainCarry       *HeroRef                 `json:"mainCarry"`
	Assist          []HeroRef                `json:"assist"`
	SecondAssist    *HeroRef                 `json:"secondAssist"`
	Equips          []EquipRef               `json:"equips"`
	MainTraits      []TraitRef               `json:"mainTraits"`
	MinorTraits     []TraitRef               `json:"minorTraits"`
	Augments        []TftGroupAugment        `json:"augments"`
	StarDist        []TftGroupStarDist       `json:"starDist"`
	DesignateEquips []TftGroupDesignateEquip `json:"designateEquips"`
	Params          string                   `json:"params"`
}

type TftGroup struct {
	ID           string         `json:"id"`
	GroupID      string         `json:"groupId"`
	Score        Number         `json:"score,omitempty"`
	MainTraitIDs []string       `json:"mainTraitIds"`
	MainCarry    *HeroRef       `json:"mainCarry"`
	Units        []TftGroupUnit `json:"units"`
}

type TftGroupListResult struct {
	Dtstatdate  string     `json:"dtstatdate"`
	Period      string     `json:"period"`
	TotalGroups int        `json:"totalGroups"`
	Groups      []TftGroup `json:"groups"`
}

func tftGroupUnitOf(index *tftStaticIndex, item map[string]any) TftGroupUnit {
	lineup := tftAnyList(item["lineup"])
	carry := jsString(item["main_c_chess"])
	assistIDs := tftAnyList(item["assist_chess"])
	secondAssist := jsString(item["second_assist_chess"])
	equips := make([]EquipRef, 0, 9)
	for _, equip := range tftAnyList(item["main_c_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(equip, carry))
	}
	assistHero := ""
	if len(assistIDs) > 0 {
		assistHero = jsString(assistIDs[0])
	}
	for _, equip := range tftAnyList(item["assist_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(equip, assistHero))
	}
	for _, equip := range tftAnyList(item["second_assist_chess_equip"]) {
		equips = append(equips, tftEquipRefOf(equip, secondAssist))
	}
	heroes := make([]HeroRef, 0, len(lineup))
	for _, id := range lineup {
		heroes = append(heroes, tftHeroRefOf(index, id, nil))
	}
	coreHeroes := make([]HeroRef, 0, 9)
	for _, id := range tftAnyList(item["core_chess"]) {
		coreHeroes = append(coreHeroes, tftHeroRefOf(index, id, func(ref *HeroRef) { ref.IsCore = true }))
	}
	freeHeroes := make([]HeroRef, 0, 9)
	for _, id := range tftAnyList(item["free_chess"]) {
		freeHeroes = append(freeHeroes, tftHeroRefOf(index, id, nil))
	}
	var mainCarry *HeroRef
	if carry != "" {
		ref := tftHeroRefOf(index, carry, func(ref *HeroRef) { ref.IsCarry = true })
		mainCarry = &ref
	}
	assist := make([]HeroRef, 0, len(assistIDs))
	for _, id := range assistIDs {
		assist = append(assist, tftHeroRefOf(index, id, func(ref *HeroRef) { ref.IsSubCarry = true }))
	}
	var secondAssistRef *HeroRef
	if secondAssist != "" {
		ref := tftHeroRefOf(index, secondAssist, func(ref *HeroRef) { ref.IsSubCarry = true })
		secondAssistRef = &ref
	}
	mainTraits := make([]TraitRef, 0, 4)
	for _, trait := range tftRecords(item["main_trait_list"]) {
		mainTraits = append(mainTraits, tftTraitRefOf(index, trait))
	}
	minorTraits := make([]TraitRef, 0, 4)
	for _, trait := range tftRecords(item["sub_trait_list"]) {
		minorTraits = append(minorTraits, tftTraitRefOf(index, trait))
	}
	augments := make([]TftGroupAugment, 0, 6)
	for _, rune := range tftAnyList(item["rune_id_group"]) {
		id := jsString(rune)
		row := TftGroupAugment{ID: id, Name: id}
		if meta, ok := tftHexInfoOf(index, id); ok {
			row.Name = meta.Name
			row.Rank = meta.Level
			row.Icon = meta.Picture
		}
		augments = append(augments, row)
	}
	starRows := tftRecords(item["star_dist_data"])
	starDist := make([]TftGroupStarDist, 0, len(starRows))
	for _, row := range starRows {
		one, hasOne := tftPercent(row["1_star_percent"])
		two, hasTwo := tftPercent(row["2_star_percent"])
		three, hasThree := tftPercent(row["3_star_percent"])
		starDist = append(starDist, TftGroupStarDist{
			HeroID:    FlexID(jsString(row["chess_id"])),
			OneStar:   tftNum(one, hasOne),
			TwoStar:   tftNum(two, hasTwo),
			ThreeStar: tftNum(three, hasThree),
		})
	}
	equipRows := tftRecords(item["designate_equip_data"])
	designateEquips := make([]TftGroupDesignateEquip, 0, len(equipRows))
	for _, row := range equipRows {
		equipID := jsString(row["equip_name"])
		equipRank, hasEquipRank := tftFloatDigits(row["equip_rank"], 2)
		sample, hasSample := tftIntValue(row["use_num"])
		designateEquips = append(designateEquips, TftGroupDesignateEquip{
			EquipID:     FlexID(equipID),
			Name:        tftEmblemName(index, equipID),
			EquipRank:   tftNum(equipRank, hasEquipRank),
			SampleCount: tftNum(sample, hasSample),
			TopHeroID:   FlexID(jsString(row["top_1_chess"])),
		})
	}
	rank, hasRank := tftIntValue(item["lineup_rank"])
	avgRank, hasAvgRank := tftFloatDigits(item["avg_rank"], 3)
	avgRankDelta, hasDelta := tftFloatDigits(item["avg_rank_diff"], 3)
	top4Rate, hasTop4 := tftPercent(item["top_4_rate"])
	top1Rate, hasTop1 := tftPercent(item["top_1_rate"])
	playRate, hasPlay := tftPercent(item["use_rate"])
	sampleCount, hasSample := tftIntValue(item["use_num"])
	population, hasPopulation := tftIntValue(item["num"])
	params := TftParamsKey(tftBuildDetailParams(lineup, item["main_trait_list"], item["sub_trait_list"], item["main_c_chess"]))
	return TftGroupUnit{
		ID:              jsString(item["unit_id"]),
		Rank:            tftNum(rank, hasRank),
		AvgRank:         tftNum(avgRank, hasAvgRank),
		AvgRankDelta:    tftNum(avgRankDelta, hasDelta),
		Top4Rate:        tftNum(top4Rate, hasTop4),
		Top1Rate:        tftNum(top1Rate, hasTop1),
		PlayRate:        tftNum(playRate, hasPlay),
		SampleCount:     tftNum(sampleCount, hasSample),
		Population:      tftNum(population, hasPopulation),
		Unpopular:       jsString(item["unpopular_lineup"]) == "1",
		Heroes:          heroes,
		CoreHeroes:      coreHeroes,
		FreeHeroes:      freeHeroes,
		MainCarry:       mainCarry,
		Assist:          assist,
		SecondAssist:    secondAssistRef,
		Equips:          equips,
		MainTraits:      mainTraits,
		MinorTraits:     minorTraits,
		Augments:        augments,
		StarDist:        starDist,
		DesignateEquips: designateEquips,
		Params:          params,
	}
}

func TftGroupList(ctx context.Context) (TftGroupListResult, error) {
	params := map[string]string{
		"queue_id":  TftQueueID,
		"tier_part": TftTierPartAll,
		"time_type": TftTimeTypeGroup,
	}
	data, err := tftCachedProxy(ctx, TftAliasGroupList, params, tftGroupTTL, TftVersionIDGroup)
	if err != nil {
		return TftGroupListResult{}, err
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftGroupListResult{}, err
	}
	payload := tftRecord(data)
	entries := tftRecords(payload["main_traits_data"])
	groups := make([]TftGroup, 0, len(entries))
	for _, entry := range entries {
		info := tftRecord(entry["info"])
		carry := jsString(info["main_c_chess_id"])
		var mainCarry *HeroRef
		if carry != "" {
			ref := tftHeroRefOf(index, carry, func(ref *HeroRef) { ref.IsCarry = true })
			mainCarry = &ref
		}
		score, hasScore := tftFloatDigits(entry["score"], 4)
		mainTraitIDs := make([]string, 0, 4)
		for _, id := range tftAnyList(entry["main_trait_list"]) {
			mainTraitIDs = append(mainTraitIDs, jsString(id))
		}
		units := make([]TftGroupUnit, 0, 8)
		for _, unit := range tftRecords(info["list"]) {
			units = append(units, tftGroupUnitOf(index, unit))
		}
		groups = append(groups, TftGroup{
			ID:           jsString(entry["id"]),
			GroupID:      jsString(entry["group_id"]),
			Score:        tftNum(score, hasScore),
			MainTraitIDs: mainTraitIDs,
			MainCarry:    mainCarry,
			Units:        units,
		})
	}
	return TftGroupListResult{
		Dtstatdate:  jsString(payload["dtstatdate"]),
		Period:      jsString(payload["period"]),
		TotalGroups: len(groups),
		Groups:      groups,
	}, nil
}
