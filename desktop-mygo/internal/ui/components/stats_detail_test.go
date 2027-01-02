package components

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func statTestSeason() *data.OfficialSeason {
	return &data.OfficialSeason{
		Mode:            "standard",
		Season:          "19",
		OfficialVersion: "19.2d",
		SeasonName:      "季中赛",
		Heroes: map[string]data.OfficialSeasonEntry{
			"10001": {"id": float64(10001), "name": "盖伦", "price": float64(1)},
			"17553": {"id": float64(17553), "name": "娑娜", "price": float64(5)},
		},
		Equips: map[string]data.OfficialSeasonEntry{
			"1": {"id": float64(1), "name": "暴风大剑", "type": "基础装备", "basicDesc": "增加攻击力"},
			"2": {
				"id":         float64(2),
				"name":       "无尽之刃",
				"type":       "成装",
				"desc":       "暴击伤害提升",
				"synthesis1": "1",
				"synthesis2": "1",
			},
		},
		Traits: map[string]data.OfficialSeasonEntry{
			"10": {
				"id":      float64(10),
				"checkId": "10",
				"name":    "神谕者",
				"level":   "1",
				"color":   "1",
				"num":     "2",
				"numList": "2|4",
				"desc":    "神谕者获得额外法力",
				"desc2":   "获得额外法力",
			},
			"11": {
				"id":      float64(11),
				"checkId": "10",
				"name":    "神谕者",
				"level":   "2",
				"color":   "2",
				"num":     "4",
				"numList": "2|4",
				"desc":    "神谕者获得额外法力",
				"desc2":   "获得额外法力",
			},
		},
		Hexes: map[string]data.OfficialSeasonEntry{
			"900": {"id": float64(900), "name": "珠光莲花", "level": "3", "desc": "技能可以暴击"},
		},
	}
}

func TestStatsDetailEquipRecipe(t *testing.T) {
	row := data.EquipStatsRow{
		RowMetrics: data.RowMetrics{
			SampleCount:  data.Num(100231),
			PlayRate:     data.Num(5.06),
			AvgPlacement: data.Num(4.46),
			Top4Rate:     data.Num(50.52),
			TopRate:      data.Num(12.85),
		},
		EquipID: "2",
		Name:    "无尽之刃",
		RecommendedHeroes: []data.RecommendedHero{
			{HeroID: "10001", Name: "盖伦"},
			{HeroID: "17553", Name: "娑娜"},
		},
	}
	target := StatsDetailFromEquip(row)
	tt := testTester(t, func() {
		StatsDetail(StatsDetailProps{
			Target:    target,
			Season:    statTestSeason(),
			BackLabel: "返回装备列表",
		})
	}, 1080, 720)
	for _, want := range []string{
		"无尽之刃",
		"成装",
		"暴击伤害提升。",
		"平均排名",
		"4.46",
		"50.5%",
		"12.8%",
		"5.06/8",
		"10.0万",
		"合成路径",
		"暴风大剑",
		"推荐英雄",
		"盖伦",
		"娑娜",
		"返回装备列表",
	} {
		if !tt.HasExactText(want) {
			t.Errorf("equip detail text %q missing, texts %q", want, tt.Texts())
		}
	}
	if tt.HasExactText("所属英雄") {
		t.Errorf("trait heroes shown for equip, texts %q", tt.Texts())
	}
	if tt.HasExactText("视频讲解") {
		t.Errorf("video section shown without videos, texts %q", tt.Texts())
	}
}

func TestStatsDetailTraitTiers(t *testing.T) {
	row := data.TraitStatsRow{
		RowMetrics: data.RowMetrics{
			SampleCount:  data.Num(64986),
			PlayRate:     data.Num(3.79),
			AvgPlacement: data.Num(4.59),
			Top4Rate:     data.Num(47.06),
			TopRate:      data.Num(14.01),
		},
		TraitID: "10",
		Name:    "神谕者",
		Tiers:   []data.TraitTierStatsRow{{TraitTierID: "10"}},
	}
	tt := testTester(t, func() {
		StatsDetail(StatsDetailProps{
			Target:    StatsDetailFromTrait(row),
			Season:    statTestSeason(),
			BackLabel: "返回羁绊列表",
		})
	}, 1080, 720)
	for _, want := range []string{"神谕者", "激活档位", "2 档", "返回羁绊列表"} {
		if !tt.HasExactText(want) {
			t.Errorf("trait detail text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestStatsDetailTraitTierStats(t *testing.T) {
	row := data.TraitStatsRow{
		RowMetrics: data.RowMetrics{AvgPlacement: data.Num(4.59), Top4Rate: data.Num(47.06)},
		TraitID:    "10",
		Name:       "神谕者",
		Tiers: []data.TraitTierStatsRow{
			{TraitTierID: "10", SampleCount: data.Num(5000), AvgPlacement: data.Num(4.32)},
		},
	}
	tt := testTester(t, func() {
		StatsDetail(StatsDetailProps{Target: StatsDetailFromTrait(row), Season: statTestSeason()})
	}, 1080, 720)
	for _, want := range []string{"激活档位", "4.32", "5,000 场", "暂无数据", "返回羁绊列表"} {
		if !tt.HasExactText(want) {
			t.Errorf("trait tier stats %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestStatsDetailHexRounds(t *testing.T) {
	row := data.HexStatsRow{
		RowMetrics: data.RowMetrics{AvgPlacement: data.Num(4.89), Top4Rate: data.Num(41.9), PlayRate: data.Num(0.57)},
		HexID:      "900",
		Name:       "珠光莲花",
		RoundStats: []data.RoundStat{
			{Round: data.Num(1), RoundLabel: "2-1", SampleCount: data.Num(1200), Top4Rate: data.Num(52.34)},
			{Round: data.Num(2), RoundLabel: "3-2", SampleCount: data.Num(800), Top4Rate: data.Num(45.1)},
		},
	}
	tt := testTester(t, func() {
		StatsDetail(StatsDetailProps{
			Target:    StatsDetailFromHex(row),
			Season:    statTestSeason(),
			BackLabel: "返回海克斯列表",
		})
	}, 1080, 720)
	for _, want := range []string{"珠光莲花", "强化等级 3", "适用阶段", "2-1", "52.3%", "3-2", "45.1%", "返回海克斯列表"} {
		if !tt.HasExactText(want) {
			t.Errorf("hex detail text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestStatsDetailHexWithoutRounds(t *testing.T) {
	row := data.HexStatsRow{HexID: "900", Name: "珠光莲花"}
	tt := testTester(t, func() {
		StatsDetail(StatsDetailProps{Target: StatsDetailFromHex(row), Season: statTestSeason()})
	}, 1080, 720)
	for _, want := range []string{"适用阶段", "暂无阶段数据"} {
		if !tt.HasExactText(want) {
			t.Errorf("hex empty rounds text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestStatsDetailWithoutSeason(t *testing.T) {
	row := data.EquipStatsRow{EquipID: "2", Name: "无尽之刃"}
	tt := testTester(t, func() {
		StatsDetail(StatsDetailProps{Target: StatsDetailFromEquip(row)})
	}, 1080, 720)
	for _, want := range []string{"无尽之刃", "暂无说明", "平均排名", "—", "返回装备列表"} {
		if !tt.HasExactText(want) {
			t.Errorf("seasonless detail text %q missing, texts %q", want, tt.Texts())
		}
	}
	if tt.HasExactText("合成路径") {
		t.Errorf("recipe shown without season, texts %q", tt.Texts())
	}
}
