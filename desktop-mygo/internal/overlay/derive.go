package overlay

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const (
	PriorityLimit     = 8
	CarryLimit        = 3
	GroupLimit        = 4
	MarkLimit         = 4
	StarLimit         = 3
	starPlayRateMin   = 1.0
	noiseLowThreshold = 1.0
	carryRoleMain     = "主C"
	carryRoleSub      = "副C"
)

var (
	prioritySkip    = []string{"基础装备", "转职纹章"}
	synthesisFields = []string{"synthesis1", "synthesis2"}
	traitMarkFields = []string{"checkId", "traitId", "characterid", "id"}
	heroMarkFields  = []string{"class", "species"}
)

type Stat struct {
	Label string
	Value string
}

type PriorityBasic struct {
	ID      string
	Name    string
	Picture string
	Count   int
}

type Hex struct {
	ID   string
	Name string
	Icon string
}

type Mark struct {
	ID      string
	Name    string
	Picture string
}

type TraitTick struct {
	Value  string
	Active bool
}

type Trait struct {
	ID      string
	Name    string
	Picture string
	Count   int
	Step    int
	Ticks   []TraitTick
}

type Carry struct {
	Unit components.BoardUnit
	Role string
}

func RankList(comps []data.CompSummary, gameVersion string) []app.OverlayComp {
	visible := data.CompVisible(comps)
	if len(visible) > app.OverlayRankLimit {
		visible = visible[:app.OverlayRankLimit]
	}
	out := make([]app.OverlayComp, 0, len(visible))
	for _, comp := range visible {
		out = append(out, app.OverlayComp{
			CompID:      string(comp.CompID),
			GameVersion: gameVersion,
			Name:        comp.Name,
		})
	}
	return out
}

func FavoriteList(comps []app.FavoriteComp) []app.OverlayComp {
	out := make([]app.OverlayComp, 0, len(comps))
	for _, comp := range comps {
		if data.CompShortCount(comp.SampleCount) {
			continue
		}
		out = append(out, app.OverlayComp{
			CompID:      comp.CompID,
			GameVersion: comp.GameVersion,
			Name:        comp.Name,
		})
	}
	return out
}

func Comps(source app.OverlaySource, rank []app.OverlayComp, favorites []app.OverlayComp) []app.OverlayComp {
	if source == app.OverlaySourceFavorites {
		return favorites
	}
	return rank
}

func Stats(detail *data.CompDetail) []Stat {
	if detail == nil {
		return nil
	}
	out := make([]Stat, 0, 4)
	if value := detail.AvgPlacement.Ptr(); value != nil {
		out = append(out, Stat{Label: "均排", Value: components.FormatNumber(value)})
	}
	if value := detail.Top4Rate.Ptr(); value != nil {
		out = append(out, Stat{Label: "前四", Value: components.FormatPercent(value)})
	}
	if value := detail.TopRate.Ptr(); value != nil {
		out = append(out, Stat{Label: "登顶", Value: components.FormatPercent(value)})
	}
	if value := detail.PickRate.Ptr(); value != nil {
		out = append(out, Stat{Label: "登场", Value: components.FormatPickRate(value)})
	}
	return out
}

func ItemPriority(equips []data.CompEquipStat, limit int) []data.CompEquipStat {
	if limit <= 0 {
		limit = PriorityLimit
	}
	typed := make([]data.CompEquipStat, 0, len(equips))
	for _, equip := range equips {
		if slices.Contains(prioritySkip, strings.TrimSpace(equip.Type)) {
			continue
		}
		typed = append(typed, equip)
	}
	list := typed
	if len(list) == 0 {
		list = equips
	}
	if len(list) == 0 {
		return nil
	}
	out := slices.Clone(list)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].SampleCount.Float() > out[j].SampleCount.Float()
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func PriorityBasics(season *data.OfficialSeason, equips []data.EquipRef) []PriorityBasic {
	if season == nil {
		return nil
	}
	counts := map[string]int{}
	var order []string
	for _, equip := range equips {
		entry := data.EquipEntry(season, string(equip.EquipID), "")
		if entry == nil {
			continue
		}
		for _, field := range synthesisFields {
			id := strings.TrimSpace(entry.Str(field))
			if id == "" || id == "0" {
				continue
			}
			if _, seen := counts[id]; !seen {
				order = append(order, id)
			}
			counts[id]++
		}
	}
	if len(order) == 0 {
		return nil
	}
	out := make([]PriorityBasic, 0, len(order))
	for _, id := range order {
		name := "装备 " + id
		if entry := data.EquipEntry(season, id, ""); entry != nil && entry.Name() != "" {
			name = entry.Name()
		}
		out = append(out, PriorityBasic{
			ID:      id,
			Name:    name,
			Picture: components.EquipPicture(season, id),
			Count:   counts[id],
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return equipIDLess(out[i].ID, out[j].ID)
	})
	return out
}

func equipIDLess(left, right string) bool {
	l, lerr := strconv.ParseFloat(left, 64)
	r, rerr := strconv.ParseFloat(right, 64)
	if lerr == nil && rerr == nil && l != r {
		return l < r
	}
	return left < right
}

func StarMarks(stat *data.CompHeroStat) []string {
	if stat == nil {
		return nil
	}
	rows := make([]data.StarBreakdown, 0, len(stat.StarBreakdown))
	for _, row := range stat.StarBreakdown {
		if row.AvgPlacement.Ptr() == nil {
			continue
		}
		if row.PlayRate.Float() >= starPlayRateMin || row.StarLevel == 1 {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return nil
	}
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].StarLevel < rows[j].StarLevel
	})
	if len(rows) > StarLimit {
		rows = rows[:StarLimit]
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, strconv.Itoa(int(row.StarLevel))+"★ "+components.FormatNumber(row.AvgPlacement.Ptr()))
	}
	return out
}

func GearCarries(detail data.CompDetail) []string {
	counts := map[string]int{}
	for _, equip := range detail.Equips {
		if id := strings.TrimSpace(string(equip.CompHeroID)); id != "" {
			counts["c:"+id]++
			continue
		}
		if id := strings.TrimSpace(string(equip.HeroID)); id != "" {
			counts["r:"+id]++
		}
	}
	type row struct {
		id    string
		index int
		count int
	}
	rows := make([]row, 0, len(detail.Heroes))
	for index, hero := range detail.Heroes {
		id := string(hero.ID)
		count := counts["c:"+id]
		if count == 0 {
			count = counts["r:"+string(hero.HeroID)]
		}
		if count == 0 {
			continue
		}
		rows = append(rows, row{id: id, index: index, count: count})
	}
	if len(rows) == 0 {
		return nil
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].count != rows[j].count {
			return rows[i].count > rows[j].count
		}
		return rows[i].index < rows[j].index
	})
	if len(rows) > CarryLimit {
		rows = rows[:CarryLimit]
	}
	out := make([]string, 0, len(rows))
	for _, entry := range rows {
		out = append(out, entry.id)
	}
	return out
}

func Carries(detail data.CompDetail, units []components.BoardUnit) []components.BoardUnit {
	var flagged []string
	for _, hero := range detail.Heroes {
		if hero.IsCarry || hero.IsSubCarry {
			flagged = append(flagged, string(hero.ID))
		}
	}
	wanted := flagged
	if len(wanted) == 0 {
		wanted = GearCarries(detail)
	}
	if len(wanted) == 0 {
		return nil
	}
	byKey := make(map[string]components.BoardUnit, len(units))
	for _, unit := range units {
		byKey[unit.Key] = unit
	}
	out := make([]components.BoardUnit, 0, len(wanted))
	for _, key := range wanted {
		if unit, ok := byKey[key]; ok {
			out = append(out, unit)
		}
	}
	return out
}

func CarryCards(detail data.CompDetail, units []components.BoardUnit) []Carry {
	roles := map[string]string{}
	for _, hero := range detail.Heroes {
		switch {
		case hero.IsCarry:
			roles[string(hero.ID)] = carryRoleMain
		case hero.IsSubCarry:
			roles[string(hero.ID)] = carryRoleSub
		}
	}
	role := func(unit components.BoardUnit) string {
		if value, ok := roles[unit.Key]; ok {
			return value
		}
		return carryRoleMain
	}
	list := Carries(detail, units)
	if len(list) == 0 {
		return nil
	}
	main := make([]Carry, 0, len(list))
	sub := make([]Carry, 0, len(list))
	for _, unit := range list {
		card := Carry{Unit: unit, Role: role(unit)}
		if card.Role == carryRoleSub {
			sub = append(sub, card)
			continue
		}
		main = append(main, card)
	}
	return append(main, sub...)
}

func ConditionHexes(detail *data.CompDetail, season *data.OfficialSeason) []Hex {
	if detail == nil {
		return nil
	}
	out := make([]Hex, 0, len(detail.Conditions))
	for _, raw := range detail.Conditions {
		record, ok := raw.(map[string]any)
		if !ok || record == nil {
			continue
		}
		if rawString(record["type"]) != "hex" {
			continue
		}
		id := strings.TrimSpace(rawString(record["value"]))
		if id == "" {
			continue
		}
		name := id
		if entry := data.HexEntry(season, id, ""); entry != nil && entry.Name() != "" {
			name = entry.Name()
		}
		out = append(out, Hex{ID: id, Name: name, Icon: components.HexPicture(season, id)})
	}
	return out
}

func BuildGroups(groups []data.BattleBuildGroup) []data.BattleBuildGroup {
	out := make([]data.BattleBuildGroup, 0, len(groups))
	for _, group := range groups {
		if len(group.Builds) > 0 {
			out = append(out, group)
		}
	}
	if len(out) == 0 {
		return nil
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].PeopleNum > out[j].PeopleNum
	})
	if len(out) > GroupLimit {
		out = out[:GroupLimit]
	}
	return out
}

func ReadyLabel(groups []data.BattleBuildGroup) string {
	best := 0.0
	for _, group := range groups {
		if group.PeopleNum > best {
			best = group.PeopleNum
		}
	}
	if best <= 0 {
		return ""
	}
	return fmt.Sprintf("%d 人成型", int(best))
}

func GroupUnits(group data.BattleBuildGroup, season *data.OfficialSeason, positions map[string]string) []components.BoardUnit {
	if len(group.Builds) == 0 {
		return nil
	}
	builds := slices.Clone(group.Builds)
	sort.SliceStable(builds, func(i, j int) bool {
		return builds[i].SampleCount.Float() > builds[j].SampleCount.Float()
	})
	best := builds[0]
	if len(best.Heroes) == 0 {
		return nil
	}
	out := make([]components.BoardUnit, 0, len(best.Heroes))
	for index, hero := range best.Heroes {
		entry := heroEntry(season, hero.HeroID)
		if entry == nil && strings.TrimSpace(string(hero.HeroBaseID)) != "" {
			entry = heroEntry(season, hero.HeroBaseID)
		}
		name := string(hero.HeroID)
		picture := ""
		price := 0
		if entry != nil {
			if entry.Name() != "" {
				name = entry.Name()
			}
			picture = firstNonEmpty(entry.Picture(), entry.Icon())
			if value := entry.Num("price"); value > 0 {
				price = int(value)
			}
		}
		out = append(out, components.BoardUnit{
			Key:      fmt.Sprintf("%s-%d", string(hero.HeroID), index),
			ID:       string(hero.HeroID),
			Position: hero.Position,
			Name:     name,
			Picture:  picture,
			Price:    price,
			Star:     int(hero.HeroStarNum.Float()),
		})
	}
	return components.WithBoardPositions(out, positions)
}

func Traits(detail *data.CompDetail, season *data.OfficialSeason) []Trait {
	if detail == nil || len(detail.Traits) == 0 {
		return nil
	}
	rows := make([]Trait, 0, len(detail.Traits))
	for _, ref := range detail.Traits {
		trait := buildTrait(ref, *detail, season)
		if trait.Step < 0 {
			continue
		}
		if len(trait.Ticks) == 1 && parsedFloat(trait.Ticks[0].Value) <= noiseLowThreshold {
			continue
		}
		rows = append(rows, trait)
	}
	if len(rows) == 0 {
		return nil
	}
	indexed := make([]int, len(rows))
	for index := range rows {
		indexed[index] = index
	}
	sort.SliceStable(indexed, func(i, j int) bool {
		left, right := rows[indexed[i]], rows[indexed[j]]
		if left.Step != right.Step {
			return left.Step > right.Step
		}
		if left.Count != right.Count {
			return left.Count > right.Count
		}
		return indexed[i] < indexed[j]
	})
	out := make([]Trait, 0, len(rows))
	for _, index := range indexed {
		out = append(out, rows[index])
	}
	return out
}

func Marks(detail *data.CompDetail, traits []Trait, season *data.OfficialSeason) []Mark {
	out := make([]Mark, 0, MarkLimit)
	push := func(id string, name string, picture string) {
		if len(out) >= MarkLimit || id == "" {
			return
		}
		for _, item := range out {
			if item.ID == id {
				return
			}
		}
		out = append(out, Mark{ID: id, Name: name, Picture: picture})
	}
	for _, trait := range traits {
		push(trait.ID, trait.Name, trait.Picture)
	}
	if detail != nil {
		for _, ref := range detail.Traits {
			id := string(ref.ID)
			push(id, ref.Name, components.CompTraitPicture(id, season))
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func Tabs(
	priority []data.CompEquipStat,
	carries []components.BoardUnit,
	heroes int,
	groups []data.BattleBuildGroup,
	hexes []Hex,
	dist []data.PlaceDistEntry,
) []app.OverlayTab {
	out := []app.OverlayTab{app.OverlayTabQuick}
	if len(priority) > 0 || len(carries) > 0 {
		out = append(out, app.OverlayTabItems)
	}
	if heroes > 0 {
		out = append(out, app.OverlayTabUnits)
	}
	if len(groups) > 0 {
		out = append(out, app.OverlayTabComps)
	}
	if len(hexes) > 0 || len(dist) > 0 {
		out = append(out, app.OverlayTabConditions)
	}
	return out
}

func buildTrait(ref data.TraitRef, detail data.CompDetail, season *data.OfficialSeason) Trait {
	row := traitRow(season, string(ref.ID))
	mark := ""
	if row != nil {
		mark = strings.TrimSpace(row.Str("checkId"))
	}
	if mark == "" {
		mark = strings.TrimSpace(string(ref.ID))
	}
	var thresholds []string
	for _, tier := range data.TraitTiers(data.TraitTierEntries(season, mark, ref.Name)) {
		value := strings.TrimSpace(tier.Threshold)
		if parsedFloat(value) > 0 {
			thresholds = append(thresholds, value)
		}
	}
	fallback := 0
	if row != nil {
		fallback = int(row.Num("num"))
	}
	count := traitCount(detail, season, mark)
	if count == 0 {
		count = fallback
	}
	values := thresholds
	if len(values) == 0 && count > 0 {
		values = []string{strconv.Itoa(count)}
	}
	step := -1
	for index, value := range values {
		if parsedFloat(value) <= float64(count) {
			step = index
		}
	}
	ticks := make([]TraitTick, 0, len(values))
	for index, value := range values {
		ticks = append(ticks, TraitTick{Value: value, Active: index == step})
	}
	return Trait{
		ID:      string(ref.ID),
		Name:    ref.Name,
		Picture: components.CompTraitPicture(string(ref.ID), season),
		Count:   count,
		Step:    step,
		Ticks:   ticks,
	}
}

func traitCount(detail data.CompDetail, season *data.OfficialSeason, mark string) int {
	count := 0
	for _, hero := range detail.Heroes {
		if traitMatches(season, mark, heroMarks(season, string(hero.HeroID))) {
			count++
		}
	}
	return count
}

func traitRow(season *data.OfficialSeason, traitID string) data.OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	key := strings.TrimSpace(traitID)
	if key == "" {
		return nil
	}
	if entry := season.Traits[key]; entry != nil {
		return entry
	}
	for _, name := range sortedTraitKeys(season) {
		entry := season.Traits[name]
		if strings.TrimSpace(entry.Str("checkId")) == key {
			return entry
		}
	}
	return nil
}

func sortedTraitKeys(season *data.OfficialSeason) []string {
	keys := make([]string, 0, len(season.Traits))
	for key := range season.Traits {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func heroMarks(season *data.OfficialSeason, heroID string) []string {
	entry := heroEntry(season, heroID)
	if entry == nil {
		return nil
	}
	var marks []string
	for _, field := range heroMarkFields {
		for _, part := range strings.Split(entry.Str(field), "|") {
			mark := strings.TrimSpace(part)
			if mark != "" && !slices.Contains(marks, mark) {
				marks = append(marks, mark)
			}
		}
	}
	return marks
}

func traitMatches(season *data.OfficialSeason, traitID string, marks []string) bool {
	if len(marks) == 0 {
		return false
	}
	keys := map[string]bool{}
	if id := strings.TrimSpace(traitID); id != "" {
		keys[id] = true
	}
	if row := traitRow(season, traitID); row != nil {
		for _, field := range traitMarkFields {
			if value := strings.TrimSpace(row.Str(field)); value != "" {
				keys[value] = true
			}
		}
	}
	for _, mark := range marks {
		if keys[strings.TrimSpace(mark)] {
			return true
		}
	}
	return false
}

func heroEntry(season *data.OfficialSeason, heroID any) data.OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	id := strings.TrimSpace(rawString(heroID))
	if id == "" {
		return nil
	}
	if entry := season.Heroes[id]; entry != nil {
		return entry
	}
	if entry := season.Heroes[data.OfficialHeroID(id)]; entry != nil {
		return entry
	}
	return nil
}

func rawString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case data.FlexID:
		return strings.TrimSpace(string(typed))
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case int:
		return strconv.Itoa(typed)
	}
	return ""
}

func parsedFloat(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}
	return parsed
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
