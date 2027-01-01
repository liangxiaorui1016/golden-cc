package pages

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func TestAboutPageShowsVersion(t *testing.T) {
	a := app.New()
	tester := pageTester(t, func() {
		About(a)
	})
	waitText(t, tester, "关于")
	waitText(t, tester, "金铲铲助手 v0.1.0")
	waitText(t, tester, "金铲铲助手")
	waitText(t, tester, "Windows 桌面 · 简体中文")
	waitText(t, tester, "金铲铲之战（国服）的数据查询工具，只读公开数据，不修改游戏。")
	waitText(t, tester, "版本")
	waitText(t, tester, "0.1.0")
	waitText(t, tester, "界面语言")
	waitText(t, tester, "简体中文")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
}

func TestAboutPageLogoFromAssets(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "assets", "jcc-logo.png"))
	if err != nil {
		t.Skipf("asset missing: %v", err)
	}
	SetMechanicArtAssets(map[string][]byte{aboutLogoPath: raw})
	t.Cleanup(func() { SetMechanicArtAssets(nil) })
	a := app.New()
	tester := pageTester(t, func() {
		About(a)
	})
	waitText(t, tester, "金铲铲助手 v0.1.0")
	if bitmap := mechanicBitmap(aboutLogoPath); bitmap == nil {
		t.Fatalf("logo bitmap missing")
	}
	waitText(t, tester, "金铲铲助手")
}

func TestAboutPageFallsBackWithoutLogo(t *testing.T) {
	SetMechanicArtAssets(nil)
	a := app.New()
	tester := pageTester(t, func() {
		About(a)
	})
	waitText(t, tester, "金铲铲助手 v0.1.0")
	if bitmap := mechanicBitmap(aboutLogoPath); bitmap != nil {
		t.Fatalf("logo bitmap should be empty")
	}
	waitText(t, tester, "金铲铲助手")
	waitText(t, tester, "Windows 桌面 · 简体中文")
}
