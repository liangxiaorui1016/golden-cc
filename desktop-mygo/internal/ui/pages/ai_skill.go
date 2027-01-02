package pages

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	aiSkillBackLabel    = "返回 AI Skills"
	aiSkillMissingTitle = "没有找到这个技能"

	aiSkillPromptTitle   = "提示词"
	aiSkillPromptField   = "技能提示词"
	aiSkillPromptSave    = "保存提示词"
	aiSkillPromptReset   = "恢复默认"
	aiSkillPromptSaved   = "已保存提示词"
	aiSkillPromptResetOK = "已恢复默认提示词"

	aiSkillInputTitle  = "分析输入"
	aiSkillCompLabel   = "分析阵容"
	aiSkillCompField   = "选择分析阵容"
	aiSkillCompPick    = "选择一套阵容"
	aiSkillCompSearch  = "搜索阵容"
	aiSkillCompEmpty   = "没有匹配的阵容"
	aiSkillRankWaiting = "正在读取阵容…"
	aiSkillHandLabel   = "我的英雄和装备"
	aiSkillHandField   = "我的手牌"
	aiSkillHandHint    = "例：娑娜、蒙多医生 / 蓝霸符、珠光护手"
	aiSkillReviewLabel = "最近几局的名次和阵容"
	aiSkillReviewField = "我的最近战绩"
	aiSkillReviewHint  = "例：1-娑娜95、3-琴女17 …"

	aiSkillRunTitle     = "分析结果"
	aiSkillRunLabel     = "立即分析"
	aiSkillRunningLabel = "分析中…"
	aiSkillGoSetup      = "去设置"
	aiSkillNoResult     = "暂无分析结果"
	aiSkillResultTitle  = "最近一次结果"
	aiSkillHistoryTitle = "历史记录"
	aiSkillHistoryPre   = "历史记录 "
	aiSkillResultAtPre  = "分析时间 "
	aiSkillResultModel  = "模型 "

	aiSkillScheduleTitle = "定时分析"
	aiSkillScheduleLabel = "每天定时分析"
	aiSkillTimeField     = "定时时间"
	aiSkillTodayYes      = "今日已分析"
	aiSkillTodayNo       = "今日未分析"

	aiSkillPanelPad   = 20
	aiSkillPanelGap   = 10
	aiSkillTimeWidth  = 120
	aiSkillAreaMin    = 3
	aiSkillAreaMax    = 10
	aiSkillLineHeight = 1.7
)

func aiSkillNeedsComp(id string) bool {
	return id == data.AiSkillEquipPlan || id == data.AiSkillHexPlan || id == data.AiSkillPacing
}

func aiSkillPromptStored(skill data.AiSkill, state app.AiSkillState) string {
	if strings.TrimSpace(state.Prompt) == "" {
		return skill.Prompt
	}
	return state.Prompt
}

func aiSkillPanel(title string, children func()) ui.Element {
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Width(s.Fill), s.NoShrink(true), s.Gap(aiSkillPanelGap), s.Padding(aiSkillPanelPad)},
		Children: func() {
			ui.Text(title).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			))
			children()
		},
	})
}

func aiSkillCompNames(comps []data.CompSummary) []string {
	ordered := data.AiRankOrder(comps)
	names := make([]string, 0, len(ordered))
	for _, comp := range ordered {
		if strings.TrimSpace(comp.Name) == "" {
			continue
		}
		names = append(names, comp.Name)
	}
	return names
}

func aiSkillCompID(comps []data.CompSummary, name string) string {
	for _, comp := range comps {
		if comp.Name == name {
			return string(comp.CompID)
		}
	}
	return ""
}

func aiSkillTodayText(lastRunDate string, today string) string {
	if lastRunDate == today {
		return aiSkillTodayYes
	}
	return aiSkillTodayNo
}

func aiSkillMissing(a *app.App) ui.Element {
	return components.PageEnter(func() {
		components.PageHeader(components.Head{
			Title:   aiSkillMissingTitle,
			Eyebrow: aiSkillsEyebrow,
			Actions: func() { button.Ghost(aiSkillBackLabel, a.AiSkills).Label(aiSkillBackLabel) },
		})
	})
}

func AiSkillPage(a *app.App) ui.Element {
	skill, found := app.AiSkillByID(a.Current().SkillID)
	if !found {
		return aiSkillMissing(a)
	}
	store := a.Ai()
	version := store.Version()
	stored := store.SkillState(skill.ID)
	draft := ui.NewSignal(aiSkillPromptStored(skill, stored))
	hand := ui.NewSignal(stored.Input)
	chosen := ui.NewSignal(stored.CompName)
	chosenOpen := ui.NewSignal(false)
	running := ui.NewSignal(false)
	scheduleOn := ui.NewSignal(stored.ScheduleOn)
	scheduleTime := ui.NewSignal(stored.ScheduleTime)
	viewing := ui.NewSignal(0)
	rank := newResource(func(ctx context.Context) (data.CompRankResult, error) {
		result, err := data.PlatformCompRank(ctx, data.PlatformQuery{})
		if err != nil {
			return data.CompRankResult{}, err
		}
		return platformRank(result), nil
	})
	save := func(mutate func(*app.AiSkillState)) {
		state := store.SkillState(skill.ID)
		mutate(&state)
		_ = store.SaveSkillState(skill.ID, state)
		store.Touch()
	}
	compsOf := func() []data.CompSummary {
		res := rank.loaded()
		if res == nil {
			return nil
		}
		return res.Comps
	}
	runNow := func() {
		if running.Peek() {
			return
		}
		if _, ok := store.AiConfig(); !ok {
			ui.Current().Toast(app.AiNoConfigMessage)
			return
		}
		item := skill
		prompt := strings.TrimSpace(draft.Peek())
		if prompt == "" {
			prompt = item.Prompt
		}
		input := data.AiInput{SkillID: item.ID}
		switch item.ID {
		case data.AiSkillEquipPlan, data.AiSkillHexPlan, data.AiSkillPacing:
			input.CompName = chosen.Peek()
			input.CompID = aiSkillCompID(compsOf(), input.CompName)
		case data.AiSkillReverseComp:
			input.HandText = hand.Peek()
		case data.AiSkillReview:
			input.ReviewText = hand.Peek()
		}
		running.Set(true)
		host := ui.Current()
		go func() {
			app.RunAiSkill(context.Background(), store, item, input, prompt)
			host.Post(func() { running.Set(false) })
		}()
	}
	savePrompt := func() {
		text := strings.TrimSpace(draft.Peek())
		save(func(state *app.AiSkillState) {
			if text == skill.Prompt {
				state.Prompt = ""
				return
			}
			state.Prompt = text
		})
		ui.Current().Toast(aiSkillPromptSaved)
	}
	resetPrompt := func() {
		draft.Set(skill.Prompt)
		save(func(state *app.AiSkillState) { state.Prompt = "" })
		ui.Current().Toast(aiSkillPromptResetOK)
	}
	ui.Watch(chosen.Get, func(name, prev string) {
		if strings.TrimSpace(name) == "" {
			return
		}
		comps := compsOf()
		save(func(state *app.AiSkillState) {
			state.CompName = name
			state.CompID = aiSkillCompID(comps, name)
		})
	})
	ui.Watch(hand.Get, func(text, prev string) {
		save(func(state *app.AiSkillState) { state.Input = strings.TrimSpace(text) })
	})
	ui.Watch(scheduleOn.Get, func(on, prev bool) {
		save(func(state *app.AiSkillState) { state.ScheduleOn = on })
	})
	ui.Watch(scheduleTime.Get, func(text, prev string) {
		trimmed := strings.TrimSpace(text)
		if !app.AiValidScheduleTime(trimmed) {
			return
		}
		save(func(state *app.AiSkillState) { state.ScheduleTime = trimmed })
	})
	if aiSkillNeedsComp(skill.ID) {
		ui.Watch(func() string {
			return strings.Join(aiSkillCompNames(compsOf()), "\n")
		}, func(joined, prev string) {
			if strings.TrimSpace(chosen.Peek()) != "" {
				return
			}
			best, ok := data.AiStrongest(compsOf())
			if !ok || strings.TrimSpace(best.Name) == "" {
				return
			}
			chosen.Set(best.Name)
		})
	}
	return components.PageEnter(func() {
		store.Attach(ui.Current())
		components.PageHeader(components.Head{
			Title:    skill.Name,
			Eyebrow:  aiSkillsEyebrow,
			Subtitle: skill.Summary,
			Actions:  func() { button.Ghost(aiSkillBackLabel, a.AiSkills).Label(aiSkillBackLabel) },
		})
		ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
			ui.Column().Style(s.Of(
				s.Width(s.Fill),
				s.Gap(16),
				s.Padding(0, 24, 24, 24),
			)).Children(func() {
				aiSkillPanel(aiSkillPromptTitle, func() {
					ui.TextArea(draft).Placeholder(skill.Prompt).Lines(aiSkillAreaMin, aiSkillAreaMax).Label(aiSkillPromptField)
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))).Children(func() {
						button.Solid(aiSkillPromptSave, savePrompt).Label(aiSkillPromptSave)
						button.Ghost(aiSkillPromptReset, resetPrompt).Label(aiSkillPromptReset)
					})
				})
				if aiSkillNeedsComp(skill.ID) {
					aiSkillPanel(aiSkillInputTitle, func() {
						ui.Text(aiSkillCompLabel).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
						ui.DynamicOn(func() string {
							return strings.Join(aiSkillCompNames(compsOf()), "\n")
						}, func(joined string) {
							if strings.TrimSpace(joined) == "" {
								ui.Text(aiSkillRankWaiting).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
								return
							}
							overlay.SelectMenu(aiSkillCompField, strings.Split(joined, "\n"), chosen, chosenOpen, overlay.SelectMenuOptions{
								Placeholder: aiSkillCompPick,
								Search:      aiSkillCompSearch,
								Empty:       aiSkillCompEmpty,
							})
						})
					})
				}
				if skill.ID == data.AiSkillReverseComp {
					aiSkillPanel(aiSkillInputTitle, func() {
						ui.Text(aiSkillHandLabel).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
						ui.TextInput(hand).Placeholder(aiSkillHandHint).Label(aiSkillHandField)
					})
				}
				if skill.ID == data.AiSkillReview {
					aiSkillPanel(aiSkillInputTitle, func() {
						ui.Text(aiSkillReviewLabel).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
						ui.TextInput(hand).Placeholder(aiSkillReviewHint).Label(aiSkillReviewField)
					})
				}
				aiSkillPanel(aiSkillRunTitle, func() {
					ui.DynamicOn(func() bool {
						_ = version.Get()
						_, ok := store.AiConfig()
						return ok
					}, func(configured bool) {
						if configured {
							return
						}
						ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(12))).Children(func() {
							ui.Text(app.AiNoConfigMessage).Style(s.Of(
								s.Grow(1),
								s.MinWidth(0),
								s.FontSize(13),
								s.TextColor(s.Palette.TextMuted),
							))
							button.Outline(aiSkillGoSetup, a.Settings).Label(aiSkillGoSetup)
						})
					})
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(12))).Children(func() {
						button.Solid(func() string {
							if running.Get() {
								return aiSkillRunningLabel
							}
							return aiSkillRunLabel
						}, runNow).Label(aiSkillRunLabel).Disabled(func() bool { return running.Get() })
					})
					ui.DynamicOn(func() aiSkillResultKey {
						return aiSkillResultKey{Version: version.Get(), Viewing: viewing.Get()}
					}, func(key aiSkillResultKey) {
						aiSkillResultArea(store, skill, key.Viewing, viewing)
					})
				})
				aiSkillPanel(aiSkillScheduleTitle, func() {
					ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(16))).Children(func() {
						ui.Switch(scheduleOn, aiSkillScheduleLabel)
						ui.TextInput(scheduleTime).Placeholder(app.DefaultScheduleTime).Label(aiSkillTimeField).Style(s.Of(s.Width(aiSkillTimeWidth)))
						ui.DynamicOn(func() int { return version.Get() }, func(_ int) {
							today := time.Now().Format(app.AiDateLayout)
							ui.Text(aiSkillTodayText(store.SkillState(skill.ID).LastRunDate, today)).Style(s.Of(
								s.Grow(1),
								s.MinWidth(0),
								s.FontSize(13),
								s.TextColor(s.Palette.TextMuted),
							))
						})
					})
				})
			})
		})
	})
}

type aiSkillResultKey struct {
	Version int
	Viewing int
}

func aiSkillResultArea(store *app.AiStore, skill data.AiSkill, index int, viewing *ui.Signal[int]) {
	state := store.SkillState(skill.ID)
	if len(state.Results) == 0 {
		ui.Text(aiSkillNoResult).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
		return
	}
	if index < 0 || index >= len(state.Results) {
		index = 0
	}
	result := state.Results[index]
	ui.Text(aiSkillResultTitle).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(12))).Children(func() {
		ui.Text(aiSkillResultAtPre + result.At).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		if result.Model != "" {
			ui.Text(aiSkillResultModel + result.Model).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		}
	})
	if result.Failed() {
		ui.Text(result.Err).Style(s.Of(
			s.Width(s.Fill),
			s.FontSize(13),
			s.LineHeight(aiSkillLineHeight),
			s.TextColor(app.Tokens.Down),
		))
	} else {
		ui.Text(result.Text).Selectable().Style(s.Of(
			s.Width(s.Fill),
			s.FontSize(14),
			s.LineHeight(aiSkillLineHeight),
			s.TextColor(s.Palette.Text),
		))
	}
	if len(state.Results) < 2 {
		return
	}
	ui.Text(aiSkillHistoryTitle).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
		for position, item := range state.Results {
			entry := item
			at := position
			summary := entry.Summary
			if entry.Failed() {
				summary = entry.Err
			}
			if strings.TrimSpace(summary) == "" {
				summary = aiSkillNoResult
			}
			ui.Row().Style(s.Of(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Gap(12),
				s.Padding(8, 12),
				s.Radius(10),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Background(s.Palette.Surface),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			)).Label(aiSkillHistoryPre + strconv.Itoa(at+1)).OnClick(func() {
				viewing.Set(at)
			}).Children(func() {
				ui.Text(entry.At).Style(s.Of(s.NoShrink(true), s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
				ui.Text(summary).Style(s.Of(
					s.Grow(1),
					s.MinWidth(0),
					s.FontSize(13),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
			})
		}
	})
}
