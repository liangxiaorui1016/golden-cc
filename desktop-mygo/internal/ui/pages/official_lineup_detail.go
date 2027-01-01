package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func OfficialLineupDetail(a *app.App) ui.Element {
	title := a.Current().Title
	if title == "" {
		title = "推荐阵容"
	}
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: title, Eyebrow: "推荐阵容"})
		components.Placeholder()
	})
}
