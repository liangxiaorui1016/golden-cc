package main

import (
	"log"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
	"github.com/egoist/mygo/plugins/preferences"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/overlay"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/pages"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/shell"
)

type prefKV struct{}

func (prefKV) Get(key string) (string, bool) {
	var value string
	if !preferences.Get(key, &value) {
		return "", false
	}
	return value, true
}

func (prefKV) Set(key, value string) error {
	return preferences.Set(key, value)
}

func (prefKV) Delete(key string) error {
	return preferences.Delete(key)
}

func assetBytes(name string) []byte {
	raw, err := Assets.ReadFile(name)
	if err != nil {
		return nil
	}
	return raw
}

func traitTierAssets() components.TraitTierAssets {
	return components.TraitTierAssets{
		Bronze:    assetBytes("assets/trait-tier-bronze.png"),
		Silver:    assetBytes("assets/trait-tier-silver.png"),
		Gold:      assetBytes("assets/trait-tier-gold.png"),
		Prismatic: assetBytes("assets/trait-tier-prismatic.png"),
	}
}

func mechanicAssets() map[string][]byte {
	return map[string][]byte{
		"assets/mechanic-crest-book.png":    assetBytes("assets/mechanic-crest-book.png"),
		"assets/mechanic-greed-1.png":       assetBytes("assets/mechanic-greed-1.png"),
		"assets/mechanic-greed-2.png":       assetBytes("assets/mechanic-greed-2.png"),
		"assets/mechanic-key-piltover.png":  assetBytes("assets/mechanic-key-piltover.png"),
		"assets/mechanic-smolder.png":       assetBytes("assets/mechanic-smolder.png"),
		"assets/mechanic-unlock-ladder.png": assetBytes("assets/mechanic-unlock-ladder.png"),
		"assets/jcc-logo.png":               assetBytes("assets/jcc-logo.png"),
	}
}

const (
	appTitle       = "金铲铲助手"
	overlayTitle   = "悬浮窗"
	trayID         = "jcc-tray"
	hotkeyToggleID = "overlay-toggle"
	hotkeyNextID   = "overlay-next"
	hotkeyToggle   = "显示或隐藏悬浮窗"
	hotkeyNext     = "下一套阵容"
	trayShowMain   = "显示主窗口"
	trayQuit       = "退出"
)

var trayRef *mygo.Tray

func overlayArea() app.OverlayArea {
	display := mygo.Screen.PrimaryDisplay()
	area := display.WorkArea
	return app.OverlayArea{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height}
}

func hotkeyState(err error) app.OverlayHotkeyState {
	if err != nil {
		return app.OverlayHotkeyBusy
	}
	return app.OverlayHotkeyReady
}

func registerHotkeys(ov *app.OverlayState) {
	status := app.OverlayHotkeys{
		Toggle: hotkeyState(mygo.GlobalShortcut.RegisterWith(app.OverlayToggleKey, mygo.GlobalShortcutOptions{
			ID:          hotkeyToggleID,
			Description: hotkeyToggle,
		}, ov.Toggle)),
		Next: hotkeyState(mygo.GlobalShortcut.RegisterWith(app.OverlayNextKey, mygo.GlobalShortcutOptions{
			ID:          hotkeyNextID,
			Description: hotkeyNext,
		}, ov.NextComp)),
	}
	ov.SetHotkeys(status)
}

func makeTray(mainWin *mygo.Window) {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: trayShowMain, Click: func(item *mygo.MenuItem, win *mygo.Window) {
			mainWin.Show()
			mainWin.Focus()
		}},
		mygo.Separator(),
		{Label: trayQuit, Click: func(item *mygo.MenuItem, win *mygo.Window) {
			mygo.App.Quit()
		}},
	})
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      trayID,
		Icon:    assetBytes("assets/jcc-logo.png"),
		ToolTip: appTitle,
		Menu:    menu,
	})
	if err != nil {
		return
	}
	tray.OnClick(func() {
		mainWin.Show()
		mainWin.Focus()
	})
	trayRef = tray
}

func overlayView() {
	c := ui.Current()
	c.SetThemes(app.LightTheme(), app.DarkTheme())
	c.Root().Style(s.Background(s.Transparent))
	overlayui.View()
}

func main() {
	sound.SetEnabled(false)
	components.SetTraitTierAssets(traitTierAssets())
	pages.SetMechanicArtAssets(mechanicAssets())
	data.SetStorage(prefKV{})
	shell.SetLogoAsset(assetBytes("assets/jcc-logo.png"))
	overlayui.SetLogoAsset(assetBytes("assets/jcc-logo.png"))
	a := app.New()
	a.SetAiStore(app.NewAiStore(prefKV{}))
	a.Ai().StartScheduler()
	ov := app.Overlay()
	a.SetAppearanceHook(func(dark bool) {
		if dark {
			mygo.Theme.SetSource(mygo.ThemeDark)
			return
		}
		mygo.Theme.SetSource(mygo.ThemeLight)
	})
	mygo.App.WhenReady(func() {
		mainWin := mygo.NewWindow(mygo.WindowOptions{
			Title:          appTitle,
			Width:          1280,
			Height:         820,
			MinWidth:       1024,
			MinHeight:      680,
			StateKey:       "main",
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 40,
			Content:        ui.View(shell.Root(a)),
		})
		mainWin.OnClose(func(e *mygo.CloseEvent) {
			if !e.Quitting {
				mygo.App.Quit()
			}
		})
		overlayWin := mygo.NewWindow(mygo.WindowOptions{
			Title:         overlayTitle,
			Width:         app.OverlayStripWidth,
			Height:        app.OverlayBaseHeight,
			Frameless:     true,
			Transparent:   true,
			AlwaysOnTop:   true,
			DisableResize: true,
			SkipTaskbar:   true,
			Hidden:        true,
			Content:       ui.View(overlayView),
		})
		ov.SetArea(overlayArea)
		ov.AttachWindow(overlayWin)
		makeTray(mainWin)
		registerHotkeys(ov)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
