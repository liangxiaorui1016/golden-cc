package components

import (
	"testing"
	"time"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func TestEntityDialogShowsResolvedEntity(t *testing.T) {
	t.Cleanup(CloseEntity)
	season := testSeason()
	tt := testTester(t, func() {
		EntityDialog(func() *data.OfficialSeason { return season })
	}, 720, 560)
	OpenEntity(EntityRef{Kind: EntityEquip, ID: "2", Name: "无尽之刃"})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	for _, want := range []string{"无尽之刃", "成装", "暴击伤害提升", "合成路径", "暴风大剑", "关闭"} {
		if !tt.HasExactText(want) {
			t.Errorf("dialog text %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestEntityDialogTraitSections(t *testing.T) {
	t.Cleanup(CloseEntity)
	season := testSeason()
	tt := testTester(t, func() {
		EntityDialog(func() *data.OfficialSeason { return season })
	}, 720, 620)
	OpenEntity(EntityRef{Kind: EntityTrait, ID: "10", Name: "神谕者"})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	for _, want := range []string{"神谕者", "激活档位", "所属英雄", "神谕者获得额外法力"} {
		if !tt.HasExactText(want) {
			t.Errorf("dialog section %q missing, texts %q", want, tt.Texts())
		}
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click close: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if ActiveEntityRef() != nil {
		t.Error("close button did not clear the entity")
	}
}

func TestEntityDialogBodyFallbacks(t *testing.T) {
	tt := testTester(t, func() {
		EntityDialogBody(EntityRef{Kind: EntityEquip, ID: "77"}, testSeason())
	}, 620, 480)
	for _, want := range []string{"装", "装备", "暂无资料说明"} {
		if !tt.HasExactText(want) {
			t.Errorf("fallback %q missing, texts %q", want, tt.Texts())
		}
	}
}

func TestEntityDialogTitle(t *testing.T) {
	season := testSeason()
	cases := []struct {
		ref  *EntityRef
		want string
	}{
		{nil, "资料"},
		{&EntityRef{Kind: EntityEquip, ID: "77"}, "装备 77"},
		{&EntityRef{Kind: EntityHex, ID: "900"}, "珠光莲花"},
		{&EntityRef{Kind: EntityTrait, ID: "10"}, "神谕者"},
		{&EntityRef{Kind: EntityHero, Name: "盖伦"}, "盖伦"},
	}
	for _, c := range cases {
		if got := entityDialogTitle(c.ref, season); got != c.want {
			t.Errorf("title(%+v) = %q, want %q", c.ref, got, c.want)
		}
	}
}
