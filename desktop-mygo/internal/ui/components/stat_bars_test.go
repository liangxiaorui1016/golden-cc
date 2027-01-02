package components

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func TestDistributionRows(t *testing.T) {
	sample := 40.0
	rows := DistributionRows([]data.PlaceDistEntry{
		{Ranking: 1, Count: 10},
		{Ranking: 2, Count: 30},
		{Ranking: 4, Count: 0},
	}, &sample)
	if len(rows) != 8 {
		t.Fatalf("rows = %d, want 8", len(rows))
	}
	if rows[0].Ranking != 1 || rows[0].Count != 10 || rows[0].Percent != 25 {
		t.Errorf("rank 1 = %+v", rows[0])
	}
	if rows[1].Percent != 75 {
		t.Errorf("rank 2 percent = %v, want 75", rows[1].Percent)
	}
	if rows[2].Count != 0 || rows[2].Percent != 0 {
		t.Errorf("rank 3 = %+v", rows[2])
	}
}

func TestDistributionRowsFallsBackToSampleCount(t *testing.T) {
	sample := 20.0
	rows := DistributionRows(nil, &sample)
	for _, row := range rows {
		if row.Percent != 0 {
			t.Fatalf("empty entries should give zero percents: %+v", row)
		}
	}
}

func TestDistributionBars(t *testing.T) {
	tt := testTester(t, func() {
		DistributionBars(DistributionBarsProps{Entries: []data.PlaceDistEntry{
			{Ranking: 1, Count: 1},
			{Ranking: 2, Count: 3},
		}})
	}, 400, 300)
	for _, want := range []string{"1", "2", "25.0%", "75.0%"} {
		if !tt.HasExactText(want) {
			t.Errorf("legend %q missing, texts %q", want, tt.Texts())
		}
	}
	if !tt.HasText("第 1 名 25.0%") {
		t.Errorf("legend label missing, texts %q", tt.Texts())
	}
}

func TestDistributionBarsEmpty(t *testing.T) {
	tt := testTester(t, func() {
		DistributionBars(DistributionBarsProps{})
	}, 400, 200)
	if !tt.HasExactText("暂无名次分布数据") {
		t.Fatalf("empty state missing, texts %q", tt.Texts())
	}
}

func TestRateBars(t *testing.T) {
	top4, top, play := 52.34, 12.5, 8.0
	tt := testTester(t, func() {
		RateBars(RateBarsProps{Top4Rate: &top4, TopRate: &top, PlayRate: &play, Fill: true})
	}, 400, 300)
	for _, want := range []string{"前四率", "登顶率", "出场率", "52.3%", "12.5%", "8.00/8"} {
		if !tt.HasExactText(want) {
			t.Errorf("rate bar text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestSegmentMeterClamps(t *testing.T) {
	cases := []struct {
		value *float64
		want  float64
	}{
		{nil, 0},
		{fp(-10), 0},
		{fp(150), 100},
		{fp(50), 50},
	}
	for _, c := range cases {
		if got := clampPercent(c.value); got != c.want {
			t.Errorf("clamp(%v) = %v, want %v", c.value, got, c.want)
		}
	}
	low := 0.0
	tt := testTester(t, func() {
		SegmentMeter(SegmentMeterProps{Label: "前四率", Value: &low})
	}, 300, 120)
	if !tt.HasExactText("0.0%") {
		t.Errorf("missing percent text, texts %q", tt.Texts())
	}
}

func TestMiniStatTones(t *testing.T) {
	tt := testTester(t, func() {
		MiniStat(MiniStatProps{Label: "前四", Value: "55.2%"})
		MiniStat(MiniStatProps{Label: "均排", Value: "2.31", Tone: ToneUp})
		MiniStat(MiniStatProps{Label: "变化", Value: "-0.4", Tone: ToneDown})
	}, 300, 200)
	for _, want := range []string{"前四", "55.2%", "均排", "2.31", "变化", "-0.4"} {
		if !tt.HasExactText(want) {
			t.Errorf("mini stat %q missing, texts %q", want, tt.Texts())
		}
	}
}

func fp(value float64) *float64 {
	return &value
}
