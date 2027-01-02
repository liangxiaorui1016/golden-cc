package pages

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	homeTopLimit   = 5
	homeCompTop    = 4
	homeBannerHero = 4
	homeNewsTop    = 4
)

var newsEventWords = []string{"活动", "福利", "商城", "登录", "庆典", "开启"}

type resource[T any] struct {
	value   *ui.Signal[*T]
	failure *ui.Signal[error]
	pending *ui.Signal[bool]
	fetch   func(ctx context.Context) (T, error)
}

func newResource[T any](fetch func(ctx context.Context) (T, error)) *resource[T] {
	r := &resource[T]{
		value:   ui.NewSignal[*T](nil),
		failure: ui.NewSignal[error](nil),
		pending: ui.NewSignal(false),
		fetch:   fetch,
	}
	r.reload()
	return r
}

func (r *resource[T]) reload() {
	host := ui.Current()
	fetch := r.fetch
	r.pending.Set(true)
	go func() {
		value, err := fetch(context.Background())
		host.Post(func() {
			r.pending.Set(false)
			if err != nil {
				r.failure.Set(err)
				return
			}
			r.failure.Set(nil)
			r.value.Set(&value)
		})
	}()
}

func (r *resource[T]) loaded() *T {
	return r.value.Get()
}

func (r *resource[T]) failed() error {
	return r.failure.Get()
}

func (r *resource[T]) refreshing() bool {
	return r.pending.Get()
}

func deref[T any](value **T) *T {
	if value == nil {
		return nil
	}
	return *value
}

func clockShort() string {
	return ui.Current().Now().Format("15:04")
}

func pageAlert(title string, err error, retry func()) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		feedback.Alert(feedback.ToneDanger, title, components.ErrorText(err))
		ui.Row().Style(s.Of(s.Align(s.Center))).Children(func() {
			button.Outline("重试", retry)
		})
	})
}

func tierRankValue(tier string) int {
	switch strings.ToUpper(strings.TrimSpace(tier)) {
	case "S":
		return 0
	case "A":
		return 1
	case "B":
		return 2
	case "C":
		return 3
	case "D":
		return 4
	case "":
		return 10
	}
	return 9
}

func numberOr(value data.Number, fallback float64) float64 {
	if !value.Valid {
		return fallback
	}
	return value.Value
}

type homeStats struct {
	hero  []data.HeroStatsRow
	equip []data.EquipStatsRow
	hex   []data.HexStatsRow
	trait []data.TraitStatsRow
}

func fetchHomeStats(ctx context.Context) (homeStats, error) {
	var out homeStats
	query := data.PlatformQuery{}
	hero, err := data.PlatformHeroStats(ctx, query)
	if err != nil {
		return out, err
	}
	equip, err := data.PlatformEquipStats(ctx, query)
	if err != nil {
		return out, err
	}
	hexes, err := data.PlatformHexStats(ctx, query)
	if err != nil && !platformTft() {
		return out, err
	}
	traits, err := data.PlatformTraitStats(ctx, query)
	if err != nil {
		return out, err
	}
	out.hero = hero
	out.equip = equip
	out.hex = hexes
	out.trait = traits
	return out, nil
}

type homeTopRow struct {
	Key     string
	Kind    data.StatsKind
	ID      string
	Name    string
	Picture string
	Price   int
	Top4    *float64
	Play    *float64
}

func homeEntity(row homeTopRow) components.EntityRef {
	kind := components.EntityEquip
	switch row.Kind {
	case data.StatsHero:
		kind = components.EntityHero
	case data.StatsHex:
		kind = components.EntityHex
	case data.StatsTrait:
		kind = components.EntityTrait
	}
	return components.EntityRef{Kind: kind, ID: row.ID, Name: row.Name, Picture: row.Picture, Price: row.Price}
}

func homeRowIcon(row homeTopRow) ui.Element {
	switch row.Kind {
	case data.StatsHero:
		return components.HeroPortrait(components.HeroPortraitProps{
			Name:    row.Name,
			Picture: row.Picture,
			Price:   row.Price,
			Size:    30,
		})
	case data.StatsTrait:
		return components.TraitIcon(components.IconProps{Name: row.Name, Picture: row.Picture, Size: 30})
	}
	return components.GameIcon(components.IconProps{Name: row.Name, Picture: row.Picture, Size: 30})
}

func homeKindRows(kind data.StatsKind, stats homeStats) []homeTopRow {
	var out []homeTopRow
	switch kind {
	case data.StatsHero:
		for i := range stats.hero {
			row := stats.hero[i]
			out = append(out, homeTopRow{
				Key:     "hero-" + string(row.HeroID),
				Kind:    kind,
				ID:      string(row.HeroID),
				Name:    row.Name,
				Picture: row.Picture,
				Price:   int(row.Price.Float()),
				Top4:    row.Top4Rate.Ptr(),
				Play:    row.PlayRate.Ptr(),
			})
		}
	case data.StatsEquip:
		for i := range stats.equip {
			row := stats.equip[i]
			out = append(out, homeTopRow{
				Key:     "equip-" + string(row.EquipID),
				Kind:    kind,
				ID:      string(row.EquipID),
				Name:    row.Name,
				Picture: row.Picture,
				Top4:    row.Top4Rate.Ptr(),
				Play:    row.PlayRate.Ptr(),
			})
		}
	case data.StatsHex:
		for i := range stats.hex {
			row := stats.hex[i]
			out = append(out, homeTopRow{
				Key:     "hex-" + string(row.HexID),
				Kind:    kind,
				ID:      string(row.HexID),
				Name:    row.Name,
				Picture: row.Icon,
				Top4:    row.Top4Rate.Ptr(),
				Play:    row.PlayRate.Ptr(),
			})
		}
	default:
		for i := range stats.trait {
			row := stats.trait[i]
			out = append(out, homeTopRow{
				Key:     "trait-" + string(row.TraitID),
				Kind:    kind,
				ID:      string(row.TraitID),
				Name:    row.Name,
				Picture: row.Picture,
				Top4:    row.Top4Rate.Ptr(),
				Play:    row.PlayRate.Ptr(),
			})
		}
	}
	return out
}

func homeTopRows(kind data.StatsKind, stats homeStats) []homeTopRow {
	rows := homeKindRows(kind, stats)
	sort.SliceStable(rows, func(i, j int) bool {
		return playRateOf(rows[i]) > playRateOf(rows[j])
	})
	seen := map[string]bool{}
	out := make([]homeTopRow, 0, homeTopLimit)
	for _, row := range rows {
		if row.Name == "" || seen[row.Name] {
			continue
		}
		seen[row.Name] = true
		out = append(out, row)
		if len(out) >= homeTopLimit {
			break
		}
	}
	return out
}

func playRateOf(row homeTopRow) float64 {
	if row.Play == nil {
		return -1
	}
	return *row.Play
}

func homeTopPanel(title string, kind data.StatsKind, stats homeStats, accent s.Color, season *data.OfficialSeason, onMore func()) ui.Element {
	rows := homeTopRows(kind, stats)
	return ui.Column().Style(s.Of(
		s.MinWidth(250),
		s.Grow(1),
		s.Gap(8),
		s.Padding(16),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)).Children(func() {
		components.SectionHeader(components.SectionHeaderProps{
			Title:  title,
			Accent: accent,
			Action: func() { button.Ghost("全部", onMore) },
		})
		if len(rows) == 0 {
			ui.Text("暂无数据").Style(s.Of(
				s.Width(s.Fill),
				s.TextAlign(s.Center),
				s.Padding(16, 0),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
			return
		}
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(4))).Children(func() {
			ui.Row().Style(s.Of(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Gap(8),
				s.PaddingBottom(4),
				s.BorderWidth(s.Pad(0, 0, 1, 0)),
				s.BorderColor(s.Palette.Border),
			)).Children(func() {
				ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(0)))
				ui.Text("前四率").Style(s.Of(
					s.Width(64),
					s.NoShrink(true),
					s.TextAlign(s.End),
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				))
				ui.Text("出场率").Style(s.Of(
					s.Width(56),
					s.NoShrink(true),
					s.TextAlign(s.End),
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				))
			})
			for index, row := range rows {
				homeTopRowView(index, row, season)
			}
		})
	})
}

func homeTopRowView(index int, row homeTopRow, season *data.OfficialSeason) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Height(40),
		s.Align(s.Center),
		s.Gap(8),
	)).Children(func() {
		ui.Text(strconv.Itoa(index + 1)).Style(s.Of(
			s.Width(16),
			s.NoShrink(true),
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
		))
		components.EntityHover(components.EntityHoverProps{
			Season:  season,
			Entity:  homeEntity(row),
			Trigger: func() { homeRowIcon(row) },
		})
		ui.Text(row.Name).Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.FontSize(14),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		ui.Text(components.FormatPercent(row.Top4)).Style(s.Of(
			s.Width(64),
			s.NoShrink(true),
			s.TextAlign(s.End),
			s.FontSize(14),
			s.TextColor(s.Palette.Text),
		))
		ui.Text(components.FormatPlayRate(row.Play)).Style(s.Of(
			s.Width(56),
			s.NoShrink(true),
			s.TextAlign(s.End),
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

type homeQuickTileProps struct {
	Icon  string
	Title string
	Tone  s.Color
	Badge string
	OnTap func()
}

func homeFavoriteBadge(list *app.FavoriteList) string {
	count := favoritesOf(list).Count()
	if count <= 0 {
		return ""
	}
	return strconv.Itoa(count) + " 套"
}

func homeQuickTile(props homeQuickTileProps) ui.Element {
	return ui.Row().Style(s.Of(
		s.MinWidth(210),
		s.Grow(1),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(12),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)).Label("打开" + props.Title).OnClick(func() {
		if props.OnTap != nil {
			props.OnTap()
		}
	}).Children(func() {
		ui.Box().Style(s.Of(
			s.Width(40),
			s.Height(40),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(12),
			s.Background(props.Tone.Alpha(0.1)),
		)).Children(func() {
			ui.Icon(icon.Must(props.Icon)).Style(s.Of(
				s.Width(20),
				s.Height(20),
				s.TextColor(props.Tone),
			))
		})
		ui.Row().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6))).Children(func() {
			ui.Text(props.Title).Style(s.Of(
				s.NoShrink(true),
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			))
			if props.Badge != "" {
				display.Badge(props.Badge, display.BadgeOptions{Variant: display.BadgeNeutral})
			}
		})
		ui.Icon(icon.Must("chevron-right")).Style(s.Of(
			s.Width(16),
			s.Height(16),
			s.NoShrink(true),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func homeTopComps(comps []data.CompSummary) []data.CompSummary {
	sorted := data.CompVisible(comps)
	sort.SliceStable(sorted, func(i, j int) bool {
		left, right := sorted[i], sorted[j]
		if lt, rt := tierRankValue(left.Tier), tierRankValue(right.Tier); lt != rt {
			return lt < rt
		}
		return numberOr(left.AvgPlacement, 99) < numberOr(right.AvgPlacement, 99)
	})
	if len(sorted) > homeCompTop {
		sorted = sorted[:homeCompTop]
	}
	return sorted
}

func homeCountText(value int, unit string) string {
	if value <= 0 {
		return "—"
	}
	return strconv.Itoa(value) + " " + unit
}

func homeHeroChip(label string, value string) ui.Element {
	return ui.Row().Style(s.Of(
		s.Align(s.Baseline),
		s.Gap(6),
		s.Padding(4, 12),
		s.Radius(999),
		s.Background(app.Tokens.Hero.Foreground.Alpha(0.1)),
	)).Children(func() {
		ui.Text(label).Style(s.Of(s.FontSize(12), s.TextColor(app.Tokens.Hero.Muted)))
		ui.Text(value).Style(s.Of(
			s.FontSize(12),
			s.FontWeight(s.Semibold),
			s.TextColor(app.Tokens.Hero.Foreground),
		))
	})
}

type homeState struct {
	Rank     *data.CompRankResult
	RankErr  error
	Stats    *homeStats
	StatsErr error
	News     *data.OfficialNewsResult
	NewsErr  error
	Season   *data.OfficialSeason
}

func homeStateOf(rank *resource[data.CompRankResult], season *resource[*data.OfficialSeason], stats *resource[homeStats], news *resource[data.OfficialNewsResult]) homeState {
	return homeState{
		Rank:     rank.loaded(),
		RankErr:  rank.failed(),
		Stats:    stats.loaded(),
		StatsErr: stats.failed(),
		News:     news.loaded(),
		NewsErr:  news.failed(),
		Season:   deref(season.loaded()),
	}
}

func homeMeta(state homeState) string {
	if state.Rank == nil && state.Stats == nil && state.News == nil {
		return ""
	}
	return "更新于 " + clockShort()
}

func homeSeasonName(season *data.OfficialSeason) string {
	if season == nil || season.SeasonName == "" {
		return "当前赛季"
	}
	return season.SeasonName
}

func homeHeroButton(label string, onTap func()) ui.Element {
	return ui.Row().Style(s.Of(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(6),
		s.Padding(6, 12),
		s.Radius(10),
		s.Background(s.Palette.SurfaceHover),
		s.Hover(s.Background(s.Palette.SurfacePressed)),
	)).Label(label).OnClick(onTap).Children(func() {
		ui.Text(label).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(14),
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			s.TextColor(s.Palette.Text),
		))
	})
}

func homeBanner(state homeState, onComps func()) ui.Element {
	topName := "正在读取强势阵容"
	heroes := []data.HeroRef(nil)
	compCount := 0
	if state.Rank != nil {
		compCount = len(data.CompVisible(state.Rank.Comps))
		if top := homeTopComps(state.Rank.Comps); len(top) > 0 {
			topName = top[0].Name
			heroes = components.BuildCompView(top[0]).SortedHeroes
			if len(heroes) > homeBannerHero {
				heroes = heroes[:homeBannerHero]
			}
		}
	}
	heroCount, equipCount := 0, 0
	if state.Stats != nil {
		heroCount = len(state.Stats.hero)
		equipCount = len(state.Stats.equip)
	}
	return ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(app.Tokens.Hero.Border),
		ui.GradientFill(ui.LinearGradient{
			From:  app.Tokens.Hero.From,
			To:    app.Tokens.Hero.To,
			Angle: 135,
		}),
	)).Children(func() {
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Align(s.Center),
			s.Gap(20),
			s.Padding(24),
		)).Children(func() {
			ui.Column().Style(s.Of(s.MinWidth(280), s.Grow(1), s.Gap(6))).Children(func() {
				ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
					ui.Text("赛季概览").Style(s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(app.Tokens.Hero.Muted)))
					ui.Box().Style(s.Of(
						s.Padding(2, 8),
						s.Radius(999),
						s.Background(app.Tokens.Hero.Accent.Alpha(0.2)),
					)).Children(func() {
						ui.Text("当前版本").Style(s.Of(
							s.FontSize(12),
							s.FontWeight(s.Semibold),
							s.TextColor(app.Tokens.Hero.Accent),
						))
					})
				})
				ui.Text(homeSeasonName(state.Season)).Style(s.Of(
					s.FontSize(24),
					s.FontWeight(s.Semibold),
					s.TextColor(app.Tokens.Hero.Foreground),
					s.SingleLine(true),
				))
				ui.Text(platformRegion() + " · " + topName).Style(s.Of(
					s.FontSize(14),
					s.TextColor(app.Tokens.Hero.Muted),
					s.SingleLine(true),
				))
				ui.Row().Style(s.Of(s.Wrap(true), s.Gap(8), s.PaddingTop(4))).Children(func() {
					homeHeroChip("阵容", homeCountText(compCount, "套"))
					homeHeroChip("英雄", homeCountText(heroCount, "位"))
					homeHeroChip("装备", homeCountText(equipCount, "件"))
				})
			})
			ui.Row().Style(s.Of(s.Wrap(true), s.Align(s.Center), s.Gap(20))).Children(func() {
				if len(heroes) > 0 {
					ui.Row().Style(s.Of(s.Align(s.End), s.Gap(6))).Children(func() {
						ui.For(heroes, func(hero data.HeroRef) string { return string(hero.ID) }, func(hero data.HeroRef) {
							components.EntityHover(components.EntityHoverProps{
								Season: state.Season,
								Entity: components.EntityRef{
									Kind:    components.EntityHero,
									ID:      string(hero.HeroID),
									Name:    hero.HeroName,
									Picture: components.CompHeroPicture(hero, state.Season),
									Price:   int(hero.Price.Float()),
								},
								Trigger: func() {
									components.HeroPortrait(components.HeroPortraitProps{
										Name:    hero.HeroName,
										Picture: components.CompHeroPicture(hero, state.Season),
										Price:   int(hero.Price.Float()),
										Star:    int(hero.HeroStarNum.Float()),
										Size:    58,
									})
								},
							})
						})
					})
				}
				homeHeroButton("查看强势阵容", onComps)
			})
		})
	})
}

func homeNewsVersion(title string) string {
	runes := []rune(title)
	for i := 0; i < len(runes); i++ {
		if runes[i] < '0' || runes[i] > '9' {
			continue
		}
		if i > 0 && runes[i-1] >= '0' && runes[i-1] <= '9' {
			continue
		}
		j := i + 1
		for j < len(runes) && runes[j] >= '0' && runes[j] <= '9' {
			j++
		}
		if j >= len(runes) || runes[j] != '.' {
			continue
		}
		j++
		digits := 0
		for j < len(runes) && runes[j] >= '0' && runes[j] <= '9' {
			j++
			digits++
		}
		if digits == 0 {
			continue
		}
		if j < len(runes) && runes[j] >= 'a' && runes[j] <= 'z' {
			j++
		}
		return string(runes[i:j])
	}
	return ""
}

func homeNewsBadge(title string) string {
	if homeNewsVersion(title) != "" || (strings.Contains(title, "版本") && strings.Contains(title, "更新")) {
		if version := homeNewsVersion(title); version != "" {
			return "版本更新 " + version
		}
		return "版本更新"
	}
	if strings.Contains(title, "修复") {
		return "问题修复"
	}
	for _, word := range newsEventWords {
		if strings.Contains(title, word) {
			return "活动"
		}
	}
	return "公告"
}

func Home(a *app.App) ui.Element {
	rank := newResource(func(ctx context.Context) (data.CompRankResult, error) {
		result, err := data.PlatformCompRank(ctx, data.PlatformQuery{})
		if err != nil {
			return data.CompRankResult{}, err
		}
		return platformRank(result), nil
	})
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	stats := newResource(fetchHomeStats)
	news := newResource(func(ctx context.Context) (data.OfficialNewsResult, error) {
		return data.PlatformNews(ctx, "", 0, homeNewsTop)
	})
	state := func() homeState { return homeStateOf(rank, season, stats, news) }
	return components.PageEnter(func() {
		ui.DynamicOn(func() string { return homeMeta(state()) }, func(meta string) {
			components.PageHeader(components.Head{
				Title:   "总览",
				Eyebrow: platformRegionVersion(),
				Meta:    meta,
				Actions: func() {
					button.Ghost("刷新全部", func() {
						rank.reload()
						season.reload()
						stats.reload()
						news.reload()
					})
				},
			})
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.DynamicOn(state, func(current homeState) {
				ui.Column().Style(s.Of(
					s.Width(s.Fill),
					s.Gap(24),
					s.Padding(16, 24, 24, 24),
				)).Children(func() {
					homeBanner(current, a.Comps)
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(8))).Children(func() {
						homeQuickTile(homeQuickTileProps{Icon: "search", Title: "数据检索", Tone: app.Tokens.Chart[0], OnTap: a.Explorer})
						homeQuickTile(homeQuickTileProps{Icon: "archive", Title: "推荐阵容", Tone: app.Tokens.Chart[1], OnTap: a.Official})
						homeQuickTile(homeQuickTileProps{Icon: "info", Title: "公告", Tone: app.Tokens.Gold, OnTap: a.News})
						ui.DynamicOn(func() string { return homeFavoriteBadge(app.Favorites().Signal().Get()) }, func(badge string) {
							homeQuickTile(homeQuickTileProps{Icon: "check", Title: "我的收藏", Tone: app.Tokens.Chart[2], Badge: badge, OnTap: a.Favorites})
						})
					})
					homeCompsSection(current, a, rank.reload)
					homeStatsSection(current, a, stats.reload)
					homeNewsSection(current, a, news.reload)
				})
			})
		})
	})
}

func homeCompsSection(state homeState, a *app.App, reload func()) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
		components.SectionHeader(components.SectionHeaderProps{
			Title:  "当前版本强势阵容",
			Action: func() { button.Ghost("查看全部", a.Comps) },
		})
		switch {
		case state.RankErr != nil:
			pageAlert("阵容数据加载失败", state.RankErr, reload)
		case state.Rank == nil:
			components.LoadingCards(0)
		default:
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16))).Children(func() {
				for _, comp := range homeTopComps(state.Rank.Comps) {
					item := comp
					components.CompCard(components.CompCardProps{
						Comp:   item,
						Season: state.Season,
						OnOpen: func() { a.OpenComp(string(item.CompID), state.Rank.GameVersion, item.Name) },
					})
				}
			})
		}
	})
}

func homeStatsSection(state homeState, a *app.App, reload func()) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "资料榜单"})
		switch {
		case state.StatsErr != nil:
			pageAlert("资料榜单加载失败", state.StatsErr, reload)
		case state.Stats == nil:
			components.LoadingCards(0)
		default:
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16))).Children(func() {
				homeTopPanel("英雄", data.StatsHero, *state.Stats, app.Tokens.Chart[0], state.Season, func() { a.Stats(app.StatsHero) })
				homeTopPanel("装备", data.StatsEquip, *state.Stats, app.Tokens.Chart[3], state.Season, func() { a.Stats(app.StatsEquip) })
				homeTopPanel("海克斯", data.StatsHex, *state.Stats, app.Tokens.Chart[2], state.Season, func() { a.Stats(app.StatsHex) })
				homeTopPanel("羁绊", data.StatsTrait, *state.Stats, app.Tokens.Chart[1], state.Season, func() { a.Stats(app.StatsTrait) })
			})
		}
	})
}

func homeNewsSection(state homeState, a *app.App, reload func()) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
		components.SectionHeader(components.SectionHeaderProps{
			Title:  "最新公告",
			Action: func() { button.Ghost("全部公告", a.News) },
		})
		switch {
		case state.NewsErr != nil:
			pageAlert("公告加载失败", state.NewsErr, reload)
		case state.News == nil:
			components.LoadingCards(0)
		default:
			items := state.News.Items
			if len(items) > homeNewsTop {
				items = items[:homeNewsTop]
			}
			components.Panel(components.PanelProps{Extra: []s.Attr{s.Gap(4), s.Padding(8)}, Children: func() {
				if len(items) == 0 {
					ui.Text("暂无公告").Style(s.Of(
						s.Padding(12, 8),
						s.FontSize(14),
						s.TextColor(s.Palette.TextMuted),
					))
					return
				}
				ui.For(items, func(item data.OfficialNewsItem) string { return item.ID }, func(item data.OfficialNewsItem) {
					homeNewsRow(item, a)
				})
			}})
		}
	})
}

func homeNewsRow(item data.OfficialNewsItem, a *app.App) {
	stamp := item.PublishTime
	if stamp == "" {
		stamp = item.Created
	}
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(8),
		s.Radius(10),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)).Label("查看公告" + item.Title).OnClick(func() {
		a.OpenNews(item.ID, item.Title)
	}).Children(func() {
		ui.Text(components.DateShort(stamp)).Style(s.Of(
			s.Width(80),
			s.NoShrink(true),
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
		))
		display.Badge(homeNewsBadge(item.Title), display.BadgeOptions{Variant: display.BadgeNeutral})
		ui.Text(item.Title).Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.FontSize(14),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		ui.Icon(icon.Must("chevron-right")).Style(s.Of(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}
