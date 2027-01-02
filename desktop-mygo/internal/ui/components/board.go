package components

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	BoardDefaultSize   float32 = 48
	BoardMaxSize       float32 = 80
	BoardMinSize       float32 = 16
	BoardRowLabelWidth float32 = 12
	BoardRowLabelGap   float32 = 2
	BoardPadding       float32 = 8
	boardChromeWidth   float32 = 2 + 2*BoardPadding + BoardRowLabelWidth + BoardRowLabelGap
)

var boardRows = []int{1, 2, 3, 4}

var boardCols = []int{1, 2, 3, 4, 5, 6, 7}

type BoardUnit struct {
	Key      string
	ID       string
	Position string
	Name     string
	Picture  string
	Price    int
	Star     int
	IsCarry  bool
	Items    []GearRef
}

type BoardProps struct {
	Units  []BoardUnit
	Size   float32
	Width  float32
	Season *data.OfficialSeason
	Plain  bool
}

type BoardMetrics struct {
	Gap      float32
	HexH     float32
	RowStep  float32
	ColStep  float32
	BoardW   float32
	BoardH   float32
	Frame    float32
}

func MetricsOf(size float32) BoardMetrics {
	gap := max(2, round(size/16))
	hexH := round(size * HexRatio)
	rowStep := round(hexH*0.75) + gap
	colStep := size + gap
	return BoardMetrics{
		Gap:     gap,
		HexH:    hexH,
		RowStep: rowStep,
		ColStep: colStep,
		BoardW:  float32(len(boardCols))*colStep + colStep/2,
		BoardH:  float32(len(boardRows))*rowStep + hexH - rowStep + gap,
		Frame:   max(2, round(size/32)),
	}
}

func BoardFitSize(width float32) float32 {
	if width <= 0 {
		return BoardDefaultSize
	}
	available := width - boardChromeWidth
	for size := BoardMaxSize; size >= BoardMinSize; size-- {
		if MetricsOf(size).BoardW <= available {
			return size
		}
	}
	return BoardMinSize
}

func boardSize(props BoardProps) float32 {
	if props.Size > 0 {
		return props.Size
	}
	if props.Width > 0 {
		return BoardFitSize(props.Width)
	}
	return BoardDefaultSize
}

func boardSlotColor(row, col int) s.Color {
	if (row+col)%2 == 0 {
		return app.Tokens.Board.Light
	}
	return app.Tokens.Board.Dark
}

func boardUnitAt(units []BoardUnit, position string) *BoardUnit {
	for i := range units {
		if units[i].Position == position {
			return &units[i]
		}
	}
	return nil
}

func Board(props BoardProps) ui.Element {
	if props.Size > 0 || props.Width > 0 {
		return boardAt(props, boardSize(props))
	}
	host := ui.Column().Style(s.Of(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Start),
	))
	fitted := host.Size()
	host.Children(func() {
		ui.DynamicOn(func() float32 {
			return BoardFitSize(fitted.Get().Width)
		}, func(size float32) {
			boardAt(props, size)
		})
	})
	return host
}

func boardAt(props BoardProps, size float32) ui.Element {
	m := MetricsOf(size)
	return ui.Column().Style(s.Of(s.Align(s.Start))).Children(func() {
		ui.Row().Style(s.Of(
			s.Padding(BoardPadding),
			s.Radius(12),
			s.Background(app.Tokens.Board.Edge),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Gap(BoardRowLabelGap),
			s.Align(s.Start),
		)).Children(func() {
			boardRowLabels(m)
			boardSlots(props, size, m)
		})
	})
}

func boardRowLabels(m BoardMetrics) {
	ui.Box().Style(s.Of(
		s.Width(BoardRowLabelWidth),
		s.Height(m.BoardH),
		s.NoShrink(true),
		s.Position(s.Relative),
	)).Children(func() {
		for _, row := range boardRows {
			ui.Box().Style(s.Of(
				s.Position(s.Absolute),
				s.Top(float32(row-1)*m.RowStep),
				s.Left(0),
				s.Width(BoardRowLabelWidth),
				s.Height(m.HexH),
				s.Align(s.Center),
				s.Justify(s.Center),
			)).Children(func() {
				ui.Text(strconv.Itoa(row)).Style(s.Of(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				))
			})
		}
	})
}

func boardSlots(props BoardProps, size float32, m BoardMetrics) {
	ui.Box().Style(s.Of(
		s.Width(m.BoardW),
		s.Height(m.BoardH),
		s.NoShrink(true),
		s.Position(s.Relative),
	)).Children(func() {
		for _, row := range boardRows {
			offset := float32(0)
			if (row-1)%2 == 1 {
				offset = m.ColStep / 2
			}
			ui.Row().Style(s.Of(
				s.Position(s.Absolute),
				s.Top(float32(row-1)*m.RowStep),
				s.Left(offset),
				s.Height(m.HexH),
				s.Gap(m.Gap),
				s.Align(s.Center),
			)).Children(func() {
				for _, col := range boardCols {
					boardCell(props, row, col, size, m)
				}
			})
		}
	})
}

func boardCell(props BoardProps, row, col int, size float32, m BoardMetrics) {
	position := strconv.Itoa(row) + "," + strconv.Itoa(col)
	unit := boardUnitAt(props.Units, position)
	ui.Box().Style(s.Of(
		s.Width(size),
		s.Height(m.HexH),
		s.NoShrink(true),
		s.Position(s.Relative),
	)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.FillPath(hexPath(r.X, r.Y, r.W, r.H), app.Tokens.Board.Edge)
		p.FillPath(hexPath(r.X+m.Frame, r.Y+m.Frame, r.W-2*m.Frame, r.H-2*m.Frame), boardSlotColor(row, col))
	}).Children(func() {
		if unit == nil {
			return
		}
		portrait := func() {
			HeroPortrait(HeroPortraitProps{
				Name:    unit.Name,
				Picture: unit.Picture,
				Price:   unit.Price,
				Star:    unit.Star,
				Items:   unit.Items,
				Size:    size - 4,
			})
		}
		ui.Box().Style(s.Of(
			s.Position(s.Absolute),
			s.Left(0),
			s.Top(0),
			s.Width(size),
			s.Height(m.HexH),
			s.Align(s.Center),
			s.Justify(s.Center),
		)).Children(func() {
			if props.Plain {
				portrait()
				return
			}
			EntityHover(EntityHoverProps{
				Season: props.Season,
				Entity: EntityRef{
					Kind:    EntityHero,
					ID:      unit.ID,
					Name:    unit.Name,
					Picture: unit.Picture,
					Price:   unit.Price,
				},
				Trigger: portrait,
			})
		})
	})
}
