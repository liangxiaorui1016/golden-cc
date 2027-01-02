package components

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	CompCardMinWidth  float32 = 480
	CompCardPadding   float32 = 16
	CompHeroSize      float32 = 56
	CompHeroGap       float32 = 6
	CompMoreSize      float32 = CompHeroSize
	CompTraitIconSize float32 = 28
	compTraitLimit            = 4
	compTraitNameTop          = 3
)

func compCardContentWidth() float32 {
	return CompCardMinWidth - 2*CompCardPadding
}

func compHeroVisible() int {
	width := compCardContentWidth()
	return int((width+CompHeroGap)/(CompHeroSize+CompHeroGap)) - 1
}

var CompHeroVisible = compHeroVisible()

func compAvgTone(value *float64) StatTone {
	if value == nil {
		return ToneDefault
	}
	if *value < 3.5 {
		return ToneUp
	}
	if *value > 4.5 {
		return ToneDown
	}
	return ToneDefault
}

func compAvgColor(value *float64) s.Color {
	if value == nil {
		return s.Palette.TextMuted
	}
	switch compAvgTone(value) {
	case ToneUp:
		return app.Tokens.Up
	case ToneDown:
		return app.Tokens.Down
	}
	return s.Palette.Text
}

func compRateTone(value *float64, upAt float64, downAt float64) StatTone {
	if value == nil {
		return ToneDefault
	}
	if *value >= upAt {
		return ToneUp
	}
	if *value < downAt {
		return ToneDown
	}
	return ToneDefault
}

func compTierBorder(tier string) s.Color {
	if index := tierIndex(tier); index >= 0 {
		return app.Tokens.Tier.Border[index]
	}
	return s.Palette.Border
}

func compHeroEntity(hero data.HeroRef) EntityRef {
	return EntityRef{
		Kind:  EntityHero,
		ID:    string(hero.HeroID),
		Name:  hero.HeroName,
		Price: int(hero.Price.Float()),
	}
}

func compTraitEntity(trait data.TraitRef) EntityRef {
	return EntityRef{Kind: EntityTrait, ID: string(trait.ID), Name: trait.Name}
}

func compHeroKey(hero data.HeroRef) string {
	return string(hero.ID)
}

func compTraitKey(trait data.TraitRef) string {
	return string(trait.ID)
}

func compTraitSummary(traits []data.TraitRef) string {
	names := make([]string, 0, compTraitNameTop)
	for _, trait := range traits {
		if trait.Name == "" {
			continue
		}
		names = append(names, trait.Name)
		if len(names) >= compTraitNameTop {
			break
		}
	}
	if len(names) == 0 {
		return "无羁绊数据"
	}
	return strings.Join(names, " · ")
}

type CompCardProps struct {
	Comp   data.CompSummary
	Season *data.OfficialSeason
	OnOpen func()
}

func CompCard(props CompCardProps) ui.Element {
	view := BuildCompView(props.Comp)
	heroes := view.SortedHeroes
	traits := props.Comp.Traits
	if len(traits) > compTraitLimit {
		traits = traits[:compTraitLimit]
	}
	return ui.Column().Style(s.Of(
		s.MinWidth(CompCardMinWidth),
		s.Grow(1),
		s.Gap(12),
		s.Padding(CompCardPadding),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(compTierBorder(props.Comp.Tier)),
		s.Background(s.Palette.Surface),
		s.Hover(
			s.BorderColor(app.Tokens.Gold.Alpha(0.5)),
			s.Background(s.Palette.SurfaceHover),
		),
	)).Label("查看" + props.Comp.Name).OnClick(func() {
		if props.OnOpen != nil {
			props.OnOpen()
		}
	}).Children(func() {
		compCardHead(props.Comp, len(heroes))
		compCardHeroes(heroes, view.GearMap, props.Season)
		compCardFoot(props.Comp, traits, props.Season)
	})
}

func compCardHead(comp data.CompSummary, heroCount int) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(12),
	)).Children(func() {
		TierBadge(TierBadgeProps{Tier: comp.Tier})
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
			ui.Text(comp.Name).Style(s.Of(
				s.FontSize(16),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
			ui.Text(strconv.Itoa(heroCount) + " 名英雄 · " + FormatCompact(comp.SampleCount.Ptr()) + " 场").Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
		ui.Column().Style(s.Of(s.NoShrink(true), s.Align(s.End), s.Gap(2))).Children(func() {
			ui.Text("平均排名").Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
			ui.Text(FormatNumber(comp.AvgPlacement.Ptr())).Style(s.Of(
				s.FontSize(24),
				s.FontWeight(s.Semibold),
				s.TextColor(compAvgColor(comp.AvgPlacement.Ptr())),
			))
		})
	})
}

func compCardHeroes(heroes []data.HeroRef, gearMap map[string][]string, season *data.OfficialSeason) {
	shown := min(len(heroes), CompHeroVisible)
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.End),
		s.Gap(CompHeroGap),
	)).Label("阵容英雄").Children(func() {
		ui.For(heroes[:shown], compHeroKey, func(hero data.HeroRef) {
			EntityHover(EntityHoverProps{
				Season: season,
				Entity: compHeroEntity(hero),
				Trigger: func() {
					HeroPortrait(HeroPortraitProps{
						Name:    hero.HeroName,
						Picture: CompHeroPicture(hero, season),
						Price:   int(hero.Price.Float()),
						Star:    int(hero.HeroStarNum.Float()),
						Items:   HeroGears(hero, gearMap, season),
						Size:    CompHeroSize,
					})
				},
			})
		})
		if rest := len(heroes) - shown; rest > 0 {
			ui.Box().Style(s.Of(
				s.Width(CompMoreSize),
				s.Height(portraitHeight(CompMoreSize)),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Radius(10),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.BorderStyle(s.Dashed),
				s.Background(s.Palette.SurfaceHover.Alpha(0.4)),
			)).Label("还有 " + strconv.Itoa(rest) + " 名英雄").Children(func() {
				ui.Text("+" + strconv.Itoa(rest)).Style(s.Of(
					s.FontSize(14),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.TextMuted),
				))
			})
		}
	})
}

func compCardFoot(comp data.CompSummary, traits []data.TraitRef, season *data.OfficialSeason) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.End),
		s.Justify(s.SpaceBetween),
		s.Gap(12),
		s.PaddingTop(12),
		s.BorderWidth(s.Pad(1, 0, 0, 0)),
		s.BorderColor(s.Palette.Border),
	)).Children(func() {
		ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(6))).Children(func() {
			ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(4))).Label("阵容羁绊").Children(func() {
				ui.For(traits, compTraitKey, func(trait data.TraitRef) {
					EntityHover(EntityHoverProps{
						Season: season,
						Entity: compTraitEntity(trait),
						Trigger: func() {
							TraitIcon(IconProps{
								Name:    trait.Name,
								Picture: CompTraitPicture(string(trait.ID), season),
								Size:    CompTraitIconSize,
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
			ui.Text(compTraitSummary(comp.Traits)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		})
		ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.End), s.Gap(8))).Children(func() {
			MiniStat(MiniStatProps{
				Label: "前四率",
				Value: FormatPercent(comp.Top4Rate.Ptr()),
				Tone:  compRateTone(comp.Top4Rate.Ptr(), 55, 45),
			})
			MiniStat(MiniStatProps{
				Label: "登顶率",
				Value: FormatPercent(comp.TopRate.Ptr()),
				Tone:  compRateTone(comp.TopRate.Ptr(), 15, 8),
			})
			MiniStat(MiniStatProps{
				Label: "出场率",
				Value: FormatPickRate(comp.PickRate.Ptr()),
			})
		})
	})
}
