package shell

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

const (
	SidebarWidth     float32 = 208
	SidebarWidthShut float32 = 56
)

func Sidebar(a *app.App) {
	ui.Show(func() bool { return !a.Collapsed().Get() }, func() {
		ui.Column().Style(s.Of(
			s.Width(SidebarWidth),
			s.Height(s.Fill),
			s.NoShrink(true),
			s.Background(app.Tokens.Sidebar.Background),
		)).Children(func() {
			ui.Sidebar(a.Nav(), sections(a)).Style(s.Grow(1), s.Shrink(1), s.Background(app.Tokens.Sidebar.Background))
			ui.Show(func() bool { return app.NavEntryVisible(app.ProfileNav, a.Platform().Get()) }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(app.Tokens.Sidebar.Border))
				footer(a)
			})
		})
	})
}

func sections(a *app.App) func() {
	return func() {
		for _, g := range app.NavGroups {
			group := g
			ui.Show(func() bool { return app.NavGroupVisible(group, a.Platform().Get()) }, func() {
				ui.SidebarSection(group.Title, nil, func() {
					for _, e := range group.Entries {
						entry := e
						ui.Show(func() bool { return app.NavEntryVisible(entry, a.Platform().Get()) }, func() {
							ui.SidebarItem(entry.ID, icon.Must(entry.Icon), entry.Label)
						})
					}
				})
			})
		}
	}
}

func footer(a *app.App) {
	e := app.ProfileNav
	ui.Sidebar(a.Nav(), func() {
		ui.SidebarItem(e.ID, icon.Must(e.Icon), e.Label)
	}).Style(s.NoShrink(true), s.Background(app.Tokens.Sidebar.Background))
}
