package pages

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	compDetailWaiting   = "正在读取阵容详情…"
	compUnknown         = "—"
	compHeroTop         = 6
	compPieceTop        = 8
	compBuildGroupTop   = 4
	compBuildPerGroup   = 2
	compBuildHeroTop    = 8
	compBuildPeopleMin  = 6
	compDescMax         = 4
	compDetailCopyLabel = "复制阵容码"
	compDetailCopyOK    = "已复制阵容码"
	compDetailCopyEmpty = "复制失败，请手动选择阵容码"
	compDetailBackPre   = "返回"

	compDetailShortPre  = "样本不足（仅 "
	compDetailShortTail = " 场），已从榜单隐藏"

	compDetailFavoriteLabel   = "收藏"
	compDetailUnfavoriteLabel = "取消收藏"
)

type asyncKey[T any] struct {
	Value *T
	Err   error
}

func asyncKeyOf[T any](r *resource[T]) asyncKey[T] {
	return asyncKey[T]{Value: r.loaded(), Err: r.failed()}
}

func compPanel(grow float32, minWidth float32, gap float32, children func()) ui.Element {
	attrs := []s.Attr{s.Gap(gap), s.Padding(16)}
	if grow > 0 {
		attrs = append(attrs, s.Grow(grow))
	}
	if minWidth > 0 {
		attrs = append(attrs, s.MinWidth(minWidth))
	}
	return components.Panel(components.PanelProps{Extra: attrs, Children: children})
}

func compSectionLoading(label string) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(16, 0),
	)).Children(func() {
		feedback.Spin(label, feedback.SpinOptions{})
	})
}

func compSectionFailed(message string, retry func()) ui.Element {
	return components.EmptyHint(components.EmptyHintProps{
		Text: message,
		Action: func() {
			button.Outline("重试", retry)
		},
	})
}

func compDetailTone(value *float64) components.StatTone {
	if value == nil {
		return components.ToneDefault
	}
	if *value < 3.5 {
		return components.ToneUp
	}
	if *value > 4.5 {
		return components.ToneDown
	}
	return components.ToneDefault
}

func compTraitChip(trait data.TraitRef, season *data.OfficialSeason) ui.Element {
	return ui.Row().Style(s.Of(
		s.Align(s.Center),
		s.Gap(6),
		s.Padding(4, 8),
		s.Radius(999),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
	)).Children(func() {
		components.EntityHover(components.EntityHoverProps{
			Season: season,
			Entity: components.EntityRef{Kind: components.EntityTrait, ID: string(trait.ID), Name: trait.Name},
			Trigger: func() {
				components.TraitIcon(components.IconProps{
					Name:    trait.Name,
					Picture: components.CompTraitPicture(string(trait.ID), season),
					Size:    22,
				})
			},
		})
		ui.Text(trait.Name).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.Text)))
	})
}

type compFavorite struct {
	Favorited func() bool
	Toggle    func()
}

func compDetailHeader(state compDetailKey, title string, backLabel string, onBack func(), onCopy func(), favorite compFavorite) ui.Element {
	name := title
	meta := compDetailWaiting
	code := ""
	tier := ""
	if comp := state.Detail; comp != nil {
		if comp.Name != "" {
			name = comp.Name
		}
		tier = comp.Tier
		code = comp.GameCode
		meta = components.FormatCompact(comp.SampleCount.Ptr()) + " 场"
	}
	if name == "" {
		name = "阵容详情"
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
		button.IconButton(backLabel, "chevron-left", onBack)
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
				ui.Text(name).Style(s.Of(
					s.FontSize(20),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
				if tier != "" {
					components.TierBadge(components.TierBadgeProps{Tier: tier, Size: 30})
				}
			})
			ui.Text(meta).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
		})
		if code != "" {
			ui.Row().Style(s.Of(s.NoShrink(true))).Children(func() {
				button.Outline(compDetailCopyLabel, onCopy)
			})
		}
		if favorite.Favorited != nil {
			ui.Row().Style(s.Of(s.NoShrink(true))).Children(func() {
				ui.DynamicOn(favorite.Favorited, func(favorited bool) {
					label := compDetailFavoriteLabel
					if favorited {
						label = compDetailUnfavoriteLabel
					}
					button.Ghost(label, favorite.Toggle)
				})
			})
		}
	})
}

func compDetailShortAlert(comp data.CompDetail) ui.Element {
	text := compDetailShortPre + components.FormatCompact(comp.SampleCount.Ptr()) + compDetailShortTail
	return ui.Row().Style(s.Of(s.Width(s.Fill))).Children(func() {
		feedback.Alert(feedback.ToneWarning, text, "")
	})
}

func compStatStrip(comp data.CompDetail) ui.Element {
	avg := comp.AvgPlacement.Ptr()
	return components.StatStrip(components.StatStripProps{Items: []components.StatStripItem{
		{Label: "平均排名", Value: components.FormatNumber(avg), Tone: compDetailTone(avg)},
		{Label: "前四率", Value: components.FormatPercent(comp.Top4Rate.Ptr())},
		{Label: "登顶率", Value: components.FormatPercent(comp.TopRate.Ptr())},
		{Label: "出场率", Value: components.FormatPlayRate(comp.PickRate.Ptr())},
		{Label: "场次", Value: components.FormatCompact(comp.SampleCount.Ptr())},
	}})
}

func compBoardUnits(comp data.CompDetail, season *data.OfficialSeason, key asyncKey[map[string]string]) []components.BoardUnit {
	units := components.BoardUnitsFromComp(comp, season)
	if key.Value != nil {
		return components.WithBoardPositions(units, *key.Value)
	}
	if key.Err != nil || !platformTft() {
		return components.WithBoardPositions(units, nil)
	}
	return nil
}

func compBoardPanel(comp data.CompDetail, season *data.OfficialSeason, positions *resource[map[string]string]) ui.Element {
	return compPanel(0, 0, 12, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "站位棋盘"})
		ui.DynamicOn(func() asyncKey[map[string]string] { return asyncKeyOf(positions) }, func(key asyncKey[map[string]string]) {
			components.Board(components.BoardProps{
				Units:  compBoardUnits(comp, season, key),
				Season: season,
			})
		})
		ui.Text("描边表示费用 · 角标为推荐装备").Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
	})
}

func compRosterPanel(comp data.CompDetail, season *data.OfficialSeason) ui.Element {
	gearMap := components.GearByCompHero(comp.Equips)
	return compPanel(0, 0, 12, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "英雄与装备"})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(8))).Children(func() {
			for _, hero := range components.HeroSort(comp.Heroes) {
				compRosterCell(hero, gearMap, season)
			}
		})
	})
}

func compRosterCell(hero data.HeroRef, gearMap map[string][]string, season *data.OfficialSeason) ui.Element {
	gears := components.HeroGears(hero, gearMap, season)
	price := compUnknown
	if hero.Price.Valid {
		price = strconv.Itoa(int(hero.Price.Float())) + "费"
	}
	return ui.Row().Style(s.Of(
		s.MinWidth(190),
		s.Grow(1),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(8),
		s.Radius(10),
		s.Background(s.Palette.Background),
	)).Children(func() {
		components.EntityHover(components.EntityHoverProps{
			Season: season,
			Entity: components.EntityRef{
				Kind:    components.EntityHero,
				ID:      string(hero.HeroID),
				Name:    hero.HeroName,
				Picture: components.CompHeroPicture(hero, season),
				Price:   int(hero.Price.Float()),
			},
			Trigger: func() {
				components.HeroPortrait(components.HeroPortraitProps{
					Name:    hero.HeroName,
					Picture: components.CompHeroPicture(hero, season),
					Price:   int(hero.Price.Float()),
					Star:    int(hero.HeroStarNum.Float()),
					Items:   gears,
					Size:    44,
				})
			},
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(hero.HeroName).Style(s.Of(
				s.FontSize(14),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(6))).Children(func() {
				ui.Text(price).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
				if hero.HeroStarNum.Valid {
					ui.Text(strconv.Itoa(int(hero.HeroStarNum.Float())) + "星").Style(s.Of(
						s.FontSize(12),
						s.TextColor(s.Palette.TextMuted),
					))
				}
				if hero.IsCarry {
					ui.Text("主C").Style(s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(app.Tokens.Gold)))
				} else if hero.IsSubCarry {
					ui.Text("副C").Style(s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted)))
				}
			})
			ui.Text(compGearNames(gears)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
	})
}

func compGearNames(gears []components.GearRef) string {
	names := make([]string, 0, len(gears))
	for _, gear := range gears {
		if gear.Name != "" {
			names = append(names, gear.Name)
		}
	}
	if len(names) == 0 {
		return "暂无推荐装备"
	}
	return strings.Join(names, " · ")
}

func compTraitPanel(comp data.CompDetail, season *data.OfficialSeason) ui.Element {
	return compPanel(0, 0, 10, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "羁绊"})
		if len(comp.Traits) == 0 {
			components.EmptyHint(components.EmptyHintProps{Text: "暂无羁绊数据"})
			return
		}
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(8))).Children(func() {
			for _, trait := range comp.Traits {
				compTraitChip(trait, season)
			}
		})
	})
}

func compDistPanel(comp data.CompDetail) ui.Element {
	return compPanel(0, 0, 8, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "名次分布"})
		components.DistributionBars(components.DistributionBarsProps{
			Entries:     comp.PlacementDistribution,
			SampleCount: comp.SampleCount.Ptr(),
		})
	})
}

func compCodePanel(comp data.CompDetail, onCopy func()) ui.Element {
	return compPanel(0, 0, 8, func() {
		components.SectionHeader(components.SectionHeaderProps{
			Title:  "阵容码",
			Action: func() { button.Outline("复制", onCopy) },
		})
		ui.Box().Style(s.Of(
			s.Width(s.Fill),
			s.Padding(8, 12),
			s.Radius(10),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Background(s.Palette.Background),
		)).Children(func() {
			ui.Text(comp.GameCode).Style(s.Of(
				s.FontSize(14),
				s.TextColor(s.Palette.Text),
			))
		})
	})
}

func compDetailHeroRow(hero data.CompHeroStat, season *data.OfficialSeason) ui.Element {
	price := compUnknown
	if hero.Price.Valid {
		price = strconv.Itoa(int(hero.Price.Float())) + "费"
	}
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(8, 0),
		s.BorderWidth(s.Pad(0, 0, 1, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		components.EntityHover(components.EntityHoverProps{
			Season: season,
			Entity: components.EntityRef{
				Kind:    components.EntityHero,
				ID:      string(hero.HeroID),
				Name:    hero.HeroName,
				Picture: components.CompHeroPicture(hero.HeroRef, season),
				Price:   int(hero.Price.Float()),
			},
			Trigger: func() {
				components.HeroPortrait(components.HeroPortraitProps{
					Name:    hero.HeroName,
					Picture: components.CompHeroPicture(hero.HeroRef, season),
					Price:   int(hero.Price.Float()),
					Star:    int(hero.HeroStarNum.Float()),
					Size:    30,
				})
			},
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(hero.HeroName).Style(s.Of(
				s.FontSize(14),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Text(components.CompHeroLabel(hero) + " · " + price).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		})
		for _, cell := range []string{
			components.FormatCompact(hero.SampleCount.Ptr()),
			compShareRate(hero.PlayRate.Ptr()),
			components.FormatNumber(hero.AvgPlacement.Ptr()),
			components.FormatPercent(hero.Top4Rate.Ptr()),
		} {
			ui.Text(cell).Style(s.Of(
				s.Width(56),
				s.NoShrink(true),
				s.TextAlign(s.End),
				s.FontSize(14),
				s.TextColor(s.Palette.Text),
			))
		}
	})
}

func compHeroPanel(res *resource[data.CompHeroesPiece], season *resource[*data.OfficialSeason]) ui.Element {
	return compPanel(1, 340, 12, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "英雄数据"})
		ui.DynamicOn(func() asyncKey[data.CompHeroesPiece] { return asyncKeyOf(res) }, func(key asyncKey[data.CompHeroesPiece]) {
			state := deref(season.loaded())
			switch {
			case key.Err != nil:
				compSectionFailed("英雄统计暂不可用", res.reload)
			case key.Value == nil:
				compSectionLoading("英雄数据加载中")
			default:
				heroes := make([]data.CompHeroStat, len(key.Value.Heroes))
				copy(heroes, key.Value.Heroes)
				sort.SliceStable(heroes, func(i, j int) bool {
					return numberOr(heroes[i].SampleCount, -1) > numberOr(heroes[j].SampleCount, -1)
				})
				if len(heroes) > compHeroTop {
					heroes = heroes[:compHeroTop]
				}
				if len(heroes) == 0 {
					components.EmptyHint(components.EmptyHintProps{Text: "这个阵容暂时没有英雄统计"})
					return
				}
				compHeroHeaderRow()
				for _, hero := range heroes {
					compDetailHeroRow(hero, state)
				}
			}
		})
	})
}

func compShareRate(value *float64) string {
	if value == nil || math.IsNaN(*value) {
		return compUnknown
	}
	clamped := min(max(*value, 0), 100)
	return components.FormatPercent(&clamped)
}

func compHeroHeaderRow() {
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))).Children(func() {
		ui.Text("英雄").Style(s.Of(s.Grow(1), s.MinWidth(0), s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		for _, title := range []string{"场次", "阵内占比", "均排", "前四"} {
			ui.Text(title).Style(s.Of(
				s.Width(56),
				s.NoShrink(true),
				s.TextAlign(s.End),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		}
	})
}

func compHexPanel(res *resource[data.CompHexesPiece], season *resource[*data.OfficialSeason]) ui.Element {
	return compPanel(1, 340, 12, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "海克斯推荐"})
		ui.DynamicOn(func() asyncKey[data.CompHexesPiece] { return asyncKeyOf(res) }, func(key asyncKey[data.CompHexesPiece]) {
			state := deref(season.loaded())
			switch {
			case key.Err != nil:
				compSectionFailed("海克斯推荐暂不可用", res.reload)
			case key.Value == nil:
				compSectionLoading("海克斯推荐加载中")
			default:
				hexes := make([]data.CompHexStat, len(key.Value.Hexes))
				copy(hexes, key.Value.Hexes)
				sort.SliceStable(hexes, func(i, j int) bool {
					return numberOr(hexes[i].SampleCount, -1) > numberOr(hexes[j].SampleCount, -1)
				})
				if len(hexes) > compPieceTop {
					hexes = hexes[:compPieceTop]
				}
				if len(hexes) == 0 {
					components.EmptyHint(components.EmptyHintProps{Text: "这个阵容暂时没有海克斯推荐"})
					return
				}
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(8))).Children(func() {
					for _, hex := range hexes {
						compHexCell(hex, state)
					}
				})
			}
		})
	})
}

func compHexCell(hex data.CompHexStat, season *data.OfficialSeason) ui.Element {
	rounds := strings.Join(hex.Rounds, " / ")
	if rounds == "" {
		rounds = "阶段未知"
	}
	return ui.Row().Style(s.Of(
		s.MinWidth(250),
		s.Grow(1),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(8),
		s.Radius(10),
		s.Background(s.Palette.Background),
	)).Children(func() {
		components.EntityHover(components.EntityHoverProps{
			Season: season,
			Entity: components.EntityRef{Kind: components.EntityHex, ID: string(hex.HexID), Name: hex.Name, Picture: hex.Icon},
			Trigger: func() {
				components.GameIcon(components.IconProps{Name: hex.Name, Picture: hex.Icon, Size: 36})
			},
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(hex.Name).Style(s.Of(
				s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true),
			))
			ui.Text(rounds + " · 均排 " + components.FormatNumber(hex.AvgPlacement.Ptr())).Style(s.Of(
				s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
			))
		})
		ui.Column().Style(s.Of(s.NoShrink(true), s.Align(s.End), s.Gap(2))).Children(func() {
			ui.Text(compShareRate(hex.PlayRate.Ptr())).Style(s.Of(
				s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
			))
			ui.Text("阵内占比").Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		})
	})
}

func compEquipPanel(res *resource[data.CompEquipsPiece], season *resource[*data.OfficialSeason]) ui.Element {
	return compPanel(1, 340, 12, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "装备排行"})
		ui.DynamicOn(func() asyncKey[data.CompEquipsPiece] { return asyncKeyOf(res) }, func(key asyncKey[data.CompEquipsPiece]) {
			state := deref(season.loaded())
			switch {
			case key.Err != nil:
				compSectionFailed("装备排行暂不可用", res.reload)
			case key.Value == nil:
				compSectionLoading("装备排行加载中")
			default:
				equips := make([]data.CompEquipStat, len(key.Value.Equips))
				copy(equips, key.Value.Equips)
				sort.SliceStable(equips, func(i, j int) bool {
					return numberOr(equips[i].SampleCount, -1) > numberOr(equips[j].SampleCount, -1)
				})
				if len(equips) > compPieceTop {
					equips = equips[:compPieceTop]
				}
				if len(equips) == 0 {
					components.EmptyHint(components.EmptyHintProps{Text: "这个阵容暂时没有装备排行"})
					return
				}
				ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(8))).Children(func() {
					for _, equip := range equips {
						compEquipCell(equip, state)
					}
				})
			}
		})
	})
}

func compEquipCell(equip data.CompEquipStat, season *data.OfficialSeason) ui.Element {
	kind := equip.Type
	if kind == "" {
		kind = "装备"
	}
	return ui.Row().Style(s.Of(
		s.MinWidth(250),
		s.Grow(1),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(8),
		s.Radius(10),
		s.Background(s.Palette.Background),
	)).Children(func() {
		components.EntityHover(components.EntityHoverProps{
			Season: season,
			Entity: components.EntityRef{Kind: components.EntityEquip, ID: string(equip.EquipID), Name: equip.Name, Picture: equip.Picture},
			Trigger: func() {
				components.GameIcon(components.IconProps{Name: equip.Name, Picture: equip.Picture, Size: 36})
			},
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(equip.Name).Style(s.Of(
				s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true),
			))
			ui.Text(kind + " · 均排 " + components.FormatNumber(equip.AvgPlacement.Ptr())).Style(s.Of(
				s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
			))
		})
		ui.Column().Style(s.Of(s.NoShrink(true), s.Align(s.End), s.Gap(2))).Children(func() {
			ui.Text(compShareRate(equip.PlayRate.Ptr())).Style(s.Of(
				s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
			))
			ui.Text("阵内占比 · " + components.FormatCompact(equip.SampleCount.Ptr()) + " 场").Style(s.Of(
				s.FontSize(12), s.TextColor(s.Palette.TextMuted),
			))
		})
	})
}

type compBuildGroup struct {
	People int
	Builds []data.BattleBuild
}

func compBuildGroups(groups []data.BattleBuildGroup) []compBuildGroup {
	withBuilds := make([]data.BattleBuildGroup, 0, len(groups))
	for _, group := range groups {
		if len(group.Builds) > 0 {
			withBuilds = append(withBuilds, group)
		}
	}
	filtered := make([]data.BattleBuildGroup, 0, len(withBuilds))
	for _, group := range withBuilds {
		if group.PeopleNum >= compBuildPeopleMin {
			filtered = append(filtered, group)
		}
	}
	chosen := filtered
	if len(chosen) == 0 {
		chosen = withBuilds
	}
	sort.SliceStable(chosen, func(i, j int) bool { return chosen[i].PeopleNum > chosen[j].PeopleNum })
	if len(chosen) > compBuildGroupTop {
		chosen = chosen[:compBuildGroupTop]
	}
	out := make([]compBuildGroup, 0, len(chosen))
	for _, group := range chosen {
		builds := make([]data.BattleBuild, len(group.Builds))
		copy(builds, group.Builds)
		sort.SliceStable(builds, func(i, j int) bool {
			return numberOr(builds[i].SampleCount, -1) > numberOr(builds[j].SampleCount, -1)
		})
		if len(builds) > compBuildPerGroup {
			builds = builds[:compBuildPerGroup]
		}
		out = append(out, compBuildGroup{People: int(group.PeopleNum), Builds: builds})
	}
	return out
}

func compBuildPanel(res *resource[[]data.BattleBuildGroup], season *resource[*data.OfficialSeason]) ui.Element {
	return compPanel(1, 340, 12, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "阶段构筑"})
		ui.DynamicOn(func() asyncKey[[]data.BattleBuildGroup] { return asyncKeyOf(res) }, func(key asyncKey[[]data.BattleBuildGroup]) {
			state := deref(season.loaded())
			switch {
			case key.Err != nil:
				compSectionFailed("阶段构筑暂不可用", res.reload)
			case key.Value == nil:
				compSectionLoading("阶段构筑加载中")
			default:
				groups := compBuildGroups(*key.Value)
				if len(groups) == 0 {
					components.EmptyHint(components.EmptyHintProps{Text: "这个阵容暂时没有阶段构筑"})
					return
				}
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(12))).Children(func() {
					for _, group := range groups {
						compBuildGroupView(group, state)
					}
				})
			}
		})
	})
}

func compBuildGroupView(group compBuildGroup, season *data.OfficialSeason) ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween))).Children(func() {
			ui.Text(strconv.Itoa(group.People) + " 人成型").Style(s.Of(
				s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
			))
			ui.Text(strconv.Itoa(len(group.Builds)) + " 套构筑").Style(s.Of(
				s.FontSize(12), s.TextColor(s.Palette.TextMuted),
			))
		})
		for _, build := range group.Builds {
			compBuildRow(build, season)
		}
	})
}

func compBuildRow(build data.BattleBuild, season *data.OfficialSeason) ui.Element {
	heroes := build.Heroes
	if len(heroes) > compBuildHeroTop {
		heroes = heroes[:compBuildHeroTop]
	}
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(8),
		s.Radius(10),
		s.Background(s.Palette.Background),
	)).Children(func() {
		ui.Row().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Wrap(true), s.Align(s.End), s.Gap(4))).Children(func() {
			for _, hero := range heroes {
				compBuildHero(hero, season)
			}
		})
		ui.Column().Style(s.Of(s.NoShrink(true), s.Align(s.End), s.Gap(2))).Children(func() {
			ui.Text(components.FormatPercent(build.WinRate.Ptr())).Style(s.Of(
				s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
			))
			ui.Text("前四率 · " + components.FormatCompact(build.SampleCount.Ptr()) + " 场").Style(s.Of(
				s.FontSize(12), s.TextColor(s.Palette.TextMuted),
			))
		})
	})
}

func compBuildHero(hero data.BattleBuildHero, season *data.OfficialSeason) ui.Element {
	id := string(hero.HeroID)
	entry := components.HeroSeasonEntry(season, id)
	name := components.OfficialHeroName(season, id)
	picture := components.HeroPicture(season, id)
	return ui.Box().Style(s.Of(s.NoShrink(true))).Label(name).Children(func() {
		components.EntityHover(components.EntityHoverProps{
			Season: season,
			Entity: components.EntityRef{
				Kind:    components.EntityHero,
				ID:      id,
				Name:    name,
				Picture: picture,
				Price:   int(entry.Num("price")),
			},
			Trigger: func() {
				components.HeroPortrait(components.HeroPortraitProps{
					Name:    name,
					Picture: picture,
					Price:   int(entry.Num("price")),
					Star:    int(hero.HeroStarNum.Float()),
					Size:    28,
				})
			},
		})
	})
}

func compTrendPanel(res *resource[data.CompTrendPiece]) ui.Element {
	return compPanel(0, 0, 12, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "近况趋势"})
		ui.DynamicOn(func() asyncKey[data.CompTrendPiece] { return asyncKeyOf(res) }, func(key asyncKey[data.CompTrendPiece]) {
			switch {
			case key.Err != nil:
				compSectionFailed("趋势数据暂不可用", res.reload)
			case key.Value == nil:
				compSectionLoading("趋势数据加载中")
			default:
				components.TrendBars(components.TrendBarsProps{Points: key.Value.Trend})
			}
		})
	})
}

func compDescPanel(comp data.CompDetail) ui.Element {
	return compPanel(0, 0, 8, func() {
		components.SectionHeader(components.SectionHeaderProps{Title: "阵容说明"})
		ui.Text(comp.Desc).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
	})
}

func CompDetail(a *app.App) ui.Element {
	route := a.Current()
	compID := route.CompID
	gameVersion := route.GameVersion
	title := route.Title
	backLabel := compDetailBackPre + app.NavLabel(route.Back)
	back := func() { a.Back() }
	detail := newResource(func(ctx context.Context) (compDetailLoaded, error) {
		return compDetailFetch(ctx, compID, gameVersion)
	})
	season := newResource(func(ctx context.Context) (*data.OfficialSeason, error) {
		return data.PlatformSeason(ctx, data.PlatformQuery{})
	})
	heroes := newResource(func(ctx context.Context) (data.CompHeroesPiece, error) {
		if !platformTft() {
			return data.FetchCompHeroes(ctx, compID, gameVersion, false)
		}
		pieces, err := compDetailPieces(ctx, compID, gameVersion)
		return pieces.Heroes, err
	})
	hexes := newResource(func(ctx context.Context) (data.CompHexesPiece, error) {
		if !platformTft() {
			return data.FetchCompHexes(ctx, compID, gameVersion, false)
		}
		pieces, err := compDetailPieces(ctx, compID, gameVersion)
		return pieces.Hexes, err
	})
	equips := newResource(func(ctx context.Context) (data.CompEquipsPiece, error) {
		if !platformTft() {
			return data.FetchCompEquips(ctx, compID, gameVersion, false)
		}
		pieces, err := compDetailPieces(ctx, compID, gameVersion)
		return pieces.Equips, err
	})
	builds := newResource(func(ctx context.Context) ([]data.BattleBuildGroup, error) {
		if !platformTft() {
			return data.FetchCompBattleBuilds(ctx, compID, gameVersion, false)
		}
		pieces, err := compDetailPieces(ctx, compID, gameVersion)
		return pieces.BattleBuilds, err
	})
	trend := newResource(func(ctx context.Context) (data.CompTrendPiece, error) {
		if !platformTft() {
			return data.FetchCompTrend(ctx, compID, false)
		}
		pieces, err := compDetailPieces(ctx, compID, gameVersion)
		return pieces.Trend, err
	})
	position := newResource(func(ctx context.Context) (map[string]string, error) {
		return compDetailPositions(ctx, compID)
	})
	copyCode := func() {
		comp := compDetailValue(detail.loaded())
		if comp == nil || comp.GameCode == "" {
			ui.Current().Toast(compDetailCopyEmpty)
			return
		}
		ui.Current().WriteClipboard(comp.GameCode)
		ui.Current().Toast(compDetailCopyOK)
	}
	state := func() compDetailKey {
		loaded := detail.loaded()
		return compDetailKey{
			Detail:    compDetailValue(loaded),
			DetailErr: detail.failed(),
			Missing:   loaded != nil && loaded.Missing,
			Season:    deref(season.loaded()),
		}
	}
	store := app.Favorites()
	compKey := func() string {
		if compID != "" {
			return compID
		}
		if comp := compDetailValue(detail.loaded()); comp != nil {
			return string(comp.CompID)
		}
		return ""
	}
	favorite := compFavorite{
		Favorited: func() bool {
			list := store.Signal().Get()
			if list == nil {
				return false
			}
			id := compKey()
			for _, item := range list.Comps {
				if item.CompID == id {
					return true
				}
			}
			return false
		},
		Toggle: func() {
			comp := compDetailValue(detail.loaded())
			if comp == nil {
				return
			}
			store.ToggleComp(app.FavoriteComp{
				CompID:       compKey(),
				GameVersion:  gameVersion,
				Name:         comp.Name,
				Tier:         comp.Tier,
				AvgPlacement: comp.AvgPlacement.Ptr(),
				Top4Rate:     comp.Top4Rate.Ptr(),
				SampleCount:  comp.SampleCount.Ptr(),
			})
		},
	}
	return components.PageEnter(func() {
		ui.DynamicOn(state, func(current compDetailKey) {
			compDetailHeader(current, title, backLabel, back, copyCode, favorite)
		})
		ui.DynamicOn(func() compDetailKey { return state() }, func(current compDetailKey) {
			compDetailState(current, copyCode, detail.reload, season, heroes, hexes, equips, builds, trend, position)
		})
	})
}

func compDetailState(current compDetailKey, copyCode func(), reload func(), season *resource[*data.OfficialSeason], heroes *resource[data.CompHeroesPiece], hexes *resource[data.CompHexesPiece], equips *resource[data.CompEquipsPiece], builds *resource[[]data.BattleBuildGroup], trend *resource[data.CompTrendPiece], position *resource[map[string]string]) {
	if current.DetailErr != nil {
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Padding(16, 24, 0, 24))).Children(func() {
			pageAlert("阵容详情加载失败", current.DetailErr, reload)
		})
		return
	}
	if current.Missing {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, 24, 24, 24))).Children(func() {
			components.EmptyHint(components.EmptyHintProps{Text: compMissingTft})
		})
		return
	}
	if current.Detail == nil {
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12))).Children(func() {
			feedback.Spin("阵容详情加载中", feedback.SpinOptions{Size: feedback.SpinLarge})
			ui.Text(compDetailWaiting).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
		})
		return
	}
	compDetailBody(*current.Detail, current.Season, copyCode, season, heroes, hexes, equips, builds, trend, position)
}

type compDetailKey struct {
	Detail    *data.CompDetail
	DetailErr error
	Missing   bool
	Season    *data.OfficialSeason
}

type compDetailLoaded struct {
	Detail  *data.CompDetail
	Missing bool
}

func compDetailValue(loaded *compDetailLoaded) *data.CompDetail {
	if loaded == nil {
		return nil
	}
	return loaded.Detail
}

func compDetailRequest(compID string, gameVersion string) data.PlatformDetailRequest {
	return data.PlatformDetailRequest{
		CompID:      compID,
		GameVersion: gameVersion,
		Params:      data.TftParseParamsKey(compID).TftDetailParams,
	}
}

func compDetailFetch(ctx context.Context, compID string, gameVersion string) (compDetailLoaded, error) {
	if !platformTft() {
		comp, err := data.FetchCompDetail(ctx, compID, gameVersion, data.DefaultSetID, false)
		if err != nil {
			return compDetailLoaded{}, err
		}
		return compDetailLoaded{Detail: &comp}, nil
	}
	result, err := data.PlatformCompDetail(ctx, data.PlatformQuery{}, compDetailRequest(compID, gameVersion))
	if err != nil {
		return compDetailLoaded{}, err
	}
	if !result.Found {
		return compDetailLoaded{Missing: true}, nil
	}
	comp := result.Detail
	return compDetailLoaded{Detail: &comp}, nil
}

func compDetailPieces(ctx context.Context, compID string, gameVersion string) (data.PlatformPieces, error) {
	result, err := data.PlatformCompDetail(ctx, data.PlatformQuery{}, compDetailRequest(compID, gameVersion))
	if err != nil {
		return data.PlatformPieces{}, err
	}
	return result.Pieces, nil
}

func compDetailPositions(ctx context.Context, compID string) (map[string]string, error) {
	if !platformTft() || compID == "" {
		return nil, nil
	}
	result, err := data.PlatformCompPosition(ctx, data.PlatformQuery{}, compID)
	if err != nil {
		return nil, err
	}
	return data.TftPositionCells(result), nil
}

func compDetailBody(comp data.CompDetail, season *data.OfficialSeason, copyCode func(), seasonRes *resource[*data.OfficialSeason], heroes *resource[data.CompHeroesPiece], hexes *resource[data.CompHexesPiece], equips *resource[data.CompEquipsPiece], builds *resource[[]data.BattleBuildGroup], trend *resource[data.CompTrendPiece], position *resource[map[string]string]) {
	ui.ScrollView().Style(s.Of(s.Grow(1), s.MinHeight(0))).Children(func() {
		ui.Column().Style(s.Of(
			s.Width(s.Fill),
			s.Gap(16),
			s.Padding(16, 24, 24, 24),
		)).Children(func() {
			if data.CompShortSamples(comp.SampleCount) {
				compDetailShortAlert(comp)
			}
			compStatStrip(comp)
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
				ui.Column().Style(s.Of(s.MinWidth(420), s.Grow(1), s.Gap(16))).Children(func() {
					compBoardPanel(comp, season, position)
					compRosterPanel(comp, season)
				})
				ui.Column().Style(s.Of(s.Width(288), s.NoShrink(true), s.Gap(16))).Children(func() {
					compTraitPanel(comp, season)
					compDistPanel(comp)
					if comp.GameCode != "" {
						compCodePanel(comp, copyCode)
					}
				})
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
				compHeroPanel(heroes, seasonRes)
				compHexPanel(hexes, seasonRes)
			})
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Wrap(true), s.Gap(16), s.Align(s.Start))).Children(func() {
				compEquipPanel(equips, seasonRes)
				compBuildPanel(builds, seasonRes)
			})
			compTrendPanel(trend)
			if comp.Desc != "" {
				compDescPanel(comp)
			}
		})
	})
}
