package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	TftProxyURL         = "https://mlol.qt.qq.com/go/exploit/proxy"
	TftChessURL         = "https://game.gtimg.cn/images/lol/act/img/tft/js/chess.js"
	TftEquipURL         = "https://game.gtimg.cn/images/lol/act/img/tft/js/equip.js"
	TftHexURL           = "https://game.gtimg.cn/images/lol/act/img/tft/js/hex.js"
	TftJobURL           = "https://game.gtimg.cn/images/lol/act/img/tft/js/job.js"
	TftRaceURL          = "https://game.gtimg.cn/images/lol/act/img/tft/js/race.js"
	TftVersionConfigURL = "https://game.gtimg.cn/images/lol/tfth5lib/v1/versionconfig.json"
	TftLineupURL        = "https://game.gtimg.cn/images/lol/act/tftzlkauto/json/lineupJson/s19/6/lineup_detail_total.json"
)

const (
	TftChampionImageBase = "https://game.gtimg.cn/images/lol/act/img/tft/champions/"

	TftQueueID        = "1100"
	TftQueueDefault   = `["1100"]`
	TftTierPartAll    = "255"
	TftVersionID      = "v1"
	TftVersionIDGroup = "dgroup_v5"
	TftTimeTypeGroup  = "d_grouping_v5"
	TftTimeTypeDetail = "d_grouping_v5"

	TftAliasRecentVersions = "tft_recent_versions"
	TftAliasMatchOverview  = "tft_match_overview"
	TftAliasLineupRank     = "tft_lineup_rank"
	TftAliasHeroRank       = "tft_hero_rank"
	TftAliasEquipRank      = "tft_equip_rank"
	TftAliasTraitRank      = "tft_trait_rank"
	TftAliasAugmentRank    = "tft_augment_rank"
	TftAliasGroupList      = "tft_lineup_group_list"
	TftAliasAllDetail      = "tft_lineup_all_detail"
	TftAliasPosition       = "tft_lineup_position"

	TftNewsServiceID = "245"
	TftNewsSource    = "zm"
	TftNewsTagIDs    = "118531"
	TftNewsPageSize  = 20

	TftBoardCols = 7
	TftBoardRows = 4
)

const (
	tftOrigin   = "https://lol.qq.com"
	tftReferer  = "https://lol.qq.com/"
	tftAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	tftNewsType = "1"

	tftVersionTTL = 10 * time.Minute
	tftStatTTL    = 4 * time.Minute
	tftGroupTTL   = 30 * time.Minute
	tftStaticTTL  = 8 * time.Hour
	tftLineupTTL  = 30 * time.Minute
	tftCacheLimit = 80

	tftKindChess         = "chess"
	tftKindEquips        = "equips"
	tftKindHexes         = "hexes"
	tftKindJobs          = "jobs"
	tftKindRaces         = "races"
	tftKindVersionConfig = "versionConfig"
)

var tftMinInterval = time.Second

var TftEquipTypeLabels = map[string]string{
	"1": "基础装备",
	"2": "成型装备",
	"3": "光明武器",
	"4": "特殊装备",
	"5": "转职纹章",
	"6": "神器装备",
	"9": "辅助装备",
}

var TftStatLabels = map[string]string{
	"scaleArmor":     "护甲",
	"scaleMR":        "魔法抗性",
	"scaleHealth":    "生命值",
	"scaleAD":        "攻击力",
	"scaleAP":        "法术强度",
	"scaleAS":        "攻击速度",
	"scaleCrit":      "暴击",
	"scaleSV":        "全能吸血",
	"scaleDA":        "伤害增幅",
	"scaleDR":        "伤害减免",
	"scaleMana":      "法力值",
	"scaleArmorPen":  "护甲穿透",
	"scaleMagicPen":  "法术穿透",
	"scaleLifesteal": "生命偷取",
	"scaleRange":     "攻击距离",
	"scaleMoveSpeed": "移动速度",
	"scaleManaRegen": "法力回复",
	"scaleCritMult":  "暴击伤害",
	"star":           "★",
}

var TftAugmentRarityLabels = map[string]string{
	"1": "白银",
	"2": "黄金",
	"3": "棱彩",
}

type TftError struct {
	Message string `json:"message"`
	Result  *int   `json:"result,omitempty"`
}

func (e *TftError) Error() string {
	return e.Message
}

type TftErrorKind string

const (
	TftErrorUnavailable TftErrorKind = "unavailable"
	TftErrorUpstream    TftErrorKind = "upstream"
	TftErrorNetwork     TftErrorKind = "network"

	TftErrorTextUnavailable = "该数据接口暂不可用，请稍后再试。"
	TftErrorTextUpstream    = "数据接口返回异常，请稍后再试。"
	TftErrorTextNetwork     = "请检查网络连接后重试。"
)

func (e *TftError) Kind() TftErrorKind {
	if e.Result == nil {
		return TftErrorNetwork
	}
	if *e.Result == 101 {
		return TftErrorUnavailable
	}
	return TftErrorUpstream
}

func tftErrorf(format string, args ...any) error {
	return &TftError{Message: fmt.Sprintf(format, args...)}
}

func tftErrorCode(code int, format string, args ...any) error {
	value := code
	return &TftError{Message: fmt.Sprintf(format, args...), Result: &value}
}

func TftErrorKindOf(err error) TftErrorKind {
	var target *TftError
	if errors.As(err, &target) {
		return target.Kind()
	}
	return TftErrorNetwork
}

func TftErrorResultCode(err error) (int, bool) {
	var target *TftError
	if errors.As(err, &target) && target.Result != nil {
		return *target.Result, true
	}
	return 0, false
}

func TftErrorText(err error) string {
	switch TftErrorKindOf(err) {
	case TftErrorUnavailable:
		return TftErrorTextUnavailable
	case TftErrorUpstream:
		return TftErrorTextUpstream
	}
	return TftErrorTextNetwork
}

func tftNumber(value any) (float64, bool) {
	switch typed := value.(type) {
	case nil:
		return 0, false
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return 0, false
		}
		return typed, true
	case float32:
		return tftNumber(float64(typed))
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case Number:
		if !typed.Valid {
			return 0, false
		}
		return typed.Value, true
	case bool:
		if typed {
			return 1, true
		}
		return 0, true
	case json.Number:
		parsed, err := strconv.ParseFloat(string(typed), 64)
		if err != nil {
			return 0, false
		}
		return tftNumber(parsed)
	case string:
		text := strings.TrimSpace(typed)
		if text == "" {
			return 0, false
		}
		parsed, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return 0, false
		}
		return tftNumber(parsed)
	}
	return 0, false
}

func tftIntValue(value any) (float64, bool) {
	num, ok := tftNumber(value)
	if !ok {
		return 0, false
	}
	return math.Trunc(num), true
}

func tftRound(value float64, digits int) float64 {
	factor := math.Pow(10, float64(digits))
	return math.Floor(value*factor+0.5) / factor
}

func tftFloatDigits(value any, digits int) (float64, bool) {
	num, ok := tftNumber(value)
	if !ok {
		return 0, false
	}
	if digits < 0 {
		return num, true
	}
	return tftRound(num, digits), true
}

func tftPercentDigits(value any, digits int) (float64, bool) {
	num, ok := tftNumber(value)
	if !ok {
		return 0, false
	}
	return tftRound(num*100, digits), true
}

func tftPercent(value any) (float64, bool) {
	return tftPercentDigits(value, 2)
}

func tftRate(count any, total any) (float64, bool) {
	numerator, okCount := tftNumber(count)
	denominator, okTotal := tftNumber(total)
	if !okCount || !okTotal || denominator <= 0 {
		return 0, false
	}
	return tftRound(numerator/denominator*100, 2), true
}

func tftNum(value float64, ok bool) Number {
	if !ok {
		return Number{}
	}
	return Num(value)
}

func tftRecord(value any) map[string]any {
	if record, ok := value.(map[string]any); ok {
		return record
	}
	return map[string]any{}
}

func tftRecords(value any) []map[string]any {
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if record, ok := item.(map[string]any); ok {
			out = append(out, record)
		}
	}
	return out
}

func tftCopyRecord(row map[string]any, extra map[string]any) map[string]any {
	out := make(map[string]any, len(row)+len(extra))
	for key, value := range row {
		out[key] = value
	}
	for key, value := range extra {
		out[key] = value
	}
	return out
}

func tftStrings(value any) []string {
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, jsString(item))
	}
	return out
}

var (
	tftStatPlaceholderRe = regexp.MustCompile(`%i:([A-Za-z0-9_]+)%`)
	tftSpaceRunRe        = regexp.MustCompile(`[ \t]+`)
	tftPunctSpaceRe      = regexp.MustCompile(` +([，。；、：:,.;])`)
	tftTagBlockRe        = regexp.MustCompile(`(?i)</?(?:br|row|p)\b[^>]*>`)
	tftTagRe             = regexp.MustCompile(`<[^>]+>`)
	tftUnicodeEscapeRe   = regexp.MustCompile(`\\u[0-9a-fA-F]{4}`)
	tftWhitespaceRe      = regexp.MustCompile(`\s+`)
	tftAlphaRe           = regexp.MustCompile(`[^a-z]`)
	tftDashDateRe        = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
	tftCompactDateRe     = regexp.MustCompile(`^(\d{4})(\d{2})(\d{2})$`)
	tftStampRe           = regexp.MustCompile(`^\d{8}`)
	tftBrLineRe          = regexp.MustCompile(`(?i)<br\s*/?>`)
	tftPCloseRe          = regexp.MustCompile(`(?i)</p>`)
	tftLineSplitRe       = regexp.MustCompile(`\r?\n`)
	tftLineSpaceRe       = regexp.MustCompile("[ \t\u3000]+")
	tftControlRe         = regexp.MustCompile(`[\x00-\x1f]`)
	tftCellSplitRe       = regexp.MustCompile(`[,;|\s]+`)
	tftColorPairRe       = regexp.MustCompile(`:`)
)

func tftStripTags(text string) string {
	return tftTagRe.ReplaceAllString(tftTagBlockRe.ReplaceAllString(text, " "), "")
}

func tftDecodeUnicode(text string) string {
	if !tftUnicodeEscapeRe.MatchString(text) {
		return text
	}
	quoted := `"` + strings.ReplaceAll(text, `"`, `\"`) + `"`
	var decoded string
	if err := json.Unmarshal([]byte(quoted), &decoded); err != nil {
		return text
	}
	return decoded
}

func TftStatText(text string) string {
	parsed := text
	if strings.Contains(text, "%i:") {
		parsed = tftStatPlaceholderRe.ReplaceAllStringFunc(text, func(match string) string {
			groups := tftStatPlaceholderRe.FindStringSubmatch(match)
			if label, ok := TftStatLabels[groups[1]]; ok {
				return " " + label
			}
			return ""
		})
	}
	parsed = tftSpaceRunRe.ReplaceAllString(parsed, " ")
	parsed = tftPunctSpaceRe.ReplaceAllString(parsed, "$1")
	return strings.TrimSpace(parsed)
}

func tftCleanText(value any) string {
	text := tftDecodeUnicode(jsString(value))
	text = tftStripTags(text)
	text = tftWhitespaceRe.ReplaceAllString(text, " ")
	return TftStatText(text)
}

func tftSplitNames(value any) []string {
	var items []string
	if list, ok := value.([]any); ok {
		for _, item := range list {
			items = append(items, jsString(item))
		}
	} else {
		items = strings.Split(jsString(value), ",")
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		if text := tftCleanText(item); text != "" {
			names = append(names, text)
		}
	}
	return names
}

func tftAlphaKey(value any) string {
	return tftAlphaRe.ReplaceAllString(strings.ToLower(jsString(value)), "")
}

type tftTimedEntry struct {
	at    time.Time
	value any
}

type tftTimedCache struct {
	mu      sync.Mutex
	entries map[string]tftTimedEntry
	order   []string
	max     int
	now     func() time.Time
}

func newTftTimedCache(max int) *tftTimedCache {
	return &tftTimedCache{entries: map[string]tftTimedEntry{}, max: max, now: time.Now}
}

func (c *tftTimedCache) get(key string, ttl time.Duration) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	hit, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if c.now().Sub(hit.at) >= ttl {
		return nil, false
	}
	return hit.value, true
}

func (c *tftTimedCache) set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[key]; !ok {
		c.order = append(c.order, key)
	}
	c.entries[key] = tftTimedEntry{at: c.now(), value: value}
	for c.max > 0 && len(c.order) > c.max {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, oldest)
	}
}

func (c *tftTimedCache) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = map[string]tftTimedEntry{}
	c.order = nil
}

var (
	tftProxyCache    = newTftTimedCache(tftCacheLimit)
	tftProxyInflight = newInflightGroup[any]()

	tftProxyGate   sync.Mutex
	tftLastProxyAt time.Time
)

type tftBurstKey struct{}

func withTftBurst(ctx context.Context) context.Context {
	return context.WithValue(ctx, tftBurstKey{}, true)
}

func tftBurstRequested(ctx context.Context) bool {
	burst, _ := ctx.Value(tftBurstKey{}).(bool)
	return burst
}

func tftThrottle(ctx context.Context) error {
	tftProxyGate.Lock()
	defer tftProxyGate.Unlock()
	if tftBurstRequested(ctx) {
		tftLastProxyAt = time.Now()
		return nil
	}
	if delay := tftMinInterval - time.Since(tftLastProxyAt); delay > 0 {
		if !wait(ctx, delay) {
			return errRequestCanceled
		}
	}
	tftLastProxyAt = time.Now()
	return nil
}

type tftProxyRequest struct {
	Alias        string            `json:"req_alias"`
	ReturnSource int               `json:"is_return_source"`
	VersionID    string            `json:"version_id"`
	Params       map[string]string `json:"req_params"`
}

func TftProxy(ctx context.Context, alias string, reqParams map[string]string, versionID string) (any, error) {
	if versionID == "" {
		versionID = TftVersionID
	}
	params := reqParams
	if params == nil {
		params = map[string]string{}
	}
	body, err := json.Marshal(tftProxyRequest{
		Alias:        alias,
		ReturnSource: 0,
		VersionID:    versionID,
		Params:       params,
	})
	if err != nil {
		return nil, err
	}
	if err := tftThrottle(ctx); err != nil {
		return nil, err
	}
	var payload any
	if err := FetchJSON(ctx, TftProxyURL, FetchOptions{
		Method: "POST",
		Headers: map[string]string{
			"Content-Type": "application/json",
			"Accept":       "application/json, text/plain, */*",
			"Origin":       tftOrigin,
			"Referer":      tftReferer,
			"User-Agent":   tftAgent,
		},
		Body: string(body),
	}, &payload); err != nil {
		return nil, err
	}
	record, ok := payload.(map[string]any)
	if !ok {
		return nil, tftErrorf("掌盟统计接口响应格式异常")
	}
	code, hasCode := tftNumber(record["result"])
	if hasCode && code == 0 {
		return record["data"], nil
	}
	detail := strings.TrimSpace(jsString(record["err_msg"]))
	if detail == "" {
		detail = strings.TrimSpace(jsString(record["msg"]))
	}
	if hasCode && code == 101 {
		if detail == "" {
			detail = "白名单未放开"
		}
		return nil, tftErrorCode(101, "%s 访问受限（result=101）：%s", alias, detail)
	}
	if hasCode && code == 100 {
		if detail == "" {
			detail = "请求参数无效"
		}
		return nil, tftErrorCode(100, "%s 参数错误（result=100）：%s", alias, detail)
	}
	message := fmt.Sprintf("%s 调用失败 result=%s：%s", alias, jsString(record["result"]), detail)
	if hasCode {
		return nil, tftErrorCode(int(code), "%s", message)
	}
	return nil, tftErrorf("%s", message)
}

func tftProxyQuery(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+params[key])
	}
	return strings.Join(parts, "&")
}

func tftCachedProxy(ctx context.Context, alias string, params map[string]string, ttl time.Duration, versionID string) (any, error) {
	if versionID == "" {
		versionID = TftVersionID
	}
	key := versionID + "|" + alias + "|" + tftProxyQuery(params)
	if hit, ok := tftProxyCache.get(key, ttl); ok {
		return hit, nil
	}
	return tftProxyInflight.do(key, func() (any, error) {
		value, err := TftProxy(ctx, alias, params, versionID)
		if err != nil {
			return nil, err
		}
		tftProxyCache.set(key, value)
		return value, nil
	})
}

func tftIsoDate(at time.Time) string {
	return fmt.Sprintf("%04d-%02d-%02d", at.Year(), int(at.Month()), at.Day())
}

func TftToday() string {
	return tftIsoDate(time.Now())
}

func TftNormalizeDate(value string) (string, error) {
	text := strings.TrimSpace(value)
	if text == "" {
		return TftToday(), nil
	}
	match := tftDashDateRe.FindStringSubmatch(text)
	if match == nil {
		match = tftCompactDateRe.FindStringSubmatch(text)
	}
	if match == nil {
		return "", tftErrorCode(100, "日期格式应为 YYYY-MM-DD：%s", text)
	}
	year, _ := strconv.Atoi(match[1])
	month, _ := strconv.Atoi(match[2])
	day, _ := strconv.Atoi(match[3])
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return "", tftErrorCode(100, "日期不存在：%s", text)
	}
	probe := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
	if probe.Year() != year || int(probe.Month()) != month || probe.Day() != day {
		return "", tftErrorCode(100, "日期不存在：%s", text)
	}
	return match[1] + "-" + match[2] + "-" + match[3], nil
}

func tftDateFromStamp(value any) string {
	text := jsString(value)
	if len(text) >= 8 && tftStampRe.MatchString(text) {
		return text[0:4] + "-" + text[4:6] + "-" + text[6:8]
	}
	return ""
}

type TftVersion struct {
	Version   string `json:"version"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type TftWindow struct {
	Version   string  `json:"version"`
	Date      string  `json:"date"`
	StartDate string  `json:"startDate"`
	EndDate   string  `json:"endDate"`
	Note      *string `json:"note"`
}

type TftWindowOptions struct {
	Version string
	Date    string
}

func TftVersions(ctx context.Context) ([]TftVersion, error) {
	data, err := tftCachedProxy(ctx, TftAliasRecentVersions, map[string]string{"env": "0"}, tftVersionTTL, TftVersionID)
	if err != nil {
		return nil, err
	}
	rows := make([]TftVersion, 0, 8)
	for _, item := range tftRecords(tftRecord(data)["list"]) {
		startTime := jsString(item["start_time"])
		endTime := jsString(item["end_time"])
		rows = append(rows, TftVersion{
			Version:   jsString(item["version_id"]),
			StartTime: startTime,
			EndTime:   endTime,
			StartDate: tftDateFromStamp(startTime),
			EndDate:   tftDateFromStamp(endTime),
		})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].StartTime != rows[j].StartTime {
			return rows[i].StartTime > rows[j].StartTime
		}
		return rows[i].Version > rows[j].Version
	})
	return rows, nil
}

func tftHead(text string, max int) string {
	if len(text) <= max {
		return text
	}
	return text[:max]
}

func tftVersionCovers(entry TftVersion, day string) bool {
	compact := strings.ReplaceAll(day, "-", "")
	start := tftHead(entry.StartTime, 8)
	end := tftHead(entry.EndTime, 8)
	if start == "" || end == "" {
		return false
	}
	return start <= compact && compact <= end
}

func TftResolveWindow(ctx context.Context, options TftWindowOptions) (TftWindow, error) {
	listing, err := TftVersions(ctx)
	if err != nil {
		return TftWindow{}, err
	}
	if len(listing) == 0 {
		return TftWindow{}, tftErrorf("统计版本列表为空，无法确定版本")
	}
	explicitDate := strings.TrimSpace(options.Date) != ""
	day, err := TftNormalizeDate(options.Date)
	if err != nil {
		return TftWindow{}, err
	}
	wanted := strings.TrimSpace(options.Version)
	if wanted != "" {
		var entry *TftVersion
		for i := range listing {
			if listing[i].Version == wanted {
				entry = &listing[i]
				break
			}
		}
		if entry == nil {
			available := make([]string, 0, len(listing))
			for _, item := range listing {
				available = append(available, item.Version)
			}
			return TftWindow{}, tftErrorCode(100, "未知版本 %s；可用版本: %s", wanted, strings.Join(available, ", "))
		}
		if !tftVersionCovers(*entry, day) {
			return TftWindow{}, tftErrorCode(100, "日期 %s 不在版本 %s 的统计区间 %s~%s 内", day, wanted, entry.StartDate, entry.EndDate)
		}
		return TftWindow{Version: entry.Version, Date: day, StartDate: entry.StartDate, EndDate: entry.EndDate}, nil
	}
	if explicitDate {
		for _, entry := range listing {
			if tftVersionCovers(entry, day) {
				return TftWindow{Version: entry.Version, Date: day, StartDate: entry.StartDate, EndDate: entry.EndDate}, nil
			}
		}
		ranges := make([]string, 0, len(listing))
		for _, item := range listing {
			ranges = append(ranges, fmt.Sprintf("%s %s~%s", item.Version, item.StartDate, item.EndDate))
		}
		return TftWindow{}, tftErrorCode(100, "日期 %s 不在任何版本统计区间内：%s", day, strings.Join(ranges, "；"))
	}
	for _, entry := range listing {
		if tftVersionCovers(entry, day) {
			return TftWindow{Version: entry.Version, Date: day, StartDate: entry.StartDate, EndDate: entry.EndDate}, nil
		}
	}
	fallback := listing[0]
	note := fmt.Sprintf("今天 %s 不在任何统计版本区间内，已回退到 %s（版本 %s 区间 %s~%s）", day, fallback.EndDate, fallback.Version, fallback.StartDate, fallback.EndDate)
	return TftWindow{
		Version:   fallback.Version,
		Date:      fallback.EndDate,
		StartDate: fallback.StartDate,
		EndDate:   fallback.EndDate,
		Note:      &note,
	}, nil
}

func tftCubeParams(version string, stime string, etime string) map[string]string {
	return map[string]string{
		"queueId":        TftQueueDefault,
		"version":        version,
		"stime":          stime,
		"etime":          etime,
		"tier":           "",
		"level":          "",
		"threeStarCount": "",
		"artifactCount":  "",
		"emblemCount":    "",
		"radiantCount":   "",
		"filterOptions":  "",
	}
}

func tftWithParams(base map[string]string, extra map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(extra))
	for key, value := range base {
		out[key] = value
	}
	for key, value := range extra {
		out[key] = value
	}
	return out
}

func tftStaticURL(kind string) string {
	switch kind {
	case tftKindChess:
		return TftChessURL
	case tftKindEquips:
		return TftEquipURL
	case tftKindHexes:
		return TftHexURL
	case tftKindJobs:
		return TftJobURL
	case tftKindRaces:
		return TftRaceURL
	}
	return TftVersionConfigURL
}

var (
	tftStaticRowsCache   = newOrderCache[[]map[string]any](tftStaticTTL, 16)
	tftStaticRowInflight = newInflightGroup[[]map[string]any]()
)

func tftRowsOfPayload(payload any) []map[string]any {
	inner := payload
	if record, ok := inner.(map[string]any); ok {
		if data, exists := record["data"]; exists {
			inner = data
		}
	}
	if items, ok := inner.([]any); ok {
		return tftRecords(items)
	}
	if record, ok := inner.(map[string]any); ok {
		keys := make([]string, 0, len(record))
		for key := range record {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		out := make([]map[string]any, 0, len(record))
		for _, key := range keys {
			if row, ok := record[key].(map[string]any); ok {
				out = append(out, row)
			}
		}
		return out
	}
	return nil
}

func tftStaticRowsOf(ctx context.Context, kind string) ([]map[string]any, error) {
	if hit, ok := tftStaticRowsCache.get(kind); ok {
		return hit, nil
	}
	return tftStaticRowInflight.do(kind, func() ([]map[string]any, error) {
		var payload any
		if err := FetchJSON(ctx, tftStaticURL(kind), FetchOptions{}, &payload); err != nil {
			return nil, err
		}
		rows := tftRowsOfPayload(payload)
		tftStaticRowsCache.set(kind, rows)
		return rows, nil
	})
}

type TftHeroInfo struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Price     Number   `json:"price,omitempty"`
	ContentID string   `json:"contentId"`
	Traits    []string `json:"traits"`
	Picture   string   `json:"picture"`
	SkillName string   `json:"skillName"`
}

type TftEquipInfo struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	TypeLabel  string   `json:"typeLabel"`
	TypeID     Number   `json:"typeId,omitempty"`
	Picture    string   `json:"picture"`
	Effect     string   `json:"effect"`
	Components []string `json:"components"`
}

type TftTraitInfo struct {
	ID         string   `json:"id"`
	TraitID    string   `json:"traitId"`
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Picture    string   `json:"picture"`
	Thresholds []string `json:"thresholds"`
	Introduce  string   `json:"introduce"`
}

type TftHexInfo struct {
	ID      string `json:"id"`
	HexID   string `json:"hexId"`
	Name    string `json:"name"`
	Level   Number `json:"level,omitempty"`
	Picture string `json:"picture"`
	Desc    string `json:"desc"`
}

type tftStaticIndex struct {
	hero  map[string]map[string]any
	equip map[string]map[string]any
	trait map[string]map[string]any
	hex   map[string]map[string]any
}

var (
	tftStaticIndexCache    = newOrderCache[*tftStaticIndex](tftStaticTTL, 4)
	tftStaticIndexInflight = newInflightGroup[*tftStaticIndex]()
)

func tftAddKey(target map[string]map[string]any, key string, row map[string]any) {
	if key == "" {
		return
	}
	if _, exists := target[key]; exists {
		return
	}
	target[key] = row
}

func tftBuildHeroIndex(rows []map[string]any) map[string]map[string]any {
	index := map[string]map[string]any{}
	for _, row := range rows {
		en := jsString(row["hero_EN_name"])
		file := jsString(row["name"])
		stem := regexp.MustCompile(`(?i)\.png$`).ReplaceAllString(file, "")
		for _, key := range []string{
			en,
			strings.ToUpper(en),
			tftAlphaKey(en),
			file,
			strings.ToUpper(file),
			stem,
			strings.ToUpper(stem),
			tftAlphaKey(file),
			tftCleanText(row["displayName"]),
			jsString(row["chessId"]),
			jsString(row["TFTID"]),
			jsString(row["id"]),
		} {
			tftAddKey(index, key, row)
		}
	}
	return index
}

func tftBuildEquipIndex(rows []map[string]any) map[string]map[string]any {
	index := map[string]map[string]any{}
	for _, row := range rows {
		en := jsString(row["englishName"])
		for _, key := range []string{
			en,
			strings.ToUpper(en),
			tftAlphaKey(en),
			jsString(row["equipId"]),
			jsString(row["TFTID"]),
			jsString(row["id"]),
			tftCleanText(row["name"]),
		} {
			tftAddKey(index, key, row)
		}
	}
	return index
}

func tftBuildTraitIndex(jobs []map[string]any, races []map[string]any) map[string]map[string]any {
	index := map[string]map[string]any{}
	for _, group := range []struct {
		kind string
		rows []map[string]any
	}{{"job", jobs}, {"race", races}} {
		for _, row := range group.rows {
			entry := tftCopyRecord(row, map[string]any{"kind": group.kind})
			characterID := jsString(row["characterid"])
			for _, key := range []string{
				characterID,
				strings.ToUpper(characterID),
				tftAlphaKey(characterID),
				jsString(row["traitId"]),
				jsString(row["TFTID"]),
				jsString(row["id"]),
				tftCleanText(row["name"]),
			} {
				tftAddKey(index, key, entry)
			}
		}
	}
	return index
}

func tftBuildHexIndex(rows []map[string]any) map[string]map[string]any {
	index := map[string]map[string]any{}
	for _, row := range rows {
		augment := jsString(row["augments"])
		for _, key := range []string{
			augment,
			strings.ToUpper(augment),
			tftAlphaKey(augment),
			jsString(row["hexId"]),
			jsString(row["id"]),
			tftCleanText(row["name"]),
		} {
			tftAddKey(index, key, row)
		}
	}
	return index
}

func tftStaticIndexOf(ctx context.Context) (*tftStaticIndex, error) {
	if hit, ok := tftStaticIndexCache.get("index"); ok {
		return hit, nil
	}
	return tftStaticIndexInflight.do("index", func() (*tftStaticIndex, error) {
		kinds := []string{tftKindChess, tftKindEquips, tftKindHexes, tftKindJobs, tftKindRaces}
		results := make([][]map[string]any, len(kinds))
		errs := make([]error, len(kinds))
		var group sync.WaitGroup
		for i, kind := range kinds {
			group.Add(1)
			go func(slot int, name string) {
				defer group.Done()
				results[slot], errs[slot] = tftStaticRowsOf(ctx, name)
			}(i, kind)
		}
		group.Wait()
		for _, err := range errs {
			if err != nil {
				return nil, err
			}
		}
		index := &tftStaticIndex{
			hero:  tftBuildHeroIndex(results[0]),
			equip: tftBuildEquipIndex(results[1]),
			hex:   tftBuildHexIndex(results[2]),
			trait: tftBuildTraitIndex(results[3], results[4]),
		}
		tftStaticIndexCache.set("index", index)
		return index, nil
	})
}

func tftLookupRow(index map[string]map[string]any, raw string) map[string]any {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil
	}
	for _, key := range []string{text, strings.ToUpper(text), tftAlphaKey(text)} {
		if row, ok := index[key]; ok {
			return row
		}
	}
	return nil
}

func tftHeroInfoOf(index *tftStaticIndex, raw string) (TftHeroInfo, bool) {
	row := tftLookupRow(index.hero, raw)
	if row == nil {
		return TftHeroInfo{}, false
	}
	file := jsString(row["name"])
	name := tftCleanText(row["displayName"])
	if name == "" {
		name = raw
	}
	price, hasPrice := tftIntValue(row["price"])
	picture := ""
	if file != "" {
		picture = TftChampionImageBase + file
	}
	traits := append(tftSplitNames(row["races"]), tftSplitNames(row["jobs"])...)
	return TftHeroInfo{
		ID:        raw,
		Name:      name,
		Price:     tftNum(price, hasPrice),
		ContentID: jsString(row["chessId"]),
		Traits:    traits,
		Picture:   picture,
		SkillName: tftCleanText(row["skillName"]),
	}, true
}

func tftEquipInfoOf(index *tftStaticIndex, raw string) (TftEquipInfo, bool) {
	row := tftLookupRow(index.equip, raw)
	if row == nil {
		return TftEquipInfo{}, false
	}
	typeID, hasType := tftIntValue(row["type"])
	name := tftCleanText(row["name"])
	if name == "" {
		name = raw
	}
	components := make([]string, 0, 2)
	for _, item := range strings.Split(jsString(row["formula"]), ",") {
		if text := strings.TrimSpace(item); text != "" {
			components = append(components, text)
		}
	}
	label := ""
	if hasType {
		label = TftEquipTypeLabels[jsNumberString(typeID)]
	}
	return TftEquipInfo{
		ID:         raw,
		Name:       name,
		TypeLabel:  label,
		TypeID:     tftNum(typeID, hasType),
		Picture:    jsString(row["imagePath"]),
		Effect:     tftCleanText(row["effect"]),
		Components: components,
	}, true
}

func tftTraitCore(raw string) string {
	return strings.TrimSpace(strings.Split(raw, ",")[0])
}

func tftTraitInfoOf(index *tftStaticIndex, raw string) (TftTraitInfo, bool) {
	core := tftTraitCore(raw)
	row := tftLookupRow(index.trait, core)
	if row == nil {
		return TftTraitInfo{}, false
	}
	level := tftRecord(row["level"])
	thresholds := make([]string, 0, len(level))
	for key := range level {
		thresholds = append(thresholds, key)
	}
	sort.SliceStable(thresholds, func(i, j int) bool {
		return jsNumber(thresholds[i]) < jsNumber(thresholds[j])
	})
	name := tftCleanText(row["name"])
	if name == "" {
		name = core
	}
	return TftTraitInfo{
		ID:         core,
		TraitID:    jsString(row["traitId"]),
		Name:       name,
		Kind:       jsString(row["kind"]),
		Picture:    jsString(row["imagePath"]),
		Thresholds: thresholds,
		Introduce:  tftCleanText(row["introduce"]),
	}, true
}

func tftHexInfoOf(index *tftStaticIndex, raw string) (TftHexInfo, bool) {
	row := tftLookupRow(index.hex, raw)
	if row == nil {
		return TftHexInfo{}, false
	}
	id := jsString(row["augments"])
	if id == "" {
		id = raw
	}
	name := tftCleanText(row["name"])
	if name == "" {
		name = raw
	}
	level, hasLevel := tftIntValue(row["type"])
	return TftHexInfo{
		ID:      id,
		HexID:   jsString(row["hexId"]),
		Name:    name,
		Level:   tftNum(level, hasLevel),
		Picture: jsString(row["imgUrl"]),
		Desc:    tftCleanText(row["description"]),
	}, true
}

func tftEmblemName(index *tftStaticIndex, raw string) string {
	base := ""
	if strings.HasSuffix(raw, "_Emblem") {
		base = strings.TrimSuffix(raw, "_Emblem")
	}
	if base != "" {
		if info, ok := tftTraitInfoOf(index, base); ok {
			return info.Name
		}
	}
	if info, ok := tftEquipInfoOf(index, raw); ok {
		return info.Name
	}
	return raw
}

func TftHeroOf(ctx context.Context, raw string) (TftHeroInfo, bool, error) {
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftHeroInfo{}, false, err
	}
	info, ok := tftHeroInfoOf(index, raw)
	return info, ok, nil
}

func TftEquipOf(ctx context.Context, raw string) (TftEquipInfo, bool, error) {
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftEquipInfo{}, false, err
	}
	info, ok := tftEquipInfoOf(index, raw)
	return info, ok, nil
}

func TftTraitOf(ctx context.Context, raw string) (TftTraitInfo, bool, error) {
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftTraitInfo{}, false, err
	}
	info, ok := tftTraitInfoOf(index, raw)
	return info, ok, nil
}

func TftHexOf(ctx context.Context, raw string) (TftHexInfo, bool, error) {
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		return TftHexInfo{}, false, err
	}
	info, ok := tftHexInfoOf(index, raw)
	return info, ok, nil
}

func tftHeroRefOf(index *tftStaticIndex, raw any, decorate func(*HeroRef)) HeroRef {
	id := jsString(raw)
	info, ok := tftHeroInfoOf(index, id)
	name := id
	if ok {
		name = info.Name
	}
	ref := HeroRef{ID: FlexID(id), HeroID: FlexID(id), HeroName: name}
	if decorate != nil {
		decorate(&ref)
	}
	if ok && info.Price.Valid {
		ref.Price = info.Price
	}
	return ref
}

func tftEquipRefOf(equipID any, heroID any) EquipRef {
	hero := jsString(heroID)
	return EquipRef{HeroID: FlexID(hero), EquipID: FlexID(jsString(equipID)), CompHeroID: FlexID(hero)}
}

func tftTraitRefOf(index *tftStaticIndex, item any) TraitRef {
	raw := jsString(item)
	var count Number
	if record, ok := item.(map[string]any); ok {
		raw = jsString(record["trait_id"])
		if value, hasCount := tftIntValue(record["chess_num"]); hasCount {
			count = Num(value)
		}
	}
	info, ok := tftTraitInfoOf(index, raw)
	if !ok {
		info, ok = tftTraitInfoOf(index, strings.Split(raw, ";")[0])
	}
	name := raw
	if ok {
		name = info.Name
	}
	return TraitRef{ID: FlexID(raw), Name: name, Count: count}
}

func tftTraitParam(items any) string {
	parts := make([]string, 0, 8)
	list, isList := items.([]any)
	if !isList {
		return ""
	}
	for _, item := range list {
		if record, ok := item.(map[string]any); ok {
			id := strings.TrimSpace(jsString(record["trait_id"]))
			if id == "" {
				continue
			}
			num := strings.TrimSpace(jsString(record["chess_num"]))
			if num != "" {
				parts = append(parts, id+","+num)
			} else {
				parts = append(parts, id)
			}
			continue
		}
		if text := strings.TrimSpace(jsString(item)); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, ";")
}

type TftDetailParams struct {
	Champions  string `json:"champions"`
	MainTraits string `json:"mainTraits"`
	Carry      string `json:"carry"`
	Minors     string `json:"minors"`
}

type TftDetailRequest struct {
	TftDetailParams
	Queue    string `json:"queue"`
	TierPart string `json:"tierPart"`
	TimeType string `json:"timeType"`
}

func tftBuildDetailParams(champions any, mainTraits any, minorTraits any, carry any) TftDetailParams {
	return TftDetailParams{
		Champions:  strings.Join(tftStrings(champions), ","),
		MainTraits: tftTraitParam(mainTraits),
		Carry:      jsString(carry),
		Minors:     tftTraitParam(minorTraits),
	}
}

func tftEscapePart(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(jsString(value), "%", "%25"), "|", "%7C")
}

func tftUnescapePart(value string) string {
	unescaped := regexp.MustCompile(`(?i)%7C`).ReplaceAllString(value, "|")
	return strings.ReplaceAll(unescaped, "%25", "%")
}

func TftParamsKey(params TftDetailParams) string {
	parts := []string{params.Champions, params.MainTraits, params.Carry, params.Minors}
	escaped := make([]string, 0, len(parts))
	for _, part := range parts {
		escaped = append(escaped, tftEscapePart(part))
	}
	return strings.Join(escaped, "|")
}

func TftParseParamsKey(key string) TftDetailRequest {
	rawParts := strings.Split(jsString(key), "|")
	parts := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		parts = append(parts, tftUnescapePart(part))
	}
	value := func(index int) string {
		if index < len(parts) {
			return parts[index]
		}
		return ""
	}
	return TftDetailRequest{
		TftDetailParams: TftDetailParams{
			Champions:  value(0),
			MainTraits: value(1),
			Carry:      value(2),
			Minors:     value(3),
		},
		Queue:    TftQueueID,
		TierPart: TftTierPartAll,
		TimeType: TftTimeTypeDetail,
	}
}

func TftDetailRequestOf(params TftDetailParams) TftDetailRequest {
	return TftDetailRequest{
		TftDetailParams: TftDetailParams{
			Champions:  jsString(params.Champions),
			MainTraits: jsString(params.MainTraits),
			Carry:      jsString(params.Carry),
			Minors:     jsString(params.Minors),
		},
		Queue:    TftQueueID,
		TierPart: TftTierPartAll,
		TimeType: TftTimeTypeDetail,
	}
}

func tftDetailQuery(request TftDetailRequest) map[string]string {
	return map[string]string{
		"champion_content_id": request.Champions,
		"main_traits_id":      request.MainTraits,
		"mc_champion_id":      request.Carry,
		"minor_traits_id":     request.Minors,
		"queue_id":            request.Queue,
		"tier_part":           request.TierPart,
		"time_type":           request.TimeType,
	}
}

func tftDetailTitle(index *tftStaticIndex, request TftDetailRequest) string {
	names := make([]string, 0, 4)
	for _, item := range strings.Split(request.MainTraits, ";") {
		core := tftTraitCore(item)
		if core == "" {
			continue
		}
		name := core
		if info, ok := tftTraitInfoOf(index, core); ok {
			name = info.Name
		}
		names = append(names, name)
	}
	if request.Carry != "" {
		carryName := ""
		if info, ok := tftHeroInfoOf(index, request.Carry); ok {
			carryName = info.Name
		}
		if carryName != "" {
			names = append(names, carryName)
		}
	}
	title := strings.TrimSpace(strings.Join(names, " "))
	if title != "" {
		return title
	}
	if request.Carry != "" {
		return request.Carry
	}
	return TftParamsKey(request.TftDetailParams)
}

func TftBoardCell(x Number, y Number) string {
	if !x.Valid || !y.Valid {
		return ""
	}
	px, py := x.Value, y.Value
	if math.IsNaN(px) || math.IsInf(px, 0) || math.IsNaN(py) || math.IsInf(py, 0) {
		return ""
	}
	if px < 1 || px > TftBoardCols || py < 1 || py > TftBoardRows {
		return ""
	}
	return fmt.Sprintf("%d,%d", int(TftBoardRows+1-py), int(px))
}

func TftLocationCell(raw string) string {
	parts := make([]string, 0, 4)
	for _, part := range tftCellSplitRe.Split(raw, -1) {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) < 2 {
		return ""
	}
	row, rowErr := strconv.ParseFloat(parts[0], 64)
	col, colErr := strconv.ParseFloat(parts[1], 64)
	if rowErr != nil || colErr != nil {
		return ""
	}
	if math.IsNaN(row) || math.IsNaN(col) {
		return ""
	}
	if row < 1 || row > TftBoardRows || col < 1 || col > TftBoardCols {
		return ""
	}
	return fmt.Sprintf("%d,%d", int(row), int(col))
}

func tftNumberOr(value Number, fallback float64) float64 {
	if !value.Valid {
		return fallback
	}
	return value.Value
}

type TftPositionSpot struct {
	Rank    Number `json:"rank,omitempty"`
	X       Number `json:"x,omitempty"`
	Y       Number `json:"y,omitempty"`
	UseRate Number `json:"useRate,omitempty"`
	WinRate Number `json:"winRate,omitempty"`
	Score   Number `json:"score,omitempty"`
}

type TftChampionPosition struct {
	HeroID  FlexID            `json:"heroId"`
	Name    string            `json:"name"`
	Picture string            `json:"picture,omitempty"`
	Price   Number            `json:"price,omitempty"`
	Spots   []TftPositionSpot `json:"spots"`
}

type TftFinalPosition struct {
	HeroID FlexID `json:"heroId"`
	Name   string `json:"name"`
	Rank   Number `json:"rank,omitempty"`
	X      Number `json:"x,omitempty"`
	Y      Number `json:"y,omitempty"`
	Score  Number `json:"score,omitempty"`
}

type TftExcessLineup struct {
	Degree  Number    `json:"degree,omitempty"`
	Heroes  []HeroRef `json:"heroes"`
	UseRate Number    `json:"useRate,omitempty"`
	WinRate Number    `json:"winRate,omitempty"`
}

type TftCompPositionResult struct {
	Params         string                `json:"params"`
	Positions      []TftChampionPosition `json:"positions"`
	FinalPositions []TftFinalPosition    `json:"finalPositions"`
	Excessive      []TftExcessLineup     `json:"excessive"`
}

func TftPositionCells(result TftCompPositionResult) map[string]string {
	type candidate struct {
		heroID string
		weight float64
		cells  []string
	}
	candidates := make([]candidate, 0, len(result.Positions))
	for _, champion := range result.Positions {
		spots := make([]TftPositionSpot, len(champion.Spots))
		copy(spots, champion.Spots)
		sort.SliceStable(spots, func(i, j int) bool {
			left := tftNumberOr(spots[i].UseRate, 0)
			right := tftNumberOr(spots[j].UseRate, 0)
			if left != right {
				return right < left
			}
			leftRank := tftNumberOr(spots[i].Rank, 999)
			rightRank := tftNumberOr(spots[j].Rank, 999)
			return leftRank < rightRank
		})
		cells := make([]string, 0, len(spots))
		for _, spot := range spots {
			if cell := TftBoardCell(spot.X, spot.Y); cell != "" {
				cells = append(cells, cell)
			}
		}
		weight := 0.0
		if len(spots) > 0 && spots[0].UseRate.Valid {
			weight = spots[0].UseRate.Value
		}
		candidates = append(candidates, candidate{heroID: string(champion.HeroID), weight: weight, cells: cells})
	}
	for _, final := range result.FinalPositions {
		cell := TftBoardCell(final.X, final.Y)
		if cell == "" {
			continue
		}
		matched := false
		for i := range candidates {
			if candidates[i].heroID != string(final.HeroID) {
				continue
			}
			matched = true
			found := false
			for _, value := range candidates[i].cells {
				if value == cell {
					found = true
					break
				}
			}
			if !found {
				candidates[i].cells = append(candidates[i].cells, cell)
			}
			break
		}
		if !matched {
			candidates = append(candidates, candidate{heroID: string(final.HeroID), cells: []string{cell}})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[j].weight < candidates[i].weight
	})
	taken := map[string]bool{}
	cells := map[string]string{}
	for _, item := range candidates {
		for _, value := range item.cells {
			if taken[value] {
				continue
			}
			taken[value] = true
			cells[item.heroID] = value
			break
		}
	}
	return cells
}

func ResetTftCaches() {
	tftProxyCache.reset()
	tftProxyInflight = newInflightGroup[any]()
	tftStaticRowsCache.reset()
	tftStaticRowInflight = newInflightGroup[[]map[string]any]()
	tftStaticIndexCache.reset()
	tftStaticIndexInflight = newInflightGroup[*tftStaticIndex]()
	tftLineupCache.reset()
	tftLineupInflight = newInflightGroup[LineupResult]()
	tftTrendCache.reset()
	tftTrendInflight = newInflightGroup[CompTrendsResult]()
	tftProxyGate.Lock()
	tftLastProxyAt = time.Time{}
	tftProxyGate.Unlock()
}
