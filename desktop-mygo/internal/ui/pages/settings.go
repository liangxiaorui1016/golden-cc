package pages

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	settingsTitle    = "设置"
	settingsEyebrow  = "更多"
	settingsLook     = "外观"
	settingsLight    = "浅色"
	settingsDark     = "深色"
	settingsLookHint = "立即生效并记在本机。"
)

var settingsLookLabels = []string{settingsLight, settingsDark}

func settingsLookOf(dark bool) string {
	if dark {
		return settingsDark
	}
	return settingsLight
}

func Settings(a *app.App) ui.Element {
	mode := ui.NewSignal(settingsLookOf(a.Dark().Peek()))
	ui.Effect(func() {
		mode.Set(settingsLookOf(a.Dark().Get()))
	})
	ui.Effect(func() {
		label := mode.Get()
		if label == settingsLookOf(a.Dark().Peek()) {
			return
		}
		a.Dark().Set(label == settingsDark)
	})
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: settingsTitle, Eyebrow: settingsEyebrow})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(16),
				s.Padding(0, 24, 24, 24),
			)).Children(func() {
				components.Panel(components.PanelProps{
					Extra: []s.Attr{s.Gap(12), s.Padding(20)},
					Children: func() {
						ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
							ui.Text(settingsLook).Style(s.Of(
								s.FontSize(14),
								s.FontWeight(s.Medium),
								s.TextColor(s.Palette.Text),
							))
							choice.Segments(settingsLook, settingsLookLabels, mode)
							ui.Text(settingsLookHint).Style(s.Of(
								s.FontSize(12),
								s.TextColor(s.Palette.TextMuted),
							))
						})
					},
				})
			})
		})
	})
}
