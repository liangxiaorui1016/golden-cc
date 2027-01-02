package components

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func TestStatsPreviewEquip(t *testing.T) {
	season := testSeason()
	row := StatDetailRow{
		Name:         "无尽之刃",
		EntityID:     "2",
		AvgPlacement: fp(4.12),
		Top4Rate:     fp(52.34),
		PlayRate:     fp(8.5),
	}
	tt := testTester(t, func() {
		StatsPreview(StatsPreviewProps{Kind: data.StatsEquip, Row: row, Season: season})
	}, 420, 260)
	for _, want := range []string{"无尽之刃", "成装", "暴击伤害提升", "4.12", "52.3%", "8.50/8"} {
		if !tt.HasExactText(want) {
			t.Errorf("stats preview text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestStatsPreviewHex(t *testing.T) {
	season := testSeason()
	row := StatDetailRow{Name: "珠光莲花", EntityID: "900"}
	tt := testTester(t, func() {
		StatsPreview(StatsPreviewProps{Kind: data.StatsHex, Row: row, Season: season})
	}, 420, 260)
	for _, want := range []string{"珠光莲花", "强化等级 3", "技能可以暴击", "—"} {
		if !tt.HasExactText(want) {
			t.Errorf("hex preview text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestStatsPreviewTrait(t *testing.T) {
	season := testSeason()
	row := StatDetailRow{Name: "神谕者", EntityID: "10"}
	tt := testTester(t, func() {
		StatsPreview(StatsPreviewProps{Kind: data.StatsTrait, Row: row, Season: season})
	}, 420, 260)
	if !tt.HasExactText("激活档位 2 / 4 / 6") {
		t.Errorf("trait meta missing, texts %q", tt.Texts())
	}
	if !tt.HasExactText("神谕者获得额外法力") {
		t.Errorf("trait description missing, texts %q", tt.Texts())
	}
}

func TestStatsPreviewWithoutSeason(t *testing.T) {
	tt := testTester(t, func() {
		StatsPreview(StatsPreviewProps{
			Kind: data.StatsEquip,
			Row:  StatDetailRow{Name: "无尽之刃", EntityID: "2"},
		})
	}, 420, 260)
	for _, want := range []string{"装备", "暂无说明"} {
		if !tt.HasExactText(want) {
			t.Errorf("fallback text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestStatRowConverters(t *testing.T) {
	equip := StatRowFromEquip(data.EquipStatsRow{
		RowMetrics: data.RowMetrics{AvgPlacement: data.Num(4.2), Top4Rate: data.Num(51), PlayRate: data.Num(9)},
		EquipID:    "2",
		Name:       "无尽之刃",
	})
	if equip.EntityID != "2" || equip.Name != "无尽之刃" || *equip.AvgPlacement != 4.2 {
		t.Errorf("equip row = %+v", equip)
	}
	hex := StatRowFromHex(data.HexStatsRow{HexID: "900", Name: "珠光莲花", Icon: "icon.png"})
	if hex.Icon != "icon.png" || hex.EntityID != "900" {
		t.Errorf("hex row = %+v", hex)
	}
	trait := StatRowFromTrait(data.TraitStatsRow{TraitID: "10", Name: "神谕者", Picture: "pic.png"})
	if trait.Picture != "pic.png" || trait.EntityID != "10" {
		t.Errorf("trait row = %+v", trait)
	}
}
