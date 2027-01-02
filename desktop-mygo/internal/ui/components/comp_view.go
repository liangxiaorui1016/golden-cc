package components

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func HeroSeasonEntry(season *data.OfficialSeason, heroID string) data.OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	id := strings.TrimSpace(heroID)
	if id == "" {
		return nil
	}
	if entry := data.PlatformSeasonEntryOf(season, data.SeasonKindHero, id); entry != nil {
		return entry
	}
	if entry := season.Heroes[id]; entry != nil {
		return entry
	}
	if entry := season.Heroes[data.OfficialHeroID(id)]; entry != nil {
		return entry
	}
	return nil
}

func HeroPicture(season *data.OfficialSeason, heroID string) string {
	entry := HeroSeasonEntry(season, heroID)
	return firstNonEmpty(entry.Picture(), entry.Icon())
}

func EquipPicture(season *data.OfficialSeason, equipID string) string {
	if season == nil {
		return ""
	}
	entry := season.Equips[equipID]
	if entry == nil {
		entry = data.PlatformSeasonEntryOf(season, data.SeasonKindEquip, equipID)
	}
	return firstNonEmpty(entry.Picture(), entry.Icon())
}

func TraitPicture(season *data.OfficialSeason, traitID string) string {
	if season == nil {
		return ""
	}
	entry := season.Traits[traitID]
	if entry == nil {
		entry = data.PlatformSeasonEntryOf(season, data.SeasonKindTrait, traitID)
	}
	return firstNonEmpty(entry.Picture(), entry.Icon())
}

func HexPicture(season *data.OfficialSeason, hexID string) string {
	if season == nil {
		return ""
	}
	entry := season.Hexes[hexID]
	if entry == nil {
		entry = data.PlatformSeasonEntryOf(season, data.SeasonKindHex, hexID)
	}
	return firstNonEmpty(entry.Icon(), entry.Picture())
}

func EquipName(season *data.OfficialSeason, equipID string) string {
	if season != nil {
		if name := season.Equips[equipID].Name(); name != "" {
			return name
		}
		if name := data.PlatformSeasonEntryOf(season, data.SeasonKindEquip, equipID).Name(); name != "" {
			return name
		}
	}
	return "装备 " + equipID
}

func HeroSort(heroes []data.HeroRef) []data.HeroRef {
	out := slices.Clone(heroes)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.IsCarry != b.IsCarry {
			return a.IsCarry
		}
		if a.IsCore != b.IsCore {
			return a.IsCore
		}
		return a.Price.Float() > b.Price.Float()
	})
	return out
}

func GearByCompHero(equips []data.EquipRef) map[string][]string {
	out := map[string][]string{}
	for _, equip := range equips {
		key := string(equip.CompHeroID)
		if key == "" {
			key = string(equip.HeroID)
		}
		equipID := string(equip.EquipID)
		if !slices.Contains(out[key], equipID) {
			out[key] = append(out[key], equipID)
		}
	}
	return out
}

func HeroGears(hero data.HeroRef, gearMap map[string][]string, season *data.OfficialSeason) []GearRef {
	var ids []string
	for _, id := range gearMap[string(hero.ID)] {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, id := range gearMap[string(hero.HeroID)] {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) > 3 {
		ids = ids[:3]
	}
	out := make([]GearRef, 0, len(ids))
	for _, id := range ids {
		out = append(out, GearRef{
			Key:  id,
			Src:  EquipPicture(season, id),
			Name: EquipName(season, id),
		})
	}
	return out
}

func CompHeroPicture(hero data.HeroRef, season *data.OfficialSeason) string {
	return HeroPicture(season, string(hero.HeroID))
}

func CompTraitPicture(traitID string, season *data.OfficialSeason) string {
	return TraitPicture(season, traitID)
}

type CompView struct {
	GearMap      map[string][]string
	SortedHeroes []data.HeroRef
}

func BuildCompView(comp data.CompSummary) CompView {
	return CompView{
		GearMap:      GearByCompHero(comp.Equips),
		SortedHeroes: HeroSort(comp.Heroes),
	}
}

func BoardUnitsFromComp(comp data.CompDetail, season *data.OfficialSeason) []BoardUnit {
	gearMap := GearByCompHero(comp.Equips)
	out := make([]BoardUnit, 0, len(comp.Heroes))
	for _, hero := range comp.Heroes {
		out = append(out, BoardUnit{
			Key:      string(hero.ID),
			ID:       string(hero.HeroID),
			Position: hero.Position,
			Name:     hero.HeroName,
			Picture:  CompHeroPicture(hero, season),
			Price:    int(hero.Price.Float()),
			Star:     int(hero.HeroStarNum.Float()),
			IsCarry:  hero.IsCarry,
			Items:    HeroGears(hero, gearMap, season),
		})
	}
	return out
}

func WithBoardPositions(units []BoardUnit, cells map[string]string) []BoardUnit {
	if data.CurrentPlatform() != data.PlatformTft {
		return units
	}
	placed := make([]BoardUnit, len(units))
	copy(placed, units)
	taken := map[string]bool{}
	for _, unit := range placed {
		if unit.Position != "" {
			taken[unit.Position] = true
		}
	}
	for index := range placed {
		if placed[index].Position != "" || placed[index].ID == "" {
			continue
		}
		cell := cells[placed[index].ID]
		if cell == "" || taken[cell] {
			continue
		}
		placed[index].Position = cell
		taken[cell] = true
	}
	free := make([]string, 0, len(boardRows)*len(boardCols))
	for _, row := range boardRows {
		for _, col := range boardCols {
			cell := strconv.Itoa(row) + "," + strconv.Itoa(col)
			if !taken[cell] {
				free = append(free, cell)
			}
		}
	}
	slot := 0
	for index := range placed {
		if placed[index].Position != "" {
			continue
		}
		if slot >= len(free) {
			break
		}
		cell := free[slot]
		slot++
		placed[index].Position = cell
		taken[cell] = true
	}
	return placed
}

func BoardUnitsFromOfficial(units []data.OfficialLineupUnit, season *data.OfficialSeason) []BoardUnit {
	out := make([]BoardUnit, 0, len(units))
	for index, unit := range units {
		id := string(unit.HeroID)
		entry := HeroSeasonEntry(season, id)
		equipIDs := splitIDs(unit.EquipmentID)
		items := make([]GearRef, 0, len(equipIDs))
		for _, equipID := range equipIDs {
			items = append(items, GearRef{
				Key:  equipID,
				Src:  EquipPicture(season, equipID),
				Name: EquipName(season, equipID),
			})
		}
		key := id
		if unit.IDInLineup.Valid {
			key = strconv.FormatFloat(unit.IDInLineup.Value, 'f', -1, 64)
		}
		position := unit.Location
		if data.CurrentPlatform() == data.PlatformTft {
			position = data.TftLocationCell(unit.Location)
		}
		out = append(out, BoardUnit{
			Key:      key + "-" + strconv.Itoa(index),
			ID:       id,
			Position: position,
			Name:     firstNonEmpty(entry.Name(), "英雄 "+id),
			Picture:  firstNonEmpty(entry.Picture(), entry.Icon()),
			Price:    int(entry.Num("price")),
			IsCarry:  unit.IsCarryHero,
			Items:    items,
		})
	}
	return out
}

func splitIDs(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

type LineupLevel struct {
	Level string
	Units []data.OfficialLineupUnit
}

func LineupLevels(lineup data.OfficialLineup) []LineupLevel {
	levels := []string{"4", "5", "6", "7", "8", "9"}
	out := make([]LineupLevel, 0, len(levels))
	for _, level := range levels {
		out = append(out, LineupLevel{Level: level, Units: lineup.Detail.LevelMap[level]})
	}
	return out
}

func LineupMainUnits(lineup data.OfficialLineup) []data.OfficialLineupUnit {
	levels := LineupLevels(lineup)
	for i := len(levels) - 1; i >= 0; i-- {
		if len(levels[i].Units) > 0 {
			return levels[i].Units
		}
	}
	return lineup.Detail.HeroLocation
}

func LineupHexIDs(lineup data.OfficialLineup) []string {
	return splitIDs(lineup.Detail.Hexbuff.Recomm)
}

func LineupReplaceHexIDs(lineup data.OfficialLineup) []string {
	return splitIDs(lineup.Detail.Hexbuff.Replace)
}

func OfficialHeroName(season *data.OfficialSeason, id string) string {
	if name := HeroSeasonEntry(season, id).Name(); name != "" {
		return name
	}
	return "英雄 " + id
}

func OfficialTraitName(season *data.OfficialSeason, id string) string {
	if season != nil {
		if name := season.Traits[id].Name(); name != "" {
			return name
		}
		if name := data.PlatformSeasonEntryOf(season, data.SeasonKindTrait, id).Name(); name != "" {
			return name
		}
	}
	return "羁绊 " + id
}

func OfficialEquipName(season *data.OfficialSeason, id string) string {
	return EquipName(season, id)
}

func OfficialHexName(season *data.OfficialSeason, id string) string {
	if season != nil {
		if name := season.Hexes[id].Name(); name != "" {
			return name
		}
		if name := data.PlatformSeasonEntryOf(season, data.SeasonKindHex, id).Name(); name != "" {
			return name
		}
	}
	return "海克斯 " + id
}

func OfficialHexIcon(season *data.OfficialSeason, id string) string {
	return HexPicture(season, id)
}

func CompHeroLabel(hero data.CompHeroStat) string {
	switch {
	case hero.IsCarry:
		return "主C"
	case hero.IsSubCarry:
		return "副C"
	case hero.IsCore:
		return "核心"
	}
	return "挂件"
}

func Glyph(name string) string {
	return FirstChar(name)
}
