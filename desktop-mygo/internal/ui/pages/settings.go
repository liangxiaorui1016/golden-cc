package pages

import (
	"context"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	settingsTitle   = "设置"
	settingsEyebrow = "更多"
	settingsLook    = "外观"
	settingsLight   = "浅色"
	settingsDark    = "深色"

	settingsPlatform    = "平台"
	settingsPlatformJcc = app.PlatformLabelJcc
	settingsPlatformTft = app.PlatformLabelTft

	settingsAiTitle     = "AI 模型"
	settingsAiBase      = "接口地址"
	settingsAiBaseHint  = "https://api.openai.com/v1"
	settingsAiKey       = "API Key"
	settingsAiKeyHint   = "sk-…"
	settingsAiModel     = "模型"
	settingsAiModelHint = "deepseek-chat"
	settingsAiSave      = "保存"
	settingsAiSaved     = "已保存"
	settingsAiFailed    = "保存失败，请重试"
	settingsAiTest      = "测试"
	settingsAiTesting   = "测试中…"
	settingsAiTestOK    = "连接成功"
	settingsAiTestFail  = "连接失败："
	settingsAiReady     = "已配置"
	settingsAiNotReady  = "未配置"
	settingsAiStatus    = "当前状态："
	settingsAiFieldGap  = 8
	settingsAiPanelPad  = 20
)

var settingsLookLabels = []string{settingsLight, settingsDark}

func settingsLookOf(dark bool) string {
	if dark {
		return settingsDark
	}
	return settingsLight
}

func settingsAiStatusOf(ready bool) string {
	if ready {
		return settingsAiReady
	}
	return settingsAiNotReady
}

func settingsAiPanel(a *app.App) ui.Element {
	cfg, ready := a.Ai().AiConfig()
	baseURL := ui.NewSignal(cfg.BaseURL)
	apiKey := ui.NewSignal(cfg.APIKey)
	model := ui.NewSignal(cfg.Model)
	status := ui.NewSignal(settingsAiStatusOf(ready))
	testing := ui.NewSignal(false)
	test := func() {
		if testing.Peek() {
			return
		}
		next := data.AiConfig{BaseURL: baseURL.Peek(), APIKey: apiKey.Peek(), Model: model.Peek()}
		testing.Set(true)
		host := ui.Current()
		go func() {
			err := data.TestAiConfig(context.Background(), next)
			host.Post(func() {
				testing.Set(false)
				if err != nil {
					ui.Current().Toast(settingsAiTestFail + err.Error())
					return
				}
				ui.Current().Toast(settingsAiTestOK)
			})
		}()
	}
	save := func() {
		next := data.AiConfig{BaseURL: baseURL.Peek(), APIKey: apiKey.Peek(), Model: model.Peek()}
		if err := a.Ai().SetAiConfig(next); err != nil {
			status.Set(settingsAiFailed)
			ui.Current().Toast(settingsAiFailed)
			return
		}
		if next.Ready() {
			status.Set(settingsAiReady)
		} else {
			status.Set(settingsAiNotReady)
		}
		a.Ai().Touch()
		ui.Current().Toast(settingsAiSaved)
	}
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Gap(12), s.Padding(settingsAiPanelPad)},
		Children: func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(settingsAiFieldGap))).Children(func() {
				ui.Text(settingsAiTitle).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
				))
				baseCap := ui.Text(settingsAiBase).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
				ui.TextInput(baseURL).Placeholder(settingsAiBaseHint).LabelledBy(baseCap)
				keyCap := ui.Text(settingsAiKey).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
				ui.TextInput(apiKey).Placeholder(settingsAiKeyHint).Password(true).LabelledBy(keyCap)
				modelCap := ui.Text(settingsAiModel).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
				ui.TextInput(model).Placeholder(settingsAiModelHint).LabelledBy(modelCap)
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(12))).Children(func() {
					button.Solid(settingsAiSave, save).Label(settingsAiSave)
					button.Outline(func() string {
						if testing.Get() {
							return settingsAiTesting
						}
						return settingsAiTest
					}, test).Label(settingsAiTest).Disabled(func() bool { return testing.Get() })
					ui.Text(settingsAiStatus).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
					ui.Text(status).Style(s.Of(
						s.FontSize(12),
						s.FontWeight(s.Medium),
						s.TextColor(s.Palette.Text),
					))
				})
			})
		},
	})
}

var settingsPlatformLabels = []string{settingsPlatformJcc, settingsPlatformTft}

func settingsPlatformPanel(a *app.App, mode *ui.Signal[string]) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Gap(12), s.Padding(20)},
		Children: func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				ui.Text(settingsPlatform).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
				))
				choice.Segments(settingsPlatform, settingsPlatformLabels, mode)
			})
		},
	})
}

func settingsLookPanel(a *app.App, mode *ui.Signal[string]) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Gap(12), s.Padding(20)},
		Children: func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				ui.Text(settingsLook).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
				))
				choice.Segments(settingsLook, settingsLookLabels, mode)
			})
		},
	})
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
	platform := ui.NewSignal(app.PlatformLabel(a.Platform().Peek()))
	ui.Effect(func() {
		platform.Set(app.PlatformLabel(a.Platform().Get()))
	})
	ui.Effect(func() {
		label := platform.Get()
		if label == app.PlatformLabel(a.Platform().Peek()) {
			return
		}
		if next, ok := app.PlatformFromLabel(label); ok {
			a.SetPlatform(next)
		}
	})
	return components.PageEnter(func() {
		components.PageHeader(components.Head{Title: settingsTitle, Eyebrow: settingsEyebrow})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(16),
				s.Padding(0, 24, 24, 24),
			)).Children(func() {
				settingsPlatformPanel(a, platform)
				settingsLookPanel(a, mode)
				settingsAiPanel(a)
			})
		})
	})
}
