package components

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func TestDetailHeroTraitHeroes(t *testing.T) {
	back := 0
	tt := testTester(t, func() {
		DetailHero(DetailHeroProps{
			Kind:      data.StatsTrait,
			Name:      "神谕者",
			Chip:      "2 档",
			Heroes:    []HeroItem{{Name: "盖伦", Price: 1}, {Name: "娑娜", Price: 5}},
			OnBack:    func() { back++ },
			BackLabel: "返回羁绊列表",
		})
	}, 900, 320)
	for _, want := range []string{"神谕者", "2 档", "所属英雄", "盖伦", "娑娜"} {
		if !tt.HasExactText(want) {
			t.Errorf("detail hero text %q missing, texts %q", want, tt.Texts())
		}
	}
	if err := tt.Click("返回羁绊列表"); err != nil {
		t.Fatalf("back click: %v", err)
	}
	if back != 1 {
		t.Errorf("back called %d times", back)
	}
}

func TestDetailHeroChipAndInitial(t *testing.T) {
	tt := testTester(t, func() {
		DetailHero(DetailHeroProps{
			Kind:      data.StatsEquip,
			Name:      "无尽之刃",
			Chip:      "成装",
			BackLabel: "返回装备列表",
		})
	}, 900, 320)
	for _, want := range []string{"无尽之刃", "成装", "无"} {
		if !tt.HasExactText(want) {
			t.Errorf("detail hero text %q missing, texts %q", want, tt.Texts())
		}
	}
	if tt.HasExactText("所属英雄") {
		t.Errorf("trait heroes label shown without heroes, texts %q", tt.Texts())
	}
}
