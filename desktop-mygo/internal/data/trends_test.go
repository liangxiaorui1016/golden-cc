package data

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

const (
	trendCompTop4  = 58.0
	trendCompPick  = 1.36
	trendCompPlace = 4.2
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
		Comp: CompSummary{
			CompID:       FlexID(id),
			Name:         name,
			Top4Rate:     Num(trendCompTop4),
			PickRate:     Num(trendCompPick),
			AvgPlacement: Num(trendCompPlace),
		},
		Points: points,
	}
}

func trendDates() []string {
	return []string{
		"2026-12-26",
		"2026-12-27",
		"2026-12-28",
		"2026-12-29",
		"2026-12-30",
		"2026-12-31",
		"2027-01-01",
	}
}

func trendStepPoints(head float64, tail float64) []TrendPoint {
	dates := trendDates()
	out := make([]TrendPoint, 0, len(dates))
	for index, date := range dates {
		value := head
		if index >= len(dates)-trendWindowDays {
			value = tail
		}
		out = append(out, trendPointOf(date, value, 4.0, 0.10))
	}
	return out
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
		{TrendMetricTop4, 7, trendCompTop4},
		{TrendMetricPick, 0.1, trendCompPick},
		{TrendMetricPlace, 0.6, trendCompPlace},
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
			t.Fatalf("%s 当前值应来自 comp 累计字段 %v，实际 %v", item.metric, item.current, row.Current)
		}
		if row.Top4 != trendCompTop4 || row.Pick != trendCompPick || row.Placement != trendCompPlace {
			t.Fatalf("%s 三列展示值应为 comp 的 %v/%v/%v，实际 %v/%v/%v",
				item.metric, trendCompTop4, trendCompPick, trendCompPlace, row.Top4, row.Pick, row.Placement)
		}
		if len(row.Points) != 7 {
			t.Fatalf("%s 点数应为 7，实际 %d", item.metric, len(row.Points))
		}
		if row.Points[0].Date != "2026-12-26" || row.Points[6].Date != "2027-01-01" {
			t.Fatalf("%s 点未按日期升序：%s → %s", item.metric, row.Points[0].Date, row.Points[6].Date)
		}
	}
}

func TestRankTrendsDisplayValuesFollowCompFields(t *testing.T) {
	points := trendStepPoints(50, 60)
	res := CompTrendsResult{Comps: []CompTrend{{
		Comp: CompSummary{
			CompID:       FlexID("920"),
			Name:         "数据源阵容",
			Top4Rate:     Num(63.4),
			PickRate:     Num(1.36),
			AvgPlacement: Num(4.64),
		},
		Points: points,
	}}}
	top4 := trendRowOf(t, RankTrends(res, TrendMetricTop4), "数据源阵容")
	if top4.Top4 != 63.4 || top4.Delta != 10 {
		t.Fatalf("前四率展示值应取 comp 63.4 且窗口 Δ 10，实际 %v / %v", top4.Top4, top4.Delta)
	}
	pick := trendRowOf(t, RankTrends(res, TrendMetricPick), "数据源阵容")
	if pick.Pick != 1.36 || pick.Current != 1.36 {
		t.Fatalf("出场率展示值应取 comp 1.36，实际 %v / %v", pick.Pick, pick.Current)
	}
	place := trendRowOf(t, RankTrends(res, TrendMetricPlace), "数据源阵容")
	if place.Placement != 4.64 || place.Current != 4.64 {
		t.Fatalf("均排展示值应取 comp 4.64，实际 %v / %v", place.Placement, place.Current)
	}
	if place.Placement < trendPlaceMin || place.Placement > trendPlaceMax {
		t.Fatalf("均排应落在 [1,8]，实际 %v", place.Placement)
	}
}

func TestRankTrendsPickMetricUsesPlayRateScale(t *testing.T) {
	points := []TrendPoint{
		trendPointOf("2026-12-26", 50, 4.0, 1.10),
		trendPointOf("2026-12-27", 50, 4.0, 1.10),
		trendPointOf("2026-12-28", 50, 4.0, 1.10),
		trendPointOf("2026-12-29", 50, 4.0, 1.20),
		trendPointOf("2026-12-30", 50, 4.0, 1.30),
		trendPointOf("2026-12-31", 50, 4.0, 1.30),
		trendPointOf("2027-01-01", 50, 4.0, 1.30),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("921", "出场量纲阵容", points)}}
	row := trendRowOf(t, RankTrends(res, TrendMetricPick), "出场量纲阵容")
	if row.Delta != 0.2 {
		t.Fatalf("出场率 Δ 应在 0–8 量纲上算，应为 0.2，实际 %v", row.Delta)
	}
	if row.Pick != trendCompPick || row.Pick > trendPickMax {
		t.Fatalf("出场率展示值应取 comp 且不超过 8，实际 %v", row.Pick)
	}
}

func TestRankTrendsRejectsPickOutOfRange(t *testing.T) {
	points := []TrendPoint{
		trendPointOf("2026-12-26", 50, 4.0, 9),
		trendPointOf("2026-12-27", 52, 4.0, 9),
		trendPointOf("2026-12-28", 54, 4.0, 9),
		trendPointOf("2026-12-29", 55, 4.0, 9),
		trendPointOf("2026-12-30", 60, 4.0, 9),
		trendPointOf("2026-12-31", 60, 4.0, 9),
		trendPointOf("2027-01-01", 60, 4.0, 9),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("922", "越界出场阵容", points)}}
	if rows := RankTrends(res, TrendMetricPick); len(rows) != 0 {
		t.Fatalf("出场率超出 0–8 应无法成行，实际 %v", trendNames(rows))
	}
	if rows := RankTrends(res, TrendMetricTop4); len(rows) != 1 {
		t.Fatalf("前四率应正常成行，实际 %v", trendNames(rows))
	}
}

func TestRankTrendsRequiresMinimumPoints(t *testing.T) {
	cases := []struct {
		name   string
		points []TrendPoint
		want   int
	}{
		{"空点", []TrendPoint{}, 0},
		{"单点", []TrendPoint{trendPointOf("2027-01-01", 55, 4.4, 0.25)}, 0},
		{"两点", []TrendPoint{
			trendPointOf("2026-12-30", 50, 4.2, 0.10),
			trendPointOf("2026-12-31", 58, 3.8, 0.20),
		}, 0},
		{"五点", []TrendPoint{
			trendPointOf("2026-12-27", 50, 4.2, 0.10),
			trendPointOf("2026-12-28", 52, 4.1, 0.11),
			trendPointOf("2026-12-29", 54, 4.0, 0.12),
			trendPointOf("2026-12-30", 56, 3.9, 0.13),
			trendPointOf("2026-12-31", 58, 3.8, 0.14),
		}, 0},
		{"六点", trendStepPoints(50, 60)[:6], 1},
		{"七点", trendStepPoints(50, 60), 1},
	}
	for _, item := range cases {
		res := CompTrendsResult{Comps: []CompTrend{trendCompOf("923", "门槛阵容", item.points)}}
		for _, metric := range []string{TrendMetricTop4, TrendMetricPick, TrendMetricPlace} {
			rows := RankTrends(res, metric)
			if len(rows) != item.want {
				t.Fatalf("%s/%s 行数应为 %d，实际 %v", item.name, metric, item.want, trendNames(rows))
			}
		}
	}
}

func TestRankTrendsRequiresWindowSamples(t *testing.T) {
	small := make([]TrendPoint, 0, 7)
	edge := make([]TrendPoint, 0, 7)
	enough := make([]TrendPoint, 0, 7)
	headOnly := make([]TrendPoint, 0, 7)
	dates := trendDates()
	for index, date := range dates {
		top4 := 50.0
		if index >= len(dates)-trendWindowDays {
			top4 = 60
		}
		small = append(small, trendPointSamples(date, top4, 4.0, 0.10, 20))
		edge = append(edge, trendPointSamples(date, top4, 4.0, 0.10, 33))
		enough = append(enough, trendPointSamples(date, top4, 4.0, 0.10, 34))
		samples := 700.0
		if index < trendWindowDays {
			samples = 33
		}
		headOnly = append(headOnly, trendPointSamples(date, top4, 4.0, 0.10, samples))
	}
	cases := []struct {
		name   string
		points []TrendPoint
		want   int
	}{
		{"每边 60 样本", small, 0},
		{"前边 99 样本", headOnly, 0},
		{"每边 99 样本", edge, 0},
		{"每边 102 样本", enough, 1},
	}
	for _, item := range cases {
		res := CompTrendsResult{Comps: []CompTrend{trendCompOf("924", "样本阵容", item.points)}}
		for _, metric := range []string{TrendMetricTop4, TrendMetricPick, TrendMetricPlace} {
			rows := RankTrends(res, metric)
			if len(rows) != item.want {
				t.Fatalf("%s/%s 行数应为 %d，实际 %v", item.name, metric, item.want, trendNames(rows))
			}
		}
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

func TestRankTrendsOnlyKeepsRowsWithDeltaSortedDesc(t *testing.T) {
	res := CompTrendsResult{Comps: []CompTrend{
		trendCompOf("906", "阵容D", []TrendPoint{trendPointOf("2027-01-01", 55, 4.0, 0.2)}),
		trendCompOf("907", "阵容A", trendStepPoints(50, 55)),
		trendCompOf("908", "阵容E", trendStepPoints(55, 55)),
		trendCompOf("909", "阵容B", trendStepPoints(56, 55)),
		trendCompOf("910", "阵容C", trendStepPoints(55, 55)),
	}}
	rows := RankTrends(res, TrendMetricTop4)
	want := []string{"阵容A", "阵容C", "阵容E", "阵容B"}
	if got := trendNames(rows); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("无 Δ 的行应剔除且按 Δ 降序排列 %v，实际 %v", want, got)
	}
	for _, row := range rows {
		if !row.HasDelta {
			t.Fatalf("%q 应有 Δ", row.Comp.Name)
		}
	}
	if rows[0].Delta != 5 || rows[1].Delta != 0 || rows[2].Delta != 0 || rows[3].Delta != -1 {
		t.Fatalf("Δ 错误：%v %v %v %v", rows[0].Delta, rows[1].Delta, rows[2].Delta, rows[3].Delta)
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
	if top4.Delta != 7 {
		t.Fatalf("窗口应只由正常点组成，Δ 应为 7，实际 %v", top4.Delta)
	}
	if top4.Top4 != trendCompTop4 {
		t.Fatalf("前四率展示值应取 comp %v，实际 %v", trendCompTop4, top4.Top4)
	}
	place := trendRowOf(t, RankTrends(res, TrendMetricPlace), "小样本混排阵容")
	if place.Placement != trendCompPlace {
		t.Fatalf("均排展示值应取 comp %v，实际 %v", trendCompPlace, place.Placement)
	}
	if place.Delta != 0.6 {
		t.Fatalf("均排 Δ 应为 0.6，实际 %v", place.Delta)
	}
}

func TestRankTrendsSmallSampleLeavesTooFewPoints(t *testing.T) {
	points := []TrendPoint{
		trendPointSamples("2026-12-30", 0, 0, 0, 0),
		trendPointOf("2026-12-31", 55, 4.4, 0.25),
		trendPointSamples("2027-01-01", 0, 1, 0, 1),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("156", "单点阵容", points)}}
	for _, metric := range []string{TrendMetricTop4, TrendMetricPick, TrendMetricPlace} {
		if rows := RankTrends(res, metric); len(rows) != 0 {
			t.Fatalf("%s 有效点不足 6 个不应成行，实际 %v", metric, trendNames(rows))
		}
	}
}

func TestRankTrendsKeepsPointWithoutSampleCount(t *testing.T) {
	missing := trendPointOf("2026-12-30", 54, 4.0, 0.10)
	missing.SampleCount = Number{}
	points := []TrendPoint{
		trendPointOf("2026-12-26", 50, 4.0, 0.10),
		trendPointOf("2026-12-27", 50, 4.0, 0.10),
		trendPointOf("2026-12-28", 50, 4.0, 0.10),
		trendPointOf("2026-12-29", 50, 4.0, 0.10),
		missing,
		trendPointOf("2026-12-31", 54, 4.0, 0.10),
		trendPointOf("2027-01-01", 54, 4.0, 0.10),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("157", "无样本字段阵容", points)}}
	row := trendRowOf(t, RankTrends(res, TrendMetricTop4), "无样本字段阵容")
	if !row.HasDelta || row.Delta != 4 {
		t.Fatalf("缺失 sampleCount 的点应保留并参与计算，实际 Δ %v", row.Delta)
	}
	if len(row.Points) != 7 {
		t.Fatalf("有效点数应为 7，实际 %d", len(row.Points))
	}
}

func TestRankTrendsDropsOutOfRangeMetricValues(t *testing.T) {
	points := []TrendPoint{
		trendPointOf("2026-12-26", 50, 0, 0.10),
		trendPointOf("2026-12-27", 52, 3.0, 0.10),
		trendPointOf("2026-12-28", 54, 3.0, 0.10),
		trendPointOf("2026-12-29", 120, 4.0, 0.20),
		trendPointOf("2026-12-30", 60, 4.0, 0.20),
		trendPointOf("2026-12-31", 60, 4.0, 0.20),
		trendPointOf("2027-01-01", 60, 4.0, 0.20),
	}
	res := CompTrendsResult{Comps: []CompTrend{trendCompOf("158", "越界阵容", points)}}
	place := trendRowOf(t, RankTrends(res, TrendMetricPlace), "越界阵容")
	if place.Delta != -1 {
		t.Fatalf("越界均排 0 不应参与均值，Δ 应为 -1，实际 %v", place.Delta)
	}
	if place.Placement != trendCompPlace {
		t.Fatalf("均排展示值应取 comp %v，实际 %v", trendCompPlace, place.Placement)
	}
	top4 := trendRowOf(t, RankTrends(res, TrendMetricTop4), "越界阵容")
	if top4.Delta != 8 {
		t.Fatalf("越界前四率 120 不应参与均值，Δ 应为 8，实际 %v", top4.Delta)
	}
	if top4.Top4 != trendCompTop4 {
		t.Fatalf("前四率展示值应取 comp %v，实际 %v", trendCompTop4, top4.Top4)
	}
	pick := trendRowOf(t, RankTrends(res, TrendMetricPick), "越界阵容")
	if pick.Delta != 0.1 {
		t.Fatalf("出场率 Δ 应为 0.1，实际 %v", pick.Delta)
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
		DatajAPI + "/gamedata/gameVersion?setId=97": `{"code":200,"data":[{"gameVersion":"97.1","startTime":"2026-01-01T01:00:00.000Z"}]}`,
		DatajAPI + "/comp/rank?setId=97&gameVersion=97.1": `{"code":200,"data":[` +
			`{"compId":"910","name":"阵容一","top4Rate":63.4,"pickRate":1.36,"avgPlacement":4.64,"sampleCount":4200},` +
			`{"compId":"911","name":"阵容二","top4Rate":51.2,"pickRate":0.75,"avgPlacement":5.43,"sampleCount":2600},` +
			`{"compId":"912","name":"阵容三","top4Rate":46.7,"pickRate":1.05,"avgPlacement":3.21,"sampleCount":1800}]}`,
		DatajAPI + "/comp/910/trend": `{"code":200,"data":{"compId":"910","trend":[` +
			`{"date":"2026-12-26","playRate":1.0,"avgPlacement":4.0,"top4Rate":50,"sampleCount":700},` +
			`{"date":"2026-12-27","playRate":1.0,"avgPlacement":4.0,"top4Rate":50,"sampleCount":700},` +
			`{"date":"2026-12-28","playRate":1.0,"avgPlacement":4.0,"top4Rate":50,"sampleCount":700},` +
			`{"date":"2026-12-29","playRate":1.2,"avgPlacement":4.0,"top4Rate":52,"sampleCount":700},` +
			`{"date":"2026-12-30","playRate":1.3,"avgPlacement":4.0,"top4Rate":52,"sampleCount":700},` +
			`{"date":"2026-12-31","playRate":1.3,"avgPlacement":4.0,"top4Rate":52,"sampleCount":700},` +
			`{"date":"2027-01-01","playRate":1.3,"avgPlacement":4.0,"top4Rate":52,"sampleCount":700}]}}`,
		DatajAPI + "/comp/912/trend": `{"code":200,"data":{"compId":"912","trend":[{"date":"2026-12-31","playRate":1.2,"avgPlacement":4.1,"top4Rate":52,"sampleCount":700}]}}`,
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
	if len(res.Comps[0].Points) != 7 || len(res.Comps[1].Points) != 0 || len(res.Comps[2].Points) != 1 {
		t.Fatalf("点数分布错误：%d %d %d", len(res.Comps[0].Points), len(res.Comps[1].Points), len(res.Comps[2].Points))
	}
	if res.Comps[0].Comp.Name != "阵容一" {
		t.Fatalf("阵容顺序错误：%q", res.Comps[0].Comp.Name)
	}
	rows := RankTrends(res, TrendMetricTop4)
	if got := trendNames(rows); len(got) != 1 || got[0] != "阵容一" {
		t.Fatalf("失败阵容与点数不足的阵容都不应进入排行：%v", got)
	}
	row := rows[0]
	if row.Delta != 2 {
		t.Fatalf("Δ 计算错误：%v", row.Delta)
	}
	if row.Top4 != 63.4 || row.Pick != 1.36 || row.Placement != 4.64 {
		t.Fatalf("三列展示值应取 rank 的 comp 累计字段 63.4/1.36/4.64，实际 %v/%v/%v", row.Top4, row.Pick, row.Placement)
	}
}

func TestRankTrendsSkipsShortSamples(t *testing.T) {
	points := make([]TrendPoint, 0, len(trendDates()))
	for _, date := range trendDates() {
		points = append(points, trendPointOf(date, 58, 4.2, 1.36))
	}
	nine := trendCompOf("910", "九场阵容", points)
	nine.Comp.SampleCount = Num(9)
	ten := trendCompOf("911", "十场阵容", points)
	ten.Comp.SampleCount = Num(10)
	res := CompTrendsResult{SetID: 19, GameVersion: "19.2d", Comps: []CompTrend{nine, ten}}
	rows := RankTrends(res, TrendMetricTop4)
	if got := trendNames(rows); len(got) != 1 || got[0] != "十场阵容" {
		t.Fatalf("9 场阵容应被剔除、10 场阵容应保留：%v", got)
	}
}
