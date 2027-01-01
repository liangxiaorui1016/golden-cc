package components

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestEntityHoverContent(t *testing.T) {
	t.Cleanup(CloseEntity)
	season := testSeason()
	tt := testTester(t, func() {
		EntityHover(EntityHoverProps{
			Season: season,
			Entity: EntityRef{Kind: EntityEquip, ID: "2", Name: "无尽之刃"},
			Trigger: func() {
				ItemIcon(IconProps{Name: "无尽之刃"})
			},
		})
	}, 480, 320)
	if !tt.HasText("预览无尽之刃") {
		t.Fatalf("preview label missing, texts %q", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 24, Y: 24})
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasExactText("点击查看完整资料") {
		t.Fatalf("hover hint missing, texts %q", tt.Texts())
	}
	if !tt.HasExactText("成装") {
		t.Errorf("hover category missing, texts %q", tt.Texts())
	}
	if !tt.HasExactText("暴击伤害提升") {
		t.Errorf("hover description missing, texts %q", tt.Texts())
	}
}

func TestEntityHoverHintOverrideAndClickOpens(t *testing.T) {
	t.Cleanup(CloseEntity)
	season := testSeason()
	tt := testTester(t, func() {
		EntityHover(EntityHoverProps{
			Season: season,
			Entity: EntityRef{Kind: EntityTrait, ID: "10", Name: "神谕者"},
			Hint:   "关闭",
			Trigger: func() {
				ui.Text("触发")
			},
		})
	}, 480, 320)
	if err := tt.Click("预览神谕者"); err != nil {
		t.Fatalf("click preview: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	active := ActiveEntityRef()
	if active == nil || active.Kind != EntityTrait || active.ID != "10" {
		t.Fatalf("click did not open entity: %+v", active)
	}
}

func TestEntityArtKinds(t *testing.T) {
	season := testSeason()
	info := ResolveEntity(season, &EntityRef{Kind: EntityTrait, ID: "10"})
	tt := testTester(t, func() {
		EntityArt(EntityRef{Kind: EntityHero, ID: "7553", Name: "瑟提"}, nil, 44)
		EntityArt(EntityRef{Kind: EntityTrait, ID: "10"}, info, 44)
		EntityArt(EntityRef{Kind: EntityEquip, ID: "2"}, nil, 44)
	}, 320, 260)
	for _, want := range []string{"瑟", "神", "装"} {
		if !tt.HasExactText(want) {
			t.Errorf("art fallback %q missing, texts %q", want, tt.Texts())
		}
	}
}
