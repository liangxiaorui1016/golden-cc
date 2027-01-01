package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func AiSkills(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{
			Title:    "AI Skills",
			Eyebrow:  "AI · 技能",
			Subtitle: "点一下卡片，把提示词复制给 AI。",
		})
		components.Placeholder()
	})
}
