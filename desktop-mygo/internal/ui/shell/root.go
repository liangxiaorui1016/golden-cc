package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/pages"
)

type shellKey struct {
	Route    app.Route
	Platform app.Platform
}

func Root(a *app.App) func() {
	return func() {
		ui.Current().SetThemes(app.LightTheme(), app.DarkTheme())
		a.Bind()
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))).Children(func() {
			TitleBar(a)
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Stretch))).Children(func() {
				Sidebar(a)
				ui.Column().Style(s.Of(s.Grow(1), s.Height(s.Fill), s.Background(s.Palette.Background))).Children(func() {
					ui.DynamicOn(func() shellKey {
						return shellKey{Route: a.Route().Get(), Platform: a.Platform().Get()}
					}, func(key shellKey) {
						ui.Show(func() bool { return pages.PlatformPending(key.Platform, key.Route) }, func() {
							pages.PlatformPlaceholder(key.Route)
						}, func() {
							pages.Route(a, key.Route)
						})
					})
				})
			})
			components.EntityDialog(func() *data.OfficialSeason {
				return data.HydrateOfficialSeason()
			})
		})
	}
}
