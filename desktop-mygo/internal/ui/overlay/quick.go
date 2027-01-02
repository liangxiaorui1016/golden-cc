package overlayui

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/overlay"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

type levelRow struct {
	Level int
	Round string
	Gold  int
}

var levelRows = []levelRow{
	{2, "1-3", 0},
	{3, "1-4", 2},
	{4, "2-1", 8},
	{5, "2-5", 18},
	{6, "3-2", 32},
	{7, "3-5", 52},
	{8, "4-2", 88},
	{9, "5-1", 136},
}

type quickProps struct {
	units   []components.BoardUnit
	traits  []overlay.Trait
	season  *data.OfficialSeason
	groups  []data.BattleBuildGroup
	hexes   []overlay.Hex
	basics  []overlay.PriorityBasic
	carries []overlay.Carry
}

func quickSection(props quickProps) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Start),
		s.Gap(quickGap),
	)).Children(func() {
		ui.Column().Style(s.Of(
			s.Width(quickLeft),
			s.NoShrink(true),
			s.Gap(blockGap),
		)).Children(func() {
			if len(props.groups) > 0 {
				quickBuilds(props.groups, props.season)
			}
			if len(props.hexes) > 0 || len(props.traits) > 0 {
				quickWin(props.hexes, props.traits)
			}
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(blockGap))).Children(func() {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.NoShrink(true))).Children(func() {
				components.Board(components.BoardProps{
					Units:  props.units,
					Season: props.season,
					Width:  quickRight,
					Plain:  true,
				})
			})
			quickLevels()
			quickLower(props.basics, props.carries)
		})
	})
}

func sectionTitle(text string) {
	ui.Text(text).Style(s.Of(
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
		s.SingleLine(true),
	))
}

func quickBuilds(groups []data.BattleBuildGroup, season *data.OfficialSeason) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Gap(buildGap))).Children(func() {
		sectionTitle(textQuickBuilds)
		for _, group := range groups {
			buildSummary(group, season)
		}
	})
}

func buildSummary(group data.BattleBuildGroup, season *data.OfficialSeason) {
	roster := overlay.GroupUnits(group, season, nil)
	units := roster
	if len(units) > buildLimit {
		units = units[:buildLimit]
	}
	extra := len(roster) - len(units)
	ready := strconv.Itoa(int(group.PeopleNum)) + textPeopleReady
	ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Gap(4),
	)).Label(ready).Children(func() {
		ui.Text(ready).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(12),
			s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Gap(buildHeroGap),
		)).Children(func() {
			for _, unit := range units {
				components.HeroPortrait(components.HeroPortraitProps{
					Name:    unit.Name,
					Picture: unit.Picture,
					Price:   unit.Price,
					Star:    unit.Star,
					Size:    buildHero,
				})
			}
			if extra > 0 {
				ui.Text("+" + strconv.Itoa(extra)).Style(s.Of(
					s.NoShrink(true),
					s.FontSize(10),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.TextMuted),
				))
			}
		})
	})
}

func quickWin(hexes []overlay.Hex, traits []overlay.Trait) {
	ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Gap(6),
		s.Padding(8, 0, 0, 0),
		s.BorderWidth(s.Pad(1, 0, 0, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		sectionTitle(textWin)
		if len(hexes) > 0 {
			gridColumns(len(hexes), winColumns, winGap, func(index int) {
				winHexCard(hexes[index])
			})
		}
		if len(traits) > 0 {
			gridColumns(len(traits), winColumns, winGap, func(index int) {
				winTraitCard(traits[index])
			})
		}
	})
}

func winCardAttrs() []s.Attr {
	return []s.Attr{
		s.Width(s.Fill),
		s.Height(winCard),
		s.Align(s.Center),
		s.Gap(6),
		s.Padding(0, 6),
		s.Radius(8),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
	}
}

func winHexCard(hex overlay.Hex) {
	ui.Row().Style(s.Of(winCardAttrs()...)).Children(func() {
		components.GameIcon(components.IconProps{
			Name:    hex.Name,
			Picture: hex.Icon,
			Size:    winIcon,
		})
		ui.Text(hex.Name).Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.FontSize(11),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
	})
}

func winTraitCard(trait overlay.Trait) {
	ui.Row().Style(s.Of(winCardAttrs()...)).Children(func() {
		components.TraitIcon(components.IconProps{
			Name:    trait.Name,
			Picture: trait.Picture,
			Size:    winIcon,
		})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Align(s.Start))).Children(func() {
			ui.Text(strconv.Itoa(trait.Count)).Style(s.Of(
				s.FontSize(11),
				s.FontWeight(s.Semibold),
				s.TextColor(app.Tokens.Gold),
			))
			ui.Text(trait.Name).Style(s.Of(
				s.Width(s.Fill),
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
	})
}

func quickLevels() {
	ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(4),
	)).Children(func() {
		sectionTitle(textUpgrade)
		gridColumns(len(levelRows), levelColumns, levelGap, func(index int) {
			levelCell(levelRows[index])
		})
	})
}

func levelCell(row levelRow) {
	ui.Column().Style(s.Of(s.Align(s.Center), s.Gap(2))).Children(func() {
		ui.Text(strconv.Itoa(row.Level) + textLevel).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(11),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
		))
		ui.Text(row.Round).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(11),
			s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		if row.Gold <= 0 {
			ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(levelGoldLine)))
			return
		}
		ui.Row().Style(s.Of(
			s.Height(levelGoldLine),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Gap(2),
		)).Children(func() {
			ui.Box().Style(s.Of(
				s.Width(8),
				s.Height(8),
				s.NoShrink(true),
				s.Radius(8),
				s.Background(app.Tokens.Gold),
			))
			ui.Text(strconv.Itoa(row.Gold)).Style(s.Of(
				s.NoShrink(true),
				s.FontSize(10),
				s.FontWeight(s.Semibold),
				s.TextColor(app.Tokens.Gold),
			))
		})
	})
}

func quickLower(basics []overlay.PriorityBasic, carries []overlay.Carry) {
	if len(basics) == 0 && len(carries) == 0 {
		return
	}
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Start),
		s.Gap(blockGap),
	)).Children(func() {
		if len(basics) > 0 {
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0))).Children(func() {
				quickPriority(basics)
			})
		}
		if len(carries) > 0 {
			ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0))).Children(func() {
				quickCarries(carries)
			})
		}
	})
}

func quickPriority(basics []overlay.PriorityBasic) {
	ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(4))).Children(func() {
		sectionTitle(textQuickGear)
		gridColumns(len(basics), basicColumns, basicGap, func(index int) {
			basicCell(basics[index])
		})
	})
}

func basicCell(basic overlay.PriorityBasic) {
	ui.Column().Style(s.Of(s.Height(basicTile), s.Align(s.Start))).Children(func() {
		ui.Text("×" + strconv.Itoa(basic.Count)).Style(s.Of(
			s.Width(s.Fill),
			s.Height(basicLabel),
			s.FontSize(10),
			s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		ui.Box().Style(s.Of(s.NoShrink(true))).Children(func() {
			components.ItemIcon(components.IconProps{
				Name:    basic.Name,
				Picture: basic.Picture,
				Size:    basicIcon,
			})
		})
	})
}

func quickCarries(carries []overlay.Carry) {
	columns := min(len(carries), carryColumns)
	ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(4))).Children(func() {
		sectionTitle(textQuickCarry)
		gridColumns(len(carries), columns, blockGap, func(index int) {
			quickCarryCell(carries[index])
		})
	})
}

func quickCarryCell(carry overlay.Carry) {
	main := carry.Role == carryRoleMain
	ink := s.Palette.TextMuted
	if main {
		ink = app.Tokens.Gold
	}
	ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(2),
		s.Radius(8),
		s.Background(s.Palette.Background),
		s.Padding(4),
	)).Children(func() {
		components.HeroPortrait(components.HeroPortraitProps{
			Name:    carry.Unit.Name,
			Picture: carry.Unit.Picture,
			Price:   carry.Unit.Price,
			Star:    carry.Unit.Star,
			Size:    quickCarry,
		})
		ui.Text(carry.Unit.Name).Style(s.Of(
			s.Width(s.Fill),
			s.FontSize(11),
			s.TextColor(s.Palette.Text),
			s.TextAlign(s.Center),
			s.SingleLine(true),
		))
		ui.Row().Style(s.Of(s.Height(16), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
			ui.Text(carry.Role).Style(s.Of(
				s.NoShrink(true),
				s.FontSize(10),
				s.FontWeight(s.Semibold),
				s.TextColor(ink),
			))
		})
		gearRow(carry.Unit.Items, quickGearSize, 20)
	})
}
