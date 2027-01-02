package components

import (
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func ErrorText(err error) string {
	return data.TftErrorText(err)
}

type PanelProps struct {
	Children func()
	Extra    []s.Attr
}

func Panel(props PanelProps) ui.Element {
	attrs := append([]s.Attr{
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	}, props.Extra...)
	return ui.Column().Style(s.Of(attrs...)).Children(func() {
		if props.Children != nil {
			props.Children()
		}
	})
}

type SectionHeaderProps struct {
	Title  string
	Accent s.Color
	Action func()
}

func SectionHeader(props SectionHeaderProps) ui.Element {
	accent := props.Accent
	if !accent.IsSet() {
		accent = s.Palette.Accent
	}
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(12),
	)).Children(func() {
		ui.Row().Style(s.Of(s.Grow(1), s.Align(s.Center), s.Gap(8))).Children(func() {
			ui.Box().Style(s.Of(
				s.Width(4),
				s.Height(14),
				s.NoShrink(true),
				s.Radius(2),
				s.Background(accent),
			))
			ui.Text(props.Title).Style(s.Of(
				s.NoShrink(true),
				s.FontSize(14),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			))
		})
		if props.Action != nil {
			ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center))).Children(props.Action)
		}
	})
}

type MetricTileProps struct {
	Label string
	Value string
	Hint  string
	Tone  StatTone
	Plain bool
	Extra []s.Attr
}

func MetricTile(props MetricTileProps) ui.Element {
	attrs := []s.Attr{
		s.Grow(1),
		s.MinWidth(112),
		s.Gap(2),
		s.Padding(12, 10),
	}
	if !props.Plain {
		attrs = append(attrs,
			s.Radius(16),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Background(s.Palette.Surface),
		)
	}
	attrs = append(attrs, props.Extra...)
	return ui.Column().Style(s.Of(attrs...)).Children(func() {
		ui.Text(props.Label).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		ui.Text(props.Value).Style(s.Of(
			s.FontSize(20),
			s.FontWeight(s.Semibold),
			s.TextColor(toneColor(props.Tone)),
		))
		if props.Hint != "" {
			ui.Text(props.Hint).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		}
	})
}

type StatStripMeter struct {
	Value *float64
	Tone  s.Color
}

type StatStripItem struct {
	Label string
	Value string
	Hint  string
	Tone  StatTone
	Meter *StatStripMeter
}

type StatStripProps struct {
	Items []StatStripItem
	Plain bool
	Extra []s.Attr
}

func MeterBar(value *float64, tone s.Color, extra ...s.Attr) ui.Element {
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Height(4),
		s.Radius(2),
		s.Overflow(s.Clip),
		s.Background(s.Palette.SurfaceHover),
	}
	attrs = append(attrs, extra...)
	return ui.Row().Style(s.Of(attrs...)).Children(func() {
		ui.Box().Style(s.Of(
			s.Height(s.Fill),
			s.Radius(2),
			s.Width(s.Percent(float32(round(float32(clampPercent(value)))))),
			s.Background(tone),
		))
	})
}

func StatStrip(props StatStripProps) ui.Element {
	attrs := []s.Attr{s.Width(s.Fill), s.Overflow(s.Clip)}
	if !props.Plain {
		attrs = append(attrs,
			s.Radius(16),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Background(s.Palette.Surface),
		)
	}
	attrs = append(attrs, props.Extra...)
	return ui.Row().Style(s.Of(attrs...)).Children(func() {
		for index, item := range props.Items {
			statStripCell(item, index > 0)
		}
	})
}

func statStripCell(item StatStripItem, divided bool) {
	attrs := []s.Attr{
		s.Grow(1),
		s.MinWidth(0),
		s.Gap(2),
		s.Padding(12, 16),
	}
	if divided {
		attrs = append(attrs, s.BorderWidth(s.Pad(0, 0, 0, 1)), s.BorderColor(s.Palette.Border))
	}
	ui.Column().Style(s.Of(attrs...)).Children(func() {
		ui.Text(item.Label).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		ui.Text(item.Value).Style(s.Of(
			s.FontSize(20),
			s.FontWeight(s.Semibold),
			s.TextColor(toneColor(item.Tone)),
			s.SingleLine(true),
		))
		if item.Meter != nil {
			tone := item.Meter.Tone
			if !tone.IsSet() {
				tone = s.Palette.Accent
			}
			MeterBar(item.Meter.Value, tone, s.MarginTop(4))
		}
		if item.Hint != "" {
			ui.Text(item.Hint).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			))
		}
	})
}

const LoadingCardCount = 4

const LoadingRowCount = 5

func LoadingCards(count int) ui.Element {
	if count <= 0 {
		count = LoadingCardCount
	}
	return ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Wrap(true),
		s.Gap(16),
		s.Padding(0, 24, 24, 24),
	)).Children(func() {
		for i := 0; i < count; i++ {
			loadingCard()
		}
	})
}

func loadingCard() {
	ui.Column().Style(s.Of(
		s.Grow(1),
		s.MinWidth(420),
		s.Gap(12),
		s.Padding(16),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)).Children(func() {
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(12))).Children(func() {
			feedback.Skeleton().Style(s.Of(s.Width(36), s.Height(36), s.Radius(8), s.NoShrink(true)))
			ui.Column().Style(s.Of(s.Grow(1), s.Gap(8))).Children(func() {
				feedback.Skeleton().Style(s.Of(s.Width(144), s.Height(16), s.Radius(4)))
				feedback.Skeleton().Style(s.Of(s.Width(208), s.Height(12), s.Radius(4)))
			})
			feedback.Skeleton().Style(s.Of(s.Width(64), s.Height(28), s.Radius(14), s.NoShrink(true)))
		})
		ui.Row().Style(s.Of(s.Gap(8))).Children(func() {
			for i := 0; i < 5; i++ {
				feedback.Skeleton().Style(s.Of(s.Width(44), s.Height(44), s.Radius(12), s.NoShrink(true)))
			}
		})
		feedback.Skeleton().Style(s.Of(s.Width(s.Fill), s.Height(12), s.Radius(4)))
	})
}

func LoadingRows(count int) ui.Element {
	if count <= 0 {
		count = LoadingRowCount
	}
	return ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.Padding(0, 16),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Overflow(s.Clip),
	)).Children(func() {
		for i := 0; i < count; i++ {
			attrs := []s.Attr{s.Align(s.Center), s.Gap(12), s.Padding(12, 0)}
			if i < count-1 {
				attrs = append(attrs, s.BorderWidth(s.Pad(0, 0, 1, 0)), s.BorderColor(s.Palette.Border))
			}
			ui.Row().Style(s.Of(attrs...)).Children(func() {
				feedback.Skeleton().Style(s.Of(s.Width(32), s.Height(32), s.Radius(16), s.NoShrink(true)))
				feedback.Skeleton().Style(s.Of(s.Width(128), s.Height(16), s.Radius(4), s.NoShrink(true)))
				feedback.Skeleton().Style(s.Of(s.Grow(1), s.Height(16), s.Radius(4)))
			})
		}
	})
}

type EmptyHintProps struct {
	Text   string
	Action func()
}

func EmptyHint(props EmptyHintProps) ui.Element {
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(8),
		s.Padding(24, 16),
		s.Radius(16),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.BorderStyle(s.Dashed),
		s.Background(s.Palette.SurfaceHover.Alpha(0.3)),
	}
	return ui.Column().Style(s.Of(attrs...)).Children(func() {
		ui.Text(props.Text).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted)))
		if props.Action != nil {
			props.Action()
		}
	})
}
