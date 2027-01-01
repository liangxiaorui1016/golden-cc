package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func Settings(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: "设置", Eyebrow: "更多"})
		components.Placeholder()
	})
}
