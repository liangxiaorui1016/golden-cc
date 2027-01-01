package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	officialDetailBack      = "推荐阵容"
	officialDetailWaiting   = "正在读取阵容详情…"
	officialDetailLoading   = "正在读取阵容…"
	officialDetailFailText  = "阵容加载失败"
	officialDetailCopyLabel = "复制阵容码"
	officialDetailCopyShort = "复制"
	officialDetailCopyOK    = "已复制阵容码"
	officialDetailCopyEmpty = "复制失败，请手动选择阵容码"
	officialDetailCodeHead  = "阵容码"
	officialDetailCodeHint  = "在游戏内阵容导入处粘贴使用。"
	officialDetailCodeNone  = "—"
	officialDetailStage     = "阶段站位"
	officialDetailLevel     = "阶段选择"
	officialDetailHexes     = "海克斯推荐"
	officialDetailHexRecomm = "推荐"
	officialDetailHexSwap   = "可替换"
	officialDetailNone      = "暂无"
	officialDetailNoStage   = "暂无阶段站位"
	officialDetailNoStageIn = "这套阵容还没有提供分阶段站位，可以先看右侧的海克斯推荐与阵容码。"
	officialDetailNoLineup  = "没有找到这套阵容"
	officialDetailNoLineup2 = "它可能已从推荐阵容中移除。"
	officialDetailBackList  = "返回推荐阵容"
	officialDetailGuide     = "运营攻略"
	officialDetailEarly     = "前期过渡"
	officialDetailTime      = "运营节奏"
	officialDetailPlace     = "站位与对位"
	officialDetailHexEquip  = "海克斯与装备"
	officialDetailEmptyText = "暂未填写这一节。"
	officialDetailExpand    = "展开"
	officialDetailCollapse  = "收起"
	officialDetailSuffix    = " 级"
	officialDetailNoneLevel = "9"
	officialDetailSize      = 48
	officialDetailSideW     = 288
	officialSummaryMax      = 48
)

type officialDetailKey struct {
	Lineups  *data.LineupResult
	Err      error
	Season   *data.OfficialSeason
	Selected string
}

func officialLineupOf(lineups *data.LineupResult, lineupID string) *data.OfficialLineup {
	if lineups == nil {
		return nil
	}
	for i := range lineups.Items {
		if string(lineups.Items[i].ID) == lineupID {
			return &lineups.Items[i]
		}
	}
	return nil
}

func officialAvailableLevels(levels []components.LineupLevel) []components.LineupLevel {
	out := make([]components.LineupLevel, 0, len(levels))
	for _, level := range levels {
		if len(level.Units) > 0 {
			out = append(out, level)
		}
	}
	return out
}

func officialLevelLabels(levels []components.LineupLevel) []string {
	labels := make([]string, 0, len(levels))
	for _, level := range levels {
		labels = append(labels, level.Level+officialDetailSuffix)
	}
	return labels
}

func officialLevelLabel(levels []components.LineupLevel, selected string) string {
	for _, level := range levels {
		if level.Level+officialDetailSuffix == selected {
			return selected
		}
	}
	if len(levels) == 0 {
		return officialDetailNoneLevel + officialDetailSuffix
	}
	return levels[len(levels)-1].Level + officialDetailSuffix
}

func officialLevelID(label string) string {
	return strings.TrimSuffix(label, officialDetailSuffix)
}

func officialLevelUnits(levels []components.LineupLevel, label string) []data.OfficialLineupUnit {
	id := officialLevelID(label)
	for _, level := range levels {
		if level.Level == id {
			return level.Units
		}
	}
	return nil
}

func officialDetailSource(levels []components.LineupLevel, label string, season *data.OfficialSeason) []components.BoardUnit {
	return components.BoardUnitsFromOfficial(officialLevelUnits(levels, label), season)
}

func officialStrategySummary(text string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		runes := []rune(trimmed)
		for index, value := range runes {
			if value == '。' || value == '！' || value == '？' || value == '!' || value == '?' {
				runes = runes[:index+1]
				break
			}
		}
		if len(runes) > officialSummaryMax {
			return string(runes[:officialSummaryMax]) + "…"
		}
		return string(runes)
	}
	return ""
}

func officialStrategyCard(title string, text string) ui.Element {
	open := ui.NewSignal(false)
	body := strings.TrimSpace(text)
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.MinWidth(320), s.Grow(1), s.Gap(8), s.Padding(16)},
		Children: func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))).Children(func() {
				ui.Text(title).Style(s.Of(
					s.Grow(1),
					s.MinWidth(0),
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				if body != "" {
					ui.DynamicOn(func() bool { return open.Get() }, func(opened bool) {
						label := officialDetailExpand
						if opened {
							label = officialDetailCollapse
						}
						button.Ghost(label, func() { open.Set(!open.Peek()) })
					})
				}
			})
			if body == "" {
				ui.Text(officialDetailEmptyText).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
				return
			}
			ui.DynamicOn(func() bool { return open.Get() }, func(opened bool) {
				shown := officialStrategySummary(body)
				if opened {
					shown = body
				}
				ui.Text(shown).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
			})
		},
	})
}

func officialHexChip(hexID string, season *data.OfficialSeason) ui.Element {
	name := components.OfficialHexName(season, hexID)
	picture := components.OfficialHexIcon(season, hexID)
	return components.EntityHover(components.EntityHoverProps{
		Season: season,
		Entity: components.EntityRef{
			Kind:    components.EntityHex,
			ID:      hexID,
			Name:    name,
			Picture: picture,
		},
		Trigger: func() {
			ui.Row().Style(s.Of(
				s.Align(s.Center),
				s.Gap(6),
				s.Padding(6, 8),
				s.Radius(10),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Background(s.Palette.Background),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			)).Children(func() {
				components.GameIcon(components.IconProps{Name: name, Picture: picture, Size: 28})
				ui.Text(name).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.Text)))
			})
		},
	})
}

func officialHexGroup(title string, ids []string, season *data.OfficialSeason) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Text(title).Style(s.Of(
			s.FontSize(12),
			s.FontWeight(s.Medium),
			s.TextColor(s.Palette.TextMuted),
		))
		if len(ids) == 0 {
			ui.Text(officialDetailNone).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
			return
		}
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(8))).Children(func() {
			for _, id := range ids {
				officialHexChip(id, season)
			}
		})
	})
}

func officialStagePanel(levels []components.LineupLevel, label string, season *data.OfficialSeason, level *ui.Signal[string]) ui.Element {
	available := officialAvailableLevels(levels)
	labels := officialLevelLabels(available)
	units := officialDetailSource(available, label, season)
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.MinWidth(420), s.Grow(1), s.Gap(12), s.Padding(16)},
		Children: func() {
			components.SectionHeader(components.SectionHeaderProps{
				Title: officialDetailStage,
				Action: func() {
					if level == nil || len(labels) == 0 {
						return
					}
					choice.Segments(officialDetailLevel, labels, level)
				},
			})
			if len(units) == 0 {
				components.EmptyHint(components.EmptyHintProps{
					Text: officialDetailNoStage,
					Action: func() {
						ui.Text(officialDetailNoStageIn).Style(s.Of(
							s.FontSize(12),
							s.TextColor(s.Palette.TextMuted),
						))
					},
				})
				return
			}
			components.Board(components.BoardProps{Units: units, Season: season})
			ui.Text("当前 " + label + " · " + strconv.Itoa(len(units)) + " 名英雄").Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		},
	})
}

func officialGuideSection(lineup data.OfficialLineup, season *data.OfficialSeason) ui.Element {
	detail := lineup.Detail
	place := []string{}
	for _, text := range []string{detail.LocationInfo, detail.EnemyInfo} {
		if strings.TrimSpace(text) != "" {
			place = append(place, text)
		}
	}
	hexEquip := []string{}
	for _, text := range []string{detail.HexInfo, detail.EquipmentInfo} {
		if strings.TrimSpace(text) != "" {
			hexEquip = append(hexEquip, text)
		}
	}
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		components.SectionHeader(components.SectionHeaderProps{Title: officialDetailGuide})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
			officialStrategyCard(officialDetailEarly, detail.EarlyInfo)
			officialStrategyCard(officialDetailTime, detail.DTime)
			officialStrategyCard(officialDetailPlace, strings.Join(place, "\n\n"))
			officialStrategyCard(officialDetailHexEquip, strings.Join(hexEquip, "\n\n"))
		})
	})
}

func officialDetailHeader(lineup *data.OfficialLineup, title string, back func(), copy func()) ui.Element {
	name := title
	meta := officialDetailWaiting
	code := ""
	if lineup != nil {
		if lineup.Name != "" {
			name = lineup.Name
		}
		like := lineup.Like.Float()
		meta = components.TimeShort(lineup.RelTime) + " · " + officialLikePrefix + components.FormatInt(&like)
		code = lineup.ShareCode
	}
	if name == "" {
		name = officialDetailBack
	}
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(16, 24, 16, 24),
		s.BorderWidth(s.Pad(0, 0, 1, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		button.IconButton(officialDetailBackList, "chevron-left", back)
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(name).Style(s.Of(
				s.FontSize(20),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Text(meta).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
		})
		if code != "" {
			ui.Row().Style(s.Of(s.NoShrink(true))).Children(func() {
				button.Outline(officialDetailCopyLabel, copy)
			})
		}
	})
}

func officialDetailBody(lineup data.OfficialLineup, season *data.OfficialSeason, level *ui.Signal[string], copy func()) {
	levels := components.LineupLevels(lineup)
	selected := ""
	if level != nil {
		selected = level.Get()
	}
	label := officialLevelLabel(officialAvailableLevels(levels), selected)
	ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(16), s.Padding(16, 24, 24, 24))).Children(func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
				officialStagePanel(levels, label, season, level)
				ui.Column().Style(s.Of(s.Width(officialDetailSideW), s.NoShrink(true), s.Gap(16))).Children(func() {
					components.Panel(components.PanelProps{
						Extra: []s.Attr{s.Gap(12), s.Padding(16)},
						Children: func() {
							components.SectionHeader(components.SectionHeaderProps{Title: officialDetailHexes})
							officialHexGroup(officialDetailHexRecomm, components.LineupHexIDs(lineup), season)
							officialHexGroup(officialDetailHexSwap, components.LineupReplaceHexIDs(lineup), season)
						},
					})
					components.Panel(components.PanelProps{
						Extra: []s.Attr{s.Gap(8), s.Padding(16)},
						Children: func() {
							components.SectionHeader(components.SectionHeaderProps{
								Title:  officialDetailCodeHead,
								Action: func() { button.Outline(officialDetailCopyShort, copy) },
							})
							ui.Box().Style(s.Of(
								s.Width(s.Fill),
								s.Padding(8, 12),
								s.Radius(10),
								s.BorderWidth(1),
								s.BorderColor(s.Palette.Border),
								s.Background(s.Palette.Background),
							)).Children(func() {
								ui.Text(officialLineupCode(lineup)).Style(s.Of(
									s.FontSize(14),
									s.TextColor(s.Palette.Text),
								))
							})
							ui.Text(officialDetailCodeHint).Style(s.Of(
								s.FontSize(12),
								s.TextColor(s.Palette.TextMuted),
							))
						},
					})
				})
			})
			officialGuideSection(lineup, season)
		})
	})
}

func officialLineupCode(lineup data.OfficialLineup) string {
	if lineup.ShareCode == "" {
		return officialDetailCodeNone
	}
	return lineup.ShareCode
}

func officialDetailState(current officialDetailKey, lineupID string, title string, level *ui.Signal[string], a *app.App, reload func(), copy func()) {
	found := officialLineupOf(current.Lineups, lineupID)
	officialDetailHeader(found, title, a.Official, copy)
	if current.Err != nil {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 16, 24))).Children(func() {
			pageAlert(officialDetailFailText, current.Err, reload)
		})
		return
	}
	if current.Lineups == nil {
		ui.Column().Style(s.Of(
			s.Width(s.Fill),
			s.Grow(1),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Gap(12),
		)).Children(func() {
			feedback.Spin(officialDetailLoading, feedback.SpinOptions{Size: feedback.SpinLarge})
			ui.Text(officialDetailLoading).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
		})
		return
	}
	if found == nil {
		ui.Column().Style(s.Of(
			s.Width(s.Fill),
			s.Grow(1),
			s.Align(s.Center),
			s.Justify(s.Center),
		)).Children(func() {
			feedback.EmptyState("archive", officialDetailNoLineup, officialDetailNoLineup2, officialDetailBackList, a.Official)
		})
		return
	}
	officialDetailBody(*found, current.Season, level, copy)
}

func OfficialLineupDetail(a *app.App) ui.Element {
	route := a.Current()
	lineupID := route.LineupID
	title := route.Title
	lineups := newResource(func(ctx context.Context) (data.LineupResult, error) {
		return data.LoadOfficialLineups(ctx)
	})
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.LoadOfficialSeason(ctx, false)
	})
	var level *ui.Signal[string]
	stateKey := func() officialDetailKey {
		selected := ""
		if level != nil {
			selected = level.Get()
		}
		return officialDetailKey{
			Lineups:  lineups.loaded(),
			Err:      lineups.failed(),
			Season:   deref(season.loaded()),
			Selected: selected,
		}
	}
	copyCode := func() {
		lineup := officialLineupOf(lineups.loaded(), lineupID)
		if lineup == nil || lineup.ShareCode == "" {
			ui.Current().Toast(officialDetailCopyEmpty)
			return
		}
		ui.Current().WriteClipboard(lineup.ShareCode)
		ui.Current().Toast(officialDetailCopyOK)
	}
	return components.PageEnter(func() {
		ui.DynamicOn(stateKey, func(current officialDetailKey) {
			found := officialLineupOf(current.Lineups, lineupID)
			if found != nil && level == nil {
				labels := officialLevelLabels(officialAvailableLevels(components.LineupLevels(*found)))
				if len(labels) > 0 {
					level = ui.NewSignal(labels[len(labels)-1])
				}
			}
			officialDetailState(current, lineupID, title, level, a, lineups.reload, copyCode)
		})
	})
}
