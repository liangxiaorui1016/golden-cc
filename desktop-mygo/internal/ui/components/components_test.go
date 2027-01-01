package components

import (
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func testTester(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	return ui.NewTester(func() {
		ui.Current().SetThemes(app.LightTheme(), app.DarkTheme())
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8), s.Padding(16))).Children(view)
	}, width, height)
}

func testSeason() *data.OfficialSeason {
	return &data.OfficialSeason{
		Mode:            "standard",
		Season:          "19",
		OfficialVersion: "19.2d",
		SeasonName:      "季中赛",
		Heroes: map[string]data.OfficialSeasonEntry{
			"17553": {
				"id":        float64(17553),
				"name":      "瑟提",
				"price":     float64(3),
				"skillName": "屈人之威",
				"skillDesc": "对目标造成伤害",
				"class":     "10",
				"species":   "20",
			},
			"10001": {
				"id":    float64(10001),
				"name":  "盖伦",
				"price": float64(1),
				"class": "10",
			},
		},
		Equips: map[string]data.OfficialSeasonEntry{
			"1": {
				"id":        float64(1),
				"name":      "暴风大剑",
				"type":      "基础装备",
				"basicDesc": "增加攻击力",
			},
			"2": {
				"id":          float64(2),
				"name":        "无尽之刃",
				"type":        "成装",
				"desc":        "暴击伤害提升",
				"synthesis1":  "1",
				"synthesis2":  "1",
			},
		},
		Traits: map[string]data.OfficialSeasonEntry{
			"10": {
				"id":        float64(10),
				"checkId":   "10",
				"name":      "神谕者",
				"level":     "1",
				"threshold": "2",
				"color":     "1",
				"numList":   "2|4|6",
				"desc":      "神谕者获得额外法力",
				"desc2":     "获得额外法力",
			},
			"20": {
				"id":        float64(20),
				"checkId":   "20",
				"name":      "武仙子",
				"level":     "2",
				"threshold": "3",
				"color":     "3",
				"numList":   "3|5",
				"desc":      "武仙子获得护盾",
				"desc2":     "获得护盾",
			},
		},
		Hexes: map[string]data.OfficialSeasonEntry{
			"900": {
				"id":    float64(900),
				"name":  "珠光莲花",
				"level": "3",
				"desc":  "技能可以暴击",
			},
		},
	}
}
