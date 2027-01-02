package pages

import (
	"context"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	aiSkillsTitle     = "AI Skills"
	aiSkillsEyebrow   = "AI · 技能"
	aiSkillsSubtitle  = "点一下卡片，把提示词复制给 AI。"
	aiSkillsGuide     = "先在 MCP 页接入数据，再复制提示词发送。"
	aiSkillsGoMcp     = "去 MCP"
	aiSkillsCopied    = "已复制提示词"
	aiSkillsCopyFail  = "复制失败，请手动选择提示词"
	aiSkillsHoverHint = "点击卡片复制提示词"
	aiSkillsLabelPre  = "复制"
	aiSkillsLabelTail = "提示词"
	aiSkillsLogoSize  = 36
	aiSkillsArtSize   = 56
	aiSkillsCardMin    = 300
	aiSkillsHoverWidth = 384
	aiSkillsGap       = 16
	aiSkillsRadius    = 16
	aiSkillsGuideGap  = 12
	aiSkillsGuidePad  = 12
)

func aiSkillCardLabel(skill data.AiSkill) string {
	return aiSkillsLabelPre + skill.Name + aiSkillsLabelTail
}

func aiSkillCopy(skill data.AiSkill) {
	ui.Current().WriteClipboardThen(skill.Prompt, func(err error) {
		if err != nil {
			ui.Current().Toast(aiSkillsCopyFail)
			return
		}
		ui.Current().Toast(aiSkillsCopied)
	})
}

func aiSkillCard(skill data.AiSkill, season *data.OfficialSeason) ui.Element {
	anchor := ui.Row().Style(s.Of(
		s.Grow(1),
		s.MinWidth(aiSkillsCardMin),
		s.Align(s.Center),
		s.Gap(aiSkillsGap),
		s.Padding(16),
		s.Radius(aiSkillsRadius),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.BorderColor(app.Tokens.Gold.Alpha(0.5)), s.Background(s.Palette.SurfaceHover)),
	)).Label(aiSkillCardLabel(skill)).OnClick(func() {
		aiSkillCopy(skill)
	}).Children(func() {
		components.AiArtIcon(components.AiArtIconProps{Art: skill.Art, Season: season, Size: aiSkillsArtSize})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(skill.Name).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Text(skill.Summary).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
		ui.Icon(icon.Must("copy")).Style(s.Of(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)))
	})
	return components.HoverCard(components.HoverCardProps{
		Label:  aiSkillsHoverHint,
		Anchor: anchor,
		Side:   ui.SideTop,
		Align:  s.Start,
		Width:  aiSkillsHoverWidth,
		Content: func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				ui.Text(skill.Name).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
				))
				ui.Text(skill.Prompt).Style(s.Of(
					s.Width(s.Fill),
					s.FontSize(12),
					s.LineHeight(1.6),
					s.TextColor(s.Palette.TextMuted),
				))
				ui.Text(aiSkillsHoverHint).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
			})
		},
	})
}

func aiSkillsGuidePanel(a *app.App) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{
			s.Direction(s.Horizontal),
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Gap(aiSkillsGuideGap),
			s.Padding(aiSkillsGuidePad),
		},
		Children: func() {
			aboutLogo(aiSkillsLogoSize)
			ui.Text(aiSkillsGuide).Style(s.Of(
				s.Grow(1),
				s.MinWidth(0),
				s.FontSize(15),
				s.LineHeight(1.6),
				s.TextColor(s.Palette.TextMuted),
			))
			button.Outline(aiSkillsGoMcp, a.AiMcp).Label(aiSkillsGoMcp)
		},
	})
}

func AiSkills(a *app.App) ui.Element {
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.LoadOfficialSeason(ctx, false)
	})
	skills := data.AiSkills
	return components.PageEnter(func() {
		components.PageHeader(components.Head{
			Title:    aiSkillsTitle,
			Eyebrow:  aiSkillsEyebrow,
			Subtitle: aiSkillsSubtitle,
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(aiSkillsGap),
				s.Padding(0, 24, 24, 24),
			)).Children(func() {
				aiSkillsGuidePanel(a)
				ui.DynamicOn(func() *data.OfficialSeason { return deref(season.loaded()) }, func(current *data.OfficialSeason) {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(aiSkillsGap))).Children(func() {
						for _, skill := range skills {
							aiSkillCard(skill, current)
						}
					})
				})
			})
		})
	})
}
