package pages

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

func Stats(a *app.App) ui.Element {
	title, eyebrow := statsMeta(a.Current().Kind)
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: title, Eyebrow: eyebrow})
		components.Placeholder()
	})
}

func statsMeta(kind app.StatsKind) (string, string) {
	switch kind {
	case app.StatsEquip:
		return "装备", "资料库 · 成装"
	case app.StatsHex:
		return "海克斯", "资料库 · 强化符文"
	case app.StatsTrait:
		return "羁绊", "资料库 · 羁绊"
	}
	return "英雄", "资料库 · 棋子"
}
