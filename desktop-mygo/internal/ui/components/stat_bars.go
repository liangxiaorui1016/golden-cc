package components

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const RateBarSegments = 20

type StatTone string

const (
	ToneDefault StatTone = "default"
	ToneUp      StatTone = "up"
	ToneDown    StatTone = "down"
)

func toneColor(tone StatTone) s.Color {
	switch tone {
	case ToneUp:
		return app.Tokens.Up
	case ToneDown:
		return app.Tokens.Down
	}
	return s.Palette.Text
}

func rankColor(rank int) s.Color {
	if rank >= 1 && rank <= 8 {
		return app.Tokens.Rank[rank-1]
	}
	return app.Tokens.Rank[7]
}

type DistRow struct {
	Ranking int
	Count   float64
	Percent float64
}

func DistributionRows(entries []data.PlaceDistEntry, sampleCount *float64) []DistRow {
	byRank := map[int]float64{}
	for _, entry := range entries {
		byRank[int(entry.Ranking)] = entry.Count
	}
	rows := make([]DistRow, 0, 8)
	total := 0.0
	for i := 1; i <= 8; i++ {
		count := byRank[i]
		total += count
		rows = append(rows, DistRow{Ranking: i, Count: count})
	}
	if total <= 0 && sampleCount != nil {
		total = *sampleCount
	}
	for i := range rows {
		if total > 0 {
			rows[i].Percent = rows[i].Count / total * 100
		}
	}
	return rows
}

type DistributionBarsProps struct {
	Entries     []data.PlaceDistEntry
	SampleCount *float64
}

func DistributionBars(props DistributionBarsProps) ui.Element {
	if len(props.Entries) == 0 {
		return ui.Text("暂无名次分布数据").Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
		))
	}
	rows := DistributionRows(props.Entries, props.SampleCount)
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.Height(10),
			s.Radius(5),
			s.Overflow(s.Clip),
			s.Background(s.Palette.SurfaceHover),
		)).Children(func() {
			for _, row := range rows {
				if row.Count <= 0 {
					continue
				}
				ui.Box().Style(s.Of(
					s.Height(s.Fill),
					s.NoShrink(true),
					s.Width(s.Percent(float32(row.Percent))),
					s.Background(rankColor(row.Ranking)),
				))
			}
		})
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
			for start := 0; start < len(rows); start += 4 {
				end := min(start+4, len(rows))
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
					for _, row := range rows[start:end] {
						distLegendItem(row)
					}
				})
			}
		})
	})
}

func distLegendItem(row DistRow) {
	attrs := []s.Attr{s.Grow(1), s.Align(s.Center), s.Gap(4)}
	if row.Count <= 0 {
		attrs = append(attrs, s.Opacity(0.5))
	}
	label := "第 " + strconv.Itoa(row.Ranking) + " 名 " + FormatPercent(&row.Percent)
	ui.Row().Style(s.Of(attrs...)).Label(label).Children(func() {
		ui.Box().Style(s.Of(
			s.Width(6),
			s.Height(6),
			s.NoShrink(true),
			s.Radius(3),
			s.Background(rankColor(row.Ranking)),
		))
		ui.Text(strconv.Itoa(row.Ranking)).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(12),
			s.FontWeight(s.Semibold),
			s.TextColor(rankColor(row.Ranking)),
		))
		ui.Text(FormatPercent(&row.Percent)).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(12),
			s.TextColor(s.Palette.Text),
		))
	})
}

type SegmentMeterProps struct {
	Label string
	Value *float64
	Text  string
	Tone  s.Color
}

func clampPercent(value *float64) float64 {
	if value == nil {
		return 0
	}
	return max(0, min(100, *value))
}

func pickRateMeter(value *float64) *float64 {
	if value == nil || math.IsNaN(*value) {
		return nil
	}
	if data.CurrentPlatform() == data.PlatformTft {
		scaled := min(max(*value, 0), 100)
		return &scaled
	}
	scaled := min(max(*value, 0), 8) / 8 * 100
	return &scaled
}

func SegmentMeter(props SegmentMeterProps) ui.Element {
	filled := int(float32(round(float32(clampPercent(props.Value)) / 100 * RateBarSegments)))
	text := props.Text
	if text == "" {
		text = FormatPercent(props.Value)
	}
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Label(props.Label + " " + text).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Baseline), s.Justify(s.SpaceBetween), s.Gap(8))).Children(func() {
			ui.Text(props.Label).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
			ui.Text(text).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			))
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Gap(2))).Children(func() {
			for i := 0; i < RateBarSegments; i++ {
				ink := s.Palette.SurfaceHover
				if i < filled {
					ink = props.Tone
				}
				ui.Box().Style(s.Of(
					s.Height(6),
					s.Grow(1),
					s.MinWidth(0),
					s.Radius(3),
					s.Background(ink),
				))
			}
		})
	})
}

type RateBarsProps struct {
	Top4Rate *float64
	TopRate  *float64
	PlayRate *float64
	Fill     bool
}

func RateBars(props RateBarsProps) ui.Element {
	attrs := []s.Attr{s.Width(s.Fill), s.Gap(12)}
	if props.Fill {
		attrs = append(attrs, s.Grow(1), s.Justify(s.SpaceAround))
	}
	rows := []SegmentMeterProps{
		{Label: "前四率", Value: props.Top4Rate, Tone: app.Tokens.Chart[0]},
		{Label: "登顶率", Value: props.TopRate, Tone: app.Tokens.Chart[1]},
		{Label: "出场率", Value: pickRateMeter(props.PlayRate), Text: FormatPlayRate(props.PlayRate), Tone: app.Tokens.Chart[2]},
	}
	return ui.Column().Style(s.Of(attrs...)).Children(func() {
		for _, row := range rows {
			SegmentMeter(row)
		}
	})
}

type MiniStatProps struct {
	Label string
	Value string
	Tone  StatTone
}

func MiniStat(props MiniStatProps) ui.Element {
	return ui.Column().Style(s.Of(s.MinWidth(64), s.Gap(2))).Children(func() {
		ui.Text(props.Label).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		ui.Text(props.Value).Style(s.Of(
			s.FontSize(14),
			s.FontWeight(s.Semibold),
			s.TextColor(toneColor(props.Tone)),
		))
	})
}
