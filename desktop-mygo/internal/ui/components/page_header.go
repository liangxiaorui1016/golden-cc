package components

import (
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Head struct {
	Title    string
	Eyebrow  string
	Subtitle string
	Meta     string
	Actions  func()
}

func PageHeader(h Head) ui.Element {
	return ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(16), s.Padding(24, 24, 16, 24))).Children(func() {
		ui.Column().Style(s.Of(s.Grow(1), s.Gap(4))).Children(func() {
			if h.Eyebrow != "" {
				typography.Eyebrow(h.Eyebrow)
			}
			typography.Heading(h.Title, 2)
			if h.Subtitle != "" {
				typography.Subtitle(h.Subtitle)
			}
		})
		if h.Meta != "" || h.Actions != nil {
			ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center), s.Gap(12))).Children(func() {
				if h.Meta != "" {
					typography.Caption(h.Meta)
				}
				if h.Actions != nil {
					ui.Row().Style(s.Of(s.NoShrink(true), s.Align(s.Center), s.Gap(8))).Children(h.Actions)
				}
			})
		}
	})
}
