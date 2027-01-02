package data

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

const (
	TrendMetricTop4  = "top4"
	TrendMetricPick  = "pick"
	TrendMetricPlace = "place"
)

const (
	trendWindowDays      = 3
	trendMinWindowPoints = 6
	trendMinSampleCount  = 10
	trendMinWindowSample = 100
	trendPlaceMin        = 1
	trendPlaceMax        = 8
	trendPickMin         = 0
	trendPickMax         = 8
	trendPickMaxTft      = 100
	trendRateMin         = 0
	trendRateMax         = 100
	compTrendWorkers     = 6
)

type trendLimits struct {
	pickMax float64
}

func trendLimitsOf(platform Platform) trendLimits {
	if platform == PlatformTft {
		return trendLimits{pickMax: trendPickMaxTft}
	}
	return trendLimits{pickMax: trendPickMax}
}

type CompTrend struct {
	Comp   CompSummary  `json:"comp"`
	Points []TrendPoint `json:"points"`
}

type CompTrendsResult struct {
	SetID       int         `json:"setId"`
	GameVersion string      `json:"gameVersion"`
	Comps       []CompTrend `json:"comps"`
	Failed      int         `json:"failed"`
}

type TrendRow struct {
	Comp      CompSummary
	Delta     float64
	HasDelta  bool
	Current   float64
	Top4      float64
	Pick      float64
	Placement float64
	Points    []TrendPoint
}

var trendsInflight = newInflightGroup[CompTrendsResult]()

func FetchCompTrends(ctx context.Context, setId int, force bool) (CompTrendsResult, error) {
	key := fmt.Sprintf("trends:%d", setId)
	return trendsInflight.do(key, func() (CompTrendsResult, error) {
		rank, err := FetchCompRank(ctx, setId, force)
		if err != nil {
			return CompTrendsResult{}, err
		}
		collected := make([][]TrendPoint, len(rank.Comps))
		limit := make(chan struct{}, compTrendWorkers)
		var group sync.WaitGroup
		var mu sync.Mutex
		failed := 0
		for index, comp := range rank.Comps {
			group.Add(1)
			limit <- struct{}{}
			go func(index int, comp CompSummary) {
				defer group.Done()
				defer func() { <-limit }()
				piece, err := FetchCompTrend(ctx, string(comp.CompID), force)
				if err != nil {
					mu.Lock()
					failed++
					mu.Unlock()
					return
				}
				collected[index] = piece.Trend
			}(index, comp)
		}
		group.Wait()
		result := CompTrendsResult{
			SetID:       rank.SetID,
			GameVersion: rank.GameVersion,
			Comps:       make([]CompTrend, len(rank.Comps)),
		}
		for index, comp := range rank.Comps {
			points := collected[index]
			if points == nil {
				points = []TrendPoint{}
			}
			result.Comps[index] = CompTrend{Comp: comp, Points: points}
		}
		result.Failed = failed
		return result, nil
	})
}

func trendSortedPoints(points []TrendPoint) []TrendPoint {
	out := make([]TrendPoint, len(points))
	copy(out, points)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Date < out[j].Date
	})
	return out
}

func trendPointValid(point TrendPoint) bool {
	if point.SampleCount.Valid && point.SampleCount.Value < trendMinSampleCount {
		return false
	}
	return true
}

func trendFilterPoints(points []TrendPoint) []TrendPoint {
	out := make([]TrendPoint, 0, len(points))
	for _, point := range points {
		if !trendPointValid(point) {
			continue
		}
		out = append(out, point)
	}
	return out
}

func trendPointMetric(point TrendPoint, metric string, limits trendLimits) (float64, bool) {
	switch metric {
	case TrendMetricPick:
		if !point.PlayRate.Valid || point.PlayRate.Value < trendPickMin || point.PlayRate.Value > limits.pickMax {
			return 0, false
		}
		return point.PlayRate.Value, true
	case TrendMetricPlace:
		if !point.AvgPlacement.Valid || point.AvgPlacement.Value < trendPlaceMin || point.AvgPlacement.Value > trendPlaceMax {
			return 0, false
		}
		return point.AvgPlacement.Value, true
	}
	if !point.Top4Rate.Valid || point.Top4Rate.Value < trendRateMin || point.Top4Rate.Value > trendRateMax {
		return 0, false
	}
	return point.Top4Rate.Value, true
}

func trendMean(points []TrendPoint, metric string, limits trendLimits) (float64, bool) {
	total := 0.0
	count := 0
	for _, point := range points {
		value, ok := trendPointMetric(point, metric, limits)
		if !ok {
			continue
		}
		total += value
		count++
	}
	if count == 0 {
		return 0, false
	}
	return total / float64(count), true
}

func trendWindows(points []TrendPoint) ([]TrendPoint, []TrendPoint) {
	size := len(points)
	if size < trendMinWindowPoints {
		return nil, nil
	}
	return points[:trendWindowDays], points[size-trendWindowDays:]
}

func trendWindowSampled(points []TrendPoint) bool {
	total := 0.0
	for _, point := range points {
		if point.SampleCount.Valid {
			total += point.SampleCount.Value
		}
	}
	return total >= trendMinWindowSample
}

func trendCompValue(value Number) (float64, bool) {
	if !value.Valid {
		return 0, false
	}
	return value.Value, true
}

func RankTrends(res CompTrendsResult, metric string) []TrendRow {
	return PlatformRankTrends(PlatformJcc, res, metric)
}

func PlatformRankTrends(platform Platform, res CompTrendsResult, metric string) []TrendRow {
	limits := trendLimitsOf(platform)
	rows := make([]TrendRow, 0, len(res.Comps))
	for _, comp := range res.Comps {
		if !CompEnoughSamples(comp.Comp) {
			continue
		}
		points := trendFilterPoints(trendSortedPoints(comp.Points))
		if len(points) < trendMinWindowPoints {
			continue
		}
		head, tail := trendWindows(points)
		if !trendWindowSampled(head) || !trendWindowSampled(tail) {
			continue
		}
		headMean, headOK := trendMean(head, metric, limits)
		tailMean, tailOK := trendMean(tail, metric, limits)
		if !headOK || !tailOK {
			continue
		}
		delta := tailMean - headMean
		if metric == TrendMetricPlace {
			delta = headMean - tailMean
		}
		row := TrendRow{
			Comp:     comp.Comp,
			Points:   points,
			Delta:    round2(delta),
			HasDelta: true,
		}
		if top4, ok := trendCompValue(comp.Comp.Top4Rate); ok {
			row.Top4 = round2(top4)
		}
		if pick, ok := trendCompValue(comp.Comp.PickRate); ok {
			row.Pick = round2(pick)
		}
		if placement, ok := trendCompValue(comp.Comp.AvgPlacement); ok {
			row.Placement = round2(placement)
		}
		switch metric {
		case TrendMetricPick:
			row.Current = row.Pick
		case TrendMetricPlace:
			row.Current = row.Placement
		default:
			row.Current = row.Top4
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Delta != rows[j].Delta {
			return rows[i].Delta > rows[j].Delta
		}
		return rows[i].Comp.Name < rows[j].Comp.Name
	})
	return rows
}

func ResetCompTrendCache() {
	rankCache = newOrderCache[CompRankResult](compCacheTTL, 20)
	pieceCache = newOrderCache[any](compCacheTTL, 200)
	versionMu.Lock()
	versionCache = nil
	versionMu.Unlock()
}
