package app

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type App struct {
	dark *ui.Signal[bool]
}

func New() *App {
	return &App{dark: ui.NewSignal(false)}
}

func (a *App) Dark() *ui.Signal[bool] {
	return a.dark
}

var page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(16), s.Padding(24))

func (a *App) View() {
	c := ui.Current()
	ui.Effect(func() {
		if a.dark.Get() {
			c.SetTheme(DarkTheme())
		} else {
			c.SetTheme(LightTheme())
		}
	})
	ui.Column().Style(page).Children(func() {
		typography.Title("金铲铲助手")
		typography.Caption(func() string {
			if a.dark.Get() {
				return "当前外观：深色"
			}
			return "当前外观：浅色"
		})
		ui.Row().Style(s.Justify(s.Center)).Children(func() {
			button.Solid("切换外观", func() {
				a.dark.Update(func(v bool) bool { return !v })
			})
		})
	})
}
