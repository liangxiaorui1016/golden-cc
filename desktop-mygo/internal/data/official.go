package data

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	BasicConfigURL   = "https://jcc.qq.com/data-js/basicConfig.js"
	VersionConfigURL = "https://game.gtimg.cn/images/lol/act/jkzlk/js/config/versiondataconfig.js"
	GtimgJSBase      = "https://game.gtimg.cn/images/lol/act/jkzlk/js"
	NewsListURL      = "https://apps.game.qq.com/cmc/cross"
	NewsDetailURL    = "https://apps.game.qq.com/cmc/complexDetail"
)

const (
	OfficialSeasonStorageKey = "golden-cc.official-season.v1"
	BasicConfigStorageKey    = "golden-cc.basic-config.v1"
	SeasonStorageTTLMs       = int64(8 * 60 * 60 * 1000)
	BasicStorageTTLMs        = int64(8 * 60 * 60 * 1000)
	clockSkewToleranceMs     = int64(5 * 60 * 1000)
)

type KV interface {
	Get(key string) (string, bool)
	Set(key, value string) error
	Delete(key string) error
}

type memoryKV struct {
	mu   sync.RWMutex
	data map[string]string
}

func newMemoryKV() *memoryKV {
	return &memoryKV{data: map[string]string{}}
}

func (m *memoryKV) Get(key string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.data[key]
	return value, ok
}

func (m *memoryKV) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data == nil {
		m.data = map[string]string{}
	}
	m.data[key] = value
	return nil
}

func (m *memoryKV) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

var (
	storageMu sync.RWMutex
	storage   KV = newMemoryKV()
)

func SetStorage(kv KV) {
	storageMu.Lock()
	defer storageMu.Unlock()
	if kv == nil {
		storage = newMemoryKV()
		return
	}
	storage = kv
}

func currentStorage() KV {
	storageMu.RLock()
	defer storageMu.RUnlock()
	return storage
}

func storageGet(key string) string {
	value, ok := currentStorage().Get(key)
	if !ok {
		return ""
	}
	return value
}

func storageSet(key string, value string) {
	_ = currentStorage().Set(key, value)
}

func storageDelete(key string) {
	_ = currentStorage().Delete(key)
}

func nowMs() int64 {
	return time.Now().UnixMilli()
}

func runeLength(text string) int {
	return len([]rune(text))
}

func headText(text string, max int) string {
	runes := []rune(text)
	if max < 0 {
		max = 0
	}
	if len(runes) <= max {
		return text
	}
	return string(runes[:max])
}

func fetchJSONBody(ctx context.Context, link string, options FetchOptions) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := FetchJSON(ctx, link, options, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func textOf(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return jsString(value)
}

type VersionEntry struct {
	Mode             FlexID  `json:"mode"`
	Version          FlexID  `json:"version"`
	Season           FlexID  `json:"season"`
	Name             *string `json:"name"`
	VersionStartTime string  `json:"version_start_time"`
	IsNewestVersion  FlexID  `json:"is_newest_version"`
	HeroURL          string  `json:"herourl"`
	EquipURL         string  `json:"equipurl"`
	TraitURL         string  `json:"traiturl"`
	HexURL           string  `json:"hexurl"`
}

func (e VersionEntry) NameText() string {
	if e.Name == nil {
		return ""
	}
	return *e.Name
}

func (e VersionEntry) FieldURL(field string) string {
	switch field {
	case "herourl":
		return e.HeroURL
	case "equipurl":
		return e.EquipURL
	case "traiturl":
		return e.TraitURL
	case "hexurl":
		return e.HexURL
	default:
		return ""
	}
}

type BasicConfig struct {
	Mode       string            `json:"mode"`
	Season     string            `json:"season"`
	Channel    string            `json:"channel"`
	LineupURLs map[string]string `json:"lineupUrls"`
}

var (
	lineupURLRe   = regexp.MustCompile("['\"]([^'\"]+)['\"]\\s*:\\s*`([^`]*lineupJson[^`]*)`")
	digitsRe      = regexp.MustCompile(`\d+`)
	dateOnlyRe    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	parseVarCache sync.Map
)

func parseVar(text string, name string) string {
	compiled, ok := parseVarCache.Load(name)
	var re *regexp.Regexp
	if ok {
		re = compiled.(*regexp.Regexp)
	} else {
		re = regexp.MustCompile(`var\s+` + name + `\s*=\s*['"]([^'"]+)`)
		parseVarCache.Store(name, re)
	}
	match := re.FindStringSubmatch(text)
	if match == nil {
		return ""
	}
	return strings.TrimSpace(match[1])
}

func ParseBasicConfig(text string) BasicConfig {
	lineupURLs := map[string]string{}
	for _, match := range lineupURLRe.FindAllStringSubmatch(text, -1) {
		lineupURLs[match[1]] = match[2]
	}
	return BasicConfig{
		Mode:       parseVar(text, "mode"),
		Season:     parseVar(text, "season"),
		Channel:    parseVar(text, "channel"),
		LineupURLs: lineupURLs,
	}
}

func versionScore(version string) []int {
	parts := digitsRe.FindAllString(version, -1)
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		parsed, err := strconv.Atoi(part)
		if err != nil {
			continue
		}
		out = append(out, parsed)
	}
	return out
}

func isNewerVersion(a string, b string) bool {
	left := versionScore(a)
	right := versionScore(b)
	length := len(left)
	if len(right) > length {
		length = len(right)
	}
	for i := 0; i < length; i++ {
		l := 0
		if i < len(left) {
			l = left[i]
		}
		r := 0
		if i < len(right) {
			r = right[i]
		}
		if l != r {
			return l > r
		}
	}
	return false
}

type basicSnapshotFile struct {
	V       int         `json:"v"`
	SavedAt int64       `json:"savedAt"`
	Config  BasicConfig `json:"config"`
}

func parseBasicSnapshot(raw string, now int64) *BasicConfig {
	if raw == "" {
		return nil
	}
	var parsed struct {
		V       any             `json:"v"`
		SavedAt *float64        `json:"savedAt"`
		Config  json.RawMessage `json:"config"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil
	}
	version, ok := parsed.V.(float64)
	if !ok || version != 1 || parsed.SavedAt == nil {
		return nil
	}
	savedAt := *parsed.SavedAt
	if float64(now)-savedAt > float64(BasicStorageTTLMs) || savedAt-float64(now) > float64(clockSkewToleranceMs) {
		return nil
	}
	if isJSONNull(parsed.Config) {
		return nil
	}
	var config struct {
		Mode       any             `json:"mode"`
		Season     any             `json:"season"`
		Channel    any             `json:"channel"`
		LineupURLs json.RawMessage `json:"lineupUrls"`
	}
	if err := json.Unmarshal(parsed.Config, &config); err != nil {
		return nil
	}
	mode, ok := config.Mode.(string)
	if !ok || mode == "" {
		return nil
	}
	season, ok := config.Season.(string)
	if !ok {
		return nil
	}
	if isJSONNull(config.LineupURLs) {
		return nil
	}
	var rawLineups map[string]any
	if err := json.Unmarshal(config.LineupURLs, &rawLineups); err != nil {
		return nil
	}
	lineupURLs := map[string]string{}
	for key, value := range rawLineups {
		if text, ok := value.(string); ok {
			lineupURLs[key] = text
		}
	}
	channel, _ := config.Channel.(string)
	return &BasicConfig{
		Mode:       mode,
		Season:     season,
		Channel:    channel,
		LineupURLs: lineupURLs,
	}
}

var (
	basicMu       sync.Mutex
	basicCache    *BasicConfig
	basicInflight = newInflightGroup[BasicConfig]()
)

func LoadBasicConfig(ctx context.Context, force bool) (BasicConfig, error) {
	basicMu.Lock()
	cached := basicCache
	basicMu.Unlock()
	if cached != nil && !force {
		return *cached, nil
	}
	return basicInflight.do("", func() (BasicConfig, error) {
		if !force {
			if stored := parseBasicSnapshot(storageGet(BasicConfigStorageKey), nowMs()); stored != nil {
				basicMu.Lock()
				basicCache = stored
				basicMu.Unlock()
				return *stored, nil
			}
		}
		text, err := FetchText(ctx, BasicConfigURL, FetchOptions{})
		if err != nil {
			return BasicConfig{}, err
		}
		config := ParseBasicConfig(text)
		if config.Mode == "" {
			return BasicConfig{}, errors.New("基础配置里没有 mode")
		}
		basicMu.Lock()
		basicCache = &config
		basicMu.Unlock()
		if data, err := json.Marshal(basicSnapshotFile{V: 1, SavedAt: nowMs(), Config: config}); err == nil {
			storageSet(BasicConfigStorageKey, string(data))
		}
		return config, nil
	})
}

func loadVersionConfig(ctx context.Context) ([]VersionEntry, error) {
	raw, err := fetchJSONBody(ctx, VersionConfigURL, FetchOptions{})
	if err != nil {
		return nil, err
	}
	if !isJSONArray(raw) {
		return []VersionEntry{}, nil
	}
	var entries []VersionEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

type versionState struct {
	entry VersionEntry
	all   []VersionEntry
}

func latestVersionState(ctx context.Context, config BasicConfig) (versionState, error) {
	all, err := loadVersionConfig(ctx)
	if err != nil {
		return versionState{}, err
	}
	var entries []VersionEntry
	for _, entry := range all {
		if string(entry.Mode) == config.Mode {
			entries = append(entries, entry)
		}
	}
	if len(entries) == 0 {
		return versionState{}, fmt.Errorf("版本配置里没有 mode=%s 的条目", config.Mode)
	}
	newest := -1
	for index, entry := range entries {
		if string(entry.IsNewestVersion) == "1" {
			newest = index
			break
		}
	}
	if newest < 0 {
		newest = 0
		for index, entry := range entries {
			if isNewerVersion(string(entry.Version), string(entries[newest].Version)) {
				newest = index
			}
		}
	}
	return versionState{entry: entries[newest], all: all}, nil
}

func seasonRows(ctx context.Context, relative string) ([]map[string]any, error) {
	if relative == "" {
		return nil, nil
	}
	raw, err := fetchJSONBody(ctx, GtimgJSBase+relative, FetchOptions{})
	if err != nil {
		return nil, err
	}
	var payload struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, nil
	}
	if isJSONNull(payload.Data) {
		return nil, nil
	}
	var rows []map[string]any
	if isJSONArray(payload.Data) {
		var items []any
		if err := json.Unmarshal(payload.Data, &items); err != nil {
			return nil, nil
		}
		for _, item := range items {
			if row, ok := item.(map[string]any); ok {
				rows = append(rows, row)
			}
		}
		return rows, nil
	}
	var object map[string]any
	if err := json.Unmarshal(payload.Data, &object); err != nil {
		return nil, nil
	}
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if row, ok := object[key].(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func toEntryMap(rows []map[string]any) map[string]OfficialSeasonEntry {
	result := map[string]OfficialSeasonEntry{}
	for _, row := range rows {
		id, ok := row["id"]
		if !ok || id == nil {
			continue
		}
		name, _ := row["name"].(string)
		picture, _ := row["picture"].(string)
		icon, ok := row["icon"].(string)
		if !ok {
			icon = picture
		}
		entry := OfficialSeasonEntry{}
		for key, value := range row {
			entry[key] = value
		}
		entry["id"] = jsString(id)
		entry["name"] = name
		entry["picture"] = picture
		entry["icon"] = icon
		result[jsString(id)] = entry
	}
	return result
}

var (
	slimFieldsHeroes = []string{"price", "class", "species", "skillName", "skillDesc"}
	slimFieldsEquips = []string{"price", "type", "basicDesc", "desc", "synthesis1", "synthesis2"}
	slimFieldsTraits = []string{"level", "num", "numList", "checkId", "color", "prefix", "desc", "realDesc", "desc2"}
	slimFieldsHexes  = []string{"level", "desc"}
)

func toSlimMap(entries map[string]OfficialSeasonEntry, fields []string) map[string]OfficialSeasonEntry {
	out := map[string]OfficialSeasonEntry{}
	for key, entry := range entries {
		if entry == nil {
			continue
		}
		id := key
		if raw, ok := entry["id"]; ok && raw != nil {
			id = jsString(raw)
		}
		item := OfficialSeasonEntry{"id": id, "name": entry.Str("name")}
		picture := entry.Str("picture")
		if picture != "" {
			item["picture"] = picture
		}
		if icon := entry.Str("icon"); icon != "" && icon != picture {
			item["icon"] = icon
		}
		for _, field := range fields {
			value, ok := entry[field]
			if !ok || value == nil {
				continue
			}
			if text, isText := value.(string); isText && text == "" {
				continue
			}
			item[field] = value
		}
		out[key] = item
	}
	return out
}

type seasonSnapshotFile struct {
	V       int             `json:"v"`
	SavedAt int64           `json:"savedAt"`
	Season  *OfficialSeason `json:"season"`
}

func SerializeOfficialSeasonSnapshot(season *OfficialSeason, savedAt int64) string {
	if season == nil {
		return ""
	}
	slim := &OfficialSeason{
		Mode:            season.Mode,
		Season:          season.Season,
		Channel:         season.Channel,
		OfficialVersion: season.OfficialVersion,
		SeasonName:      season.SeasonName,
		SeasonStartAt:   season.SeasonStartAt,
		OldSeasonNames:  season.OldSeasonNames,
		Heroes:          toSlimMap(season.Heroes, slimFieldsHeroes),
		Equips:          toSlimMap(season.Equips, slimFieldsEquips),
		Traits:          toSlimMap(season.Traits, slimFieldsTraits),
		Hexes:           toSlimMap(season.Hexes, slimFieldsHexes),
	}
	data, err := json.Marshal(seasonSnapshotFile{V: 1, SavedAt: savedAt, Season: slim})
	if err != nil {
		return ""
	}
	return string(data)
}

func normalizeEntryMap(value any) map[string]OfficialSeasonEntry {
	raw, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	out := map[string]OfficialSeasonEntry{}
	for key, item := range raw {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		picture, _ := row["picture"].(string)
		entry := OfficialSeasonEntry{}
		for field, value := range row {
			entry[field] = value
		}
		id := key
		if rawID, ok := row["id"]; ok && rawID != nil {
			id = jsString(rawID)
		}
		entry["id"] = id
		name, _ := row["name"].(string)
		entry["name"] = name
		entry["picture"] = picture
		icon, _ := row["icon"].(string)
		if icon == "" {
			icon = picture
		}
		entry["icon"] = icon
		out[key] = entry
	}
	return out
}

func ParseOfficialSeasonSnapshot(raw string, now int64, ttlMs int64) *OfficialSeason {
	if raw == "" {
		return nil
	}
	var parsed struct {
		V       any             `json:"v"`
		SavedAt *float64        `json:"savedAt"`
		Season  json.RawMessage `json:"season"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil
	}
	version, ok := parsed.V.(float64)
	if !ok || version != 1 || parsed.SavedAt == nil {
		return nil
	}
	savedAt := *parsed.SavedAt
	if float64(now)-savedAt > float64(ttlMs) || savedAt-float64(now) > float64(clockSkewToleranceMs) {
		return nil
	}
	if isJSONNull(parsed.Season) {
		return nil
	}
	var anySeason any
	if err := json.Unmarshal(parsed.Season, &anySeason); err != nil {
		return nil
	}
	season, ok := anySeason.(map[string]any)
	if !ok {
		return nil
	}
	mode, okMode := season["mode"].(string)
	seasonCode, okSeason := season["season"].(string)
	channel, okChannel := season["channel"].(string)
	officialVersion, okVersion := season["officialVersion"].(string)
	seasonName, okName := season["seasonName"].(string)
	if !okMode || !okSeason || !okChannel || !okVersion || !okName {
		return nil
	}
	heroes := normalizeEntryMap(season["heroes"])
	equips := normalizeEntryMap(season["equips"])
	traits := normalizeEntryMap(season["traits"])
	hexes := normalizeEntryMap(season["hexes"])
	if heroes == nil || equips == nil || traits == nil || hexes == nil || len(heroes) == 0 {
		return nil
	}
	out := &OfficialSeason{
		Mode:            mode,
		Season:          seasonCode,
		Channel:         channel,
		OfficialVersion: officialVersion,
		SeasonName:      seasonName,
		Heroes:          heroes,
		Equips:          equips,
		Traits:          traits,
		Hexes:           hexes,
	}
	if start, ok := season["seasonStartAt"].(string); ok && start != "" {
		out.SeasonStartAt = start
	}
	if names, ok := season["oldSeasonNames"].([]any); ok {
		var old []string
		for _, item := range names {
			if text, ok := item.(string); ok {
				old = append(old, text)
			}
		}
		out.OldSeasonNames = old
	}
	return out
}

func persistSeasonSnapshot(season *OfficialSeason) {
	text := SerializeOfficialSeasonSnapshot(season, nowMs())
	if text == "" {
		return
	}
	storageSet(OfficialSeasonStorageKey, text)
}

var (
	seasonMu                sync.Mutex
	seasonCache             *OfficialSeason
	seasonCacheFull         bool
	seasonNetworkSeq        int
	appliedSeasonNetworkSeq int
	seasonInflight          = newInflightGroup[*OfficialSeason]()
)

func currentSeasonCache() *OfficialSeason {
	seasonMu.Lock()
	defer seasonMu.Unlock()
	return seasonCache
}

func setSeasonCache(season *OfficialSeason, full bool) {
	seasonMu.Lock()
	defer seasonMu.Unlock()
	seasonCache = season
	seasonCacheFull = full
}

func seasonIsFull() bool {
	seasonMu.Lock()
	defer seasonMu.Unlock()
	return seasonCacheFull
}

func applySeasonNetwork(seq int, season *OfficialSeason) *OfficialSeason {
	seasonMu.Lock()
	defer seasonMu.Unlock()
	if seq >= appliedSeasonNetworkSeq {
		appliedSeasonNetworkSeq = seq
		seasonCache = season
		seasonCacheFull = true
		persistSeasonSnapshot(season)
	}
	if seasonCache != nil {
		return seasonCache
	}
	return season
}

func startSeasonNetwork(ctx context.Context) (*OfficialSeason, error) {
	return seasonInflight.do("", func() (*OfficialSeason, error) {
		seasonMu.Lock()
		seasonNetworkSeq++
		seq := seasonNetworkSeq
		seasonMu.Unlock()
		config, err := LoadBasicConfig(ctx, false)
		if err != nil {
			return nil, err
		}
		state, err := latestVersionState(ctx, config)
		if err != nil {
			return nil, err
		}
		entry := state.entry
		urls := []string{entry.HeroURL, entry.EquipURL, entry.TraitURL, entry.HexURL}
		results := make([][]map[string]any, len(urls))
		failures := make([]error, len(urls))
		var waitGroup sync.WaitGroup
		for index := range urls {
			waitGroup.Add(1)
			go func(position int) {
				defer waitGroup.Done()
				results[position], failures[position] = seasonRows(ctx, urls[position])
			}(index)
		}
		waitGroup.Wait()
		for _, failure := range failures {
			if failure != nil {
				return nil, failure
			}
		}
		heroes := toEntryMap(results[0])
		equips := toEntryMap(results[1])
		traits := toEntryMap(results[2])
		hexes := toEntryMap(results[3])
		currentSeason := string(entry.Season)
		var startDates []string
		for _, item := range state.all {
			if string(item.Mode) != config.Mode || string(item.Season) != currentSeason {
				continue
			}
			date := headText(item.VersionStartTime, 10)
			if dateOnlyRe.MatchString(date) {
				startDates = append(startDates, date)
			}
		}
		sort.Strings(startDates)
		currentNames := map[string]bool{}
		for _, entries := range []map[string]OfficialSeasonEntry{heroes, equips, traits, hexes} {
			for _, row := range entries {
				if name := row.Name(); name != "" {
					currentNames[name] = true
				}
			}
		}
		var oldSeasonNames []string
		seenNames := map[string]bool{}
		for _, item := range state.all {
			if string(item.Season) == currentSeason {
				continue
			}
			name := strings.TrimSpace(item.NameText())
			if runeLength(name) < 2 || name == entry.NameText() || currentNames[name] || seenNames[name] {
				continue
			}
			seenNames[name] = true
			oldSeasonNames = append(oldSeasonNames, name)
		}
		seasonName := "当前赛季"
		if entry.Name != nil {
			seasonName = *entry.Name
		}
		season := &OfficialSeason{
			Mode:            config.Mode,
			Season:          config.Season,
			Channel:         config.Channel,
			OfficialVersion: string(entry.Version),
			SeasonName:      seasonName,
			OldSeasonNames:  oldSeasonNames,
			Heroes:          heroes,
			Equips:          equips,
			Traits:          traits,
			Hexes:           hexes,
		}
		if len(startDates) > 0 {
			season.SeasonStartAt = startDates[0]
		}
		return applySeasonNetwork(seq, season), nil
	})
}

func HydrateOfficialSeason() *OfficialSeason {
	if cached := currentSeasonCache(); cached != nil {
		return cached
	}
	stored := ParseOfficialSeasonSnapshot(storageGet(OfficialSeasonStorageKey), nowMs(), SeasonStorageTTLMs)
	seasonMu.Lock()
	if seasonCache == nil && stored != nil {
		seasonCache = stored
		seasonCacheFull = false
	}
	cached := seasonCache
	seasonMu.Unlock()
	return cached
}

func LoadOfficialSeason(ctx context.Context, force bool) (*OfficialSeason, error) {
	if force {
		return startSeasonNetwork(ctx)
	}
	if currentSeasonCache() == nil {
		HydrateOfficialSeason()
	}
	if cached := currentSeasonCache(); cached != nil {
		if !seasonIsFull() {
			go func() {
				_, _ = startSeasonNetwork(context.Background())
			}()
		}
		return cached, nil
	}
	return startSeasonNetwork(ctx)
}

func ResetOfficialSeasonCache() {
	seasonMu.Lock()
	seasonCache = nil
	seasonCacheFull = false
	appliedSeasonNetworkSeq = 0
	seasonNetworkSeq = 0
	seasonMu.Unlock()
	basicMu.Lock()
	basicCache = nil
	basicMu.Unlock()
	lineupMu.Lock()
	lineupCache = nil
	lineupMu.Unlock()
}

type LineupResult struct {
	Time  string           `json:"time,omitempty"`
	URL   string           `json:"url"`
	Items []OfficialLineup `json:"items"`
}

var (
	lineupMu       sync.Mutex
	lineupCache    *LineupResult
	lineupInflight = newInflightGroup[LineupResult]()
)

func rawText(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return ""
	}
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return ""
		}
		return text
	}
	return string(trimmed)
}

func parseDetail(raw json.RawMessage) OfficialLineupDetail {
	var out OfficialLineupDetail
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return out
	}
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return out
		}
		if strings.TrimSpace(text) == "" {
			return out
		}
		var inner OfficialLineupDetail
		if err := json.Unmarshal([]byte(text), &inner); err != nil {
			return OfficialLineupDetail{}
		}
		return inner
	}
	if trimmed[0] == '{' {
		var inner OfficialLineupDetail
		if err := json.Unmarshal(trimmed, &inner); err != nil {
			return OfficialLineupDetail{}
		}
		return inner
	}
	return out
}

func LoadOfficialLineups(ctx context.Context) (LineupResult, error) {
	lineupMu.Lock()
	cached := lineupCache
	lineupMu.Unlock()
	if cached != nil {
		return *cached, nil
	}
	return lineupInflight.do("", func() (LineupResult, error) {
		config, err := LoadBasicConfig(ctx, false)
		if err != nil {
			return LineupResult{}, err
		}
		key := "Mode" + config.Mode + "_" + config.Season
		template, ok := config.LineupURLs[key]
		if !ok || template == "" {
			return LineupResult{}, fmt.Errorf("basicConfig 里找不到 %s 的阵容地址", key)
		}
		link := strings.ReplaceAll(template, "${channel}", config.Channel)
		raw, err := fetchJSONBody(ctx, link, FetchOptions{})
		if err != nil {
			return LineupResult{}, err
		}
		var payload struct {
			LineupList []map[string]json.RawMessage `json:"lineup_list"`
			Time       string                       `json:"time"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			return LineupResult{}, err
		}
		items := make([]OfficialLineup, 0, len(payload.LineupList))
		for _, entry := range payload.LineupList {
			detail := parseDetail(entry["detail"])
			id := rawText(entry["id"])
			name := detail.LineName
			if name == "" {
				if rawName, ok := entry["name"]; ok {
					name = rawText(rawName)
				}
			}
			if name == "" {
				name = "阵容 " + id
			}
			lineup := OfficialLineup{
				ID:        FlexID(id),
				Name:      name,
				ShareCode: detail.ShareCode,
				Detail:    detail,
			}
			if value, ok := entry["author"]; ok {
				lineup.Author = rawText(value)
			}
			if value, ok := entry["rel_time"]; ok {
				lineup.RelTime = rawText(value)
			}
			if value, ok := entry["mode_type"]; ok {
				lineup.ModeType = rawText(value)
			}
			if value, ok := entry["channel"]; ok {
				lineup.Channel = rawText(value)
			}
			if value, ok := entry["like"]; ok {
				var like RawValue
				if err := json.Unmarshal(value, &like); err == nil {
					lineup.Like = like
				}
			}
			items = append(items, lineup)
		}
		result := LineupResult{Time: payload.Time, URL: link, Items: items}
		lineupMu.Lock()
		lineupCache = &result
		lineupMu.Unlock()
		return result, nil
	})
}

func OfficialHeroID(heroID any) string {
	return officialHeroID(heroID)
}

type SeasonKind string

const (
	SeasonKindHero  SeasonKind = "hero"
	SeasonKindEquip SeasonKind = "equip"
	SeasonKindTrait SeasonKind = "trait"
	SeasonKindHex   SeasonKind = "hex"
)

func SeasonEntry(season *OfficialSeason, kind SeasonKind, id any) OfficialSeasonEntry {
	if season == nil {
		return nil
	}
	var entries map[string]OfficialSeasonEntry
	switch kind {
	case SeasonKindHero:
		entries = season.Heroes
	case SeasonKindEquip:
		entries = season.Equips
	case SeasonKindTrait:
		entries = season.Traits
	default:
		entries = season.Hexes
	}
	return entries[jsString(id)]
}

func NewsSign(timestamp int64) string {
	sum := md5.Sum([]byte("JK_gwJK_gw283" + strconv.FormatInt(timestamp, 10)))
	return hex.EncodeToString(sum[:])
}

var (
	htmlScriptRe    = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	htmlStyleRe     = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	htmlBrRe        = regexp.MustCompile(`(?i)<br\s*/?>`)
	htmlBlockEndRe  = regexp.MustCompile(`(?i)</(p|div|li|h[1-6]|tr|section|blockquote)>`)
	htmlListStartRe = regexp.MustCompile(`(?i)<(li|tr)[^>]*>`)
	htmlTagRe       = regexp.MustCompile(`<[^>]+>`)
	htmlEntityRuns  = []struct {
		re    *regexp.Regexp
		value string
	}{
		{regexp.MustCompile(`(?i)&nbsp;`), " "},
		{regexp.MustCompile(`(?i)&lt;`), "<"},
		{regexp.MustCompile(`(?i)&gt;`), ">"},
		{regexp.MustCompile(`(?i)&quot;`), "\""},
		{regexp.MustCompile(`(?i)&#39;|&apos;`), "'"},
		{regexp.MustCompile(`(?i)&ldquo;`), "“"},
		{regexp.MustCompile(`(?i)&rdquo;`), "”"},
		{regexp.MustCompile(`(?i)&lsquo;`), "‘"},
		{regexp.MustCompile(`(?i)&rsquo;`), "’"},
		{regexp.MustCompile(`(?i)&hellip;`), "…"},
		{regexp.MustCompile(`(?i)&mdash;`), "—"},
		{regexp.MustCompile(`(?i)&ndash;`), "–"},
		{regexp.MustCompile(`(?i)&middot;`), "·"},
		{regexp.MustCompile(`(?i)&bull;`), "•"},
		{regexp.MustCompile(`&rArr;`), "⇒"},
		{regexp.MustCompile(`&rarr;`), "→"},
		{regexp.MustCompile(`&lArr;`), "⇐"},
		{regexp.MustCompile(`&hArr;`), "⇔"},
		{regexp.MustCompile(`(?i)&times;`), "×"},
		{regexp.MustCompile(`(?i)&divide;`), "÷"},
		{regexp.MustCompile(`(?i)&plusmn;`), "±"},
		{regexp.MustCompile(`(?i)&deg;`), "°"},
		{regexp.MustCompile(`(?i)&le;`), "≤"},
		{regexp.MustCompile(`(?i)&ge;`), "≥"},
		{regexp.MustCompile(`(?i)&ne;`), "≠"},
		{regexp.MustCompile(`(?i)&copy;`), "©"},
		{regexp.MustCompile(`(?i)&reg;`), "®"},
		{regexp.MustCompile(`(?i)&trade;`), "™"},
		{regexp.MustCompile(`(?i)&amp;`), "&"},
	}
	htmlDecimalRe     = regexp.MustCompile(`&#(\d+);`)
	htmlHexEntityRe   = regexp.MustCompile(`(?i)&#x([0-9a-f]+);`)
	htmlLineBreakRe   = regexp.MustCompile(`\r?\n`)
	htmlInlineSpaceRe = regexp.MustCompile("[ \t\u3000]+")
	htmlBlankRunRe    = regexp.MustCompile(`\n{3,}`)
)

func HTMLToText(raw string) string {
	if raw == "" {
		return ""
	}
	text := htmlScriptRe.ReplaceAllString(raw, "")
	text = htmlStyleRe.ReplaceAllString(text, "")
	text = htmlBrRe.ReplaceAllString(text, "\n")
	text = htmlBlockEndRe.ReplaceAllString(text, "\n")
	text = htmlListStartRe.ReplaceAllString(text, "\n")
	text = htmlTagRe.ReplaceAllString(text, "")
	for _, entity := range htmlEntityRuns {
		text = entity.re.ReplaceAllString(text, entity.value)
	}
	text = htmlDecimalRe.ReplaceAllStringFunc(text, func(match string) string {
		code := strings.TrimSuffix(strings.TrimPrefix(match, "&#"), ";")
		value, err := strconv.Atoi(code)
		if err != nil {
			return match
		}
		return string(rune(value))
	})
	text = htmlHexEntityRe.ReplaceAllStringFunc(text, func(match string) string {
		code := strings.TrimSuffix(strings.TrimPrefix(match, "&#x"), ";")
		value, err := strconv.ParseInt(code, 16, 32)
		if err != nil {
			return match
		}
		return string(rune(value))
	})
	lines := htmlLineBreakRe.Split(text, -1)
	for index, line := range lines {
		lines[index] = strings.TrimSpace(htmlInlineSpaceRe.ReplaceAllString(line, " "))
	}
	text = strings.Join(lines, "\n")
	text = htmlBlankRunRe.ReplaceAllString(text, "\n\n")
	return strings.TrimSpace(text)
}

func FetchOfficialNews(ctx context.Context, start int, limit int) (OfficialNewsResult, error) {
	link := fmt.Sprintf("%s?serviceId=283&source=JK_gw&tagids=116054&typeids=1,2&logic=and&start=%d&limit=%d", NewsListURL, start, limit)
	raw, err := fetchJSONBody(ctx, link, FetchOptions{Headers: map[string]string{"Referer": "https://jcc.qq.com/"}})
	if err != nil {
		return OfficialNewsResult{}, err
	}
	var payload struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return OfficialNewsResult{}, err
	}
	var data struct {
		Total json.RawMessage `json:"total"`
		Items json.RawMessage `json:"items"`
	}
	if !isJSONNull(payload.Data) {
		_ = json.Unmarshal(payload.Data, &data)
	}
	result := OfficialNewsResult{Start: start, Limit: limit, Items: []OfficialNewsItem{}}
	if !isJSONNull(data.Total) {
		var total float64
		if err := json.Unmarshal(data.Total, &total); err == nil {
			result.Total = &total
		}
	}
	if isJSONArray(data.Items) {
		var rows []map[string]any
		if err := json.Unmarshal(data.Items, &rows); err == nil {
			for _, row := range rows {
				result.Items = append(result.Items, OfficialNewsItem{
					ID:          textOf(row["iDocID"]),
					Title:       textOf(row["sTitle"]),
					Author:      textOf(row["sAuthor"]),
					Created:     textOf(row["sCreated"]),
					PublishTime: textOf(row["sIdxTime"]),
				})
			}
		}
	}
	return result, nil
}

func FetchOfficialNewsDetail(ctx context.Context, docID string) (OfficialNewsDetail, error) {
	timestamp := time.Now().Unix()
	sign := NewsSign(timestamp)
	link := fmt.Sprintf("%s?sign=%s&ibiz=283&source=JK_gw&subBiz=0&t=%d&id=%s&detailFlag=1", NewsDetailURL, sign, timestamp, encodeURIComponent(docID))
	raw, err := fetchJSONBody(ctx, link, FetchOptions{Headers: map[string]string{
		"Referer": "https://jcc.qq.com/",
		"Origin":  "https://jcc.qq.com",
	}})
	if err != nil {
		return OfficialNewsDetail{}, err
	}
	var payload struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return OfficialNewsDetail{}, errors.New("公告不存在或已下线")
	}
	entry := payload.Data
	if isJSONArray(entry) {
		var items []json.RawMessage
		if err := json.Unmarshal(entry, &items); err == nil && len(items) > 0 {
			entry = items[0]
		} else {
			entry = nil
		}
	}
	if isJSONNull(entry) {
		return OfficialNewsDetail{}, errors.New("公告不存在或已下线")
	}
	var record map[string]any
	if err := json.Unmarshal(entry, &record); err != nil {
		return OfficialNewsDetail{}, errors.New("公告不存在或已下线")
	}
	html := textOf(record["sContent"])
	return OfficialNewsDetail{
		ID:          docID,
		Title:       textOf(record["sTitle"]),
		Author:      textOf(record["sAuthor"]),
		Created:     textOf(record["sCreated"]),
		PublishTime: textOf(record["sIdxTime"]),
		HTML:        html,
		Text:        HTMLToText(html),
	}, nil
}
