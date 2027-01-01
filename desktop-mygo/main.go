package main

import (
	"log"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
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

func main() {
	components.SetTraitTierAssets(traitTierAssets())
	pages.SetMechanicArtAssets(mechanicAssets())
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
