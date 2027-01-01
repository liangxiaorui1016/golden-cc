package pages

import (
	"testing"
	"time"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func settleSegments(tester interface{ Advance(time.Duration) }) {
	for i := 0; i < 10; i++ {
		tester.Advance(50 * time.Millisecond)
	}
}

func TestSettingsPageSwitchesAppearance(t *testing.T) {
	a := app.New()
	start := a.Dark().Peek()
	tester := pageTester(t, func() {
		Settings(a)
	})
	waitText(t, tester, "设置")
	waitText(t, tester, "外观")
	waitText(t, tester, "浅色")
	waitText(t, tester, "深色")
	waitText(t, tester, "立即生效并记在本机。")
	if err := tester.Click("深色"); err != nil {
		t.Fatalf("pick dark: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if !a.Dark().Peek() {
		t.Errorf("dark = %v, want true", a.Dark().Peek())
	}
	settleSegments(tester)
	if err := tester.Click("浅色"); err != nil {
		t.Fatalf("pick light: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if a.Dark().Peek() {
		t.Errorf("dark = %v, want false", a.Dark().Peek())
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	a.Dark().Set(start)
}

func TestSettingsPageFollowsAppearance(t *testing.T) {
	a := app.New()
	a.Dark().Set(true)
	tester := pageTester(t, func() {
		Settings(a)
	})
	waitText(t, tester, "外观")
	if err := tester.Click("浅色"); err != nil {
		t.Fatalf("pick light: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if a.Dark().Peek() {
		t.Fatalf("dark stayed true")
	}
	settleSegments(tester)
	if err := tester.Click("深色"); err != nil {
		t.Fatalf("pick dark: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if !a.Dark().Peek() {
		t.Errorf("dark = %v, want true", a.Dark().Peek())
	}
	a.Dark().Set(false)
}
