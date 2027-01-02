package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	officialDetailBack       = "推荐阵容"
	officialDetailWaiting    = "正在读取阵容详情…"
	officialDetailLoading    = "正在读取阵容…"
	officialDetailFailText   = "阵容加载失败"
	officialDetailCopyLabel  = "复制阵容码"
	officialDetailCopyShort  = "复制"
	officialDetailCopyOK     = "已复制阵容码"
	officialDetailCopyEmpty  = "复制失败，请手动选择阵容码"
	officialDetailFavAdd     = "收藏"
	officialDetailFavOn      = "已收藏"
	officialDetailFavAddA11y = "收藏阵容"
	officialDetailFavOnA11y  = "取消收藏阵容"
	officialDetailFavToastOn = "已收藏阵容"
	officialDetailFavOff     = "已取消收藏"
	officialDetailFavPlus    = "plus"
	officialDetailFavCheck   = "check"
	officialDetailCodeHead   = "阵容码"
	officialDetailCodeHint   = "在游戏内阵容导入处粘贴使用。"
	officialDetailCodeNone   = "—"
	officialDetailStage      = "阶段站位"
	officialDetailLevel      = "阶段选择"
	officialDetailHexRecomm  = "推荐"
	officialDetailHexSwap    = "可替换"
	officialDetailNone       = "暂无"
	officialDetailNoStage    = "暂无阶段站位"
	officialDetailNoLineup   = "没有找到这套阵容"
	officialDetailNoLineup2  = "它可能已从推荐阵容中移除。"
	officialDetailBackList   = "返回推荐阵容"
	officialDetailGuide      = "运营攻略"
	officialDetailEarly      = "前期过渡"
	officialDetailTime       = "运营节奏"
	officialDetailPlace      = "站位与对位"
	officialDetailEmptyText  = "暂未填写这一节。"
	officialDetailExpand     = "展开"
	officialDetailCollapse   = "收起"
	officialDetailSuffix     = " 级"
	officialDetailNoneLevel  = "9"
	officialDetailSize       = 48
	officialDetailSideW      = 288
	officialSummaryMax       = 48
	officialDetailCardMin    = 320
	officialDetailStageMin   = 420
	officialDetailBodySize   = 15
	officialDetailSmallSize  = 14
	officialDetailLineH      = 1.6
	officialDetailChevronUp  = "chevron-up"
	officialDetailChevronDn  = "chevron-down"
	officialDetailChevronSz  = 14
	officialDetailHexIcon    = 48
	officialDetailHexIconSm  = 28
	officialDetailHexDesc    = 96
	officialDetailHexLevel   = "强化等级 "
	officialDetailHexEmpty   = "暂无说明"
	officialDetailHexMore    = "点击查看完整数据"
	officialDetailHexGap     = 6
	officialDetailHexPad     = 6
	officialDetailHexRad     = 8
	officialDetailHexNameW   = 96
	officialDetailHexPreGap  = 10
	officialDetailFavIcon    = 16
)

const (
	officialHexTitleTail       = "推荐"
	officialHexEquipTail       = "与装备"
	officialHexSeePrefix       = "查看"
	officialNoStageHintTail    = "推荐。"
	officialNoStageWithCode    = "这套阵容还没有提供分阶段站位，可以先看下方的阵容码与右侧的"
	officialNoStageWithoutCode = "这套阵容还没有提供分阶段站位，可以先看右侧的"
)

type officialFavorite struct {
	Favorited func() bool
	Toggle    func()
}

func officialFavoriteButton(favorite officialFavorite) ui.Element {
	return ui.ButtonBase().Style(s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.AlignSelf(s.Center),
		s.Gap(6),
		s.Padding(6, 14),
		s.Radius(10),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
		s.Hover(s.BorderColor(s.Palette.Accent)),
		s.Pressed(s.BorderColor(s.Palette.AccentPressed)),
	)).Label(func() string {
		if favorite.Favorited() {
			return officialDetailFavOnA11y
		}
		return officialDetailFavAddA11y
	}).OnClick(favorite.Toggle).Children(func() {
		ui.DynamicOn(favorite.Favorited, func(favorited bool) {
			glyphName := officialDetailFavPlus
			text := officialDetailFavAdd
			if favorited {
				glyphName = officialDetailFavCheck
				text = officialDetailFavOn
			}
			ui.Icon(icon.Must(glyphName)).Style(s.Of(
				s.Width(officialDetailFavIcon),
				s.Height(officialDetailFavIcon),
				s.NoShrink(true),
				s.TextColor(s.Palette.Text),
			))
			ui.Text(text).Style(s.Of(
				s.NoShrink(true),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
		})
	})
}

type officialDetailKey struct {
	Lineups *data.LineupResult
	Err     error
	Season  *data.OfficialSeason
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

func officialStrategyToggle(title string, open *ui.Signal[bool]) ui.Element {
	return ui.ButtonBase().Style(s.Of(
		s.NoShrink(true),
		s.Gap(4),
		s.Padding(4, 6),
		s.Radius(8),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)).Label(func() string {
		if open.Get() {
			return officialDetailCollapse + title
		}
		return officialDetailExpand + title
	}).Expanded(open).OnClick(func() {
		open.Set(!open.Peek())
	}).Children(func() {
		ui.DynamicOn(func() bool { return open.Get() }, func(opened bool) {
			glyphName := officialDetailChevronDn
			text := officialDetailExpand
			if opened {
				glyphName = officialDetailChevronUp
				text = officialDetailCollapse
			}
			ui.Icon(icon.Must(glyphName)).Style(s.Of(
				s.Width(officialDetailChevronSz),
				s.Height(officialDetailChevronSz),
				s.NoShrink(true),
				s.TextColor(s.Palette.TextMuted),
			))
			ui.Text(text).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
	})
}

func officialStrategyCard(title string, text string) ui.Element {
	open := ui.NewSignal(false)
	body := strings.TrimSpace(text)
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.MinWidth(officialDetailCardMin), s.Grow(1), s.Gap(8), s.Padding(16)},
		Children: func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))).Children(func() {
				ui.Text(title).Role(ui.RoleHeading).Style(s.Of(
					s.Grow(1),
					s.MinWidth(0),
					s.FontSize(officialDetailSmallSize),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				if body != "" {
					officialStrategyToggle(title, open)
				}
			})
			if body == "" {
				ui.Text(officialDetailEmptyText).Style(s.Of(
					s.FontSize(officialDetailBodySize),
					s.LineHeight(officialDetailLineH),
					s.TextColor(s.Palette.TextMuted),
				))
				return
			}
			ui.DynamicOn(func() bool { return open.Get() }, func(opened bool) {
				shown := officialStrategySummary(body)
				attrs := []s.Attr{s.TextColor(s.Palette.TextMuted)}
				if opened {
					shown = body
					attrs = append(attrs,
						s.FontSize(officialDetailBodySize),
						s.LineHeight(officialDetailLineH),
					)
				} else {
					attrs = append(attrs, s.FontSize(officialDetailSmallSize), s.SingleLine(true))
				}
				ui.Text(shown).Style(s.Of(attrs...))
			})
		},
	})
}

func officialHexLevel(entry data.OfficialSeasonEntry) string {
	if level := strings.TrimSpace(entry.Str("level")); level != "" {
		return officialDetailHexLevel + level
	}
	return platformHexLabel()
}

func officialHexPreview(hexID string, season *data.OfficialSeason) func() {
	name := components.OfficialHexName(season, hexID)
	picture := components.OfficialHexIcon(season, hexID)
	level := officialHexLevel(data.HexEntry(season, hexID, name))
	description := data.HexDescription(data.HexEntry(season, hexID, name))
	showDesc := description != "" || !platformTft()
	if description == "" {
		description = officialDetailHexEmpty
	} else {
		description = data.ShortenText(description, officialDetailHexDesc)
	}
	return func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(officialDetailHexPreGap))).Children(func() {
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(12))).Children(func() {
				components.GameIcon(components.IconProps{Name: name, Picture: picture, Size: officialDetailHexIcon})
				ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
					ui.Text(name).Style(s.Of(
						s.FontSize(officialDetailSmallSize),
						s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.Text),
						s.SingleLine(true),
					))
					ui.Text(level).Style(s.Of(
						s.FontSize(12),
						s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true),
					))
				})
			})
			if showDesc {
				ui.Text(description).Style(s.Of(
					s.Width(s.Fill),
					s.FontSize(12),
					s.LineHeight(officialDetailLineH),
					s.TextColor(s.Palette.TextMuted),
				))
			}
			ui.Text(officialDetailHexMore).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		})
	}
}

func officialHexChip(hexID string, season *data.OfficialSeason) ui.Element {
	name := components.OfficialHexName(season, hexID)
	picture := components.OfficialHexIcon(season, hexID)
	ref := components.EntityRef{Kind: components.EntityHex, ID: hexID, Name: name, Picture: picture}
	anchor := ui.Row().Style(s.Of(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(officialDetailHexGap),
		s.Padding(officialDetailHexPad),
		s.Radius(officialDetailHexRad),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)).Label(officialHexSeePrefix + platformHexLabel() + name).OnClick(func() {
		components.OpenEntity(ref)
	}).Children(func() {
		components.GameIcon(components.IconProps{Name: name, Picture: picture, Size: officialDetailHexIconSm})
		ui.Text(name).Style(s.Of(
			s.MaxWidth(officialDetailHexNameW),
			s.FontSize(12),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
	})
	return components.HoverCard(components.HoverCardProps{
		Label:   name,
		Anchor:  anchor,
		Side:    ui.SideTop,
		Align:   s.Start,
		Content: officialHexPreview(hexID, season),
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

func officialStageRegion(levels []components.LineupLevel, season *data.OfficialSeason, level *ui.Signal[string], emptyHint string) {
	ui.DynamicOn(func() string {
		if level == nil {
			return ""
		}
		return level.Get()
	}, func(selected string) {
		label := officialLevelLabel(officialAvailableLevels(levels), selected)
		officialStagePanel(levels, label, season, level, emptyHint)
	})
}

func officialStagePanel(levels []components.LineupLevel, label string, season *data.OfficialSeason, level *ui.Signal[string], emptyHint string) ui.Element {
	available := officialAvailableLevels(levels)
	labels := officialLevelLabels(available)
	units := officialDetailSource(available, label, season)
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Gap(12), s.Padding(16)},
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
						ui.Text(emptyHint).Style(s.Of(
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

type officialStrategySection struct {
	Title string
	Text  string
}

func officialStrategyTexts(texts []string) []string {
	kept := make([]string, 0, len(texts))
	for _, text := range texts {
		if strings.TrimSpace(text) != "" {
			kept = append(kept, text)
		}
	}
	return kept
}

func officialStrategySections(lineup data.OfficialLineup) []officialStrategySection {
	detail := lineup.Detail
	place := officialStrategyTexts([]string{detail.LocationInfo, detail.EnemyInfo})
	hexEquip := officialStrategyTexts([]string{detail.HexInfo, detail.EquipmentInfo})
	sections := []officialStrategySection{
		{officialDetailEarly, detail.EarlyInfo},
		{officialDetailTime, detail.DTime},
		{officialDetailPlace, strings.Join(place, "\n\n")},
		{platformHexLabel() + officialHexEquipTail, strings.Join(hexEquip, "\n\n")},
	}
	if !platformTft() {
		return sections
	}
	kept := make([]officialStrategySection, 0, len(sections))
	for _, section := range sections {
		if strings.TrimSpace(section.Text) == "" {
			continue
		}
		kept = append(kept, section)
	}
	return kept
}

func officialGuideSection(sections []officialStrategySection) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		components.SectionHeader(components.SectionHeaderProps{Title: officialDetailGuide})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
			for _, section := range sections {
				officialStrategyCard(section.Title, section.Text)
			}
		})
	})
}

func officialDetailMeta(lineup *data.OfficialLineup) string {
	if lineup == nil {
		return officialDetailWaiting
	}
	tft := platformTft()
	parts := make([]string, 0, 3)
	if stamp := components.TimeShort(lineup.RelTime); stamp != "—" || !tft {
		parts = append(parts, stamp)
	}
	if tft && lineup.Author != "" {
		parts = append(parts, lineup.Author)
	}
	like := lineup.Like.Float()
	if !tft || like > 0 {
		parts = append(parts, officialLikePrefix+components.FormatInt(&like))
	}
	return strings.Join(parts, " · ")
}

func officialDetailHeader(lineup *data.OfficialLineup, title string, back func(), copy func(), favorite officialFavorite) ui.Element {
	name := title
	code := ""
	if lineup != nil {
		if lineup.Name != "" {
			name = lineup.Name
		}
		code = lineup.ShareCode
	}
	if name == "" {
		name = officialDetailBack
	}
	meta := officialDetailMeta(lineup)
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
			if meta != "" {
				ui.Text(meta).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
			}
		})
		if code != "" {
			ui.Row().Style(s.Of(s.NoShrink(true))).Children(func() {
				button.Outline(officialDetailCopyLabel, copy)
			})
		}
		if lineup != nil && favorite.Favorited != nil {
			officialFavoriteButton(favorite)
		}
	})
}

func officialDetailShowCode(lineup data.OfficialLineup) bool {
	if !platformTft() {
		return true
	}
	return strings.TrimSpace(lineup.ShareCode) != ""
}

func officialNoStageHint(lineup data.OfficialLineup) string {
	head := officialNoStageWithoutCode
	if officialDetailShowCode(lineup) {
		head = officialNoStageWithCode
	}
	return head + platformHexLabel() + officialNoStageHintTail
}

func officialCodePanel(lineup data.OfficialLineup, copy func()) ui.Element {
	return components.Panel(components.PanelProps{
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
}

func officialHexVisible(ids []string) bool {
	return len(ids) > 0 || !platformTft()
}

func officialHexPanel(lineup data.OfficialLineup, season *data.OfficialSeason) ui.Element {
	recommended := components.LineupHexIDs(lineup)
	replaceable := components.LineupReplaceHexIDs(lineup)
	return components.Panel(components.PanelProps{
		Extra: []s.Attr{s.Gap(12), s.Padding(16)},
		Children: func() {
			components.SectionHeader(components.SectionHeaderProps{Title: platformHexLabel() + officialHexTitleTail})
			if officialHexVisible(recommended) {
				officialHexGroup(officialDetailHexRecomm, recommended, season)
			}
			if officialHexVisible(replaceable) {
				officialHexGroup(officialDetailHexSwap, replaceable, season)
			}
		},
	})
}

func officialDetailBody(lineup data.OfficialLineup, season *data.OfficialSeason, level *ui.Signal[string], copy func()) {
	levels := components.LineupLevels(lineup)
	emptyHint := officialNoStageHint(lineup)
	ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(16), s.Padding(16, 24, 24, 24))).Children(func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
				ui.Column().Style(s.Of(s.MinWidth(officialDetailStageMin), s.Grow(1), s.Gap(16))).Children(func() {
					officialStageRegion(levels, season, level, emptyHint)
					if officialDetailShowCode(lineup) {
						officialCodePanel(lineup, copy)
					}
				})
				ui.Column().Style(s.Of(s.Width(officialDetailSideW), s.NoShrink(true), s.Gap(16))).Children(func() {
					officialHexPanel(lineup, season)
				})
			})
			if sections := officialStrategySections(lineup); len(sections) > 0 {
				officialGuideSection(sections)
			}
		})
	})
}

func officialLineupCode(lineup data.OfficialLineup) string {
	if lineup.ShareCode == "" {
		return officialDetailCodeNone
	}
	return lineup.ShareCode
}

func officialDetailState(current officialDetailKey, lineupID string, title string, level *ui.Signal[string], a *app.App, reload func(), copy func(), favorite officialFavorite) {
	found := officialLineupOf(current.Lineups, lineupID)
	officialDetailHeader(found, title, a.Official, copy, favorite)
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
		return data.PlatformOfficialLineups(ctx, "")
	})
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	var level *ui.Signal[string]
	stateKey := func() officialDetailKey {
		return officialDetailKey{
			Lineups: lineups.loaded(),
			Err:     lineups.failed(),
			Season:  deref(season.loaded()),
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
	store := app.Favorites()
	favorite := officialFavorite{
		Favorited: func() bool {
			list := store.Signal().Get()
			if list == nil {
				return false
			}
			for _, item := range list.Official {
				if item.LineupID == lineupID {
					return true
				}
			}
			return false
		},
		Toggle: func() {
			found := officialLineupOf(lineups.loaded(), lineupID)
			if found == nil || found.Name == "" {
				return
			}
			if store.ToggleOfficial(app.FavoriteOfficial{LineupID: lineupID, Name: found.Name}) {
				ui.Current().Toast(officialDetailFavToastOn)
				return
			}
			ui.Current().Toast(officialDetailFavOff)
		},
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
			officialDetailState(current, lineupID, title, level, a, lineups.reload, copyCode, favorite)
		})
	})
}
