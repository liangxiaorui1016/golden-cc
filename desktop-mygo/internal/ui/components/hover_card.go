package components

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

const (
	HoverCardWidth      = 320
	HoverCardWidthAuto  = -1
	HoverCardPadding    = 16
	HoverCardGap        = 8
	HoverCardOffset     = 8
	HoverCardDelay      = 180 * time.Millisecond
	HoverCardCloseDelay = 120 * time.Millisecond
)

type HoverCardProps struct {
	Label      string
	Anchor     ui.Element
	Content    func()
	Side       ui.Side
	Align      s.Alignment
	Width      float32
	Delay      time.Duration
	CloseDelay time.Duration
}

func HoverCard(props HoverCardProps) ui.Element {
	anchor := props.Anchor
	if props.Label == "" || props.Content == nil {
		panic("components: HoverCard needs a label and content")
	}
	anchor.Focusable()
	side := props.Side
	if side == 0 {
		side = ui.SideTop
	}
	align := props.Align
	if align == 0 {
		align = s.Start
	}
	width := props.Width
	if width == 0 {
		width = HoverCardWidth
	}
	delay := props.Delay
	if delay == 0 {
		delay = HoverCardDelay
	}
	closeDelay := props.CloseDelay
	if closeDelay == 0 {
		closeDelay = HoverCardCloseDelay
	}
	ui.PreviewCardBase(anchor, func(card ui.Element) {
		base := []s.Attr{s.Padding(HoverCardPadding), s.Gap(HoverCardGap)}
		if width > 0 {
			base = append(base, s.Width(width))
		}
		card.Label(props.Label).
			BaseStyle(s.Of(base...)).
			Style(
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Radius(kit.Radius(1)),
				s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: app.Tokens.Shadow}),
			)
		kit.Arrive(card, kit.From{Y: -4, Fade: 1}, 0)
		props.Content()
	}, ui.PreviewCardOptions{
		Placement:  ui.Placement{Side: side, Align: align, Offset: HoverCardOffset},
		Delay:      delay,
		CloseDelay: closeDelay,
	})
	return anchor
}
