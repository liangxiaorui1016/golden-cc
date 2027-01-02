package pages

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/button"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	favoritesTitle        = "我的收藏"
	favoritesEyebrow      = "本地保存 · 跨次启动保留"
	favoritesCompsTitle   = "收藏的阵容"
	favoritesOfficialName = "收藏的推荐阵容"
	favoritesGoComps      = "去阵容排行"
	favoritesGoOfficial   = "去推荐阵容"
	favoritesView         = "查看"
	favoritesRemove       = "取消收藏"
	favoritesOfficialKind = "推荐阵容"
	favoritesEmptyComps   = "还没有收藏阵容。打开阵容详情，点右上角「收藏」即可保存。"
	favoritesEmptyLineups = "还没有收藏推荐阵容。在推荐阵容详情页点「收藏」即可保存。"
	favoritesCountPre     = "已收藏 "
	favoritesCountTail    = " 套阵容"
	favoritesMetaGap      = " · "
	favoritesAvgPre       = "均排 "
	favoritesTop4Pre      = "前四 "
	favoritesGamesTail    = " 场"
	favoritesTierSize     = 30
	favoritesRowRadius    = 10
)

func favoritesVisibleComps(items []app.FavoriteComp) []app.FavoriteComp {
	out := make([]app.FavoriteComp, 0, len(items))
	for _, item := range items {
		if data.CompShortCount(item.SampleCount) {
			continue
		}
		out = append(out, item)
	}
	return out
}

func favoritesOf(list *app.FavoriteList) app.FavoriteList {
	if list == nil {
		return app.FavoriteList{Comps: []app.FavoriteComp{}, Official: []app.FavoriteOfficial{}}
	}
	filtered := *list
	filtered.Comps = favoritesVisibleComps(list.Comps)
	return filtered
}

func favoritesCountText(list app.FavoriteList) string {
	return favoritesCountPre + strconv.Itoa(list.Count()) + favoritesCountTail
}

func favoritesCompMeta(item app.FavoriteComp) string {
	return favoritesAvgPre + components.FormatNumber(item.AvgPlacement) +
		favoritesMetaGap + favoritesTop4Pre + components.FormatPercent(item.Top4Rate) +
		favoritesMetaGap + components.FormatCompact(item.SampleCount) + favoritesGamesTail
}

func favoritesRow(children func()) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(10, 12),
		s.Radius(favoritesRowRadius),
		s.Background(s.Palette.Background),
	)).Children(children)
}

func favoritesCompRow(item app.FavoriteComp, store *app.FavoriteStore, a *app.App) ui.Element {
	return favoritesRow(func() {
		components.TierBadge(components.TierBadgeProps{Tier: item.Tier, Size: favoritesTierSize})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(item.Name).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Text(favoritesCompMeta(item)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
		button.Outline(favoritesView, func() {
			a.OpenComp(item.CompID, item.GameVersion, item.Name)
		}).Label(favoritesView + "收藏阵容" + item.Name)
		button.Ghost(favoritesRemove, func() {
			store.RemoveComp(item.CompID)
		}).Label(favoritesRemove + item.Name)
	})
}

func favoritesOfficialRow(item app.FavoriteOfficial, store *app.FavoriteStore, a *app.App) ui.Element {
	return favoritesRow(func() {
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(item.Name).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Text(favoritesOfficialKind).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		})
		button.Outline(favoritesView, func() {
			a.OpenOfficial(item.LineupID, item.Name)
		}).Label(favoritesView + "收藏推荐阵容" + item.Name)
		button.Ghost(favoritesRemove, func() {
			store.RemoveOfficial(item.LineupID)
		}).Label(favoritesRemove + item.Name)
	})
}

func favoritesCompsPanel(list app.FavoriteList, store *app.FavoriteStore, a *app.App) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Width(s.Fill), s.Gap(12), s.Padding(16)},
		Children: func() {
			components.SectionHeader(components.SectionHeaderProps{
				Title:  favoritesCompsTitle,
				Action: func() { button.Ghost(favoritesGoComps, a.Comps) },
			})
			if len(list.Comps) == 0 {
				components.EmptyHint(components.EmptyHintProps{Text: favoritesEmptyComps})
				return
			}
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				for _, item := range list.Comps {
					favoritesCompRow(item, store, a)
				}
			})
		},
	})
}

func favoritesOfficialPanel(list app.FavoriteList, store *app.FavoriteStore, a *app.App) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Width(s.Fill), s.Gap(12), s.Padding(16)},
		Children: func() {
			components.SectionHeader(components.SectionHeaderProps{
				Title:  favoritesOfficialName,
				Action: func() { button.Ghost(favoritesGoOfficial, a.Official) },
			})
			if len(list.Official) == 0 {
				components.EmptyHint(components.EmptyHintProps{Text: favoritesEmptyLineups})
				return
			}
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				for _, item := range list.Official {
					favoritesOfficialRow(item, store, a)
				}
			})
		},
	})
}

func Favorites(a *app.App) ui.Element {
	store := app.Favorites()
	return components.PageEnter(func() {
		ui.DynamicOn(func() *app.FavoriteList { return store.Signal().Get() }, func(current *app.FavoriteList) {
			list := favoritesOf(current)
			components.PageHeader(components.Head{
				Title:    favoritesTitle,
				Eyebrow:  favoritesEyebrow,
				Subtitle: favoritesCountText(list),
			})
			ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
				ui.Column().Style(s.Of(
					s.Width(s.Fill),
					s.Gap(20),
					s.Padding(4, 24, 24, 24),
				)).Children(func() {
					favoritesCompsPanel(list, store, a)
					favoritesOfficialPanel(list, store, a)
				})
			})
		})
	})
}
