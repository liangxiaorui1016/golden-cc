package pages

import (
	"context"
	"strconv"
	"sync/atomic"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/egoist/mygo/plugins/preferences"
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
	compTrendSubtitleText = "近 3 天对比前 3 天"
	compTrendMetaSuffix   = " 套阵容 · 更新于 "
	compTrendWaiting      = "正在读取趋势…"
	compTrendEmpty        = "暂无趋势数据"
	compTrendEmptyHint    = "换一个指标或稍后再看看。"
	compTrendFailed       = "阵容趋势加载失败"
	compTrendRankWidth    = 28
	compTrendValueWidth   = 88
	compTrendRowGap       = 16
	compTrendRowPadV      = 16
	compTrendRowPadH      = 16
	compTrendRowBorder    = 1
	compTrendHeadPadH     = compTrendRowPadH + compTrendRowBorder
	compTrendNameGap      = 8
	compTrendHeroLimit    = 6
	compTrendHeroWidth    = 64
	compTrendHeroSize     = 46
	compTrendHeroGap      = 6
	compTrendGearSize     = 20
	compTrendGearGap      = 4
	compTrendGearInnerGap = 2
	compTrendDeltaNone    = "—"
	compTrendPickUnit     = "/8"
	compTrendMetricPref   = "view.trend.metric"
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

func compTrendSavedMetric() string {
	var saved string
	preferences.Get(compTrendMetricPref, &saved)
	switch saved {
	case data.TrendMetricTop4, data.TrendMetricPick, data.TrendMetricPlace:
		return saved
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
	return len(data.PlatformRankTrends(data.CurrentPlatform(), *res, data.TrendMetricTop4))
}

func compTrendMeta(state compTrendKey) string {
	if state.TrendErr != nil || state.Trend == nil {
		return ""
	}
	return strconv.Itoa(compTrendCount(state.Trend)) + compTrendMetaSuffix + clockShort()
}

func compTrendFirstValue(row data.TrendRow, metric string) float64 {
	if metric == data.TrendMetricPick {
		return row.Pick
	}
	return row.Top4
}

func compTrendPickText(value float64) string {
	if value == 0 {
		return compTrendDeltaNone
	}
	if platformTft() {
		return components.FormatPercent(&value, 1)
	}
	return components.FormatNumber(&value, 2) + compTrendPickUnit
}

func compTrendFirstText(row data.TrendRow, metric string) string {
	value := compTrendFirstValue(row, metric)
	if value == 0 {
		return compTrendDeltaNone
	}
	if metric == data.TrendMetricPick {
		return compTrendPickText(value)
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
	if metric == data.TrendMetricPick {
		if platformTft() {
			return components.FormatDelta(&value, 1) + "%"
		}
		return components.FormatDelta(&value, 2)
	}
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
		s.FontSize(14),
		s.FontWeight(s.Semibold),
		s.TextColor(ink),
		s.FontFeatures("tnum"),
		s.SingleLine(true),
	)
}

func compTrendHeaderCell(label string) ui.Element {
	return ui.Text(label).Style(s.Of(
		s.Width(compTrendValueWidth),
		s.NoShrink(true),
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
		s.Gap(compTrendRowGap),
		s.Padding(0, compTrendHeadPadH, 0, compTrendHeadPadH),
	)).Children(func() {
		ui.Row().Style(s.Of(s.Width(compTrendRankWidth), s.NoShrink(true)))
		ui.Row().Style(s.Of(s.Grow(1), s.MinWidth(0)))
		compTrendHeaderCell(compTrendFirstLabel(metric))
		compTrendHeaderCell(compTrendPlaceLabel)
		compTrendHeaderCell(compTrendDeltaLabel(metric))
	})
}

func compTrendHeroEntity(hero data.HeroRef) components.EntityRef {
	return components.EntityRef{
		Kind:  components.EntityHero,
		ID:    string(hero.HeroID),
		Name:  hero.HeroName,
		Price: int(hero.Price.Float()),
	}
}

func compTrendHeroKey(hero data.HeroRef) string {
	return string(hero.ID)
}

func compTrendHeroes(comp data.CompSummary, season *data.OfficialSeason) ui.Element {
	view := components.BuildCompView(comp)
	heroes := view.SortedHeroes
	if len(heroes) > compTrendHeroLimit {
		heroes = heroes[:compTrendHeroLimit]
	}
	return ui.Row().Style(s.Of(s.Wrap(true), s.Align(s.Start), s.Gap(compTrendHeroGap))).Children(func() {
		ui.For(heroes, compTrendHeroKey, func(hero data.HeroRef) {
			ui.Column().Style(s.Of(
				s.Width(compTrendHeroWidth),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Gap(compTrendGearGap),
			)).Children(func() {
				components.EntityHover(components.EntityHoverProps{
					Season: season,
					Entity: compTrendHeroEntity(hero),
					Trigger: func() {
						components.HeroPortrait(components.HeroPortraitProps{
							Name:    hero.HeroName,
							Picture: components.CompHeroPicture(hero, season),
							Price:   int(hero.Price.Float()),
							Star:    int(hero.HeroStarNum.Float()),
							Size:    compTrendHeroSize,
						})
					},
				})
				gears := components.HeroGears(hero, view.GearMap, season)
				if len(gears) == 0 {
					return
				}
				ui.Row().Style(s.Of(
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(compTrendGearInnerGap),
				)).Children(func() {
					for index, gear := range gears {
						if index >= 3 {
							break
						}
						components.ItemIcon(components.IconProps{
							Name:    gear.Name,
							Picture: gear.Src,
							Size:    compTrendGearSize,
						})
					}
				})
			})
		})
	})
}

func compTrendRow(index int, row data.TrendRow, metric string, season *data.OfficialSeason, gameVersion string, a *app.App) ui.Element {
	comp := row.Comp
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(compTrendRowGap),
		s.Padding(compTrendRowPadV, compTrendRowPadH, compTrendRowPadV, compTrendRowPadH),
		s.Radius(14),
		s.BorderWidth(compTrendRowBorder),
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
			s.FontFeatures("tnum"),
			s.SingleLine(true),
		))
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(compTrendNameGap))).Children(func() {
			ui.Text(comp.Name).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			compTrendHeroes(comp, season)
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
		rows := data.PlatformRankTrends(data.CurrentPlatform(), *current.Trend, metric)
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
	metric := ui.NewSignal(compTrendMetricName(compTrendSavedMetric()))
	ui.Effect(func() {
		preferences.Set(compTrendMetricPref, compTrendMetricKey(metric.Get()))
	})
	var force atomic.Bool
	trend := newResource(func(ctx context.Context) (data.CompTrendsResult, error) {
		return data.PlatformCompTrends(ctx, data.PlatformQuery{Force: force.Swap(false)})
	})
	refresh := func() {
		force.Store(true)
		trend.reload()
	}
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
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
					Eyebrow:  platformRegionVersion(),
					Meta:     compTrendMeta(current),
					Actions: func() {
						button.Ghost("刷新", refresh)
					},
				})
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 0, 24))).Children(func() {
				compTrendToolbar(metric)
			})
		})
		ui.DynamicOn(func() compTrendKey { return state() }, func(current compTrendKey) {
			compTrendBody(current, a, refresh)
		})
	})
}
