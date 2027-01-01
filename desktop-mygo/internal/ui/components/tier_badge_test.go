package components

import "testing"

func TestTierBadgeCases(t *testing.T) {
	cases := []struct {
		tier   string
		index  int
		letter string
		label  string
	}{
		{"s", 0, "S", "S 级"},
		{" A ", 1, "A", "A 级"},
		{"b", 2, "B", "B 级"},
		{"C", 3, "C", "C 级"},
		{"d", 4, "D", "D 级"},
		{"", -1, "—", "未定级"},
		{"X", -1, "—", "未定级"},
	}
	for _, c := range cases {
		if got := tierIndex(c.tier); got != c.index {
			t.Errorf("tierIndex(%q) = %d, want %d", c.tier, got, c.index)
		}
		if got := tierLetter(c.tier); got != c.letter {
			t.Errorf("tierLetter(%q) = %q, want %q", c.tier, got, c.letter)
		}
		if got := tierLabel(c.tier); got != c.label {
			t.Errorf("tierLabel(%q) = %q, want %q", c.tier, got, c.label)
		}
	}
}

func TestTierBadgeRenders(t *testing.T) {
	tt := testTester(t, func() {
		TierBadge(TierBadgeProps{Tier: "S"})
		TierBadge(TierBadgeProps{Tier: ""})
	}, 300, 200)
	if !tt.HasExactText("S") {
		t.Errorf("tier letter missing, texts %q", tt.Texts())
	}
	if !tt.HasExactText("—") {
		t.Errorf("undetermined tier letter missing, texts %q", tt.Texts())
	}
	if !tt.HasText("S 级") && !tt.HasExactText("S 级") {
		t.Logf("label read by assistive tech: texts %q", tt.Texts())
	}
}
