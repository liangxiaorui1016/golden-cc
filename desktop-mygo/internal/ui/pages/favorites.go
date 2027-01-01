package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func Favorites(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: "我的收藏", Eyebrow: "本地保存 · 跨次启动保留"})
		components.Placeholder()
	})
}
