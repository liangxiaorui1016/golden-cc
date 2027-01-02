package components

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func dialogSectionAttrs() []s.Attr {
	return []s.Attr{
		s.PaddingTop(12),
		s.BorderWidth(s.Pad(1, 0, 0, 0)),
		s.BorderColor(s.Palette.Border),
	}
}

func entityDialogTitle(ref *EntityRef, season *data.OfficialSeason) string {
	if ref == nil {
		return "资料"
	}
	info := ResolveEntity(season, ref)
	return firstNonEmpty(infoName(info), ref.Name, entityKindLabel(ref.Kind), "资料")
}

const (
	dialogBodyWidth float32 = 400
	dialogTitleSize float32 = 18
	dialogGap       float32 = 12
	dialogCloseSize float32 = 32
	dialogCloseIcon float32 = 16
)

func dialogCloseButton(label string, shut func()) ui.Element {
	return ui.Row().Style(s.Of(
		s.Width(dialogCloseSize),
		s.Height(dialogCloseSize),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(8),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)).Label(label).OnClick(shut).Children(func() {
		ui.Icon(icon.Must("x")).Style(s.Of(
			s.Width(dialogCloseIcon),
			s.Height(dialogCloseIcon),
			s.TextColor(s.Palette.TextMuted),
		))
	})
}

func Modal(title string, open *ui.Signal[bool], closeLabel string, onClose func(), body func()) {
	shut := func() {
		open.Set(false)
		if onClose != nil {
			onClose()
		}
	}
	ui.Dialog(open, func(panel ui.Element) {
		panel.Label(title)
		ui.Column().Style(s.Of(s.Width(dialogBodyWidth), s.Gap(dialogGap))).Children(func() {
			ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))).Children(func() {
				ui.Text(title).Style(s.Of(
					s.Grow(1),
					s.MinWidth(0),
					s.FontSize(dialogTitleSize),
					s.FontWeight(s.Bold),
					s.SingleLine(true),
					s.TextColor(s.Palette.Text),
				))
				dialogCloseButton(closeLabel, shut)
			})
			body()
		})
	})
}

func EntityDialog(season func() *data.OfficialSeason) {
	ui.DynamicOn(ActiveEntityRef, func(ref *EntityRef) {
		state := season()
		Modal(entityDialogTitle(ref, state), entityOpen, "关闭", CloseEntity, func() {
			if ref == nil {
				return
			}
			EntityDialogBody(*ref, state)
		})
	})
}

func EntityDialogBody(ref EntityRef, season *data.OfficialSeason) {
	info := ResolveEntity(season, &ref)
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(16))).Children(func() {
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(16))).Children(func() {
			EntityArt(ref, info, 64)
			ui.Column().Style(s.Of(s.Grow(1), s.Gap(6))).Children(func() {
				category := firstNonEmpty(infoCategory(info), ref.Name)
				ui.Text(category).Style(s.Of(
					s.AlignSelf(s.Start),
					s.FontSize(11),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.TextMuted),
					s.Padding(4, 8),
					s.Radius(999),
					s.Background(s.Palette.SurfaceHover),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.SingleLine(true),
				))
			})
		})
		description := infoDescription(info)
		if description == "" {
			ui.Text("暂无资料说明").Style(s.Of(
				s.FontSize(14),
				s.TextColor(s.Palette.TextMuted),
			))
		} else {
			ui.Text(description).Style(s.Of(
				s.Width(s.Fill),
				s.FontSize(14),
				s.TextColor(s.Palette.Text),
			))
		}
		recipe := entityRecipe(info)
		if len(recipe) > 0 {
			entityDialogRecipe(ref, info, recipe)
		}
		tiers := entityTiers(info)
		if len(tiers) > 0 {
			entityDialogTiers(tiers)
		}
		heroes := entityTraitHeroes(info)
		if len(heroes) > 0 {
			ui.Column().Style(s.Of(append(dialogSectionAttrs(), s.Width(s.Fill), s.Gap(8))...)).Children(func() {
				ui.Text("所属英雄").Style(s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted)))
				items := make([]HeroItem, 0, len(heroes))
				for _, hero := range heroes {
					items = append(items, HeroItem{Name: hero.Name, Picture: hero.Picture, Price: int(hero.Price.Float())})
				}
				HeroGrid(items)
			})
		}
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Justify(s.End))).Children(func() {
			button.Outline("关闭", CloseEntity)
		})
	})
}

func entityRecipe(info *EntityInfo) []data.StatRecipePart {
	if info == nil {
		return nil
	}
	return info.Recipe
}

func entityTiers(info *EntityInfo) []data.StatTraitTier {
	if info == nil {
		return nil
	}
	return info.Tiers
}

func entityTraitHeroes(info *EntityInfo) []data.StatTraitHero {
	if info == nil {
		return nil
	}
	return info.TraitHeroes
}

func entityDialogRecipe(ref EntityRef, info *EntityInfo, recipe []data.StatRecipePart) {
	ui.Column().Style(s.Of(append(dialogSectionAttrs(), s.Width(s.Fill), s.Gap(8))...)).Children(func() {
		ui.Text("合成路径").Style(s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted)))
		ui.Row().Style(s.Of(
			s.Align(s.Center),
			s.Gap(12),
			s.Padding(12),
			s.Radius(8),
			s.Background(s.Palette.Background),
		)).Children(func() {
			for i, part := range recipe {
				ui.Column().Style(s.Of(s.Align(s.Center), s.Gap(4))).Children(func() {
					ItemIcon(IconProps{Name: part.Name, Picture: part.Picture, Size: 48})
					ui.Text(part.Name).Style(s.Of(
						s.Width(80),
						s.TextAlign(s.Center),
						s.FontSize(12),
						s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true),
					))
				})
				mark := "plus"
				if i == len(recipe)-1 {
					mark = "arrow-right"
				}
				ui.Icon(icon.Must(mark)).Style(s.Of(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted)))
			}
			ui.Column().Style(s.Of(s.Align(s.Center), s.Gap(4))).Children(func() {
				ItemIcon(IconProps{Name: ref.Name, Picture: infoPicture(info), Size: 52})
				ui.Text(firstNonEmpty(infoName(info), ref.Name)).Style(s.Of(
					s.Width(80),
					s.TextAlign(s.Center),
					s.FontSize(12),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				))
			})
		})
	})
}

func infoPicture(info *EntityInfo) string {
	if info == nil {
		return ""
	}
	return info.Picture
}

func entityDialogTiers(tiers []data.StatTraitTier) {
	ui.Column().Style(s.Of(append(dialogSectionAttrs(), s.Width(s.Fill), s.Gap(4))...)).Children(func() {
		ui.Text("激活档位").Style(s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted)))
		for _, tier := range tiers {
			ui.Row().Style(s.Of(s.Align(s.Start), s.Gap(10), s.Padding(6, 0))).Children(func() {
				TraitTierIcon(TraitTierIconProps{Threshold: tier.Threshold, Color: tier.Color, Size: 32})
				text := tier.Text
				if text == "" {
					text = "这一档暂无说明"
				}
				ui.Text(text).Style(s.Of(s.Grow(1), s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
			})
		}
	})
}
