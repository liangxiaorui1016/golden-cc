package app

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestThemeTokens(t *testing.T) {
	light := LightTheme()
	dark := DarkTheme()
	cases := []struct {
		name  string
		color s.Color
		wantL s.Color
		wantD s.Color
	}{
		{"background", s.Palette.Background, s.Hex("#f5f2ea"), s.Hex("#0b0e14")},
		{"primary", s.Palette.Accent, s.Hex("#1f3a5c"), s.Hex("#d8b16a")},
		{"border", s.Palette.Border, s.Hex("#e3dccd"), s.Hex("#232b3b")},
		{"gold", Tokens.Gold, s.Hex("#8a6212"), s.Hex("#e8c070")},
		{"prismatic", Tokens.Prismatic, s.Hex("#0f766e"), s.Hex("#60dace")},
		{"tier-s", Tokens.Tier.Text[0], s.Hex("#8a5a00"), s.Hex("#f0c674")},
		{"chart-1", Tokens.Chart[0], s.Hex("#0f766e"), s.Hex("#2dd4bf")},
		{"rank-8", Tokens.Rank[7], s.Hex("#9f1239"), s.Hex("#fb7185")},
	}
	for _, c := range cases {
		if got := light.Resolve(c.color); got != c.wantL {
			t.Errorf("%s light: got %v, want %v", c.name, got, c.wantL)
		}
		if got := dark.Resolve(c.color); got != c.wantD {
			t.Errorf("%s dark: got %v, want %v", c.name, got, c.wantD)
		}
	}
}
