package data

import (
	"strings"
	"testing"
)

func testSeason() *OfficialSeason {
	return &OfficialSeason{
		Mode:            "19",
		Season:          "S20",
		Channel:         "11",
		OfficialVersion: "19.19.4",
		SeasonName:      "棱彩音乐盛典",
		Heroes: map[string]OfficialSeasonEntry{
			"17553": {"id": "17553", "name": "娑娜", "picture": "https://game.gtimg.cn/sona.png", "icon": "https://game.gtimg.cn/sona_i.png", "price": float64(5), "class": "364", "species": "513"},
			"15563": {"id": "15563", "name": "盖伦", "icon": "https://game.gtimg.cn/garen.png", "price": float64(4), "class": "364", "species": "500"},
			"19999": {"id": "19999", "name": "超标", "price": float64(6), "class": "364"},
			"19998": {"id": "19998", "name": "免费", "price": float64(0), "class": "364"},
		},
		Equips: map[string]OfficialSeasonEntry{
			"2022": {"id": "2022", "name": "蓝霸符", "picture": "https://game.gtimg.cn/equip-2022.png", "type": "成型装备"},
			"2001": {"id": "2001", "name": "暴风大剑", "icon": "https://game.gtimg.cn/equip-2001.png"},
		},
		Traits: map[string]OfficialSeasonEntry{
			"85760101": {"id": "85760101", "name": "爵士乐", "checkId": "364", "level": float64(1), "picture": "https://game.gtimg.cn/trait-1.png"},
			"85760102": {"id": "85760102", "name": "爵士乐", "checkId": "364", "level": float64(2), "picture": "https://game.gtimg.cn/trait-2.png"},
			"85760201": {"id": "85760201", "name": "K/DA", "checkId": "513", "level": float64(1)},
		},
		Hexes: map[string]OfficialSeasonEntry{
			"3008": {"id": "3008", "name": "升级咯！", "icon": "https://game.gtimg.cn/hex-3008.png", "desc": "即刻获得 8 经验值"},
		},
	}
}

func TestCleanCodeAndJSString(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"clean 折叠空白", clean("  娑娜 \n 输出  "), "娑娜 输出"},
		{"clean 非字符串为空", clean(float64(5)), ""},
		{"clean 空值为空", clean(nil), ""},
		{"code 数字转字符串", code(float64(7553)), "7553"},
		{"code 字符串走 clean", code("  蓝 霸符 "), "蓝 霸符"},
		{"jsString 数字", jsString(float64(7553)), "7553"},
		{"jsString 空值", jsString(nil), ""},
		{"jsString 字符串原样", jsString(" 保留 "), " 保留 "},
		{"jsString FlexID", jsString(FlexID("507")), "507"},
	}
	for _, item := range cases {
		if item.got != item.want {
			t.Fatalf("%s：应为 %q，实际 %q", item.name, item.want, item.got)
		}
	}
	if got := jsNumber("5"); got != 5 {
		t.Fatalf("jsNumber 字符串：%v", got)
	}
	if got := jsNumber(nil); got != 0 {
		t.Fatalf("jsNumber 空值应为 0：%v", got)
	}
}

func TestSplitSentences(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{"句号与分号切分", "第一句。第二句；尾巴", []string{"第一句。", "第二句；", "尾巴"}},
		{"空文本", "", nil},
		{"双空格分段", "  第一句。  \n\n  第二句。 ", []string{"第一句。", "第二句。"}},
		{"单换行分段", "第一句。\n第二句。", []string{"第一句。", "第二句。"}},
	}
	for _, item := range cases {
		got := SplitSentences(item.text)
		if len(got) != len(item.want) {
			t.Fatalf("%s：应为 %v，实际 %v", item.name, item.want, got)
		}
		for i := range got {
			if got[i] != item.want[i] {
				t.Fatalf("%s：第 %d 句应为 %q，实际 %q", item.name, i, item.want[i], got[i])
			}
		}
	}
}

func TestEquipAndHexDescriptions(t *testing.T) {
	season := testSeason()
	entry := EquipEntry(season, "2022", "")
	if entry.Name() != "蓝霸符" {
		t.Fatalf("按 id 取装备失败：%v", entry.Name())
	}
	if got := EquipEntry(season, "不存在", "暴风大剑"); got == nil || got.Name() != "暴风大剑" {
		t.Fatalf("按名称兜底取装备失败：%v", got)
	}
	if EquipEntry(nil, "2022", "") != nil {
		t.Fatalf("season 为空时应返回空")
	}
	if got := EquipEntry(season, float64(2022), ""); got == nil {
		t.Fatalf("数字 id 应可命中")
	}

	full := OfficialSeasonEntry{"basicDesc": "提供 25 法术强度", "desc": "提供 25 法术强度；每秒回复 1 点法力"}
	if got := EquipDescription(full); got != "提供 25 法术强度。提供 25 法术强度；每秒回复 1 点法力" {
		t.Fatalf("装备说明拼接错误：%q", got)
	}
	basicOnly := OfficialSeasonEntry{"basicDesc": "提供 25 法术强度"}
	if got := EquipDescription(basicOnly); got != "提供 25 法术强度" {
		t.Fatalf("只有 basicDesc 时不应加句号：%q", got)
	}
	descOnly := OfficialSeasonEntry{"desc": "提供 10 攻击力"}
	if got := EquipDescription(descOnly); got != "提供 10 攻击力" {
		t.Fatalf("只有 desc 时错误：%q", got)
	}
	if got := EquipDescription(nil); got != "" {
		t.Fatalf("空条目应为空：%q", got)
	}

	parts := EquipDescriptionParts(full)
	want := []string{"提供 25 法术强度。", "每秒回复 1 点法力。"}
	if len(parts) != len(want) {
		t.Fatalf("装备说明分句去重错误：%v", parts)
	}
	for i := range want {
		if parts[i] != want[i] {
			t.Fatalf("第 %d 句应为 %q，实际 %q", i, want[i], parts[i])
		}
	}
	if got := HexDescription(OfficialSeasonEntry{"desc": " 即刻获得 8 经验值 "}); got != "即刻获得 8 经验值" {
		t.Fatalf("海克斯说明错误：%q", got)
	}
	if got := HexDescriptionParts(OfficialSeasonEntry{"desc": "获得 8 经验值。获得 8 经验值；再获得 1 次刷新"}); len(got) != 2 || got[0] != "获得 8 经验值。" || got[1] != "再获得 1 次刷新。" {
		t.Fatalf("海克斯说明分句错误：%v", got)
	}
	if got := HexDescriptionParts(nil); len(got) != 0 {
		t.Fatalf("空条目应为空：%v", got)
	}
}

func TestTraitDescriptionPartsAndPicks(t *testing.T) {
	entries := []OfficialSeasonEntry{
		{"prefix": "（2）你的队伍获得 1 个【K/DA】。当前客串：娑娜、阿卡丽。当前客串：伊芙琳。"},
	}
	parts := TraitDescriptionParts(entries)
	if len(parts.Lines) != 1 || parts.Lines[0] != "（2）你的队伍获得 1 个【K/DA】。" {
		t.Fatalf("羁绊说明正文错误：%v", parts.Lines)
	}
	if len(parts.Picks) != 2 || parts.Picks[0] != "娑娜、阿卡丽" || parts.Picks[1] != "伊芙琳" {
		t.Fatalf("客串名单错误：%v", parts.Picks)
	}
	if got := TraitDescription(entries); got != "（2）你的队伍获得 1 个【K/DA】。当前客串：娑娜、阿卡丽。当前客串：伊芙琳。" {
		t.Fatalf("档位标记位于开头时不应截断：%q", got)
	}

	noGuest := TraitDescriptionParts([]OfficialSeasonEntry{{"desc": "上场 3 名【爵士乐】英雄。获得加成。"}})
	if len(noGuest.Picks) != 0 || len(noGuest.Lines) != 2 {
		t.Fatalf("无客串段落错误：%v %v", noGuest.Lines, noGuest.Picks)
	}

	cut := TraitDescription([]OfficialSeasonEntry{{"prefix": "每 {1} 回合获得 1 件装备（2）。"}})
	if cut != "每  回合获得 1 件装备" {
		t.Fatalf("档位标记截断错误：%q", cut)
	}
	if got := TraitDescriptionParts(nil); len(got.Lines) != 0 || len(got.Picks) != 0 {
		t.Fatalf("空输入应返回空：%+v", got)
	}
	if got := TraitDescription(nil); got != "" {
		t.Fatalf("空输入应为空：%q", got)
	}
}

func TestTraitTiers(t *testing.T) {
	entries := []OfficialSeasonEntry{
		{"id": "85760101", "name": "爵士乐", "level": float64(1), "num": "2", "picture": "https://game.gtimg.cn/a1.png", "desc2": "（2）爵士乐英雄获得加成。（4）全队获得加成。"},
		{"id": "85760102", "name": "爵士乐", "level": float64(2), "num": "4", "picture": "", "icon_dark": "https://game.gtimg.cn/a2.png"},
		{"id": "85760103", "name": "爵士乐", "level": float64(3), "num": "6", "picture": "", "icon_dark": ""},
	}
	tiers := TraitTiers(entries)
	if len(tiers) != 3 {
		t.Fatalf("档位数量错误：%d", len(tiers))
	}
	if tiers[0].ID != "85760101" || tiers[0].Level != "1" || tiers[0].Threshold != "2" {
		t.Fatalf("首档字段错误：%+v", tiers[0])
	}
	if tiers[0].Text != "爵士乐英雄获得加成。" {
		t.Fatalf("首档正文应按阈值截取：%q", tiers[0].Text)
	}
	if tiers[1].Text != "全队获得加成。" || tiers[1].Threshold != "4" {
		t.Fatalf("次档正文错误：%+v", tiers[1])
	}
	if tiers[2].Text != "" || tiers[2].Threshold != "6" {
		t.Fatalf("无正文档位应为空：%+v", tiers[2])
	}
	if tiers[0].Picture != "https://game.gtimg.cn/a1.png" {
		t.Fatalf("首档图片错误：%v", tiers[0].Picture)
	}
	if tiers[1].Picture != "https://game.gtimg.cn/a2.png" {
		t.Fatalf("次档应回落 icon_dark：%v", tiers[1].Picture)
	}
	if tiers[2].Picture != "https://game.gtimg.cn/a1.png" {
		t.Fatalf("空图片应回落到首个非空图：%v", tiers[2].Picture)
	}
	if tiers[0].Color != "1" || tiers[1].Color != "2" || tiers[2].Color != "3" {
		t.Fatalf("档位描边色兜底错误：%v %v %v", tiers[0].Color, tiers[1].Color, tiers[2].Color)
	}

	single := TraitTiers([]OfficialSeasonEntry{{"id": "9", "desc2": "（1）独档效果。", "color": float64(4), "realDesc": "（1）真实描述"}})
	if len(single) != 1 {
		t.Fatalf("单档数量错误：%d", len(single))
	}
	if single[0].Level != "1" || single[0].Threshold != "1" {
		t.Fatalf("单档等级与阈值兜底错误：%+v", single[0])
	}
	if single[0].Text != "独档效果。" {
		t.Fatalf("单档正文错误：%q", single[0].Text)
	}
	if single[0].Color != "4" {
		t.Fatalf("显式描边色应优先：%v", single[0].Color)
	}

	fallbackColor := TraitTiers([]OfficialSeasonEntry{{"id": "9", "num": "3", "realDesc": "（3）真实描述"}})
	if fallbackColor[0].Color != "5" {
		t.Fatalf("单档描边色兜底应为 5：%v", fallbackColor[0].Color)
	}
	if fallbackColor[0].Text != "真实描述" {
		t.Fatalf("realDesc 应去掉档位标记：%q", fallbackColor[0].Text)
	}
}

func TestEquipRecipe(t *testing.T) {
	season := testSeason()
	entry := OfficialSeasonEntry{"synthesis1": "2001", "synthesis2": "0"}
	parts := EquipRecipe(season, entry)
	if len(parts) != 1 {
		t.Fatalf("合成配方应只有 1 项：%v", parts)
	}
	if parts[0].Name != "暴风大剑" || parts[0].Picture != "https://game.gtimg.cn/equip-2001.png" {
		t.Fatalf("配方项应回落 icon：%+v", parts[0])
	}
	self := EquipRecipe(season, OfficialSeasonEntry{"synthesis1": "2022", "synthesis2": "2001"})
	if len(self) != 2 || self[0].Picture != "https://game.gtimg.cn/equip-2022.png" {
		t.Fatalf("双配方错误：%+v", self)
	}
	if got := EquipRecipe(season, nil); len(got) != 0 {
		t.Fatalf("空条目应为空：%v", got)
	}
	if got := EquipRecipe(nil, entry); len(got) != 0 {
		t.Fatalf("空 season 应为空：%v", got)
	}
}

func TestTraitHeroesAndTraitTierEntries(t *testing.T) {
	season := testSeason()
	heroes := TraitHeroes(season, "364")
	if len(heroes) != 2 {
		t.Fatalf("羁绊英雄应有 2 个（价格 6 与 0 应被剔除）：%+v", heroes)
	}
	if heroes[0].Name != "盖伦" || heroes[1].Name != "娑娜" {
		t.Fatalf("应按费用升序：%+v", heroes)
	}
	if heroes[1].Price.Float() != 5 || heroes[1].Picture != "https://game.gtimg.cn/sona.png" {
		t.Fatalf("英雄字段错误：%+v", heroes[1])
	}
	species := TraitHeroes(season, "513")
	if len(species) != 1 || species[0].Name != "娑娜" {
		t.Fatalf("species 维度应命中娑娜：%+v", species)
	}
	if got := TraitHeroes(season, ""); len(got) != 0 {
		t.Fatalf("空羁绊 id 应为空：%v", got)
	}

	tiers := TraitTierEntries(season, "364", "")
	if len(tiers) != 2 {
		t.Fatalf("按 checkId 应取到 2 档：%d", len(tiers))
	}
	if tiers[0].Str("level") != "1" || tiers[1].Str("level") != "2" {
		t.Fatalf("应按 level 升序：%v %v", tiers[0].Value("level"), tiers[1].Value("level"))
	}
	byName := TraitTierEntries(season, "", "K/DA")
	if len(byName) != 1 || byName[0].ID() != "85760201" {
		t.Fatalf("按名称兜底失败：%+v", byName)
	}
	if got := TraitTierEntries(nil, "364", ""); len(got) != 0 {
		t.Fatalf("空 season 应为空：%v", got)
	}
}

func TestHexEntriesAndHexHeroes(t *testing.T) {
	season := testSeason()
	entry := HexEntry(season, "3008", "")
	if entry == nil || entry.Name() != "升级咯！" {
		t.Fatalf("按 id 取海克斯失败：%v", entry)
	}
	if got := HexEntry(season, "x", "升级咯！"); got == nil {
		t.Fatalf("按名称兜底取海克斯失败")
	}

	comps := []HexCompRow{
		{CompID: "90001", SampleCount: 1200, Heroes: []HexCompHeroRow{
			{HeroID: "7559", Name: "娑娜", Price: Num(5)},
			{HeroID: "5563", Name: "盖伦"},
		}},
		{CompID: "90002", SampleCount: 800, Heroes: []HexCompHeroRow{
			{HeroID: "7559", Name: "娑娜"},
			{HeroID: "8888", Name: "娑娜"},
		}},
	}
	heroes := HexHeroes(comps, season, 8)
	if len(heroes) != 3 {
		t.Fatalf("英雄桶数量错误：%+v", heroes)
	}
	if heroes[0].Name != "娑娜" || heroes[0].SampleCount != 2000 {
		t.Fatalf("同名同 id 应累加样本：%+v", heroes[0])
	}
	if heroes[0].Picture != "https://game.gtimg.cn/sona.png" {
		t.Fatalf("图片应按官方 id 命中：%v", heroes[0].Picture)
	}
	if heroes[0].Price.Float() != 5 {
		t.Fatalf("费用应保留：%v", heroes[0].Price.Float())
	}
	if heroes[1].Name != "盖伦" || heroes[1].SampleCount != 1200 || heroes[1].Picture != "https://game.gtimg.cn/garen.png" {
		t.Fatalf("盖伦行错误：%+v", heroes[1])
	}
	if heroes[1].Price.Valid {
		t.Fatalf("无价英雄不应带费用")
	}
	if heroes[2].Name != "娑娜" || heroes[2].SampleCount != 800 || heroes[2].Picture != "https://game.gtimg.cn/sona.png" {
		t.Fatalf("未知 id 应回落名称找图：%+v", heroes[2])
	}

	limited := HexHeroes(comps, season, 1)
	if len(limited) != 1 || limited[0].Name != "娑娜" {
		t.Fatalf("limit 未生效：%+v", limited)
	}
	if got := HexHeroes(comps, nil, 8); len(got) != 3 || got[0].Picture != "" {
		t.Fatalf("无 season 时仍应出榜但无图：%+v", got)
	}
	if got := HexHeroes([]HexCompRow{{CompID: "1", SampleCount: 0}}, season, 8); len(got) != 0 {
		t.Fatalf("总样本为 0 应为空：%+v", got)
	}
}

func TestSeasonPictures(t *testing.T) {
	season := testSeason()
	if got := season.HeroPicture("7553"); got != "https://game.gtimg.cn/sona.png" {
		t.Fatalf("dataj id 应补 1 前缀：%v", got)
	}
	if got := season.HeroPicture("5563"); got != "https://game.gtimg.cn/garen.png" {
		t.Fatalf("头像应回落 icon：%v", got)
	}
	if got := season.HeroPictureByOfficialID("17553"); got != "https://game.gtimg.cn/sona.png" {
		t.Fatalf("官方 id 直查失败：%v", got)
	}
	if got := season.EquipPicture("2001"); got != "https://game.gtimg.cn/equip-2001.png" {
		t.Fatalf("装备图回落 icon 失败：%v", got)
	}
	if got := season.TraitPicture("85760102"); got != "https://game.gtimg.cn/trait-2.png" {
		t.Fatalf("羁绊图错误：%v", got)
	}
	if got := season.HexPicture("3008"); got != "https://game.gtimg.cn/hex-3008.png" {
		t.Fatalf("海克斯图错误：%v", got)
	}
	var missing *OfficialSeason
	if missing.HeroPicture("7553") != "" || missing.EquipPicture("1") != "" || missing.TraitPicture("1") != "" || missing.HexPicture("1") != "" {
		t.Fatalf("空 season 应全部返回空")
	}
}

func TestShortenText(t *testing.T) {
	text := strings.Repeat("龙", 80)
	if got := ShortenText(text, 70); len([]rune(got)) != 71 || !strings.HasSuffix(got, "…") {
		t.Fatalf("截断错误：%d", len([]rune(got)))
	}
	if got := ShortenText("短文本", 70); got != "短文本" {
		t.Fatalf("短文本不应截断：%q", got)
	}
	if got := ShortenText("一二三", 2); got != "一二…" {
		t.Fatalf("按上限截断错误：%q", got)
	}
}
