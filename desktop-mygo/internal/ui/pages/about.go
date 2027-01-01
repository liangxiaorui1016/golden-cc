package pages

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	aboutAppName      = "金铲铲助手"
	aboutVersion      = "0.1.0"
	aboutPlatform     = "Windows 桌面 · 简体中文"
	aboutDesc         = "金铲铲之战（国服）的数据查询工具，只读公开数据，不修改游戏。"
	aboutLang         = "简体中文"
	aboutLogoPath     = "assets/jcc-logo.png"
	aboutLogoSize     = 48
	aboutVersionLabel = "版本"
	aboutLangLabel    = "界面语言"
)

func aboutLogo(size float32) ui.Element {
	if bitmap := mechanicBitmap(aboutLogoPath); bitmap != nil {
		return ui.Box().Style(s.Of(
			s.Width(size),
			s.Height(size),
			s.NoShrink(true),
			s.Radius(12),
			s.Overflow(s.Clip),
		)).Children(func() {
			ui.Image(bitmap).Fit(ui.Cover).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
		})
	}
	return components.GameIcon(components.IconProps{Name: aboutAppName, Size: size})
}

func About(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{
			Title:    "关于",
			Eyebrow:  "更多",
			Subtitle: aboutAppName + " v" + aboutVersion,
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(16),
				s.Padding(0, 24, 24, 24),
			)).Children(func() {
				components.Panel(components.PanelProps{
					Extra: []s.Attr{s.Gap(16), s.Padding(20)},
					Children: func() {
						ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(12))).Children(func() {
							aboutLogo(aboutLogoSize)
							ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
								ui.Text(aboutAppName).Style(s.Of(
									s.FontSize(18),
									s.FontWeight(s.Semibold),
									s.TextColor(s.Palette.Text),
									s.SingleLine(true),
								))
								ui.Text(aboutPlatform).Style(s.Of(
									s.FontSize(14),
									s.TextColor(s.Palette.TextMuted),
									s.SingleLine(true),
								))
							})
						})
						ui.Text(aboutDesc).Style(s.Of(
							s.FontSize(14),
							s.LineHeight(1.7),
							s.TextColor(s.Palette.TextMuted),
						))
					},
				})
				components.StatStrip(components.StatStripProps{Items: []components.StatStripItem{
					{Label: aboutVersionLabel, Value: aboutVersion},
					{Label: aboutLangLabel, Value: aboutLang},
				}})
			})
		})
	})
}
