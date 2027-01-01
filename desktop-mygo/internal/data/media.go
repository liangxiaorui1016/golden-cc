package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type MediaKind string

const (
	MediaEquip MediaKind = "equip"
	MediaHex   MediaKind = "hex"
	MediaTrait MediaKind = "trait"
	MediaHero  MediaKind = "hero"
)

type MediaMode string

const (
	MediaModeVideo   MediaMode = "video"
	MediaModeWebview MediaMode = "webview"
)

type MediaTarget struct {
	Mode   MediaMode `json:"mode"`
	URL    string    `json:"url"`
	Title  string    `json:"title"`
	Source string    `json:"source,omitempty"`
	Poster string    `json:"poster,omitempty"`
}

type CuratedVideo struct {
	Kind   MediaKind `json:"kind"`
	Name   string    `json:"name,omitempty"`
	ID     string    `json:"id,omitempty"`
	URL    string    `json:"url"`
	Title  string    `json:"title"`
	Source string    `json:"source,omitempty"`
	Poster string    `json:"poster,omitempty"`
}

type VideoHit struct {
	BVID            string `json:"bvid"`
	Title           string `json:"title"`
	Cover           string `json:"cover"`
	Author          string `json:"author"`
	Duration        string `json:"duration"`
	PlayCount       int    `json:"playCount"`
	PublishedAt     int    `json:"publishedAt"`
	DurationSeconds int    `json:"durationSeconds"`
	PageURL         string `json:"pageUrl"`
}

type VideoPlayback struct {
	URL     string `json:"url"`
	PageURL string `json:"pageUrl"`
}

var CuratedVideos = []CuratedVideo{}

var MediaKindLabels = map[MediaKind]string{
	MediaEquip: "装备",
	MediaHex:   "海克斯",
	MediaTrait: "羁绊",
	MediaHero:  "英雄",
}

var BilibiliAPI = "https://api.bilibili.com"

const (
	BilibiliUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	BilibiliCookieTTL = int64(30 * 60 * 1000)
	VideoLimit        = 6
)

var (
	htmlEntityStripRe  = regexp.MustCompile(`<[^>]*>`)
	multiSpaceRe       = regexp.MustCompile(`\s+`)
	nonMatchRunRe      = regexp.MustCompile(`[^a-z0-9\x{4e00}-\x{9fff}]+`)
	neutralPhraseRe    = regexp.MustCompile(`英雄联盟\s*[《「]?\s*云顶之弈\s*正版授权手游\s*[》」]?`)
	jccTitleRe         = regexp.MustCompile(`金铲铲|铲铲|端手互通`)
	tftTitleRe         = regexp.MustCompile(`(?i)云顶之弈|云顶|TFT|PBE|美测服?|测试服|端游云顶`)
	jccWeakRe          = regexp.MustCompile(`金铲铲|铲铲`)
	focusRejectRe      = regexp.MustCompile(`(?i)阵容|上分|冲分|运营|吃鸡|登顶|九五|赌狗|版本答案|梯度|T0`)
	bilibiliEntityRuns = []struct {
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
		{regexp.MustCompile(`(?i)&hellip;`), "…"},
		{regexp.MustCompile(`(?i)&mdash;`), "—"},
		{regexp.MustCompile(`(?i)&amp;`), "&"},
	}
	bilibiliDecimalRe = regexp.MustCompile(`&#(\d+);`)
	bilibiliHexRe     = regexp.MustCompile(`(?i)&#x([0-9a-f]+);`)
)

func MediaKindLabel(kind MediaKind) string {
	return MediaKindLabels[kind]
}

func BilibiliSearchURL(name string, label string) string {
	return "https://search.bilibili.com/video?keyword=" + encodeURIComponent(name+" 金铲铲 "+label)
}

func decodeHTMLEntities(raw string) string {
	text := raw
	for _, entity := range bilibiliEntityRuns {
		text = entity.re.ReplaceAllString(text, entity.value)
	}
	text = bilibiliDecimalRe.ReplaceAllStringFunc(text, func(match string) string {
		code := strings.TrimSuffix(strings.TrimPrefix(match, "&#"), ";")
		value, err := strconv.Atoi(code)
		if err != nil {
			return match
		}
		return string(rune(value))
	})
	text = bilibiliHexRe.ReplaceAllStringFunc(text, func(match string) string {
		code := strings.TrimSuffix(strings.TrimPrefix(match, "&#x"), ";")
		value, err := strconv.ParseInt(code, 16, 32)
		if err != nil {
			return match
		}
		return string(rune(value))
	})
	return text
}

func cleanTextOf(value any) string {
	text, ok := value.(string)
	if !ok {
		return ""
	}
	stripped := htmlEntityStripRe.ReplaceAllString(text, "")
	decoded := decodeHTMLEntities(stripped)
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(decoded, " "))
}

func httpsURL(value any) string {
	text, ok := value.(string)
	if !ok || text == "" {
		return ""
	}
	if strings.HasPrefix(text, "//") {
		return "https:" + text
	}
	return text
}

func jsParseInt(text string) (float64, bool) {
	trimmed := strings.TrimSpace(text)
	index := 0
	if index < len(trimmed) && (trimmed[index] == '+' || trimmed[index] == '-') {
		index++
	}
	start := index
	for index < len(trimmed) && trimmed[index] >= '0' && trimmed[index] <= '9' {
		index++
	}
	if index == start {
		return 0, false
	}
	parsed, err := strconv.ParseFloat(trimmed[:index], 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func bilibiliNumber(raw any) float64 {
	if value, ok := raw.(float64); ok {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return 0
		}
		return value
	}
	text := ""
	if raw != nil {
		text = textOf(raw)
	}
	parsed, ok := jsParseInt(text)
	if !ok {
		return 0
	}
	return parsed
}

func parseDurationText(raw string) float64 {
	parts := strings.Split(raw, ":")
	values := make([]float64, 0, len(parts))
	for _, part := range parts {
		parsed, ok := jsParseInt(part)
		if !ok {
			values = append(values, math.NaN())
			continue
		}
		values = append(values, parsed)
	}
	if len(values) == 2 {
		return values[0]*60 + values[1]
	}
	if len(values) == 3 {
		return values[0]*3600 + values[1]*60 + values[2]
	}
	return 0
}

func durationSecondsOf(raw string) int {
	value := parseDurationText(raw)
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return int(value)
}

func normalizeFullWidth(text string) string {
	var builder strings.Builder
	for _, char := range text {
		switch {
		case char >= 0xFF01 && char <= 0xFF5E:
			builder.WriteRune(char - 0xFEE0)
		case char == 0x3000:
			builder.WriteRune(' ')
		default:
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

func normalizeForMatch(raw string) string {
	return nonMatchRunRe.ReplaceAllString(strings.ToLower(normalizeFullWidth(raw)), "")
}

func stripNeutralPhrase(raw string) string {
	return neutralPhraseRe.ReplaceAllString(raw, "")
}

func isJccPlatform(titleRaw string, descriptionRaw string, tagRaw string) bool {
	title := stripNeutralPhrase(titleRaw)
	description := stripNeutralPhrase(descriptionRaw)
	tag := stripNeutralPhrase(tagRaw)
	jccTitle := jccTitleRe.MatchString(title)
	tftTitle := tftTitleRe.MatchString(title)
	if jccTitle && tftTitle {
		return false
	}
	if tftTitle {
		return false
	}
	if jccTitle {
		return true
	}
	weak := description + " " + tag
	return jccWeakRe.MatchString(weak) && !tftTitleRe.MatchString(weak)
}

func isItemFocused(title string, description string, tag string, kind MediaKind, name string) bool {
	if focusRejectRe.MatchString(title) {
		return false
	}
	normName := normalizeForMatch(name)
	normTitle := normalizeForMatch(title)
	if normName == "" || normTitle == "" {
		return false
	}
	if runeLength(normName) <= 2 {
		if !strings.Contains(normTitle, normName) {
			return false
		}
		return strings.Contains(normalizeForMatch(title+" "+description+" "+tag), normalizeForMatch(MediaKindLabel(kind)))
	}
	if strings.Contains(normTitle, normName) {
		return true
	}
	return runeLength(normName) >= 4 && strings.Contains(normTitle, headText(normName, 3))
}

func publishedAtOf(item map[string]any) float64 {
	if value, ok := item["pubdate"]; ok && value != nil {
		return bilibiliNumber(value)
	}
	return bilibiliNumber(item["senddate"])
}

func isAllowedVideo(raw any, kind MediaKind, name string, season *OfficialSeason) bool {
	item, ok := raw.(map[string]any)
	if !ok {
		return false
	}
	title := cleanTextOf(item["title"])
	description := cleanTextOf(item["description"])
	tag := cleanTextOf(item["tag"])
	if title == "" || !isJccPlatform(title, description, tag) {
		return false
	}
	if !isItemFocused(title, description, tag, kind, name) {
		return false
	}
	publishedAt := publishedAtOf(item)
	if publishedAt == 0 {
		return false
	}
	if season != nil && season.SeasonStartAt != "" {
		start, err := time.Parse("2006-01-02T15:04:05-07:00", headText(season.SeasonStartAt, 10)+"T00:00:00+08:00")
		if err == nil && time.Unix(int64(publishedAt), 0).UnixMilli() < start.UnixMilli() {
			return false
		}
	}
	haystack := title + " " + description + " " + tag
	if season != nil {
		for _, old := range season.OldSeasonNames {
			if runeLength(old) >= 2 && strings.Contains(haystack, old) {
				return false
			}
		}
	}
	if paid, ok := item["is_pay"].(bool); ok && paid {
		return false
	}
	if charged, ok := item["is_charge_video"].(bool); ok && charged {
		return false
	}
	if bilibiliNumber(item["is_pay"]) == 1 || bilibiliNumber(item["is_charge_video"]) == 1 {
		return false
	}
	durationSeconds := parseDurationText(cleanTextOf(item["duration"]))
	return durationSeconds >= 30 && durationSeconds <= 4*3600
}

func ParseVideoSearchResult(result []any) []VideoHit {
	hits := []VideoHit{}
	seen := map[string]bool{}
	for _, raw := range result {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		bvid, _ := item["bvid"].(string)
		cover := httpsURL(item["pic"])
		if bvid == "" || cover == "" || seen[bvid] {
			continue
		}
		title := cleanTextOf(item["title"])
		if title == "" {
			title = bvid
		}
		playCount := 0
		if value, ok := item["play"].(float64); ok {
			playCount = int(value)
		} else if parsed, ok := jsParseInt(textOf(playCountValue(item["play"]))); ok {
			playCount = int(parsed)
		}
		seen[bvid] = true
		duration := cleanTextOf(item["duration"])
		hits = append(hits, VideoHit{
			BVID:            bvid,
			Title:           title,
			Cover:           cover,
			Author:          firstNonEmpty(cleanTextOf(item["author"]), "B 站用户"),
			Duration:        duration,
			PlayCount:       playCount,
			PublishedAt:     int(publishedAtOf(item)),
			DurationSeconds: durationSecondsOf(duration),
			PageURL:         "https://www.bilibili.com/video/" + bvid + "/",
		})
	}
	return hits
}

func playCountValue(raw any) any {
	if raw == nil {
		return "0"
	}
	return raw
}

func FilterVideoSearchResults(result []any, kind MediaKind, name string, season *OfficialSeason) []VideoHit {
	allowed := make([]any, 0, len(result))
	for _, item := range result {
		if isAllowedVideo(item, kind, name, season) {
			allowed = append(allowed, item)
		}
	}
	return ParseVideoSearchResult(allowed)
}

type bilibiliCookieEntry struct {
	cookie string
	at     int64
}

var (
	bilibiliCookieMu    sync.Mutex
	bilibiliCookieCache *bilibiliCookieEntry
)

func bilibiliCookie(ctx context.Context) (string, error) {
	bilibiliCookieMu.Lock()
	if bilibiliCookieCache != nil && nowMs()-bilibiliCookieCache.at < BilibiliCookieTTL {
		value := bilibiliCookieCache.cookie
		bilibiliCookieMu.Unlock()
		return value, nil
	}
	bilibiliCookieMu.Unlock()
	var response struct {
		Code Number `json:"code"`
		Data struct {
			B3 string `json:"b_3"`
			B4 string `json:"b_4"`
		} `json:"data"`
	}
	err := FetchJSON(ctx, BilibiliAPI+"/x/frontend/finger/spi", FetchOptions{
		Headers: map[string]string{"User-Agent": BilibiliUserAgent},
	}, &response)
	if err != nil {
		if ctx.Err() != nil {
			return "", err
		}
		return "", nil
	}
	var parts []string
	if response.Code.Valid && response.Code.Value == 0 {
		if response.Data.B3 != "" {
			parts = append(parts, "buvid3="+response.Data.B3)
		}
		if response.Data.B4 != "" {
			parts = append(parts, "buvid4="+response.Data.B4)
		}
	}
	if len(parts) == 0 {
		return "", nil
	}
	cookie := strings.Join(parts, "; ")
	bilibiliCookieMu.Lock()
	bilibiliCookieCache = &bilibiliCookieEntry{cookie: cookie, at: nowMs()}
	bilibiliCookieMu.Unlock()
	return cookie, nil
}

func bilibiliHeaders(ctx context.Context, referer string) (map[string]string, error) {
	cookie, err := bilibiliCookie(ctx)
	if err != nil {
		return nil, err
	}
	headers := map[string]string{
		"User-Agent": BilibiliUserAgent,
		"Referer":    referer,
	}
	if cookie != "" {
		headers["Cookie"] = cookie
	}
	return headers, nil
}

func SearchVideos(ctx context.Context, kind MediaKind, name string, season *OfficialSeason) ([]VideoHit, error) {
	label := MediaKindLabel(kind)
	keyword := name + " 金铲铲 " + label
	link := fmt.Sprintf("%s/x/web-interface/search/type?search_type=video&keyword=%s&page=1&order=pubdate", BilibiliAPI, encodeURIComponent(keyword))
	headers, err := bilibiliHeaders(ctx, BilibiliSearchURL(name, label))
	if err != nil {
		return nil, err
	}
	var response struct {
		Code Number `json:"code"`
		Data struct {
			Result json.RawMessage `json:"result"`
		} `json:"data"`
	}
	if err := FetchJSON(ctx, link, FetchOptions{Headers: headers}, &response); err != nil {
		return nil, err
	}
	if !response.Code.Valid || response.Code.Value != 0 {
		return nil, errors.New("视频检索失败")
	}
	result := []any{}
	if isJSONArray(response.Data.Result) {
		_ = json.Unmarshal(response.Data.Result, &result)
	}
	hits := FilterVideoSearchResults(result, kind, name, season)
	if len(hits) > VideoLimit {
		hits = hits[:VideoLimit]
	}
	return hits, nil
}

func ResolveVideoPlayback(ctx context.Context, bvid string) (VideoPlayback, error) {
	pageURL := "https://www.bilibili.com/video/" + bvid + "/"
	headers, err := bilibiliHeaders(ctx, pageURL)
	if err != nil {
		return VideoPlayback{}, err
	}
	var view struct {
		Code Number `json:"code"`
		Data struct {
			Cid Number `json:"cid"`
		} `json:"data"`
	}
	viewLink := BilibiliAPI + "/x/web-interface/view?bvid=" + encodeURIComponent(bvid)
	if err := FetchJSON(ctx, viewLink, FetchOptions{Headers: headers}, &view); err != nil {
		return VideoPlayback{}, err
	}
	if !view.Code.Valid || view.Code.Value != 0 || !view.Data.Cid.Valid || view.Data.Cid.Value == 0 {
		return VideoPlayback{}, errors.New("视频信息读取失败")
	}
	playLink := fmt.Sprintf("%s/x/player/playurl?bvid=%s&cid=%s&qn=64&fnval=1&platform=html5&high_quality=1",
		BilibiliAPI, encodeURIComponent(bvid), jsNumberString(view.Data.Cid.Value))
	var play struct {
		Code Number `json:"code"`
		Data struct {
			Durl []struct {
				URL string `json:"url"`
			} `json:"durl"`
		} `json:"data"`
	}
	if err := FetchJSON(ctx, playLink, FetchOptions{Headers: headers}, &play); err != nil {
		return VideoPlayback{}, err
	}
	if play.Code.Valid && play.Code.Value == 0 && len(play.Data.Durl) > 0 && play.Data.Durl[0].URL != "" {
		return VideoPlayback{URL: play.Data.Durl[0].URL, PageURL: pageURL}, nil
	}
	return VideoPlayback{}, errors.New("视频地址解析失败")
}

func CuratedVideoFor(kind MediaKind, name string, id string, entries []CuratedVideo) *MediaTarget {
	for _, item := range entries {
		if item.Kind != kind {
			continue
		}
		matched := false
		if item.ID != "" && id != "" && item.ID == id {
			matched = true
		}
		if item.Name != "" && item.Name == name {
			matched = true
		}
		if !matched {
			continue
		}
		target := MediaTarget{
			Mode:   MediaModeVideo,
			URL:    item.URL,
			Title:  item.Title,
			Source: item.Source,
			Poster: item.Poster,
		}
		return &target
	}
	return nil
}

func curatedEntries(entries []CuratedVideo) []CuratedVideo {
	if entries == nil {
		return CuratedVideos
	}
	return entries
}

func VideoFor(kind MediaKind, name string, id string, entries ...CuratedVideo) MediaTarget {
	curated := CuratedVideoFor(kind, name, id, curatedEntries(entries))
	if curated != nil {
		return *curated
	}
	return MediaTarget{
		Mode:   MediaModeWebview,
		URL:    BilibiliSearchURL(name, MediaKindLabel(kind)),
		Title:  name + " · 视频讲解",
		Source: "B 站搜索",
	}
}
