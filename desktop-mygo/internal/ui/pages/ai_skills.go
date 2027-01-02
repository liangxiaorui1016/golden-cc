package pages

import (
	"context"
	"strings"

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
	aiSkillsLabelPre  = "进入"
	aiSkillsLabelTail = "技能页"
	aiSkillsEvery     = "每天 "
	aiSkillsLastRun   = "上次分析 "
	aiSkillsStatusGap = " · "
	aiSkillsArtSize   = 56
	aiSkillsCardMin   = 300
	aiSkillsHoverW    = 384
	aiSkillsGap       = 16
	aiSkillsRadius    = 16
	aiSkillsStampLen  = 16
	aiSkillsStampFrom = 5
)

func aiSkillCardLabel(skill data.AiSkill) string {
	return aiSkillsLabelPre + skill.Name + aiSkillsLabelTail
}

func aiSkillStampShort(at string) string {
	if len(at) >= aiSkillsStampLen {
		return at[aiSkillsStampFrom:aiSkillsStampLen]
	}
	return at
}

func aiSkillStatusText(state app.AiSkillState) string {
	parts := make([]string, 0, 2)
	if state.ScheduleOn {
		parts = append(parts, aiSkillsEvery+state.ScheduleTime)
	}
	if len(state.Results) > 0 && strings.TrimSpace(state.Results[0].At) != "" {
		parts = append(parts, aiSkillsLastRun+aiSkillStampShort(state.Results[0].At))
	}
	return strings.Join(parts, aiSkillsStatusGap)
}

func aiSkillCard(a *app.App, skill data.AiSkill, season *data.OfficialSeason) ui.Element {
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
		s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(app.Tokens.Gold.Alpha(0.5)), s.Background(s.Palette.SurfaceHover)),
	)).Label(aiSkillCardLabel(skill)).OnClick(func() {
		a.OpenAiSkill(skill.ID)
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
			ui.DynamicOn(func() string {
				_ = a.Ai().Version().Get()
				return aiSkillStatusText(a.Ai().SkillState(skill.ID))
			}, func(status string) {
				if status == "" {
					return
				}
				ui.Text(status).Style(s.Of(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			})
		})
		ui.Icon(icon.Must("chevron-right")).Style(s.Of(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)))
	})
	return components.HoverCard(components.HoverCardProps{
		Label:  skill.Name,
		Anchor: anchor,
		Side:   ui.SideRight,
		Align:  s.Start,
		Width:  aiSkillsHoverW,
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
			})
		},
	})
}

func AiSkills(a *app.App) ui.Element {
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	skills := data.AiSkills
	return components.PageEnter(func() {
		a.Ai().Attach(ui.Current())
		components.PageHeader(components.Head{
			Title:   aiSkillsTitle,
			Eyebrow: aiSkillsEyebrow,
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(aiSkillsGap),
				s.Padding(0, 24, 24, 24),
			)).Children(func() {
				ui.DynamicOn(func() *data.OfficialSeason { return deref(season.loaded()) }, func(current *data.OfficialSeason) {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(aiSkillsGap))).Children(func() {
						for _, skill := range skills {
							item := skill
							aiSkillCard(a, item, current)
						}
					})
				})
			})
		})
	})
}
