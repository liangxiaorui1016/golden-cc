package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const HeroGridCell float32 = 96

const HeroGridPortrait float32 = 60

type HeroItem struct {
	Name        string
	Picture     string
	Price       int
	SampleCount *float64
}

func HeroGrid(heroes []HeroItem) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Gap(12),
		s.Align(s.Start),
		s.Justify(s.Start),
	)).Children(func() {
		for _, hero := range heroes {
			heroGridCell(hero)
		}
	})
}

func heroGridCell(hero HeroItem) {
	ui.Column().Style(s.Of(
		s.Width(HeroGridCell),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(4),
	)).Children(func() {
		HeroPortrait(HeroPortraitProps{
			Name:    hero.Name,
			Picture: hero.Picture,
			Price:   hero.Price,
			Size:    HeroGridPortrait,
		})
		ui.Text(hero.Name).Style(s.Of(
			s.Width(s.Fill),
			s.TextAlign(s.Center),
			s.FontSize(12),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		))
		if hero.SampleCount != nil {
			ui.Text(FormatCompact(hero.SampleCount)+" 场").Style(s.Of(
				s.Width(s.Fill),
				s.TextAlign(s.Center),
				s.FontSize(12),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.TextMuted),
			))
		}
	})
}
