package components

import "testing"

func TestResolveEntityNilInputs(t *testing.T) {
	if got := ResolveEntity(nil, &EntityRef{Kind: EntityHero, Name: "瑟提"}); got != nil {
		t.Errorf("nil season = %+v", got)
	}
	if got := ResolveEntity(testSeason(), nil); got != nil {
		t.Errorf("nil ref = %+v", got)
	}
}

func TestResolveEntityHero(t *testing.T) {
	season := testSeason()
	info := ResolveEntity(season, &EntityRef{Kind: EntityHero, ID: "7553"})
	if info == nil {
		t.Fatal("hero not resolved")
	}
	if info.Name != "瑟提" {
		t.Errorf("name = %q", info.Name)
	}
	if info.ID != "17553" {
		t.Errorf("id = %q, want 17553", info.ID)
	}
	if info.Price != 3 {
		t.Errorf("price = %d, want 3", info.Price)
	}
	if info.Category != "3 费 · 神谕者 / 武仙子" {
		t.Errorf("category = %q", info.Category)
	}
	if info.Description != "屈人之威：对目标造成伤害" {
		t.Errorf("description = %q", info.Description)
	}
	if len(info.Recipe) != 0 || len(info.Tiers) != 0 || len(info.TraitHeroes) != 0 {
		t.Errorf("hero should carry no recipe/tiers/heroes: %+v", info)
	}
}

func TestResolveEntityHeroByName(t *testing.T) {
	season := testSeason()
	info := ResolveEntity(season, &EntityRef{Kind: EntityHero, Name: "盖伦"})
	if info == nil || info.Name != "盖伦" || info.Category != "1 费 · 神谕者" {
		t.Fatalf("hero by name = %+v", info)
	}
	unknown := ResolveEntity(season, &EntityRef{Kind: EntityHero, ID: "9999", Name: "无名"})
	if unknown == nil || unknown.Name != "无名" {
		t.Errorf("unknown hero = %+v", unknown)
	}
	blank := ResolveEntity(season, &EntityRef{Kind: EntityHero, ID: "8888"})
	if blank == nil || blank.Name != "英雄 8888" || blank.Category != "英雄" {
		t.Errorf("blank hero = %+v", blank)
	}
}

func TestResolveEntityEquip(t *testing.T) {
	season := testSeason()
	info := ResolveEntity(season, &EntityRef{Kind: EntityEquip, ID: "2"})
	if info == nil {
		t.Fatal("equip not resolved")
	}
	if info.Name != "无尽之刃" || info.Category != "成装" {
		t.Errorf("equip = %+v", info)
	}
	if info.Description != "暴击伤害提升" {
		t.Errorf("equip description = %q", info.Description)
	}
	if len(info.Recipe) != 2 || info.Recipe[0].Name != "暴风大剑" {
		t.Errorf("equip recipe = %+v", info.Recipe)
	}
	fallback := ResolveEntity(season, &EntityRef{Kind: EntityEquip, ID: "77"})
	if fallback == nil || fallback.Name != "装备 77" || fallback.Category != "装备" {
		t.Errorf("unknown equip = %+v", fallback)
	}
}

func TestResolveEntityHex(t *testing.T) {
	season := testSeason()
	info := ResolveEntity(season, &EntityRef{Kind: EntityHex, ID: "900"})
	if info == nil {
		t.Fatal("hex not resolved")
	}
	if info.Name != "珠光莲花" || info.Category != "强化等级 3" || info.Level != "3" {
		t.Errorf("hex = %+v", info)
	}
	if info.Description != "技能可以暴击" {
		t.Errorf("hex description = %q", info.Description)
	}
}

func TestResolveEntityTrait(t *testing.T) {
	season := testSeason()
	info := ResolveEntity(season, &EntityRef{Kind: EntityTrait, ID: "10"})
	if info == nil {
		t.Fatal("trait not resolved")
	}
	if info.Name != "神谕者" || info.ID != "10" {
		t.Errorf("trait = %+v", info)
	}
	if info.Category != "激活档位 2 / 4 / 6" {
		t.Errorf("trait category = %q", info.Category)
	}
	if info.Description != "神谕者获得额外法力" {
		t.Errorf("trait description = %q", info.Description)
	}
	if len(info.Tiers) == 0 {
		t.Error("trait tiers missing")
	}
	if len(info.TraitHeroes) == 0 || info.TraitHeroes[0].Name == "" {
		t.Errorf("trait heroes = %+v", info.TraitHeroes)
	}
}

func TestTraitNameByID(t *testing.T) {
	season := testSeason()
	if got := TraitNameByID(season, "10"); got != "神谕者" {
		t.Errorf("trait name = %q", got)
	}
	if got := TraitNameByID(season, ""); got != "" {
		t.Errorf("empty id = %q", got)
	}
	if got := TraitNameByID(nil, "10"); got != "" {
		t.Errorf("nil season = %q", got)
	}
}

func TestEntityStateRoundTrip(t *testing.T) {
	t.Cleanup(CloseEntity)
	OpenEntity(EntityRef{Kind: EntityHex, ID: "900", Name: "珠光莲花"})
	active := ActiveEntityRef()
	if active == nil || active.ID != "900" {
		t.Fatalf("active = %+v", active)
	}
	if !entityOpen.Peek() {
		t.Error("dialog should open with the entity")
	}
	CloseEntity()
	if ActiveEntityRef() != nil || entityOpen.Peek() {
		t.Error("close did not clear the entity")
	}
}

func TestEntityKindLabels(t *testing.T) {
	cases := map[EntityKind]string{
		EntityHero:  "英雄",
		EntityEquip: "装备",
		EntityHex:   "海克斯",
		EntityTrait: "羁绊",
	}
	for kind, want := range cases {
		if got := entityKindLabel(kind); got != want {
			t.Errorf("label(%q) = %q, want %q", kind, got, want)
		}
	}
}
