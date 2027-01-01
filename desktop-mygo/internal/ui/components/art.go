package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
)

type artSpec struct {
	Size       float32
	Radius     float32
	Background s.Color
	Ink        s.Color
	FontSize   float32
	Border     bool
	Name       string
	URL        string
	Extra      []s.Attr
}

func maxSideFor(size float32) int {
	return int(max(64, round(size*3)))
}

func art(spec artSpec) ui.Element {
	attrs := []s.Attr{
		s.Width(spec.Size),
		s.Height(spec.Size),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(spec.Background),
		s.Radius(spec.Radius),
		s.Overflow(s.Clip),
	}
	if spec.Border {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	}
	attrs = append(attrs, spec.Extra...)
	return ui.Box().Style(s.Of(attrs...)).Children(func() {
		if spec.URL != "" {
			netimage.Image(spec.URL, netimage.Options{
				Placeholder: spec.Background,
				Fit:         ui.Cover,
				MaxSide:     maxSideFor(spec.Size),
			}).Style(s.Width(s.Fill), s.Height(s.Fill))
			return
		}
		ui.Text(FirstChar(spec.Name)).Style(
			s.FontSize(spec.FontSize),
			s.FontWeight(s.Semibold),
			s.TextColor(spec.Ink),
			s.SingleLine(true),
		)
	})
}

func hexPath(x, y, w, h float32) *ui.Path {
	p := new(ui.Path)
	p.MoveTo(x+w/2, y)
	p.LineTo(x+w, y+h*0.25)
	p.LineTo(x+w, y+h*0.75)
	p.LineTo(x+w/2, y+h)
	p.LineTo(x, y+h*0.75)
	p.LineTo(x, y+h*0.25)
	p.Close()
	return p
}

func badgePath(x, y, w, h float32) *ui.Path {
	p := new(ui.Path)
	p.MoveTo(x+w*0.5, y)
	p.LineTo(x+w*0.93, y+h*0.25)
	p.LineTo(x+w*0.93, y+h*0.75)
	p.LineTo(x+w*0.5, y+h)
	p.LineTo(x+w*0.07, y+h*0.75)
	p.LineTo(x+w*0.07, y+h*0.25)
	p.Close()
	return p
}

func fillHex(c s.Color) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		p.FillPath(hexPath(r.X, r.Y, r.W, r.H), c)
	}
}

func fillHexInset(c s.Color, inset float32) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) {
		p.FillPath(hexPath(r.X+inset, r.Y+inset, r.W-2*inset, r.H-2*inset), c)
	}
}
