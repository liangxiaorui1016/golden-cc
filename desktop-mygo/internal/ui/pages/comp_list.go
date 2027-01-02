package pages

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	compTierAll     = "全部梯队"
	compTierNone    = "未定级阵容"
	compTierSuffix  = " 级阵容"
	compViewCard    = "卡片"
	compViewTable   = "表格"
	compTierField   = "梯队筛选"
	compSortField   = "排序方式"
	compViewField   = "视图切换"
	compSearchHint  = "搜索阵容、英雄或羁绊…"
	compListEmpty   = "没有匹配的阵容"
	compListHint    = "换一个关键词或清除筛选条件再看看。"
	compListClear   = "清除筛选"
	compTierSearch  = "搜索梯队"
	compTierEmpty   = "没有匹配的梯队"
	compSortSearch  = "搜索排序"
	compSortEmpty   = "没有匹配的排序"
	compListWaiting = "正在读取阵容…"
	compSearchField = "搜索阵容"
)

var compSortLabels = []string{
	"平均排名（低→高）",
	"前四率（高→低）",
	"登顶率（高→低）",
	"出场率（高→低）",
	"场次（高→低）",
}

var compSortKeys = []string{"avgPlacement", "top4Rate", "topRate", "pickRate", "sampleCount"}

var compViewLabels = []string{compViewCard, compViewTable}

func compSortKey(label string) string {
	for index, name := range compSortLabels {
		if name == label {
			return compSortKeys[index]
		}
	}
	return compSortKeys[0]
}

func compTierValue(label string) string {
	switch label {
	case compTierAll:
		return "all"
	case compTierNone:
		return ""
	}
	return strings.TrimSuffix(label, compTierSuffix)
}

func compTierLabel(value string) string {
	if value == "" {
		return compTierNone
	}
	return value + compTierSuffix
}

func compTierLabels(comps []data.CompSummary) []string {
	seen := map[string]bool{}
	hasNone := false
	for _, comp := range comps {
		value := strings.ToUpper(strings.TrimSpace(comp.Tier))
		if value == "" {
			hasNone = true
			continue
		}
		seen[value] = true
	}
	tiers := make([]string, 0, len(seen))
	for value := range seen {
		tiers = append(tiers, value)
	}
	sort.SliceStable(tiers, func(i, j int) bool {
		return tierRankValue(tiers[i]) < tierRankValue(tiers[j])
	})
	labels := make([]string, 0, len(tiers)+2)
	labels = append(labels, compTierAll)
	for _, tier := range tiers {
		labels = append(labels, compTierLabel(tier))
	}
	if hasNone {
		labels = append(labels, compTierNone)
	}
	return labels
}

func compSortValue(comp data.CompSummary, key string) float64 {
	switch key {
	case "top4Rate":
		return numberOr(comp.Top4Rate, -1)
	case "topRate":
		return numberOr(comp.TopRate, -1)
	case "pickRate":
		return numberOr(comp.PickRate, -1)
	case "sampleCount":
		return numberOr(comp.SampleCount, -1)
	}
	return numberOr(comp.AvgPlacement, 99)
}

func compMatches(comp data.CompSummary, query string) bool {
	if strings.Contains(strings.ToLower(comp.Name), query) {
		return true
	}
	for _, hero := range comp.Heroes {
		if strings.Contains(strings.ToLower(hero.HeroName), query) {
			return true
		}
	}
	for _, trait := range comp.Traits {
		if strings.Contains(strings.ToLower(trait.Name), query) {
			return true
		}
	}
	return false
}

func compListRows(comps []data.CompSummary, query string, tier string, sortKey string) []data.CompSummary {
	key := compSortKey(sortKey)
	tierValue := compTierValue(tier)
	needle := strings.ToLower(strings.TrimSpace(query))
	out := make([]data.CompSummary, 0, len(comps))
	for _, comp := range comps {
		if !data.CompEnoughSamples(comp) {
			continue
		}
		if tierValue != "all" && strings.ToUpper(strings.TrimSpace(comp.Tier)) != tierValue {
			continue
		}
		if needle != "" && !compMatches(comp, needle) {
			continue
		}
		out = append(out, comp)
	}
	sort.SliceStable(out, func(i, j int) bool {
		left := compSortValue(out[i], key)
		right := compSortValue(out[j], key)
		if left == right {
			return out[i].Name < out[j].Name
		}
		if key == "avgPlacement" {
			return left < right
		}
		return left > right
	})
	return out
}

type compListKey struct {
	Rank    *data.CompRankResult
	RankErr error
	Season  *data.OfficialSeason
	Query   string
	Tier    string
	Sort    string
	View    string
}

func compListSubtitle(state compListKey) string {
	if state.RankErr != nil || state.Rank == nil {
		return compListWaiting
	}
	return strconv.Itoa(len(data.CompVisible(state.Rank.Comps))) + " 套阵容"
}

func compListMeta(state compListKey) string {
	if state.RankErr != nil || state.Rank == nil {
		return ""
	}
	return "更新于 " + clockShort()
}

func compListToolbar(query *ui.Signal[string], tier *ui.Signal[string], sortLabel *ui.Signal[string], view *ui.Signal[string], tierOpen *ui.Signal[bool], sortOpen *ui.Signal[bool], options func() []string) ui.Element {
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
		ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(192))).Children(func() {
			ui.SearchField(query).Placeholder(compSearchHint).Label(compSearchField)
		})
		ui.DynamicOn(func() string { return strings.Join(options(), "\n") }, func(joined string) {
			overlay.SelectMenu(compTierField, strings.Split(joined, "\n"), tier, tierOpen, overlay.SelectMenuOptions{
				Placeholder: compTierAll,
				Search:      compTierSearch,
				Empty:       compTierEmpty,
			})
		})
		overlay.SelectMenu(compSortField, compSortLabels, sortLabel, sortOpen, overlay.SelectMenuOptions{
			Placeholder: compSortLabels[0],
			Search:      compSortSearch,
			Empty:       compSortEmpty,
		})
		choice.Segments(compViewField, compViewLabels, view)
	})
}

func compListCards(rows []data.CompSummary, season *data.OfficialSeason, a *app.App, gameVersion string) ui.Element {
	return ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Gap(16),
			s.Padding(0, 24, 24, 24),
		)).Children(func() {
			for _, comp := range rows {
				item := comp
				components.CompCard(components.CompCardProps{
					Comp:   item,
					Season: season,
					OnOpen: func() { a.OpenComp(string(item.CompID), gameVersion, item.Name) },
				})
			}
		})
	})
}

func compTableCellAlign(col int) s.Alignment {
	if col < 0 || col >= len(components.CompTableColumns) {
		return s.Start
	}
	return components.CompTableColumns[col].Align
}

func compListTableCell(comp data.CompSummary, season *data.OfficialSeason, col int, open func()) ui.Element {
	return ui.Row().Style(s.Of(
		s.Grow(1),
		s.Height(s.Fill),
		s.Justify(compTableCellAlign(col)),
		s.Cursor(s.CursorPointer),
	)).OnClick(open).Children(func() {
		components.CompTableCell(comp, season, col)
	})
}

func compListTable(rows []data.CompSummary, season *data.OfficialSeason, a *app.App, gameVersion string) ui.Element {
	open := func(comp data.CompSummary) {
		a.OpenComp(string(comp.CompID), gameVersion, comp.Name)
	}
	return ui.Box().Style(s.Of(
		s.Grow(1),
		s.MinHeight(0),
		s.MinWidth(0),
		s.Position(s.Relative),
		s.Overflow(s.Clip),
		s.Padding(0, 24, 24, 24),
		s.Radius(16),
	)).Children(func() {
		table := ui.Table(rows, func(comp data.CompSummary) string { return string(comp.CompID) }, components.CompTableColumns,
			func(comp data.CompSummary, col int) {
				item := comp
				compListTableCell(item, season, col, func() { open(item) })
			})
		table.Rows.RowStyle(s.Of(
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		))
		table.Label("阵容梯队表").RowHeight(components.CompTableRowHeight).OnActivate(open)
	})
}

func CompList(a *app.App) ui.Element {
	query := ui.NewSignal("")
	tier := ui.NewSignal(compTierAll)
	sortLabel := ui.NewSignal(compSortLabels[0])
	view := ui.NewSignal(compViewCard)
	tierOpen := ui.NewSignal(false)
	sortOpen := ui.NewSignal(false)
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
	state := func() compListKey {
		return compListKey{
			Rank:    rank.loaded(),
			RankErr: rank.failed(),
			Season:  deref(season.loaded()),
			Query:   query.Get(),
			Tier:    tier.Get(),
			Sort:    sortLabel.Get(),
			View:    view.Get(),
		}
	}
	options := func() []string {
		if loaded := rank.loaded(); loaded != nil {
			return compTierLabels(data.CompVisible(loaded.Comps))
		}
		return []string{compTierAll}
	}
	clearFilters := func() {
		query.Set("")
		tier.Set(compTierAll)
	}
	return components.PageEnter(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true))).Children(func() {
			ui.DynamicOn(func() compListKey { return state() }, func(current compListKey) {
				components.PageHeader(components.Head{
					Title:    "阵容排行",
					Subtitle: compListSubtitle(current),
					Eyebrow:  platformRegionVersion(),
					Meta:     compListMeta(current),
					Actions: func() {
						button.Ghost("刷新", rank.reload)
					},
				})
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 0, 24))).Children(func() {
				compListToolbar(query, tier, sortLabel, view, tierOpen, sortOpen, options)
			})
		})
		ui.DynamicOn(func() compListKey { return state() }, func(current compListKey) {
			compListBody(current, a, rank.reload, clearFilters)
		})
	})
}

func compListBody(current compListKey, a *app.App, reload func(), clearFilters func()) {
	ui.Show(func() bool { return current.RankErr != nil }, func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 16, 24))).Children(func() {
			pageAlert("阵容排行加载失败", current.RankErr, reload)
		})
	}, func() {
		switch {
		case current.Rank == nil:
			components.LoadingCards(0)
		default:
			rows := compListRows(current.Rank.Comps, current.Query, current.Tier, current.Sort)
			if len(rows) == 0 {
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
					feedback.EmptyState("search", compListEmpty, compListHint, compListClear, clearFilters)
				})
				return
			}
			if current.View == compViewTable {
				compListTable(rows, current.Season, a, current.Rank.GameVersion)
				return
			}
			compListCards(rows, current.Season, a, current.Rank.GameVersion)
		}
	})
}
