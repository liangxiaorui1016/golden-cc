package data

import (
	"context"
	"strings"
	"time"
)

const (
	tftTrendDays    = 7
	tftTrendRankCap = 100
	tftTrendLayout  = "2006-01-02"
)

type TftCompTrendsOptions struct {
	TftWindowOptions
	Force bool
}

var (
	tftTrendCache    = newOrderCache[CompTrendsResult](tftStatTTL, 8)
	tftTrendInflight = newInflightGroup[CompTrendsResult]()
)

func tftTrendDates(window TftWindow) []string {
	end, err := time.Parse(tftTrendLayout, strings.TrimSpace(window.Date))
	if err != nil {
		return []string{window.Date}
	}
	days := make([]string, 0, tftTrendDays)
	for offset := tftTrendDays - 1; offset >= 0; offset-- {
		days = append(days, end.AddDate(0, 0, -offset).Format(tftTrendLayout))
	}
	return days
}

func tftTrendCompKey(comp TftCompSummary) string {
	if key := strings.TrimSpace(comp.Params); key != "" {
		return key
	}
	return strings.TrimSpace(string(comp.CompID))
}

func tftTrendPointOf(day string, comp TftCompSummary) TrendPoint {
	return TrendPoint{
		Date:         day,
		PlayRate:     comp.PickRate,
		AvgPlacement: comp.AvgPlacement,
		Top4Rate:     comp.Top4Rate,
		SampleCount:  comp.SampleCount,
	}
}

func tftCompTrendsBuild(ctx context.Context, window TftWindow) (CompTrendsResult, error) {
	days := tftTrendDates(window)
	points := map[string][]TrendPoint{}
	current := map[string]TftCompSummary{}
	order := make([]string, 0, 128)
	loaded := 0
	var lastErr error
	for _, day := range days {
		rank, err := TftCompRank(ctx, TftCompRankOptions{
			TftWindowOptions: TftWindowOptions{Date: day},
			Limit:            tftTrendRankCap,
		})
		if err != nil {
			lastErr = err
			continue
		}
		loaded++
		chosen := make(map[string]TftCompSummary, len(rank.Comps))
		sequence := make([]string, 0, len(rank.Comps))
		for _, comp := range rank.Comps {
			key := tftTrendCompKey(comp)
			if key == "" {
				continue
			}
			kept, seen := chosen[key]
			if !seen {
				sequence = append(sequence, key)
			}
			if seen && kept.SampleCount.Float() >= comp.SampleCount.Float() {
				continue
			}
			chosen[key] = comp
		}
		for _, key := range sequence {
			comp := chosen[key]
			if _, seen := points[key]; !seen {
				order = append(order, key)
			}
			points[key] = append(points[key], tftTrendPointOf(day, comp))
			current[key] = comp
		}
	}
	if loaded == 0 {
		if lastErr == nil {
			return CompTrendsResult{}, tftErrorf("云顶阵容趋势没有可用数据")
		}
		return CompTrendsResult{}, lastErr
	}
	comps := make([]CompTrend, 0, len(order))
	for _, key := range order {
		comps = append(comps, CompTrend{Comp: current[key].CompSummary, Points: points[key]})
	}
	return CompTrendsResult{SetID: DefaultSetID, Comps: comps}, nil
}

func TftCompTrends(ctx context.Context, options TftCompTrendsOptions) (CompTrendsResult, error) {
	window, err := TftResolveWindow(ctx, options.TftWindowOptions)
	if err != nil {
		return CompTrendsResult{}, err
	}
	if options.Force {
		tftTrendCache.reset()
		tftProxyCache.reset()
	}
	key := "tft-trends|" + window.Version + "|" + window.Date
	if !options.Force {
		if hit, ok := tftTrendCache.get(key); ok {
			return hit, nil
		}
	}
	return tftTrendInflight.do(key, func() (CompTrendsResult, error) {
		result, err := tftCompTrendsBuild(ctx, window)
		if err != nil {
			return CompTrendsResult{}, err
		}
		tftTrendCache.set(key, result)
		return result, nil
	})
}
