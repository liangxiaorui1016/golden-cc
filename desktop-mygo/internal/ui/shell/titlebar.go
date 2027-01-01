package shell

import (
	"sync"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

const (
	TitleBarHeight float32 = 40
	titleBarTitle          = "金铲铲助手"
	brandLabelOpen         = "收起侧边栏"
	brandLabelShut         = "展开侧边栏"
	brandFoldIcon          = "panel-left"
	brandInset     float32 = 12
	brandButton    float32 = 32
	brandLogo      float32 = 28
	brandFold      float32 = 20
	brandRadius    float32 = 8
)

var (
	brandMu     sync.RWMutex
	brandData   []byte
	brandBitmap *ui.Bitmap
)

func SetLogoAsset(data []byte) {
	brandMu.Lock()
	brandData = data
	brandBitmap = nil
	brandMu.Unlock()
}

func logoBitmap() *ui.Bitmap {
	brandMu.RLock()
	cached, data := brandBitmap, brandData
	brandMu.RUnlock()
	if cached != nil || len(data) == 0 {
		return cached
	}
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	brandMu.Lock()
	brandBitmap = bitmap
	brandMu.Unlock()
	return bitmap
}

func TitleBar(a *app.App) ui.Element {
	c := ui.Current()
	bar := c.TitleBar()
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.NoShrink(true), s.Background(s.Palette.Background))).Children(func() {
		ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
			b := bar.Get()
			return s.Of(
				s.Width(s.Fill),
				s.Height(max(b.Height, TitleBarHeight)),
				s.Align(s.Stretch),
				s.Padding(0, b.Right+12, 0, b.Left),
			)
		})).Children(func() {
			brand(a)
			ui.Text(titleBarTitle).Style(s.Of(
				s.AlignSelf(s.Center),
				s.FontWeight(s.Semibold),
				s.FontSize(14),
				s.SingleLine(true),
				s.Padding(0, 0, 0, brandInset),
			))
			ui.Box().Style(s.Grow(1))
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
	})
}

func brand(a *app.App) ui.Element {
	hovered := ui.NewSignal(false)
	return ui.Row().Style(s.Dynamic(func() s.Attr {
		width := SidebarWidth
		if a.Collapsed().Get() {
			width = SidebarWidthShut
		}
		return s.Of(
			s.Width(width),
			s.Height(s.Fill),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Padding(0, 0, 0, brandInset),
			s.Background(app.Tokens.Sidebar.Background),
		)
	})).Children(func() {
		ui.Row().Style(s.Of(
			s.Width(brandButton),
			s.Height(brandButton),
			s.NoShrink(true),
			s.Radius(brandRadius),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		)).Role(ui.RoleButton).Label(func() string {
			if a.Collapsed().Get() {
				return brandLabelShut
			}
			return brandLabelOpen
		}).OnClick(a.ToggleSidebar).OnHover(hovered.Set).Children(func() {
			ui.DynamicOn(hovered.Get, func(in bool) {
				brandGlyph(in)
			})
		})
	})
}

func brandGlyph(hovered bool) {
	if bitmap := logoBitmap(); bitmap != nil && !hovered {
		ui.Image(bitmap).Fit(ui.Contain).Style(s.Of(
			s.Width(brandLogo),
			s.Height(brandLogo),
		))
		return
	}
	ui.Icon(icon.Must(brandFoldIcon)).Style(s.Of(
		s.Width(brandFold),
		s.Height(brandFold),
		s.TextColor(s.Palette.TextMuted),
	))
}
