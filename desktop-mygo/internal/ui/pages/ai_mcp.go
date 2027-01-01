package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func AiMcp(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: "MCP", Eyebrow: "AI · 工具"})
		components.Placeholder()
	})
}
