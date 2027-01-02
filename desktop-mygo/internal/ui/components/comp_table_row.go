package components

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	CompTableRowHeight float32 = 64
	CompTableHeroLimit         = 6
	CompTableHeroWidth float32 = 46
	CompTablePortrait  float32 = 30
	CompTableGear      float32 = 14
	CompTableTrait     float32 = 22
)

var CompTableColumns = []ui.TableColumn{
	{Title: "梯队", ID: "tier", Width: 56, Fixed: true, RowHeader: true},
	{Title: "阵容", ID: "name", Width: 158},
	{Title: "英雄", ID: "heroes"},
	{Title: "羁绊", ID: "traits", Width: 104},
	{Title: "均排", ID: "avg", Width: 64, Align: s.End},
	{Title: "前四", ID: "top4", Width: 64, Align: s.End},
	{Title: "登顶", ID: "top", Width: 64, Align: s.End},
	{Title: "出场", ID: "pick", Width: 64, Align: s.End},
	{Title: "", ID: "open", Width: 44, Fixed: true, Align: s.End},
}

func CompTableCell(comp data.CompSummary, season *data.OfficialSeason, col int) ui.Element {
	switch col {
	case 0:
		return TierBadge(TierBadgeProps{Tier: comp.Tier, Size: 30})
	case 1:
		return compTableName(comp)
	case 2:
		return compTableHeroes(comp, season)
	case 3:
		return compTableTraits(comp, season)
	case 4:
		return compTableMetric(FormatNumber(comp.AvgPlacement.Ptr()), compAvgColor(comp.AvgPlacement.Ptr()), true)
	case 5:
		return compTableMetric(FormatPercent(comp.Top4Rate.Ptr()), toneColor(compRateTone(comp.Top4Rate.Ptr(), 55, 45)), false)
	case 6:
		return compTableMetric(FormatPercent(comp.TopRate.Ptr()), toneColor(compRateTone(comp.TopRate.Ptr(), 15, 8)), false)
	case 7:
		return compTableMetric(FormatPlayRate(comp.PickRate.Ptr()), s.Palette.Text, false)
	}
	return ui.Icon(icon.Must("chevron-right")).Style(s.Of(
		s.Width(16),
		s.Height(16),
		s.TextColor(s.Palette.TextMuted),
	))
}

func compTableMetric(text string, ink s.Color, bold bool) ui.Element {
	weight := s.Medium
	if bold {
		weight = s.Semibold
	}
	return ui.Text(text).Style(s.Of(
		s.FontSize(14),
		s.FontWeight(weight),
		s.TextColor(ink),
		s.SingleLine(true),
	))
}

func compTableName(comp data.CompSummary) ui.Element {
	return ui.Column().Style(s.Of(s.MinWidth(0), s.Gap(2))).Children(func() {
		ui.Text(comp.Name).Style(s.Of(
			s.FontSize(14),
			s.FontWeight(s.Medium),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		ui.Text(FormatCompact(comp.SampleCount.Ptr()) + " 场").Style(s.Of(
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
		))
	})
}

func compTableHeroes(comp data.CompSummary, season *data.OfficialSeason) ui.Element {
	view := BuildCompView(comp)
	heroes := view.SortedHeroes
	if len(heroes) > CompTableHeroLimit {
		heroes = heroes[:CompTableHeroLimit]
	}
	return ui.Row().Style(s.Of(s.Align(s.Start), s.Gap(4))).Children(func() {
		ui.For(heroes, compHeroKey, func(hero data.HeroRef) {
			ui.Column().Style(s.Of(
				s.Width(CompTableHeroWidth),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Gap(4),
			)).Children(func() {
				EntityHover(EntityHoverProps{
					Season: season,
					Entity: compHeroEntity(hero),
					Trigger: func() {
						HeroPortrait(HeroPortraitProps{
							Name:    hero.HeroName,
							Picture: CompHeroPicture(hero, season),
							Price:   int(hero.Price.Float()),
							Star:    int(hero.HeroStarNum.Float()),
							Size:    CompTablePortrait,
						})
					},
				})
				gears := HeroGears(hero, view.GearMap, season)
				if len(gears) == 0 {
					return
				}
				ui.Row().Style(s.Of(s.Align(s.Center), s.Justify(s.Center), s.Gap(2))).Children(func() {
					for index, gear := range gears {
						if index >= 3 {
							break
						}
						ItemIcon(IconProps{Name: gear.Name, Picture: gear.Src, Size: CompTableGear})
					}
				})
			})
		})
	})
}

func compTableTraits(comp data.CompSummary, season *data.OfficialSeason) ui.Element {
	traits := comp.Traits
	if len(traits) > 3 {
		traits = traits[:3]
	}
	return ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(4))).Children(func() {
		ui.For(traits, compTraitKey, func(trait data.TraitRef) {
			EntityHover(EntityHoverProps{
				Season: season,
				Entity: compTraitEntity(trait),
				Trigger: func() {
					TraitIcon(IconProps{
						Name:    trait.Name,
						Picture: CompTraitPicture(string(trait.ID), season),
						Size:    CompTableTrait,
					})
				},
			})
		})
		if rest := len(comp.Traits) - len(traits); rest > 0 {
			ui.Text("+" + strconv.Itoa(rest)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		}
	})
}
