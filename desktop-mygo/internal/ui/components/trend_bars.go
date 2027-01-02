package components

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	TrendPlotHeight float32 = 160
	TrendAxisWidth  float32 = 40
	TrendMaxPoints  int     = 10
	TrendTicks      int     = 5
	TrendMinSample  float64 = 10
)

type TrendBarsProps struct {
	Points []data.TrendPoint
}

func TrendPoints(points []data.TrendPoint) []data.TrendPoint {
	start := max(0, len(points)-TrendMaxPoints)
	out := make([]data.TrendPoint, 0, TrendMaxPoints)
	for _, point := range points[start:] {
		if !point.Top4Rate.Valid {
			continue
		}
		if point.SampleCount.Valid && point.SampleCount.Value < TrendMinSample {
			continue
		}
		out = append(out, point)
	}
	return out
}

func trendDayLabel(date string) string {
	short := DateShort(date)
	if len(short) >= 10 {
		return short[5:]
	}
	return short
}

func trendHoverText(points []data.TrendPoint, index int) string {
	if index < 0 || index >= len(points) {
		return "前四率"
	}
	point := points[index]
	avg := "—"
	if point.AvgPlacement.Valid {
		avg = strconv.FormatFloat(point.AvgPlacement.Value, 'f', 2, 64)
	}
	return trendDayLabel(point.Date) + " · 前四 " + FormatPercent(point.Top4Rate.Ptr()) + " · 均排 " + avg
}

func TrendBars(props TrendBarsProps) ui.Element {
	points := TrendPoints(props.Points)
	if len(points) == 0 {
		return ui.Text("暂无趋势数据").Style(s.Of(
			s.FontSize(14),
			s.TextColor(s.Palette.TextMuted),
		))
	}
	hovered := ui.NewSignal(-1)
	return ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(8))).Children(func() {
		ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(4))).Children(func() {
			ui.Box().Style(s.Of(
				s.Width(8),
				s.Height(8),
				s.Radius(4),
				s.Background(app.Tokens.Chart[0]),
			))
			ui.Text("前四率（每日）").Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		})
		ui.DynamicOn(hovered.Get, func(index int) {
			ui.Text(trendHoverText(points, index)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		})
		ui.Row().Style(s.Of(s.Width(s.Fill), s.Align(s.Start), s.Gap(0))).Children(func() {
			trendYAxis()
			ui.Column().Style(s.Of(s.Grow(1), s.Gap(4))).Children(func() {
				trendPlot(points, hovered)
				trendXAxis(points)
			})
		})
	})
}

func trendYAxis() {
	ui.Column().Style(s.Of(
		s.Width(TrendAxisWidth),
		s.Height(TrendPlotHeight),
		s.NoShrink(true),
		s.Justify(s.SpaceBetween),
		s.Align(s.End),
		s.Padding(0, 6, 0, 0),
	)).Children(func() {
		for _, label := range []string{"100%", "50%", "0%"} {
			ui.Text(label).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		}
	})
}

func trendXAxis(points []data.TrendPoint) {
	ui.Row().Style(s.Of(
		s.Width(s.Fill),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
	)).Children(func() {
		seen := map[int]bool{}
		for _, index := range trendTickIndexes(len(points)) {
			if seen[index] {
				continue
			}
			seen[index] = true
			ui.Text(trendDayLabel(points[index].Date)).Style(s.Of(
				s.FontSize(12),
				s.TextColor(s.Palette.TextMuted),
			))
		}
	})
}

func trendTickIndexes(n int) []int {
	if n <= 1 {
		return []int{0}
	}
	out := make([]int, 0, TrendTicks)
	for i := 0; i < TrendTicks; i++ {
		out = append(out, int(round(float32(i)*float32(n-1)/float32(TrendTicks-1))))
	}
	return out
}

func trendPlot(points []data.TrendPoint, hovered *ui.Signal[int]) ui.Element {
	plot := ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(TrendPlotHeight)))
	plot.OnPointerMove(func(x, _ float32) {
		width := plot.LayoutBounds().W
		if width <= 0 {
			return
		}
		index := int(x / width * float32(len(points)))
		hovered.Set(int(pin(float32(index), 0, float32(len(points)-1))))
	})
	plot.OnHover(func(in bool) {
		if !in {
			hovered.Set(-1)
		}
	})
	plot.Label("近况趋势：每日前四率")
	plot.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTrend(p, r, points, hovered.Peek())
	})
	ui.Effect(func() {
		hovered.Get()
		plot.Repaint()
	})
	return plot
}

func trendX(index, n int, width float32) float32 {
	if n <= 1 {
		return width / 2
	}
	return width * float32(index) / float32(n-1)
}

func trendY(rate float32, height float32) float32 {
	return height - height*pin(rate/100, 0, 1)
}

func appendSmooth(path *ui.Path, xs, ys []float32) {
	path.MoveTo(xs[0], ys[0])
	for i := 1; i < len(xs); i++ {
		path.QuadTo(xs[i-1], ys[i-1], (xs[i-1]+xs[i])/2, (ys[i-1]+ys[i])/2)
	}
	last := len(xs) - 1
	path.LineTo(xs[last], ys[last])
}

func drawTrend(p *ui.Painter, r ui.Rect, points []data.TrendPoint, hovered int) {
	if len(points) == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	for _, level := range []float32{0, 0.5, 1} {
		y := r.Y + r.H*level
		p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border)
	}
	xs := make([]float32, len(points))
	ys := make([]float32, len(points))
	for i, point := range points {
		xs[i] = r.X + trendX(i, len(points), r.W)
		ys[i] = r.Y + trendY(float32(point.Top4Rate.Float()), r.H)
	}
	ink := app.Tokens.Chart[0]
	base := r.Y + r.H
	area := new(ui.Path)
	area.MoveTo(xs[0], base)
	area.LineTo(xs[0], ys[0])
	for i := 1; i < len(xs); i++ {
		area.QuadTo(xs[i-1], ys[i-1], (xs[i-1]+xs[i])/2, (ys[i-1]+ys[i])/2)
	}
	area.LineTo(xs[len(xs)-1], ys[len(ys)-1])
	area.LineTo(xs[len(xs)-1], base)
	area.Close()
	p.FillPath(area, ink.Alpha(0.18))
	line := new(ui.Path)
	appendSmooth(line, xs, ys)
	p.StrokePath(line, 2, ink)
	if hovered >= 0 && hovered < len(xs) {
		p.Line(xs[hovered], r.Y, xs[hovered], base, 1, s.Palette.Border)
	}
	for i := range xs {
		radius := float32(5)
		if i == hovered {
			radius = 6
		}
		p.FillPath(new(ui.Path).Circle(xs[i], ys[i], radius), s.Palette.Surface)
		p.FillPath(new(ui.Path).Circle(xs[i], ys[i], radius-2), ink)
	}
}
