package data

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ChangeCategoryItem struct {
	Key   ChangeCategory
	Label string
}

var ChangeCategories = []ChangeCategoryItem{
	{Key: ChangeCategoryHero, Label: "英雄"},
	{Key: ChangeCategoryEquip, Label: "装备"},
	{Key: ChangeCategoryTrait, Label: "羁绊"},
	{Key: ChangeCategoryAugment, Label: "海克斯"},
	{Key: ChangeCategoryMechanic, Label: "机制"},
}

const ChangeCategoryAll ChangeCategory = "all"

var CategoryLabels = func() map[ChangeCategory]string {
	out := make(map[ChangeCategory]string, len(ChangeCategories))
	for _, item := range ChangeCategories {
		out[item.Key] = item.Label
	}
	return out
}()

var ChangeKindLabels = map[ChangeKind]string{
	ChangeKindAdded:    "新增",
	ChangeKindRemoved:  "移除",
	ChangeKindAdjusted: "数值调整",
}

var DirectionLabels = map[ChangeDirection]string{
	ChangeDirectionBuff:    "增强",
	ChangeDirectionNerf:    "削弱",
	ChangeDirectionMixed:   "混合变化",
	ChangeDirectionUnknown: "方向待确认",
}

type DataFileKind string

const (
	DataFileChess DataFileKind = "chess"
	DataFileEquip DataFileKind = "equip"
	DataFileHex   DataFileKind = "hex"
	DataFileTrait DataFileKind = "trait"
)

var dataKinds = []DataFileKind{DataFileChess, DataFileEquip, DataFileHex, DataFileTrait}

var dataCategory = map[DataFileKind]ChangeCategory{
	DataFileChess: ChangeCategoryHero,
	DataFileEquip: ChangeCategoryEquip,
	DataFileHex:   ChangeCategoryAugment,
	DataFileTrait: ChangeCategoryTrait,
}

var dataFieldURL = map[DataFileKind]string{
	DataFileChess: "herourl",
	DataFileEquip: "equipurl",
	DataFileHex:   "hexurl",
	DataFileTrait: "traiturl",
}

var dataFields = map[DataFileKind][]string{
	DataFileChess: {"name", "skillName", "skillDesc"},
	DataFileEquip: {"name", "basicDesc", "desc"},
	DataFileHex:   {"name", "desc"},
	DataFileTrait: {"name", "prefix", "desc", "desc2", "realDesc", "values"},
}

var FieldLabels = map[string]string{
	"name":      "名称",
	"skillName": "技能名",
	"skillDesc": "技能描述",
	"basicDesc": "基础属性",
	"desc":      "描述",
	"desc2":     "效果描述",
	"realDesc":  "说明",
	"prefix":    "羁绊说明",
	"values":    "档位数值",
}

var upBetter = []string{
	"伤害",
	"攻击力",
	"攻击速度",
	"攻速",
	"生命值",
	"生命上限",
	"护盾",
	"治疗",
	"回复",
	"物理加成",
	"法术加成",
	"法强",
	"加成",
	"增幅",
	"减免",
	"减伤",
	"几率",
	"概率",
	"金币",
	"经验",
	"刷新",
	"次数",
	"数量",
	"奖励",
	"效能",
	"名望",
	"护甲",
	"魔抗",
	"魔法抗性",
	"属性",
	"价值",
}

var downBetter = []string{"冷却", "消耗", "费用", "所需", "要求", "门槛", "施法时间", "间隔", "充能时间"}

var (
	numberTokenRe  = regexp.MustCompile(`-?\d[\d,]*(?:\.\d+)?`)
	titleVersionRe = regexp.MustCompile(`(\d+\.\d+[a-zA-Z]?)\s*版本`)
	sectionRe      = regexp.MustCompile(`^【(.+)】$`)
	lineBreakRe    = regexp.MustCompile(`\r?\n`)
	jsSpaceRunRe   = regexp.MustCompile(`[\t\n\v\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}]+`)
	dayDateRe      = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
	httpPrefixRe   = regexp.MustCompile(`^https?://`)
	colonNumberRe  = regexp.MustCompile(`[：:]\s*[-+\d]`)
	tierSuffixRe   = regexp.MustCompile(`(?:[+＋]|[ⅠⅡⅢⅣⅤⅥ]|[IVX]{1,3})$`)
)

func normalizeText(value any) string {
	return jsSpaceRunRe.ReplaceAllString(textOf(value), "")
}

func NumericStrings(value any) []string {
	matches := numberTokenRe.FindAllString(textOf(value), -1)
	if matches == nil {
		return []string{}
	}
	return matches
}

func numericValues(value any) []float64 {
	tokens := NumericStrings(value)
	out := make([]float64, 0, len(tokens))
	for _, token := range tokens {
		parsed, err := strconv.ParseFloat(strings.ReplaceAll(token, ",", ""), 64)
		if err != nil {
			continue
		}
		out = append(out, parsed)
	}
	return out
}

func orientation(label string, oldNums []float64) (int, bool) {
	text := label
	if strings.Contains(text, "初始/最大法力值") || (strings.Contains(text, "法力值") && len(oldNums) == 2) {
		return 0, true
	}
	if strings.Contains(text, "最大法力值") {
		return -1, true
	}
	for _, word := range []string{"受到伤害", "承受伤害", "受到的伤害", "受伤"} {
		if strings.Contains(text, word) {
			return -1, true
		}
	}
	for _, word := range downBetter {
		if strings.Contains(text, word) {
			return -1, true
		}
	}
	for _, word := range upBetter {
		if strings.Contains(text, word) {
			return 1, true
		}
	}
	if strings.Contains(text, "持续时间") || strings.Contains(text, "免疫时间") {
		return 1, true
	}
	return 0, false
}

func ClassifyDirection(label string, oldValue any, newValue any) ChangeDirection {
	oldNums := numericValues(oldValue)
	newNums := numericValues(newValue)
	if len(oldNums) == 0 || len(newNums) == 0 || len(oldNums) != len(newNums) {
		return ChangeDirectionUnknown
	}
	specialMana := strings.Contains(label, "初始/最大法力值") || (strings.Contains(label, "法力值") && len(oldNums) == 2)
	orient, ok := orientation(label, oldNums)
	var orientations []int
	switch {
	case specialMana:
		if len(oldNums) == 2 {
			orientations = []int{1, -1}
		} else {
			orientations = []int{1}
		}
	case ok && (orient == 1 || orient == -1):
		for range oldNums {
			orientations = append(orientations, orient)
		}
	default:
		orientations = nil
	}
	if len(orientations) == 0 {
		return ChangeDirectionUnknown
	}
	var verdicts []ChangeDirection
	for index, left := range oldNums {
		right := left
		if index < len(newNums) {
			right = newNums[index]
		}
		if right == left {
			continue
		}
		sign := -1
		if right > left {
			sign = 1
		}
		factor := orientations[0]
		if index < len(orientations) {
			factor = orientations[index]
		}
		if sign*factor > 0 {
			verdicts = append(verdicts, ChangeDirectionBuff)
		} else {
			verdicts = append(verdicts, ChangeDirectionNerf)
		}
	}
	if len(verdicts) == 0 {
		return ChangeDirectionUnknown
	}
	allBuff := true
	allNerf := true
	for _, verdict := range verdicts {
		if verdict != ChangeDirectionBuff {
			allBuff = false
		}
		if verdict != ChangeDirectionNerf {
			allNerf = false
		}
	}
	if allBuff {
		return ChangeDirectionBuff
	}
	if allNerf {
		return ChangeDirectionNerf
	}
	return ChangeDirectionMixed
}

func CombineDirections(directions []ChangeDirection) ChangeDirection {
	var values []ChangeDirection
	for _, item := range directions {
		if item == "" || item == ChangeDirectionUnknown {
			continue
		}
		values = append(values, item)
	}
	if len(values) == 0 {
		return ChangeDirectionUnknown
	}
	allBuff := true
	allNerf := true
	for _, item := range values {
		if item != ChangeDirectionBuff {
			allBuff = false
		}
		if item != ChangeDirectionNerf {
			allNerf = false
		}
	}
	if allBuff {
		return ChangeDirectionBuff
	}
	if allNerf {
		return ChangeDirectionNerf
	}
	return ChangeDirectionMixed
}

func AggregateChangeDirections(changes []VersionChange) ChangeDirection {
	var known []ChangeDirection
	uncertain := false
	for _, change := range changes {
		if change.Old != "" && change.New != "" {
			direction := ClassifyDirection(change.Label, change.Old, change.New)
			if direction == ChangeDirectionBuff || direction == ChangeDirectionNerf {
				known = append(known, direction)
			} else {
				uncertain = true
			}
		} else {
			uncertain = true
		}
	}
	base := CombineDirections(known)
	if uncertain {
		if base == ChangeDirectionBuff || base == ChangeDirectionNerf || base == ChangeDirectionMixed {
			return ChangeDirectionMixed
		}
		return ChangeDirectionUnknown
	}
	return base
}

func hasArrow(line string) bool {
	return strings.Contains(line, "⇒") || strings.Contains(line, "->") || strings.Contains(line, "→")
}

func arrowCount(line string) int {
	count := strings.Count(line, "⇒") + strings.Count(line, "->") + strings.Count(line, "→")
	return count
}

func splitArrow(line string) (string, string, bool) {
	for _, separator := range []string{"⇒", "->", "→"} {
		index := strings.Index(line, separator)
		if index < 0 {
			continue
		}
		return line[:index], line[index+len(separator):], true
	}
	return "", "", false
}

var detailPrefixWords = []string{
	"现在",
	"不再",
	"已",
	"将会",
	"能够",
	"提高",
	"降低",
	"移除",
	"新增",
	"调整",
	"修复",
	"改为",
	"重做",
	"优化",
	"每次",
	"每回合",
	"该",
	"当",
	"若",
	"如果",
	"所有",
	"对",
}

func looksLikeDetail(line string) bool {
	if hasArrow(line) {
		return true
	}
	for _, suffix := range []string{"。", "！", "；", ";"} {
		if strings.HasSuffix(line, suffix) {
			return true
		}
	}
	for _, word := range detailPrefixWords {
		if strings.HasPrefix(line, word) {
			return true
		}
	}
	if strings.Contains(line, "，") || strings.Contains(line, ",") {
		return true
	}
	return colonNumberRe.MatchString(line)
}

func mapSubsection(text string) ChangeCategory {
	if strings.Contains(text, "英雄") || (strings.Contains(text, "三星") && strings.Contains(text, "费")) {
		return ChangeCategoryHero
	}
	if strings.Contains(text, "装备") {
		return ChangeCategoryEquip
	}
	if strings.Contains(text, "羁绊") {
		return ChangeCategoryTrait
	}
	if strings.Contains(text, "强化符文") || strings.Contains(text, "海克斯") {
		return ChangeCategoryAugment
	}
	return ChangeCategoryMechanic
}

func subsectionChange(text string) ChangeKind {
	if strings.Contains(text, "新增") || strings.Contains(text, "加入") {
		return ChangeKindAdded
	}
	if strings.Contains(text, "移除") || strings.Contains(text, "删除") {
		return ChangeKindRemoved
	}
	return ChangeKindAdjusted
}

func changeFromLine(line string) (VersionChange, bool) {
	if !hasArrow(line) {
		return VersionChange{Text: line}, false
	}
	if arrowCount(line) != 1 {
		return VersionChange{Text: line}, true
	}
	left, right, ok := splitArrow(line)
	if !ok {
		return VersionChange{Text: line}, true
	}
	label := ""
	for _, separator := range []string{"：", ":"} {
		index := strings.Index(left, separator)
		if index < 0 {
			continue
		}
		label = strings.TrimSpace(left[:index])
		left = left[index+len(separator):]
		break
	}
	oldValue := strings.TrimSpace(left)
	newValue := strings.TrimSpace(right)
	if oldValue == "" || newValue == "" {
		return VersionChange{Label: label, Old: oldValue, New: newValue, Text: line}, true
	}
	return VersionChange{Label: label, Old: oldValue, New: newValue, Text: line}, false
}

func joinChangeText(changes []VersionChange) string {
	var texts []string
	for _, change := range changes {
		if change.Text != "" {
			texts = append(texts, change.Text)
		}
	}
	return strings.Join(texts, "；")
}

func changesNumeric(changes []VersionChange) bool {
	for _, change := range changes {
		if change.Old != "" && change.New != "" {
			return true
		}
	}
	return false
}

func finishAnnouncementItem(name *string, details []string, category ChangeCategory, change ChangeKind) VersionChangeItem {
	pending := name == nil || len(details) == 0
	changes := make([]VersionChange, 0, len(details))
	for _, line := range details {
		parsed, uncertain := changeFromLine(line)
		pending = pending || uncertain
		changes = append(changes, parsed)
	}
	displayName := "（未具名条目）"
	if name != nil {
		displayName = *name
	}
	direction := ChangeDirectionUnknown
	if change == ChangeKindAdjusted {
		direction = AggregateChangeDirections(changes)
	}
	confidence := "confirmed"
	if pending {
		confidence = "pending"
	}
	return VersionChangeItem{
		Category:   category,
		Change:     change,
		Name:       displayName,
		Changes:    changes,
		Detail:     joinChangeText(changes),
		Direction:  direction,
		Confidence: confidence,
		Numeric:    changesNumeric(changes),
		Unnamed:    name == nil,
		Sources:    []VersionChangeSource{},
	}
}

type ParsedAnnouncement struct {
	Items    []VersionChangeItem
	Warnings []string
}

func ParseAnnouncement(text string) ParsedAnnouncement {
	rawLines := lineBreakRe.Split(textOf(text), -1)
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		lines = append(lines, strings.TrimSpace(line))
	}
	var items []VersionChangeItem
	warnings := []string{}
	inAdjust := false
	subsectionActive := false
	subsection := ""
	category := ChangeCategory("")
	var current *VersionChangeItem
	var currentName *string
	var currentDetails []string
	flush := func() {
		if current == nil {
			return
		}
		items = append(items, finishAnnouncementItem(currentName, currentDetails, current.Category, current.Change))
		current = nil
		currentName = nil
		currentDetails = nil
	}
	for _, line := range lines {
		if line == "" {
			continue
		}
		if section := sectionRe.FindStringSubmatch(line); section != nil {
			flush()
			inAdjust = strings.Contains(section[1], "调整")
			subsectionActive = false
			subsection = ""
			category = ""
			continue
		}
		if !inAdjust {
			continue
		}
		if strings.HasPrefix(line, "——") {
			flush()
			subsection = strings.TrimSpace(strings.TrimLeft(line, "—"))
			subsectionActive = strings.Contains(subsection, "调整") || strings.Contains(subsection, "新增") || strings.Contains(subsection, "移除")
			if subsectionActive {
				category = mapSubsection(subsection)
			} else {
				category = ""
			}
			continue
		}
		if !subsectionActive || subsection == "" || category == "" {
			continue
		}
		if looksLikeDetail(line) && current == nil {
			current = &VersionChangeItem{Category: category, Change: subsectionChange(subsection)}
			currentDetails = []string{line}
			continue
		}
		if current != nil && looksLikeDetail(line) {
			currentDetails = append(currentDetails, line)
			continue
		}
		flush()
		value := line
		currentName = &value
		currentDetails = []string{}
		current = &VersionChangeItem{Category: category, Change: subsectionChange(subsection)}
	}
	flush()
	if len(items) == 0 {
		warnings = append(warnings, "公告中没有解析到「调整」章节的条目")
	}
	return ParsedAnnouncement{Items: items, Warnings: warnings}
}

func isNumericRune(char rune) bool {
	return (char >= '0' && char <= '9') || char == '.' || char == ','
}

func DiffTextChanges(oldValue any, newValue any, label string) []VersionChange {
	before := []rune(normalizeText(oldValue))
	after := []rune(normalizeText(newValue))
	if string(before) == string(after) {
		return nil
	}
	prefix := 0
	maxPrefix := len(before)
	if len(after) < maxPrefix {
		maxPrefix = len(after)
	}
	for prefix < maxPrefix && before[prefix] == after[prefix] {
		prefix++
	}
	suffix := 0
	maxSuffix := maxPrefix - prefix
	for suffix < maxSuffix && before[len(before)-1-suffix] == after[len(after)-1-suffix] {
		suffix++
	}
	oldStart := prefix
	oldEnd := len(before) - suffix
	newStart := prefix
	newEnd := len(after) - suffix
	for oldStart > 0 && isNumericRune(before[oldStart-1]) {
		oldStart--
	}
	for oldEnd < len(before) && isNumericRune(before[oldEnd]) {
		oldEnd++
	}
	for newStart > 0 && isNumericRune(after[newStart-1]) {
		newStart--
	}
	for newEnd < len(after) && isNumericRune(after[newEnd]) {
		newEnd++
	}
	oldFragment := string(before[oldStart:oldEnd])
	newFragment := string(after[newStart:newEnd])
	if oldFragment == "" && newFragment == "" {
		return nil
	}
	oldTokens := NumericStrings(oldFragment)
	newTokens := NumericStrings(newFragment)
	if len(oldTokens) > 0 && len(oldTokens) == len(newTokens) {
		var changes []VersionChange
		for index, oldToken := range oldTokens {
			newToken := newTokens[index]
			if oldToken == newToken {
				continue
			}
			changes = append(changes, VersionChange{
				Label: label,
				Old:   oldToken,
				New:   newToken,
				Text:  oldToken + " ⇒ " + newToken,
			})
		}
		if len(changes) > 0 {
			return changes
		}
	}
	return []VersionChange{{
		Label: label,
		Old:   headText(oldFragment, 160),
		New:   headText(newFragment, 160),
		Text:  headText(oldFragment, 80) + " ⇒ " + headText(newFragment, 80),
	}}
}

func combinedItem(category ChangeCategory, change ChangeKind, name string, changes []VersionChange, confidence string, unnamed bool, art ChangeArt) VersionChangeItem {
	if confidence == "" {
		confidence = "confirmed"
	}
	direction := ChangeDirectionUnknown
	if change == ChangeKindAdjusted {
		direction = AggregateChangeDirections(changes)
	}
	item := VersionChangeItem{
		Category:   category,
		Change:     change,
		Name:       name,
		Changes:    changes,
		Detail:     joinChangeText(changes),
		Direction:  direction,
		Confidence: confidence,
		Numeric:    changesNumeric(changes),
		Unnamed:    unnamed,
		Sources:    []VersionChangeSource{},
	}
	if art.Picture != "" {
		item.Picture = art.Picture
	}
	if art.Price != nil {
		item.Price = Num(*art.Price)
	}
	return item
}

type ChangeArt struct {
	Picture string
	Price   *float64
}

func rowArt(row map[string]any) ChangeArt {
	if row == nil {
		return ChangeArt{}
	}
	raw := textOf(row["picture"])
	if raw == "" {
		raw = textOf(row["icon"])
	}
	out := ChangeArt{}
	if httpPrefixRe.MatchString(raw) {
		out.Picture = raw
	}
	priceText := textOf(row["price"])
	if priceText != "" {
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(priceText), 64); err == nil && parsed > 0 && parsed <= 5 {
			value := parsed
			out.Price = &value
		}
	}
	return out
}

var MechanicLocalArt = map[string]string{
	"皮尔特沃夫秩序钥匙": "assets/mechanic-key-piltover.png",
	"斯莫德":       "assets/mechanic-smolder.png",
	"解锁天梯":      "assets/mechanic-unlock-ladder.png",
	"纹章之书II":    "assets/mechanic-crest-book.png",
	"贪欲恶魔I":     "assets/mechanic-greed-1.png",
	"贪欲恶魔II":    "assets/mechanic-greed-2.png",
}

var mechanicSourceCategories = []ChangeCategory{
	ChangeCategoryAugment,
	ChangeCategoryEquip,
	ChangeCategoryTrait,
	ChangeCategoryHero,
}

func baseName(name any) string {
	return strings.ReplaceAll(normalizeText(name), "密钥", "钥匙")
}

func MechanicKey(name any) string {
	key := baseName(name)
	for round := 0; round < 2; round++ {
		next := tierSuffixRe.ReplaceAllString(key, "")
		if next == "" || next == key {
			break
		}
		key = next
	}
	return key
}

func LocalMechanicArt(name string) string {
	return MechanicLocalArt[baseName(name)]
}

type VersionRows struct {
	Order []string
	Rows  map[string]map[string]any
}

func (r *VersionRows) add(key string, row map[string]any) {
	if r.Rows == nil {
		r.Rows = map[string]map[string]any{}
	}
	if _, exists := r.Rows[key]; !exists {
		r.Order = append(r.Order, key)
	}
	r.Rows[key] = row
}

func (r VersionRows) get(key string) map[string]any {
	if r.Rows == nil {
		return nil
	}
	return r.Rows[key]
}

func (r VersionRows) has(key string) bool {
	if r.Rows == nil {
		return false
	}
	_, ok := r.Rows[key]
	return ok
}

func RowSetOf(rows map[string]map[string]any) VersionRows {
	out := VersionRows{Rows: map[string]map[string]any{}}
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		out.add(key, rows[key])
	}
	return out
}

func decodeRowObject(raw json.RawMessage) (map[string]any, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, false
	}
	var row map[string]any
	if err := json.Unmarshal(trimmed, &row); err != nil || row == nil {
		return nil, false
	}
	return row, true
}

func decodeVersionRows(raw json.RawMessage) VersionRows {
	out := VersionRows{Rows: map[string]map[string]any{}}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return out
	}
	if trimmed[0] == '[' {
		var items []json.RawMessage
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return out
		}
		for index, item := range items {
			row, ok := decodeRowObject(item)
			if !ok {
				continue
			}
			id := textOf(row["id"])
			if id == "" {
				id = strconv.Itoa(index)
			}
			out.add(id, row)
		}
		return out
	}
	if trimmed[0] != '{' {
		return out
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	if _, err := decoder.Token(); err != nil {
		return out
	}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		key, ok := token.(string)
		if !ok {
			break
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			break
		}
		row, ok := decodeRowObject(value)
		if !ok {
			continue
		}
		out.add(key, row)
	}
	return out
}

func collectArtByName(target map[string]ChangeArt, rows VersionRows) {
	for _, key := range rows.Order {
		row := rows.get(key)
		if row == nil {
			continue
		}
		name := baseName(row["name"])
		if name == "" {
			continue
		}
		if _, exists := target[name]; exists {
			continue
		}
		art := rowArt(row)
		if art.Picture != "" || art.Price != nil {
			target[name] = art
		}
	}
}

func ArtMapOf(rows VersionRows) map[string]ChangeArt {
	out := map[string]ChangeArt{}
	collectArtByName(out, rows)
	return out
}

func LookupArtByName(artMap map[string]ChangeArt, name string) *ChangeArt {
	if artMap == nil {
		return nil
	}
	if exact, ok := artMap[baseName(name)]; ok {
		return &exact
	}
	key := MechanicKey(name)
	if runeLength(key) < 2 {
		return nil
	}
	keys := make([]string, 0, len(artMap))
	for candidate := range artMap {
		keys = append(keys, candidate)
	}
	sort.Strings(keys)
	var fuzzy *ChangeArt
	for _, candidate := range keys {
		other := MechanicKey(candidate)
		if runeLength(other) < 2 {
			continue
		}
		if other == key {
			art := artMap[candidate]
			return &art
		}
		if fuzzy == nil && (strings.Contains(key, other) || strings.Contains(other, key)) {
			art := artMap[candidate]
			fuzzy = &art
		}
	}
	return fuzzy
}

func MechanicArt(name string, artByCategory map[ChangeCategory]map[string]ChangeArt) ChangeArt {
	if local := LocalMechanicArt(name); local != "" {
		return ChangeArt{Picture: local}
	}
	for _, category := range mechanicSourceCategories {
		art := LookupArtByName(artByCategory[category], name)
		if art != nil && art.Picture != "" {
			return ChangeArt{Picture: art.Picture}
		}
	}
	return ChangeArt{}
}

func DiffVersionData(kind DataFileKind, oldRows VersionRows, newRows VersionRows) []VersionChangeItem {
	category := dataCategory[kind]
	fields := dataFields[kind]
	items := []VersionChangeItem{}
	for _, id := range newRows.Order {
		if oldRows.has(id) {
			continue
		}
		row := newRows.get(id)
		name := textOf(row["name"])
		if name == "" {
			name = id
		}
		items = append(items, combinedItem(category, ChangeKindAdded, name, nil, "confirmed", false, rowArt(row)))
	}
	for _, id := range oldRows.Order {
		if newRows.has(id) {
			continue
		}
		row := oldRows.get(id)
		name := textOf(row["name"])
		if name == "" {
			name = id
		}
		items = append(items, combinedItem(category, ChangeKindRemoved, name, nil, "confirmed", false, rowArt(row)))
	}
	type bucket struct {
		changes []VersionChange
		keys    map[string]bool
		art     ChangeArt
	}
	grouped := map[string]*bucket{}
	var order []string
	sortedOld := append([]string{}, oldRows.Order...)
	sort.Strings(sortedOld)
	for _, id := range sortedOld {
		if !newRows.has(id) {
			continue
		}
		oldRow := oldRows.get(id)
		newRow := newRows.get(id)
		if oldRow == nil {
			oldRow = map[string]any{}
		}
		if newRow == nil {
			newRow = map[string]any{}
		}
		var changes []VersionChange
		for _, field := range fields {
			oldValue := oldRow[field]
			newValue := newRow[field]
			label := FieldLabels[field]
			if label == "" {
				label = "描述"
			}
			if field == "name" {
				oldName := textOf(oldValue)
				newName := textOf(newValue)
				if oldName != newName {
					changes = append(changes, VersionChange{
						Label: label,
						Old:   oldName,
						New:   newName,
						Text:  oldName + " ⇒ " + newName,
					})
				}
				continue
			}
			if normalizeText(oldValue) == normalizeText(newValue) {
				continue
			}
			for _, change := range DiffTextChanges(oldValue, newValue, label) {
				if change.Label != "" {
					change.Text = change.Label + "：" + change.Text
				}
				changes = append(changes, change)
			}
		}
		if len(changes) == 0 {
			continue
		}
		name := textOf(newRow["name"])
		if name == "" {
			name = textOf(oldRow["name"])
		}
		if name == "" {
			name = id
		}
		target, ok := grouped[name]
		if !ok {
			target = &bucket{keys: map[string]bool{}}
			grouped[name] = target
			order = append(order, name)
		}
		newArt := rowArt(newRow)
		oldArt := rowArt(oldRow)
		if target.art.Picture == "" {
			if newArt.Picture != "" {
				target.art.Picture = newArt.Picture
			} else {
				target.art.Picture = oldArt.Picture
			}
		}
		if target.art.Price == nil {
			if newArt.Price != nil {
				target.art.Price = newArt.Price
			} else {
				target.art.Price = oldArt.Price
			}
		}
		for _, change := range changes {
			key := change.Label + "\x00" + normalizeText(change.Old) + "\x00" + normalizeText(change.New) + "\x00" + change.Text
			if target.keys[key] {
				continue
			}
			target.keys[key] = true
			target.changes = append(target.changes, change)
		}
	}
	for _, name := range order {
		target := grouped[name]
		items = append(items, combinedItem(category, ChangeKindAdjusted, name, target.changes, "confirmed", false, target.art))
	}
	return items
}

func changeMatches(left VersionChange, right VersionChange) bool {
	if normalizeText(left.Text) == normalizeText(right.Text) {
		return true
	}
	if left.Old != "" && left.New != "" && right.Old != "" && right.New != "" {
		leftNums := numericValues(left.Old)
		rightNums := numericValues(right.Old)
		if len(leftNums) > 0 && len(rightNums) > 0 {
			leftNew := numericValues(left.New)
			rightNew := numericValues(right.New)
			if len(leftNums) != len(rightNums) || len(leftNew) != len(rightNew) {
				return false
			}
			for index := range leftNums {
				if leftNums[index] != rightNums[index] {
					return false
				}
			}
			for index := range leftNew {
				if leftNew[index] != rightNew[index] {
					return false
				}
			}
			return true
		}
		return normalizeText(left.Old) == normalizeText(right.Old) && normalizeText(left.New) == normalizeText(right.New)
	}
	return false
}

func sourceKey(source VersionChangeSource) string {
	return source.Kind + "\x00" + source.AnnouncementID + "\x00" + source.URL
}

func mergeSourceList(target []VersionChangeSource, additions []VersionChangeSource) []VersionChangeSource {
	for _, source := range additions {
		found := false
		for _, existing := range target {
			if sourceKey(existing) == sourceKey(source) {
				found = true
				break
			}
		}
		if !found {
			target = append(target, source)
		}
	}
	return target
}

func mergeChangeList(target []VersionChange, additions []VersionChange) []VersionChange {
	for _, change := range additions {
		found := false
		for _, existing := range target {
			if changeMatches(existing, change) {
				found = true
				break
			}
		}
		if !found {
			target = append(target, change)
		}
	}
	return target
}

func fillArt(target *VersionChangeItem, source VersionChangeItem) {
	if target.Picture == "" && source.Picture != "" {
		target.Picture = source.Picture
	}
	if !target.Price.Valid && source.Price.Valid {
		target.Price = source.Price
	}
}

func MergeChangeItems(items []VersionChangeItem) []VersionChangeItem {
	merged := map[string]*VersionChangeItem{}
	var order []string
	for _, raw := range items {
		key := string(raw.Category) + "\x00" + string(raw.Change) + "\x00" + raw.Name
		item := raw
		item.Changes = append([]VersionChange{}, raw.Changes...)
		item.Sources = append([]VersionChangeSource{}, raw.Sources...)
		if _, exists := merged[key]; !exists {
			fuzzyKey := ""
			if len(item.Changes) > 0 {
				for _, existingKey := range order {
					existing := merged[existingKey]
					if existing.Category != item.Category || existing.Change != item.Change {
						continue
					}
					left := existing.Name
					right := item.Name
					if left == "" || right == "" {
						continue
					}
					if !strings.Contains(left, right) && !strings.Contains(right, left) {
						continue
					}
					matched := true
					for _, change := range item.Changes {
						covered := false
						for _, done := range existing.Changes {
							if changeMatches(done, change) {
								covered = true
								break
							}
						}
						if !covered {
							matched = false
							break
						}
					}
					if matched {
						fuzzyKey = existingKey
						break
					}
				}
			}
			if fuzzyKey != "" {
				target := merged[fuzzyKey]
				target.Sources = mergeSourceList(target.Sources, item.Sources)
				fillArt(target, item)
				if target.Confidence == "confirmed" || item.Confidence == "confirmed" {
					target.Confidence = "confirmed"
				} else {
					target.Confidence = "pending"
				}
				continue
			}
			merged[key] = &item
			order = append(order, key)
			continue
		}
		target := merged[key]
		target.Changes = mergeChangeList(target.Changes, item.Changes)
		target.Sources = mergeSourceList(target.Sources, item.Sources)
		fillArt(target, item)
		if target.Confidence == "pending" && item.Confidence == "confirmed" {
			target.Confidence = "confirmed"
		}
		target.Numeric = target.Numeric || item.Numeric
		target.Direction = CombineDirections([]ChangeDirection{target.Direction, item.Direction})
	}
	result := make([]VersionChangeItem, 0, len(order))
	for _, key := range order {
		item := merged[key]
		item.Detail = joinChangeText(item.Changes)
		if item.Change == ChangeKindAdjusted {
			item.Direction = AggregateChangeDirections(item.Changes)
		} else {
			item.Direction = ChangeDirectionUnknown
		}
		result = append(result, *item)
	}
	seen := map[string]int{}
	for index := range result {
		item := &result[index]
		base := string(item.Category) + ":" + string(item.Change) + ":" + item.Name
		count := seen[base] + 1
		seen[base] = count
		if count == 1 {
			item.ID = base
		} else {
			item.ID = base + "#" + strconv.Itoa(count)
		}
	}
	return result
}

type ChangeOnly string

const (
	ChangeOnlyAll  ChangeOnly = "all"
	ChangeOnlyBuff ChangeOnly = "buff"
	ChangeOnlyNerf ChangeOnly = "nerf"
)

type ChangeFilter struct {
	Category ChangeCategory
	Keyword  string
	Only     ChangeOnly
}

func FilterChangeItems(items []VersionChangeItem, filter ChangeFilter) []VersionChangeItem {
	query := strings.ToLower(strings.TrimSpace(filter.Keyword))
	out := make([]VersionChangeItem, 0, len(items))
	for _, item := range items {
		if filter.Category != "" && filter.Category != ChangeCategoryAll && item.Category != filter.Category {
			continue
		}
		if filter.Only != "" && filter.Only != ChangeOnlyAll {
			if item.Change != ChangeKindAdjusted || string(item.Direction) != string(filter.Only) {
				continue
			}
		}
		if query != "" {
			parts := make([]string, 0, len(item.Changes)+2)
			parts = append(parts, item.Name, item.Detail)
			for _, change := range item.Changes {
				parts = append(parts, change.Text)
			}
			if !strings.Contains(strings.ToLower(strings.Join(parts, " ")), query) {
				continue
			}
		}
		out = append(out, item)
	}
	return out
}

type ChangeGroup struct {
	Category ChangeCategory
	Label    string
	Added    []VersionChangeItem
	Removed  []VersionChangeItem
	Adjusted []VersionChangeItem
	Total    int
}

func GroupChangeItems(items []VersionChangeItem) []ChangeGroup {
	groups := make([]ChangeGroup, 0, len(ChangeCategories))
	index := map[ChangeCategory]int{}
	for _, entry := range ChangeCategories {
		index[entry.Key] = len(groups)
		groups = append(groups, ChangeGroup{
			Category: entry.Key,
			Label:    entry.Label,
			Added:    []VersionChangeItem{},
			Removed:  []VersionChangeItem{},
			Adjusted: []VersionChangeItem{},
		})
	}
	for _, item := range items {
		position, ok := index[item.Category]
		if !ok {
			continue
		}
		group := &groups[position]
		switch item.Change {
		case ChangeKindAdded:
			group.Added = append(group.Added, item)
		case ChangeKindRemoved:
			group.Removed = append(group.Removed, item)
		default:
			group.Adjusted = append(group.Adjusted, item)
		}
		group.Total++
	}
	out := make([]ChangeGroup, 0, len(groups))
	for _, group := range groups {
		if group.Total > 0 {
			out = append(out, group)
		}
	}
	return out
}

func AnnouncementLabel(title string) string {
	match := titleVersionRe.FindStringSubmatch(textOf(title))
	if match == nil {
		return ""
	}
	return match[1]
}

func dayNumber(value any) (int64, bool) {
	text := headText(textOf(value), 10)
	match := dayDateRe.FindStringSubmatch(text)
	if match == nil {
		return 0, false
	}
	year, errYear := strconv.Atoi(match[1])
	month, errMonth := strconv.Atoi(match[2])
	day, errDay := strconv.Atoi(match[3])
	if errYear != nil || errMonth != nil || errDay != nil {
		return 0, false
	}
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Unix() / 86400, true
}

func newsDate(item OfficialNewsItem) string {
	if item.PublishTime != "" {
		return item.PublishTime
	}
	return item.Created
}

func MatchAnnouncement(entry VersionEntry, newsItems []OfficialNewsItem) *OfficialNewsItem {
	start, ok := dayNumber(entry.VersionStartTime)
	if !ok {
		return nil
	}
	type candidate struct {
		delta int64
		abs   int64
		order int64
		item  OfficialNewsItem
	}
	var candidates []candidate
	for _, item := range newsItems {
		title := item.Title
		if !strings.Contains(title, "版本") || strings.Contains(title, "问题修复") {
			continue
		}
		if !strings.Contains(title, "更新") && !strings.Contains(title, "欢迎来到") {
			continue
		}
		published, ok := dayNumber(newsDate(item))
		if !ok {
			continue
		}
		delta := published - start
		if delta < -1 || delta > 2 {
			continue
		}
		abs := delta
		if abs < 0 {
			abs = -abs
		}
		candidates = append(candidates, candidate{delta: delta, abs: abs, order: -published, item: item})
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].abs != candidates[j].abs {
			return candidates[i].abs < candidates[j].abs
		}
		return candidates[i].order < candidates[j].order
	})
	matched := candidates[0].item
	return &matched
}

func versionInfo(entry VersionEntry, announcement *OfficialNewsItem) VersionInfo {
	info := VersionInfo{
		Version:    string(entry.Version),
		Season:     string(entry.Season),
		SeasonName: entry.NameText(),
		StartDate:  headText(entry.VersionStartTime, 10),
	}
	if announcement != nil {
		info.Announcement = &VersionAnnouncement{
			ID:    announcement.ID,
			Title: announcement.Title,
			Label: AnnouncementLabel(announcement.Title),
			Date:  headText(newsDate(*announcement), 10),
		}
	}
	return info
}

func loadRows(ctx context.Context, entry VersionEntry, field string) (VersionRows, error) {
	relative := entry.FieldURL(field)
	if relative == "" {
		return VersionRows{}, errors.New("版本配置缺少数据地址")
	}
	raw, err := fetchJSONBody(ctx, GtimgJSBase+relative, FetchOptions{})
	if err != nil {
		return VersionRows{}, err
	}
	var payload struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return VersionRows{Rows: map[string]map[string]any{}}, nil
	}
	if isJSONNull(payload.Data) {
		return VersionRows{Rows: map[string]map[string]any{}}, nil
	}
	return decodeVersionRows(payload.Data), nil
}

func loadVersionEntries(ctx context.Context) ([]VersionEntry, error) {
	all, err := loadVersionConfig(ctx)
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, nil
	}
	basic, err := LoadBasicConfig(ctx, false)
	if err != nil {
		return nil, err
	}
	mode := basic.Mode
	season := basic.Season
	var entries []VersionEntry
	for _, entry := range all {
		if string(entry.Mode) != mode {
			continue
		}
		if season != "" && string(entry.Season) != season {
			continue
		}
		entries = append(entries, entry)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		leftDate := entries[i].VersionStartTime
		rightDate := entries[j].VersionStartTime
		if leftDate != rightDate {
			return leftDate < rightDate
		}
		left := string(entries[i].Version)
		right := string(entries[j].Version)
		if left == right {
			return false
		}
		return isNewerVersion(left, right)
	})
	return entries, nil
}

func LoadVersionChanges(ctx context.Context) (VersionChangesResult, error) {
	entries, err := loadVersionEntries(ctx)
	if err != nil {
		return VersionChangesResult{}, err
	}
	if len(entries) < 2 {
		return VersionChangesResult{}, errors.New("当前赛季版本不足两个，无法比较")
	}
	toEntry := entries[len(entries)-1]
	fromEntry := entries[len(entries)-2]
	news, err := FetchOfficialNews(ctx, 0, 80)
	if err != nil {
		return VersionChangesResult{}, err
	}
	toAnnouncement := MatchAnnouncement(toEntry, news.Items)
	fromAnnouncement := MatchAnnouncement(fromEntry, news.Items)
	warnings := []string{}
	var announcementItems []VersionChangeItem
	if toAnnouncement == nil {
		warnings = append(warnings, "未找到当前版本对应的官方更新公告，仅比较官方版本数据")
	} else {
		detail, err := FetchOfficialNewsDetail(ctx, toAnnouncement.ID)
		if err != nil {
			warnings = append(warnings, "官方更新公告正文读取失败，仅比较官方版本数据")
		} else {
			parsed := ParseAnnouncement(detail.Text)
			warnings = append(warnings, parsed.Warnings...)
			source := VersionChangeSource{
				Kind:           "announcement",
				AnnouncementID: toAnnouncement.ID,
				Title:          toAnnouncement.Title,
				Version:        string(toEntry.Version),
				VersionLabel:   AnnouncementLabel(toAnnouncement.Title),
				Date:           firstNonEmpty(headText(newsDate(*toAnnouncement), 10), headText(toEntry.VersionStartTime, 10)),
			}
			for _, item := range parsed.Items {
				item.Sources = []VersionChangeSource{source}
				announcementItems = append(announcementItems, item)
			}
		}
	}
	var dataItems []VersionChangeItem
	artByCategory := map[ChangeCategory]map[string]ChangeArt{}
	failedFiles := 0
	for _, kind := range dataKinds {
		field := dataFieldURL[kind]
		type loadResult struct {
			rows VersionRows
			err  error
		}
		results := make([]loadResult, 2)
		var waitGroup sync.WaitGroup
		waitGroup.Add(2)
		go func() {
			defer waitGroup.Done()
			rows, err := loadRows(ctx, fromEntry, field)
			results[0] = loadResult{rows: rows, err: err}
		}()
		go func() {
			defer waitGroup.Done()
			rows, err := loadRows(ctx, toEntry, field)
			results[1] = loadResult{rows: rows, err: err}
		}()
		waitGroup.Wait()
		if results[0].err != nil || results[1].err != nil {
			failedFiles++
			warnings = append(warnings, "官方版本数据 "+string(kind)+".js 读取失败，该类仅保留公告条目")
			continue
		}
		oldRows := results[0].rows
		newRows := results[1].rows
		items := DiffVersionData(kind, oldRows, newRows)
		artMap := map[string]ChangeArt{}
		collectArtByName(artMap, newRows)
		collectArtByName(artMap, oldRows)
		artByCategory[dataCategory[kind]] = artMap
		relative := toEntry.FieldURL(field)
		url := ""
		if relative != "" {
			url = GtimgJSBase + relative
		}
		source := VersionChangeSource{
			Kind:    "versionData",
			File:    string(kind) + ".js",
			Version: string(toEntry.Version),
			Date:    headText(toEntry.VersionStartTime, 10),
			URL:     url,
			Title:   "官方版本数据 " + string(kind) + ".js",
		}
		for _, item := range items {
			item.Sources = []VersionChangeSource{source}
			dataItems = append(dataItems, item)
		}
	}
	if failedFiles == len(dataKinds) && len(announcementItems) == 0 {
		return VersionChangesResult{}, errors.New("版本变动解析失败：官方版本数据与更新公告均不可用")
	}
	all := make([]VersionChangeItem, 0, len(announcementItems)+len(dataItems))
	all = append(all, announcementItems...)
	all = append(all, dataItems...)
	merged := MergeChangeItems(all)
	for index := range merged {
		item := &merged[index]
		if item.Picture != "" && item.Price.Valid {
			continue
		}
		var art ChangeArt
		if item.Category == ChangeCategoryMechanic {
			art = MechanicArt(item.Name, artByCategory)
		} else if found := LookupArtByName(artByCategory[item.Category], item.Name); found != nil {
			art = *found
		}
		if item.Picture == "" && art.Picture != "" {
			item.Picture = art.Picture
		}
		if !item.Price.Valid && art.Price != nil {
			item.Price = Num(*art.Price)
		}
	}
	return VersionChangesResult{
		From:     versionInfo(fromEntry, fromAnnouncement),
		To:       versionInfo(toEntry, toAnnouncement),
		Items:    merged,
		Warnings: warnings,
		Notes: []string{
			"只列官方版本数据与更新公告中的新增、移除与调整条目，不生成解读、摘要或玩法建议。",
			"增强/削弱按属性语义与数值方向判定；无法判定的标为「方向待确认」。",
			"未具名或无法结构化解析的公告条目标为「待确认」。",
		},
	}, nil
}
