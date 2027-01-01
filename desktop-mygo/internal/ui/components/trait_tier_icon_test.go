package components

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTraitTierTones(t *testing.T) {
	cases := []struct {
		color string
		tone  TraitTone
		label string
	}{
		{"1", TraitBronze, "青铜"},
		{"2", TraitSilver, "白银"},
		{"3", TraitGold, "黄金"},
		{"4", TraitPrismatic, "棱彩"},
		{"", TraitPrismatic, "棱彩"},
		{" 2 ", TraitSilver, "白银"},
	}
	for _, c := range cases {
		if got := TraitTierTone(c.color); got != c.tone {
			t.Errorf("tone(%q) = %q, want %q", c.color, got, c.tone)
		}
		if got := TraitTierLabel(c.color); got != c.label {
			t.Errorf("label(%q) = %q, want %q", c.color, got, c.label)
		}
	}
}

func TestTraitTierIconRendersThreshold(t *testing.T) {
	tt := testTester(t, func() {
		TraitTierIcon(TraitTierIconProps{Threshold: "6", Color: "3", Size: 32})
	}, 200, 200)
	if !tt.HasExactText("6") {
		t.Fatalf("threshold missing, texts %q", tt.Texts())
	}
}

func TestTraitTierIconUsesAssets(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "assets", "trait-tier-gold.png"))
	if err != nil {
		t.Skipf("asset missing: %v", err)
	}
	SetTraitTierAssets(TraitTierAssets{Gold: data})
	t.Cleanup(func() { SetTraitTierAssets(TraitTierAssets{}) })
	if bitmap := traitBitmap(TraitGold); bitmap == nil {
		t.Fatal("gold asset not decoded")
	}
	if bitmap := traitBitmap(TraitBronze); bitmap != nil {
		t.Fatal("bronze asset should be absent")
	}
	tt := testTester(t, func() {
		TraitTierIcon(TraitTierIconProps{Threshold: "3", Color: "3", Size: 40})
	}, 200, 200)
	if !tt.HasExactText("3") {
		t.Fatalf("threshold missing with asset, texts %q", tt.Texts())
	}
}
