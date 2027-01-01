package main

import (
	"log"
	"strconv"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/pages"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/shell"
)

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
	ov := app.Overlay()
	ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent), s.Padding(18))).Children(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(s.Palette.Surface),
			s.Radius(16),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Gap(8),
			s.Padding(14),
		)).Children(func() {
			ui.Row().DragWindow().Style(s.Of(
				s.Width(s.Fill),
				s.Height(28),
				s.Align(s.Center),
				s.Gap(8),
			)).Children(func() {
				ui.Text(overlayTitle).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				ui.Text(func() string { return overlayPlaceholderStatus(ov) }).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			})
		})
	})
}

func overlayPlaceholderStatus(ov *app.OverlayState) string {
	total := ov.Count().Get()
	position := ov.Current() + 1
	if total > 0 && position > total {
		position = total
	}
	return strconv.Itoa(position) + " / " + strconv.Itoa(total)
}

func main() {
	components.SetTraitTierAssets(traitTierAssets())
	pages.SetMechanicArtAssets(mechanicAssets())
	a := app.New()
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
