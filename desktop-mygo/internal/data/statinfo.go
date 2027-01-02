package data

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const wsClass = `\t\n\v\f\r \x{0085}\x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}`

var (
	spaceRunRe        = regexp.MustCompile("[" + wsClass + "]+")
	sentenceSplitRe   = regexp.MustCompile(`\r?\n|[\t\n\v\f\r \x{00A0}\x{3000}]{2,}`)
	sentenceEndRe     = regexp.MustCompile(`[。；;]$`)
	tierMarkerHeadsRe = regexp.MustCompile("[（(][" + wsClass + "]*([0-9]+)[" + wsClass + "]*[）)]")
	tierPrefixRe      = regexp.MustCompile("^[（(][" + wsClass + "]*[0-9]+[" + wsClass + "]*[）)][" + wsClass + "]*")
	trailingPipeRe    = regexp.MustCompile("[" + wsClass + "]*\\|[" + wsClass + "]*$")
	braceNumberRe     = regexp.MustCompile(`\{[0-9]+\}`)
	guestMarkRe       = regexp.MustCompile(`当前客串[：:]`)
	uniqueKeyTrimRe   = regexp.MustCompile(`[。；;.]+$`)
	pickTailTrimRe    = regexp.MustCompile(`[。；;，,、]+$`)
	heroNameKeyRe     = regexp.MustCompile(`[·\t\n\v\f\r \x{00A0}\x{3000}]`)
)

func jsNumberString(value float64) string {
	if math.IsNaN(value) {
		return "NaN"
	}
	if math.IsInf(value, 1) {
		return "Infinity"
	}
	if math.IsInf(value, -1) {
		return "-Infinity"
	}
	if value == 0 {
		return "0"
	}
	negative := value < 0
	exponentForm := strconv.FormatFloat(math.Abs(value), 'e', -1, 64)
	parts := strings.SplitN(exponentForm, "e", 2)
	exponent, err := strconv.Atoi(parts[1])
	if err != nil {
		exponent = 0
	}
	digits := strings.TrimRight(strings.Replace(parts[0], ".", "", 1), "0")
	if digits == "" {
		digits = "0"
	}
	pointPos := exponent + 1
	digitsLen := len(digits)
	var text string
	switch {
	case digitsLen <= pointPos && pointPos <= 21:
		text = digits + strings.Repeat("0", pointPos-digitsLen)
	case 0 < pointPos && pointPos <= 21:
		text = digits[:pointPos] + "." + digits[pointPos:]
	case -6 < pointPos && pointPos <= 0:
		text = "0." + strings.Repeat("0", -pointPos) + digits
	default:
		power := pointPos - 1
		powerSign := "+"
		if power < 0 {
			powerSign = "-"
			power = -power
		}
		if digitsLen == 1 {
			text = digits + "e" + powerSign + strconv.Itoa(power)
		} else {
			text = digits[:1] + "." + digits[1:] + "e" + powerSign + strconv.Itoa(power)
		}
	}
	if negative {
		return "-" + text
	}
	return text
}

func clean(value any) string {
	text, ok := value.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(spaceRunRe.ReplaceAllString(text, " "))
}

func code(value any) string {
	switch typed := value.(type) {
	case float64:
		return jsNumberString(typed)
	case float32:
		return jsNumberString(float64(typed))
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case Number:
		if !typed.Valid {
			return ""
		}
		return jsNumberString(typed.Value)
	default:
		return clean(value)
	}
}

func jsString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case FlexID:
		return string(typed)
	case float64:
		return jsNumberString(typed)
	case float32:
		return jsNumberString(float64(typed))
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case bool:
		return strconv.FormatBool(typed)
	case Number:
		if !typed.Valid {
			return ""
		}
		return jsNumberString(typed.Value)
	default:
		return ""
	}
}

func jsNumber(value any) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case float32:
		return float64(typed)
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case Number:
		if !typed.Valid {
			return 0
		}
		return typed.Value
	case FlexID:
		parsed, err := strconv.ParseFloat(string(typed), 64)
		if err != nil {
			return 0
		}
		return parsed
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		if err != nil {
			return 0
		}
		return parsed
	default:
		return 0
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

type StatTraitTier struct {
	ID        string `json:"id"`
	Level     string `json:"level"`
	Threshold string `json:"threshold"`
	Text      string `json:"text"`
	Color     string `json:"color"`
	Picture   string `json:"picture"`
}

type StatRecipePart struct {
	Name    string `json:"name"`
	Picture string `json:"picture,omitempty"`
}

type StatTraitHero struct {
	Name    string `json:"name"`
	Picture string `json:"picture,omitempty"`
	Price   Number `json:"price,omitempty"`
}

type StatHexHero struct {
	Name        string  `json:"name"`
	Picture     string  `json:"picture,omitempty"`
	Price       Number  `json:"price,omitempty"`
	SampleCount float64 `json:"sampleCount"`
}

type TraitParts struct {
	Lines []string `json:"lines"`
	Picks []string `json:"picks"`
}

func seasonEntryByID(entries map[string]OfficialSeasonEntry, id any, name string) OfficialSeasonEntry {
	if entries == nil {
		return nil
	}
	if direct, ok := entries[jsString(id)]; ok {
		return direct
	}
	if name == "" {
		return nil
	}
	for _, key := range sortedKeys(entries) {
		if entries[key].Name() == name {
			return entries[key]
		}
	}
	return nil
}

func sortedKeys(entries map[string]OfficialSeasonEntry) []string {
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func EquipEntry(season *OfficialSeason, equipID any, name string) OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	if entry := PlatformSeasonEntryOf(season, SeasonKindEquip, equipID); entry != nil {
		return entry
	}
	return seasonEntryByID(season.Equips, equipID, name)
}

func HexEntry(season *OfficialSeason, hexID any, name string) OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	if entry := PlatformSeasonEntryOf(season, SeasonKindHex, hexID); entry != nil {
		return entry
	}
	return seasonEntryByID(season.Hexes, hexID, name)
}

func TraitTierEntries(season *OfficialSeason, traitID any, name string) []OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	id := strings.TrimSpace(jsString(traitID))
	keys := sortedKeys(season.Traits)
	var rows []OfficialSeasonEntry
	if id != "" {
		for _, key := range keys {
			entry := season.Traits[key]
			if entry.Str("checkId") == id || entry.Str("id") == id {
				rows = append(rows, entry)
			}
		}
	}
	if len(rows) == 0 && name != "" {
		for _, key := range keys {
			entry := season.Traits[key]
			if entry.Name() == name {
				rows = append(rows, entry)
			}
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		return jsNumber(rows[i].Value("level")) < jsNumber(rows[j].Value("level"))
	})
	return rows
}

func EquipDescription(entry OfficialSeasonEntry) string {
	if entry == nil {
		return ""
	}
	basic := entry.Text("basicDesc")
	desc := entry.Text("desc")
	if basic == "" {
		return desc
	}
	if desc == "" {
		return basic
	}
	return basic + "。" + desc
}

func HexDescription(entry OfficialSeasonEntry) string {
	if entry == nil {
		return ""
	}
	return entry.Text("desc")
}

func tidy(value string) string {
	return strings.TrimSpace(spaceRunRe.ReplaceAllString(value, " "))
}

func SplitSentences(text string) []string {
	if text == "" {
		return nil
	}
	var out []string
	for _, chunk := range sentenceSplitRe.Split(text, -1) {
		trimmed := strings.TrimSpace(chunk)
		if trimmed == "" {
			continue
		}
		buffer := strings.Builder{}
		for _, char := range trimmed {
			buffer.WriteRune(char)
			if char == '。' || char == '；' {
				if sentence := tidy(buffer.String()); sentence != "" {
					out = append(out, sentence)
				}
				buffer.Reset()
			}
		}
		if tail := tidy(buffer.String()); tail != "" {
			out = append(out, tail)
		}
	}
	return out
}

func uniqueSentences(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		key := uniqueKeyTrimRe.ReplaceAllString(spaceRunRe.ReplaceAllString(item, ""), "")
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}
	return out
}

func sentences(value any) []string {
	text, ok := value.(string)
	if !ok {
		return nil
	}
	var out []string
	for _, sentence := range SplitSentences(text) {
		if sentenceEndRe.MatchString(sentence) {
			out = append(out, sentence)
		} else {
			out = append(out, sentence+"。")
		}
	}
	return out
}

func EquipDescriptionParts(entry OfficialSeasonEntry) []string {
	if entry == nil {
		return nil
	}
	items := append(sentences(entry.Value("basicDesc")), sentences(entry.Value("desc"))...)
	return uniqueSentences(items)
}

func HexDescriptionParts(entry OfficialSeasonEntry) []string {
	if entry == nil {
		return nil
	}
	return uniqueSentences(sentences(entry.Value("desc")))
}

func cutTierMarker(text string) string {
	marker := tierMarkerHeadsRe.FindStringIndex(text)
	if marker != nil && marker[0] > 0 {
		return strings.TrimSpace(text[:marker[0]])
	}
	return text
}

func trimPick(value string) string {
	return strings.TrimSpace(pickTailTrimRe.ReplaceAllString(tidy(value), ""))
}

func splitGuestPicks(text string) TraitParts {
	marker := guestMarkRe.FindStringIndex(text)
	if marker == nil {
		return TraitParts{Lines: sentences(cutTierMarker(text)), Picks: []string{}}
	}
	body := text[:marker[0]]
	tail := text[marker[0]:]
	var picks []string
	for _, part := range guestMarkRe.Split(tail, -1) {
		if picked := trimPick(part); picked != "" {
			picks = append(picks, picked)
		}
	}
	return TraitParts{Lines: sentences(cutTierMarker(body)), Picks: uniqueSentences(picks)}
}

func traitText(entry OfficialSeasonEntry) string {
	text := firstNonEmpty(entry.Text("prefix"), entry.Text("desc"), entry.Text("realDesc"))
	return strings.TrimSpace(braceNumberRe.ReplaceAllString(text, ""))
}

func TraitDescriptionParts(entries []OfficialSeasonEntry) TraitParts {
	if len(entries) == 0 {
		return TraitParts{Lines: []string{}, Picks: []string{}}
	}
	return splitGuestPicks(traitText(entries[0]))
}

func TraitDescription(entries []OfficialSeasonEntry) string {
	if len(entries) == 0 {
		return ""
	}
	return cutTierMarker(traitText(entries[0]))
}

func stripTierMarker(text string) string {
	cleaned := clean(text)
	cleaned = tierPrefixRe.ReplaceAllString(cleaned, "")
	cleaned = trailingPipeRe.ReplaceAllString(cleaned, "")
	return strings.TrimSpace(cleaned)
}

func tierTextByThreshold(text string) map[string]string {
	out := map[string]string{}
	markers := tierMarkerHeadsRe.FindAllStringSubmatchIndex(text, -1)
	for index, marker := range markers {
		threshold := text[marker[2]:marker[3]]
		end := len(text)
		if index+1 < len(markers) {
			end = markers[index+1][0]
		}
		body := stripTierMarker(text[marker[1]:end])
		if threshold == "" {
			continue
		}
		if _, ok := out[threshold]; !ok {
			out[threshold] = body
		}
	}
	return out
}

func tierColorFallback(count int, level string) string {
	if count <= 1 {
		return "5"
	}
	if level == "1" {
		return "1"
	}
	if level == "2" {
		return "2"
	}
	return "3"
}

func TraitTiers(entries []OfficialSeasonEntry) []StatTraitTier {
	shared := ""
	for _, entry := range entries {
		if text := entry.Text("desc2"); text != "" {
			shared = text
			break
		}
	}
	var byThreshold map[string]string
	if shared != "" {
		byThreshold = tierTextByThreshold(shared)
	}
	var parts []string
	if strings.Contains(shared, "|") {
		for _, part := range strings.Split(shared, "|") {
			parts = append(parts, stripTierMarker(part))
		}
	}
	fallbackPicture := ""
	for _, entry := range entries {
		if picture := firstNonEmpty(entry.Text("picture"), entry.Text("icon_dark")); picture != "" {
			fallbackPicture = picture
			break
		}
	}
	out := make([]StatTraitTier, 0, len(entries))
	for index, entry := range entries {
		level := entry.Text("level")
		if level == "" {
			level = strconv.Itoa(index + 1)
		}
		threshold := entry.Text("num")
		if threshold == "" {
			numList := strings.Split(entry.Text("numList"), "|")
			if index < len(numList) {
				threshold = numList[index]
			}
		}
		if threshold == "" {
			threshold = strconv.Itoa(index + 1)
		}
		body := byThreshold[threshold]
		if body == "" && len(parts) == len(entries) && index < len(parts) {
			body = parts[index]
		}
		if body == "" {
			body = stripTierMarker(entry.Text("realDesc"))
		}
		if body == "" && len(entries) == 1 && shared != "" {
			body = stripTierMarker(shared)
		}
		picture := firstNonEmpty(entry.Text("picture"), entry.Text("icon_dark"), fallbackPicture)
		color := entry.Code("color")
		if color == "" {
			color = tierColorFallback(len(entries), level)
		}
		out = append(out, StatTraitTier{
			ID:        entry.Code("id"),
			Level:     level,
			Threshold: threshold,
			Text:      body,
			Color:     color,
			Picture:   picture,
		})
	}
	return out
}

func EquipRecipe(season *OfficialSeason, entry OfficialSeasonEntry) []StatRecipePart {
	if season == nil || entry == nil {
		return nil
	}
	var parts []StatRecipePart
	for _, key := range []string{"synthesis1", "synthesis2"} {
		id := entry.Str(key)
		if id == "" || id == "0" {
			continue
		}
		item, ok := season.Equips[id]
		if !ok || item == nil {
			continue
		}
		parts = append(parts, StatRecipePart{
			Name:    item.Name(),
			Picture: firstNonEmpty(item.Str("picture"), item.Str("icon")),
		})
	}
	return parts
}

func TraitHeroes(season *OfficialSeason, traitID any) []StatTraitHero {
	if season == nil {
		return nil
	}
	id := strings.TrimSpace(jsString(traitID))
	if id == "" {
		return nil
	}
	seen := map[string]bool{}
	var out []StatTraitHero
	for _, key := range sortedKeys(season.Heroes) {
		entry := season.Heroes[key]
		class := entry.Str("class")
		species := entry.Str("species")
		if class != id && species != id {
			continue
		}
		price := entry.Num("price")
		if !(price > 0) || price > 5 {
			continue
		}
		name := entry.Name()
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, StatTraitHero{
			Name:    name,
			Picture: firstNonEmpty(entry.Str("picture"), entry.Str("icon")),
			Price:   Num(price),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		left := out[i].Price.Float()
		right := out[j].Price.Float()
		if left != right {
			return left < right
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func heroNameKey(value string) string {
	return heroNameKeyRe.ReplaceAllString(value, "")
}

func hexHeroPicture(season *OfficialSeason, heroID string, name string) string {
	if season == nil {
		return ""
	}
	if direct := season.HeroPicture(heroID); direct != "" {
		return direct
	}
	key := heroNameKey(name)
	if key == "" {
		return ""
	}
	for _, lookup := range sortedKeys(season.Heroes) {
		entry := season.Heroes[lookup]
		if heroNameKey(entry.Name()) != key {
			continue
		}
		if picture := firstNonEmpty(entry.Str("picture"), entry.Str("icon")); picture != "" {
			return picture
		}
	}
	return ""
}

func HexHeroes(comps []HexCompRow, season *OfficialSeason, limit int) []StatHexHero {
	if limit <= 0 {
		limit = 8
	}
	total := 0.0
	for _, comp := range comps {
		if comp.SampleCount > 0 {
			total += comp.SampleCount
		}
	}
	if total <= 0 {
		return nil
	}
	type bucket struct {
		hero   StatHexHero
		heroID string
	}
	buckets := map[string]*bucket{}
	var order []string
	for _, comp := range comps {
		if !(comp.SampleCount > 0) {
			continue
		}
		for _, hero := range comp.Heroes {
			key := firstNonEmpty(hero.HeroID.String(), hero.Name)
			if existing, ok := buckets[key]; ok {
				existing.hero.SampleCount += comp.SampleCount
				continue
			}
			row := StatHexHero{Name: hero.Name, SampleCount: comp.SampleCount}
			if hero.Price.Valid && hero.Price.Value > 0 {
				row.Price = Num(hero.Price.Value)
			}
			buckets[key] = &bucket{hero: row, heroID: key}
			order = append(order, key)
		}
	}
	out := make([]StatHexHero, 0, len(order))
	for _, key := range order {
		entry := buckets[key]
		row := entry.hero
		row.Picture = hexHeroPicture(season, entry.heroID, row.Name)
		out = append(out, row)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SampleCount != out[j].SampleCount {
			return out[i].SampleCount > out[j].SampleCount
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func ShortenText(text string, max int) string {
	if max <= 0 {
		max = 70
	}
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return strings.TrimRight(string(runes[:max]), " ") + "…"
}
