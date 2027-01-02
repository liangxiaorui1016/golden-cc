package overlay

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	heroPic  = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/hero/s19_head_sona.png"
	equipPic = "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/1001.png"
	traitPic = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon.png"
)

func seasonFixture() *data.OfficialSeason {
	return &data.OfficialSeason{
		Heroes: map[string]data.OfficialSeasonEntry{
			"17553": {"id": "17553", "name": "娑娜", "picture": heroPic, "price": "5", "class": "355", "species": "506"},
			"15563": {"id": "15563", "name": "盖伦", "picture": heroPic, "price": "4", "class": "353", "species": "506"},
			"12563": {"id": "12563", "name": "蕾欧娜", "picture": heroPic, "price": "2", "class": "353|355", "species": "507"},
			"13559": {"id": "13559", "name": "卡莎", "picture": heroPic, "price": "4", "class": "355", "species": "509"},
		},
		Equips: map[string]data.OfficialSeasonEntry{
			"1001": {"id": "1001", "name": "暴风之剑", "picture": equipPic, "type": "基础装备", "synthesis1": "0", "synthesis2": "0"},
			"1002": {"id": "1002", "name": "反曲之弓", "picture": equipPic, "type": "基础装备", "synthesis1": "0", "synthesis2": "0"},
			"1004": {"id": "1004", "name": "女神之泪", "picture": equipPic, "type": "基础装备", "synthesis1": "0", "synthesis2": "0"},
			"1006": {"id": "1006", "name": "负极斗篷", "picture": equipPic, "type": "基础装备", "synthesis1": "0", "synthesis2": "0"},
			"2006": {"id": "2006", "name": "汲取剑", "picture": equipPic, "type": "成型装备", "synthesis1": "1001", "synthesis2": "1006"},
			"2010": {"id": "2010", "name": "鬼索的狂暴之刃", "picture": equipPic, "type": "成型装备", "synthesis1": "1002", "synthesis2": "1001"},
			"2022": {"id": "2022", "name": "蓝霸符", "picture": equipPic, "type": "成型装备", "synthesis1": "1004", "synthesis2": "1004"},
		},
		Traits: map[string]data.OfficialSeasonEntry{
			"85760101": {"id": "85760101", "checkId": "506", "name": "爵士乐", "level": "1", "num": "2", "numList": "2|3|4", "picture": traitPic},
			"85760102": {"id": "85760102", "checkId": "506", "name": "爵士乐", "level": "2", "num": "3", "numList": "2|3|4", "picture": traitPic},
			"85760103": {"id": "85760103", "checkId": "506", "name": "爵士乐", "level": "3", "num": "4", "numList": "2|3|4", "picture": traitPic},
			"84770101": {"id": "84770101", "checkId": "353", "name": "护卫", "level": "1", "num": "2", "numList": "2|4|6", "picture": traitPic},
			"84770102": {"id": "84770102", "checkId": "353", "name": "护卫", "level": "2", "num": "4", "numList": "2|4|6", "picture": traitPic},
			"85630101": {"id": "85630101", "checkId": "507", "name": "K/DA", "level": "1", "num": "3", "numList": "3|5|7", "picture": traitPic},
			"85630701": {"id": "85630701", "checkId": "599", "name": "大魔王", "level": "1", "num": "1", "numList": "1", "picture": traitPic},
		},
		Hexes: map[string]data.OfficialSeasonEntry{
			"3008": {"id": "3008", "name": "升级咯！", "icon": traitPic},
		},
	}
}

func detailFixture() data.CompDetail {
	return data.CompDetail{
		CompSummary: data.CompSummary{
			CompID: "150",
			Name:   "琴女17",
			Heroes: []data.HeroRef{
				{ID: "2631", HeroID: "7553", HeroName: "娑娜", IsCarry: true, IsCore: true, Price: data.Num(5), Position: "4,3"},
				{ID: "2632", HeroID: "5563", HeroName: "盖伦", IsCore: true, Price: data.Num(4), HeroStarNum: data.Num(2), Position: "1,4"},
				{ID: "2419", HeroID: "2563", HeroName: "蕾欧娜", Price: data.Num(2), HeroStarNum: data.Num(3), Position: "1,2"},
				{ID: "9008", HeroID: "3559", HeroName: "卡莎", IsSubCarry: true, Price: data.Num(4), Position: "4,6"},
			},
			Traits: []data.TraitRef{
				{ID: "85760102", Name: "爵士乐"},
				{ID: "84770101", Name: "护卫"},
				{ID: "85630101", Name: "K/DA"},
				{ID: "85630701", Name: "大魔王"},
			},
			Equips: []data.EquipRef{
				{HeroID: "7553", EquipID: "2022", CompHeroID: "2631"},
				{HeroID: "7553", EquipID: "2010", CompHeroID: "2631"},
				{HeroID: "5563", EquipID: "2006", CompHeroID: "2632"},
				{HeroID: "2563", EquipID: "2022", CompHeroID: "2419"},
			},
			Conditions:   []any{map[string]any{"type": "hex", "value": float64(3008)}},
			Top4Rate:     data.Num(60.7),
			TopRate:      data.Num(42.27),
			PickRate:     data.Num(0.26),
			AvgPlacement: data.Num(3.7),
			SampleCount:  data.Num(4471),
			Tier:         "S",
		},
		PlacementDistribution: []data.PlaceDistEntry{{Ranking: 1, Count: 1890}, {Ranking: 2, Count: 363}},
	}
}

func withoutFlags(detail data.CompDetail) data.CompDetail {
	heroes := make([]data.HeroRef, 0, len(detail.Heroes))
	for _, hero := range detail.Heroes {
		hero.IsCarry = false
		hero.IsSubCarry = false
		heroes = append(heroes, hero)
	}
	detail.Heroes = heroes
	return detail
}

func TestStatsFillsFourCells(t *testing.T) {
	stats := Stats(nil)
	if len(stats) != 0 {
		t.Fatalf("nil detail stats = %+v", stats)
	}
	detail := detailFixture()
	got := Stats(&detail)
	want := []Stat{
		{Label: "均排", Value: "3.70"},
		{Label: "前四", Value: "60.7%"},
		{Label: "登顶", Value: "42.3%"},
		{Label: "登场", Value: "0.26/8"},
	}
	if len(got) != len(want) {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
	for index, stat := range want {
		if got[index] != stat {
			t.Errorf("stat %d = %+v, want %+v", index, got[index], stat)
		}
	}
	empty := data.CompDetail{}
	if len(Stats(&empty)) != 0 {
		t.Errorf("empty detail should give no stat, got %+v", Stats(&empty))
	}
}

func TestStatsTftPickRatePercent(t *testing.T) {
	data.SetPlatformSource(func() data.Platform { return data.PlatformTft })
	t.Cleanup(func() { data.SetPlatformSource(nil) })
	detail := detailFixture()
	detail.PickRate = data.Num(26.34)
	got := Stats(&detail)
	if len(got) != 4 {
		t.Fatalf("tft stats = %+v", got)
	}
	if got[3].Label != "登场" || got[3].Value != "26.3%" {
		t.Errorf("tft 登场 = %+v, want 26.3%%", got[3])
	}
}

func TestItemPrioritySkipsBasicsAndSorts(t *testing.T) {
	equips := []data.CompEquipStat{
		{EquipID: "1002", Name: "反曲之弓", Type: "基础装备", SampleCount: data.Num(4200)},
		{EquipID: "2022", Name: "蓝霸符", Type: "成型装备", SampleCount: data.Num(2675)},
		{EquipID: "2010", Name: "鬼索的狂暴之刃", Type: "成型装备", SampleCount: data.Num(2410)},
		{EquipID: "2038", Name: "珠光护手", Type: "神器装备", SampleCount: data.Num(1320)},
	}
	got := ItemPriority(equips, 0)
	if len(got) != 3 {
		t.Fatalf("priority = %+v", got)
	}
	if got[0].Name != "蓝霸符" || got[1].Name != "鬼索的狂暴之刃" || got[2].Name != "珠光护手" {
		t.Errorf("order = %q, %q, %q", got[0].Name, got[1].Name, got[2].Name)
	}
	for _, equip := range got {
		if equip.Type == "基础装备" || equip.Type == "转职纹章" {
			t.Errorf("priority kept %q", equip.Type)
		}
	}
	if limited := ItemPriority(equips, 2); len(limited) != 2 {
		t.Errorf("limit ignored: %+v", limited)
	}
	onlyBasics := []data.CompEquipStat{{EquipID: "1001", Name: "暴风之剑", Type: "基础装备", SampleCount: data.Num(9)}}
	if fallback := ItemPriority(onlyBasics, 0); len(fallback) != 1 || fallback[0].Name != "暴风之剑" {
		t.Errorf("fallback = %+v", fallback)
	}
}

func TestPriorityBasicsCountsSynthesis(t *testing.T) {
	season := seasonFixture()
	detail := detailFixture()
	got := PriorityBasics(season, detail.Equips)
	if len(got) == 0 {
		t.Fatal("no basic equip counted")
	}
	counts := map[string]int{}
	for _, item := range got {
		counts[item.ID] = item.Count
		if item.Name == "" || item.Picture == "" {
			t.Errorf("basic %q missing name or picture: %+v", item.ID, item)
		}
	}
	if counts["1001"] != 2 || counts["1006"] != 1 || counts["1002"] != 1 || counts["1004"] != 4 {
		t.Fatalf("counts = %v", counts)
	}
	if got[0].ID != "1004" || got[0].Name != "女神之泪" {
		t.Errorf("first basic = %+v", got[0])
	}
	if got[0].Count < got[len(got)-1].Count {
		t.Errorf("not sorted by count: %+v", got)
	}
	if none := PriorityBasics(nil, detail.Equips); len(none) != 0 {
		t.Errorf("nil season = %+v", none)
	}
}

func TestGearCarriesWithoutFlags(t *testing.T) {
	detail := withoutFlags(detailFixture())
	got := GearCarries(detail)
	want := []string{"2631", "2632", "2419"}
	if len(got) != len(want) {
		t.Fatalf("carries = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("carries = %v, want %v", got, want)
		}
	}
}

func TestGearCarriesFallsBackToEquipHeroID(t *testing.T) {
	detail := withoutFlags(detailFixture())
	detail.Equips = []data.EquipRef{
		{HeroID: "7553", EquipID: "2022"},
		{HeroID: "7553", EquipID: "2010"},
		{HeroID: "5563", EquipID: "2006"},
	}
	got := GearCarries(detail)
	if len(got) != 2 || got[0] != "2631" || got[1] != "2632" {
		t.Fatalf("carries = %v", got)
	}
	detail.Equips = nil
	if empty := GearCarries(detail); len(empty) != 0 {
		t.Errorf("no equip carries = %v", empty)
	}
}

func TestCarryCardsPreferFlagsAndOrderRoles(t *testing.T) {
	detail := detailFixture()
	units := boardUnits(detail)
	flagged := CarryCards(detail, units)
	if len(flagged) != 2 {
		t.Fatalf("flagged carries = %+v", flagged)
	}
	if flagged[0].Unit.Name != "娑娜" || flagged[0].Role != "主C" {
		t.Errorf("first carry = %+v", flagged[0])
	}
	if flagged[1].Unit.Name != "卡莎" || flagged[1].Role != "副C" {
		t.Errorf("second carry = %+v", flagged[1])
	}
	bare := withoutFlags(detail)
	bareUnits := boardUnits(bare)
	cards := CarryCards(bare, bareUnits)
	if len(cards) != 3 {
		t.Fatalf("unflagged carries = %+v", cards)
	}
	for _, card := range cards {
		if card.Role != "主C" {
			t.Errorf("unflagged carry role = %q", card.Role)
		}
	}
	if cards[0].Unit.Name != "娑娜" || cards[1].Unit.Name != "盖伦" || cards[2].Unit.Name != "蕾欧娜" {
		t.Errorf("unflagged order = %q, %q, %q", cards[0].Unit.Name, cards[1].Unit.Name, cards[2].Unit.Name)
	}
	empty := withoutFlags(detail)
	empty.Equips = nil
	if none := CarryCards(empty, boardUnits(empty)); len(none) != 0 {
		t.Errorf("no flag and no equip = %+v", none)
	}
}

func TestCarriesKeepsUnitKeys(t *testing.T) {
	detail := detailFixture()
	units := boardUnits(detail)
	got := Carries(detail, units)
	if len(got) != 2 {
		t.Fatalf("carries = %+v", got)
	}
	if got[0].Key != "2631" || got[1].Key != "9008" {
		t.Errorf("carry keys = %q, %q", got[0].Key, got[1].Key)
	}
}

func boardUnits(detail data.CompDetail) []components.BoardUnit {
	return components.BoardUnitsFromComp(detail, seasonFixture())
}

func TestBuildGroupsAndReadyLabel(t *testing.T) {
	groups := []data.BattleBuildGroup{
		{PeopleNum: 4, Builds: []data.BattleBuild{{ID: "b1", SampleCount: data.Num(10)}}},
		{PeopleNum: 9, Builds: nil},
		{PeopleNum: 6, Builds: []data.BattleBuild{{ID: "b2", SampleCount: data.Num(20)}}},
		{PeopleNum: 5, Builds: []data.BattleBuild{{ID: "b3", SampleCount: data.Num(30)}}},
		{PeopleNum: 7, Builds: []data.BattleBuild{{ID: "b4", SampleCount: data.Num(40)}}},
		{PeopleNum: 8, Builds: []data.BattleBuild{{ID: "b5", SampleCount: data.Num(50)}}},
	}
	got := BuildGroups(groups)
	if len(got) != GroupLimit {
		t.Fatalf("groups = %d, want %d", len(got), GroupLimit)
	}
	for index, group := range got {
		if len(group.Builds) == 0 {
			t.Errorf("group %d has no build", index)
		}
	}
	if got[0].PeopleNum != 8 || got[1].PeopleNum != 7 {
		t.Errorf("groups = %+v", got)
	}
	if label := ReadyLabel(groups); label != "9 人成型" {
		t.Errorf("ready label = %q", label)
	}
	if label := ReadyLabel(BuildGroups(groups)); label != "8 人成型" {
		t.Errorf("filtered ready label = %q", label)
	}
	if label := ReadyLabel(nil); label != "" {
		t.Errorf("empty ready label = %q", label)
	}
}

func TestGroupUnitsUsesBestBuild(t *testing.T) {
	season := seasonFixture()
	group := data.BattleBuildGroup{
		PeopleNum: 4,
		Builds: []data.BattleBuild{
			{ID: "b1", SampleCount: data.Num(10), Heroes: []data.BattleBuildHero{{HeroID: "7553", Position: "4,3", HeroStarNum: data.Num(2)}}},
			{ID: "b2", SampleCount: data.Num(99), Heroes: []data.BattleBuildHero{
				{HeroID: "7553", Position: "4,3", HeroStarNum: data.Num(2)},
				{HeroID: "9999", HeroBaseID: "5563", Position: "1,4"},
			}},
		},
	}
	units := GroupUnits(group, season, nil)
	if len(units) != 2 {
		t.Fatalf("units = %+v", units)
	}
	if units[0].Key != "7553-0" || units[0].ID != "7553" || units[0].Name != "娑娜" || units[0].Price != 5 || units[0].Star != 2 {
		t.Errorf("first unit = %+v", units[0])
	}
	if units[0].Picture == "" {
		t.Errorf("first unit missing picture")
	}
	if units[1].Name != "盖伦" || units[1].Price != 4 {
		t.Errorf("second unit = %+v", units[1])
	}
	if empty := GroupUnits(data.BattleBuildGroup{PeopleNum: 4}, season, nil); len(empty) != 0 {
		t.Errorf("empty group units = %+v", empty)
	}
}

func TestTraitsTicksAndOrder(t *testing.T) {
	season := seasonFixture()
	detail := detailFixture()
	traits := Traits(&detail, season)
	if len(traits) != 2 {
		t.Fatalf("traits = %+v", traits)
	}
	trait := traits[0]
	if trait.Name != "爵士乐" || trait.Count != 2 || trait.Step != 0 {
		t.Errorf("trait = %+v", trait)
	}
	if len(trait.Ticks) != 3 {
		t.Fatalf("ticks = %+v", trait.Ticks)
	}
	if trait.Ticks[0].Value != "2" || !trait.Ticks[0].Active {
		t.Errorf("first tick = %+v", trait.Ticks[0])
	}
	for index := 1; index < len(trait.Ticks); index++ {
		if trait.Ticks[index].Active {
			t.Errorf("tick %d should be off: %+v", index, trait.Ticks[index])
		}
	}
	if trait.Picture == "" {
		t.Errorf("trait missing picture")
	}
	second := traits[1]
	if second.Name != "护卫" || second.Count != 2 || len(second.Ticks) != 2 {
		t.Errorf("second trait = %+v", second)
	}
	for _, dropped := range traits {
		if dropped.Name == "K/DA" || dropped.Name == "大魔王" {
			t.Errorf("inactive trait kept: %+v", dropped)
		}
	}
	if len(Traits(nil, season)) != 0 {
		t.Errorf("nil detail should give no trait")
	}
	more := detailFixture()
	more.Heroes = append(more.Heroes, data.HeroRef{ID: "9100", HeroID: "3560", HeroName: "阿狸"})
	more.Traits = []data.TraitRef{{ID: "85630101", Name: "K/DA"}}
	if got := Traits(&more, season); len(got) != 0 {
		t.Errorf("inactive trait should drop, got %+v", got)
	}
}

func TestMarksKeepsOrderAndLimit(t *testing.T) {
	season := seasonFixture()
	detail := detailFixture()
	marks := Marks(&detail, Traits(&detail, season), season)
	if len(marks) != MarkLimit {
		t.Fatalf("marks = %+v", marks)
	}
	if marks[0].ID != "85760102" || marks[0].Name != "爵士乐" {
		t.Errorf("first mark = %+v", marks[0])
	}
	if marks[1].ID != "84770101" || marks[2].ID != "85630101" || marks[3].ID != "85630701" {
		t.Errorf("marks = %+v", marks)
	}
	for _, mark := range marks {
		if mark.Picture == "" {
			t.Errorf("mark %q missing picture", mark.ID)
		}
	}
}

func TestConditionHexesNamesAndIcons(t *testing.T) {
	season := seasonFixture()
	detail := detailFixture()
	hexes := ConditionHexes(&detail, season)
	if len(hexes) != 1 {
		t.Fatalf("hexes = %+v", hexes)
	}
	if hexes[0].ID != "3008" || hexes[0].Name != "升级咯！" || hexes[0].Icon == "" {
		t.Errorf("hex = %+v", hexes[0])
	}
	detail.Conditions = []any{map[string]any{"type": "trait", "value": "506"}, map[string]any{"type": "hex", "value": "  "}}
	if none := ConditionHexes(&detail, season); len(none) != 0 {
		t.Errorf("filtered hexes = %+v", none)
	}
}

func TestTabsFollowData(t *testing.T) {
	tabs := Tabs(nil, nil, 0, nil, nil, nil)
	if len(tabs) != 1 || tabs[0] != app.OverlayTabQuick {
		t.Fatalf("tabs = %+v", tabs)
	}
	full := Tabs(
		[]data.CompEquipStat{{EquipID: "2022"}},
		nil,
		3,
		[]data.BattleBuildGroup{{PeopleNum: 4}},
		[]Hex{{ID: "3008"}},
		nil,
	)
	want := []app.OverlayTab{app.OverlayTabQuick, app.OverlayTabItems, app.OverlayTabUnits, app.OverlayTabComps, app.OverlayTabConditions}
	if len(full) != len(want) {
		t.Fatalf("tabs = %+v", full)
	}
	for index := range want {
		if full[index] != want[index] {
			t.Errorf("tab %d = %q, want %q", index, full[index], want[index])
		}
	}
}

func TestRankAndFavoriteLists(t *testing.T) {
	comps := []data.CompSummary{}
	for _, id := range []string{"150", "126", "777", "888", "999", "1000", "1001"} {
		comps = append(comps, data.CompSummary{CompID: data.FlexID(id), Name: "阵容" + id})
	}
	rank := RankList(comps, "19.2d")
	if len(rank) != app.OverlayRankLimit {
		t.Fatalf("rank list = %d, want %d", len(rank), app.OverlayRankLimit)
	}
	if rank[0].CompID != "150" || rank[0].GameVersion != "19.2d" || rank[0].Name != "阵容150" {
		t.Errorf("first rank = %+v", rank[0])
	}
	favorites := FavoriteList([]app.FavoriteComp{{CompID: "150", GameVersion: "19.2d", Name: "琴女17"}})
	if len(favorites) != 1 || favorites[0].CompID != "150" {
		t.Errorf("favorites = %+v", favorites)
	}
	if got := Comps(app.OverlaySourceFavorites, rank, favorites); len(got) != 1 {
		t.Errorf("favorites source = %+v", got)
	}
	if got := Comps(app.OverlaySourceRank, rank, favorites); len(got) != app.OverlayRankLimit {
		t.Errorf("rank source = %d", len(got))
	}
}

func TestStarMarksFormatting(t *testing.T) {
	stat := data.CompHeroStat{StarBreakdown: []data.StarBreakdown{
		{StarLevel: 2, PlayRate: data.Num(34.1), AvgPlacement: data.Num(3.44)},
		{StarLevel: 1, PlayRate: data.Num(0.4), AvgPlacement: data.Num(2.9)},
		{StarLevel: 3, PlayRate: data.Num(73.09), AvgPlacement: data.Num(3.9)},
	}}
	got := StarMarks(&stat)
	want := []string{"1★ 2.90", "2★ 3.44", "3★ 3.90"}
	if len(got) != len(want) {
		t.Fatalf("marks = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Errorf("mark %d = %q, want %q", index, got[index], want[index])
		}
	}
	if none := StarMarks(nil); len(none) != 0 {
		t.Errorf("nil stat marks = %v", none)
	}
}

func TestRankAndFavoriteListsSkipShortSamples(t *testing.T) {
	comps := []data.CompSummary{
		{CompID: "910", Name: "九场阵容", SampleCount: data.Num(9)},
		{CompID: "911", Name: "十场阵容", SampleCount: data.Num(10)},
	}
	rank := RankList(comps, "19.2d")
	if len(rank) != 1 || rank[0].CompID != "911" {
		t.Fatalf("rank list = %+v", rank)
	}
	nine, ten := 9.0, 10.0
	favorites := FavoriteList([]app.FavoriteComp{
		{CompID: "910", GameVersion: "19.2d", Name: "九场阵容", SampleCount: &nine},
		{CompID: "911", GameVersion: "19.2d", Name: "十场阵容", SampleCount: &ten},
	})
	if len(favorites) != 1 || favorites[0].CompID != "911" {
		t.Fatalf("favorites = %+v", favorites)
	}
}
