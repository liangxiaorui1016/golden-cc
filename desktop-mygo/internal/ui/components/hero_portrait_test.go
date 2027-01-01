package components

import "testing"

func TestHeroPortraitGeometry(t *testing.T) {
	cases := []struct {
		size   float32
		height float32
		border float32
		face   float32
	}{
		{0, 51, 2, 29},
		{44, 51, 2, 29},
		{60, 69, 3, 39},
		{22, 25, 2, 13},
	}
	for _, c := range cases {
		size := portraitSize(c.size)
		if got := portraitHeight(size); got != c.height {
			t.Errorf("height(%v) = %v, want %v", size, got, c.height)
		}
		border := portraitBorder(size)
		if border != c.border {
			t.Errorf("border(%v) = %v, want %v", size, border, c.border)
		}
		if got := round((size - 2*border) * 0.72); got != c.face {
			t.Errorf("face(%v) = %v, want %v", size, got, c.face)
		}
	}
	if HexRatio != 1.1547 {
		t.Errorf("hex ratio = %v", HexRatio)
	}
	if got := portraitSize(0); got != DefaultPortraitSize {
		t.Errorf("default size = %v", got)
	}
}

func TestHeroPortraitFallback(t *testing.T) {
	tt := testTester(t, func() {
		HeroPortrait(HeroPortraitProps{
			Name:  "瑟提",
			Price: 3,
			Star:  2,
			Items: []GearRef{{Key: "2", Name: "无尽之刃"}},
			Size:  44,
		})
	}, 200, 200)
	if !tt.HasExactText("瑟") {
		t.Fatalf("portrait fallback missing, texts %q", tt.Texts())
	}
	if !tt.HasExactText("无") {
		t.Fatalf("gear fallback missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Logf("untracked reads: %v", u)
	}
}

func TestHeroPortraitClampsStarsAndGears(t *testing.T) {
	tt := testTester(t, func() {
		HeroPortrait(HeroPortraitProps{
			Name:  "盖伦",
			Star:  9,
			Items: []GearRef{{Name: "甲"}, {Name: "乙"}, {Name: "丙"}, {Name: "丁"}},
			Size:  44,
		})
	}, 200, 200)
	if len(tt.Texts()) != 4 {
		t.Fatalf("gear badges should cap at 3, texts %q", tt.Texts())
	}
}
