package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const EntityHoverHint = "点击查看完整资料"

type EntityHoverProps struct {
	Season  *data.OfficialSeason
	Entity  EntityRef
	Trigger func()
	Hint    string
	Side    ui.Side
}

func entityArt(kind EntityKind, info *EntityInfo, ref EntityRef, size float32) ui.Element {
	name := ref.Name
	picture := ref.Picture
	price := ref.Price
	if info != nil {
		kind = info.Kind
		name = firstNonEmpty(info.Name, name)
		picture = firstNonEmpty(info.Picture, picture)
		if info.Price > 0 {
			price = info.Price
		}
	}
	name = firstNonEmpty(name, entityKindLabel(kind))
	switch kind {
	case EntityHero:
		return HeroPortrait(HeroPortraitProps{Name: name, Picture: picture, Price: price, Size: size})
	case EntityTrait:
		return TraitIcon(IconProps{Name: name, Picture: picture, Size: size})
	}
	return GameIcon(IconProps{Name: name, Picture: picture, Size: size})
}

func EntityArt(entity EntityRef, info *EntityInfo, size float32) ui.Element {
	return entityArt(entity.Kind, info, entity, size)
}

func EntityHover(props EntityHoverProps) ui.Element {
	info := ResolveEntity(props.Season, &props.Entity)
	name := firstNonEmpty(infoName(info), props.Entity.Name, entityKindLabel(props.Entity.Kind))
	anchor := ui.Box().Style(s.Of(s.NoShrink(true))).Label("预览" + name).OnClick(func() {
		OpenEntity(props.Entity)
	}).Children(func() {
		if props.Trigger != nil {
			props.Trigger()
		}
	})
	hint := props.Hint
	if hint == "" {
		hint = EntityHoverHint
	}
	side := props.Side
	if side == 0 {
		side = ui.SideTop
	}
	return HoverCard(HoverCardProps{
		Label: name,
		Anchor: anchor,
		Side:   side,
		Content: func() {
			ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
				ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(12))).Children(func() {
					EntityArt(props.Entity, info, 44)
					ui.Column().Style(s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))).Children(func() {
						ui.Text(name).Style(s.Of(
							s.FontSize(14),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Text),
							s.SingleLine(true),
						))
						ui.Text(firstNonEmpty(infoCategory(info), entityKindLabel(props.Entity.Kind))).Style(s.Of(
							s.FontSize(12),
							s.TextColor(s.Palette.TextMuted),
							s.SingleLine(true),
						))
					})
				})
				ui.Text(firstNonEmpty(data.ShortenText(infoDescription(info), 72), "暂无说明")).Style(s.Of(
					s.Width(s.Fill),
					s.FontSize(12),
					s.LineHeight(1.6),
					s.TextColor(s.Palette.TextMuted),
				))
				ui.Text(hint).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				))
			})
		},
	})
}

func infoName(info *EntityInfo) string {
	if info == nil {
		return ""
	}
	return info.Name
}

func infoCategory(info *EntityInfo) string {
	if info == nil {
		return ""
	}
	return info.Category
}

func infoDescription(info *EntityInfo) string {
	if info == nil {
		return ""
	}
	return info.Description
}
