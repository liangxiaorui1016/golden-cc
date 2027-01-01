package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestView(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 1280, 820)
	if !tt.HasText("金铲铲助手") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if !tt.HasText("当前外观：浅色") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if err := tt.Click("切换外观"); err != nil {
		t.Fatal(err)
	}
	if !a.Dark().Peek() {
		t.Fatal("appearance did not switch to dark")
	}
	if !tt.HasText("当前外观：深色") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
