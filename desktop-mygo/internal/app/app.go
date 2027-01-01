package app

import (
	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"
)

const appearanceKey = "appearance.dark"

type App struct {
	route        *ui.Signal[Route]
	nav          *ui.Signal[string]
	dark         *ui.Signal[bool]
	collapsed    *ui.Signal[bool]
	onAppearance func(dark bool)
}

func New() *App {
	var dark bool
	preferences.Get(appearanceKey, &dark)
	r := Route{Name: NavComps}
	return &App{
		route:     ui.NewSignal(r),
		nav:       ui.NewSignal(NavKey(r)),
		dark:      ui.NewSignal(dark),
		collapsed: ui.NewSignal(false),
	}
}

func (a *App) Route() *ui.Signal[Route] {
	return a.route
}

func (a *App) Nav() *ui.Signal[string] {
	return a.nav
}

func (a *App) Dark() *ui.Signal[bool] {
	return a.dark
}

func (a *App) Collapsed() *ui.Signal[bool] {
	return a.collapsed
}

func (a *App) ToggleSidebar() {
	a.collapsed.Update(func(v bool) bool { return !v })
}

func (a *App) Current() Route {
	return a.route.Peek()
}

func (a *App) ActiveNav() string {
	return NavKey(a.route.Peek())
}

func (a *App) Go(r Route) {
	a.route.Set(r)
	a.nav.Set(NavKey(r))
}

func (a *App) GoNav(key string) {
	a.Go(RouteForNav(key))
}

func (a *App) Home() {
	a.Go(Route{Name: NavHome})
}

func (a *App) Comps() {
	a.Go(Route{Name: NavComps})
}

func (a *App) OpenComp(compID, gameVersion, title string) {
	a.Go(Route{Name: NavComp, CompID: compID, GameVersion: gameVersion, Title: title})
}

func (a *App) Explorer() {
	a.Go(Route{Name: NavExplorer})
}

func (a *App) Official() {
	a.Go(Route{Name: NavOfficial})
}

func (a *App) OpenOfficial(lineupID, title string) {
	a.Go(Route{Name: NavOfficialDetail, LineupID: lineupID, Title: title})
}

func (a *App) OpenHexDetail(hexID, title string) {
	a.Go(Route{Name: NavHexDetail, HexID: hexID, Title: title})
}

func (a *App) News() {
	a.Go(Route{Name: NavNews})
}

func (a *App) OpenNews(docID, title string) {
	a.Go(Route{Name: NavNewsDetail, DocID: docID, Title: title})
}

func (a *App) Changes() {
	a.Go(Route{Name: NavChanges})
}

func (a *App) Favorites() {
	a.Go(Route{Name: NavFavorites})
}

func (a *App) Profile() {
	a.Go(Route{Name: NavProfile})
}

func (a *App) Stats(kind StatsKind) {
	a.Go(Route{Name: NavStats, Kind: kind})
}

func (a *App) AiSkills() {
	a.Go(Route{Name: NavAiSkills})
}

func (a *App) AiMcp() {
	a.Go(Route{Name: NavAiMcp})
}

func (a *App) About() {
	a.Go(Route{Name: NavAbout})
}

func (a *App) Settings() {
	a.Go(Route{Name: NavSettings})
}

func (a *App) EquipQuick() {
	a.Go(Route{Name: NavEquipQuick})
}

func (a *App) Overlay() {
	a.Go(Route{Name: NavOverlay})
}

func (a *App) SetAppearanceHook(fn func(dark bool)) {
	a.onAppearance = fn
}

func SavedDark() bool {
	var dark bool
	preferences.Get(appearanceKey, &dark)
	return dark
}

func (a *App) Bind() {
	ui.Effect(func() {
		key := a.nav.Get()
		if NavKey(a.route.Peek()) == key {
			return
		}
		a.route.Set(RouteForNav(key))
	})
	ui.Effect(func() {
		dark := a.dark.Get()
		preferences.Set(appearanceKey, dark)
		if a.onAppearance != nil {
			a.onAppearance(dark)
		}
	})
}
