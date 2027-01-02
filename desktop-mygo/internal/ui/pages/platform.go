package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	pendingEyebrow = app.PlatformLabelTft
	pendingText    = "云顶之弈的数据还在接入，先切回金铲铲之战查看"
	regionTft      = "云顶之弈"
	regionJcc      = "金铲铲国服"
	hexLabelTft    = "强化符文"
	hexLabelJcc    = "海克斯"
	compMissingTft = "云顶数据里查不到这套阵容，可能阵容已下线或链接已过期"
)

func platformTft() bool {
	return data.CurrentPlatform() == data.PlatformTft
}

func platformRegion() string {
	if platformTft() {
		return regionTft
	}
	return regionJcc
}

func platformRegionVersion() string {
	return platformRegion() + " · 当前版本"
}

func platformHexLabel() string {
	if platformTft() {
		return hexLabelTft
	}
	return hexLabelJcc
}

func platformRank(rank data.PlatformCompRankResult) data.CompRankResult {
	comps := make([]data.CompSummary, 0, len(rank.Comps))
	for _, comp := range rank.Comps {
		comps = append(comps, comp.CompSummary)
	}
	return data.CompRankResult{SetID: rank.SetID, GameVersion: rank.GameVersion, Comps: comps}
}

func platformLocal(r app.Route) bool {
	switch r.Name {
	case app.NavSettings, app.NavAbout, app.NavFavorites, app.NavAiSkills, app.NavAiSkill, app.NavAiMcp:
		return true
	}
	return false
}

func platformWired(r app.Route) bool {
	switch r.Name {
	case app.NavHome, app.NavComps, app.NavComp, app.NavExplorer, app.NavTrend,
		app.NavOfficial, app.NavOfficialDetail, app.NavNews, app.NavNewsDetail,
		app.NavStats, app.NavHexDetail, app.NavEquipQuick, app.NavOverlay:
		return true
	}
	return false
}

func PlatformPending(p app.Platform, r app.Route) bool {
	if p != app.PlatformTft {
		return false
	}
	return !platformLocal(r) && !platformWired(r)
}

func PlatformPlaceholder(r app.Route) ui.Element {
	title := r.Title
	if title == "" {
		title = app.NavLabel(app.NavKey(r))
	}
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: title, Eyebrow: pendingEyebrow})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 24, 24))).Children(func() {
				components.EmptyHint(components.EmptyHintProps{Text: pendingText})
			})
		})
	})
}
