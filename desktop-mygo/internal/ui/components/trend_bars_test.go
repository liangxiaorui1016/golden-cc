package components

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func testTrendPoints() []data.TrendPoint {
	return []data.TrendPoint{
		{Date: "2026-01-10", Top4Rate: data.Num(48.2), AvgPlacement: data.Num(4.31)},
		{Date: "2026-01-11", Top4Rate: data.Num(51.5), AvgPlacement: data.Num(4.12)},
		{Date: "2026-01-12", Top4Rate: data.Number{}, AvgPlacement: data.Num(4.5)},
		{Date: "2026-01-13", Top4Rate: data.Num(55.9), AvgPlacement: data.Num(3.88)},
	}
}

func TestTrendPointsFilterAndTrim(t *testing.T) {
	points := testTrendPoints()
	got := TrendPoints(points)
	if len(got) != 3 {
		t.Fatalf("points = %d, want 3 (invalid top4 dropped)", len(got))
	}
	many := make([]data.TrendPoint, 0, 14)
	for i := 0; i < 14; i++ {
		many = append(many, data.TrendPoint{Date: "2026-01-01", Top4Rate: data.Num(float64(i))})
	}
	if got := TrendPoints(many); len(got) != 10 || got[0].Top4Rate.Float() != 4 {
		t.Fatalf("trim = %d points starting at %v", len(got), got[0].Top4Rate.Float())
	}
}

func TestTrendHoverText(t *testing.T) {
	points := TrendPoints(testTrendPoints())
	if got := trendHoverText(points, -1); got != "前四率" {
		t.Errorf("idle text = %q", got)
	}
	if got := trendHoverText(points, 1); got != "01-11 · 前四 51.5% · 均排 4.12" {
		t.Errorf("hover text = %q", got)
	}
	noAvg := []data.TrendPoint{{Date: "2026-02-01", Top4Rate: data.Num(50)}}
	if got := trendHoverText(noAvg, 0); got != "02-01 · 前四 50.0% · 均排 —" {
		t.Errorf("hover text without avg = %q", got)
	}
	if got := trendTicks(); len(trendTickIndexes(3)) != got {
		t.Errorf("ticks = %v, want %d entries", trendTickIndexes(3), got)
	}
}

func trendTicks() int { return 5 }

func TestTrendBarsEmpty(t *testing.T) {
	tt := testTester(t, func() {
		TrendBars(TrendBarsProps{})
	}, 400, 300)
	if !tt.HasExactText("暂无趋势数据") {
		t.Fatalf("empty state missing, texts %q", tt.Texts())
	}
}

func TestTrendBarsRendersAxesAndHover(t *testing.T) {
	tt := testTester(t, func() {
		TrendBars(TrendBarsProps{Points: testTrendPoints()})
	}, 520, 360)
	for _, want := range []string{"前四率（每日）", "100%", "50%", "0%", "01-10", "01-13"} {
		if !tt.HasExactText(want) {
			t.Errorf("trend text %q missing, texts %q", want, tt.Texts())
		}
	}
	if !tt.HasExactText("前四率") {
		t.Errorf("idle tooltip missing, texts %q", tt.Texts())
	}
	rect, ok := tt.Find("近况趋势：每日前四率")
	if !ok {
		t.Fatalf("plot not found, texts %q", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("均排") {
		t.Fatalf("hover tooltip missing, texts %q", tt.Texts())
	}
}
