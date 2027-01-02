package data

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const kdaPicture = "https://game.gtimg.cn/images/lol/act/jkzlk/mode19s20/trait/s19_trait_icon_kda.png"

func traitRow(tierID string, samples, playRate, avgPlacement, top4Rate, topRate float64) TraitStatsRow {
	return TraitStatsRow{
		RowMetrics: RowMetrics{
			SampleCount:  Num(samples),
			PlayRate:     Num(playRate),
			AvgPlacement: Num(avgPlacement),
			Top4Rate:     Num(top4Rate),
			TopRate:      Num(topRate),
		},
		TraitTierID: FlexID(tierID),
		TraitID:     "507",
		Name:        "K/DA",
		Picture:     kdaPicture,
	}
}

func kdaTiers() []TraitStatsRow {
	return []TraitStatsRow{
		traitRow("85630101", 26935, 1.38, 4.7, 46.29, 10.01),
		traitRow("85630102", 8813, 0.45, 3, 81.3, 21.65),
		traitRow("85630103", 1814, 0.09, 2.74, 85.06, 25.91),
		traitRow("85630104", 191, 0.01, 3.1, 76.44, 23.56),
		traitRow("85630106", 100, 0.01, 5.26, 36, 5),
	}
}

func TestNormalizeStatsRowsTraitMerge(t *testing.T) {
	rows := NormalizeStatsRows[TraitStatsRow, *TraitStatsRow](StatsTrait, kdaTiers())
	if len(rows) != 1 {
		t.Fatalf("合并后应为 1 行，实际 %d", len(rows))
	}
	row := rows[0]
	if row.TraitID != "507" || row.Name != "K/DA" {
		t.Fatalf("实体字段错误：%v %v", row.TraitID, row.Name)
	}
	if got := row.SampleCount.Float(); got != 37853 {
		t.Fatalf("样本求和错误：%v", got)
	}
	if got := row.AvgPlacement.Float(); got != 4.2 {
		t.Fatalf("平均名次加权错误：%v", got)
	}
	if got := row.Top4Rate.Float(); got != 56.42 {
		t.Fatalf("前四率加权错误：%v", got)
	}
	if got := row.TopRate.Float(); got != 13.54 {
		t.Fatalf("登顶率加权错误：%v", got)
	}
	if got := row.PlayRate.Float(); got != 1.94 {
		t.Fatalf("出场率相加错误：%v", got)
	}
	if row.TraitTierID != "85630101" {
		t.Fatalf("激活档位应取样本最多的档：%v", row.TraitTierID)
	}
	wantTiers := []string{"85630101", "85630102", "85630103", "85630104", "85630106"}
	if len(row.Tiers) != len(wantTiers) {
		t.Fatalf("档位数错误：%d", len(row.Tiers))
	}
	for i, want := range wantTiers {
		if string(row.Tiers[i].TraitTierID) != want {
			t.Fatalf("档位 %d 应为 %s，实际 %s", i, want, row.Tiers[i].TraitTierID)
		}
	}
	wantSamples := []float64{26935, 8813, 1814, 191, 100}
	for i, want := range wantSamples {
		if got := row.Tiers[i].SampleCount.Float(); got != want {
			t.Fatalf("档位 %d 样本应为 %v，实际 %v", i, want, got)
		}
	}
	if got := StatsEntityID(StatsTrait, &row); got != "507" {
		t.Fatalf("statsEntityId 错误：%v", got)
	}
	if got := StatsRowKey(StatsTrait, &row); got != "trait-507" {
		t.Fatalf("statsRowKey 错误：%v", got)
	}

	three := NormalizeStatsRows[TraitStatsRow, *TraitStatsRow](StatsTrait, kdaTiers()[:3])
	if len(three) != 1 {
		t.Fatalf("三档合并后应为 1 行，实际 %d", len(three))
	}
	cases := []struct {
		name string
		got  float64
		want float64
	}{
		{"sampleCount", three[0].SampleCount.Float(), 37562},
		{"avgPlacement", three[0].AvgPlacement.Float(), 4.21},
		{"top4Rate", three[0].Top4Rate.Float(), 56.38},
		{"topRate", three[0].TopRate.Float(), 13.51},
		{"playRate", three[0].PlayRate.Float(), 1.92},
	}
	for _, item := range cases {
		if item.got != item.want {
			t.Fatalf("%s 应为 %v，实际 %v", item.name, item.want, item.got)
		}
	}
	if len(three[0].Tiers) != 3 {
		t.Fatalf("三档合并后 tiers 长度应为 3，实际 %d", len(three[0].Tiers))
	}
}

func heroRow(heroID string, name string, samples, playRate, avgPlacement, top4Rate, topRate float64) HeroStatsRow {
	return HeroStatsRow{
		RowMetrics: RowMetrics{
			SampleCount:  Num(samples),
			PlayRate:     Num(playRate),
			AvgPlacement: Num(avgPlacement),
			Top4Rate:     Num(top4Rate),
			TopRate:      Num(topRate),
		},
		HeroID: FlexID(heroID),
		Name:   name,
	}
}

func TestNormalizeStatsRowsNoCrossEntityMerge(t *testing.T) {
	heroes := NormalizeStatsRows[HeroStatsRow, *HeroStatsRow](StatsHero, []HeroStatsRow{
		heroRow("7559", "娑娜", 3723, 0.19, 3.16, 70, 20),
		heroRow("7555", "娑娜", 2760, 0.14, 3.66, 68, 18),
		heroRow("5563", "盖伦", 40000, 2.3, 4.2, 55, 14),
	})
	if len(heroes) != 3 {
		t.Fatalf("同名不同 id 不应合并：%d", len(heroes))
	}
	ids := []string{"7559", "7555", "5563"}
	keys := []string{"hero-7559", "hero-7555", "hero-5563"}
	for i, want := range ids {
		if string(heroes[i].HeroID) != want {
			t.Fatalf("第 %d 行 heroId 应为 %s，实际 %s", i, want, heroes[i].HeroID)
		}
		if got := StatsRowKey(StatsHero, &heroes[i]); got != keys[i] {
			t.Fatalf("第 %d 行 rowKey 应为 %s，实际 %s", i, keys[i], got)
		}
	}
	if got := heroes[0].PlayRate.Float(); got != 0.19 {
		t.Fatalf("单行不应改动指标：%v", got)
	}

	equips := NormalizeStatsRows[EquipStatsRow, *EquipStatsRow](StatsEquip, []EquipStatsRow{
		{RowMetrics: RowMetrics{SampleCount: Num(100231), PlayRate: Num(5.06), AvgPlacement: Num(4.46), Top4Rate: Num(50.52), TopRate: Num(12.85)}, EquipID: "2022", Name: "蓝霸符"},
		{RowMetrics: RowMetrics{SampleCount: Num(90000), PlayRate: Num(4.6), AvgPlacement: Num(4.2), Top4Rate: Num(54.1), TopRate: Num(14.2)}, EquipID: "2010", Name: "鬼索的狂暴之刃"},
	})
	if len(equips) != 2 {
		t.Fatalf("装备应按 id 唯一：%d", len(equips))
	}
	if got := equips[0].AvgPlacement.Float(); got != 4.46 {
		t.Fatalf("装备单行指标被改动：%v", got)
	}

	hexes := NormalizeStatsRows[HexStatsRow, *HexStatsRow](StatsHex, []HexStatsRow{
		{RowMetrics: RowMetrics{SampleCount: Num(9720), PlayRate: Num(0.57), AvgPlacement: Num(4.89), Top4Rate: Num(41.9), TopRate: Num(10.45)}, HexID: "3008", Name: "升级咯！"},
		{RowMetrics: RowMetrics{SampleCount: Num(8000), PlayRate: Num(0.44), AvgPlacement: Num(4.1), Top4Rate: Num(55.9), TopRate: Num(15.45)}, HexID: "20629", Name: "杖之工匠"},
	})
	if len(hexes) != 2 {
		t.Fatalf("海克斯应按 id 唯一：%d", len(hexes))
	}
	if got := StatsEntityID(StatsHex, &hexes[0]); got != "3008" {
		t.Fatalf("hex entityId 错误：%v", got)
	}
	if got := StatsEntityID(StatsHex, &hexes[1]); got != "20629" {
		t.Fatalf("hex entityId 错误：%v", got)
	}

	merged := NormalizeStatsRows[EquipStatsRow, *EquipStatsRow](StatsEquip, []EquipStatsRow{
		{RowMetrics: RowMetrics{SampleCount: Num(100), PlayRate: Num(1), AvgPlacement: Num(4), Top4Rate: Num(50), TopRate: Num(10)}, EquipID: "2022", Name: "蓝霸符"},
		{RowMetrics: RowMetrics{SampleCount: Num(300), PlayRate: Num(3), AvgPlacement: Num(5), Top4Rate: Num(30), TopRate: Num(6)}, EquipID: "2022", Name: "蓝霸符"},
	})
	if len(merged) != 1 {
		t.Fatalf("同 id 装备应合并：%d", len(merged))
	}
	checks := []struct {
		name string
		got  float64
		want float64
	}{
		{"sampleCount", merged[0].SampleCount.Float(), 400},
		{"avgPlacement", merged[0].AvgPlacement.Float(), 4.75},
		{"top4Rate", merged[0].Top4Rate.Float(), 35},
		{"topRate", merged[0].TopRate.Float(), 7},
		{"playRate", merged[0].PlayRate.Float(), 4},
	}
	for _, item := range checks {
		if item.got != item.want {
			t.Fatalf("%s 应为 %v，实际 %v", item.name, item.want, item.got)
		}
	}
}

func TestNormalizeStatsRowsEdgeCases(t *testing.T) {
	if got := NormalizeStatsRows[HeroStatsRow, *HeroStatsRow](StatsHero, nil); len(got) != 0 {
		t.Fatalf("空输入应返回空：%d", len(got))
	}
	if got := NormalizeStatsRows[TraitStatsRow, *TraitStatsRow](StatsTrait, []TraitStatsRow{}); len(got) != 0 {
		t.Fatalf("空输入应返回空：%d", len(got))
	}

	named := NormalizeStatsRows[HeroStatsRow, *HeroStatsRow](StatsHero, []HeroStatsRow{
		{RowMetrics: RowMetrics{SampleCount: Num(10), AvgPlacement: Num(4)}, Name: "无名"},
		{RowMetrics: RowMetrics{SampleCount: Num(30), AvgPlacement: Num(5)}, Name: "无名"},
	})
	if len(named) != 1 {
		t.Fatalf("没有 id 时按名称合并：%d", len(named))
	}
	if got := named[0].SampleCount.Float(); got != 40 {
		t.Fatalf("按名称合并样本错误：%v", got)
	}
	if got := named[0].AvgPlacement.Float(); got != 4.75 {
		t.Fatalf("按名称合并加权错误：%v", got)
	}

	anonymous := NormalizeStatsRows[HeroStatsRow, *HeroStatsRow](StatsHero, []HeroStatsRow{
		{RowMetrics: RowMetrics{SampleCount: Num(10)}},
		{RowMetrics: RowMetrics{SampleCount: Num(10)}},
	})
	if len(anonymous) != 2 {
		t.Fatalf("无 id 无名称的行不应合并：%d", len(anonymous))
	}

	zeroSamples := NormalizeStatsRows[EquipStatsRow, *EquipStatsRow](StatsEquip, []EquipStatsRow{
		{RowMetrics: RowMetrics{SampleCount: Num(0), PlayRate: Num(0.5), AvgPlacement: Num(3), Top4Rate: Num(60), TopRate: Num(20)}, EquipID: "77", Name: "零样本"},
		{RowMetrics: RowMetrics{SampleCount: Num(0), PlayRate: Num(0.5), AvgPlacement: Num(5), Top4Rate: Num(40), TopRate: Num(10)}, EquipID: "77", Name: "零样本"},
	})
	if len(zeroSamples) != 1 {
		t.Fatalf("同 id 仍应合并：%d", len(zeroSamples))
	}
	if got := zeroSamples[0].AvgPlacement.Float(); got != 3 {
		t.Fatalf("样本为 0 时加权无权重，应回退首个非空指标：%v", got)
	}
	if got := zeroSamples[0].PlayRate.Float(); got != 1 {
		t.Fatalf("出场率仍应相加：%v", got)
	}
	if got := zeroSamples[0].SampleCount.Float(); got != 0 {
		t.Fatalf("样本应求和为 0：%v", got)
	}

	missing := NormalizeStatsRows[HeroStatsRow, *HeroStatsRow](StatsHero, []HeroStatsRow{
		{HeroID: "1", Name: "无指标"},
	})
	if missing[0].SampleCount.Valid || missing[0].PlayRate.Valid || missing[0].AvgPlacement.Valid {
		t.Fatalf("缺失指标应保持为空")
	}

	base := NormalizeStatsRows[HeroStatsRow, *HeroStatsRow](StatsHero, []HeroStatsRow{
		{RowMetrics: RowMetrics{SampleCount: Num(10), AvgPlacement: Num(4)}, HeroID: "2", Name: "小样本", Picture: "small"},
		{RowMetrics: RowMetrics{SampleCount: Num(90), AvgPlacement: Num(5)}, HeroID: "2", Name: "大样本", Picture: "big"},
	})
	if base[0].Name != "大样本" || base[0].Picture != "big" {
		t.Fatalf("基准行应取样本最多的一行：%v %v", base[0].Name, base[0].Picture)
	}
}

func TestExtractInitialRows(t *testing.T) {
	chunk := `0:{"initialRows":[{"heroId":7559,"name":"娑娜","sampleCount":3723},{"heroId":5563,"name":"盖伦","sampleCount":40000}],"other":1}` + "\n"
	payload, err := json.Marshal([]any{1, chunk})
	if err != nil {
		t.Fatalf("构造 payload 失败：%v", err)
	}
	html := `<html><body><script>self.__next_f.push(` + string(payload) + `)</script></body></html>`
	rows, err := ExtractInitialRows(html)
	if err != nil {
		t.Fatalf("解析 initialRows 失败：%v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("应解析出 2 行，实际 %d", len(rows))
	}
	decoded, err := decodeRows[HeroStatsRow](rows)
	if err != nil {
		t.Fatalf("解码行失败：%v", err)
	}
	if decoded[0].HeroID != "7559" || decoded[0].Name != "娑娜" || decoded[0].SampleCount.Float() != 3723 {
		t.Fatalf("首行字段错误：%+v", decoded[0])
	}

	unclosed, _ := json.Marshal([]any{1, `0:{"initialRows":[{"heroId":7559}` + "\n"})
	if _, err := ExtractInitialRows(`<script>self.__next_f.push(` + string(unclosed) + `)</script>`); err == nil || !strings.Contains(err.Error(), "括号不匹配") {
		t.Fatalf("括号不匹配应报指定错误：%v", err)
	}

	first, _ := json.Marshal([]any{1, `0:{"initialRows":`})
	second, _ := json.Marshal([]any{1, `[{"heroId":7559,"name":"娑娜"}]}` + "\n"})
	split := `<script>self.__next_f.push(` + string(first) + `)</script><script>self.__next_f.push(` + string(second) + `)</script>`
	joined, err := ExtractInitialRows(split)
	if err != nil {
		t.Fatalf("跨多段 chunk 拼接后应能解析：%v", err)
	}
	if len(joined) != 1 {
		t.Fatalf("跨段拼接应解析出 1 行，实际 %d", len(joined))
	}

	skipped, _ := json.Marshal([]any{1, `0:{"initialRows":[{"heroId":5563}]}` + "\n"})
	mixed := `<script>self.__next_f.push(not-json)</script><script>self.__next_f.push(` + string(skipped) + `)</script>`
	rows3, err := ExtractInitialRows(mixed)
	if err != nil || len(rows3) != 1 {
		t.Fatalf("非 JSON 段应被跳过：%v %d", err, len(rows3))
	}

	single, _ := json.Marshal([]any{1, `0:{"rows":[]}` + "\n"})
	if _, err := ExtractInitialRows(`<script>self.__next_f.push(` + string(single) + `)</script>`); err == nil || !strings.Contains(err.Error(), "没有 initialRows") {
		t.Fatalf("缺少 initialRows 应报指定错误：%v", err)
	}

	notArray, _ := json.Marshal([]any{1, `0:{"initialRows":{"a":1}}` + "\n"})
	if _, err := ExtractInitialRows(`<script>self.__next_f.push(` + string(notArray) + `)</script>`); err == nil || !strings.Contains(err.Error(), "不是数组") {
		t.Fatalf("initialRows 非数组应报指定错误：%v", err)
	}

	stringRows, _ := json.Marshal([]any{1, `0:{"initialRows":["x"]}` + "\n"})
	loose, err := ExtractInitialRows(`<script>self.__next_f.push(` + string(stringRows) + `)</script>`)
	if err != nil || len(loose) != 1 {
		t.Fatalf("非对象行按 unknown[] 原样返回：%v %d", err, len(loose))
	}
}

func TestScanJSONValue(t *testing.T) {
	cases := []struct {
		name string
		text string
		want int
	}{
		{"数组", `[{"a":"]"},2]tail`, 12},
		{"对象", `{"a":[1,2]}rest`, 10},
		{"未闭合", `[1,2`, -1},
		{"非结构字符", `x`, -1},
	}
	for _, item := range cases {
		if got := scanJSONValue(item.text, 0); got != item.want {
			t.Fatalf("%s 结束位置应为 %d，实际 %d", item.name, item.want, got)
		}
	}
}

func TestOrderCache(t *testing.T) {
	now := time.Now()
	cache := newOrderCache[string](time.Minute, 2)
	cache.now = func() time.Time { return now }
	cache.set("a", "1")
	cache.set("b", "2")
	if v, ok := cache.get("a"); !ok || v != "1" {
		t.Fatalf("命中失败：%v %v", v, ok)
	}
	cache.set("c", "3")
	if _, ok := cache.get("a"); ok {
		t.Fatalf("超出上限应淘汰最早写入的键")
	}
	if v, ok := cache.get("c"); !ok || v != "3" {
		t.Fatalf("新键应命中：%v %v", v, ok)
	}
	now = now.Add(2 * time.Minute)
	if _, ok := cache.get("b"); ok {
		t.Fatalf("过期应未命中")
	}
	unbounded := newOrderCache[int](time.Minute, 0)
	unbounded.now = func() time.Time { return now }
	for i := 0; i < 50; i++ {
		unbounded.set(string(rune('a'+i%26))+string(rune('a'+i/26)), i)
	}
	if _, ok := unbounded.get("aa"); !ok {
		t.Fatalf("无上限缓存不应淘汰")
	}
}

func TestInflightGroupDedupes(t *testing.T) {
	group := newInflightGroup[int]()
	var calls int32
	var wg sync.WaitGroup
	results := make([]int, 4)
	errs := make([]error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			results[index], errs[index] = group.do("same", func() (int, error) {
				atomic.AddInt32(&calls, 1)
				time.Sleep(30 * time.Millisecond)
				return 7, nil
			})
		}(i)
	}
	wg.Wait()
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("同一 key 应只请求一次，实际 %d", got)
	}
	for i := range results {
		if results[i] != 7 || errs[i] != nil {
			t.Fatalf("第 %d 个等待者结果错误：%v %v", i, results[i], errs[i])
		}
	}
	_, err := group.do("boom", func() (int, error) { return 0, errors.New("上游挂了") })
	if err == nil || err.Error() != "上游挂了" {
		t.Fatalf("错误应原样返回：%v", err)
	}
	if _, ok := group.calls["boom"]; ok {
		t.Fatalf("结束后应清理 inflight 记录")
	}
}

func TestEnvelopeErrors(t *testing.T) {
	err := envelopeError("服务错误", envelope{Code: Num(500), Message: "boom"})
	if err.Error() != "服务错误 code=500：boom" {
		t.Fatalf("错误文案不符：%v", err)
	}
	missing := envelopeError("服务错误", envelope{})
	if missing.Error() != "服务错误 code=?" {
		t.Fatalf("缺 code 文案不符：%v", missing)
	}
	explorer := envelopeError("检索失败", envelope{Code: Num(403)})
	if explorer.Error() != "检索失败 code=403" {
		t.Fatalf("检索错误文案不符：%v", explorer)
	}
}

func TestHexCompOf(t *testing.T) {
	raw := map[string]any{
		"compId":       float64(90001),
		"name":         "琴女17",
		"sampleCount":  float64(1200),
		"avgPlacement": 4.35,
		"top4Rate":     55.5,
		"heroes": []any{
			map[string]any{"heroId": float64(7559), "heroName": " 娑娜 ", "price": float64(5), "isCarry": true},
			map[string]any{"heroName": "盖伦", "price": float64(4), "isCore": true, "isCarry": false},
			map[string]any{"heroId": float64(1)},
			"bad",
		},
	}
	row, ok := hexCompOf(raw)
	if !ok {
		t.Fatalf("应解析成功")
	}
	if row.CompID != "90001" || row.Name != "琴女17" {
		t.Fatalf("阵容字段错误：%v %v", row.CompID, row.Name)
	}
	if row.SampleCount != 1200 || row.AvgPlacement.Float() != 4.35 || row.Top4Rate.Float() != 55.5 {
		t.Fatalf("指标错误：%v %v %v", row.SampleCount, row.AvgPlacement.Float(), row.Top4Rate.Float())
	}
	if len(row.Heroes) != 2 {
		t.Fatalf("无名英雄应被丢弃：%d", len(row.Heroes))
	}
	if row.Heroes[0].Name != "娑娜" || row.Heroes[0].HeroID != "7559" || !row.Heroes[0].IsCarry {
		t.Fatalf("主C行错误：%+v", row.Heroes[0])
	}
	if row.Heroes[1].HeroID != "盖伦" || !row.Heroes[1].IsCore || row.Heroes[1].IsCarry {
		t.Fatalf("缺 heroId 时应用名称兜底：%+v", row.Heroes[1])
	}
	if _, ok := hexCompOf(map[string]any{"compId": "  ", "name": "无用"}); ok {
		t.Fatalf("空 compId 应丢弃")
	}
	if _, ok := hexCompOf("not-an-object"); ok {
		t.Fatalf("非对象应丢弃")
	}
}

func TestZeroValueTolerances(t *testing.T) {
	var row HeroStatsRow
	if err := json.Unmarshal([]byte(`{"heroId":7559,"name":"娑娜","sampleCount":"12","avgPlacement":null,"top4Rate":70.5}`), &row); err != nil {
		t.Fatalf("容错解码不应报错：%v", err)
	}
	if row.HeroID != "7559" {
		t.Fatalf("数字 id 应转为字符串：%v", row.HeroID)
	}
	if row.SampleCount.Valid {
		t.Fatalf("字符串数值应视为空")
	}
	if row.AvgPlacement.Valid {
		t.Fatalf("null 应视为空")
	}
	if row.Top4Rate.Float() != 70.5 {
		t.Fatalf("数值应保留：%v", row.Top4Rate.Float())
	}
	var flex FlexID
	if err := json.Unmarshal([]byte(`85630101`), &flex); err != nil {
		t.Fatalf("数字 id 解码失败：%v", err)
	}
	if flex != "85630101" {
		t.Fatalf("数字 id 转换错误：%v", flex)
	}
	encoded, err := json.Marshal(Num(1.5))
	if err != nil || string(encoded) != "1.5" {
		t.Fatalf("Number 序列化错误：%v %s", err, encoded)
	}
	if encoded, err = json.Marshal(Number{}); err != nil || string(encoded) != "null" {
		t.Fatalf("空 Number 应序列化为 null：%v %s", err, encoded)
	}
}

func TestBuildURL(t *testing.T) {
	got := buildURL("/comp/rank", []param{{Key: "setId", Value: "19"}, {Key: "gameVersion", Value: "19.2d"}})
	want := "https://www.dataj.cc/api/web/comp/rank?setId=19&gameVersion=19.2d"
	if got != want {
		t.Fatalf("URL 拼接错误：%v", got)
	}
	if got := buildURL("/comp/x", nil); got != "https://www.dataj.cc/api/web/comp/x" {
		t.Fatalf("无参数 URL 错误：%v", got)
	}
	if got := encodeURIComponent("a b/c"); got != "a%20b%2Fc" {
		t.Fatalf("路径编码错误：%v", got)
	}
}

func TestResolveVersionPicksNewest(t *testing.T) {
	versions := []GameVersion{
		{GameVersion: "19.1a", StartTime: "2026-11-01"},
		{GameVersion: "19.2d", StartTime: "2026-12-03"},
		{GameVersion: "19.1z", StartTime: "2026-11-20"},
	}
	newest := versions[0]
	for _, version := range versions {
		if version.StartTime > newest.StartTime {
			newest = version
		}
	}
	if newest.GameVersion != "19.2d" {
		t.Fatalf("应取 startTime 最新的版本：%v", newest.GameVersion)
	}
}

func TestCompMinSamplesGate(t *testing.T) {
	if CompMinSamples != 10 {
		t.Fatalf("门槛应为 10 场，实际 %d", CompMinSamples)
	}
	comps := []CompSummary{
		{CompID: "910", Name: "九场阵容", SampleCount: Num(9)},
		{CompID: "911", Name: "十场阵容", SampleCount: Num(10)},
		{CompID: "912", Name: "无场次阵容"},
	}
	if CompEnoughSamples(comps[0]) {
		t.Fatalf("9 场阵容应被判定为样本不足")
	}
	if !CompEnoughSamples(comps[1]) || !CompEnoughSamples(comps[2]) {
		t.Fatalf("10 场与缺失场次不该算样本不足")
	}
	visible := CompVisible(comps)
	if len(visible) != 2 || visible[0].CompID != "911" || visible[1].CompID != "912" {
		t.Fatalf("过滤结果错误：%+v", visible)
	}
	nine, ten, zero := 9.0, 10.0, 0.0
	if !CompShortCount(&nine) || CompShortCount(&ten) || !CompShortCount(&zero) || CompShortCount(nil) {
		t.Fatalf("收藏场次门槛判断错误")
	}
}
