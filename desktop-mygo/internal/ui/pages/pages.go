package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func Route(a *app.App, r app.Route) ui.Element {
	switch r.Name {
	case app.NavHome:
		return Home(a)
	case app.NavComp:
		return CompDetail(a)
	case app.NavTrend:
		return CompTrendPage(a)
	case app.NavExplorer:
		return Explorer(a)
	case app.NavOfficial:
		return OfficialLineups(a)
	case app.NavOfficialDetail:
		return OfficialLineupDetail(a)
	case app.NavHexDetail:
		return HexDetail(a)
	case app.NavNews:
		return NewsList(a)
	case app.NavNewsDetail:
		return NewsDetail(a)
	case app.NavChanges:
		return ChangesPage(a)
	case app.NavFavorites:
		return Favorites(a)
	case app.NavProfile:
		return Profile(a)
	case app.NavStats:
		return Stats(a)
	case app.NavAiSkills:
		return AiSkills(a)
	case app.NavAiSkill:
		return AiSkillPage(a)
	case app.NavAiMcp:
		return AiMcp(a)
	case app.NavAbout:
		return About(a)
	case app.NavSettings:
		return Settings(a)
	case app.NavEquipQuick:
		return EquipQuick(a)
	case app.NavOverlay:
		return Overlay(a)
	}
	return CompList(a)
}
