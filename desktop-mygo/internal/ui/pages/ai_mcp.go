package pages

import (
	"context"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/button"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	aiMcpTitle       = "MCP"
	aiMcpEyebrow     = "AI · 工具"
	aiMcpService     = "jcc"
	aiMcpName        = "jcc MCP"
	aiMcpSummary     = "阵容、统计、推荐阵容、公告与资料，一个服务全部接通。"
	aiMcpServiceTail = " 服务 · "
	aiMcpToolTail    = " 个工具"
	aiMcpToolUnit    = "工具"
	aiMcpCopyConfig  = "复制配置"
	aiMcpViewConfig  = "查看配置"
	aiMcpConfigTitle = "MCP 接入配置"
	aiMcpConfigDesc  = "把这段配置粘贴到支持 MCP 的 AI 客户端。"
	aiMcpHowTitle    = "接入方式"
	aiMcpHowText     = "复制配置 → 粘贴到 AI 客户端的 MCP 设置 → 重启会话即可使用。"
	aiMcpCopied      = "已复制 MCP 配置"
	aiMcpCopyFailed  = "复制失败，请手动选择配置"
	aiMcpClose       = "关闭"
	aiMcpLogoSize    = 64
	aiMcpArtSize     = 52
	aiMcpGroupMin    = 260
	aiMcpGroupGap    = 12
	aiMcpGroupPad    = 16
	aiMcpGap         = 16
	aiMcpHeaderPad   = 20
	aiMcpConfigPad   = 12
	aiMcpConfigWidth = 400
)

func aiMcpSubtitle() string {
	return aiMcpService + aiMcpServiceTail + strconv.Itoa(data.McpToolCount) + aiMcpToolTail
}

func aiMcpCopy() {
	ui.Current().WriteClipboardThen(data.DefaultMcpConfig(), func(err error) {
		if err != nil {
			ui.Current().Toast(aiMcpCopyFailed)
			return
		}
		ui.Current().Toast(aiMcpCopied)
	})
}

func aiMcpHeaderPanel(open *ui.Signal[bool]) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{
			s.Direction(s.Horizontal),
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Wrap(true),
			s.Align(s.Center),
			s.Gap(aiMcpGap),
			s.Padding(aiMcpHeaderPad),
		},
		Children: func() {
			aboutLogo(aiMcpLogoSize)
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(200), s.Gap(2))).Children(func() {
				ui.Text(aiMcpName).Style(s.Of(
					s.FontSize(18),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				ui.Text(aiMcpSummary).Style(s.Of(
					s.FontSize(14),
					s.TextColor(s.Palette.TextMuted),
				))
			})
			ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center), s.Gap(8))).Children(func() {
				button.Ghost(aiMcpViewConfig, func() { open.Set(true) }).Label(aiMcpViewConfig)
				button.Solid(aiMcpCopyConfig, aiMcpCopy).Label(aiMcpCopyConfig)
			})
		},
	})
}

func aiMcpGroupCard(group data.McpGroup, season *data.OfficialSeason) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{
			s.Direction(s.Horizontal),
			s.Grow(1),
			s.MinWidth(aiMcpGroupMin),
			s.Align(s.Center),
			s.Gap(aiMcpGroupGap),
			s.Padding(aiMcpGroupPad),
		},
		Children: func() {
			components.AiArtIcon(components.AiArtIconProps{Art: group.Art, Season: season, Size: aiMcpArtSize})
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
				ui.Text(group.Name).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				ui.Text(group.Summary).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			})
			ui.Column().Style(s.Of(s.NoShrink(true), s.Align(s.End), s.Gap(2))).Children(func() {
				ui.Text(strconv.Itoa(len(group.Tools))).Style(s.Of(
					s.FontSize(18),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				ui.Text(aiMcpToolUnit).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			})
		},
	})
}

func aiMcpHowPanel() ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Padding(16)},
		Children: func() {
			ui.Text(aiMcpHowTitle).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			))
			ui.Text(aiMcpHowText).Style(s.Of(
				s.MaxWidth(640),
				s.FontSize(15),
				s.LineHeight(1.6),
				s.TextColor(s.Palette.TextMuted),
			))
		},
	})
}

func aiMcpConfigBody(close func()) ui.Element {
	return ui.Column().Style(s.Of(s.Width(aiMcpConfigWidth), s.Gap(12))).Children(func() {
		ui.Text(aiMcpConfigDesc).Style(s.Of(
			s.FontSize(13),
			s.TextColor(s.Palette.TextMuted),
		))
		ui.Box().Style(s.Of(
			s.Width(s.Fill),
			s.Padding(aiMcpConfigPad),
			s.Radius(10),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Background(s.Palette.Background),
		)).Children(func() {
			ui.Text(data.DefaultMcpConfig()).Selectable().Style(s.Of(
				s.Width(s.Fill),
				s.FontSize(12),
				s.LineHeight(1.6),
				s.TextColor(s.Palette.Text),
			))
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8))).Children(func() {
			button.Outline(aiMcpClose, close).Label(aiMcpClose)
			button.Solid(aiMcpCopyConfig, aiMcpCopy).Label(aiMcpCopyConfig)
		})
	})
}

func AiMcp(a *app.App) ui.Element {
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	configOpen := ui.NewSignal(false)
	groups := data.McpGroups
	return components.PageEnter(func() {
		components.PageHeader(components.Head{
			Title:    aiMcpTitle,
			Eyebrow:  aiMcpEyebrow,
			Subtitle: aiMcpSubtitle(),
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(aiMcpGap),
				s.Padding(0, 24, 24, 24),
			)).Children(func() {
				aiMcpHeaderPanel(configOpen)
				ui.DynamicOn(func() *data.OfficialSeason { return deref(season.loaded()) }, func(current *data.OfficialSeason) {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(aiMcpGap))).Children(func() {
						for _, group := range groups {
							aiMcpGroupCard(group, current)
						}
					})
				})
				aiMcpHowPanel()
			})
		})
		components.Modal(aiMcpConfigTitle, configOpen, aiMcpClose, nil, func() {
			aiMcpConfigBody(func() { configOpen.Set(false) })
		})
	})
}
