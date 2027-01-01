package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

const HexRatio float32 = 1.1547

const DefaultPortraitSize float32 = 44

type GearRef struct {
	Key  string
	Src  string
	Name string
}

type HeroPortraitProps struct {
	Name    string
	Picture string
	Price   int
	Star    int
	Items   []GearRef
	Size    float32
}

func costColor(price int) s.Color {
	if price >= 1 && price <= 5 {
		return app.Tokens.Cost[price-1]
	}
	return s.Palette.Border
}

func portraitSize(size float32) float32 {
	if size > 0 {
		return size
	}
	return DefaultPortraitSize
}

func portraitHeight(size float32) float32 {
	return round(size * HexRatio)
}

func portraitBorder(size float32) float32 {
	return max(2, round(size/22))
}

func gearLabel(item GearRef) string {
	if item.Name != "" {
		return item.Name
	}
	return "装"
}

func HeroPortrait(props HeroPortraitProps) ui.Element {
	size := portraitSize(props.Size)
	height := portraitHeight(size)
	border := portraitBorder(size)
	stars := int(pin(float32(props.Star), 0, 3))
	inner := size - 2*border
	face := round(inner * 0.72)
	return ui.Box().Style(s.Of(
		s.Width(size),
		s.Height(height),
		s.NoShrink(true),
		s.Position(s.Relative),
	)).Children(func() {
		ui.Box().Style(s.Of(
			s.Position(s.Absolute),
			s.Left(0),
			s.Top(0),
			s.Width(size),
			s.Height(height),
		)).Draw(fillHex(costColor(props.Price)))
		ui.Box().Style(s.Of(
			s.Position(s.Absolute),
			s.Left(border),
			s.Top(border),
			s.Width(inner),
			s.Height(height-2*border),
			s.Align(s.Center),
			s.Justify(s.Center),
		)).Draw(fillHex(s.Palette.Surface)).Children(func() {
			art(artSpec{
				Size:       face,
				Radius:     max(2, round(face*0.1)),
				Background: s.Palette.Surface,
				Ink:        s.Palette.TextMuted,
				FontSize:   max(11, round(size*0.28)),
				Name:       props.Name,
				URL:        props.Picture,
			})
		})
		if stars > 0 {
			portraitStars(stars, size)
		}
		if len(props.Items) > 0 {
			portraitGears(props.Items, size)
		}
	})
}

func portraitStars(stars int, size float32) {
	ui.Row().Style(s.Of(
		s.Position(s.Absolute),
		s.Top(1),
		s.Left(0),
		s.Width(size),
		s.Justify(s.Center),
		s.Gap(2),
	)).Children(func() {
		for i := 0; i < stars; i++ {
			ui.Box().Style(s.Of(
				s.Width(6),
				s.Height(6),
				s.Radius(3),
				s.Background(app.Tokens.Gold),
			))
		}
	})
}

func portraitGears(items []GearRef, size float32) {
	ui.Row().Style(s.Of(
		s.Position(s.Absolute),
		s.Bottom(0),
		s.Left(0),
		s.Width(size),
		s.Justify(s.Center),
		s.Gap(2),
	)).Children(func() {
		for i, item := range items {
			if i >= 3 {
				break
			}
			art(artSpec{
				Size:       16,
				Radius:     2,
				Background: s.Palette.SurfaceHover,
				Ink:        s.Palette.TextMuted,
				FontSize:   9,
				Border:     true,
				Name:       gearLabel(item),
				URL:        item.Src,
			})
		}
	})
}
