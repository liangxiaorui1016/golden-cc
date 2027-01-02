package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	officialTitle      = "推荐阵容"
	officialRefresh    = "刷新"
	officialSearchHint = "搜索阵容名或阵容码…"
	officialSearchName = "搜索推荐阵容"
	officialClear      = "清空搜索"
	officialWaiting    = "正在读取阵容…"
	officialUnit       = " 套阵容"
	officialHeroUnit   = " 名英雄"
	officialNoUnits    = "站位数据待补充"
	officialLikePrefix = "赞 "
	officialNoCode     = "无阵容码"
	officialFailText   = "推荐阵容加载失败"
	officialEmpty      = "没有匹配的阵容"
	officialEmptyHint  = "换一个关键词，或清空搜索框。"
	officialUpdatedAt  = "更新于 "
	officialCardHeroes = 10
	officialCardSize   = 38
)

type officialHeaderKey struct {
	Waiting bool
	Count   int
}

type officialListKey struct {
	Lineups *data.LineupResult
	Err     error
	Season  *data.OfficialSeason
	Query   string
}

func officialLineupMatches(lineup data.OfficialLineup, needle string) bool {
	if needle == "" {
		return true
	}
	if strings.Contains(strings.ToLower(lineup.Name), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(lineup.ShareCode), needle) {
		return true
	}
	return platformTft() && strings.Contains(strings.ToLower(lineup.Author), needle)
}

func officialLineupRows(lineups []data.OfficialLineup, query string) []data.OfficialLineup {
	needle := strings.ToLower(strings.TrimSpace(query))
	out := make([]data.OfficialLineup, 0, len(lineups))
	for _, lineup := range lineups {
		if !officialLineupMatches(lineup, needle) {
			continue
		}
		out = append(out, lineup)
	}
	return out
}

func officialSubtitle(key officialHeaderKey) string {
	if key.Waiting {
		return officialWaiting
	}
	return strconv.Itoa(key.Count) + officialUnit
}

func officialMeta(key officialHeaderKey) string {
	if key.Waiting {
		return ""
	}
	return officialUpdatedAt + clockShort()
}

func officialLineupMeta(lineup data.OfficialLineup, total int) []string {
	tft := platformTft()
	parts := make([]string, 0, 4)
	if stamp := components.TimeShort(lineup.RelTime); stamp != "—" || !tft {
		parts = append(parts, stamp)
	}
	if tft && lineup.Author != "" {
		parts = append(parts, lineup.Author)
	}
	like := lineup.Like.Float()
	if !tft || like > 0 {
		parts = append(parts, officialLikePrefix+components.FormatInt(&like))
	}
	if total > 0 {
		parts = append(parts, strconv.Itoa(total)+officialHeroUnit)
	} else if !tft {
		parts = append(parts, officialNoUnits)
	}
	return parts
}

func officialLineupChip(lineup data.OfficialLineup) string {
	if lineup.ShareCode != "" {
		return lineup.ShareCode
	}
	if platformTft() && lineup.Quality != "" {
		return lineup.Quality
	}
	return officialNoCode
}

func officialLineupCard(lineup data.OfficialLineup, season *data.OfficialSeason, onOpen func()) ui.Element {
	units := components.BoardUnitsFromOfficial(components.LineupMainUnits(lineup), season)
	total := len(units)
	if len(units) > officialCardHeroes {
		units = units[:officialCardHeroes]
	}
	code := officialLineupChip(lineup)
	parts := officialLineupMeta(lineup, total)
	return ui.Column().Style(s.Of(
		s.MinWidth(420),
		s.Grow(1),
		s.Gap(12),
		s.Padding(16),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.BorderColor(app.Tokens.Gold.Alpha(0.5)), s.Background(s.Palette.SurfaceHover)),
	)).Label("查看" + lineup.Name).OnClick(onOpen).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Start), s.Gap(12))).Children(func() {
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(4))).Children(func() {
				ui.Text(lineup.Name).Style(s.Of(
					s.FontSize(16),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				ui.Row().Style(s.Of(s.Wrap(true), s.Align(s.Center), s.Gap(8))).Children(func() {
					for index, part := range parts {
						if index > 0 {
							ui.Text("·").Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
						}
						ui.Text(part).Style(s.Of(
							s.FontSize(12),
							s.TextColor(s.Palette.TextMuted),
						))
					}
				})
			})
			ui.Box().Style(s.Of(
				s.NoShrink(true),
				s.Padding(4, 10),
				s.Radius(8),
				s.Background(s.Palette.Background),
			)).Children(func() {
				ui.Text(code).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			})
		})
		if len(units) > 0 {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Align(s.End), s.Gap(6))).Children(func() {
				for _, unit := range units {
					hero := unit
					components.EntityHover(components.EntityHoverProps{
						Season: season,
						Entity: components.EntityRef{
							Kind:    components.EntityHero,
							ID:      hero.ID,
							Name:    hero.Name,
							Picture: hero.Picture,
							Price:   hero.Price,
						},
						Trigger: func() {
							components.HeroPortrait(components.HeroPortraitProps{
								Name:    hero.Name,
								Picture: hero.Picture,
								Price:   hero.Price,
								Items:   hero.Items,
								Size:    officialCardSize,
							})
						},
					})
				}
			})
		}
	})
}

func officialLineupsBody(current officialListKey, a *app.App, reload func(), clear func()) {
	ui.Show(func() bool { return current.Err != nil }, func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 16, 24))).Children(func() {
			pageAlert(officialFailText, current.Err, reload)
		})
	}, func() {
		if current.Lineups == nil {
			components.LoadingCards(0)
			return
		}
		rows := officialLineupRows(current.Lineups.Items, current.Query)
		if len(rows) == 0 {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Grow(1),
				s.Align(s.Center),
				s.Justify(s.Center),
			)).Children(func() {
				feedback.EmptyState("search", officialEmpty, officialEmptyHint, officialClear, clear)
			})
			return
		}
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Padding(0, 24, 24, 24))).Children(func() {
				for _, lineup := range rows {
					item := lineup
					officialLineupCard(item, current.Season, func() {
						a.OpenOfficial(string(item.ID), item.Name)
					})
				}
			})
		})
	})
}

func OfficialLineups(a *app.App) ui.Element {
	query := ui.NewSignal("")
	lineups := newResource(func(ctx context.Context) (data.LineupResult, error) {
		return data.PlatformOfficialLineups(ctx, "")
	})
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	headerKey := func() officialHeaderKey {
		loaded := lineups.loaded()
		if loaded == nil {
			return officialHeaderKey{Waiting: true}
		}
		return officialHeaderKey{Count: len(loaded.Items)}
	}
	listKey := func() officialListKey {
		return officialListKey{
			Lineups: lineups.loaded(),
			Err:     lineups.failed(),
			Season:  deref(season.loaded()),
			Query:   query.Get(),
		}
	}
	clear := func() { query.Set("") }
	return components.PageEnter(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true))).Children(func() {
			ui.DynamicOn(headerKey, func(current officialHeaderKey) {
				components.PageHeader(components.Head{
					Title:    officialTitle,
					Eyebrow:  platformRegion(),
					Subtitle: officialSubtitle(current),
					Meta:     officialMeta(current),
					Actions: func() {
						button.Ghost(officialRefresh, lineups.reload)
					},
				})
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 0, 24))).Children(func() {
				ui.Box().Style(s.Of(s.MinWidth(192), s.Grow(1))).Children(func() {
					ui.SearchField(query).Placeholder(officialSearchHint).Label(officialSearchName)
				})
			})
		})
		ui.DynamicOn(listKey, func(current officialListKey) {
			officialLineupsBody(current, a, lineups.reload, clear)
		})
	})
}
