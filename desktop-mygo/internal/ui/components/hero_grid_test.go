package components

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func TestHeroGridCells(t *testing.T) {
	count := 12345.0
	tt := testTester(t, func() {
		HeroGrid([]HeroItem{
			{Name: "瑟提", Price: 3, SampleCount: &count},
			{Name: "盖伦", Price: 1},
		})
	}, 460, 320)
	for _, want := range []string{"瑟提", "盖伦", "1.2万 场"} {
		if !tt.HasExactText(want) {
			t.Errorf("hero grid text %q missing, texts %q", want, tt.Texts())
		}
	}
	if len(tt.Texts()) != 5 {
		t.Errorf("hero grid texts = %q", tt.Texts())
	}
}

func TestAiArtIconKinds(t *testing.T) {
	season := testSeason()
	tt := testTester(t, func() {
		AiArtIcon(AiArtIconProps{Art: data.AiArt{Kind: data.AiArtHero, Name: "瑟提"}, Season: season})
		AiArtIcon(AiArtIconProps{Art: data.AiArt{Kind: data.AiArtTrait, Name: "神谕者"}, Season: season})
		AiArtIcon(AiArtIconProps{Art: data.AiArt{Kind: data.AiArtEquip, Name: "无尽之刃"}, Season: season})
		AiArtIcon(AiArtIconProps{Art: data.AiArt{Kind: data.AiArtHex, Name: "珠光莲花"}, Season: season})
	}, 420, 320)
	for _, want := range []string{"瑟", "神", "无", "珠"} {
		if !tt.HasExactText(want) {
			t.Errorf("ai art fallback %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestFormatHelpers(t *testing.T) {
	if got := FormatPercent(fp(52.345)); got != "52.3%" {
		t.Errorf("percent = %q", got)
	}
	if got := FormatPercent(fp(52.3456), 2); got != "52.35%" {
		t.Errorf("percent digits = %q", got)
	}
	if got := FormatPercent(fp(52.345)); got != "52.3%" || got != FormatPercent(fp(52.345), 1) {
		t.Errorf("default digits = %q", got)
	}
	if got := FormatPercent(nil); got != "—" {
		t.Errorf("nil percent = %q", got)
	}
	if got := FormatPickRate(fp(1.36)); got != "1.36/8" {
		t.Errorf("pick rate = %q", got)
	}
	if got := FormatPickRate(fp(3.1)); got != "3.10/8" {
		t.Errorf("pick rate digits = %q", got)
	}
	if got := FormatPickRate(nil); got != "—" {
		t.Errorf("nil pick rate = %q", got)
	}
	if got := FormatNumber(fp(4.12345)); got != "4.12" {
		t.Errorf("number = %q", got)
	}
	if got := FormatInt(fp(1234.6)); got != "1,235" {
		t.Errorf("int = %q", got)
	}
	if got := FormatCompact(fp(123456)); got != "12.3万" {
		t.Errorf("compact = %q", got)
	}
	if got := FormatCompact(fp(1234)); got != "1,234" {
		t.Errorf("compact small = %q", got)
	}
	if got := FormatCompact(fp(1234.5678)); got != "1,234.568" {
		t.Errorf("compact fraction = %q", got)
	}
	if got := FormatDelta(fp(1.5)); got != "+1.50" {
		t.Errorf("delta = %q", got)
	}
	if got := FormatDelta(fp(-0.5)); got != "-0.50" {
		t.Errorf("negative delta = %q", got)
	}
	if got := DateShort("2026-01-15T10:00:00Z"); got != "2026-01-15" {
		t.Errorf("date = %q", got)
	}
	if got := TimeShort("2026-01-15T10:00:00Z"); got != "2026-01-15T10:00" {
		t.Errorf("time = %q", got)
	}
	if got := DateShort(""); got != "—" {
		t.Errorf("empty date = %q", got)
	}
	if got := FirstChar("  瑟提"); got != "瑟" {
		t.Errorf("first char = %q", got)
	}
	if got := FirstChar("   "); got != "?" {
		t.Errorf("blank first char = %q", got)
	}
	if got := pin(120, 0, 100); got != 100 {
		t.Errorf("pin = %v", got)
	}
}
