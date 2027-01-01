package components

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	DetailHeroIconSize      float32 = 96
	DetailHeroWatermarkSize float32 = 220
	DetailHeroHeroSize      float32 = 48
	detailHeroHeroTop               = 8
	detailHeroGradientAngle float32 = 135
	detailHeroTopHairline   float32 = 24
	detailHeroBackIcon              = "chevron-left"
	detailHeroHeroLabel             = "所属英雄"
)

func statKindAccent(kind data.StatsKind) s.Color {
	switch kind {
	case data.StatsEquip:
		return app.Tokens.Chart[3]
	case data.StatsHex:
		return app.Tokens.Chart[2]
	}
	return app.Tokens.Chart[1]
}

func detailHeroTile(kind data.StatsKind) (s.Color, s.Color) {
	if kind == data.StatsTrait {
		return app.Tokens.TraitTile, app.Tokens.TraitTileForeground
	}
	return s.Palette.SurfaceHover, s.Palette.TextMuted
}

type DetailHeroProps struct {
	Kind      data.StatsKind
	Name      string
	Chip      string
	Picture   string
	Heroes    []HeroItem
	OnBack    func()
	BackLabel string
}

func DetailHero(props DetailHeroProps) ui.Element {
	heroes := props.Heroes
	if len(heroes) > detailHeroHeroTop {
		heroes = heroes[:detailHeroHeroTop]
	}
	watermark := ""
	if len(heroes) == 0 {
		watermark = props.Picture
	}
	return ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(app.Tokens.Hero.Border),
		s.Overflow(s.Clip),
		s.Position(s.Relative),
		ui.GradientFill(ui.LinearGradient{
			From:  app.Tokens.Hero.From,
			To:    app.Tokens.Hero.To,
			Angle: detailHeroGradientAngle,
		}),
	)).Children(func() {
		ui.Box().Style(s.Of(
			s.Position(s.Absolute),
			s.Left(detailHeroTopHairline),
			s.Right(detailHeroTopHairline),
			s.Top(0),
			s.Height(1),
			s.Background(app.Tokens.Hero.Accent.Alpha(0.4)),
		))
		if watermark != "" {
			detailHeroWatermark(watermark)
		}
		detailHeroBody(props, heroes)
	})
}

func detailHeroWatermark(picture string) {
	ui.Row().Style(s.Of(
		s.Position(s.Absolute),
		s.Right(0),
		s.Top(0),
		s.Bottom(0),
		s.Width(256),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Opacity(0.15),
	)).Children(func() {
		netimage.Image(picture, netimage.Options{
			Placeholder: app.Tokens.Hero.To,
			Fit:         ui.Contain,
			MaxSide:     660,
		}).Style(s.Of(s.Width(DetailHeroWatermarkSize), s.Height(DetailHeroWatermarkSize)))
	})
}

func detailHeroBody(props DetailHeroProps, heroes []HeroItem) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Align(s.Center),
		s.Gap(16),
		s.Padding(20, 16),
	)).Children(func() {
		button.IconButton(props.BackLabel, detailHeroBackIcon, detailHeroBack(props.OnBack))
		detailHeroIcon(props)
		detailHeroTitle(props)
		if len(heroes) > 0 {
			detailHeroTraitHeroes(heroes)
		}
	})
}

func detailHeroBack(onBack func()) func() {
	if onBack != nil {
		return onBack
	}
	return func() {}
}

func detailHeroIcon(props DetailHeroProps) ui.Element {
	tile, ink := detailHeroTile(props.Kind)
	return ui.Column().Style(s.Of(
		s.NoShrink(true),
		s.Padding(6),
		s.Radius(16),
		s.BorderWidth(2),
		s.BorderColor(statKindAccent(props.Kind)),
	)).Children(func() {
		ui.Box().Style(s.Of(
			s.Width(DetailHeroIconSize),
			s.Height(DetailHeroIconSize),
			s.Radius(12),
			s.Overflow(s.Clip),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(tile),
		)).Children(func() {
			if props.Picture != "" {
				netimage.Image(props.Picture, netimage.Options{
					Placeholder: tile,
					Fit:         ui.Contain,
					MaxSide:     288,
				}).Style(s.Of(s.Width(s.Fill), s.Height(s.Fill)))
				return
			}
			ui.Text(FirstChar(props.Name)).Style(s.Of(
				s.FontSize(24),
				s.FontWeight(s.Semibold),
				s.TextColor(ink),
				s.SingleLine(true),
			))
		})
	})
}

func detailHeroTitle(props DetailHeroProps) {
	ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(180), s.Gap(6))).Children(func() {
		ui.Text(props.Name).Style(s.Of(
			s.FontSize(24),
			s.FontWeight(s.Semibold),
			s.TextColor(app.Tokens.Hero.Foreground),
			s.SingleLine(true),
		))
		if props.Chip == "" {
			return
		}
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Start))).Children(func() {
			ui.Box().Style(s.Of(
				s.Padding(2, 10),
				s.Radius(999),
				s.Background(app.Tokens.Hero.Accent.Alpha(0.2)),
			)).Children(func() {
				ui.Text(props.Chip).Style(s.Of(
					s.FontSize(12),
					s.FontWeight(s.Semibold),
					s.TextColor(app.Tokens.Hero.Accent),
					s.SingleLine(true),
				))
			})
		})
	})
}

func detailHeroTraitHeroes(heroes []HeroItem) {
	ui.Column().Style(s.Of(s.MaxWidth(440), s.NoShrink(true), s.Gap(6))).Children(func() {
		ui.Text(detailHeroHeroLabel).Style(s.Of(
			s.FontSize(12),
			s.FontWeight(s.Medium),
			s.TextColor(app.Tokens.Hero.Muted),
		))
		ui.Row().Style(s.Of(s.Wrap(true), s.Gap(8))).Children(func() {
			for _, hero := range heroes {
				ui.Box().Style(s.Of(s.NoShrink(true))).Label(hero.Name).Children(func() {
					HeroPortrait(HeroPortraitProps{
						Name:    hero.Name,
						Picture: hero.Picture,
						Price:   hero.Price,
						Size:    DetailHeroHeroSize,
					})
				})
			}
		})
	})
}
