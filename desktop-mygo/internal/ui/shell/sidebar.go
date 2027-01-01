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
			ui.Sidebar(a.Nav(), sections).Style(s.Grow(1), s.Shrink(1), s.Background(app.Tokens.Sidebar.Background))
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(app.Tokens.Sidebar.Border))
			footer(a)
		})
	})
}

func sections() {
	for _, g := range app.NavGroups {
		ui.SidebarSection(g.Title, nil, func() {
			for _, e := range g.Entries {
				ui.SidebarItem(e.ID, icon.Must(e.Icon), e.Label)
			}
		})
	}
}

func footer(a *app.App) {
	e := app.ProfileNav
	ui.Sidebar(a.Nav(), func() {
		ui.SidebarItem(e.ID, icon.Must(e.Icon), e.Label)
	}).Style(s.NoShrink(true), s.Background(app.Tokens.Sidebar.Background))
}
