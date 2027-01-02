package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/pages"
)

func Root(a *app.App) func() {
	return func() {
		ui.Current().SetThemes(app.LightTheme(), app.DarkTheme())
		a.Bind()
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))).Children(func() {
			TitleBar(a)
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Stretch))).Children(func() {
				Sidebar(a)
				ui.Column().Style(s.Of(s.Grow(1), s.Height(s.Fill), s.Background(s.Palette.Background))).Children(func() {
					ui.DynamicOn(a.Route().Get, func(r app.Route) {
						ui.Show(func() bool { return pages.PlatformPending(a.Platform().Get(), r) }, func() {
							pages.PlatformPlaceholder(r)
						}, func() {
							pages.Route(a, r)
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
