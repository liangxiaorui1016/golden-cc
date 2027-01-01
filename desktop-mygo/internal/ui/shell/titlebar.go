package shell

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const TitleBarHeight float32 = 40

func TitleBar(dark *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	bar := c.TitleBar()
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Background(s.Palette.Background))).Children(func() {
		ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
			b := bar.Get()
			return s.Of(
				s.Width(s.Fill),
				s.Height(max(b.Height, TitleBarHeight)),
				s.Align(s.Center),
				s.Padding(0, b.Right+12, 0, b.Left+12),
				s.Gap(8),
			)
		})).Children(func() {
			ui.Text("金铲铲助手").Style(s.FontWeight(s.Semibold), s.FontSize(14), s.SingleLine(true))
			ui.Box().Style(s.Grow(1))
			button.ThemeToggle(dark, button.ThemeToggleOptions{Label: "切换外观"})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
	})
}
