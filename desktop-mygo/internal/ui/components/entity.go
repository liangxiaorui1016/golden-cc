package components

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

type EntityKind string

const (
	EntityHero  EntityKind = "hero"
	EntityEquip EntityKind = "equip"
	EntityHex   EntityKind = "hex"
	EntityTrait EntityKind = "trait"
)

var EntityKindLabels = map[EntityKind]string{
	EntityHero:  "英雄",
	EntityEquip: "装备",
	EntityHex:   "海克斯",
	EntityTrait: "羁绊",
}

func entityKindLabel(kind EntityKind) string {
	if label, ok := EntityKindLabels[kind]; ok {
		return label
	}
	return ""
}

type EntityRef struct {
	Kind    EntityKind
	ID      string
	Name    string
	Picture string
	Price   int
}

type EntityInfo struct {
	Kind        EntityKind
	ID          string
	Name        string
	Picture     string
	Category    string
	Description string
	Price       int
	Level       string
	Recipe      []data.StatRecipePart
	Tiers       []data.StatTraitTier
	TraitHeroes []data.StatTraitHero
}

var (
	activeEntity = ui.NewSignal[*EntityRef](nil)
	entityOpen   = ui.NewSignal(false)
)

func OpenEntity(ref EntityRef) {
	value := ref
	activeEntity.Set(&value)
	entityOpen.Set(true)
}

func CloseEntity() {
	activeEntity.Set(nil)
	entityOpen.Set(false)
}

func ActiveEntityRef() *EntityRef {
	return activeEntity.Get()
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func entityPrice(value float64, fallback int) int {
	if value > 0 {
		return int(value)
	}
	return fallback
}

func TraitNameByID(season *data.OfficialSeason, id string) string {
	if season == nil {
		return ""
	}
	key := strings.TrimSpace(id)
	if key == "" {
		return ""
	}
	if entry := season.Traits[key]; entry.Name() != "" {
		return entry.Name()
	}
	for _, entry := range season.Traits {
		if entry.Str("checkId") == key {
			return entry.Name()
		}
	}
	return ""
}

func heroSeasonEntry(season *data.OfficialSeason, ref *EntityRef) data.OfficialSeasonEntry {
	id := strings.TrimSpace(ref.ID)
	if id != "" {
		if entry := season.Heroes[id]; entry != nil {
			return entry
		}
		if entry := season.Heroes[data.OfficialHeroID(id)]; entry != nil {
			return entry
		}
	}
	name := strings.TrimSpace(ref.Name)
	if name == "" {
		return nil
	}
	for _, entry := range season.Heroes {
		if entry.Name() == name {
			return entry
		}
	}
	return nil
}

func anyString(raw any) string {
	switch typed := raw.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case data.FlexID:
		return strings.TrimSpace(string(typed))
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case data.Number:
		if !typed.Valid {
			return ""
		}
		return strconv.FormatFloat(typed.Value, 'f', -1, 64)
	}
	return ""
}

func heroCategory(season *data.OfficialSeason, entry data.OfficialSeasonEntry) string {
	var names []string
	for _, key := range []string{"class", "species"} {
		name := TraitNameByID(season, anyString(entry.Value(key)))
		if name == "" {
			continue
		}
		known := false
		for _, existing := range names {
			if existing == name {
				known = true
				break
			}
		}
		if !known {
			names = append(names, name)
		}
	}
	prefix := entityKindLabel(EntityHero)
	if price := entry.Num("price"); price > 0 {
		prefix = strconv.Itoa(int(price)) + " 费"
	}
	if len(names) == 0 {
		return prefix
	}
	return prefix + " · " + strings.Join(names, " / ")
}

func ResolveEntity(season *data.OfficialSeason, ref *EntityRef) *EntityInfo {
	if season == nil || ref == nil {
		return nil
	}
	name := strings.TrimSpace(ref.Name)
	switch ref.Kind {
	case EntityHero:
		entry := heroSeasonEntry(season, ref)
		info := EntityInfo{
			Kind:     EntityHero,
			Name:     firstNonEmpty(entry.Name(), name, "英雄 "+ref.ID),
			Picture:  firstNonEmpty(entry.Picture(), entry.Icon(), ref.Picture),
			Category: entityKindLabel(EntityHero),
			Price:    ref.Price,
		}
		if entry != nil {
			info.ID = firstNonEmpty(entry.ID(), ref.ID)
			info.Category = heroCategory(season, entry)
			info.Price = entityPrice(entry.Num("price"), ref.Price)
			skillName := entry.Text("skillName")
			skillDesc := entry.Text("skillDesc")
			switch {
			case skillName != "" && skillDesc != "":
				info.Description = skillName + "：" + skillDesc
			case skillDesc != "":
				info.Description = skillDesc
			default:
				info.Description = skillName
			}
		} else {
			info.ID = ref.ID
		}
		return &info
	case EntityEquip:
		entry := data.EquipEntry(season, ref.ID, ref.Name)
		info := EntityInfo{
			Kind:        EntityEquip,
			ID:          firstNonEmpty(entry.ID(), ref.ID),
			Name:        firstNonEmpty(entry.Name(), name, "装备 "+ref.ID),
			Picture:     firstNonEmpty(entry.Picture(), entry.Icon(), ref.Picture),
			Category:    firstNonEmpty(entry.Text("type"), entityKindLabel(EntityEquip)),
			Description: data.EquipDescription(entry),
			Recipe:      data.EquipRecipe(season, entry),
		}
		return &info
	case EntityHex:
		entry := data.HexEntry(season, ref.ID, ref.Name)
		level := entry.Text("level")
		category := entityKindLabel(EntityHex)
		if level != "" {
			category = "强化等级 " + level
		}
		info := EntityInfo{
			Kind:        EntityHex,
			ID:          firstNonEmpty(entry.ID(), ref.ID),
			Name:        firstNonEmpty(entry.Name(), name, "海克斯 "+ref.ID),
			Picture:     firstNonEmpty(entry.Icon(), entry.Picture(), ref.Picture),
			Category:    category,
			Description: data.HexDescription(entry),
			Level:       level,
		}
		return &info
	}
	rows := data.TraitTierEntries(season, ref.ID, ref.Name)
	var first data.OfficialSeasonEntry
	if len(rows) > 0 {
		first = rows[0]
	}
	numList := first.Text("numList")
	category := entityKindLabel(EntityTrait)
	if numList != "" {
		category = "激活档位 " + strings.Join(strings.Split(numList, "|"), " / ")
	}
	checkID := firstNonEmpty(first.Str("checkId"), ref.ID)
	info := EntityInfo{
		Kind:        EntityTrait,
		ID:          checkID,
		Name:        firstNonEmpty(first.Name(), name, "羁绊 "+ref.ID),
		Picture:     firstNonEmpty(first.Picture(), ref.Picture),
		Category:    category,
		Description: data.TraitDescription(rows),
		Tiers:       data.TraitTiers(rows),
		TraitHeroes: data.TraitHeroes(season, checkID),
	}
	return &info
}
