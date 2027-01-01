package data

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func mediaSeasonFixture() *OfficialSeason {
	return &OfficialSeason{
		Mode:            "19",
		Season:          "S20",
		Channel:         "11",
		OfficialVersion: "19.19.4",
		SeasonName:      "棱彩音乐盛典",
		SeasonStartAt:   "2026-12-03",
		OldSeasonNames:  []string{"自然之力"},
		Heroes:          map[string]OfficialSeasonEntry{},
		Equips:          map[string]OfficialSeasonEntry{},
		Traits:          map[string]OfficialSeasonEntry{},
		Hexes:           map[string]OfficialSeasonEntry{},
	}
}

func TestBilibiliSearchURL(t *testing.T) {
	link := BilibiliSearchURL("石像鬼石板甲", "装备")
	want := "https://search.bilibili.com/video?keyword=" + encodeURIComponent("石像鬼石板甲 金铲铲 装备")
	if link != want {
		t.Fatalf("搜索页地址错误：%s", link)
	}
	if !strings.Contains(link, "%E7%9F%B3%E5%83%8F%E9%AC%BC%E7%9F%B3%E6%9D%BF%E7%94%B2") {
		t.Fatalf("中文未编码：%s", link)
	}
	if !strings.Contains(link, encodeURIComponent("金铲铲")) {
		t.Fatalf("标签未编码：%s", link)
	}
	if !strings.Contains(BilibiliSearchURL("升级咯！", "海克斯"), encodeURIComponent("升级咯！")) {
		t.Fatalf("感叹号应被编码")
	}
	if !strings.Contains(BilibiliSearchURL("A&B", "装备"), "A%26B") {
		t.Fatalf("& 应被编码")
	}
}

func TestMediaKindLabel(t *testing.T) {
	cases := map[MediaKind]string{
		MediaEquip: "装备",
		MediaHex:   "海克斯",
		MediaTrait: "羁绊",
		MediaHero:  "英雄",
	}
	for kind, want := range cases {
		if got := MediaKindLabel(kind); got != want {
			t.Fatalf("标签错误：%s → %q", kind, got)
		}
	}
}

func TestParseVideoSearchResult(t *testing.T) {
	hits := ParseVideoSearchResult([]any{
		map[string]any{
			"bvid":     "BV1A",
			"title":    `<em class="keyword">石像鬼石板甲</em> &amp; 讲解`,
			"pic":      "//i0.hdslb.com/cover-a.jpg",
			"author":   "作者&amp;A",
			"duration": "4:20",
			"play":     "12345",
			"pubdate":  float64(1798700000),
		},
		map[string]any{"bvid": "BV1A", "title": "重复条目", "pic": "//i0.hdslb.com/cover-a2.jpg", "author": "重复作者", "duration": "1:00", "play": float64(1)},
		map[string]any{"bvid": "BV1B", "title": "缺封面", "author": "作者B", "duration": "1:00", "play": float64(1)},
		map[string]any{"title": "缺 bvid", "pic": "//i0.hdslb.com/cover-c.jpg"},
		"不是对象",
	})
	if len(hits) != 1 {
		t.Fatalf("应只剩 1 条：%+v", hits)
	}
	hit := hits[0]
	if hit.Title != "石像鬼石板甲 & 讲解" {
		t.Fatalf("标题去标签/解实体错误：%q", hit.Title)
	}
	if hit.Cover != "https://i0.hdslb.com/cover-a.jpg" {
		t.Fatalf("封面协议补全错误：%q", hit.Cover)
	}
	if hit.Author != "作者&A" || hit.PlayCount != 12345 || hit.PublishedAt != 1798700000 {
		t.Fatalf("作者/播放/发布时间错误：%+v", hit)
	}
	if hit.DurationSeconds != 260 || hit.Duration != "4:20" {
		t.Fatalf("时长解析错误：%+v", hit)
	}
	if hit.PageURL != "https://www.bilibili.com/video/BV1A/" {
		t.Fatalf("页面地址错误：%q", hit.PageURL)
	}
	fallback := ParseVideoSearchResult([]any{
		map[string]any{"bvid": "BV9", "pic": "//i0.hdslb.com/c.jpg", "duration": "1:00:00"},
	})
	if len(fallback) != 1 || fallback[0].Title != "BV9" || fallback[0].Author != "B 站用户" {
		t.Fatalf("缺标题/作者兜底错误：%+v", fallback)
	}
	if fallback[0].DurationSeconds != 3600 {
		t.Fatalf("一小时时长解析错误：%d", fallback[0].DurationSeconds)
	}
}

func TestFilterVideoSearchResults(t *testing.T) {
	season := mediaSeasonFixture()
	start, err := time.Parse("2006-01-02T15:04:05-07:00", "2026-12-03T00:00:00+08:00")
	if err != nil {
		t.Fatalf("测试起始时间解析失败：%v", err)
	}
	afterStart := float64(start.Add(24 * time.Hour).Unix())
	beforeStart := float64(start.Add(-13 * 24 * time.Hour).Unix())
	base := map[string]any{
		"pic":      "//i0.hdslb.com/cover.jpg",
		"author":   "测试作者",
		"duration": "4:20",
		"play":     float64(1000),
		"pubdate":  afterStart,
	}
	item := func(bvid string, title string, tag string, extra map[string]any) map[string]any {
		out := map[string]any{"bvid": bvid, "title": title, "tag": tag}
		for key, value := range base {
			out[key] = value
		}
		for key, value := range extra {
			out[key] = value
		}
		return out
	}
	items := []any{
		item("BVGOOD", "金铲铲 石像鬼石板甲 装备讲解", "金铲铲之战,装备", nil),
		item("BVOLD", "金铲铲 石像鬼石板甲 装备讲解", "金铲铲之战", map[string]any{"pubdate": beforeStart}),
		item("BVTFT", "云顶之弈S20 石像鬼石板甲", "云顶之弈,金铲铲", nil),
		item("BVBOTH", "金铲铲 云顶 石像鬼石板甲", "金铲铲之战", nil),
		item("BVCOMP", "金铲铲推荐阵容 石像鬼石板甲", "金铲铲之战", nil),
		item("BVSEASON", "金铲铲 自然之力 石像鬼石板甲", "金铲铲之战", nil),
		item("BVPAY", "金铲铲 石像鬼石板甲 装备讲解", "金铲铲之战", map[string]any{"is_pay": float64(1)}),
		item("BVCHARGE", "金铲铲 石像鬼石板甲 装备讲解", "金铲铲之战", map[string]any{"is_charge_video": true}),
		item("BVDUR", "金铲铲 石像鬼石板甲 装备讲解", "金铲铲之战", map[string]any{"duration": "0:10"}),
		item("BVNEUTRAL", "石像鬼石板甲 装备讲解", "", map[string]any{"description": "英雄联盟云顶之弈正版授权手游《金铲铲之战》"}),
	}
	allowed := FilterVideoSearchResults(items, MediaEquip, "石像鬼石板甲", season)
	if len(allowed) != 2 || allowed[0].BVID != "BVGOOD" || allowed[1].BVID != "BVNEUTRAL" {
		t.Fatalf("装备筛选结果错误：%+v", allowed)
	}
	noSeason := FilterVideoSearchResults(items, MediaEquip, "石像鬼石板甲", nil)
	if len(noSeason) != 4 {
		t.Fatalf("无赛季约束时应多留 BVOLD 与 BVSEASON：%+v", noSeason)
	}
	if noSeason[1].BVID != "BVOLD" || noSeason[2].BVID != "BVSEASON" {
		t.Fatalf("无赛季约束结果顺序错误：%+v", noSeason)
	}
	shortItems := []any{
		item("BVSHORTCOMP", "金铲铲 主唱艾希 阵容", "金铲铲之战", nil),
		item("BVSHORT", "金铲铲 主唱 羁绊讲解", "金铲铲之战,羁绊", nil),
	}
	shortAllowed := FilterVideoSearchResults(shortItems, MediaTrait, "主唱", season)
	if len(shortAllowed) != 1 || shortAllowed[0].BVID != "BVSHORT" {
		t.Fatalf("短名称条目筛选错误：%+v", shortAllowed)
	}
	noFocus := FilterVideoSearchResults([]any{
		item("BVEMPTY", "金铲铲 石像鬼石板甲", "金铲铲之战", map[string]any{"description": ""}),
	}, MediaEquip, "", season)
	if len(noFocus) != 0 {
		t.Fatalf("空名称不应命中：%+v", noFocus)
	}
}

func TestVideoFor(t *testing.T) {
	entries := []CuratedVideo{
		{
			Kind:   MediaEquip,
			Name:   "石像鬼石板甲",
			URL:    "https://example.com/gargoyle.mp4",
			Title:  "石像鬼石板甲讲解",
			Source: "测试官方",
			Poster: "https://example.com/gargoyle.jpg",
		},
		{
			Kind:   MediaTrait,
			ID:     "trait-main-vocal",
			URL:    "https://example.com/main-vocal.mp4",
			Title:  "主唱讲解",
			Source: "测试官方",
		},
	}
	byName := VideoFor(MediaEquip, "石像鬼石板甲", "", entries...)
	if byName.Mode != MediaModeVideo || byName.URL != "https://example.com/gargoyle.mp4" || byName.Title != "石像鬼石板甲讲解" ||
		byName.Source != "测试官方" || byName.Poster != "https://example.com/gargoyle.jpg" {
		t.Fatalf("按名称命中错误：%+v", byName)
	}
	byID := VideoFor(MediaTrait, "任意名称", "trait-main-vocal", entries...)
	if byID.Mode != MediaModeVideo || byID.URL != "https://example.com/main-vocal.mp4" {
		t.Fatalf("按 id 命中错误：%+v", byID)
	}
	missKind := VideoFor(MediaEquip, "无关名称", "trait-main-vocal", entries...)
	if missKind.Mode != MediaModeWebview {
		t.Fatalf("跨类型不应命中：%+v", missKind)
	}
	fallback := VideoFor(MediaHex, "升级咯！", "")
	if fallback.Mode != MediaModeWebview || fallback.URL != BilibiliSearchURL("升级咯！", "海克斯") ||
		fallback.Title != "升级咯！ · 视频讲解" || fallback.Source != "B 站搜索" {
		t.Fatalf("兜底搜索错误：%+v", fallback)
	}
	traitFallback := VideoFor(MediaTrait, "主唱", "")
	if traitFallback.URL != BilibiliSearchURL("主唱", "羁绊") {
		t.Fatalf("羁绊兜底搜索错误：%q", traitFallback.URL)
	}
	if len(CuratedVideos) != 0 {
		t.Fatalf("内置逐条视频表当前应为空：%d", len(CuratedVideos))
	}
}

func TestSearchVideosAndPlayback(t *testing.T) {
	var searchCookie string
	var searchKeyword string
	var searchReferer string
	var viewHits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/x/frontend/finger/spi":
			_, _ = w.Write([]byte(`{"code":0,"data":{"b_3":"TEST-B3","b_4":"TEST-B4"}}`))
		case "/x/web-interface/search/type":
			searchCookie = r.Header.Get("Cookie")
			searchReferer = r.Header.Get("Referer")
			searchKeyword = r.URL.Query().Get("keyword")
			_, _ = w.Write([]byte(`{"code":0,"data":{"result":[
				{"bvid":"BV1TESTVID","title":"<em class=\"keyword\">石像鬼石板甲</em> &amp; 讲解","pic":"//i0.hdslb.com/bfs/archive/cover.jpg","author":"测试作者","duration":"4:20","play":"12345","pubdate":1798700000,"tag":"金铲铲之战,装备"},
				{"bvid":"BV1OTHER","title":"梦战百科 石像鬼外套","pic":"//i0.hdslb.com/bfs/archive/other.jpg","author":"其它游戏","duration":"1:00","play":999999,"pubdate":1798700000,"tag":"梦幻模拟战"}
			]}}`))
		case "/x/web-interface/view":
			viewHits++
			_, _ = w.Write([]byte(`{"code":0,"data":{"cid":123456}}`))
		case "/x/player/playurl":
			if r.URL.Query().Get("cid") != "123456" {
				t.Errorf("playurl cid 错误：%s", r.URL.Query().Get("cid"))
			}
			_, _ = w.Write([]byte(`{"code":0,"data":{"durl":[{"url":"https://example.com/demo.mp4"}]}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	previousAPI := BilibiliAPI
	BilibiliAPI = server.URL
	t.Cleanup(func() {
		BilibiliAPI = previousAPI
		bilibiliCookieMu.Lock()
		bilibiliCookieCache = nil
		bilibiliCookieMu.Unlock()
	})

	hits, err := SearchVideos(context.Background(), MediaEquip, "石像鬼石板甲", nil)
	if err != nil {
		t.Fatalf("视频检索失败：%v", err)
	}
	if searchCookie != "buvid3=TEST-B3; buvid4=TEST-B4" {
		t.Fatalf("游客 cookie 错误：%q", searchCookie)
	}
	if searchKeyword != "石像鬼石板甲 金铲铲 装备" {
		t.Fatalf("检索关键词错误：%q", searchKeyword)
	}
	if searchReferer != BilibiliSearchURL("石像鬼石板甲", "装备") {
		t.Fatalf("检索 Referer 错误：%q", searchReferer)
	}
	if len(hits) != 1 || hits[0].BVID != "BV1TESTVID" {
		t.Fatalf("检索结果错误：%+v", hits)
	}

	playback, err := ResolveVideoPlayback(context.Background(), "BV1TESTVID")
	if err != nil {
		t.Fatalf("直链解析失败：%v", err)
	}
	if playback.URL != "https://example.com/demo.mp4" || playback.PageURL != "https://www.bilibili.com/video/BV1TESTVID/" {
		t.Fatalf("直链解析结果错误：%+v", playback)
	}
	if viewHits != 1 {
		t.Fatalf("view 接口应请求 1 次：%d", viewHits)
	}
}

func TestSearchVideosFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/x/frontend/finger/spi":
			_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
		case "/x/web-interface/search/type":
			_, _ = w.Write([]byte(`{"code":-412,"message":"blocked"}`))
		case "/x/web-interface/view":
			_, _ = w.Write([]byte(`{"code":0,"data":{}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	previousAPI := BilibiliAPI
	BilibiliAPI = server.URL
	t.Cleanup(func() {
		BilibiliAPI = previousAPI
		bilibiliCookieMu.Lock()
		bilibiliCookieCache = nil
		bilibiliCookieMu.Unlock()
	})
	if _, err := SearchVideos(context.Background(), MediaEquip, "石像鬼石板甲", nil); err == nil || err.Error() != "视频检索失败" {
		t.Fatalf("非 0 code 应报指定错误：%v", err)
	}
	if _, err := ResolveVideoPlayback(context.Background(), "BV1X"); err == nil || err.Error() != "视频信息读取失败" {
		t.Fatalf("缺 cid 应报指定错误：%v", err)
	}
}

func TestBilibiliCookieCacheAndFallback(t *testing.T) {
	var spiHits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		spiHits++
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	previousAPI := BilibiliAPI
	BilibiliAPI = server.URL
	t.Cleanup(func() {
		BilibiliAPI = previousAPI
		bilibiliCookieMu.Lock()
		bilibiliCookieCache = nil
		bilibiliCookieMu.Unlock()
	})
	cookie, err := bilibiliCookie(context.Background())
	if err != nil {
		t.Fatalf("取游客 cookie 失败应降级：%v", err)
	}
	if cookie != "" {
		t.Fatalf("失败时 cookie 应为空：%q", cookie)
	}
	if spiHits == 0 {
		t.Fatalf("应尝试请求 spi")
	}
}

func TestMediaJSONRoundTrip(t *testing.T) {
	target := VideoFor(MediaHex, "升级咯！", "")
	data, err := json.Marshal(target)
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	var restored MediaTarget
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("反序列化失败：%v", err)
	}
	if restored != target {
		t.Fatalf("往返结果不一致：%+v", restored)
	}
	if !strings.Contains(string(data), `"mode":"webview"`) {
		t.Fatalf("mode 字段名错误：%s", data)
	}
}
