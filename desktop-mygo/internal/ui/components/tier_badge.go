package components

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

const DefaultTierBadgeSize float32 = 44

type TierBadgeProps struct {
	Tier string
	Size float32
}

func tierIndex(tier string) int {
	switch strings.ToUpper(strings.TrimSpace(tier)) {
	case "S":
		return 0
	case "A":
		return 1
	case "B":
		return 2
	case "C":
		return 3
	case "D":
		return 4
	}
	return -1
}

func tierLetter(tier string) string {
	if i := tierIndex(tier); i >= 0 {
		return string("SABCD"[i])
	}
	return "—"
}

func tierLabel(tier string) string {
	if i := tierIndex(tier); i >= 0 {
		return string("SABCD"[i]) + " 级"
	}
	return "未定级"
}

func TierBadge(props TierBadgeProps) ui.Element {
	index := tierIndex(props.Tier)
	size := props.Size
	if size <= 0 {
		size = DefaultTierBadgeSize
	}
	height := round(size * 1.12)
	inset := max(1.5, round(size*0.05))
	fontSize := round(size * 0.5)
	ring := s.Palette.Border
	plate := s.Palette.SurfaceHover
	ink := s.Palette.TextMuted
	if index >= 0 {
		ring = app.Tokens.TierBadge.Ring[index]
		plate = app.Tokens.TierBadge.Plate[index]
		ink = app.Tokens.TierBadge.Ink[index]
	}
	fillBadge := func(c s.Color) func(p *ui.Painter, r ui.Rect) {
		return func(p *ui.Painter, r ui.Rect) {
			p.FillPath(badgePath(r.X, r.Y, r.W, r.H), c)
		}
	}
	return ui.Box().Style(s.Of(
		s.Width(size),
		s.Height(height),
		s.NoShrink(true),
		s.Position(s.Relative),
	)).Label(tierLabel(props.Tier)).Draw(fillBadge(ring)).Children(func() {
		ui.Box().Style(s.Of(
			s.Position(s.Absolute),
			s.Left(inset),
			s.Top(inset),
			s.Width(size-2*inset),
			s.Height(height-2*inset),
			s.Align(s.Center),
			s.Justify(s.Center),
		)).Draw(fillBadge(plate)).Children(func() {
			ui.Text(tierLetter(props.Tier)).Style(
				s.FontSize(fontSize),
				s.FontWeight(s.Black),
				s.TextColor(ink),
				s.TextAlign(s.Center),
				s.LineHeight(1),
			)
		})
	})
}
