package pages

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	equipQuickTitle    = "装备速查"
	equipQuickEyebrow  = "工具"
	equipQuickLoadFail = "装备数据加载失败"
)

type equipQuickKey struct {
	Season *data.OfficialSeason
	Failed bool
}

func EquipQuick(a *app.App) ui.Element {
	picked := ui.NewSignal[*components.EquipCell](nil)
	tab := ui.NewSignal(components.EquipAllTab)
	query := ui.NewSignal("")
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	key := func() equipQuickKey {
		return equipQuickKey{Season: deref(season.loaded()), Failed: season.failed() != nil}
	}
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: equipQuickTitle, Eyebrow: equipQuickEyebrow})
		ui.DynamicOn(key, func(current equipQuickKey) {
			switch {
			case current.Failed:
				ui.Row().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 24, 16, 24))).Children(func() {
					pageAlert(equipQuickLoadFail, season.failed(), season.reload)
				})
			case current.Season == nil:
				components.LoadingCards(0)
			default:
				components.EquipQuickView(components.EquipQuickProps{
					Season: current.Season,
					Tab:    tab,
					Query:  query,
					Picked: picked,
				})
			}
		})
	})
}
