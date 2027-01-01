package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func CompDetail(a *app.App) ui.Element {
	title := a.Current().Title
	if title == "" {
		title = "阵容详情"
	}
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: title, Eyebrow: "阵容排行"})
		components.Placeholder()
	})
}
