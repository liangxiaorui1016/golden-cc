package main

import (
	"log"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/shell"
)

func main() {
	a := app.New()
	a.SetAppearanceHook(func(dark bool) {
		if dark {
			mygo.Theme.SetSource(mygo.ThemeDark)
			return
		}
		mygo.Theme.SetSource(mygo.ThemeLight)
	})
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:          "金铲铲助手",
			Width:          1280,
			Height:         820,
			MinWidth:       1024,
			MinHeight:      680,
			StateKey:       "main",
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 40,
			Content:        ui.View(shell.Root(a)),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
