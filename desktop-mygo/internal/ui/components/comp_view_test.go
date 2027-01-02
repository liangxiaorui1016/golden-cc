package components

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func TestHeroSortOrder(t *testing.T) {
	heroes := []data.HeroRef{
		{ID: "a", HeroName: "附件", Price: data.Num(5)},
		{ID: "b", HeroName: "核心", IsCore: true, Price: data.Num(2)},
		{ID: "c", HeroName: "主C", IsCarry: true, Price: data.Num(1)},
		{ID: "d", HeroName: "核心五费", IsCore: true, Price: data.Num(5)},
	}
	sorted := HeroSort(heroes)
	want := []string{"c", "d", "b", "a"}
	for i, id := range want {
		if string(sorted[i].ID) != id {
			t.Fatalf("sort order = %v, want %v", heroIDs(sorted), want)
		}
	}
	if string(heroes[0].ID) != "a" {
		t.Error("HeroSort must not mutate its input")
	}
}

func heroIDs(heroes []data.HeroRef) []string {
	out := make([]string, 0, len(heroes))
	for _, hero := range heroes {
		out = append(out, string(hero.ID))
	}
	return out
}

func TestGearByCompHeroDedupes(t *testing.T) {
	gearMap := GearByCompHero([]data.EquipRef{
		{CompHeroID: "h1", EquipID: "1"},
		{CompHeroID: "h1", EquipID: "1"},
		{CompHeroID: "h1", EquipID: "2"},
		{HeroID: "h2", EquipID: "3"},
	})
	if len(gearMap["h1"]) != 2 || gearMap["h1"][1] != "2" {
		t.Errorf("h1 gears = %v", gearMap["h1"])
	}
	if len(gearMap["h2"]) != 1 || gearMap["h2"][0] != "3" {
		t.Errorf("h2 gears = %v", gearMap["h2"])
	}
}

func TestHeroGearsCapsAtThreeWithNames(t *testing.T) {
	season := testSeason()
	gearMap := map[string][]string{"h1": {"1", "2"}, "7553": {"1", "2", "9"}}
	gears := HeroGears(data.HeroRef{ID: "h1", HeroID: "7553"}, gearMap, season)
	if len(gears) != 3 {
		t.Fatalf("gears = %d, want 3", len(gears))
	}
	if gears[0].Key != "1" || gears[0].Name != "暴风大剑" {
		t.Errorf("gear 0 = %+v", gears[0])
	}
	if gears[2].Key != "9" || gears[2].Name != "装备 9" {
		t.Errorf("gear 2 = %+v", gears[2])
	}
}

func TestBoardUnitsFromComp(t *testing.T) {
	season := testSeason()
	comp := data.CompDetail{
		CompSummary: data.CompSummary{
			CompID: "c1",
			Name:   "天选骑士",
			Heroes: []data.HeroRef{
				{ID: "h1", HeroID: "7553", HeroName: "瑟提", Position: "2,3", Price: data.Num(3), HeroStarNum: data.Num(2), IsCarry: true},
			},
			Equips: []data.EquipRef{{CompHeroID: "h1", EquipID: "1"}},
		},
	}
	units := BoardUnitsFromComp(comp, season)
	if len(units) != 1 {
		t.Fatalf("units = %d", len(units))
	}
	unit := units[0]
	if unit.Key != "h1" || unit.ID != "7553" || unit.Position != "2,3" || unit.Name != "瑟提" {
		t.Errorf("unit = %+v", unit)
	}
	if unit.Price != 3 || unit.Star != 2 || !unit.IsCarry {
		t.Errorf("unit stats = %+v", unit)
	}
	if len(unit.Items) != 1 || unit.Items[0].Name != "暴风大剑" {
		t.Errorf("unit items = %+v", unit.Items)
	}
}

func TestBoardUnitsFromOfficial(t *testing.T) {
	season := testSeason()
	units := BoardUnitsFromOfficial([]data.OfficialLineupUnit{
		{HeroID: "17553", Location: "1,1", EquipmentID: "1, 2", IsCarryHero: true, IDInLineup: data.Num(1)},
		{HeroID: "9999", Location: "4,7"},
	}, season)
	if len(units) != 2 {
		t.Fatalf("units = %d", len(units))
	}
	first := units[0]
	if first.Key != "1-0" || first.Name != "瑟提" || first.Position != "1,1" || !first.IsCarry {
		t.Errorf("first unit = %+v", first)
	}
	if len(first.Items) != 2 || first.Items[1].Name != "无尽之刃" {
		t.Errorf("first items = %+v", first.Items)
	}
	second := units[1]
	if second.Key != "9999-1" || second.Name != "英雄 9999" {
		t.Errorf("second unit = %+v", second)
	}
}

func TestBoardUnitsFromOfficialNormalizesTftLocation(t *testing.T) {
	data.SetPlatformSource(nil)
	jcc := BoardUnitsFromOfficial([]data.OfficialLineupUnit{{HeroID: "17553", Location: "5,2"}}, nil)
	if len(jcc) != 1 || jcc[0].Position != "5,2" {
		t.Fatalf("金铲铲官方站位不该改写：%+v", jcc)
	}
	useTftPlatform(t)
	units := BoardUnitsFromOfficial([]data.OfficialLineupUnit{
		{HeroID: "100593", Location: "1,3"},
		{HeroID: "100602", Location: "5,2"},
		{HeroID: "100639", Location: " 3 ; 6 "},
		{HeroID: "100611"},
	}, nil)
	if len(units) != 4 {
		t.Fatalf("units = %d", len(units))
	}
	if units[0].Position != "1,3" || units[2].Position != "3,6" {
		t.Errorf("云顶官方站位未保留合法坐标：%+v %+v", units[0], units[2])
	}
	if units[1].Position != "" || units[3].Position != "" {
		t.Errorf("云顶官方越界坐标应丢弃：%+v %+v", units[1], units[3])
	}
}

func TestWithBoardPositionsKeepsJccBoard(t *testing.T) {
	data.SetPlatformSource(nil)
	units := []BoardUnit{
		{Key: "a", ID: "17553", Position: "2,3"},
		{Key: "b", ID: "15563"},
	}
	cells := map[string]string{"15563": "1,1"}
	got := WithBoardPositions(units, cells)
	if len(got) != 2 || got[0].Position != "2,3" || got[1].Position != "" {
		t.Fatalf("金铲铲不该补默认阵型：%+v", got)
	}
}

func TestWithBoardPositionsFillsTftFormation(t *testing.T) {
	useTftPlatform(t)
	units := []BoardUnit{
		{Key: "a", ID: "100593"},
		{Key: "b", ID: "100602"},
		{Key: "c", ID: "100639"},
		{Key: "d", ID: "100611"},
		{Key: "e", ID: "100646"},
	}
	cells := map[string]string{"100593": "2,5", "100602": "3,7", "100639": "1,1"}
	got := WithBoardPositions(units, cells)
	want := []string{"2,5", "3,7", "1,1", "1,2", "1,3"}
	for index, position := range want {
		if got[index].Position != position {
			t.Fatalf("unit %d position = %q, want %q (%+v)", index, got[index].Position, position, got)
		}
	}
	if units[0].Position != "" {
		t.Errorf("WithBoardPositions must not mutate its input")
	}
}

func TestWithBoardPositionsSkipsTakenCells(t *testing.T) {
	useTftPlatform(t)
	units := []BoardUnit{
		{Key: "a", ID: "100593", Position: "2,5"},
		{Key: "b", ID: "100602"},
		{Key: "c", ID: "100639"},
	}
	cells := map[string]string{"100602": "2,5", "100639": "2,5"}
	got := WithBoardPositions(units, cells)
	want := []string{"2,5", "1,1", "1,2"}
	for index, position := range want {
		if got[index].Position != position {
			t.Fatalf("unit %d position = %q, want %q", index, got[index].Position, position)
		}
	}
}

func TestWithBoardPositionsIgnoresUnitsWithoutID(t *testing.T) {
	useTftPlatform(t)
	got := WithBoardPositions([]BoardUnit{{Key: "a"}, {Key: "b"}}, map[string]string{"": "1,1"})
	if len(got) != 2 || got[0].Position != "1,1" || got[1].Position != "1,2" {
		t.Fatalf("空 ID 应按顺序补位：%+v", got)
	}
}

func TestBoardUnitsFromCompTftUsesPositionCells(t *testing.T) {
	useTftPlatform(t)
	comp := data.CompDetail{
		CompSummary: data.CompSummary{
			CompID: "t1",
			Name:   "K/DA 大触打击乐 花式射手 德莱文",
			Heroes: []data.HeroRef{
				{ID: "100587", HeroID: "100587", HeroName: "德莱文", Price: data.Num(3), IsCarry: true, IsCore: true},
				{ID: "100604", HeroID: "100604", HeroName: "卡莎", Price: data.Num(4), IsCore: true},
				{ID: "100649", HeroID: "100649", HeroName: "崔斯特", Price: data.Num(5), IsCore: true},
				{ID: "100584", HeroID: "100584", HeroName: "布隆", Price: data.Num(1), IsCore: true},
			},
		},
	}
	cells := data.TftPositionCells(data.TftCompPositionResult{
		Positions: []data.TftChampionPosition{
			{HeroID: "100587", Spots: []data.TftPositionSpot{{Rank: data.Num(1), X: data.Num(7), Y: data.Num(1), UseRate: data.Num(34.81)}}},
		},
		FinalPositions: []data.TftFinalPosition{
			{HeroID: "100604", X: data.Num(6), Y: data.Num(1)},
			{HeroID: "100649", X: data.Num(2), Y: data.Num(4)},
		},
	})
	units := WithBoardPositions(BoardUnitsFromComp(comp, nil), cells)
	want := []string{"4,7", "4,6", "1,2", "1,1"}
	if len(units) != len(want) {
		t.Fatalf("units = %d, want %d", len(units), len(want))
	}
	for index, position := range want {
		if units[index].Position != position {
			t.Fatalf("unit %s position = %q, want %q (%+v)", units[index].Name, units[index].Position, position, units)
		}
	}
	if units[0].ID != "100587" || units[0].Name != "德莱文" || !units[0].IsCarry {
		t.Errorf("unit 0 = %+v", units[0])
	}
}

func useTftPlatform(t *testing.T) {
	t.Helper()
	data.SetPlatformSource(func() data.Platform { return data.PlatformTft })
	t.Cleanup(func() { data.SetPlatformSource(nil) })
}

func TestLineupViews(t *testing.T) {
	lineup := data.OfficialLineup{
		ID:   "l1",
		Name: "官方阵容",
		Detail: data.OfficialLineupDetail{
			LevelMap: map[string][]data.OfficialLineupUnit{
				"6": {{HeroID: "17553", Location: "1,1"}},
				"8": {{HeroID: "10001", Location: "3,3"}},
			},
			HeroLocation: []data.OfficialLineupUnit{{HeroID: "17553", Location: "2,2"}},
			Hexbuff:      data.OfficialLineupHexBuff{Recomm: "900, 901", Replace: "902"},
		},
	}
	levels := LineupLevels(lineup)
	if len(levels) != 6 || levels[0].Level != "4" || levels[5].Level != "9" {
		t.Fatalf("levels = %+v", levels)
	}
	if len(levels[2].Units) != 1 {
		t.Errorf("level 6 units = %d", len(levels[2].Units))
	}
	main := LineupMainUnits(lineup)
	if len(main) != 1 || string(main[0].HeroID) != "10001" {
		t.Errorf("main units = %+v", main)
	}
	if ids := LineupHexIDs(lineup); len(ids) != 2 || ids[0] != "900" {
		t.Errorf("hex ids = %v", ids)
	}
	if ids := LineupReplaceHexIDs(lineup); len(ids) != 1 || ids[0] != "902" {
		t.Errorf("replace hex ids = %v", ids)
	}
}

func TestLineupMainUnitsFallsBackToHeroLocation(t *testing.T) {
	lineup := data.OfficialLineup{
		Detail: data.OfficialLineupDetail{
			HeroLocation: []data.OfficialLineupUnit{{HeroID: "17553", Location: "9,9"}},
		},
	}
	main := LineupMainUnits(lineup)
	if len(main) != 1 || main[0].Location != "9,9" {
		t.Fatalf("main units = %+v", main)
	}
}

func TestOfficialNamesAndLabels(t *testing.T) {
	season := testSeason()
	if got := OfficialHeroName(season, "17553"); got != "瑟提" {
		t.Errorf("hero name = %q", got)
	}
	if got := OfficialHeroName(season, "404"); got != "英雄 404" {
		t.Errorf("hero fallback = %q", got)
	}
	if got := OfficialTraitName(season, "10"); got != "神谕者" {
		t.Errorf("trait name = %q", got)
	}
	if got := OfficialEquipName(season, "2"); got != "无尽之刃" {
		t.Errorf("equip name = %q", got)
	}
	if got := OfficialHexName(season, "900"); got != "珠光莲花" {
		t.Errorf("hex name = %q", got)
	}
	if got := OfficialHexName(nil, "900"); got != "海克斯 900" {
		t.Errorf("nil season hex name = %q", got)
	}
	labels := []struct {
		hero data.CompHeroStat
		want string
	}{
		{data.CompHeroStat{HeroRef: data.HeroRef{IsCarry: true}}, "主C"},
		{data.CompHeroStat{HeroRef: data.HeroRef{IsSubCarry: true}}, "副C"},
		{data.CompHeroStat{HeroRef: data.HeroRef{IsCore: true}}, "核心"},
		{data.CompHeroStat{}, "挂件"},
	}
	for _, c := range labels {
		if got := CompHeroLabel(c.hero); got != c.want {
			t.Errorf("label = %q, want %q", got, c.want)
		}
	}
}

func TestHeroPictureBothIDForms(t *testing.T) {
	season := &data.OfficialSeason{
		Heroes: map[string]data.OfficialSeasonEntry{
			"17553": {"picture": "hero.png", "name": "娑娜", "price": float64(5)},
			"15563": {"icon": "hero-icon.png", "name": "盖伦", "price": float64(4)},
		},
	}
	if got := HeroPicture(season, "17553"); got != "hero.png" {
		t.Errorf("picture by official id = %q, want hero.png", got)
	}
	if got := HeroPicture(season, "7553"); got != "hero.png" {
		t.Errorf("picture by base id = %q, want hero.png", got)
	}
	if got := HeroPicture(season, "5563"); got != "hero-icon.png" {
		t.Errorf("icon fallback by base id = %q, want hero-icon.png", got)
	}
	if got := HeroPicture(season, ""); got != "" {
		t.Errorf("empty hero id picture = %q", got)
	}
	if got := HeroPicture(season, "404"); got != "" {
		t.Errorf("missing hero picture = %q", got)
	}
	if got := HeroPicture(nil, "17553"); got != "" {
		t.Errorf("nil season picture = %q", got)
	}
	if got := HeroSeasonEntry(season, "17553"); got.Picture() != "hero.png" {
		t.Errorf("entry by official id = %v", got)
	}
	if got := HeroSeasonEntry(season, "7553"); got.Num("price") != 5 {
		t.Errorf("entry price by base id = %v", got.Num("price"))
	}
	if got := HeroSeasonEntry(season, "5563"); got.Num("price") != 4 {
		t.Errorf("entry price by base id = %v", got.Num("price"))
	}
	if got := HeroSeasonEntry(season, "404"); got != nil {
		t.Errorf("missing hero entry = %v", got)
	}
	if got := OfficialHeroName(season, "7553"); got != "娑娜" {
		t.Errorf("hero name by base id = %q", got)
	}
	if got := OfficialHeroName(season, "17553"); got != "娑娜" {
		t.Errorf("hero name by official id = %q", got)
	}
}

func TestPictureHelpers(t *testing.T) {
	season := &data.OfficialSeason{
		Heroes: map[string]data.OfficialSeasonEntry{
			"17553": {"picture": "hero.png"},
			"10001": {"icon": "hero-icon.png"},
		},
		Equips: map[string]data.OfficialSeasonEntry{"1": {"picture": "equip.png"}},
		Traits: map[string]data.OfficialSeasonEntry{"10": {"icon": "trait.png"}},
		Hexes:  map[string]data.OfficialSeasonEntry{"900": {"icon": "hex.png"}},
	}
	if got := HeroPicture(season, "7553"); got != "hero.png" {
		t.Errorf("hero picture = %q", got)
	}
	if got := HeroPicture(season, "1"); got != "" {
		t.Errorf("hero picture by official id = %q", got)
	}
	if got := EquipPicture(season, "1"); got != "equip.png" {
		t.Errorf("equip picture = %q", got)
	}
	if got := TraitPicture(season, "10"); got != "trait.png" {
		t.Errorf("trait picture = %q", got)
	}
	if got := HexPicture(season, "900"); got != "hex.png" {
		t.Errorf("hex picture = %q", got)
	}
	if got := TraitPicture(nil, "10"); got != "" {
		t.Errorf("nil season picture = %q", got)
	}
	if got := CompHeroPicture(data.HeroRef{HeroID: "7553"}, season); got != "hero.png" {
		t.Errorf("comp hero picture = %q", got)
	}
	if got := CompTraitPicture("10", season); got != "trait.png" {
		t.Errorf("comp trait picture = %q", got)
	}
}

func TestBuildCompView(t *testing.T) {
	view := BuildCompView(data.CompSummary{
		Heroes: []data.HeroRef{
			{ID: "a", Price: data.Num(1)},
			{ID: "b", IsCarry: true, Price: data.Num(2)},
		},
		Equips: []data.EquipRef{{CompHeroID: "b", EquipID: "1"}},
	})
	if len(view.SortedHeroes) != 2 || string(view.SortedHeroes[0].ID) != "b" {
		t.Errorf("sorted heroes = %v", heroIDs(view.SortedHeroes))
	}
	if len(view.GearMap["b"]) != 1 {
		t.Errorf("gear map = %v", view.GearMap)
	}
	if got := Glyph("瑟提"); got != "瑟" {
		t.Errorf("glyph = %q", got)
	}
}
