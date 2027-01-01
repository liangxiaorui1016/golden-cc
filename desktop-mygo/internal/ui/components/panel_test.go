package components

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestPanelAndSectionHeader(t *testing.T) {
	tt := testTester(t, func() {
		Panel(PanelProps{Children: func() {
			SectionHeader(SectionHeaderProps{
				Title:  "阵容构成",
				Action: func() { MeterBar(fp(50), s.Palette.Accent) },
			})
		}})
	}, 420, 260)
	if !tt.HasExactText("阵容构成") {
		t.Fatalf("section title missing, texts %q", tt.Texts())
	}
}

func TestSectionHeaderAccent(t *testing.T) {
	tt := testTester(t, func() {
		SectionHeader(SectionHeaderProps{Title: "第一名", Accent: s.Palette.Danger})
	}, 320, 120)
	if !tt.HasExactText("第一名") {
		t.Fatalf("accented header missing, texts %q", tt.Texts())
	}
}

func TestMetricTile(t *testing.T) {
	tt := testTester(t, func() {
		MetricTile(MetricTileProps{Label: "前四率", Value: "52.3%", Hint: "高于均值"})
		MetricTile(MetricTileProps{Label: "均排", Value: "4.12", Tone: ToneUp, Plain: true})
	}, 460, 240)
	for _, want := range []string{"前四率", "52.3%", "高于均值", "均排", "4.12"} {
		if !tt.HasExactText(want) {
			t.Errorf("metric text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestStatStripAndMeterBar(t *testing.T) {
	tt := testTester(t, func() {
		StatStrip(StatStripProps{Items: []StatStripItem{
			{Label: "场次", Value: "1.2万"},
			{Label: "前四率", Value: "52.3%", Tone: ToneUp, Hint: "稳", Meter: &StatStripMeter{Value: fp(52.3), Tone: s.Palette.Accent}},
			{Label: "登顶率", Value: "12.5%", Tone: ToneDown},
		}})
		MeterBar(fp(40), s.Palette.Accent)
	}, 600, 260)
	for _, want := range []string{"场次", "1.2万", "前四率", "52.3%", "登顶率", "12.5%"} {
		if !tt.HasExactText(want) {
			t.Errorf("strip text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestLoadingPlaceholders(t *testing.T) {
	tt := testTester(t, func() {
		LoadingCards(2)
		LoadingRows(3)
	}, 900, 700)
	if texts := tt.Texts(); len(texts) != 0 {
		t.Errorf("placeholders should carry no text, got %q", texts)
	}
	tt2 := testTester(t, func() {
		LoadingCards(0)
		LoadingRows(0)
	}, 900, 700)
	if texts := tt2.Texts(); len(texts) != 0 {
		t.Errorf("default placeholders should carry no text, got %q", texts)
	}
}

func TestEmptyHintAndErrorText(t *testing.T) {
	tt := testTester(t, func() {
		EmptyHint(EmptyHintProps{Text: "暂无收藏", Action: func() {
			MeterBar(fp(10), s.Palette.Accent)
		}})
	}, 460, 220)
	if !tt.HasExactText("暂无收藏") {
		t.Fatalf("empty hint missing, texts %q", tt.Texts())
	}
	if got := ErrorText(nil); got != "请检查网络连接后重试。" {
		t.Errorf("error text = %q", got)
	}
}
