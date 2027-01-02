package pages

import (
	"context"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	compTrendMetricField  = "趋势指标"
	compTrendTop4Label    = "前四率"
	compTrendPickLabel    = "出场率"
	compTrendPlaceLabel   = "场均排名"
	compTrendDeltaSuffix  = "变化"
	compTrendTitle        = "阵容趋势"
	compTrendEyebrow      = "金铲铲国服 · 当前版本"
	compTrendSubtitleText = "近 3 天对比前 3 天"
	compTrendMetaSuffix   = " 套阵容 · 更新于 "
	compTrendWaiting      = "正在读取趋势…"
	compTrendEmpty        = "暂无趋势数据"
	compTrendEmptyHint    = "换一个指标或稍后再看看。"
	compTrendFailed       = "阵容趋势加载失败"
	compTrendRankWidth    = 24
	compTrendValueWidth   = 76
	compTrendDeltaNone    = "—"
)

var compTrendMetricLabels = []string{compTrendTop4Label, compTrendPickLabel, compTrendPlaceLabel}

func compTrendMetricKey(label string) string {
	switch label {
	case compTrendPickLabel:
		return data.TrendMetricPick
	case compTrendPlaceLabel:
		return data.TrendMetricPlace
	}
	return data.TrendMetricTop4
}

func compTrendMetricName(metric string) string {
	switch metric {
	case data.TrendMetricPick:
		return compTrendPickLabel
	case data.TrendMetricPlace:
		return compTrendPlaceLabel
	}
	return compTrendTop4Label
}

func compTrendFirstLabel(metric string) string {
	if metric == data.TrendMetricPlace {
		return compTrendTop4Label
	}
	return compTrendMetricName(metric)
}

func compTrendDeltaLabel(metric string) string {
	return compTrendMetricName(metric) + compTrendDeltaSuffix
}

type compTrendKey struct {
	Trend    *data.CompTrendsResult
	TrendErr error
	Season   *data.OfficialSeason
	Metric   string
}

func compTrendSubtitle(state compTrendKey) string {
	if state.TrendErr != nil || state.Trend == nil {
		return compTrendWaiting
	}
	return compTrendSubtitleText
}

func compTrendCount(res *data.CompTrendsResult) int {
	count := 0
	for _, comp := range res.Comps {
		if len(comp.Points) > 0 {
			count++
		}
	}
	return count
}

func compTrendMeta(state compTrendKey) string {
	if state.TrendErr != nil || state.Trend == nil {
		return ""
	}
	return strconv.Itoa(compTrendCount(state.Trend)) + compTrendMetaSuffix + clockShort()
}

func compTrendFirstValue(row data.TrendRow, metric string) float64 {
	if metric == data.TrendMetricPlace {
		return row.Top4
	}
	return row.Current
}

func compTrendFirstText(row data.TrendRow, metric string) string {
	value := compTrendFirstValue(row, metric)
	if value == 0 {
		return compTrendDeltaNone
	}
	return components.FormatPercent(&value, 1)
}

func compTrendPlacementText(row data.TrendRow) string {
	value := row.Placement
	if value == 0 {
		return compTrendDeltaNone
	}
	return components.FormatNumber(&value, 2)
}

func compTrendDeltaText(row data.TrendRow, metric string) string {
	if !row.HasDelta {
		return compTrendDeltaNone
	}
	value := row.Delta
	if metric == data.TrendMetricPlace {
		return components.FormatDelta(&value, 2)
	}
	return components.FormatDelta(&value, 1) + "%"
}

func compTrendDeltaColor(row data.TrendRow) s.Color {
	if !row.HasDelta || row.Delta == 0 {
		return s.Palette.TextMuted
	}
	if row.Delta > 0 {
		return app.Tokens.Up
	}
	return app.Tokens.Down
}

func compTrendToolbar(metric *ui.Signal[string]) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(12),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)).Children(func() {
		choice.Segments(compTrendMetricField, compTrendMetricLabels, metric)
	})
}

func compTrendCellStyle(ink s.Color) s.Attr {
	return s.Of(
		s.Width(compTrendValueWidth),
		s.NoShrink(true),
		s.TextAlign(s.End),
		s.FontSize(14),
		s.FontWeight(s.Semibold),
		s.TextColor(ink),
		s.SingleLine(true),
	)
}

func compTrendHeaderCell(label string) ui.Element {
	return ui.Text(label).Style(s.Of(
		s.Width(compTrendValueWidth),
		s.NoShrink(true),
		s.TextAlign(s.End),
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
		s.SingleLine(true),
	))
}

func compTrendHeaderRow(metric string) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(0, 16, 0, 16),
	)).Children(func() {
		ui.Row().Style(s.Of(s.Width(compTrendRankWidth), s.NoShrink(true)))
		ui.Row().Style(s.Of(s.Grow(1), s.MinWidth(0)))
		compTrendHeaderCell(compTrendFirstLabel(metric))
		compTrendHeaderCell(compTrendPlaceLabel)
		compTrendHeaderCell(compTrendDeltaLabel(metric))
	})
}

func compTrendRow(index int, row data.TrendRow, metric string, season *data.OfficialSeason, gameVersion string, a *app.App) ui.Element {
	comp := row.Comp
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(12, 16, 12, 16),
		s.Radius(14),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)).OnClick(func() {
		a.OpenComp(string(comp.CompID), gameVersion, comp.Name)
	}).Children(func() {
		ui.Text(strconv.Itoa(index + 1)).Style(s.Of(
			s.Width(compTrendRankWidth),
			s.NoShrink(true),
			s.FontSize(13),
			s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
		))
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(6))).Children(func() {
			ui.Text(comp.Name).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			components.CompTableCell(comp, season, 2)
		})
		ui.Text(compTrendFirstText(row, metric)).Style(compTrendCellStyle(s.Palette.Text))
		ui.Text(compTrendPlacementText(row)).Style(compTrendCellStyle(s.Palette.Text))
		ui.Text(compTrendDeltaText(row, metric)).Style(compTrendCellStyle(compTrendDeltaColor(row)))
	})
}

func compTrendList(rows []data.TrendRow, metric string, season *data.OfficialSeason, gameVersion string, a *app.App) ui.Element {
	return ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8), s.Padding(0, 24, 24, 24))).Children(func() {
			compTrendHeaderRow(metric)
			for index, row := range rows {
				compTrendRow(index, row, metric, season, gameVersion, a)
			}
		})
	})
}

func compTrendBody(current compTrendKey, a *app.App, reload func()) {
	ui.Show(func() bool { return current.TrendErr != nil }, func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 16, 24))).Children(func() {
			pageAlert(compTrendFailed, current.TrendErr, reload)
		})
	}, func() {
		if current.Trend == nil {
			components.LoadingCards(0)
			return
		}
		metric := compTrendMetricKey(current.Metric)
		rows := data.RankTrends(*current.Trend, metric)
		if len(rows) == 0 {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
				feedback.EmptyState("activity", compTrendEmpty, compTrendEmptyHint, "", nil)
			})
			return
		}
		compTrendList(rows, metric, current.Season, current.Trend.GameVersion, a)
	})
}

func CompTrendPage(a *app.App) ui.Element {
	metric := ui.NewSignal(compTrendMetricLabels[0])
	trend := newResource(func(ctx context.Context) (data.CompTrendsResult, error) {
		return data.FetchCompTrends(ctx, data.DefaultSetID, false)
	})
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.LoadOfficialSeason(ctx, false)
	})
	state := func() compTrendKey {
		return compTrendKey{
			Trend:    trend.loaded(),
			TrendErr: trend.failed(),
			Season:   deref(season.loaded()),
			Metric:   metric.Get(),
		}
	}
	return components.PageEnter(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true))).Children(func() {
			ui.DynamicOn(func() compTrendKey { return state() }, func(current compTrendKey) {
				components.PageHeader(components.Head{
					Title:    compTrendTitle,
					Subtitle: compTrendSubtitle(current),
					Eyebrow:  compTrendEyebrow,
					Meta:     compTrendMeta(current),
					Actions: func() {
						button.Ghost("刷新", trend.reload)
					},
				})
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 0, 24))).Children(func() {
				compTrendToolbar(metric)
			})
		})
		ui.DynamicOn(func() compTrendKey { return state() }, func(current compTrendKey) {
			compTrendBody(current, a, trend.reload)
		})
	})
}
