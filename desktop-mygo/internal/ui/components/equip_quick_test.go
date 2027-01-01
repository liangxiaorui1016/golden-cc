package components

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

var equipBasicNames = []string{
	"暴风之剑",
	"反曲之弓",
	"无用大棒",
	"女神之泪",
	"锁子甲",
	"负极斗篷",
	"巨人腰带",
	"金铲铲",
	"拳套",
	"金锅锅",
}

func equipEntry(id string, name string, kind string) data.OfficialSeasonEntry {
	return data.OfficialSeasonEntry{"id": id, "name": name, "type": kind, "picture": ""}
}

func equipForged(id string, name string, first string, second string) data.OfficialSeasonEntry {
	return data.OfficialSeasonEntry{
		"id":          id,
		"name":        name,
		"type":        "成型装备",
		"synthesis1":  first,
		"synthesis2":  second,
		"picture":     "",
		"description": "",
	}
}

func equipTestSeason() *data.OfficialSeason {
	equips := map[string]data.OfficialSeasonEntry{}
	for index, name := range equipBasicNames {
		id := equipsBasicID(index)
		equips[id] = equipEntry(id, name, EquipBasicType)
	}
	equips["2045"] = equipForged("2045", "锐利之刃", "1001", "1001")
	equips["2046"] = equipForged("2046", "巨人捕手", "1001", "1002")
	equips["2009"] = equipForged("2009", "红霸符", "1002", "1002")
	equips["2036"] = equipForged("2036", "金铲铲冠冕", "1008", "1008")
	equips["2050"] = equipEntry("2050", "中娅悖论", "神器装备")
	equips["3001"] = equipEntry("3001", "英雄复制器", "-1")
	return &data.OfficialSeason{Equips: equips}
}

func equipsBasicID(index int) string {
	ids := []string{"1001", "1002", "1003", "1004", "1005", "1006", "1007", "1008", "1009", "1010"}
	return ids[index]
}

func TestBasicEquipsSorted(t *testing.T) {
	basics := BasicEquips(equipTestSeason())
	if len(basics) != 10 {
		t.Fatalf("基础装备应为 10 件，实际 %d", len(basics))
	}
	for index, name := range equipBasicNames {
		if basics[index].Name() != name {
			t.Fatalf("第 %d 件基础装备应为 %q，实际 %q", index, name, basics[index].Name())
		}
	}
	if got := BasicEquips(nil); len(got) != 0 {
		t.Fatalf("空赛季应无基础装备")
	}
}

func TestEquipMatrixTenByTen(t *testing.T) {
	matrix := EquipMatrixOf(equipTestSeason())
	if len(matrix.Basics) != 10 {
		t.Fatalf("矩阵应有 10 件基础装备，实际 %d", len(matrix.Basics))
	}
	if len(matrix.Cells) != 10 {
		t.Fatalf("矩阵应有 10 行，实际 %d", len(matrix.Cells))
	}
	for row := range matrix.Cells {
		if len(matrix.Cells[row]) != 10 {
			t.Fatalf("第 %d 行应有 10 格，实际 %d", row, len(matrix.Cells[row]))
		}
	}
	if got := matrix.Cells[0][0]; got == nil || got.Name() != "锐利之刃" {
		t.Fatalf("暴风之剑加暴风之剑应为锐利之刃，实际 %v", got)
	}
	if got := matrix.Cells[0][1]; got == nil || got.Name() != "巨人捕手" {
		t.Fatalf("暴风之剑加反曲之弓应为巨人捕手，实际 %v", got)
	}
	if got := matrix.Cells[1][0]; got == nil || got.Name() != "巨人捕手" {
		t.Fatalf("反曲之弓加暴风之剑应为巨人捕手，实际 %v", got)
	}
	if got := matrix.Cells[1][1]; got == nil || got.Name() != "红霸符" {
		t.Fatalf("反曲之弓加反曲之弓应为红霸符，实际 %v", got)
	}
	if got := matrix.Cells[7][7]; got == nil || got.Name() != "金铲铲冠冕" {
		t.Fatalf("金铲铲加金铲铲应为金铲铲冠冕，实际 %v", got)
	}
	if got := matrix.Cells[0][2]; got != nil {
		t.Fatalf("暴风之剑加无用大棒没有成品，实际 %v", got.Name())
	}
}

func TestEquipTabsOrderAndCounts(t *testing.T) {
	tabs := EquipTabs(equipTestSeason())
	want := []EquipTab{
		{Value: EquipAllTab, Label: EquipAllTab, Count: 16},
		{Value: "成型装备", Label: "成型装备", Count: 4},
		{Value: "神器装备", Label: "神器装备", Count: 1},
		{Value: EquipOtherType, Label: EquipOtherType, Count: 1},
		{Value: EquipBasicType, Label: EquipBasicType, Count: 10},
	}
	if len(tabs) != len(want) {
		t.Fatalf("分类数应为 %d，实际 %d：%+v", len(want), len(tabs), tabs)
	}
	for index, tab := range want {
		if tabs[index] != tab {
			t.Fatalf("第 %d 个分类应为 %+v，实际 %+v", index, tab, tabs[index])
		}
	}
}

func TestFilterEquipsByTabAndQuery(t *testing.T) {
	season := equipTestSeason()
	if got := len(FilterEquips(season, EquipAllTab, "")); got != 16 {
		t.Fatalf("全部分类应为 16 件，实际 %d", got)
	}
	artifact := FilterEquips(season, "神器装备", "")
	if len(artifact) != 1 || artifact[0].Name() != "中娅悖论" {
		t.Fatalf("神器装备应为中娅悖论，实际 %+v", artifact)
	}
	other := FilterEquips(season, EquipOtherType, "")
	if len(other) != 1 || other[0].Name() != "英雄复制器" {
		t.Fatalf("其他应为英雄复制器，实际 %+v", other)
	}
	basics := FilterEquips(season, EquipBasicType, "")
	if len(basics) != 10 {
		t.Fatalf("基础装备应为 10 件，实际 %d", len(basics))
	}
	forged := FilterEquips(season, "成型装备", "")
	if len(forged) != 4 {
		t.Fatalf("成型装备应为 4 件，实际 %d", len(forged))
	}
	searched := FilterEquips(season, EquipAllTab, "霸符")
	if len(searched) != 1 || searched[0].Name() != "红霸符" {
		t.Fatalf("搜索霸符应命中红霸符，实际 %+v", searched)
	}
	if got := FilterEquips(season, EquipAllTab, "  "); len(got) != 16 {
		t.Fatalf("空白搜索应返回全部 16 件，实际 %d", len(got))
	}
	if got := FilterEquips(season, EquipAllTab, "不存在的装备"); len(got) != 0 {
		t.Fatalf("查无此装备应为空，实际 %d", len(got))
	}
	if got := FilterEquips(season, "神器装备", "霸符"); len(got) != 0 {
		t.Fatalf("神器装备里搜霸符应为空，实际 %d", len(got))
	}
}

func TestEquipTypeFallback(t *testing.T) {
	if got := EquipType(data.OfficialSeasonEntry{"type": "-1"}); got != EquipOtherType {
		t.Fatalf("-1 应为其他，实际 %q", got)
	}
	if got := EquipType(data.OfficialSeasonEntry{"type": "  "}); got != EquipOtherType {
		t.Fatalf("空类型应为其他，实际 %q", got)
	}
	if got := EquipType(data.OfficialSeasonEntry{"type": "光明武器"}); got != "光明武器" {
		t.Fatalf("光明武器类型应保持原名，实际 %q", got)
	}
}

func TestMatrixCellSizeClamp(t *testing.T) {
	cases := []struct {
		width  float32
		height float32
		slots  int
		want   float32
	}{
		{0, 0, 10, EquipCellMin},
		{1024, 694, 10, 49},
		{768, 514, 10, 32},
		{560, 300, 10, EquipCellMin},
		{2000, 1400, 10, EquipCellMax},
		{400, 400, 0, EquipCellMin},
	}
	for _, c := range cases {
		if got := MatrixCellSize(c.width, c.height, c.slots); got != c.want {
			t.Errorf("MatrixCellSize(%v, %v, %d) = %v, want %v", c.width, c.height, c.slots, got, c.want)
		}
	}
	if got := MatrixCellSize(1024, 694, 10); got > EquipCellMax || got < EquipCellMin {
		t.Errorf("格子尺寸越界：%v", got)
	}
}

func TestMatrixWidth(t *testing.T) {
	if got := MatrixWidth(32, 10); got != 410 {
		t.Fatalf("10 件基础装备 32 号格子的矩阵宽度应为 410，实际 %v", got)
	}
	if got := MatrixWidth(56, 10); got != 674 {
		t.Fatalf("10 件基础装备 56 号格子的矩阵宽度应为 674，实际 %v", got)
	}
}

func TestCardColumnsAndWidth(t *testing.T) {
	cases := []struct {
		width float32
		cols  int
	}{
		{0, 2},
		{200, 2},
		{283, 2},
		{284, 2},
		{300, 2},
		{430, 3},
		{619, 4},
		{2000, 4},
	}
	for _, c := range cases {
		if got := CardColumns(c.width); got != c.cols {
			t.Errorf("CardColumns(%v) = %d, want %d", c.width, got, c.cols)
		}
	}
	if got := CardWidth(430, 3); got != 136 {
		t.Errorf("CardWidth(430, 3) = %v, want 136", got)
	}
	if got := CardWidth(0, 2); got != equipCardMinWidth {
		t.Errorf("CardWidth(0, 2) = %v, want %d", got, equipCardMinWidth)
	}
	width := CardWidth(619, 4)
	if width*4+3*equipCardGap > 619 {
		t.Errorf("四列卡片总宽 %v 超过容器 619", width*4+3*equipCardGap)
	}
}
