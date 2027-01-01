package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

type IconProps struct {
	Name    string
	Picture string
	Size    float32
}

func ItemIcon(props IconProps) ui.Element {
	size := props.Size
	if size <= 0 {
		size = 22
	}
	return art(artSpec{
		Size:       size,
		Radius:     6,
		Background: s.Palette.SurfaceHover,
		Ink:        s.Palette.TextMuted,
		FontSize:   12,
		Border:     true,
		Name:       props.Name,
		URL:        props.Picture,
	})
}

func TraitIcon(props IconProps) ui.Element {
	size := props.Size
	if size <= 0 {
		size = 28
	}
	return art(artSpec{
		Size:       size,
		Radius:     8,
		Background: app.Tokens.TraitTile,
		Ink:        app.Tokens.TraitTileForeground,
		FontSize:   12,
		Border:     true,
		Name:       props.Name,
		URL:        props.Picture,
	})
}

func GameIcon(props IconProps) ui.Element {
	size := props.Size
	if size <= 0 {
		size = 28
	}
	return art(artSpec{
		Size:       size,
		Radius:     8,
		Background: s.Palette.SurfaceHover,
		Ink:        s.Palette.TextMuted,
		FontSize:   12,
		Border:     true,
		Name:       props.Name,
		URL:        props.Picture,
	})
}
