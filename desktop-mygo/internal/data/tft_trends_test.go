package data

import (
	"context"
	"fmt"
	"testing"
)

const tftTrendKeyA = "100593,100602,100639|10516,2|100602|10560,2"

func tftTrendRowJSON(carry string, sample int, top4 int, avg string, rate string) string {
	return fmt.Sprintf(`{"comp_s":"%d","top4_cnt":"%d","top1_cnt":"0","avg_rank":"%s","comp_rate":"%s","tier":"A",`+
		`"lineup":{"chess_ids":["100593","100602","100639"],"main_c_chess_id":"%s"},`+
		`"assist_chess_id":"100639","second_assist_chess_id":"100593",`+
		`"champion_content_id_num":["100593","100602","100639"],`+
		`"main_traits_num":[{"trait_id":"10516","chess_num":"2"}],`+
		`"minor_traits_num":[{"trait_id":"10560","chess_num":"2"}],`+
		`"mc_champion_id_num":"%s",`+
		`"main_traits":[{"trait_id":"10516","chess_num":"2"}],`+
		`"minor_traits":[{"trait_id":"10560","chess_num":"2"}],`+
		`"lineup_tag":"运营"}`, sample, top4, avg, rate, carry, carry)
}

func tftTrendStubDays(t *testing.T, stub *tftStub, days map[string][]string) {
	t.Helper()
	stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
		if alias != "tft_lineup_rank" {
			return "", false
		}
		rows, ok := days[params["stime"]]
		if !ok || len(rows) == 0 {
			return `{"result":0,"data":[]}`, true
		}
		body := `{"result":0,"data":[`
		for index, row := range rows {
			if index > 0 {
				body += ","
			}
			body += row
		}
		return body + `]}`, true
	})
}

func tftTrendDayStimes(stub *tftStub) []string {
	calls := stub.proxyParams("tft_lineup_rank")
	out := make([]string, 0, len(calls))
	for _, call := range calls {
		out = append(out, call["stime"])
	}
	return out
}

func tftTrendSevenDays() []string {
	return []string{
		"2026-12-14",
		"2026-12-15",
		"2026-12-16",
		"2026-12-17",
		"2026-12-18",
		"2026-12-19",
		"2026-12-20",
	}
}

func tftTrendRisingDays() map[string][]string {
	days := map[string][]string{}
	for index, day := range tftTrendSevenDays() {
		days[day] = []string{tftTrendRowJSON(
			"100602",
			1000,
			600+10*index,
			fmt.Sprintf("%.1f", 4.0-0.1*float64(index)),
			fmt.Sprintf("%.2f", 0.10+0.01*float64(index)),
		)}
	}
	return days
}

func tftTrendRowOf(t *testing.T, rows []TrendRow, name string) TrendRow {
	t.Helper()
	for _, row := range rows {
		if row.Comp.CompID == FlexID(name) || row.Comp.Name == name {
			return row
		}
	}
	t.Fatalf("缺少 %q 行，实际 %v", name, trendNames(rows))
	return TrendRow{}
}

func TestTftCompTrendsBuildsDailyPoints(t *testing.T) {
	stub := newTftStub(t)
	tftTrendStubDays(t, stub, tftTrendRisingDays())
	ctx := context.Background()
	res, err := TftCompTrends(ctx, TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}})
	if err != nil {
		t.Fatalf("云顶趋势失败：%v", err)
	}
	days := tftTrendSevenDays()
	if got := tftTrendDayStimes(stub); len(got) != len(days) {
		t.Fatalf("应逐日请求 %d 次，实际 %d：%v", len(days), len(got), got)
	}
	for index, day := range days {
		if got := stub.proxyParams("tft_lineup_rank")[index]; got["stime"] != day || got["etime"] != day ||
			got["version"] != "16.24" || got["limit"] != "100" || got["minSampleSize"] != "10" {
			t.Fatalf("第 %d 天请求参数错误：%v", index, got)
		}
	}
	if len(res.Comps) != 1 {
		t.Fatalf("阵容数应为 1，实际 %d", len(res.Comps))
	}
	comp := res.Comps[0]
	if string(comp.Comp.CompID) != tftTrendKeyA {
		t.Fatalf("阵容键应为 params key，实际 %q", comp.Comp.CompID)
	}
	if len(comp.Points) != len(days) {
		t.Fatalf("点数应为 %d，实际 %d", len(days), len(comp.Points))
	}
	for index, point := range comp.Points {
		if point.Date != days[index] {
			t.Fatalf("第 %d 点日期乱序：%s", index, point.Date)
		}
		if point.SampleCount.Float() != 1000 || point.Top4Rate.Float() != 60+float64(index) {
			t.Fatalf("第 %d 点数值错误：%+v", index, point)
		}
		if point.PlayRate.Float() != 10+float64(index) {
			t.Fatalf("第 %d 点出场率应为百分比量纲：%v", index, point.PlayRate.Float())
		}
		if point.AvgPlacement.Float() != tftRound(4.0-0.1*float64(index), 3) {
			t.Fatalf("第 %d 点均排错误：%v", index, point.AvgPlacement.Float())
		}
	}
	if comp.Comp.SampleCount.Float() != 1000 || comp.Comp.Top4Rate.Float() != 66 ||
		comp.Comp.PickRate.Float() != 16 || comp.Comp.AvgPlacement.Float() != 3.4 {
		t.Fatalf("展示值应取最新一天的排行字段：%+v", comp.Comp)
	}

	top4 := tftTrendRowOf(t, PlatformRankTrends(PlatformTft, res, TrendMetricTop4), tftTrendKeyA)
	if top4.Delta != 4 || top4.Current != 66 || top4.Top4 != 66 || top4.Placement != 3.4 || top4.Pick != 16 {
		t.Fatalf("前四率行错误：%+v", top4)
	}
	place := tftTrendRowOf(t, PlatformRankTrends(PlatformTft, res, TrendMetricPlace), tftTrendKeyA)
	if place.Delta != 0.4 || place.Current != 3.4 {
		t.Fatalf("均排 Δ 方向应为越大越好（均排下降为正）：%+v", place)
	}
	pick := tftTrendRowOf(t, PlatformRankTrends(PlatformTft, res, TrendMetricPick), tftTrendKeyA)
	if pick.Delta != 4 || pick.Current != 16 {
		t.Fatalf("出场率行错误：%+v", pick)
	}
	if rows := RankTrends(res, TrendMetricPick); len(rows) != 0 {
		t.Fatalf("云顶百分比出场率不应按金铲铲 /8 量纲成行：%v", trendNames(rows))
	}
}

func TestTftCompTrendsDropsSmallSampleDays(t *testing.T) {
	stub := newTftStub(t)
	days := tftTrendRisingDays()
	days["2026-12-16"] = []string{tftTrendRowJSON("100602", 9, 6, "3.8", "0.12")}
	tftTrendStubDays(t, stub, days)
	res, err := TftCompTrends(context.Background(), TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}})
	if err != nil {
		t.Fatalf("云顶趋势失败：%v", err)
	}
	if len(res.Comps[0].Points) != 7 {
		t.Fatalf("少于 10 场的点应在趋势层被剔除，实际点数 %d", len(res.Comps[0].Points))
	}
	row := tftTrendRowOf(t, PlatformRankTrends(PlatformTft, res, TrendMetricTop4), tftTrendKeyA)
	if len(row.Points) != 6 {
		t.Fatalf("有效点应为 6，实际 %d", len(row.Points))
	}
	for _, point := range row.Points {
		if point.Date == "2026-12-16" || point.SampleCount.Float() < trendMinSampleCount {
			t.Fatalf("小样本日不应进入窗口：%+v", point)
		}
	}
	if row.Delta != 3.67 {
		t.Fatalf("剔除小样本日后 Δ 应由剩余 6 点算出 3.67，实际 %v", row.Delta)
	}
}

func TestTftCompTrendsRequiresWindowThresholds(t *testing.T) {
	stub := newTftStub(t)
	days := map[string][]string{}
	for index, day := range tftTrendSevenDays() {
		rows := []string{tftTrendRowJSON("100602", 20, 12, fmt.Sprintf("%.1f", 4.0-0.1*float64(index)), "0.12")}
		if index < 2 {
			rows = append(rows, tftTrendRowJSON("100639", 1000, 600, "4.0", "0.12"))
		}
		days[day] = rows
	}
	tftTrendStubDays(t, stub, days)
	res, err := TftCompTrends(context.Background(), TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}})
	if err != nil {
		t.Fatalf("云顶趋势失败：%v", err)
	}
	rows := PlatformRankTrends(PlatformTft, res, TrendMetricTop4)
	for _, row := range rows {
		if row.Comp.SampleCount.Float() == 20 {
			t.Fatalf("前窗样本和不足 100 不应成行：%+v", row)
		}
		if len(row.Points) < trendMinWindowPoints {
			t.Fatalf("有效点不足 %d 不应成行：%+v", trendMinWindowPoints, row)
		}
	}
	if len(rows) != 0 {
		t.Fatalf("两条阵容都不满足阈值，实际 %v", trendNames(rows))
	}
}

func TestTftCompTrendsSkipsShortCurrentSamples(t *testing.T) {
	stub := newTftStub(t)
	days := tftTrendRisingDays()
	days["2026-12-20"] = []string{tftTrendRowJSON("100602", 9, 6, "3.4", "0.16")}
	tftTrendStubDays(t, stub, days)
	res, err := TftCompTrends(context.Background(), TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}})
	if err != nil {
		t.Fatalf("云顶趋势失败：%v", err)
	}
	if rows := PlatformRankTrends(PlatformTft, res, TrendMetricTop4); len(rows) != 0 {
		t.Fatalf("最新一天不足 10 场的阵容不应成行：%v", trendNames(rows))
	}
}

func TestTftCompTrendsResolvesVersionPerDay(t *testing.T) {
	stub := newTftStub(t)
	days := map[string][]string{}
	want := []string{"2026-12-06", "2026-12-07", "2026-12-08", "2026-12-09", "2026-12-10", "2026-12-11", "2026-12-12"}
	for index, day := range want {
		days[day] = []string{tftTrendRowJSON(
			"100602",
			1000,
			600+10*index,
			fmt.Sprintf("%.1f", 4.0-0.1*float64(index)),
			"0.12",
		)}
	}
	tftTrendStubDays(t, stub, days)
	res, err := TftCompTrends(context.Background(), TftCompTrendsOptions{
		TftWindowOptions: TftWindowOptions{Date: "2026-12-12"},
	})
	if err != nil {
		t.Fatalf("云顶趋势失败：%v", err)
	}
	calls := stub.proxyParams("tft_lineup_rank")
	if len(calls) != len(want) {
		t.Fatalf("跨版本区间应仍逐日请求 %d 次，实际 %d", len(want), len(calls))
	}
	versions := []string{"16.23", "16.23", "16.23", "16.23", "16.24", "16.24", "16.24"}
	for index, day := range want {
		if calls[index]["stime"] != day || calls[index]["version"] != versions[index] {
			t.Fatalf("第 %d 天应按当日所属版本 %s 查询：%v", index, versions[index], calls[index])
		}
	}
	if len(res.Comps) != 1 || len(res.Comps[0].Points) != len(want) {
		t.Fatalf("跨版本区间应保留全部 %d 个日点：%+v", len(want), res.Comps)
	}
	row := tftTrendRowOf(t, PlatformRankTrends(PlatformTft, res, TrendMetricTop4), tftTrendKeyA)
	if len(row.Points) != len(want) || row.Delta != 4 {
		t.Fatalf("跨版本区间仍应成行并算出 Δ=4：%+v", row)
	}
}

func TestTftCompTrendsSkipsDaysOutsideVersions(t *testing.T) {
	stub := newTftStub(t)
	days := map[string][]string{}
	for _, day := range []string{"2026-11-25", "2026-11-26", "2026-11-27", "2026-11-28", "2026-11-29", "2026-11-30", "2026-12-01", "2026-12-02"} {
		days[day] = []string{tftTrendRowJSON("100602", 1000, 600, "4.0", "0.12")}
	}
	tftTrendStubDays(t, stub, days)
	res, err := TftCompTrends(context.Background(), TftCompTrendsOptions{
		TftWindowOptions: TftWindowOptions{Date: "2026-12-01"},
	})
	if err != nil {
		t.Fatalf("云顶趋势失败：%v", err)
	}
	got := tftTrendDayStimes(stub)
	want := []string{"2026-11-28", "2026-11-29", "2026-11-30", "2026-12-01"}
	if len(got) != len(want) {
		t.Fatalf("无版本覆盖的日期应跳过，实际请求 %v", got)
	}
	for index, day := range want {
		if got[index] != day {
			t.Fatalf("第 %d 天应为 %s，实际 %v", index, day, got)
		}
	}
	for _, call := range stub.proxyParams("tft_lineup_rank") {
		if call["version"] != "16.23" {
			t.Fatalf("应按当日所属版本查询：%v", call)
		}
	}
	if len(res.Comps) != 1 || len(res.Comps[0].Points) != len(want) {
		t.Fatalf("应有 4 个日点：%+v", res.Comps)
	}
	if rows := PlatformRankTrends(PlatformTft, res, TrendMetricTop4); len(rows) != 0 {
		t.Fatalf("不足 6 个有效日点不应成行：%v", trendNames(rows))
	}
}

func TestTftCompTrendsDedupsSameKeyWithinDay(t *testing.T) {
	stub := newTftStub(t)
	days := map[string][]string{}
	for _, day := range []string{"2026-12-18", "2026-12-19", "2026-12-20"} {
		days[day] = []string{
			tftTrendRowJSON("100602", 90, 400, "4.6", "0.12"),
			tftTrendRowJSON("100602", 900, 600, "4.0", "0.12"),
		}
	}
	tftTrendStubDays(t, stub, days)
	res, err := TftCompTrends(context.Background(), TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}})
	if err != nil {
		t.Fatalf("云顶趋势失败：%v", err)
	}
	if len(res.Comps) != 1 {
		t.Fatalf("同一阵容键跨日应只出一条：%+v", res.Comps)
	}
	points := res.Comps[0].Points
	if len(points) != 3 {
		t.Fatalf("同一天同一键应只保留一个日点，实际 %d", len(points))
	}
	for index, point := range points {
		if point.SampleCount.Float() != 900 || point.Top4Rate.Float() != tftRound(600.0/900*100, 2) {
			t.Fatalf("第 %d 点应取样本更大的那条：%+v", index, point)
		}
	}
	if rows := PlatformRankTrends(PlatformTft, res, TrendMetricTop4); len(rows) != 0 {
		t.Fatalf("去重后只有 3 个日点，不应成行：%v", trendNames(rows))
	}
}

func TestTftCompTrendsPartialDayFailure(t *testing.T) {
	stub := newTftStub(t)
	days := tftTrendRisingDays()
	delete(days, "2026-12-18")
	stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
		if alias != "tft_lineup_rank" {
			return "", false
		}
		if params["stime"] == "2026-12-18" {
			return `{"result":100,"err_msg":"参数不对"}`, true
		}
		rows, ok := days[params["stime"]]
		if !ok || len(rows) == 0 {
			return `{"result":0,"data":[]}`, true
		}
		return `{"result":0,"data":[` + rows[0] + `]}`, true
	})
	res, err := TftCompTrends(context.Background(), TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}})
	if err != nil {
		t.Fatalf("单日失败不应整体失败：%v", err)
	}
	if len(res.Comps) != 1 || len(res.Comps[0].Points) != 6 {
		t.Fatalf("单日失败应少一个点：%+v", res.Comps)
	}
	if row := tftTrendRowOf(t, PlatformRankTrends(PlatformTft, res, TrendMetricTop4), tftTrendKeyA); row.Delta != 3.67 {
		t.Fatalf("单日失败后 Δ 应由剩余 6 点算出 3.67，实际 %v", row.Delta)
	}

	stub.setAliasHook(func(alias string, params map[string]string) (string, bool) {
		if alias != "tft_lineup_rank" {
			return "", false
		}
		return `{"result":100,"err_msg":"参数不对"}`, true
	})
	ResetTftCaches()
	if _, err := TftCompTrends(context.Background(), TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}}); err == nil {
		t.Fatalf("逐日全失败应返回上游错误")
	}
}

func TestTftCompTrendsCachesDaysAndForceRefetches(t *testing.T) {
	stub := newTftStub(t)
	tftTrendStubDays(t, stub, tftTrendRisingDays())
	options := TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}}
	first, err := TftCompTrends(context.Background(), options)
	if err != nil {
		t.Fatalf("首次云顶趋势失败：%v", err)
	}
	if calls := len(stub.proxyParams("tft_lineup_rank")); calls != 7 {
		t.Fatalf("首次应请求 7 天，实际 %d", calls)
	}
	second, err := TftCompTrends(context.Background(), options)
	if err != nil {
		t.Fatalf("再次云顶趋势失败：%v", err)
	}
	if calls := len(stub.proxyParams("tft_lineup_rank")); calls != 7 {
		t.Fatalf("趋势层应命中缓存不再请求，实际 %d", calls)
	}
	if len(second.Comps) != len(first.Comps) || len(second.Comps[0].Points) != len(first.Comps[0].Points) {
		t.Fatalf("缓存结果不一致：%+v", second)
	}
	forced, err := TftCompTrends(context.Background(), TftCompTrendsOptions{
		TftWindowOptions: options.TftWindowOptions,
		Force:            true,
	})
	if err != nil {
		t.Fatalf("强制刷新失败：%v", err)
	}
	if calls := len(stub.proxyParams("tft_lineup_rank")); calls != 14 {
		t.Fatalf("force 应重新拉取 7 天，实际累计 %d", calls)
	}
	if len(forced.Comps[0].Points) != len(first.Comps[0].Points) {
		t.Fatalf("强制刷新点数错误：%+v", forced.Comps[0].Points)
	}
}

func TestTftCompTrendsDropsCompWithTooFewDays(t *testing.T) {
	stub := newTftStub(t)
	days := tftTrendRisingDays()
	for index, day := range tftTrendSevenDays() {
		if index < 2 {
			continue
		}
		days[day] = append(days[day], tftTrendRowJSON("100639", 1000, 500, "4.5", "0.20"))
	}
	tftTrendStubDays(t, stub, days)
	res, err := TftCompTrends(context.Background(), TftCompTrendsOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}})
	if err != nil {
		t.Fatalf("云顶趋势失败：%v", err)
	}
	if len(res.Comps) != 2 {
		t.Fatalf("两条阵容都应拼出点，实际 %d", len(res.Comps))
	}
	rows := PlatformRankTrends(PlatformTft, res, TrendMetricTop4)
	if got := trendNames(rows); len(got) != 1 || got[0] != "烬 · 运营" {
		t.Fatalf("只有 5 天数据的阵容不应成行：%v", got)
	}
}
