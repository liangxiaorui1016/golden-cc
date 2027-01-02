package data

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DatajAPI     = "https://www.dataj.cc/api/web"
	DatajSite    = "https://www.dataj.cc"
	DefaultSetID = 19
)

const (
	versionTTL   = 5 * time.Minute
	compCacheTTL = 4 * time.Minute
	statsTTL     = 5 * time.Minute
)

type param struct {
	Key   string
	Value string
}

func encodeURIComponent(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}

func buildURL(path string, params []param) string {
	if len(params) == 0 {
		return DatajAPI + path
	}
	parts := make([]string, 0, len(params))
	for _, item := range params {
		parts = append(parts, encodeURIComponent(item.Key)+"="+encodeURIComponent(item.Value))
	}
	return DatajAPI + path + "?" + strings.Join(parts, "&")
}

type envelope struct {
	Code    Number          `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func envelopeError(prefix string, payload envelope) error {
	codeText := "?"
	if payload.Code.Valid {
		codeText = jsNumberString(payload.Code.Value)
	}
	message := ""
	if payload.Message != "" {
		message = "：" + payload.Message
	}
	return fmt.Errorf("%s code=%s%s", prefix, codeText, message)
}

func isJSONNull(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || string(trimmed) == "null"
}

func isJSONArray(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && trimmed[0] == '['
}

func getRaw(ctx context.Context, path string, params []param) (json.RawMessage, error) {
	var payload envelope
	if err := FetchJSON(ctx, buildURL(path, params), FetchOptions{}, &payload); err != nil {
		return nil, err
	}
	if !payload.Code.Valid || payload.Code.Value != 200 {
		return nil, envelopeError("服务错误", payload)
	}
	return payload.Data, nil
}

func getData[T any](ctx context.Context, path string, params []param) (T, error) {
	var out T
	raw, err := getRaw(ctx, path, params)
	if err != nil {
		return out, err
	}
	if isJSONNull(raw) {
		return out, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	return out, nil
}

type cacheEntry[T any] struct {
	at    time.Time
	value T
}

type orderCache[T any] struct {
	mu      sync.Mutex
	entries map[string]cacheEntry[T]
	order   []string
	ttl     time.Duration
	max     int
	now     func() time.Time
}

func newOrderCache[T any](ttl time.Duration, max int) *orderCache[T] {
	return &orderCache[T]{entries: map[string]cacheEntry[T]{}, ttl: ttl, max: max, now: time.Now}
}

func (c *orderCache[T]) get(key string) (T, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	hit, ok := c.entries[key]
	if !ok {
		var zero T
		return zero, false
	}
	if c.now().Sub(hit.at) >= c.ttl {
		var zero T
		return zero, false
	}
	return hit.value, true
}

func (c *orderCache[T]) set(key string, value T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[key]; !ok {
		c.order = append(c.order, key)
	}
	c.entries[key] = cacheEntry[T]{at: c.now(), value: value}
	for c.max > 0 && len(c.order) > c.max {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, oldest)
	}
}

func (c *orderCache[T]) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = map[string]cacheEntry[T]{}
	c.order = nil
}

type pending[T any] struct {
	done  chan struct{}
	value T
	err   error
}

func (p *pending[T]) wait() (T, error) {
	<-p.done
	return p.value, p.err
}

type inflightGroup[T any] struct {
	mu    sync.Mutex
	calls map[string]*pending[T]
}

func newInflightGroup[T any]() *inflightGroup[T] {
	return &inflightGroup[T]{calls: map[string]*pending[T]{}}
}

func (g *inflightGroup[T]) do(key string, fn func() (T, error)) (T, error) {
	g.mu.Lock()
	if running, ok := g.calls[key]; ok {
		g.mu.Unlock()
		return running.wait()
	}
	call := &pending[T]{done: make(chan struct{})}
	g.calls[key] = call
	g.mu.Unlock()
	call.value, call.err = fn()
	g.mu.Lock()
	if g.calls[key] == call {
		delete(g.calls, key)
	}
	g.mu.Unlock()
	close(call.done)
	return call.value, call.err
}

type versionCacheEntry struct {
	setID       int
	gameVersion string
	at          time.Time
}

var (
	versionMu       sync.Mutex
	versionCache    *versionCacheEntry
	versionInflight = newInflightGroup[string]()
)

func ResolveVersion(ctx context.Context, setId int) (string, error) {
	versionMu.Lock()
	if versionCache != nil && versionCache.setID == setId && time.Since(versionCache.at) < versionTTL {
		cached := versionCache.gameVersion
		versionMu.Unlock()
		return cached, nil
	}
	versionMu.Unlock()
	return versionInflight.do("", func() (string, error) {
		versions, err := getData[[]GameVersion](ctx, "/gamedata/gameVersion", []param{{Key: "setId", Value: strconv.Itoa(setId)}})
		if err != nil {
			return "", err
		}
		if len(versions) == 0 {
			return "", fmt.Errorf("没有 setId=%d 的版本信息", setId)
		}
		newest := versions[0]
		for _, version := range versions {
			if version.StartTime > newest.StartTime {
				newest = version
			}
		}
		gameVersion := newest.GameVersion.String()
		versionMu.Lock()
		versionCache = &versionCacheEntry{setID: setId, gameVersion: gameVersion, at: time.Now()}
		versionMu.Unlock()
		return gameVersion, nil
	})
}

type CompRankResult struct {
	SetID       int           `json:"setId"`
	GameVersion string        `json:"gameVersion"`
	Comps       []CompSummary `json:"comps"`
}

const CompMinSamples = 10

func CompShortSamples(count Number) bool {
	if !count.Valid {
		return false
	}
	return count.Value < CompMinSamples
}

func CompShortCount(count *float64) bool {
	if count == nil {
		return false
	}
	return *count < CompMinSamples
}

func CompEnoughSamples(comp CompSummary) bool {
	return !CompShortSamples(comp.SampleCount)
}

func CompVisible(comps []CompSummary) []CompSummary {
	out := make([]CompSummary, 0, len(comps))
	for _, comp := range comps {
		if CompEnoughSamples(comp) {
			out = append(out, comp)
		}
	}
	return out
}

var (
	rankCache    = newOrderCache[CompRankResult](compCacheTTL, 20)
	rankInflight = newInflightGroup[CompRankResult]()
)

func FetchCompRank(ctx context.Context, setId int, force bool) (CompRankResult, error) {
	gameVersion, err := ResolveVersion(ctx, setId)
	if err != nil {
		return CompRankResult{}, err
	}
	key := fmt.Sprintf("%d:%s", setId, gameVersion)
	if !force {
		if hit, ok := rankCache.get(key); ok {
			return hit, nil
		}
	}
	return rankInflight.do(key, func() (CompRankResult, error) {
		comps, err := getData[[]CompSummary](ctx, "/comp/rank", []param{
			{Key: "setId", Value: strconv.Itoa(setId)},
			{Key: "gameVersion", Value: gameVersion},
		})
		if err != nil {
			return CompRankResult{}, err
		}
		if comps == nil {
			comps = []CompSummary{}
		}
		result := CompRankResult{SetID: setId, GameVersion: gameVersion, Comps: comps}
		rankCache.set(key, result)
		return result, nil
	})
}

var (
	detailCache    = newOrderCache[CompDetail](compCacheTTL, 60)
	detailInflight = newInflightGroup[CompDetail]()
)

func ResetCompDetailCache() {
	detailCache = newOrderCache[CompDetail](compCacheTTL, 60)
	detailInflight = newInflightGroup[CompDetail]()
}

func FetchCompDetail(ctx context.Context, compID string, gameVersion string, setId int, force bool) (CompDetail, error) {
	key := fmt.Sprintf("%d:%s:%s", setId, gameVersion, compID)
	if !force {
		if hit, ok := detailCache.get(key); ok {
			return hit, nil
		}
	}
	return detailInflight.do(key, func() (CompDetail, error) {
		raw, err := getRaw(ctx, "/comp/"+encodeURIComponent(compID), []param{
			{Key: "setId", Value: strconv.Itoa(setId)},
			{Key: "gameVersion", Value: gameVersion},
		})
		if err != nil {
			return CompDetail{}, err
		}
		if isJSONNull(raw) {
			return CompDetail{}, fmt.Errorf("未找到阵容 id=%s", compID)
		}
		var comp CompDetail
		if err := json.Unmarshal(raw, &comp); err != nil {
			return CompDetail{}, err
		}
		detailCache.set(key, comp)
		return comp, nil
	})
}

var pieceCache = newOrderCache[any](compCacheTTL, 200)

func fetchCompPiece[T any](
	ctx context.Context,
	group *inflightGroup[T],
	compID string,
	piece PieceKind,
	gameVersion string,
	setId int,
	force bool,
	empty func() T,
) (T, error) {
	var zero T
	key := fmt.Sprintf("%s:%d:%s:%s", piece, setId, gameVersion, compID)
	if !force {
		if hit, ok := pieceCache.get(key); ok {
			if typed, ok := hit.(T); ok {
				return typed, nil
			}
		}
	}
	return group.do(key, func() (T, error) {
		params := []param{}
		if piece != PieceTrend {
			params = []param{
				{Key: "setId", Value: strconv.Itoa(setId)},
				{Key: "gameVersion", Value: gameVersion},
			}
		}
		raw, err := getRaw(ctx, "/comp/"+encodeURIComponent(compID)+"/"+string(piece), params)
		if err != nil {
			return zero, err
		}
		var value T
		switch {
		case isJSONNull(raw):
			value = empty()
		case piece == PieceBattleBuilds && !isJSONArray(raw):
			value = empty()
		default:
			if err := json.Unmarshal(raw, &value); err != nil {
				return zero, err
			}
		}
		pieceCache.set(key, value)
		return value, nil
	})
}

var (
	compHeroesInflight       = newInflightGroup[CompHeroesPiece]()
	compHexesInflight        = newInflightGroup[CompHexesPiece]()
	compEquipsInflight       = newInflightGroup[CompEquipsPiece]()
	compBattleBuildsInflight = newInflightGroup[[]BattleBuildGroup]()
	compTrendInflight        = newInflightGroup[CompTrendPiece]()
)

func FetchCompHeroes(ctx context.Context, compID string, gameVersion string, force bool) (CompHeroesPiece, error) {
	return fetchCompPiece(ctx, compHeroesInflight, compID, PieceHeroes, gameVersion, DefaultSetID, force, func() CompHeroesPiece {
		return CompHeroesPiece{Heroes: []CompHeroStat{}}
	})
}

func FetchCompHexes(ctx context.Context, compID string, gameVersion string, force bool) (CompHexesPiece, error) {
	return fetchCompPiece(ctx, compHexesInflight, compID, PieceHexes, gameVersion, DefaultSetID, force, func() CompHexesPiece {
		return CompHexesPiece{Hexes: []CompHexStat{}}
	})
}

func FetchCompEquips(ctx context.Context, compID string, gameVersion string, force bool) (CompEquipsPiece, error) {
	return fetchCompPiece(ctx, compEquipsInflight, compID, PieceEquips, gameVersion, DefaultSetID, force, func() CompEquipsPiece {
		return CompEquipsPiece{Equips: []CompEquipStat{}}
	})
}

func FetchCompBattleBuilds(ctx context.Context, compID string, gameVersion string, force bool) ([]BattleBuildGroup, error) {
	return fetchCompPiece(ctx, compBattleBuildsInflight, compID, PieceBattleBuilds, gameVersion, DefaultSetID, force, func() []BattleBuildGroup {
		return []BattleBuildGroup{}
	})
}

func FetchCompTrend(ctx context.Context, compID string, force bool) (CompTrendPiece, error) {
	return fetchCompPiece(ctx, compTrendInflight, compID, PieceTrend, "", DefaultSetID, force, func() CompTrendPiece {
		return CompTrendPiece{Trend: []TrendPoint{}}
	})
}

var rscChunkRe = regexp.MustCompile(`self\.__next_f\.push\((\[` + `[` + wsClass + `]*(?s:.*?)\])\)</script>`)

func isJSSpace(ch byte) bool {
	switch ch {
	case ' ', '\t', '\n', '\r', '\f', '\v':
		return true
	}
	return false
}

func scanJSONValue(text string, start int) int {
	depth := 0
	inString := false
	escaped := false
	began := false
	for i := start; i < len(text); i++ {
		ch := text[i]
		if inString {
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
			began = true
			continue
		}
		if ch == '[' || ch == '{' {
			depth++
			began = true
			continue
		}
		if ch == ']' || ch == '}' {
			depth--
			if began && depth == 0 {
				return i
			}
			continue
		}
		if !began {
			return -1
		}
	}
	return -1
}

func ExtractInitialRows(html string) ([]json.RawMessage, error) {
	var chunks []string
	for _, match := range rscChunkRe.FindAllStringSubmatch(html, -1) {
		var arr []any
		if err := json.Unmarshal([]byte(match[1]), &arr); err != nil {
			continue
		}
		if len(arr) < 2 {
			continue
		}
		if text, ok := arr[1].(string); ok {
			chunks = append(chunks, text)
		}
	}
	joined := strings.Join(chunks, "")
	marker := `"initialRows"`
	index := strings.Index(joined, marker)
	if index < 0 {
		return nil, errors.New("页面响应里没有 initialRows，页面结构可能已变")
	}
	colon := strings.Index(joined[index:], ":")
	if colon < 0 {
		return nil, errors.New("initialRows 缺少冒号")
	}
	pos := index + colon + 1
	for pos < len(joined) && isJSSpace(joined[pos]) {
		pos++
	}
	end := scanJSONValue(joined, pos)
	if end < 0 {
		return nil, errors.New("initialRows 解析失败：括号不匹配")
	}
	slice := joined[pos : end+1]
	if !strings.HasPrefix(slice, "[") {
		return nil, errors.New("initialRows 解析失败：initialRows 不是数组")
	}
	var rows []json.RawMessage
	if err := json.Unmarshal([]byte(slice), &rows); err != nil {
		return nil, fmt.Errorf("initialRows 解析失败：%s", err)
	}
	return rows, nil
}

var statsPaths = map[StatsKind]string{
	StatsHero:  "hero",
	StatsEquip: "equip",
	StatsHex:   "hex",
	StatsTrait: "trait",
}

var statsWeightedFields = []string{"avgPlacement", "top4Rate", "topRate"}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

type StatsRow interface {
	MetricsRef() *RowMetrics
	EntityID() FlexID
	RowName() string
}

func (r *HeroStatsRow) MetricsRef() *RowMetrics {
	return &r.RowMetrics
}

func (r *HeroStatsRow) EntityID() FlexID {
	return r.HeroID
}

func (r *HeroStatsRow) RowName() string {
	return r.Name
}

func (r *EquipStatsRow) MetricsRef() *RowMetrics {
	return &r.RowMetrics
}

func (r *EquipStatsRow) EntityID() FlexID {
	return r.EquipID
}

func (r *EquipStatsRow) RowName() string {
	return r.Name
}

func (r *HexStatsRow) MetricsRef() *RowMetrics {
	return &r.RowMetrics
}

func (r *HexStatsRow) EntityID() FlexID {
	return r.HexID
}

func (r *HexStatsRow) RowName() string {
	return r.Name
}

func (r *TraitStatsRow) MetricsRef() *RowMetrics {
	return &r.RowMetrics
}

func (r *TraitStatsRow) EntityID() FlexID {
	return r.TraitID
}

func (r *TraitStatsRow) RowName() string {
	return r.Name
}

type traitTierCarrier interface {
	setTiers(tiers []TraitTierStatsRow)
	setTraitTierID(id FlexID)
	tierStat() TraitTierStatsRow
}

func (r *TraitStatsRow) setTiers(tiers []TraitTierStatsRow) {
	r.Tiers = tiers
}

func (r *TraitStatsRow) setTraitTierID(id FlexID) {
	r.TraitTierID = id
}

func (r *TraitStatsRow) tierStat() TraitTierStatsRow {
	return TraitTierStatsRow{
		TraitTierID:  r.TraitTierID,
		SampleCount:  r.SampleCount,
		PlayRate:     r.PlayRate,
		AvgPlacement: r.AvgPlacement,
		Top4Rate:     r.Top4Rate,
		TopRate:      r.TopRate,
	}
}

func metricOf(record *RowMetrics, field string) (float64, bool) {
	var value Number
	switch field {
	case "avgPlacement":
		value = record.AvgPlacement
	case "top4Rate":
		value = record.Top4Rate
	case "topRate":
		value = record.TopRate
	default:
		return 0, false
	}
	if !value.Valid {
		return 0, false
	}
	return value.Value, true
}

func setMetric(record *RowMetrics, field string, value Number) {
	switch field {
	case "sampleCount":
		record.SampleCount = value
	case "playRate":
		record.PlayRate = value
	case "avgPlacement":
		record.AvgPlacement = value
	case "top4Rate":
		record.Top4Rate = value
	case "topRate":
		record.TopRate = value
	}
}

func rowSamples(row StatsRow) float64 {
	value := row.MetricsRef().SampleCount
	if !value.Valid {
		return 0
	}
	return value.Value
}

func statsGroupKey(row StatsRow) string {
	if id := strings.TrimSpace(string(row.EntityID())); id != "" {
		return "id:" + id
	}
	if name := strings.TrimSpace(row.RowName()); name != "" {
		return "name:" + name
	}
	return ""
}

func mergedMetrics(records []*RowMetrics) RowMetrics {
	samples := 0.0
	sampleSeen := false
	playRate := 0.0
	playSeen := false
	totals := map[string]float64{}
	weights := map[string]float64{}
	for _, record := range records {
		count := record.SampleCount
		if count.Valid {
			samples += count.Value
			sampleSeen = true
		}
		if record.PlayRate.Valid {
			playRate += record.PlayRate.Value
			playSeen = true
		}
		if !count.Valid || count.Value <= 0 {
			continue
		}
		for _, field := range statsWeightedFields {
			metric, ok := metricOf(record, field)
			if !ok {
				continue
			}
			totals[field] += metric * count.Value
			weights[field] += count.Value
		}
	}
	out := RowMetrics{}
	if sampleSeen {
		out.SampleCount = Num(samples)
	}
	if playSeen {
		out.PlayRate = Num(round2(playRate))
	}
	for _, field := range statsWeightedFields {
		if weight := weights[field]; weight > 0 {
			setMetric(&out, field, Num(round2(totals[field]/weight)))
			continue
		}
		var fallback Number
		for _, record := range records {
			if metric, ok := metricOf(record, field); ok {
				fallback = Num(metric)
				break
			}
		}
		setMetric(&out, field, fallback)
	}
	return out
}

func applyMetrics(row StatsRow, metrics RowMetrics) {
	target := row.MetricsRef()
	target.SampleCount = metrics.SampleCount
	target.PlayRate = metrics.PlayRate
	target.AvgPlacement = metrics.AvgPlacement
	target.Top4Rate = metrics.Top4Rate
	target.TopRate = metrics.TopRate
}

func NormalizeStatsRows[T any, P interface {
	*T
	StatsRow
}](kind StatsKind, rows []T) []T {
	type group struct {
		key  string
		rows []T
	}
	var ordered []*group
	index := map[string]*group{}
	for i := range rows {
		key := statsGroupKey(P(&rows[i]))
		if key == "" {
			ordered = append(ordered, &group{rows: []T{rows[i]}})
			continue
		}
		if existing, ok := index[key]; ok {
			existing.rows = append(existing.rows, rows[i])
			continue
		}
		created := &group{key: key, rows: []T{rows[i]}}
		index[key] = created
		ordered = append(ordered, created)
	}
	out := make([]T, 0, len(ordered))
	for _, item := range ordered {
		baseIndex := 0
		for i := range item.rows {
			if rowSamples(P(&item.rows[i])) > rowSamples(P(&item.rows[baseIndex])) {
				baseIndex = i
			}
		}
		merged := item.rows[baseIndex]
		if len(item.rows) > 1 {
			records := make([]*RowMetrics, 0, len(item.rows))
			for i := range item.rows {
				records = append(records, P(&item.rows[i]).MetricsRef())
			}
			applyMetrics(P(&merged), mergedMetrics(records))
		}
		if kind == StatsTrait {
			if carrier, ok := any(P(&merged)).(traitTierCarrier); ok {
				tiers := make([]TraitTierStatsRow, 0, len(item.rows))
				for i := range item.rows {
					if row, ok := any(P(&item.rows[i])).(traitTierCarrier); ok {
						tiers = append(tiers, row.tierStat())
					}
				}
				sort.SliceStable(tiers, func(i, j int) bool {
					left := -1.0
					if tiers[i].SampleCount.Valid {
						left = tiers[i].SampleCount.Value
					}
					right := -1.0
					if tiers[j].SampleCount.Valid {
						right = tiers[j].SampleCount.Value
					}
					if left != right {
						return left > right
					}
					return string(tiers[i].TraitTierID) < string(tiers[j].TraitTierID)
				})
				carrier.setTiers(tiers)
				if len(tiers) > 0 {
					carrier.setTraitTierID(tiers[0].TraitTierID)
				}
			}
		}
		out = append(out, merged)
	}
	return out
}

func StatsEntityID(kind StatsKind, row StatsRow) string {
	return string(row.EntityID())
}

func StatsRowKey(kind StatsKind, row StatsRow) string {
	return string(kind) + "-" + StatsEntityID(kind, row)
}

var statsCache = newOrderCache[any](statsTTL, 0)

func decodeRows[T any](raw []json.RawMessage) ([]T, error) {
	rows := make([]T, 0, len(raw))
	for _, item := range raw {
		var row T
		if err := json.Unmarshal(item, &row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func normalizeStatsByKind(kind StatsKind, rawRows []json.RawMessage) (any, error) {
	switch kind {
	case StatsHero:
		rows, err := decodeRows[HeroStatsRow](rawRows)
		if err != nil {
			return nil, err
		}
		return NormalizeStatsRows[HeroStatsRow, *HeroStatsRow](kind, rows), nil
	case StatsEquip:
		rows, err := decodeRows[EquipStatsRow](rawRows)
		if err != nil {
			return nil, err
		}
		return NormalizeStatsRows[EquipStatsRow, *EquipStatsRow](kind, rows), nil
	case StatsHex:
		rows, err := decodeRows[HexStatsRow](rawRows)
		if err != nil {
			return nil, err
		}
		return NormalizeStatsRows[HexStatsRow, *HexStatsRow](kind, rows), nil
	case StatsTrait:
		rows, err := decodeRows[TraitStatsRow](rawRows)
		if err != nil {
			return nil, err
		}
		return NormalizeStatsRows[TraitStatsRow, *TraitStatsRow](kind, rows), nil
	default:
		return nil, fmt.Errorf("未知统计类型：%s", kind)
	}
}

func FetchStats(ctx context.Context, kind StatsKind, setId int) (any, error) {
	gameVersion, err := ResolveVersion(ctx, setId)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%s:%d:%s", kind, setId, gameVersion)
	if hit, ok := statsCache.get(key); ok {
		return hit, nil
	}
	link := fmt.Sprintf("%s/%s?setId=%d&gameVersion=%s", DatajSite, statsPaths[kind], setId, encodeURIComponent(gameVersion))
	html, err := FetchText(ctx, link, FetchOptions{Headers: map[string]string{"Accept": "text/html"}})
	if err != nil {
		return nil, err
	}
	rawRows, err := ExtractInitialRows(html)
	if err != nil {
		return nil, err
	}
	rows, err := normalizeStatsByKind(kind, rawRows)
	if err != nil {
		return nil, err
	}
	statsCache.set(key, rows)
	return rows, nil
}

func FetchHeroStats(ctx context.Context, setId int) ([]HeroStatsRow, error) {
	value, err := FetchStats(ctx, StatsHero, setId)
	if err != nil {
		return nil, err
	}
	rows, _ := value.([]HeroStatsRow)
	return rows, nil
}

func FetchEquipStats(ctx context.Context, setId int) ([]EquipStatsRow, error) {
	value, err := FetchStats(ctx, StatsEquip, setId)
	if err != nil {
		return nil, err
	}
	rows, _ := value.([]EquipStatsRow)
	return rows, nil
}

func FetchHexStats(ctx context.Context, setId int) ([]HexStatsRow, error) {
	value, err := FetchStats(ctx, StatsHex, setId)
	if err != nil {
		return nil, err
	}
	rows, _ := value.([]HexStatsRow)
	return rows, nil
}

func FetchTraitStats(ctx context.Context, setId int) ([]TraitStatsRow, error) {
	value, err := FetchStats(ctx, StatsTrait, setId)
	if err != nil {
		return nil, err
	}
	rows, _ := value.([]TraitStatsRow)
	return rows, nil
}

var (
	hexCompCache    = newOrderCache[[]HexCompRow](statsTTL, 120)
	hexCompInflight = newInflightGroup[[]HexCompRow]()
)

func flexValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		return jsNumberString(typed)
	case Number:
		if !typed.Valid {
			return ""
		}
		return jsNumberString(typed.Value)
	default:
		return ""
	}
}

func stringOnly(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func numericValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return 0, false
		}
		return typed, true
	case Number:
		if !typed.Valid {
			return 0, false
		}
		return typed.Value, true
	default:
		return 0, false
	}
}

func hexCompOf(raw any) (HexCompRow, bool) {
	record, ok := raw.(map[string]any)
	if !ok {
		return HexCompRow{}, false
	}
	compID := strings.TrimSpace(flexValue(record["compId"]))
	if compID == "" {
		return HexCompRow{}, false
	}
	heroes := []HexCompHeroRow{}
	rawHeroes, _ := record["heroes"].([]any)
	for _, item := range rawHeroes {
		hero, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name := strings.TrimSpace(stringOnly(hero["heroName"]))
		if name == "" {
			continue
		}
		heroID := strings.TrimSpace(flexValue(hero["heroId"]))
		if heroID == "" {
			heroID = name
		}
		heroRow := HexCompHeroRow{HeroID: FlexID(heroID), Name: name}
		if price, ok := numericValue(hero["price"]); ok {
			heroRow.Price = Num(price)
		}
		if carry, ok := hero["isCarry"].(bool); ok && carry {
			heroRow.IsCarry = true
		}
		if core, ok := hero["isCore"].(bool); ok && core {
			heroRow.IsCore = true
		}
		heroes = append(heroes, heroRow)
	}
	row := HexCompRow{
		CompID: FlexID(compID),
		Name:   stringOnly(record["name"]),
		Heroes: heroes,
	}
	if samples, ok := numericValue(record["sampleCount"]); ok {
		row.SampleCount = samples
	}
	if avgPlacement, ok := numericValue(record["avgPlacement"]); ok {
		row.AvgPlacement = Num(avgPlacement)
	}
	if top4Rate, ok := numericValue(record["top4Rate"]); ok {
		row.Top4Rate = Num(top4Rate)
	}
	return row, true
}

func FetchHexComps(ctx context.Context, hexID any, setId int) ([]HexCompRow, error) {
	id := strings.TrimSpace(jsString(hexID))
	if id == "" {
		return []HexCompRow{}, nil
	}
	gameVersion, err := ResolveVersion(ctx, setId)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%s:%d:%s", id, setId, gameVersion)
	if hit, ok := hexCompCache.get(key); ok {
		return hit, nil
	}
	return hexCompInflight.do(key, func() ([]HexCompRow, error) {
		raw, err := getRaw(ctx, "/stats/hex/"+encodeURIComponent(id)+"/comps", []param{
			{Key: "setId", Value: strconv.Itoa(setId)},
			{Key: "gameVersion", Value: gameVersion},
		})
		if err != nil {
			return nil, err
		}
		rows := []HexCompRow{}
		if !isJSONNull(raw) && isJSONArray(raw) {
			var items []any
			if err := json.Unmarshal(raw, &items); err == nil {
				for _, item := range items {
					if row, ok := hexCompOf(item); ok {
						rows = append(rows, row)
					}
				}
			}
		}
		hexCompCache.set(key, rows)
		return rows, nil
	})
}

type explorerFilterRequest struct {
	Combinator string         `json:"combinator"`
	Rules      []ExplorerRule `json:"rules"`
}

type explorerRequest struct {
	SetID   int                    `json:"setId"`
	Version string                 `json:"version"`
	Filter  *explorerFilterRequest `json:"filter"`
}

func explorerRule(kind string, target ExplorerTarget) ExplorerRule {
	return ExplorerRule{
		Type:       kind,
		TargetID:   string(target.ID),
		TargetName: target.Name,
		Enable:     true,
	}
}

func FetchExplorer(ctx context.Context, selection ExplorerSelection) (ExplorerResult, error) {
	version, err := ResolveVersion(ctx, DefaultSetID)
	if err != nil {
		return ExplorerResult{}, err
	}
	var rules []ExplorerRule
	for _, target := range selection.Heroes {
		rules = append(rules, explorerRule("hero", target))
	}
	for _, target := range selection.Equips {
		rules = append(rules, explorerRule("equip", target))
	}
	for _, target := range selection.Traits {
		rules = append(rules, explorerRule("trait", target))
	}
	for _, target := range selection.Hexes {
		rules = append(rules, explorerRule("hex", target))
	}
	var filter *explorerFilterRequest
	if len(rules) > 0 {
		filter = &explorerFilterRequest{Combinator: "and", Rules: rules}
	}
	body, err := json.Marshal(explorerRequest{SetID: DefaultSetID, Version: version, Filter: filter})
	if err != nil {
		return ExplorerResult{}, err
	}
	var payload envelope
	if err := FetchJSON(ctx, DatajAPI+"/explorer/query", FetchOptions{
		Method:  "POST",
		Headers: map[string]string{"Content-Type": "application/json"},
		Body:    string(body),
	}, &payload); err != nil {
		return ExplorerResult{}, err
	}
	if !payload.Code.Valid || payload.Code.Value != 200 {
		return ExplorerResult{}, envelopeError("检索失败", payload)
	}
	var data struct {
		Overview json.RawMessage `json:"overview"`
		Comps    json.RawMessage `json:"comps"`
	}
	if !isJSONNull(payload.Data) {
		if err := json.Unmarshal(payload.Data, &data); err != nil {
			return ExplorerResult{}, err
		}
	}
	result := ExplorerResult{SetID: DefaultSetID, GameVersion: version, Comps: []CompSummary{}}
	if !isJSONNull(data.Overview) {
		var overview ExplorerOverview
		if err := json.Unmarshal(data.Overview, &overview); err == nil {
			result.Overview = &overview
		}
	}
	if isJSONArray(data.Comps) {
		var comps []CompSummary
		if err := json.Unmarshal(data.Comps, &comps); err == nil {
			result.Comps = comps
		}
	}
	return result, nil
}
