package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func Explorer(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{
			Title:    "数据检索",
			Eyebrow:  "按手牌反查阵容",
			Subtitle: "选择已有的英雄、装备、羁绊或海克斯，多个条件按「同时满足」匹配可用阵容。",
		})
		components.Placeholder()
	})
}
