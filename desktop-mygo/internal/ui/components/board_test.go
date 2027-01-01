package components

import "testing"

func TestBoardMetricsMatchLegacy(t *testing.T) {
	cases := []struct {
		size  float32
		want  BoardMetrics
	}{
		{48, BoardMetrics{Gap: 3, HexH: 55, RowStep: 44, ColStep: 51, BoardW: 382.5, BoardH: 190, Frame: 2}},
		{80, BoardMetrics{Gap: 5, HexH: 92, RowStep: 74, ColStep: 85, BoardW: 637.5, BoardH: 319, Frame: 3}},
		{16, BoardMetrics{Gap: 2, HexH: 18, RowStep: 16, ColStep: 18, BoardW: 135, BoardH: 68, Frame: 2}},
	}
	for _, c := range cases {
		got := MetricsOf(c.size)
		if got != c.want {
			t.Errorf("metrics(%v) = %+v, want %+v", c.size, got, c.want)
		}
	}
}

func TestBoardFitSize(t *testing.T) {
	if got := BoardFitSize(0); got != BoardDefaultSize {
		t.Errorf("fit(0) = %v, want %v", got, BoardDefaultSize)
	}
	for _, width := range []float32{200, 320, 500, 800, 1400} {
		size := BoardFitSize(width)
		if size < BoardMinSize || size > BoardMaxSize {
			t.Fatalf("fit(%v) = %v out of range", width, size)
		}
		available := width - boardChromeWidth
		if size > BoardMinSize && MetricsOf(size).BoardW > available {
			t.Errorf("fit(%v) = %v overflows %v (board %v)", width, size, available, MetricsOf(size).BoardW)
		}
		if size < BoardMaxSize && MetricsOf(size+1).BoardW <= available {
			t.Errorf("fit(%v) = %v leaves room for %v", width, size, size+1)
		}
	}
}

func TestBoardRendersSlotLabelsAndUnits(t *testing.T) {
	tt := testTester(t, func() {
		Board(BoardProps{
			Size: 48,
			Units: []BoardUnit{
				{Key: "a", ID: "17553", Position: "1,1", Name: "瑟提", Price: 3, Star: 2},
				{Key: "b", ID: "10001", Position: "4,7", Name: "盖伦", Price: 1},
			},
		})
	}, 600, 400)
	for _, want := range []string{"1", "2", "3", "4", "瑟", "盖"} {
		if !tt.HasExactText(want) {
			t.Errorf("board text %q missing, texts %q", want, tt.Texts())
		}
	}
	if !tt.HasText("预览瑟提") {
		t.Errorf("interactive board missing entity preview label, texts %q", tt.Texts())
	}
}

func TestBoardPlainSkipsEntityPreview(t *testing.T) {
	tt := testTester(t, func() {
		Board(BoardProps{
			Size:  48,
			Plain: true,
			Units: []BoardUnit{{Key: "a", Position: "2,3", Name: "瑟提"}},
		})
	}, 600, 400)
	if tt.HasText("预览瑟提") {
		t.Errorf("plain board should not wrap units, texts %q", tt.Texts())
	}
	if !tt.HasExactText("瑟") {
		t.Errorf("plain board unit portrait missing, texts %q", tt.Texts())
	}
}

func TestBoardSlotColorAlternates(t *testing.T) {
	light := boardSlotColor(1, 1)
	lightAgain := boardSlotColor(2, 2)
	dark := boardSlotColor(1, 2)
	if light != lightAgain {
		t.Error("(1,1) and (2,2) should share the light slot")
	}
	if light == dark {
		t.Error("(1,1) and (1,2) should differ")
	}
}
