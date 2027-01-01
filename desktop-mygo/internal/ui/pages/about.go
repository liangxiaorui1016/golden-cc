package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func About(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: "关于", Eyebrow: "更多", Subtitle: "金铲铲助手 v0.1.0"})
		components.Placeholder()
	})
}
