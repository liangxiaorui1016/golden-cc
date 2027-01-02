package overlayui

import (
	"math"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/overlay"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

type panelProps struct {
	units     []components.BoardUnit
	positions map[string]string
	traits    []overlay.Trait
	stats     []overlay.Stat
	marks     []overlay.Mark
	season    *data.OfficialSeason
	tabs      []app.OverlayTab
	tab       app.OverlayTab
	priority  []data.CompEquipStat
	basics    []overlay.PriorityBasic
	carries   []components.BoardUnit
	cards     []overlay.Carry
	rows      []rosterRow
	groups    []data.BattleBuildGroup
	hexes     []overlay.Hex
	dist      []data.PlaceDistEntry
	samples   *float64
}

func renderCard(ov *app.OverlayState, state cardState) {
	panel := state.Key.Style == app.OverlayStylePanel
	detail := state.Detail
	season := state.Season
	positions := positionCells(state)
	props := panelProps{season: season, tab: app.OverlayTabQuick, positions: positions}
	var units []components.BoardUnit
	var traits []overlay.Trait
	var marks []overlay.Mark
	var priority []data.CompEquipStat
	var carries []components.BoardUnit
	var groups []data.BattleBuildGroup
	var hexes []overlay.Hex
	var dist []data.PlaceDistEntry
	if detail != nil {
		units = components.WithBoardPositions(components.BoardUnitsFromComp(*detail, season), positions)
		traits = overlay.Traits(detail, season)
		marks = overlay.Marks(detail, traits, season)
		hexes = overlay.ConditionHexes(detail, season)
		dist = detail.PlacementDistribution
		props.stats = overlay.Stats(detail)
		props.samples = detail.SampleCount.Ptr()
		if panel {
			priority = overlay.ItemPriority(equipsOf(state), overlay.PriorityLimit)
			carries = overlay.Carries(*detail, units)
			props.cards = overlay.CarryCards(*detail, units)
			groups = overlay.BuildGroups(buildsOf(state))
			props.basics = overlay.PriorityBasics(season, detail.Equips)
			if len(props.basics) > basicLimit {
				props.basics = props.basics[:basicLimit]
			}
			props.rows = rosterRows(detail, state.Heroes, season)
		}
	}
	tabs := overlay.Tabs(priority, carries, heroTotal(detail), groups, hexes, dist)
	if panel && detail != nil {
		props.tab = resolveTab(ov, state.Tab, tabs)
	}
	props.units = units
	props.traits = traits
	props.marks = marks
	props.tabs = tabs
	props.priority = priority
	props.carries = carries
	props.groups = groups
	props.hexes = hexes
	props.dist = dist
	card := ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Background(s.Palette.Surface),
		s.Radius(cardRadius),
		s.BorderWidth(cardRim),
		s.BorderColor(s.Palette.Border),
		s.Gap(cardGap),
		s.Padding(cardPadding),
	)).Children(func() {
		topBar(panel, state, marks)
		switch {
		case state.Key.Count == 0:
			emptyBlock(state.Key.Loading, state.Key.Source)
		case detail == nil && state.Failed:
			failedBlock()
		case detail == nil:
			loadingBlock()
		case panel:
			panelBody(ov, props)
		default:
			stripBody(props.units, props.traits)
		}
	})
	ui.AfterFrame(func() {
		if height := int(math.Round(float64(card.Bounds().H))); height > 0 {
			ov.ApplyHeight(height)
		}
	})
}

func panelBody(ov *app.OverlayState, props panelProps) {
	coreBand(props.units, props.stats)
	panelTabs(ov, props.tabs, props.tab)
	switch props.tab {
	case app.OverlayTabItems:
		itemsSection(props.priority, props.carries, props.season)
	case app.OverlayTabUnits:
		unitsSection(props.rows)
	case app.OverlayTabComps:
		compsSection(props.groups, props.season, props.positions)
	case app.OverlayTabConditions:
		conditionsSection(props.hexes, props.dist, props.samples)
	default:
		quickSection(quickProps{
			units:   props.units,
			traits:  props.traits,
			season:  props.season,
			groups:  props.groups,
			hexes:   props.hexes,
			basics:  props.basics,
			carries: props.cards,
		})
	}
}

func gridColumns(count int, columns int, gap float32, cell func(index int)) {
	if count <= 0 || columns <= 0 {
		return
	}
	for start := 0; start < count; start += columns {
		rowStart, rowEnd := start, min(start+columns, count)
		ui.Row().Style(s.Of(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Align(s.Start),
			s.Gap(gap),
		)).Children(func() {
			for index := rowStart; index < rowEnd; index++ {
				position := index
				ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(0))).Children(func() {
					cell(position)
				})
			}
			for index := rowEnd; index < rowStart+columns; index++ {
				ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(0)))
			}
		})
	}
}

func stripBody(units []components.BoardUnit, traits []overlay.Trait) {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Gap(cardGap))).Children(func() {
		heroRow(units, false, heroSize, 0, false)
		if len(traits) > 0 {
			traitRow(traits)
		}
	})
}

func topBar(panel bool, state cardState, marks []overlay.Mark) {
	ui.Row().DragWindow().Style(s.Of(
		s.Width(s.Fill),
		s.Height(topBarHigh),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(cardGap),
	)).Children(func() {
		if panel {
			components.TierBadge(components.TierBadgeProps{Tier: tierOf(state.Detail), Size: badgeSize})
		} else {
			logoMark()
		}
		ui.Text(state.Key.Name).Style(s.Of(
			s.Grow(1),
			s.MinWidth(0),
			s.FontSize(14),
			s.FontWeight(s.Semibold),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		if panel {
			if ready := overlay.ReadyLabel(buildsOf(state)); ready != "" {
				ui.Text(ready).Style(s.Of(
					s.NoShrink(true),
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true),
				))
			}
			markRow(marks)
		}
		dotRow(state.Key.Count, state.Key.Index)
	})
}

func tierOf(detail *data.CompDetail) string {
	if detail == nil {
		return ""
	}
	return detail.Tier
}

func logoMark() {
	if bitmap := logoImage(); bitmap != nil {
		ui.Box().Style(s.Of(
			s.Width(logoSize),
			s.Height(logoSize),
			s.NoShrink(true),
			s.Radius(6),
			s.Overflow(s.Clip),
		)).Children(func() {
			ui.Image(bitmap).Fit(ui.Cover).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
		})
		return
	}
	ui.Box().Style(s.Of(
		s.Width(logoSize),
		s.Height(logoSize),
		s.NoShrink(true),
		s.Radius(6),
		s.Background(s.Palette.SurfaceHover),
	))
}

func markRow(marks []overlay.Mark) {
	if len(marks) == 0 {
		return
	}
	ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center), s.Gap(4))).Children(func() {
		for _, mark := range marks {
			components.TraitIcon(components.IconProps{
				Name:    mark.Name,
				Picture: mark.Picture,
				Size:    markSize,
			})
		}
	})
}

func dotRow(count int, active int) {
	if count < 2 || count > dotLimit {
		return
	}
	ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center), s.Gap(4))).Children(func() {
		for index := 0; index < count; index++ {
			ink := s.Palette.Border
			if index == active {
				ink = app.Tokens.Gold
			}
			ui.Box().Style(s.Of(
				s.Width(dotSize),
				s.Height(dotSize),
				s.NoShrink(true),
				s.Radius(dotSize),
				s.Background(ink),
			))
		}
	})
}

func coreBand(units []components.BoardUnit, stats []overlay.Stat) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(0, 0, 8, 0),
	)).Children(func() {
		ui.Box().Style(s.Of(s.Grow(1), s.MinWidth(0))).Children(func() {
			heroRow(units, true, coreSize, coreLimit, true)
		})
		if len(stats) == 0 {
			return
		}
		ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center), s.Gap(8))).Children(func() {
			for _, stat := range stats {
				statCell(stat)
			}
		})
	})
}

func statCell(stat overlay.Stat) {
	ui.Column().Style(s.Of(
		s.Width(statCellWidth),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(2),
	)).Label(stat.Label).Children(func() {
		ui.Text(stat.Label).Style(s.Of(
			s.FontSize(12),
			s.TextColor(s.Palette.TextMuted),
			s.TextAlign(s.Center),
			s.SingleLine(true),
		))
		ui.Text(stat.Value).Style(s.Of(
			s.FontSize(14),
			s.FontWeight(s.Semibold),
			s.TextColor(app.Tokens.Gold),
			s.TextAlign(s.Center),
			s.SingleLine(true),
		))
	})
}

func heroRow(units []components.BoardUnit, named bool, size float32, limit int, nowrap bool) {
	list := units
	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}
	attrs := []s.Attr{s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Gap(4)}
	if !nowrap {
		attrs = append(attrs, s.Wrap(true))
	}
	ui.Row().Style(s.Of(attrs...)).Children(func() {
		for _, unit := range list {
			heroCell(unit, named, size)
		}
	})
}

func heroCell(unit components.BoardUnit, named bool, size float32) {
	attrs := []s.Attr{s.NoShrink(true), s.Align(s.Center), s.Gap(2)}
	if named {
		attrs = append(attrs, s.Width(size+2))
	}
	ui.Column().Style(s.Of(attrs...)).Children(func() {
		components.HeroPortrait(components.HeroPortraitProps{
			Name:    unit.Name,
			Picture: unit.Picture,
			Price:   unit.Price,
			Star:    unit.Star,
			Size:    size,
		})
		if named {
			ui.Text(unit.Name).Style(s.Of(
				s.Width(size+2),
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
				s.TextAlign(s.Center),
				s.SingleLine(true),
			))
		}
		gearRow(unit.Items, gearSize, 12)
	})
}

func gearRow(items []components.GearRef, size float32, height float32) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Height(height),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(2),
	)).Children(func() {
		for index, item := range items {
			if index >= 3 {
				break
			}
			components.ItemIcon(components.IconProps{
				Name:    gearName(item),
				Picture: item.Src,
				Size:    size,
			})
		}
	})
}

func gearName(item components.GearRef) string {
	if item.Name != "" {
		return item.Name
	}
	return textGear
}

func traitRow(traits []overlay.Trait) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(8, 0, 0, 0),
		s.BorderWidth(s.Pad(1, 0, 0, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		for _, trait := range traits {
			traitCell(trait)
		}
	})
}

func traitCell(trait overlay.Trait) {
	ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center), s.Gap(4))).
		Label(trait.Name + textTraitActive + strconv.Itoa(trait.Count)).
		Children(func() {
			components.TraitIcon(components.IconProps{
				Name:    trait.Name,
				Picture: trait.Picture,
				Size:    traitSize,
			})
			ui.Column().Style(s.Of(s.Align(s.Start), s.Gap(2))).Children(func() {
				ui.Text(strconv.Itoa(trait.Count)).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(app.Tokens.Gold),
				))
				ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(4))).Children(func() {
					for _, tick := range trait.Ticks {
						attrs := []s.Attr{s.FontSize(12)}
						if tick.Active {
							attrs = append(attrs,
								s.FontWeight(s.Semibold),
								s.TextColor(app.Tokens.Gold),
							)
						} else {
							attrs = append(attrs, s.TextColor(s.Palette.TextMuted))
						}
						ui.Text(tick.Value).Style(s.Of(attrs...))
					}
				})
			})
		})
}

func panelTabs(ov *app.OverlayState, tabs []app.OverlayTab, active app.OverlayTab) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(4),
		s.Padding(0, 0, 4, 0),
		s.BorderWidth(s.Pad(0, 0, 1, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		for _, tab := range tabs {
			item := tab
			selected := item == active
			attrs := []s.Attr{s.NoShrink(true), s.Padding(4, 8), s.Radius(8)}
			ink := s.Palette.TextMuted
			if selected {
				attrs = append(attrs, s.Background(s.Palette.SurfaceHover))
				ink = s.Palette.Text
			}
			textAttrs := []s.Attr{s.FontSize(14), s.TextColor(ink)}
			if selected {
				textAttrs = append(textAttrs, s.FontWeight(s.Semibold))
			}
			ui.Column().Style(s.Of(attrs...)).Label(tabLabel(item)).OnClick(func() {
				ov.SetTab(item)
			}).Children(func() {
				ui.Text(tabLabel(item)).Style(s.Of(textAttrs...))
			})
		}
	})
}

func blankRow(content func()) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Height(blankHeight),
		s.Align(s.Center),
		s.Justify(s.Center),
	)).Children(content)
}

func emptyBlock(loading bool, source app.OverlaySource) {
	blankRow(func() {
		if loading {
			loadingMark()
			return
		}
		ui.Text(emptyText(source)).Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func loadingBlock() {
	blankRow(loadingMark)
}

func loadingMark() {
	feedback.Spin(textLoading, feedback.SpinOptions{Size: feedback.SpinLarge})
}

func failedBlock() {
	blankRow(func() {
		ui.Text(textFailed).Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}
