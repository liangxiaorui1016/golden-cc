package components

import (
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

type AiArtIconProps struct {
	Art    data.AiArt
	Season *data.OfficialSeason
	Size   float32
}

func AiArtIcon(props AiArtIconProps) ui.Element {
	asset := data.ResolveAiArt(props.Season, props.Art)
	size := props.Size
	if size <= 0 {
		size = 52
	}
	switch asset.Kind {
	case data.AiArtHero:
		return HeroPortrait(HeroPortraitProps{
			Name:    asset.Name,
			Picture: asset.Picture,
			Price:   int(asset.Price.Float()),
			Size:    size,
		})
	case data.AiArtTrait:
		return TraitIcon(IconProps{Name: asset.Name, Picture: asset.Picture, Size: size})
	}
	return GameIcon(IconProps{Name: asset.Name, Picture: asset.Picture, Size: size})
}
