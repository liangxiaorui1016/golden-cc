package pages

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const pageAugmentHexBody = `{"data":[
{"augments":"DA_AdvancedLoan","name":"高级贷款","imgUrl":"http://img/loan.png","type":"3","description":"获得金币","hexId":"2001","isShow":"1"},
{"augments":"DA_GoldenEgg","name":"金蛋","imgUrl":"http://img/egg.png","type":"2","description":"孵化","hexId":"2002","isShow":"1"},
{"augments":"DA_ZeroSample","name":"零样本","imgUrl":"http://img/zero.png","type":"1","description":"没有对局","hexId":"2003","isShow":"1"}]}`

const pageAugmentIndexKey = "golden-cc.tft.augment.keys"

var pageAugmentSamples = map[string]string{
	"": `{"total_games":"1000"}`,
	`[{"type":"augment","key":"DA_AdvancedLoan"}]`: `{"total_games":"500","avg_rank":"3.2","top4_cnt":"300","top1_cnt":"50"}`,
	`[{"type":"augment","key":"DA_GoldenEgg"}]`:    `{"total_games":"400","avg_rank":"4.4","top4_cnt":"200","top1_cnt":"40"}`,
	`[{"type":"augment","key":"DA_ZeroSample"}]`:   `{"total_games":"0"}`,
}

func pageAugmentEnvelope(filterOptions string) string {
	body, ok := pageAugmentSamples[filterOptions]
	if !ok {
		body = `{"total_games":"0"}`
	}
	return `{"result":0,"data":[` + body + `]}`
}

func newAugmentPageStub(t *testing.T) *tftPageStub {
	t.Helper()
	stub := newTftPageStub(t)
	stub.setFile("/hex", pageAugmentHexBody)
	stub.setHook(func(alias string, params map[string]string) (string, bool) {
		if alias != data.TftAliasMatchOverview {
			return "", false
		}
		return pageAugmentEnvelope(params["filterOptions"]), true
	})
	return stub
}

func augmentSeedKV(t *testing.T, entries map[string]string) {
	t.Helper()
	kv := &officialTestKV{data: map[string]string{}}
	for key, value := range entries {
		kv.data[key] = value
	}
	data.SetStorage(kv)
	data.ResetTftAugmentTask()
	t.Cleanup(func() {
		data.SetStorage(nil)
		data.ResetTftAugmentTask()
	})
}

func augmentBoardJSON(updatedAt int64) string {
	rows := []map[string]any{{
		"hexId":        "DA_Cached",
		"name":         "缓存里的海克斯",
		"sampleCount":  300,
		"playRate":     12.5,
		"avgPlacement": 4.1,
		"top4Rate":     48.2,
		"topRate":      9.7,
		"icon":         "http://img/cached.png",
	}}
	payload := map[string]any{
		"version":    "16.24",
		"date":       "2026-12-30",
		"totalGames": 2400,
		"updatedAt":  updatedAt,
		"rows":       rows,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func TestTftHexStatsAugmentGuideThenBoard(t *testing.T) {
	stub := newAugmentPageStub(t)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	var once sync.Once
	releaseAll := func() { once.Do(func() { close(release) }) }
	t.Cleanup(releaseAll)
	stub.setHook(func(alias string, params map[string]string) (string, bool) {
		if alias != data.TftAliasMatchOverview {
			return "", false
		}
		if params["filterOptions"] != "" {
			select {
			case started <- struct{}{}:
			default:
			}
			<-release
		}
		return pageAugmentEnvelope(params["filterOptions"]), true
	})
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.Stats(app.StatsHex)
		Stats(a)
	})
	waitText(t, tester, "强化符文排行")
	waitText(t, tester, "云顶没有现成的强化符文排行接口")
	waitText(t, tester, "24 小时内再次打开可直接查看")
	waitText(t, tester, "开始统计")
	if tester.HasText("暂无") {
		t.Errorf("云顶海克斯无缓存时不应显示空态：%q", tester.Texts())
	}
	if tester.HasText("海克斯数据加载失败") {
		t.Errorf("云顶海克斯不应再报接口受限：%q", tester.Texts())
	}
	if err := tester.Click("开始统计"); err != nil {
		t.Fatalf("点击开始统计失败：%v", err)
	}
	waitText(t, tester, "正在统计")
	deadline := time.Now().Add(5 * time.Second)
	for !tester.HasText("/3") {
		if time.Now().After(deadline) {
			t.Fatalf("进度未显示 n/3：%q", tester.Texts())
		}
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("逐项查询未开始")
	}
	releaseAll()
	waitText(t, tester, "高级贷款")
	waitText(t, tester, "金蛋")
	waitText(t, tester, "2 条")
	waitText(t, tester, "棱彩")
	waitText(t, tester, "50.0%")
	waitText(t, tester, "重新统计")
	if tester.HasText("开始统计") {
		t.Errorf("出榜后不应再显示引导按钮：%q", tester.Texts())
	}
	if tester.HasText("正在统计") {
		t.Errorf("出榜后不应再显示进度：%q", tester.Texts())
	}
	if tester.HasText("暂无") {
		t.Errorf("出榜后不应显示空态：%q", tester.Texts())
	}
	if err := tester.Click("查看金蛋"); err != nil {
		t.Fatalf("打开海克斯详情失败：%v", err)
	}
	waitText(t, tester, "50.0%")
	detail := strings.Join(tester.Texts(), "\n")
	for _, banned := range []string{"推荐英雄", "适用阶段", "暂无阶段数据", "暂无说明", "视频讲解"} {
		if strings.Contains(detail, banned) {
			t.Errorf("云顶海克斯详情不应显示 %q：%s", banned, detail)
		}
	}
	if err := tester.Click("返回海克斯列表"); err != nil {
		t.Fatalf("返回海克斯列表失败：%v", err)
	}
	waitText(t, tester, "高级贷款")
}

func TestTftHexStatsAugmentUsesCache(t *testing.T) {
	newAugmentPageStub(t)
	key := data.TftAugmentStoragePrefix + "16.24-2026-12-30"
	index, err := json.Marshal([]string{key})
	if err != nil {
		t.Fatalf("序列化索引失败：%v", err)
	}
	a := tftTestApp(t)
	augmentSeedKV(t, map[string]string{
		key:                 augmentBoardJSON(time.Now().UnixMilli() - 1000),
		pageAugmentIndexKey: string(index),
	})
	tester := pageTester(t, func() {
		a.Stats(app.StatsHex)
		Stats(a)
	})
	waitText(t, tester, "缓存里的海克斯")
	waitText(t, tester, "1 条")
	waitText(t, tester, "重新统计")
	if tester.HasText("云顶没有现成的强化符文排行接口") {
		t.Errorf("有缓存时不应显示引导：%q", tester.Texts())
	}
	if tester.HasText("开始统计") {
		t.Errorf("有缓存时不应显示开始统计：%q", tester.Texts())
	}
	if tester.HasText("暂无") {
		t.Errorf("有缓存时不应显示空态：%q", tester.Texts())
	}
}

func TestTftHexStatsAugmentRerunRecomputes(t *testing.T) {
	newAugmentPageStub(t)
	key := data.TftAugmentStoragePrefix + "16.24-2026-12-30"
	index, err := json.Marshal([]string{key})
	if err != nil {
		t.Fatalf("序列化索引失败：%v", err)
	}
	a := tftTestApp(t)
	augmentSeedKV(t, map[string]string{
		key:                 augmentBoardJSON(time.Now().UnixMilli() - 1000),
		pageAugmentIndexKey: string(index),
	})
	tester := pageTester(t, func() {
		a.Stats(app.StatsHex)
		Stats(a)
	})
	waitText(t, tester, "缓存里的海克斯")
	if err := tester.Click("重新统计"); err != nil {
		t.Fatalf("点击重新统计失败：%v", err)
	}
	waitGone(t, tester, "缓存里的海克斯")
	waitText(t, tester, "高级贷款")
	waitText(t, tester, "2 条")
}

func TestTftHexDetailHidesJccPanels(t *testing.T) {
	newAugmentPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenHexDetail("DA_GoldenEgg", "金蛋")
		HexDetail(a)
	})
	waitText(t, tester, "金蛋")
	waitText(t, tester, "黄金")
	waitText(t, tester, "孵化")
	detail := strings.Join(tester.Texts(), "\n")
	for _, banned := range []string{"推荐英雄", "适用阶段", "暂无阶段数据", "暂无说明", "视频讲解"} {
		if strings.Contains(detail, banned) {
			t.Errorf("云顶海克斯详情不应显示 %q：%s", banned, detail)
		}
	}
}
