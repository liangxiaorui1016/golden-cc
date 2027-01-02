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

const (
	unitColumns = 2
	unitGap     = 16
	cardRimPad  = 6
	cardRadiusS = 8
	cardRadiusM = 12
)

type rosterRow struct {
	Key     string
	Hero    data.HeroRef
	Picture string
	Marks   []string
}

func rosterRows(detail *data.CompDetail, heroes *data.CompHeroesPiece, season *data.OfficialSeason) []rosterRow {
	if detail == nil {
		return nil
	}
	var stats []data.CompHeroStat
	if heroes != nil {
		stats = heroes.Heroes
	}
	sorted := components.HeroSort(detail.Heroes)
	out := make([]rosterRow, 0, len(sorted))
	for _, hero := range sorted {
		var marks []string
		for index := range stats {
			if string(stats[index].HeroID) == string(hero.HeroID) {
				marks = overlay.StarMarks(&stats[index])
				break
			}
		}
		out = append(out, rosterRow{
			Key:     string(hero.ID),
			Hero:    hero,
			Picture: components.CompHeroPicture(hero, season),
			Marks:   marks,
		})
	}
	return out
}

func itemsSection(priority []data.CompEquipStat, carries []components.BoardUnit, season *data.OfficialSeason) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Gap(8))).Children(func() {
		if len(priority) > 0 {
			ui.Row().Style(s.Of(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(cardRimPad),
			)).Children(func() {
				for _, equip := range priority {
					priorityCell(equip, season)
				}
			})
		}
		if len(carries) > 0 {
			ui.Row().Style(s.Of(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(cardRimPad),
			)).Children(func() {
				for _, unit := range carries {
					carryCell(unit)
				}
			})
		}
	})
}

func priorityCell(equip data.CompEquipStat, season *data.OfficialSeason) {
	picture := equip.Picture
	if picture == "" {
		picture = components.EquipPicture(season, string(equip.EquipID))
	}
	ui.Row().Style(s.Of(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(4),
		s.Padding(4),
		s.Radius(cardRadiusS),
		s.Background(s.Palette.Background),
	)).Children(func() {
		components.ItemIcon(components.IconProps{
			Name:    equip.Name,
			Picture: picture,
			Size:    prioritySize,
		})
		ui.Column().Style(s.Of(s.Align(s.Start))).Children(func() {
			ui.Text(equip.Name).Style(s.Of(
				s.Width(priorityWidth),
				s.FontSize(11),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Text(equipRate(equip.PlayRate.Ptr())).Style(s.Of(
				s.FontSize(11),
				s.FontWeight(s.Semibold),
				s.TextColor(app.Tokens.Gold),
				s.SingleLine(true),
			))
		})
	})
}

func carryCell(unit components.BoardUnit) {
	ui.Row().Style(s.Of(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(cardRimPad),
		s.Padding(4, cardRimPad),
		s.Radius(cardRadiusS),
		s.Background(s.Palette.Background),
	)).Children(func() {
		components.HeroPortrait(components.HeroPortraitProps{
			Name:    unit.Name,
			Picture: unit.Picture,
			Price:   unit.Price,
			Star:    unit.Star,
			Size:    carrySize,
		})
		ui.Text(unit.Name).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(12),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		for index, item := range unit.Items {
			if index >= 3 {
				break
			}
			components.ItemIcon(components.IconProps{
				Name:    gearName(item),
				Picture: item.Src,
				Size:    carryGear,
			})
		}
	})
}

func unitsSection(rows []rosterRow) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Gap(cardRimPad))).Children(func() {
		gridColumns(len(rows), unitColumns, unitGap, func(index int) {
			unitRow(rows[index])
		})
	})
}

func unitRow(row rosterRow) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(cardRimPad),
	)).Children(func() {
		components.HeroPortrait(components.HeroPortraitProps{
			Name:    row.Hero.HeroName,
			Picture: row.Picture,
			Price:   int(row.Hero.Price.Float()),
			Star:    int(row.Hero.HeroStarNum.Float()),
			Size:    unitSize,
		})
		ui.Text(row.Hero.HeroName).Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.FontSize(12),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		for _, mark := range row.Marks {
			ui.Text(mark).Style(s.Of(
				s.NoShrink(true),
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		}
	})
}

func compsSection(groups []data.BattleBuildGroup, season *data.OfficialSeason, positions map[string]string) {
	zoom := ui.NewSignal(-1.0)
	ui.Box().Style(s.Of(s.Width(s.Fill), s.NoShrink(true))).Children(func() {
		ui.DynamicOn(zoom.Get, func(hit float64) {
			if hit >= 0 {
				for _, group := range groups {
					if group.PeopleNum == hit {
						groupCard(group, season, positions, true, nil, func() { zoom.Set(-1) })
						return
					}
				}
			}
			if len(groups) == 0 {
				return
			}
			ui.Row().Style(s.Of(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Wrap(true),
				s.Align(s.Start),
				s.Gap(groupGap),
			)).Children(func() {
				for _, group := range groups {
					item := group
					groupCard(item, season, positions, false, func() { zoom.Set(item.PeopleNum) }, nil)
				}
			})
		})
	})
}

func groupCard(group data.BattleBuildGroup, season *data.OfficialSeason, positions map[string]string, zoom bool, onZoom func(), onCollapse func()) {
	attrs := []s.Attr{
		s.NoShrink(true),
		s.Gap(groupCardGap),
		s.Radius(cardRadiusM),
		s.BorderWidth(groupRim),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
		s.Padding(groupPad),
	}
	if zoom {
		ui.Column().Style(s.Of(append(attrs, s.Width(s.Fill))...)).Label(groupLabel(group)).Children(func() {
			groupHead(group, true, onCollapse)
			components.Board(components.BoardProps{
				Units:  overlay.GroupUnits(group, season, positions),
				Season: season,
				Width:  groupInner,
				Plain:  true,
			})
		})
		return
	}
	ui.Column().Style(s.Of(attrs...)).
		Label(groupLabel(group)).
		OnClick(onZoom).
		Children(func() {
			groupHead(group, false, nil)
			components.Board(components.BoardProps{
				Units:  overlay.GroupUnits(group, season, positions),
				Season: season,
				Size:   groupBoard,
				Plain:  true,
			})
		})
}

func groupLabel(group data.BattleBuildGroup) string {
	return strconv.Itoa(int(group.PeopleNum)) + textPeople + textGroupTail
}

func groupHead(group data.BattleBuildGroup, zoom bool, onCollapse func()) {
	ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(cardRimPad))).Children(func() {
		ui.Text(strconv.Itoa(int(group.PeopleNum)) + textPeople).Style(s.Of(
			s.NoShrink(true),
			s.FontSize(12),
			s.FontWeight(s.Semibold),
			s.TextColor(app.Tokens.Gold),
			s.SingleLine(true),
		))
		if !zoom {
			return
		}
		ui.Row().Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Justify(s.End),
		)).Children(func() {
			ui.Row().Style(s.Of(
				s.NoShrink(true),
				s.Padding(4, 8),
				s.Radius(cardRadiusS),
				s.Background(s.Palette.SurfaceHover),
			)).Label(textCollapse).OnClick(onCollapse).Children(func() {
				ui.Text(textCollapse).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
			})
		})
	})
}

func conditionsSection(hexes []overlay.Hex, dist []data.PlaceDistEntry, samples *float64) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Gap(8))).Children(func() {
		if len(hexes) > 0 {
			ui.Row().Style(s.Of(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(cardRimPad),
			)).Children(func() {
				for _, hex := range hexes {
					conditionCell(hex)
				}
			})
		}
		if len(dist) > 0 {
			components.DistributionBars(components.DistributionBarsProps{
				Entries:     dist,
				SampleCount: samples,
			})
		}
	})
}

func conditionCell(hex overlay.Hex) {
	ui.Row().Style(s.Of(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(4),
		s.Padding(4),
		s.Radius(cardRadiusS),
		s.Background(s.Palette.Background),
	)).Children(func() {
		components.GameIcon(components.IconProps{
			Name:    hex.Name,
			Picture: hex.Icon,
			Size:    markSize,
		})
		ui.Text(hex.Name).Style(s.Of(
			s.FontSize(12),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
	})
}
