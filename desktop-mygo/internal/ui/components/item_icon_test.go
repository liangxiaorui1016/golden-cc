package components

import "testing"

func TestItemTraitGameIconFallback(t *testing.T) {
	tt := testTester(t, func() {
		ItemIcon(IconProps{Name: "无尽之刃"})
		TraitIcon(IconProps{Name: "神谕者"})
		GameIcon(IconProps{Name: "珠光莲花"})
	}, 300, 200)
	for _, want := range []string{"无", "神", "珠"} {
		if !tt.HasExactText(want) {
			t.Errorf("icon fallback %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestIconSizeDefaults(t *testing.T) {
	if maxSideFor(44) != 132 {
		t.Errorf("max side = %d, want 132", maxSideFor(44))
	}
	if maxSideFor(10) != 64 {
		t.Errorf("max side floor = %d, want 64", maxSideFor(10))
	}
	tt := testTester(t, func() {
		ItemIcon(IconProps{Name: "剑", Size: 48})
	}, 200, 200)
	if !tt.HasExactText("剑") {
		t.Fatalf("sized icon fallback missing, texts %q", tt.Texts())
	}
}
