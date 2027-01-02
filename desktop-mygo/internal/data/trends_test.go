package data

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func trendPointOf(date string, top4 float64, place float64, pick float64) TrendPoint {
	return TrendPoint{
		Date:         date,
		Top4Rate:     Num(top4),
		AvgPlacement: Num(place),
		PlayRate:     Num(pick),
		SampleCount:  Num(700),
	}
}

func trendPointSamples(date string, top4 float64, place float64, pick float64, samples float64) TrendPoint {
	return TrendPoint{
		Date:         date,
		Top4Rate:     Num(top4),
		AvgPlacement: Num(place),
		PlayRate:     Num(pick),
		SampleCount:  Num(samples),
	}
}

func trendCompOf(id string, name string, points []TrendPoint) CompTrend {
	return CompTrend{
		Comp:   CompSummary{CompID: FlexID(id), Name: name},
		Points: points,
	}
}

func trendRowOf(t *testing.T, rows []TrendRow, name string) TrendRow {
	t.Helper()
	for _, row := range rows {
		if row.Comp.Name == name {
			return row
		}
	}
	t.Fatalf("缺少 %q 行，实际 %v", name, trendNames(rows))
	return TrendRow{}
}

func trendNames(rows []TrendRow) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Comp.Name)
	}
	return out
}

func TestRankTrendsThreeDayWindow(t *testing.T) {
	points := []TrendPoint{
		trendPointOf("2026-12-30", 56, 3.6, 0.20),
		trendPointOf("2026-12-26", 50, 4.0, 0.10),
		trendPointOf("2027-01-01", 60, 3.4, 0.22),
		trendPointOf("2026-12-27", 51, 4.1, 0.11),
		trendPointOf("2026-12-31", 58, 3.5, 0.21),
		trendPointOf("2026-12-29", 53, 3.9, 0.13),
		trendPointOf("2026-12-28", 52, 4.2, 0.12),
	}
	res := CompTrendsResult{SetID: 19, GameVersion: "19.2d", Comps: []CompTrend{trendCompOf("901", "六法阵容", points)}}
	cases := []struct {
		metric  string
		delta   float64
		current float64
	}{
		{TrendMetricTop4, 7, 58},
		{TrendMetricPick, 10, 21},
		{TrendMetricPlace, 0.6, 3.5},
	}
	for _, item := range cases {
		rows := RankTrends(res, item.metric)
		if len(rows) != 1 {
			t.Fatalf("%s 行数应为 1，实际 %d", item.metric, len(rows))
		}
		row := rows[0]
		if !row.HasDelta {
			t.Fatalf("%s 应有 Δ", item.metric)
		}
		if row.Delta != item.delta {
			t.Fatalf("%s Δ 应为 %v，实际 %v", item.metric, item.delta, row.Delta)
		}
		if row.Current != item.current {
			t.Fatalf("%s 当前值应为 %v，实际 %v", item.metric, item.current, row.Current)
		}
		if row.Top4 != 58 || row.Pick != 21 || row.Placement != 3.5 {
			t.Fatalf("%s 三列当前值应为 58/21/3.5，实际 %v/%v/%v", item.metric, row.Top4, row.Pick, row.Placement)
		}
		if len(row.Points) != 7 {
			t.Fatalf("%s 点数应为 7，实际 %d", item.metric, len(row.Points))
		}
		if row.Points[0].Date != "2026-12-26" || row.Points[6].Date != "2027-01-01" {
			t.Fatalf("%s 点未按日期升序：%s → %s", item.metric, row.Points[0].Date, row.Points[6].Date)
		}
	}
}

func TestRankTrendsTwoPointWindow(t *testing.T) {
	points := []TrendPoint{
		trendPointOf("2026-12-30", 50, 4.2, 0.10),
		trendPointOf("2026-12-31", 58, 3.8, 0.20),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("902", "双刺阵容", points)}}
	cases := []struct {
		metric  string
		delta   float64
		current float64
	}{
		{TrendMetricTop4, 8, 58},
		{TrendMetricPick, 10, 20},
		{TrendMetricPlace, 0.4, 3.8},
	}
	for _, item := range cases {
		row := trendRowOf(t, RankTrends(res, item.metric), "双刺阵容")
		if !row.HasDelta || row.Delta != item.delta {
			t.Fatalf("%s 两点窗口 Δ 应为 %v，实际 %v", item.metric, item.delta, row.Delta)
		}
		if row.Current != item.current {
			t.Fatalf("%s 两点窗口当前值应为 %v，实际 %v", item.metric, item.current, row.Current)
		}
		if row.Top4 != 58 || row.Pick != 20 || row.Placement != 3.8 {
			t.Fatalf("%s 两点窗口三列当前值应为 58/20/3.8，实际 %v/%v/%v", item.metric, row.Top4, row.Pick, row.Placement)
		}
	}
}

func TestRankTrendsSinglePointAndEmpty(t *testing.T) {
	res := CompTrendsResult{Comps: []CompTrend{
		trendCompOf("903", "铁卫阵容", []TrendPoint{trendPointOf("2027-01-01", 55, 4.4, 0.25)}),
		trendCompOf("904", "空数据阵容", []TrendPoint{}),
	}}
	rows := RankTrends(res, TrendMetricTop4)
	if len(rows) != 1 {
		t.Fatalf("没有趋势点的阵容应被跳过，实际 %v", trendNames(rows))
	}
	row := rows[0]
	if row.Comp.Name != "铁卫阵容" {
		t.Fatalf("行名应为铁卫阵容，实际 %q", row.Comp.Name)
	}
	if row.HasDelta {
		t.Fatalf("单点不应有 Δ，实际 %v", row.Delta)
	}
	if row.Current != 55 {
		t.Fatalf("单点当前值应为 55，实际 %v", row.Current)
	}
	if row.Top4 != 55 || row.Pick != 25 || row.Placement != 4.4 {
		t.Fatalf("单点三列当前值应为 55/25/4.4，实际 %v/%v/%v", row.Top4, row.Pick, row.Placement)
	}
	if rows := RankTrends(CompTrendsResult{}, TrendMetricTop4); len(rows) != 0 {
		t.Fatalf("空结果应无行，实际 %v", trendNames(rows))
	}
}

func TestRankTrendsPlaceDirectionIsInverted(t *testing.T) {
	points := []TrendPoint{
		trendPointOf("2026-12-26", 52, 4.2, 0.10),
		trendPointOf("2026-12-27", 52, 4.2, 0.10),
		trendPointOf("2026-12-28", 52, 4.2, 0.10),
		trendPointOf("2026-12-29", 51, 4.1, 0.10),
		trendPointOf("2026-12-30", 50, 3.9, 0.10),
		trendPointOf("2026-12-31", 50, 3.9, 0.10),
		trendPointOf("2027-01-01", 50, 3.9, 0.10),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("905", "法师阵容", points)}}
	place := trendRowOf(t, RankTrends(res, TrendMetricPlace), "法师阵容")
	if place.Delta != 0.3 {
		t.Fatalf("均排变好应为正 Δ 0.3，实际 %v", place.Delta)
	}
	top4 := trendRowOf(t, RankTrends(res, TrendMetricTop4), "法师阵容")
	if top4.Delta != -2 {
		t.Fatalf("前四率变差应为负 Δ -2，实际 %v", top4.Delta)
	}
}

func TestRankTrendsOrderPutsNoDeltaLast(t *testing.T) {
	res := CompTrendsResult{Comps: []CompTrend{
		trendCompOf("906", "阵容D", []TrendPoint{trendPointOf("2027-01-01", 55, 4.0, 0.2)}),
		trendCompOf("907", "阵容A", []TrendPoint{
			trendPointOf("2026-12-30", 55, 4.0, 0.2),
			trendPointOf("2026-12-31", 60, 3.9, 0.2),
		}),
		trendCompOf("908", "阵容C", []TrendPoint{trendPointOf("2027-01-01", 55, 4.0, 0.2)}),
		trendCompOf("909", "阵容B", []TrendPoint{
			trendPointOf("2026-12-30", 55, 4.0, 0.2),
			trendPointOf("2026-12-31", 54, 4.0, 0.2),
		}),
	}}
	rows := RankTrends(res, TrendMetricTop4)
	want := []string{"阵容A", "阵容B", "阵容C", "阵容D"}
	if got := trendNames(rows); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("排序应为 %v，实际 %v", want, got)
	}
	if rows[0].Delta != 5 || rows[1].Delta != -1 {
		t.Fatalf("Δ 错误：%v %v", rows[0].Delta, rows[1].Delta)
	}
}

func TestRankTrendsDropsSmallSamplePoints(t *testing.T) {
	points := []TrendPoint{
		trendPointSamples("2026-12-26", 0, 4, 0, 1),
		trendPointSamples("2026-12-27", 0, 0, 0, 0),
		trendPointSamples("2026-12-28", 0, 7, 0, 1),
		trendPointSamples("2026-12-29", 0, 8, 0, 1),
		trendPointSamples("2026-12-30", 0, 0, 0, 0),
		trendPointSamples("2026-12-31", 0, 0, 0, 0),
		trendPointSamples("2027-01-01", 0, 1, 0, 1),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("154", "月男璐璐", points)}}
	for _, metric := range []string{TrendMetricTop4, TrendMetricPick, TrendMetricPlace} {
		if rows := RankTrends(res, metric); len(rows) != 0 {
			t.Fatalf("%s 小样本点应全部剔除，实际 %v", metric, trendNames(rows))
		}
	}
}

func TestRankTrendsSmallSamplePointsStayOutOfWindow(t *testing.T) {
	points := []TrendPoint{
		trendPointSamples("2026-12-25", 0, 0, 0, 1),
		trendPointOf("2026-12-26", 50, 4.0, 0.10),
		trendPointOf("2026-12-27", 51, 4.1, 0.11),
		trendPointOf("2026-12-28", 52, 4.2, 0.12),
		trendPointOf("2026-12-29", 53, 3.9, 0.13),
		trendPointOf("2026-12-30", 56, 3.6, 0.20),
		trendPointOf("2026-12-31", 58, 3.5, 0.21),
		trendPointOf("2027-01-01", 60, 3.4, 0.22),
		trendPointSamples("2027-01-02", 0, 0, 0, 0),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("155", "小样本混排阵容", points)}}
	top4 := trendRowOf(t, RankTrends(res, TrendMetricTop4), "小样本混排阵容")
	if len(top4.Points) != 7 {
		t.Fatalf("有效点数应为 7，实际 %d", len(top4.Points))
	}
	if top4.Points[0].Date != "2026-12-26" || top4.Points[6].Date != "2027-01-01" {
		t.Fatalf("有效点区间错误：%s → %s", top4.Points[0].Date, top4.Points[6].Date)
	}
	if top4.Current != 58 || top4.Delta != 7 {
		t.Fatalf("窗口应只由正常点组成，实际当前值 %v Δ %v", top4.Current, top4.Delta)
	}
	place := trendRowOf(t, RankTrends(res, TrendMetricPlace), "小样本混排阵容")
	if place.Placement != 3.5 || place.Placement < 1 || place.Placement > 8 {
		t.Fatalf("均排应落在 [1,8] 且为 3.5，实际 %v", place.Placement)
	}
	if place.Delta != 0.6 {
		t.Fatalf("均排 Δ 应为 0.6，实际 %v", place.Delta)
	}
}

func TestRankTrendsSmallSampleLeavesSinglePoint(t *testing.T) {
	points := []TrendPoint{
		trendPointSamples("2026-12-30", 0, 0, 0, 0),
		trendPointOf("2026-12-31", 55, 4.4, 0.25),
		trendPointSamples("2027-01-01", 0, 1, 0, 1),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("156", "单点阵容", points)}}
	row := trendRowOf(t, RankTrends(res, TrendMetricPlace), "单点阵容")
	if len(row.Points) != 1 {
		t.Fatalf("有效点数应为 1，实际 %d", len(row.Points))
	}
	if row.HasDelta {
		t.Fatalf("只剩 1 点不应有 Δ，实际 %v", row.Delta)
	}
	if row.Placement != 4.4 || row.Placement < 1 || row.Placement > 8 {
		t.Fatalf("均排应为 4.4 且在 [1,8]，实际 %v", row.Placement)
	}
}

func TestRankTrendsKeepsPointWithoutSampleCount(t *testing.T) {
	point := trendPointOf("2026-12-30", 50, 4.0, 0.10)
	point.SampleCount = Number{}
	points := []TrendPoint{
		point,
		trendPointOf("2026-12-31", 54, 3.8, 0.20),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("157", "无样本字段阵容", points)}}
	row := trendRowOf(t, RankTrends(res, TrendMetricTop4), "无样本字段阵容")
	if !row.HasDelta || row.Delta != 4 {
		t.Fatalf("缺失 sampleCount 的点应保留并参与计算，实际 Δ %v", row.Delta)
	}
}

func TestRankTrendsDropsOutOfRangeMetricValues(t *testing.T) {
	points := []TrendPoint{
		trendPointOf("2026-12-26", 50, 0, 0.10),
		trendPointOf("2026-12-27", 52, 3.0, 0.10),
		trendPointOf("2026-12-28", 54, 3.0, 0.10),
		trendPointOf("2026-12-29", 120, 4.0, 0.20),
		trendPointOf("2026-12-30", 60, 4.0, 0.20),
		trendPointOf("2026-12-31", 64, 4.0, 0.20),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("158", "越界阵容", points)}}
	place := trendRowOf(t, RankTrends(res, TrendMetricPlace), "越界阵容")
	if place.Placement != 4 {
		t.Fatalf("均排均值应为 4，实际 %v", place.Placement)
	}
	if place.Delta != -1 {
		t.Fatalf("越界均排 0 不应参与均值，Δ 应为 -1，实际 %v", place.Delta)
	}
	top4 := trendRowOf(t, RankTrends(res, TrendMetricTop4), "越界阵容")
	if top4.Top4 != 62 {
		t.Fatalf("越界前四率 120 不应参与均值，应为 62，实际 %v", top4.Top4)
	}
	if top4.Delta != 10 {
		t.Fatalf("前四率 Δ 应为 10，实际 %v", top4.Delta)
	}
}

type trendsStub struct {
	routes map[string]string
}

func (t *trendsStub) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := t.routes[req.URL.String()]
	status := 200
	if !ok {
		status = 404
		body = "not found"
	}
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Request:    req,
	}, nil
}

func TestFetchCompTrendsPartialFailure(t *testing.T) {
	ResetCompTrendCache()
	previous := HTTPClient
	HTTPClient = &http.Client{Transport: &trendsStub{routes: map[string]string{
		DatajAPI + "/gamedata/gameVersion?setId=97":       `{"code":200,"data":[{"gameVersion":"97.1","startTime":"2026-01-01T01:00:00.000Z"}]}`,
		DatajAPI + "/comp/rank?setId=97&gameVersion=97.1": `{"code":200,"data":[{"compId":"910","name":"阵容一"},{"compId":"911","name":"阵容二"},{"compId":"912","name":"阵容三"}]}`,
		DatajAPI + "/comp/910/trend":                      `{"code":200,"data":{"compId":"910","trend":[{"date":"2026-12-30","playRate":0.2,"avgPlacement":3.8,"top4Rate":58,"sampleCount":700},{"date":"2026-12-31","playRate":0.3,"avgPlacement":3.7,"top4Rate":60,"sampleCount":700}]}}`,
		DatajAPI + "/comp/912/trend":                      `{"code":200,"data":{"compId":"912","trend":[{"date":"2026-12-31","playRate":0.2,"avgPlacement":4.1,"top4Rate":52,"sampleCount":700}]}}`,
	}}}
	t.Cleanup(func() { HTTPClient = previous })
	res, err := FetchCompTrends(context.Background(), 97, true)
	if err != nil {
		t.Fatalf("批量拉取趋势失败：%v", err)
	}
	if res.SetID != 97 || res.GameVersion != "97.1" {
		t.Fatalf("版本信息错误：%d %q", res.SetID, res.GameVersion)
	}
	if len(res.Comps) != 3 {
		t.Fatalf("阵容数应为 3，实际 %d", len(res.Comps))
	}
	if res.Failed != 1 {
		t.Fatalf("失败数应为 1，实际 %d", res.Failed)
	}
	if len(res.Comps[0].Points) != 2 || len(res.Comps[1].Points) != 0 || len(res.Comps[2].Points) != 1 {
		t.Fatalf("点数分布错误：%d %d %d", len(res.Comps[0].Points), len(res.Comps[1].Points), len(res.Comps[2].Points))
	}
	if res.Comps[0].Comp.Name != "阵容一" {
		t.Fatalf("阵容顺序错误：%q", res.Comps[0].Comp.Name)
	}
	rows := RankTrends(res, TrendMetricTop4)
	if got := trendNames(rows); len(got) != 2 || got[0] != "阵容一" || got[1] != "阵容三" {
		t.Fatalf("失败阵容不应进入排行：%v", got)
	}
	if rows[0].Delta != 2 {
		t.Fatalf("Δ 计算错误：%v", rows[0].Delta)
	}
	if rows[1].HasDelta {
		t.Fatalf("单点阵容不应有 Δ")
	}
	if rows[0].Top4 != 60 || rows[0].Pick != 30 || rows[0].Placement != 3.7 {
		t.Fatalf("拉取后三列当前值应为 60/30/3.7，实际 %v/%v/%v", rows[0].Top4, rows[0].Pick, rows[0].Placement)
	}
	if rows[1].Top4 != 52 || rows[1].Pick != 20 || rows[1].Placement != 4.1 {
		t.Fatalf("单点阵容三列当前值应为 52/20/4.1，实际 %v/%v/%v", rows[1].Top4, rows[1].Pick, rows[1].Placement)
	}
}
