package data

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
)

type TftSeasonInfo struct {
	Season     string   `json:"season"`
	Name       string   `json:"name"`
	Versions   []string `json:"versions"`
	PreVersion bool     `json:"preVersion"`
}

type TftRecipe struct {
	EquipID    string   `json:"equipId"`
	Name       string   `json:"name"`
	Picture    string   `json:"picture"`
	Components []string `json:"components"`
}

type TftSeasonResult struct {
	OfficialSeason
	Seasons []TftSeasonInfo `json:"seasons"`
	Recipes []TftRecipe     `json:"recipes"`
}

func tftSortedKeys[T any](items map[string]T) []string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func tftColorPairs(colors string) map[string]string {
	out := map[string]string{}
	if colors == "" {
		return out
	}
	for _, pair := range strings.Split(colors, ",") {
		parts := tftColorPairRe.Split(pair, -1)
		if len(parts) < 2 {
			continue
		}
		threshold := strings.TrimSpace(parts[0])
		color := strings.TrimSpace(parts[1])
		if threshold != "" && color != "" {
			out[threshold] = color
		}
	}
	return out
}

func tftSeasonTraitEntries(rows []map[string]any, heroesByTrait map[string][]string) map[string]OfficialSeasonEntry {
	entries := map[string]OfficialSeasonEntry{}
	for _, row := range rows {
		traitID := jsString(row["traitId"])
		if traitID == "" {
			traitID = jsString(row["characterid"])
		}
		name := tftCleanText(row["name"])
		if traitID == "" || name == "" {
			continue
		}
		picture := jsString(row["imagePath"])
		level := tftRecord(row["level"])
		colors := jsString(row["job_color_list"])
		if colors == "" {
			colors = jsString(row["race_color_list"])
		}
		colorByThreshold := tftColorPairs(colors)
		thresholds := make([]string, 0, len(level))
		for key := range level {
			thresholds = append(thresholds, key)
		}
		sort.SliceStable(thresholds, func(i, j int) bool {
			return jsNumber(thresholds[i]) < jsNumber(thresholds[j])
		})
		heroIDs := heroesByTrait[traitID]
		if heroIDs == nil {
			heroIDs = []string{}
		}
		for _, threshold := range thresholds {
			key := traitID + "|" + threshold
			entries[key] = OfficialSeasonEntry{
				"id":          key,
				"checkId":     traitID,
				"name":        name,
				"picture":     picture,
				"icon":        picture,
				"level":       threshold,
				"num":         threshold,
				"color":       colorByThreshold[threshold],
				"desc":        tftCleanText(row["introduce"]),
				"realDesc":    tftCleanText(level[threshold]),
				"traitId":     traitID,
				"characterid": jsString(row["characterid"]),
				"kind":        jsString(row["kind"]),
				"levels":      thresholds,
				"heroIds":     heroIDs,
				"url":         picture,
			}
		}
	}
	return entries
}

func TftSeason(ctx context.Context, force bool) (TftSeasonResult, error) {
	if force {
		tftStaticRowsCache.reset()
		tftStaticIndexCache.reset()
	}
	chessRows, err := tftStaticRowsOf(ctx, tftKindChess)
	if err != nil {
		return TftSeasonResult{}, err
	}
	equipRows, err := tftStaticRowsOf(ctx, tftKindEquips)
	if err != nil {
		return TftSeasonResult{}, err
	}
	hexRows, err := tftStaticRowsOf(ctx, tftKindHexes)
	if err != nil {
		return TftSeasonResult{}, err
	}
	jobRows, err := tftStaticRowsOf(ctx, tftKindJobs)
	if err != nil {
		return TftSeasonResult{}, err
	}
	raceRows, err := tftStaticRowsOf(ctx, tftKindRaces)
	if err != nil {
		return TftSeasonResult{}, err
	}
	configRows, err := tftStaticRowsOf(ctx, tftKindVersionConfig)
	if err != nil {
		return TftSeasonResult{}, err
	}
	index := &tftStaticIndex{
		hero:  tftBuildHeroIndex(chessRows),
		equip: tftBuildEquipIndex(equipRows),
		trait: tftBuildTraitIndex(jobRows, raceRows),
		hex:   tftBuildHexIndex(hexRows),
	}
	seasons := make([]TftSeasonInfo, 0, len(configRows))
	for _, row := range configRows {
		versions := make([]string, 0, 4)
		for _, item := range tftAnyList(row["arrVersionLimit"]) {
			versions = append(versions, jsString(item))
		}
		preVersion := false
		if flag, ok := row["booleanPreVersion"].(bool); ok {
			preVersion = flag
		}
		seasons = append(seasons, TftSeasonInfo{
			Season:     jsString(row["idSeason"]),
			Name:       tftCleanText(row["stringName"]),
			Versions:   versions,
			PreVersion: preVersion,
		})
	}
	current := TftSeasonInfo{Versions: []string{}}
	if len(seasons) > 0 {
		current = seasons[0]
	}
	heroes := map[string]OfficialSeasonEntry{}
	for _, row := range chessRows {
		chessID := jsString(row["chessId"])
		if chessID == "" {
			continue
		}
		file := jsString(row["name"])
		picture := ""
		if file != "" {
			picture = TftChampionImageBase + file
		}
		info, hasInfo := tftHeroInfoOf(index, chessID)
		traits := []string{}
		if hasInfo {
			traits = info.Traits
		}
		price, hasPrice := tftIntValue(row["price"])
		if !hasPrice {
			price = 0
		}
		heroes[chessID] = OfficialSeasonEntry{
			"id":             chessID,
			"name":           tftCleanText(row["displayName"]),
			"picture":        picture,
			"icon":           picture,
			"price":          price,
			"class":          jsString(row["jobIds"]),
			"species":        jsString(row["raceIds"]),
			"skillName":      tftCleanText(row["skillName"]),
			"skillDesc":      tftCleanText(row["skillIntroduce"]),
			"skillIcon":      jsString(row["skillImage"]),
			"picture_little": picture,
			"key":            jsString(row["hero_EN_name"]),
			"contentId":      chessID,
			"heroType":       jsString(row["skillType"]),
			"races":          tftSplitNames(row["races"]),
			"jobs":           tftSplitNames(row["jobs"]),
			"traits":         traits,
			"title":          tftCleanText(row["title"]),
		}
	}
	equips := map[string]OfficialSeasonEntry{}
	recipes := make([]TftRecipe, 0, 16)
	for _, row := range equipRows {
		englishName := jsString(row["englishName"])
		if englishName == "" {
			continue
		}
		typeID, hasTypeID := tftIntValue(row["type"])
		formula := make([]string, 0, 2)
		for _, item := range strings.Split(jsString(row["formula"]), ",") {
			if text := strings.TrimSpace(item); text != "" {
				formula = append(formula, text)
			}
		}
		picture := jsString(row["imagePath"])
		label := ""
		typeText := ""
		if hasTypeID {
			label = TftEquipTypeLabels[jsNumberString(typeID)]
			typeText = jsNumberString(typeID)
		}
		synthesis1 := ""
		synthesis2 := ""
		if len(formula) > 0 {
			synthesis1 = formula[0]
		}
		if len(formula) > 1 {
			synthesis2 = formula[1]
		}
		equips[englishName] = OfficialSeasonEntry{
			"id":          englishName,
			"name":        tftCleanText(row["name"]),
			"picture":     picture,
			"icon":        picture,
			"type":        label,
			"equipTypeId": typeText,
			"equipId":     jsString(row["equipId"]),
			"desc":        tftCleanText(row["effect"]),
			"basicDesc":   "",
			"effect":      tftCleanText(row["effect"]),
			"keywords":    tftCleanText(row["keywords"]),
			"synthesis1":  synthesis1,
			"synthesis2":  synthesis2,
			"formula":     formula,
			"key":         englishName,
			"isShow":      jsString(row["isShow"]),
		}
		if len(formula) > 0 {
			recipes = append(recipes, TftRecipe{
				EquipID:    englishName,
				Name:       tftCleanText(row["name"]),
				Picture:    picture,
				Components: formula,
			})
		}
	}
	traitIDByCharacter := map[string]string{}
	for _, rows := range [][]map[string]any{jobRows, raceRows} {
		for _, row := range rows {
			characterID := jsString(row["characterid"])
			numeric := jsString(row["traitId"])
			if characterID != "" && numeric != "" {
				traitIDByCharacter[characterID] = numeric
			}
		}
	}
	heroesByTrait := map[string][]string{}
	for _, row := range chessRows {
		chessID := jsString(row["chessId"])
		if chessID == "" {
			continue
		}
		for _, group := range []any{row["raceIds"], row["jobIds"]} {
			for _, entry := range strings.Split(jsString(group), ",") {
				id := strings.TrimSpace(entry)
				if id == "" {
					continue
				}
				for _, key := range []string{id, traitIDByCharacter[id]} {
					if key == "" {
						continue
					}
					list := heroesByTrait[key]
					found := false
					for _, existing := range list {
						if existing == chessID {
							found = true
							break
						}
					}
					if !found {
						heroesByTrait[key] = append(list, chessID)
					}
				}
			}
		}
	}
	traitRows := make([]map[string]any, 0, len(jobRows)+len(raceRows))
	for _, row := range jobRows {
		traitRows = append(traitRows, tftCopyRecord(row, map[string]any{"kind": "job"}))
	}
	for _, row := range raceRows {
		traitRows = append(traitRows, tftCopyRecord(row, map[string]any{"kind": "race"}))
	}
	traits := tftSeasonTraitEntries(traitRows, heroesByTrait)
	hexes := map[string]OfficialSeasonEntry{}
	for _, row := range hexRows {
		augment := jsString(row["augments"])
		if augment == "" {
			continue
		}
		picture := jsString(row["imgUrl"])
		level, hasLevel := tftIntValue(row["type"])
		if !hasLevel {
			level = 0
		}
		hexes[augment] = OfficialSeasonEntry{
			"id":      augment,
			"name":    tftCleanText(row["name"]),
			"picture": picture,
			"icon":    picture,
			"level":   level,
			"desc":    tftCleanText(row["description"]),
			"hexId":   jsString(row["hexId"]),
			"key":     augment,
			"isShow":  jsString(row["isShow"]),
		}
	}
	seasonNames := make([]string, 0, len(seasons))
	for _, item := range seasons {
		if item.Name != "" && len([]rune(item.Name)) >= 2 {
			seasonNames = append(seasonNames, item.Name)
		}
	}
	oldSeen := map[string]bool{}
	oldSeasonNames := make([]string, 0, len(seasonNames))
	for _, name := range seasonNames {
		if name == current.Name || strings.HasPrefix(name, current.Name) {
			continue
		}
		if oldSeen[name] {
			continue
		}
		oldSeen[name] = true
		oldSeasonNames = append(oldSeasonNames, name)
	}
	seasonName := current.Name
	if seasonName == "" {
		seasonName = "云顶之弈"
	}
	result := TftSeasonResult{
		OfficialSeason: OfficialSeason{
			Mode:            "tft",
			Season:          current.Season,
			Channel:         "tft",
			OfficialVersion: strings.Join(current.Versions, ","),
			SeasonName:      seasonName,
			Heroes:          heroes,
			Equips:          equips,
			Traits:          traits,
			Hexes:           hexes,
		},
		Seasons: seasons,
		Recipes: recipes,
	}
	if len(oldSeasonNames) > 0 {
		result.OldSeasonNames = oldSeasonNames
	}
	return result, nil
}

func tftSeasonEntryKeys(kind SeasonKind, entry OfficialSeasonEntry) []string {
	keys := []string{jsString(entry.Value("id")), tftAlphaKey(entry.Value("id"))}
	switch kind {
	case SeasonKindHero:
		keys = append(keys, jsString(entry.Value("contentId")), tftAlphaKey(entry.Value("key")), tftCleanText(entry.Value("name")))
	case SeasonKindEquip:
		keys = append(keys, tftAlphaKey(entry.Value("key")), jsString(entry.Value("equipId")), tftCleanText(entry.Value("name")))
	case SeasonKindTrait:
		keys = append(keys, tftAlphaKey(entry.Value("characterid")), jsString(entry.Value("traitId")), tftCleanText(entry.Value("name")))
	default:
		keys = append(keys, tftAlphaKey(entry.Value("key")), jsString(entry.Value("hexId")), tftCleanText(entry.Value("name")))
	}
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		if key != "" {
			out = append(out, key)
		}
	}
	return out
}

func tftSeasonEntries(season *OfficialSeason, kind SeasonKind) map[string]OfficialSeasonEntry {
	switch kind {
	case SeasonKindHero:
		return season.Heroes
	case SeasonKindEquip:
		return season.Equips
	case SeasonKindTrait:
		return season.Traits
	}
	return season.Hexes
}

func TftSeasonEntry(season *OfficialSeason, kind SeasonKind, id any) OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	entries := tftSeasonEntries(season, kind)
	raw := strings.TrimSpace(jsString(id))
	if raw == "" {
		return nil
	}
	if direct, ok := entries[raw]; ok {
		return direct
	}
	lookup := map[string]OfficialSeasonEntry{}
	for _, mapKey := range tftSortedKeys(entries) {
		entry := entries[mapKey]
		for _, key := range tftSeasonEntryKeys(kind, entry) {
			if _, exists := lookup[key]; !exists {
				lookup[key] = entry
			}
		}
	}
	if hit, ok := lookup[raw]; ok {
		return hit
	}
	if hit, ok := lookup[strings.ToUpper(raw)]; ok {
		return hit
	}
	if hit, ok := lookup[tftAlphaKey(raw)]; ok {
		return hit
	}
	return nil
}

func tftSeasonPicture(season *OfficialSeason, kind SeasonKind, id any, iconFirst bool) string {
	entry := TftSeasonEntry(season, kind, id)
	if entry == nil {
		return ""
	}
	picture := entry.Picture()
	icon := entry.Icon()
	if iconFirst {
		if icon != "" {
			return icon
		}
		return picture
	}
	if picture != "" {
		return picture
	}
	return icon
}

func TftSeasonHeroPicture(season *OfficialSeason, id any) string {
	return tftSeasonPicture(season, SeasonKindHero, id, false)
}

func TftSeasonEquipPicture(season *OfficialSeason, id any) string {
	return tftSeasonPicture(season, SeasonKindEquip, id, false)
}

func TftSeasonTraitPicture(season *OfficialSeason, id any) string {
	return tftSeasonPicture(season, SeasonKindTrait, id, false)
}

func TftSeasonHexPicture(season *OfficialSeason, id any) string {
	return tftSeasonPicture(season, SeasonKindHex, id, true)
}

func TftSeasonEntryName(season *OfficialSeason, kind SeasonKind, id any, fallback string) string {
	entry := TftSeasonEntry(season, kind, id)
	if entry != nil {
		if name := entry.Name(); name != "" {
			return name
		}
	}
	if fallback != "" {
		return fallback
	}
	return jsString(id)
}

type TftExplorerChoice struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type TftExplorerChoiceSet struct {
	Hero    []TftExplorerChoice `json:"hero"`
	Equip   []TftExplorerChoice `json:"equip"`
	Trait   []TftExplorerChoice `json:"trait"`
	Augment []TftExplorerChoice `json:"augment"`
}

type TftFilterOption struct {
	Type string `json:"type"`
	Key  string `json:"key"`
}

func tftChoiceList(entries map[string]OfficialSeasonEntry, keyField string) []TftExplorerChoice {
	byKey := map[string]TftExplorerChoice{}
	order := make([]string, 0, len(entries))
	for _, mapKey := range tftSortedKeys(entries) {
		entry := entries[mapKey]
		key := strings.TrimSpace(jsString(entry.Value(keyField)))
		name := tftCleanText(entry.Value("name"))
		if key == "" || name == "" {
			continue
		}
		if _, exists := byKey[key]; exists {
			continue
		}
		byKey[key] = TftExplorerChoice{Key: key, Name: name}
		order = append(order, key)
	}
	out := make([]TftExplorerChoice, 0, len(order))
	for _, key := range order {
		out = append(out, byKey[key])
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

func TftExplorerChoices(season *OfficialSeason) TftExplorerChoiceSet {
	if season == nil {
		return TftExplorerChoiceSet{
			Hero:    []TftExplorerChoice{},
			Equip:   []TftExplorerChoice{},
			Trait:   []TftExplorerChoice{},
			Augment: []TftExplorerChoice{},
		}
	}
	return TftExplorerChoiceSet{
		Hero:    tftChoiceList(season.Heroes, "key"),
		Equip:   tftChoiceList(season.Equips, "key"),
		Trait:   tftChoiceList(season.Traits, "characterid"),
		Augment: tftChoiceList(season.Hexes, "key"),
	}
}

func TftFilterOptions(selection ExplorerSelection) []TftFilterOption {
	out := make([]TftFilterOption, 0, 8)
	push := func(kind string, targets []ExplorerTarget) {
		for _, target := range targets {
			key := strings.TrimSpace(jsString(target.ID))
			if key != "" {
				out = append(out, TftFilterOption{Type: kind, Key: key})
			}
		}
	}
	push("hero", selection.Heroes)
	push("equip", selection.Equips)
	push("trait", selection.Traits)
	push("augment", selection.Hexes)
	return out
}

type TftExplorerResult struct {
	SetID       int               `json:"setId"`
	GameVersion string            `json:"gameVersion"`
	Overview    *ExplorerOverview `json:"overview"`
	Comps       []TftCompSummary  `json:"comps"`
}

func tftExplorerOverviewOf(rows []map[string]any) *ExplorerOverview {
	sample := 0.0
	placement := 0.0
	placementWeight := 0.0
	top4 := 0.0
	top1 := 0.0
	for _, row := range rows {
		count, hasCount := tftIntValue(row["comp_s"])
		if !hasCount {
			count = 0
		}
		if count <= 0 {
			continue
		}
		sample += count
		if value, ok := tftIntValue(row["top4_cnt"]); ok {
			top4 += value
		}
		if value, ok := tftIntValue(row["top1_cnt"]); ok {
			top1 += value
		}
		if rank, ok := tftNumber(row["avg_rank"]); ok {
			placement += rank * count
			placementWeight += count
		}
	}
	if sample <= 0 {
		return nil
	}
	overview := &ExplorerOverview{
		BattleCount: Num(sample),
		Top4Rate:    Num(tftRound(top4/sample*100, 1)),
		TopRate:     Num(tftRound(top1/sample*100, 1)),
	}
	if placementWeight > 0 {
		overview.AvgPlacement = Num(tftRound(placement/placementWeight, 3))
	}
	return overview
}

func TftExplorer(ctx context.Context, selection ExplorerSelection, options TftWindowOptions) (TftExplorerResult, error) {
	window, err := TftResolveWindow(ctx, options)
	if err != nil {
		return TftExplorerResult{}, err
	}
	filters := TftFilterOptions(selection)
	filterText := ""
	if len(filters) > 0 {
		encoded, encodeErr := json.Marshal(filters)
		if encodeErr != nil {
			return TftExplorerResult{}, encodeErr
		}
		filterText = string(encoded)
	}
	params := tftWithParams(tftCubeParams(window.Version, window.Date, window.Date), map[string]string{
		"filterOptions": filterText,
		"minSampleSize": "10",
		"limit":         "100",
	})
	data, err := tftCachedProxy(ctx, TftAliasLineupRank, params, tftStatTTL, TftVersionID)
	if err != nil {
		return TftExplorerResult{}, err
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftExplorerResult{}, err
	}
	rows := tftRecords(data)
	comps := make([]TftCompSummary, 0, len(rows))
	for _, row := range rows {
		comps = append(comps, tftCompSummaryOf(index, row))
	}
	return TftExplorerResult{
		SetID:       0,
		GameVersion: window.Version,
		Overview:    tftExplorerOverviewOf(rows),
		Comps:       comps,
	}, nil
}
