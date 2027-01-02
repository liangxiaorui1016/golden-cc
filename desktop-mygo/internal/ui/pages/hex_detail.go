package pages

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	hexDetailFailed  = "海克斯详情加载失败"
	hexDetailBack    = "返回推荐阵容"
	hexDetailNoun    = "海克斯 "
	hexDetailDefault = "海克斯详情"
)

type hexDetailKey struct {
	Season    *data.OfficialSeason
	Rows      *[]data.HexStatsRow
	SeasonErr error
	StatsErr  error
}

func hexDetailName(hexID string, title string, season *data.OfficialSeason) string {
	entry := data.HexEntry(season, hexID, title)
	if name := entry.Name(); name != "" {
		return name
	}
	if title != "" {
		return title
	}
	if hexID != "" {
		return hexDetailNoun + hexID
	}
	return hexDetailDefault
}

func hexDetailTarget(hexID string, title string, current hexDetailKey) components.StatsDetailTarget {
	if current.Rows != nil {
		for _, row := range *current.Rows {
			if string(row.HexID) == hexID {
				return components.StatsDetailFromHex(row)
			}
		}
		label := hexDetailName(hexID, title, current.Season)
		for _, row := range *current.Rows {
			if row.Name == label {
				return components.StatsDetailFromHex(row)
			}
		}
	}
	entry := data.HexEntry(current.Season, hexID, title)
	icon := entry.Icon()
	if icon == "" {
		icon = entry.Picture()
	}
	return components.StatsDetailTarget{
		Kind:     data.StatsHex,
		Name:     hexDetailName(hexID, title, current.Season),
		Icon:     icon,
		EntityID: hexID,
	}
}

func hexDetailBody(hexID string, title string, current hexDetailKey, reload func(), a *app.App) {
	if current.SeasonErr != nil && current.StatsErr != nil {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(16, 24, 0, 24))).Children(func() {
			pageAlert(hexDetailFailed, current.SeasonErr, reload)
		})
		return
	}
	components.StatsDetail(components.StatsDetailProps{
		Target:    hexDetailTarget(hexID, title, current),
		Season:    current.Season,
		OnBack:    a.Official,
		BackLabel: hexDetailBack,
		HexInfoID: hexID,
	})
}

func HexDetail(a *app.App) ui.Element {
	route := a.Current()
	hexID := route.HexID
	title := route.Title
	seasonRes := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	statsRes := newResource(func(ctx context.Context) ([]data.HexStatsRow, error) {
		return data.PlatformHexStats(ctx, data.PlatformQuery{})
	})
	state := func() hexDetailKey {
		return hexDetailKey{
			Season:    deref(seasonRes.loaded()),
			Rows:      statsRes.loaded(),
			SeasonErr: seasonRes.failed(),
			StatsErr:  statsRes.failed(),
		}
	}
	retry := func() {
		seasonRes.reload()
		statsRes.reload()
	}
	return components.PageEnter(func() {
		ui.DynamicOn(state, func(current hexDetailKey) {
			hexDetailBody(hexID, title, current, retry, a)
		})
	})
}
