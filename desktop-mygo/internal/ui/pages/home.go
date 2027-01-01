package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func Home(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: "总览", Eyebrow: "金铲铲国服 · 当前版本"})
		components.Placeholder()
	})
}
