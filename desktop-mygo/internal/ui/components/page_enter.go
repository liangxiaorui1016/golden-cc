package components

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func PageEnter(content func()) ui.Element {
	return kit.Arrive(ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16))).Children(content), kit.From{Fade: 1}, 0)
}

func Placeholder() ui.Element {
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Padding(0, 24, 0, 24))).Children(func() {
		typography.Caption("内容待接入。")
	})
}
