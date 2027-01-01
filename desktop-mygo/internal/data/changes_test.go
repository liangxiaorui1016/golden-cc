package data

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMechanicKeyAndLocalArt(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"纹章之书 II", "纹章之书"},
		{"贪欲恶魔I", "贪欲恶魔"},
		{"皮尔特沃夫秩序密钥", "皮尔特沃夫秩序钥匙"},
		{"打捞桶+", "打捞桶"},
		{"装备百宝袋 II", "装备百宝袋"},
		{"普普通通", "普普通通"},
	}
	for _, item := range cases {
		if got := MechanicKey(item.name); got != item.want {
			t.Fatalf("MechanicKey(%q) 应为 %q，实际 %q", item.name, item.want, got)
		}
	}
	names := []string{"皮尔特沃夫秩序钥匙", "斯莫德", "解锁天梯", "纹章之书 II", "贪欲恶魔 I", "贪欲恶魔 II"}
	for _, name := range names {
		if LocalMechanicArt(name) == "" {
			t.Fatalf("机制条目 %q 应有本地美术", name)
		}
	}
	if LocalMechanicArt("贪欲恶魔 I") == LocalMechanicArt("贪欲恶魔 II") {
		t.Fatalf("贪欲恶魔 I 与 II 的美术不应相同")
	}
	if LocalMechanicArt("未收录的机制条目") != "" {
		t.Fatalf("未收录的机制条目不应有本地美术")
	}
}

func TestRowArtRules(t *testing.T) {
	withPicture := rowArt(map[string]any{"picture": "https://game.gtimg.cn/images/x.png", "price": "4"})
	if withPicture.Picture != "https://game.gtimg.cn/images/x.png" || withPicture.Price == nil || *withPicture.Price != 4 {
		t.Fatalf("美术与费用解析错误：%+v", withPicture)
	}
	iconOnly := rowArt(map[string]any{"icon": "https://game.gtimg.cn/images/i.png"})
	if iconOnly.Picture != "https://game.gtimg.cn/images/i.png" || iconOnly.Price != nil {
		t.Fatalf("icon 回退错误：%+v", iconOnly)
	}
	if bad := rowArt(map[string]any{"picture": "assets/local.png", "price": "7"}); bad.Picture != "" || bad.Price != nil {
		t.Fatalf("非 http 图与越界费用应丢弃：%+v", bad)
	}
	if zero := rowArt(map[string]any{"price": "0"}); zero.Price != nil {
		t.Fatalf("费用 0 应丢弃：%+v", zero)
	}
	if empty := rowArt(nil); empty.Picture != "" || empty.Price != nil {
		t.Fatalf("空行应返回空美术：%+v", empty)
	}
}

func TestLookupArtByNameAndMechanicArt(t *testing.T) {
	equipPic := "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/equip/3505.png"
	equipMap := ArtMapOf(RowSetOf(map[string]map[string]any{
		"3505": {"id": "3505", "name": "纹章之书", "picture": equipPic},
	}))
	if exact := LookupArtByName(equipMap, "纹章之书 II"); exact == nil || exact.Picture != equipPic {
		t.Fatalf("按名称模糊命中错误：%+v", exact)
	}
	if miss := LookupArtByName(equipMap, "贪欲恶魔 I"); miss != nil {
		t.Fatalf("不应命中无关条目：%+v", miss)
	}
	tierPic := "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/hex/tier2.png"
	tierMap := ArtMapOf(RowSetOf(map[string]map[string]any{
		"1": {"id": "1", "name": "装备百宝袋I", "picture": "https://game.gtimg.cn/images/lol/act/jkzlk/gamedata/hex/tier1.png"},
		"2": {"id": "2", "name": "装备百宝袋II", "picture": tierPic},
	}))
	if hit := LookupArtByName(tierMap, "装备百宝袋 II"); hit == nil || hit.Picture != tierPic {
		t.Fatalf("档位条目应命中 II 档图：%+v", hit)
	}
	if hit := LookupArtByName(tierMap, "装备百宝袋"); hit == nil || hit.Picture == "" {
		t.Fatalf("泛化名称应模糊命中：%+v", hit)
	}
	byCategory := map[ChangeCategory]map[string]ChangeArt{ChangeCategoryEquip: equipMap}
	if art := MechanicArt("纹章之书 II", byCategory); art.Picture == equipPic {
		t.Fatalf("纹章之书 II 应优先命中本地美术：%+v", art)
	}
	if art := MechanicArt("纹章之书 III", byCategory); art.Picture != equipPic {
		t.Fatalf("纹章之书 III 应回退到装备美术：%+v", art)
	}
	if art := MechanicArt("未收录的机制条目", byCategory); art.Picture != "" {
		t.Fatalf("未收录机制不应有美术：%+v", art)
	}
	if art := MechanicArt("随便", nil); art.Picture != "" {
		t.Fatalf("空美术表应返回空：%+v", art)
	}
}

func TestClassifyDirection(t *testing.T) {
	cases := []struct {
		label string
		old   string
		new   string
		want  ChangeDirection
	}{
		{"护盾值", "325", "300", ChangeDirectionNerf},
		{"伤害", "100", "120", ChangeDirectionBuff},
		{"阶段", "4-3", "4-1", ChangeDirectionUnknown},
		{"初始/最大法力值", "30/70", "30/65", ChangeDirectionBuff},
		{"冷却时间", "10", "8", ChangeDirectionBuff},
		{"最大法力值", "70", "60", ChangeDirectionBuff},
		{"受到伤害", "50", "40", ChangeDirectionBuff},
		{"持续时间", "4", "5", ChangeDirectionBuff},
		{"伤害", "1,200", "1,000", ChangeDirectionNerf},
		{"伤害", "100", "100", ChangeDirectionUnknown},
		{"伤害", "100/200", "120", ChangeDirectionUnknown},
		{"描述", "abc", "abd", ChangeDirectionUnknown},
		{"混合", "10/20", "20/10", ChangeDirectionUnknown},
		{"生命值", "100", "120", ChangeDirectionBuff},
	}
	for _, item := range cases {
		if got := ClassifyDirection(item.label, item.old, item.new); got != item.want {
			t.Fatalf("ClassifyDirection(%q,%q,%q) 应为 %q，实际 %q", item.label, item.old, item.new, item.want, got)
		}
	}
}

func TestCombineAndAggregateDirections(t *testing.T) {
	if got := CombineDirections([]ChangeDirection{ChangeDirectionBuff, ChangeDirectionBuff}); got != ChangeDirectionBuff {
		t.Fatalf("同向增强应为 buff：%q", got)
	}
	if got := CombineDirections([]ChangeDirection{ChangeDirectionBuff, ChangeDirectionNerf}); got != ChangeDirectionMixed {
		t.Fatalf("反向应为 mixed：%q", got)
	}
	if got := CombineDirections([]ChangeDirection{ChangeDirectionUnknown, ChangeDirectionUnknown}); got != ChangeDirectionUnknown {
		t.Fatalf("全未知应为 unknown：%q", got)
	}
	changes := []VersionChange{
		{Label: "护盾值", Old: "325", New: "300", Text: "护盾值：325 ⇒ 300"},
		{Label: "伤害", Old: "100", New: "120", Text: "伤害：100 ⇒ 120"},
	}
	if got := AggregateChangeDirections(changes); got != ChangeDirectionMixed {
		t.Fatalf("一增一削弱应为 mixed：%q", got)
	}
	onlyNerf := []VersionChange{{Label: "护盾值", Old: "325", New: "300", Text: "护盾值：325 ⇒ 300"}}
	if got := AggregateChangeDirections(onlyNerf); got != ChangeDirectionNerf {
		t.Fatalf("单项削弱应为 nerf：%q", got)
	}
	withUncertain := append(append([]VersionChange{}, onlyNerf...), VersionChange{Label: "描述", Text: "没有数值"})
	if got := AggregateChangeDirections(withUncertain); got != ChangeDirectionMixed {
		t.Fatalf("含不确定项时应降级为 mixed：%q", got)
	}
	onlyUncertain := []VersionChange{{Label: "描述", Text: "没有数值"}}
	if got := AggregateChangeDirections(onlyUncertain); got != ChangeDirectionUnknown {
		t.Fatalf("全不确定应为 unknown：%q", got)
	}
}

const announcementFixture = "【棱彩音乐盛典·平衡性调整】\n——英雄调整\n安妮\n护盾值：325 ⇒ 300\n" +
	"——强化符文调整\n测试符文\n生命值：100 ⇒ 120，护甲：50 ⇒ 60\n" +
	"【大橘大利·调整】\n——卡牌新增\n一步到位\n3-5阶段你所有的资源会被转化。\n"

func TestParseAnnouncement(t *testing.T) {
	parsed := ParseAnnouncement(announcementFixture)
	if len(parsed.Warnings) != 0 {
		t.Fatalf("不应有解析提示：%v", parsed.Warnings)
	}
	if len(parsed.Items) != 3 {
		t.Fatalf("应解析出 3 条，实际 %d：%+v", len(parsed.Items), parsed.Items)
	}
	annie := parsed.Items[0]
	if annie.Name != "安妮" || annie.Category != ChangeCategoryHero || annie.Change != ChangeKindAdjusted {
		t.Fatalf("安妮条目字段错误：%+v", annie)
	}
	if annie.Direction != ChangeDirectionNerf || annie.Confidence != "confirmed" || !annie.Numeric {
		t.Fatalf("安妮条目判定错误：%+v", annie)
	}
	if len(annie.Changes) != 1 || annie.Changes[0].Label != "护盾值" || annie.Changes[0].Old != "325" || annie.Changes[0].New != "300" {
		t.Fatalf("安妮条目数值错误：%+v", annie.Changes)
	}
	if annie.Detail != "护盾值：325 ⇒ 300" {
		t.Fatalf("安妮条目摘要错误：%q", annie.Detail)
	}
	if annie.Unnamed || len(annie.Sources) != 0 || annie.ID != "" {
		t.Fatalf("解析阶段不应带来源与 id：%+v", annie)
	}
	multi := parsed.Items[1]
	if multi.Name != "测试符文" || multi.Category != ChangeCategoryAugment {
		t.Fatalf("多箭头条目字段错误：%+v", multi)
	}
	if multi.Confidence != "pending" {
		t.Fatalf("多箭头条目应为待确认：%+v", multi)
	}
	if multi.Direction != ChangeDirectionUnknown || multi.Numeric {
		t.Fatalf("多箭头条目方向与数值标记错误：%+v", multi)
	}
	added := parsed.Items[2]
	if added.Name != "一步到位" || added.Change != ChangeKindAdded || added.Category != ChangeCategoryMechanic {
		t.Fatalf("卡牌新增条目字段错误：%+v", added)
	}
	if added.Confidence != "confirmed" {
		t.Fatalf("卡牌新增条目应为已确认：%+v", added)
	}
	if added.Detail != "3-5阶段你所有的资源会被转化。" {
		t.Fatalf("卡牌新增条目摘要错误：%q", added.Detail)
	}
	empty := ParseAnnouncement("【某个章节】\n随便一行\n")
	if len(empty.Items) != 0 || len(empty.Warnings) != 1 || empty.Warnings[0] != "公告中没有解析到「调整」章节的条目" {
		t.Fatalf("无调整章节应给提示：%+v", empty)
	}
}

func TestParseAnnouncementUnnamed(t *testing.T) {
	parsed := ParseAnnouncement("【X·调整】\n——英雄调整\n该英雄现在造成 100 点伤害。\n数值：100 ⇒ 120\n")
	if len(parsed.Items) != 1 {
		t.Fatalf("应解析出 1 条：%+v", parsed.Items)
	}
	item := parsed.Items[0]
	if !item.Unnamed || item.Name != "（未具名条目）" {
		t.Fatalf("未具名条目命名错误：%+v", item)
	}
	if len(item.Changes) != 2 {
		t.Fatalf("未具名条目明细条数错误：%+v", item.Changes)
	}
	if item.Direction != ChangeDirectionUnknown {
		t.Fatalf("含无箭头明细时应为方向待确认：%+v", item)
	}
}

func TestDiffTextChanges(t *testing.T) {
	changes := DiffTextChanges("造成100伤害", "造成120伤害", "技能描述")
	if len(changes) != 1 {
		t.Fatalf("应产出 1 条数值差异：%+v", changes)
	}
	if changes[0].Old != "100" || changes[0].New != "120" || changes[0].Text != "100 ⇒ 120" || changes[0].Label != "技能描述" {
		t.Fatalf("数值差异字段错误：%+v", changes[0])
	}
	if same := DiffTextChanges("造成 100 伤害", "造成100伤害", "技能描述"); same != nil {
		t.Fatalf("空白差异应忽略：%+v", same)
	}
	textOnly := DiffTextChanges("现在造成伤害", "现在造成大量伤害", "描述")
	if len(textOnly) != 1 || textOnly[0].Old != "" || textOnly[0].New != "大量" {
		t.Fatalf("纯文本差异错误：%+v", textOnly)
	}
	long := strings.Repeat("甲", 200)
	longChange := DiffTextChanges(long, strings.Repeat("乙", 200), "描述")
	if len(longChange) != 1 || len([]rune(longChange[0].Old)) != 160 || len([]rune(longChange[0].New)) != 160 {
		t.Fatalf("长文本应截断到 160 字：%+v", longChange)
	}
	segments := strings.Split(longChange[0].Text, " ⇒ ")
	if len(segments) != 2 || len([]rune(segments[0])) != 80 || len([]rune(segments[1])) != 80 {
		t.Fatalf("长文本摘要应截断到 80 字：%q", longChange[0].Text)
	}
}

func TestDiffVersionData(t *testing.T) {
	items := DiffVersionData(
		DataFileChess,
		RowSetOf(map[string]map[string]any{
			"1": {"id": "1", "name": "甲", "skillDesc": "造成100伤害"},
			"3": {"id": "3", "name": "丙", "skillDesc": "已下线"},
		}),
		RowSetOf(map[string]map[string]any{
			"1": {"id": "1", "name": "甲", "skillDesc": "造成120伤害"},
			"2": {"id": "2", "name": "乙", "skillDesc": "新英雄"},
		}),
	)
	if len(items) != 3 {
		t.Fatalf("应产出 3 条：%+v", items)
	}
	added := items[0]
	if added.Name != "乙" || added.Change != ChangeKindAdded || added.Category != ChangeCategoryHero {
		t.Fatalf("新增条目错误：%+v", added)
	}
	if added.Detail != "" || added.Numeric || added.Direction != ChangeDirectionUnknown {
		t.Fatalf("新增条目附属性错误：%+v", added)
	}
	removed := items[1]
	if removed.Name != "丙" || removed.Change != ChangeKindRemoved || removed.Category != ChangeCategoryHero {
		t.Fatalf("移除条目错误：%+v", removed)
	}
	adjusted := items[2]
	if adjusted.Name != "甲" || adjusted.Change != ChangeKindAdjusted {
		t.Fatalf("调整条目错误：%+v", adjusted)
	}
	if !adjusted.Numeric || adjusted.Direction != ChangeDirectionUnknown {
		t.Fatalf("调整条目数值与方向错误：%+v", adjusted)
	}
	if len(adjusted.Changes) != 1 || adjusted.Changes[0].Old != "100" || adjusted.Changes[0].New != "120" {
		t.Fatalf("调整条目差异错误：%+v", adjusted.Changes)
	}
	if adjusted.Changes[0].Text != "技能描述：100 ⇒ 120" {
		t.Fatalf("调整条目摘要应带字段名：%q", adjusted.Changes[0].Text)
	}
	renamed := DiffVersionData(
		DataFileEquip,
		RowSetOf(map[string]map[string]any{"7": {"id": "7", "name": "旧名", "desc": "x"}}),
		RowSetOf(map[string]map[string]any{"7": {"id": "7", "name": "新名", "desc": "x"}}),
	)
	if len(renamed) != 1 || renamed[0].Changes[0].Label != "名称" || renamed[0].Changes[0].Text != "旧名 ⇒ 新名" {
		t.Fatalf("改名条目错误：%+v", renamed)
	}
	sameName := DiffVersionData(
		DataFileTrait,
		RowSetOf(map[string]map[string]any{
			"1": {"id": "1", "name": "同名", "desc": "造成100伤害"},
			"2": {"id": "2", "name": "同名", "desc": "造成100伤害"},
		}),
		RowSetOf(map[string]map[string]any{
			"1": {"id": "1", "name": "同名", "desc": "造成120伤害"},
			"2": {"id": "2", "name": "同名", "desc": "造成120伤害"},
		}),
	)
	if len(sameName) != 1 {
		t.Fatalf("同名条目应合并为 1 条：%+v", sameName)
	}
	if len(sameName[0].Changes) != 1 {
		t.Fatalf("同名条目重复差异应去重：%+v", sameName[0].Changes)
	}
}

func TestMergeChangeItems(t *testing.T) {
	announcement := VersionChangeItem{
		Category:   ChangeCategoryHero,
		Change:     ChangeKindAdjusted,
		Name:       "安妮",
		Changes:    []VersionChange{{Label: "护盾值", Old: "325", New: "300", Text: "护盾值：325 ⇒ 300"}},
		Detail:     "护盾值：325 ⇒ 300",
		Direction:  ChangeDirectionNerf,
		Confidence: "confirmed",
		Numeric:    true,
		Sources:    []VersionChangeSource{{Kind: "announcement", AnnouncementID: "9001"}},
	}
	data := VersionChangeItem{
		Category:   ChangeCategoryHero,
		Change:     ChangeKindAdjusted,
		Name:       "安妮",
		Changes:    []VersionChange{{Label: "技能描述", Old: "325", New: "300", Text: "技能描述：325 ⇒ 300"}},
		Detail:     "技能描述：325 ⇒ 300",
		Direction:  ChangeDirectionUnknown,
		Confidence: "confirmed",
		Numeric:    true,
		Picture:    "https://game.gtimg.cn/images/annie.png",
		Sources:    []VersionChangeSource{{Kind: "versionData", File: "chess.js"}},
	}
	merged := MergeChangeItems([]VersionChangeItem{announcement, data})
	if len(merged) != 1 {
		t.Fatalf("同名同类别同变动应合并：%+v", merged)
	}
	item := merged[0]
	if len(item.Sources) != 2 {
		t.Fatalf("来源应合并为 2 条：%+v", item.Sources)
	}
	if len(item.Changes) != 1 {
		t.Fatalf("数值相同的差异应去重：%+v", item.Changes)
	}
	if item.Picture != "https://game.gtimg.cn/images/annie.png" {
		t.Fatalf("美术应回填：%q", item.Picture)
	}
	if item.Direction != ChangeDirectionNerf {
		t.Fatalf("方向应重新聚合：%q", item.Direction)
	}
	if item.ID != "hero:adjusted:安妮" {
		t.Fatalf("id 规则错误：%q", item.ID)
	}

	fuzzy := MergeChangeItems([]VersionChangeItem{
		{
			Category:   ChangeCategoryHero,
			Change:     ChangeKindAdjusted,
			Name:       "阿卡丽",
			Changes:    []VersionChange{{Label: "伤害", Old: "100", New: "120", Text: "伤害：100 ⇒ 120"}},
			Confidence: "confirmed",
			Sources:    []VersionChangeSource{{Kind: "announcement", AnnouncementID: "1"}},
		},
		{
			Category:   ChangeCategoryHero,
			Change:     ChangeKindAdjusted,
			Name:       "阿卡丽（加强）",
			Changes:    []VersionChange{{Label: "伤害", Old: "100", New: "120", Text: "伤害：100 ⇒ 120"}},
			Confidence: "pending",
			Sources:    []VersionChangeSource{{Kind: "announcement", AnnouncementID: "2"}},
		},
	})
	if len(fuzzy) != 1 {
		t.Fatalf("包含关系的同名条目应模糊合并：%+v", fuzzy)
	}
	if len(fuzzy[0].Sources) != 2 || fuzzy[0].Confidence != "confirmed" {
		t.Fatalf("模糊合并来源与确认状态错误：%+v", fuzzy[0])
	}
	ids := MergeChangeItems([]VersionChangeItem{
		{Category: ChangeCategoryHero, Change: ChangeKindAdded, Name: "重复", Sources: []VersionChangeSource{}},
		{Category: ChangeCategoryEquip, Change: ChangeKindAdded, Name: "重复", Sources: []VersionChangeSource{}},
	})
	if len(ids) != 2 || ids[0].ID != "hero:added:重复" || ids[1].ID != "equip:added:重复" {
		t.Fatalf("不同类别应各自成条：%+v", ids)
	}
}

func TestFilterAndGroupChangeItems(t *testing.T) {
	items := []VersionChangeItem{
		{Category: ChangeCategoryHero, Change: ChangeKindAdjusted, Name: "安妮", Detail: "护盾值：325 ⇒ 300", Direction: ChangeDirectionNerf, Changes: []VersionChange{{Text: "护盾值：325 ⇒ 300"}}},
		{Category: ChangeCategoryHero, Change: ChangeKindAdjusted, Name: "萨勒芬妮", Detail: "伤害：100 ⇒ 120", Direction: ChangeDirectionBuff, Changes: []VersionChange{{Text: "伤害：100 ⇒ 120"}}},
		{Category: ChangeCategoryEquip, Change: ChangeKindAdded, Name: "蓝霸符", Detail: "", Direction: ChangeDirectionUnknown},
		{Category: ChangeCategoryMechanic, Change: ChangeKindAdjusted, Name: "一步到位", Detail: "阶段变化", Direction: ChangeDirectionUnknown},
		{Category: ChangeCategoryTrait, Change: ChangeKindRemoved, Name: "护卫", Detail: "", Direction: ChangeDirectionUnknown},
	}
	nerfOnly := FilterChangeItems(items, ChangeFilter{Category: ChangeCategoryAll, Only: ChangeOnlyNerf})
	if len(nerfOnly) != 1 || nerfOnly[0].Name != "安妮" {
		t.Fatalf("仅削弱筛选错误：%+v", nerfOnly)
	}
	heroes := FilterChangeItems(items, ChangeFilter{Category: ChangeCategoryHero, Only: ChangeOnlyAll})
	if len(heroes) != 2 {
		t.Fatalf("类别筛选错误：%+v", heroes)
	}
	keyword := FilterChangeItems(items, ChangeFilter{Category: ChangeCategoryAll, Only: ChangeOnlyAll, Keyword: " 萨勒芬妮 "})
	if len(keyword) != 1 || keyword[0].Name != "萨勒芬妮" {
		t.Fatalf("关键词筛选错误：%+v", keyword)
	}
	byDetail := FilterChangeItems(items, ChangeFilter{Category: ChangeCategoryAll, Only: ChangeOnlyAll, Keyword: "护盾"})
	if len(byDetail) != 1 || byDetail[0].Name != "安妮" {
		t.Fatalf("关键词应检索明细：%+v", byDetail)
	}
	groups := GroupChangeItems(items)
	if len(groups) != 4 {
		t.Fatalf("分组数量错误：%d", len(groups))
	}
	if groups[0].Category != ChangeCategoryHero || groups[0].Total != 2 || len(groups[0].Adjusted) != 2 {
		t.Fatalf("英雄分组错误：%+v", groups[0])
	}
	if groups[1].Category != ChangeCategoryEquip || len(groups[1].Added) != 1 {
		t.Fatalf("装备分组错误：%+v", groups[1])
	}
	if groups[2].Category != ChangeCategoryTrait || len(groups[2].Removed) != 1 {
		t.Fatalf("羁绊分组错误：%+v", groups[2])
	}
	if groups[3].Category != ChangeCategoryMechanic || groups[3].Label != "机制" {
		t.Fatalf("机制分组错误：%+v", groups[3])
	}
	if empty := GroupChangeItems(nil); len(empty) != 0 {
		t.Fatalf("空列表不应有分组：%+v", empty)
	}
}

func TestAnnouncementLabelAndMatch(t *testing.T) {
	if got := AnnouncementLabel("《金铲铲之战》19.19.4 版本更新公告"); got != "19.4" {
		t.Fatalf("版本号提取错误：%q", got)
	}
	if got := AnnouncementLabel("《金铲铲之战》19.19a 版本更新公告"); got != "19.19a" {
		t.Fatalf("带字母后缀的版本号提取错误：%q", got)
	}
	if got := AnnouncementLabel("《金铲铲之战》1月1日更新 问题修复公告"); got != "" {
		t.Fatalf("无版本号应返回空：%q", got)
	}
	entry := VersionEntry{VersionStartTime: "2026-12-23", Version: "19.19.4"}
	news := []OfficialNewsItem{
		{ID: "1", Title: "《金铲铲之战》12月24日版本更新公告", PublishTime: "2026-12-24 10:00:00"},
		{ID: "2", Title: "《金铲铲之战》12月23日更新 问题修复公告", PublishTime: "2026-12-23 10:00:00"},
		{ID: "3", Title: "《金铲铲之战》19.19.4 版本更新公告", PublishTime: "2026-12-23 10:00:00"},
		{ID: "4", Title: "12月23日版本更新公告", Created: "2026-12-23 09:00:00"},
	}
	matched := MatchAnnouncement(entry, news)
	if matched == nil || matched.ID != "3" {
		t.Fatalf("公告匹配错误：%+v", matched)
	}
	if none := MatchAnnouncement(VersionEntry{VersionStartTime: ""}, news); none != nil {
		t.Fatalf("无开始日期不应匹配：%+v", none)
	}
	if none := MatchAnnouncement(VersionEntry{VersionStartTime: "2026-12-23"}, []OfficialNewsItem{
		{ID: "9", Title: "《金铲铲之战》12月23日更新 问题修复公告", PublishTime: "2026-12-23 10:00:00"},
	}); none != nil {
		t.Fatalf("问题修复公告不应匹配：%+v", none)
	}
	if far := MatchAnnouncement(VersionEntry{VersionStartTime: "2026-12-23"}, []OfficialNewsItem{
		{ID: "9", Title: "《金铲铲之战》12月28日版本更新公告", PublishTime: "2026-12-28 10:00:00"},
	}); far != nil {
		t.Fatalf("超出 ±2 天的公告不应匹配：%+v", far)
	}
}

func versionEntryFixture(version string, start string, newest int, prefix string) map[string]any {
	return map[string]any{
		"mode":               "19",
		"season":             "S20",
		"version":            version,
		"name":               "棱彩音乐盛典",
		"version_start_time": start,
		"is_newest_version":  newest,
		"herourl":            prefix + "/chess.js",
		"equipurl":           prefix + "/equip.js",
		"traiturl":           prefix + "/trait.js",
		"hexurl":             prefix + "/hex.js",
	}
}

func TestLoadVersionChanges(t *testing.T) {
	var detailHits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/basicConfig.js":
			_, _ = w.Write([]byte("var mode = '19'\nvar season = 'S20'\nvar channel = '11';"))
		case r.URL.Path == "/versiondataconfig.js":
			entries := []map[string]any{
				versionEntryFixture("19.19.3", "2026-12-16", 0, "/js/v3"),
				versionEntryFixture("19.19.4", "2026-12-23", 1, "/js/v4"),
			}
			data, _ := json.Marshal(entries)
			_, _ = w.Write(data)
		case r.URL.Path == "/js/v3/chess.js":
			_, _ = w.Write([]byte(`{"data":{"11550":{"id":"11550","name":"安妮","skillDesc":"造成325点伤害","price":"4","picture":"https://game.gtimg.cn/images/annie.png"}}}`))
		case r.URL.Path == "/js/v4/chess.js":
			_, _ = w.Write([]byte(`{"data":{"11550":{"id":"11550","name":"安妮","skillDesc":"造成300点伤害","price":"4","picture":"https://game.gtimg.cn/images/annie.png"},"11551":{"id":"11551","name":"乙","skillDesc":"新英雄","price":"5","picture":"https://game.gtimg.cn/images/yi.png"}}}`))
		case strings.HasPrefix(r.URL.Path, "/js/"):
			_, _ = w.Write([]byte(`{"data":{}}`))
		case r.URL.Path == "/news":
			_, _ = w.Write([]byte(`{"status":0,"data":{"total":2,"items":[
				{"iDocID":"9001","sTitle":"《金铲铲之战》19.19.4 版本更新公告","sIdxTime":"2026-12-23 10:00:00"},
				{"iDocID":"9002","sTitle":"《金铲铲之战》19.19.3 版本更新公告","sIdxTime":"2026-12-16 10:00:00"}
			]}}`))
		case r.URL.Path == "/detail":
			detailHits++
			_, _ = w.Write([]byte(`{"status":0,"data":[{"sTitle":"更新公告","sContent":"<p>【棱彩音乐盛典·调整】</p><p>——英雄调整</p><p>安妮</p><p>护盾值：325 ⇒ 300</p><p>——装备调整</p><p>蓝霸符</p><p>法术加成：10 ⇒ 20</p>"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	restoreURLs(t)
	resetOfficialState(newTestKV())
	t.Cleanup(ResetOfficialSeasonCache)
	BasicConfigURL = server.URL + "/basicConfig.js"
	VersionConfigURL = server.URL + "/versiondataconfig.js"
	GtimgJSBase = server.URL
	NewsListURL = server.URL + "/news"
	NewsDetailURL = server.URL + "/detail"

	result, err := LoadVersionChanges(context.Background())
	if err != nil {
		t.Fatalf("版本变动拉取失败：%v", err)
	}
	if detailHits != 1 {
		t.Fatalf("公告正文应请求 1 次，实际 %d", detailHits)
	}
	if result.From.Version != "19.19.3" || result.To.Version != "19.19.4" {
		t.Fatalf("版次顺序错误：%s → %s", result.From.Version, result.To.Version)
	}
	if result.To.StartDate != "2026-12-23" || result.To.Season != "S20" || result.To.SeasonName != "棱彩音乐盛典" {
		t.Fatalf("目标版本信息错误：%+v", result.To)
	}
	if result.To.Announcement == nil || result.To.Announcement.ID != "9001" || result.To.Announcement.Label != "19.4" {
		t.Fatalf("目标版本文档信息错误：%+v", result.To.Announcement)
	}
	if result.From.Announcement == nil || result.From.Announcement.ID != "9002" {
		t.Fatalf("来源版本文档信息错误：%+v", result.From.Announcement)
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("不应有解析提示：%v", result.Warnings)
	}
	if len(result.Notes) != 3 {
		t.Fatalf("说明条数错误：%v", result.Notes)
	}
	if len(result.Items) != 3 {
		t.Fatalf("合并后条目数错误：%d %+v", len(result.Items), result.Items)
	}
	annie := result.Items[0]
	if annie.Name != "安妮" || annie.Category != ChangeCategoryHero || annie.Change != ChangeKindAdjusted {
		t.Fatalf("安妮合并条目字段错误：%+v", annie)
	}
	if len(annie.Sources) != 2 || annie.Sources[0].Kind != "announcement" || annie.Sources[1].Kind != "versionData" {
		t.Fatalf("安妮合并条目来源错误：%+v", annie.Sources)
	}
	if annie.Sources[0].AnnouncementID != "9001" || annie.Sources[0].Version != "19.19.4" || annie.Sources[0].VersionLabel != "19.4" {
		t.Fatalf("公告来源字段错误：%+v", annie.Sources[0])
	}
	if annie.Sources[0].Date != "2026-12-23" {
		t.Fatalf("公告来源日期错误：%q", annie.Sources[0].Date)
	}
	if annie.Sources[1].File != "chess.js" || annie.Sources[1].URL != server.URL+"/js/v4/chess.js" || annie.Sources[1].Title != "官方版本数据 chess.js" {
		t.Fatalf("版本数据来源字段错误：%+v", annie.Sources[1])
	}
	if len(annie.Changes) != 1 || annie.Changes[0].Label != "护盾值" {
		t.Fatalf("安妮合并条目差异错误：%+v", annie.Changes)
	}
	if annie.Direction != ChangeDirectionNerf || !annie.Numeric || annie.Confidence != "confirmed" {
		t.Fatalf("安妮合并条目判定错误：%+v", annie)
	}
	if annie.Picture != "https://game.gtimg.cn/images/annie.png" || annie.Price.Float() != 4 {
		t.Fatalf("安妮合并条目美术回填错误：%+v", annie)
	}
	if annie.ID != "hero:adjusted:安妮" {
		t.Fatalf("安妮合并条目 id 错误：%q", annie.ID)
	}
	equipItem := result.Items[1]
	if equipItem.Name != "蓝霸符" || equipItem.Category != ChangeCategoryEquip || equipItem.Direction != ChangeDirectionBuff {
		t.Fatalf("蓝霸符条目错误：%+v", equipItem)
	}
	if len(equipItem.Sources) != 1 || equipItem.Sources[0].Kind != "announcement" {
		t.Fatalf("蓝霸符来源错误：%+v", equipItem.Sources)
	}
	added := result.Items[2]
	if added.Name != "乙" || added.Change != ChangeKindAdded || added.Category != ChangeCategoryHero {
		t.Fatalf("新增英雄条目错误：%+v", added)
	}
	if added.Picture != "https://game.gtimg.cn/images/yi.png" || added.Price.Float() != 5 {
		t.Fatalf("新增英雄美术错误：%+v", added)
	}
	if len(added.Sources) != 1 || added.Sources[0].Kind != "versionData" || added.Sources[0].File != "chess.js" {
		t.Fatalf("新增英雄来源错误：%+v", added.Sources)
	}
	if added.ID != "hero:added:乙" {
		t.Fatalf("新增英雄 id 错误：%q", added.ID)
	}
}

func TestLoadVersionChangesWithoutAnnouncement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/basicConfig.js":
			_, _ = w.Write([]byte("var mode = '19'\nvar season = 'S20'\nvar channel = '11';"))
		case r.URL.Path == "/versiondataconfig.js":
			entries := []map[string]any{
				versionEntryFixture("19.19.3", "2026-12-16", 0, "/js/v3"),
				versionEntryFixture("19.19.4", "2026-12-23", 1, "/js/v4"),
			}
			data, _ := json.Marshal(entries)
			_, _ = w.Write(data)
		case r.URL.Path == "/js/v3/chess.js":
			_, _ = w.Write([]byte(`{"data":{"1":{"id":"1","name":"甲","skillDesc":"造成100伤害"}}}`))
		case r.URL.Path == "/js/v4/chess.js":
			_, _ = w.Write([]byte(`{"data":{"1":{"id":"1","name":"甲","skillDesc":"造成120伤害"}}}`))
		case strings.HasPrefix(r.URL.Path, "/js/"):
			_, _ = w.Write([]byte(`{"data":{}}`))
		case r.URL.Path == "/news":
			_, _ = w.Write([]byte(`{"status":0,"data":{"total":0,"items":[]}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	restoreURLs(t)
	resetOfficialState(newTestKV())
	t.Cleanup(ResetOfficialSeasonCache)
	BasicConfigURL = server.URL + "/basicConfig.js"
	VersionConfigURL = server.URL + "/versiondataconfig.js"
	GtimgJSBase = server.URL
	NewsListURL = server.URL + "/news"

	result, err := LoadVersionChanges(context.Background())
	if err != nil {
		t.Fatalf("无公告时仍应比较版本数据：%v", err)
	}
	if result.To.Announcement != nil {
		t.Fatalf("无匹配公告时不应有公告：%+v", result.To.Announcement)
	}
	if len(result.Warnings) != 1 || result.Warnings[0] != "未找到当前版本对应的官方更新公告，仅比较官方版本数据" {
		t.Fatalf("缺公告提示错误：%v", result.Warnings)
	}
	if len(result.Items) != 1 || result.Items[0].Name != "甲" {
		t.Fatalf("版本数据条目错误：%+v", result.Items)
	}
	if len(result.Items[0].Sources) != 1 || result.Items[0].Sources[0].Kind != "versionData" {
		t.Fatalf("版本数据来源错误：%+v", result.Items[0].Sources)
	}
}

func TestLoadVersionChangesInsufficientVersions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/basicConfig.js":
			_, _ = w.Write([]byte("var mode = '19'\nvar season = 'S20'\nvar channel = '11';"))
		case "/versiondataconfig.js":
			entries := []map[string]any{versionEntryFixture("19.19.4", "2026-12-23", 1, "/js/v4")}
			data, _ := json.Marshal(entries)
			_, _ = w.Write(data)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	restoreURLs(t)
	resetOfficialState(newTestKV())
	t.Cleanup(ResetOfficialSeasonCache)
	BasicConfigURL = server.URL + "/basicConfig.js"
	VersionConfigURL = server.URL + "/versiondataconfig.js"
	GtimgJSBase = server.URL
	if _, err := LoadVersionChanges(context.Background()); err == nil || err.Error() != "当前赛季版本不足两个，无法比较" {
		t.Fatalf("版本不足应报指定错误：%v", err)
	}
}
