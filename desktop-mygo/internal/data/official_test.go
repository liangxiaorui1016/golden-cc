package data

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type testKV struct {
	mu   sync.Mutex
	data map[string]string
}

func newTestKV() *testKV {
	return &testKV{data: map[string]string{}}
}

func (k *testKV) Get(key string) (string, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	value, ok := k.data[key]
	return value, ok
}

func (k *testKV) Set(key string, value string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.data[key] = value
	return nil
}

func (k *testKV) Delete(key string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.data, key)
	return nil
}

func resetOfficialState(kv KV) {
	SetStorage(kv)
	ResetOfficialSeasonCache()
}

func restoreURLs(t *testing.T) {
	basic, version, base, list, detail := BasicConfigURL, VersionConfigURL, GtimgJSBase, NewsListURL, NewsDetailURL
	t.Cleanup(func() {
		BasicConfigURL = basic
		VersionConfigURL = version
		GtimgJSBase = base
		NewsListURL = list
		NewsDetailURL = detail
	})
}

func sampleSeasonFixture(seasonName string) *OfficialSeason {
	return &OfficialSeason{
		Mode:            "19",
		Season:          "S20",
		Channel:         "11",
		OfficialVersion: "19.19.4",
		SeasonName:      seasonName,
		SeasonStartAt:   "2026-12-03",
		OldSeasonNames:  []string{"自然之力"},
		Heroes: map[string]OfficialSeasonEntry{
			"17553": {
				"id":          "17553",
				"name":        "娑娜",
				"picture":     "https://game.gtimg.cn/images/sona.png",
				"icon":        "https://game.gtimg.cn/images/sona.png",
				"price":       float64(5),
				"class":       "364",
				"species":     "513",
				"skillDesc":   "被动：无法攻击。",
				"heroPaint":   "不应进入精简快照的超长技能描述",
				"skillName":   "能量和弦",
				"unusedField": "裁剪字段",
			},
		},
		Equips: map[string]OfficialSeasonEntry{
			"2022": {"id": "2022", "name": "蓝霸符", "picture": "https://game.gtimg.cn/images/equip-2022.png", "type": "成型装备"},
		},
		Traits: map[string]OfficialSeasonEntry{
			"85760102": {"id": "85760102", "name": "爵士乐", "picture": "https://game.gtimg.cn/images/trait-85760102.png", "checkId": "364", "level": float64(2)},
		},
		Hexes: map[string]OfficialSeasonEntry{
			"3008": {"id": "3008", "name": "升级咯！", "icon": "https://game.gtimg.cn/images/hex-3008.png", "level": "3", "desc": "即刻获得 8 经验值"},
		},
	}
}

func TestParseBasicConfig(t *testing.T) {
	text := `(function(){ var mode = '19'
  var season = 'S20'
  var channel = '11';
  var lineup_url = {
    'Mode19_S20':` + "`https://game.gtimg.cn/lineupJson/m20/${channel}/19/lineup_detail_total.json`" + `,
    'Mode11_S100030':` + "`https://game.gtimg.cn/lineupJson/m100030/11/${channel}/lineup_detail_total.json`" + `,
    'other': 'not-a-lineup'
  } })();`
	config := ParseBasicConfig(text)
	if config.Mode != "19" || config.Season != "S20" || config.Channel != "11" {
		t.Fatalf("基础配置变量解析错误：%+v", config)
	}
	if len(config.LineupURLs) != 2 {
		t.Fatalf("阵容地址条数应为 2，实际 %d：%v", len(config.LineupURLs), config.LineupURLs)
	}
	want := "https://game.gtimg.cn/lineupJson/m20/${channel}/19/lineup_detail_total.json"
	if config.LineupURLs["Mode19_S20"] != want {
		t.Fatalf("Mode19_S20 阵容地址错误：%q", config.LineupURLs["Mode19_S20"])
	}
	empty := ParseBasicConfig("var nothing = 1;")
	if empty.Mode != "" || len(empty.LineupURLs) != 0 {
		t.Fatalf("空基础配置应为零值：%+v", empty)
	}
}

func TestParseBasicSnapshot(t *testing.T) {
	now := int64(2_000_000)
	config := BasicConfig{
		Mode:       "19",
		Season:     "S20",
		Channel:    "11",
		LineupURLs: map[string]string{"Mode19_S20": "https://example.com/lineup.json"},
	}
	raw, err := json.Marshal(basicSnapshotFile{V: 1, SavedAt: now, Config: config})
	if err != nil {
		t.Fatalf("序列化基础快照失败：%v", err)
	}
	restored := parseBasicSnapshot(string(raw), now+1000)
	if restored == nil {
		t.Fatalf("有效快照应能还原")
	}
	if restored.Mode != "19" || restored.Season != "S20" || restored.Channel != "11" {
		t.Fatalf("还原字段错误：%+v", restored)
	}
	if restored.LineupURLs["Mode19_S20"] != "https://example.com/lineup.json" {
		t.Fatalf("还原阵容地址错误：%v", restored.LineupURLs)
	}
	if parseBasicSnapshot(string(raw), now+BasicStorageTTLMs+1) != nil {
		t.Fatalf("过期快照应拒绝")
	}
	if parseBasicSnapshot(string(raw), now-clockSkewToleranceMs+1000) == nil {
		t.Fatalf("时钟偏差在容忍范围内应保留")
	}
	if parseBasicSnapshot(string(raw), now-clockSkewToleranceMs-1) != nil {
		t.Fatalf("时钟倒挂超限应拒绝")
	}
	if parseBasicSnapshot("{not-json", now) != nil {
		t.Fatalf("坏 JSON 应拒绝")
	}
	if parseBasicSnapshot("", now) != nil {
		t.Fatalf("空串应拒绝")
	}
	for _, bad := range []string{
		`{"v":2,"savedAt":2000000,"config":{"mode":"19","season":"S20","lineupUrls":{}}}`,
		`{"v":1,"savedAt":"2000000","config":{"mode":"19","season":"S20","lineupUrls":{}}}`,
		`{"v":1,"savedAt":2000000,"config":{"mode":"","season":"S20","lineupUrls":{}}}`,
		`{"v":1,"savedAt":2000000,"config":{"mode":"19","season":19,"lineupUrls":{}}}`,
		`{"v":1,"savedAt":2000000,"config":{"mode":"19","season":"S20"}}`,
		`{"v":1,"savedAt":2000000}`,
	} {
		if parseBasicSnapshot(bad, now+1000) != nil {
			t.Fatalf("非法基础快照应拒绝：%s", bad)
		}
	}
}

func TestOfficialSeasonSnapshotSlim(t *testing.T) {
	season := sampleSeasonFixture("棱彩音乐盛典")
	raw := SerializeOfficialSeasonSnapshot(season, 1_000_000)
	if strings.Contains(raw, "超长技能描述") {
		t.Fatalf("精简快照不应包含大字段：%s", raw)
	}
	if strings.Contains(raw, "unusedField") {
		t.Fatalf("精简快照不应包含非白名单字段：%s", raw)
	}
	if strings.Contains(raw, "heroPaint") {
		t.Fatalf("精简快照不应包含 heroPaint：%s", raw)
	}
	restored := ParseOfficialSeasonSnapshot(raw, 1_001_000, SeasonStorageTTLMs)
	if restored == nil {
		t.Fatalf("有效快照应能还原")
	}
	if restored.SeasonName != "棱彩音乐盛典" {
		t.Fatalf("赛季名错误：%q", restored.SeasonName)
	}
	hero := restored.Heroes["17553"]
	if hero == nil {
		t.Fatalf("英雄 17553 丢失")
	}
	if hero.Str("icon") != "https://game.gtimg.cn/images/sona.png" {
		t.Fatalf("icon 归一化错误：%q", hero.Str("icon"))
	}
	if hero.Num("price") != 5 {
		t.Fatalf("price 未保留：%v", hero.Num("price"))
	}
	if hero.Str("skillDesc") != "被动：无法攻击。" {
		t.Fatalf("skillDesc 未保留：%q", hero.Str("skillDesc"))
	}
	if restored.SeasonStartAt != "2026-12-03" || len(restored.OldSeasonNames) != 1 {
		t.Fatalf("赛季附加字段丢失：%+v", restored)
	}
	if ParseOfficialSeasonSnapshot("{not-json", 1_001_000, SeasonStorageTTLMs) != nil {
		t.Fatalf("坏 JSON 应拒绝")
	}
	if ParseOfficialSeasonSnapshot("", 1_001_000, SeasonStorageTTLMs) != nil {
		t.Fatalf("空串应拒绝")
	}
	if ParseOfficialSeasonSnapshot(raw, 1_000_000+SeasonStorageTTLMs+1, SeasonStorageTTLMs) != nil {
		t.Fatalf("过期快照应拒绝")
	}
	if ParseOfficialSeasonSnapshot(raw, 1_000_000+SeasonStorageTTLMs-1000, SeasonStorageTTLMs) == nil {
		t.Fatalf("未过期快照应保留")
	}
	emptyHeroes := sampleSeasonFixture("棱彩音乐盛典")
	emptyHeroes.Heroes = map[string]OfficialSeasonEntry{}
	emptyRaw := SerializeOfficialSeasonSnapshot(emptyHeroes, 1_000_000)
	if !strings.Contains(emptyRaw, `"heroes":{}`) {
		t.Fatalf("空英雄应保留空对象：%s", emptyRaw)
	}
	if ParseOfficialSeasonSnapshot(emptyRaw, 1_001_000, SeasonStorageTTLMs) != nil {
		t.Fatalf("空英雄快照应拒绝")
	}
	missingMode := `{"v":1,"savedAt":1000000,"season":{"season":"S20","channel":"11","officialVersion":"19.19.4","seasonName":"x","heroes":{"1":{"id":"1","name":"a"}},"equips":{},"traits":{},"hexes":{}}}`
	if ParseOfficialSeasonSnapshot(missingMode, 1_001_000, SeasonStorageTTLMs) != nil {
		t.Fatalf("缺 mode 的快照应拒绝")
	}
	arrayHeroes := `{"v":1,"savedAt":1000000,"season":{"mode":"19","season":"S20","channel":"11","officialVersion":"19.19.4","seasonName":"x","heroes":[],"equips":{},"traits":{},"hexes":{}}}`
	if ParseOfficialSeasonSnapshot(arrayHeroes, 1_001_000, SeasonStorageTTLMs) != nil {
		t.Fatalf("heroes 为数组的快照应拒绝")
	}
}

func TestNewsSign(t *testing.T) {
	got := NewsSign(1700000000)
	if got != "3e06467dbc0740a71310fa0b57c7ea16" {
		t.Fatalf("公告签名错误：%s", got)
	}
}

func TestHTMLToText(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"空串", "", ""},
		{"段落与换行", "<p>亲爱的弈士：</p><p>&nbsp;</p><p>修复了问题</p>", "亲爱的弈士：\n\n修复了问题"},
		{"脚本样式剔除", "<p>正文</p><script>var a = 1;</script><style>.x{color:red}</style><p>结尾</p>", "正文\n结尾"},
		{"换行标签", "第一行<br/>第二行<br>第三行", "第一行\n第二行\n第三行"},
		{"列表", "<ul><li>一</li><li>二</li></ul>", "一\n\n二"},
		{"实体解码", "<p>&lt;a&gt; &amp; &quot;b&quot; &#39;c&#39; &ldquo;d&rdquo; &hellip; &mdash;</p>", "<a> & \"b\" 'c' “d” … —"},
		{"箭头与数字实体", "<p>&rArr; &#8658; &#x21D2; &times; &deg;</p>", "⇒ ⇒ ⇒ × °"},
		{"多空行折叠", "<p>甲</p><p></p><p></p><p></p><p>乙</p>", "甲\n\n乙"},
		{"行内空白规整", "<p>甲   乙\t\t丙　丁</p>", "甲 乙 丙 丁"},
	}
	for _, item := range cases {
		if got := HTMLToText(item.raw); got != item.want {
			t.Fatalf("%s：应为 %q，实际 %q", item.name, item.want, got)
		}
	}
}

func TestFetchOfficialNews(t *testing.T) {
	var gotQuery string
	var gotReferer string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		gotReferer = r.Header.Get("Referer")
		_, _ = w.Write([]byte(`{"status":0,"data":{"total":621,"items":[
			{"iDocID":"10349703497866502546","sTitle":"《金铲铲之战》1月1日更新 问题修复公告","sAuthor":"金铲铲官号","sCreated":"2027-01-01 11:34:17","sIdxTime":"2027-01-01 11:35:11"},
			{"iDocID":123,"sTitle":"第二篇"}
		]}}`))
	}))
	defer server.Close()
	restoreURLs(t)
	NewsListURL = server.URL
	result, err := FetchOfficialNews(context.Background(), 20, 5)
	if err != nil {
		t.Fatalf("拉公告列表失败：%v", err)
	}
	if gotQuery != "serviceId=283&source=JK_gw&tagids=116054&typeids=1,2&logic=and&start=20&limit=5" {
		t.Fatalf("公告列表查询串不符：%s", gotQuery)
	}
	if gotReferer != "https://jcc.qq.com/" {
		t.Fatalf("公告列表 Referer 不符：%s", gotReferer)
	}
	if result.Total == nil || *result.Total != 621 {
		t.Fatalf("total 解析错误：%v", result.Total)
	}
	if result.Start != 20 || result.Limit != 5 {
		t.Fatalf("分页回填错误：%d/%d", result.Start, result.Limit)
	}
	if len(result.Items) != 2 {
		t.Fatalf("公告条数错误：%d", len(result.Items))
	}
	first := result.Items[0]
	if first.ID != "10349703497866502546" || first.Author != "金铲铲官号" || first.Created != "2027-01-01 11:34:17" || first.PublishTime != "2027-01-01 11:35:11" {
		t.Fatalf("公告字段错误：%+v", first)
	}
	if result.Items[1].ID != "123" || result.Items[1].Author != "" || result.Items[1].Created != "" {
		t.Fatalf("数字 id 与缺字段处理错误：%+v", result.Items[1])
	}
}

func TestFetchOfficialNewsDetail(t *testing.T) {
	var gotQuery string
	var gotReferer string
	var gotOrigin string
	var payload string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		gotReferer = r.Header.Get("Referer")
		gotOrigin = r.Header.Get("Origin")
		_, _ = w.Write([]byte(payload))
	}))
	defer server.Close()
	restoreURLs(t)
	NewsDetailURL = server.URL

	payload = `{"status":0,"data":[{"sTitle":"更新公告","sAuthor":"官号","sCreated":"2027-01-01 11:34:17","sIdxTime":"2027-01-01 11:35:11","sContent":"<p>亲爱的弈士：</p><p>修复了&ldquo;闪退&rdquo;问题</p>"}]}`
	detail, err := FetchOfficialNewsDetail(context.Background(), "10349703497866502546")
	if err != nil {
		t.Fatalf("拉公告正文失败：%v", err)
	}
	if gotReferer != "https://jcc.qq.com/" || gotOrigin != "https://jcc.qq.com" {
		t.Fatalf("公告正文请求头不符：%s / %s", gotReferer, gotOrigin)
	}
	if !strings.Contains(gotQuery, "ibiz=283&source=JK_gw&subBiz=0") || !strings.Contains(gotQuery, "id=10349703497866502546&detailFlag=1") {
		t.Fatalf("公告正文查询串不符：%s", gotQuery)
	}
	var timestamp int64
	var sign string
	for _, pair := range strings.Split(gotQuery, "&") {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			continue
		}
		if parts[0] == "t" {
			if parsed, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
				timestamp = parsed
			}
		}
		if parts[0] == "sign" {
			sign = parts[1]
		}
	}
	if timestamp == 0 || sign == "" {
		t.Fatalf("公告正文缺少 t/sign：%s", gotQuery)
	}
	if sign != NewsSign(timestamp) {
		t.Fatalf("公告正文签名不符：%s", sign)
	}
	if detail.ID != "10349703497866502546" || detail.Title != "更新公告" || detail.Author != "官号" {
		t.Fatalf("公告正文字段错误：%+v", detail)
	}
	if detail.Text != "亲爱的弈士：\n修复了“闪退”问题" {
		t.Fatalf("公告正文文本转换错误：%q", detail.Text)
	}
	if !strings.Contains(detail.HTML, "<p>亲爱的弈士：</p>") {
		t.Fatalf("公告正文原始 HTML 错误：%q", detail.HTML)
	}

	payload = `{"status":0,"data":{"sTitle":"对象形态","sContent":"<p>正文</p>"}}`
	objectForm, err := FetchOfficialNewsDetail(context.Background(), "1")
	if err != nil {
		t.Fatalf("对象形态正文解析失败：%v", err)
	}
	if objectForm.Title != "对象形态" || objectForm.Text != "正文" {
		t.Fatalf("对象形态字段错误：%+v", objectForm)
	}

	payload = `{"status":0,"data":[]}`
	if _, err := FetchOfficialNewsDetail(context.Background(), "1"); err == nil || err.Error() != "公告不存在或已下线" {
		t.Fatalf("空公告应报指定错误：%v", err)
	}
	payload = `{"status":0,"data":null}`
	if _, err := FetchOfficialNewsDetail(context.Background(), "1"); err == nil || err.Error() != "公告不存在或已下线" {
		t.Fatalf("空公告应报指定错误：%v", err)
	}
}

const lineupFixture = `{"time":"2026-12-29 15:27:37","lineup_list":[
 {"id":"9001","author":"官方","rel_time":"2026-12-28","like":"12","mode_type":"1","channel":"11",
  "detail":"{\"line_name\":\"【爵士拼多多-金克丝】\",\"shareCode\":\"CODE-A\",\"hexbuff\":{\"recomm\":\"20629\",\"replace\":\"10631\"},\"levelMap\":{\"9\":[{\"hero_id\":\"13557\",\"equipment_id\":\"2022\",\"location\":\"1,2\"}]}}"},
 {"id":"9002","author":"官方","name":"原始名称","detail":"{}"},
 {"id":"9003","author":"官方","detail":""}
]}`

func TestLoadOfficialLineups(t *testing.T) {
	var lineupHits int
	var lineupPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/basicConfig.js":
			_, _ = w.Write([]byte("var mode = '19'\nvar season = 'S20'\nvar channel = '11';\nvar lineup_url = { 'Mode19_S20':`http://" + r.Host + "/lineupJson/${channel}/lineup_detail_total.json` };"))
		case "/lineupJson/11/lineup_detail_total.json":
			lineupHits++
			lineupPath = r.URL.Path
			_, _ = w.Write([]byte(lineupFixture))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	restoreURLs(t)
	resetOfficialState(newTestKV())
	t.Cleanup(ResetOfficialSeasonCache)
	BasicConfigURL = server.URL + "/basicConfig.js"

	result, err := LoadOfficialLineups(context.Background())
	if err != nil {
		t.Fatalf("拉官方阵容失败：%v", err)
	}
	if lineupHits != 1 {
		t.Fatalf("阵容接口应请求 1 次，实际 %d 次", lineupHits)
	}
	if lineupPath != "/lineupJson/11/lineup_detail_total.json" {
		t.Fatalf("${channel} 未替换：%s", lineupPath)
	}
	if result.Time != "2026-12-29 15:27:37" {
		t.Fatalf("time 字段错误：%q", result.Time)
	}
	if len(result.Items) != 3 {
		t.Fatalf("阵容条数错误：%d", len(result.Items))
	}
	first := result.Items[0]
	if first.ID != "9001" || first.Name != "【爵士拼多多-金克丝】" || first.ShareCode != "CODE-A" {
		t.Fatalf("首条阵容字段错误：%+v", first)
	}
	if first.Author != "官方" || first.RelTime != "2026-12-28" || first.ModeType != "1" || first.Channel != "11" {
		t.Fatalf("首条阵容附加字段错误：%+v", first)
	}
	if first.Like.String() != "12" {
		t.Fatalf("like 应原样保留字符串：%+v", first.Like)
	}
	if units := first.Detail.LevelMap["9"]; len(units) != 1 || units[0].HeroID != "13557" || units[0].EquipmentID != "2022" {
		t.Fatalf("detail.levelMap 解析错误：%+v", first.Detail.LevelMap)
	}
	if first.Detail.Hexbuff.Recomm != "20629" {
		t.Fatalf("detail.hexbuff 解析错误：%+v", first.Detail.Hexbuff)
	}
	if result.Items[1].Name != "原始名称" {
		t.Fatalf("detail 无名时应用原始 name：%q", result.Items[1].Name)
	}
	if result.Items[2].Name != "阵容 9003" {
		t.Fatalf("都无名称时应用兜底名：%q", result.Items[2].Name)
	}
	if _, err := LoadOfficialLineups(context.Background()); err != nil {
		t.Fatalf("缓存读取失败：%v", err)
	}
	if lineupHits != 1 {
		t.Fatalf("命中缓存不应再请求，实际 %d 次", lineupHits)
	}
}

func seasonServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/basicConfig.js":
			_, _ = w.Write([]byte("var mode = '19'\nvar season = 'S20'\nvar channel = '11';\nvar lineup_url = { 'Mode19_S20':`http://" + r.Host + "/lineupJson/${channel}/lineup_detail_total.json` };"))
		case "/versiondataconfig.js":
			_, _ = w.Write([]byte(versionConfigFixture()))
		case "/js/19/chess.js":
			_, _ = w.Write([]byte(`{"version":"19.19.4","data":{"17553":{"id":"17553","name":"伊莉丝","price":"1","picture":"https://game.gtimg.cn/images/hero.png","skillDesc":"技能"},"broken":{"name":"缺 id"}}}`))
		case "/js/19/equip.js":
			_, _ = w.Write([]byte(`{"version":"19.19.4","data":[{"id":"2022","name":"蓝霸符","picture":"https://game.gtimg.cn/images/equip.png","icon":"https://game.gtimg.cn/images/equip-icon.png"}]}`))
		case "/js/19/trait.js":
			_, _ = w.Write([]byte(`{"data":{"85760102":{"id":"85760102","name":"爵士乐","icon":"https://game.gtimg.cn/images/trait.png","checkId":"364","level":2}}}`))
		case "/js/19/hex.js":
			_, _ = w.Write([]byte(`{"data":{"3008":{"id":"3008","name":"升级咯！","icon":"https://game.gtimg.cn/images/hex.png","desc":"即刻获得 8 经验值","level":"3"}}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	return server
}

func versionConfigFixture() string {
	entries := []map[string]any{
		{"mode": "16", "season": "S20", "version": "16.1", "name": "大橘大利", "version_start_time": "2026-12-20", "is_newest_version": 0, "herourl": "/16/chess.js"},
		{"mode": "19", "season": "S19", "version": "19.19.1", "name": "自然之力", "version_start_time": "", "is_newest_version": 0, "herourl": "/19/s19/chess.js"},
		{"mode": "19", "season": "S20", "version": "19.19.3", "name": "棱彩音乐盛典", "version_start_time": "2026-12-16", "is_newest_version": 0, "herourl": "/19/chess.js", "equipurl": "/19/equip.js", "traiturl": "/19/trait.js", "hexurl": "/19/hex.js"},
		{"mode": "19", "season": "S20", "version": "19.19.4", "name": "棱彩音乐盛典", "version_start_time": "2026-12-23", "is_newest_version": 1, "herourl": "/19/chess.js", "equipurl": "/19/equip.js", "traiturl": "/19/trait.js", "hexurl": "/19/hex.js"},
	}
	data, err := json.Marshal(entries)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func TestLoadOfficialSeasonNetwork(t *testing.T) {
	server := seasonServer(t)
	defer server.Close()
	restoreURLs(t)
	kv := newTestKV()
	resetOfficialState(kv)
	t.Cleanup(ResetOfficialSeasonCache)
	BasicConfigURL = server.URL + "/basicConfig.js"
	VersionConfigURL = server.URL + "/versiondataconfig.js"
	GtimgJSBase = server.URL + "/js"

	season, err := LoadOfficialSeason(context.Background(), false)
	if err != nil {
		t.Fatalf("加载官方赛季失败：%v", err)
	}
	if season.Mode != "19" || season.Season != "S20" || season.Channel != "11" {
		t.Fatalf("赛季来源字段错误：%+v", season)
	}
	if season.OfficialVersion != "19.19.4" || season.SeasonName != "棱彩音乐盛典" {
		t.Fatalf("赛季版本字段错误：%+v", season)
	}
	if season.SeasonStartAt != "2026-12-16" {
		t.Fatalf("赛季开始日应取同赛季最早日期：%q", season.SeasonStartAt)
	}
	if len(season.OldSeasonNames) != 1 || season.OldSeasonNames[0] != "自然之力" {
		t.Fatalf("旧赛季名错误：%v", season.OldSeasonNames)
	}
	if len(season.Heroes) != 1 {
		t.Fatalf("缺 id 的行走漏：%v", season.Heroes)
	}
	hero := season.Heroes["17553"]
	if hero.Name() != "伊莉丝" || hero.Str("picture") != "https://game.gtimg.cn/images/hero.png" {
		t.Fatalf("英雄字段错误：%v", hero)
	}
	if hero.Str("icon") != "https://game.gtimg.cn/images/hero.png" {
		t.Fatalf("缺 icon 时应回填 picture：%q", hero.Str("icon"))
	}
	if season.HeroPicture("7553") != "https://game.gtimg.cn/images/hero.png" {
		t.Fatalf("heroId → 官方 id 映射错误：%q", season.HeroPicture("7553"))
	}
	if len(season.Equips) != 1 || season.EquipPicture("2022") != "https://game.gtimg.cn/images/equip.png" {
		t.Fatalf("装备数组形态解析错误：%v", season.Equips)
	}
	if season.Traits["85760102"].Str("picture") != "" || season.Traits["85760102"].Str("icon") != "https://game.gtimg.cn/images/trait.png" {
		t.Fatalf("缺 picture 时应保持空并回填 icon：%v", season.Traits["85760102"])
	}
	if season.TraitPicture("85760102") != "https://game.gtimg.cn/images/trait.png" {
		t.Fatalf("羁绊图错误：%q", season.TraitPicture("85760102"))
	}
	if season.HexPicture("3008") != "https://game.gtimg.cn/images/hex.png" {
		t.Fatalf("海克斯图错误：%q", season.HexPicture("3008"))
	}
	if entry := SeasonEntry(season, SeasonKindHex, "3008"); entry == nil || entry.Name() != "升级咯！" {
		t.Fatalf("SeasonEntry 查找错误：%v", entry)
	}
	if entry := SeasonEntry(season, SeasonKindHero, "17553"); entry == nil || OfficialHeroID("7553") != "17553" {
		t.Fatalf("SeasonEntry/OfficialHeroID 错误：%v", entry)
	}

	raw, ok := kv.Get(OfficialSeasonStorageKey)
	if !ok || raw == "" {
		t.Fatalf("赛季快照未写入 KV")
	}
	if restored := ParseOfficialSeasonSnapshot(raw, nowMs(), SeasonStorageTTLMs); restored == nil || restored.SeasonName != "棱彩音乐盛典" {
		t.Fatalf("写入 KV 的快照无法还原：%s", raw)
	}
	rawBasic, ok := kv.Get(BasicConfigStorageKey)
	if !ok || rawBasic == "" {
		t.Fatalf("基础配置未写入 KV")
	}
	if parsed := parseBasicSnapshot(rawBasic, nowMs()); parsed == nil || parsed.Mode != "19" {
		t.Fatalf("写入 KV 的基础配置无法还原：%s", rawBasic)
	}

	snapshot, err := LoadOfficialSeason(context.Background(), true)
	if err != nil {
		t.Fatalf("强制刷新失败：%v", err)
	}
	if snapshot.OfficialVersion != "19.19.4" {
		t.Fatalf("强制刷新结果错误：%+v", snapshot)
	}
}

func TestLoadOfficialSeasonHydrate(t *testing.T) {
	var hits int
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	restoreURLs(t)
	kv := newTestKV()
	_ = kv.Set(OfficialSeasonStorageKey, SerializeOfficialSeasonSnapshot(sampleSeasonFixture("本地快照赛季"), nowMs()))
	resetOfficialState(kv)
	t.Cleanup(ResetOfficialSeasonCache)
	BasicConfigURL = server.URL
	VersionConfigURL = server.URL
	GtimgJSBase = server.URL

	season, err := LoadOfficialSeason(context.Background(), false)
	if err != nil {
		t.Fatalf("本地快照应立即可用：%v", err)
	}
	if season.SeasonName != "本地快照赛季" {
		t.Fatalf("本地快照赛季名错误：%q", season.SeasonName)
	}
	if season.HeroPicture("7553") != "https://game.gtimg.cn/images/sona.png" {
		t.Fatalf("本地快照图片映射错误：%q", season.HeroPicture("7553"))
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		current := hits
		mu.Unlock()
		if current > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("重启后应后台刷新一次网络数据")
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	if hydrated := HydrateOfficialSeason(); hydrated == nil || hydrated.SeasonName != "本地快照赛季" {
		t.Fatalf("HydrateOfficialSeason 应返回已有缓存：%v", hydrated)
	}
	if got := HydrateOfficialSeason(); got != season {
		t.Fatalf("已有缓存不应被覆盖")
	}
}

func TestBasicConfigStorageReuse(t *testing.T) {
	var hits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write([]byte("var mode = '19'\nvar season = 'S20'\nvar channel = '11';"))
	}))
	defer server.Close()
	restoreURLs(t)
	kv := newTestKV()
	resetOfficialState(kv)
	t.Cleanup(ResetOfficialSeasonCache)
	BasicConfigURL = server.URL

	config, err := LoadBasicConfig(context.Background(), false)
	if err != nil {
		t.Fatalf("拉基础配置失败：%v", err)
	}
	if config.Mode != "19" || config.Season != "S20" || config.Channel != "11" {
		t.Fatalf("基础配置字段错误：%+v", config)
	}
	if _, err := LoadBasicConfig(context.Background(), false); err != nil {
		t.Fatalf("内存缓存读取失败：%v", err)
	}
	if hits != 1 {
		t.Fatalf("内存缓存命中不应再请求：%d", hits)
	}
	ResetOfficialSeasonCache()
	if _, err := LoadBasicConfig(context.Background(), false); err != nil {
		t.Fatalf("KV 缓存读取失败：%v", err)
	}
	if hits != 1 {
		t.Fatalf("KV 缓存命中不应再请求：%d", hits)
	}
	if _, err := LoadBasicConfig(context.Background(), true); err != nil {
		t.Fatalf("强制刷新失败：%v", err)
	}
	if hits != 2 {
		t.Fatalf("强制刷新应重新请求：%d", hits)
	}
}

func TestLoadBasicConfigWithoutMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("var season = 'S20';"))
	}))
	defer server.Close()
	restoreURLs(t)
	resetOfficialState(newTestKV())
	t.Cleanup(ResetOfficialSeasonCache)
	BasicConfigURL = server.URL
	if _, err := LoadBasicConfig(context.Background(), false); err == nil || err.Error() != "基础配置里没有 mode" {
		t.Fatalf("缺 mode 应报指定错误：%v", err)
	}
}

func TestSeasonNumericRowIDs(t *testing.T) {
	rows := []map[string]any{
		{"id": float64(84670101), "name": "风仙子", "picture": "https://game.gtimg.cn/images/trait.png"},
		{"id": "84680101", "name": "另一个羁绊", "picture": "https://game.gtimg.cn/images/trait2.png"},
	}
	entries := toEntryMap(rows)
	if _, ok := entries["84670101"]; !ok {
		t.Fatalf("数字 id 应按 JS String 取键：%v", sortedKeys(entries))
	}
	if got := entries["84670101"].ID(); got != "84670101" {
		t.Fatalf("数字 id 文本错误：%q", got)
	}
	if _, ok := entries["84680101"]; !ok {
		t.Fatalf("字符串 id 应保留：%v", sortedKeys(entries))
	}
	season := &OfficialSeason{
		Mode:            "19",
		Season:          "S20",
		Channel:         "11",
		OfficialVersion: "19.19.4",
		SeasonName:      "棱彩音乐盛典",
		Heroes:          toEntryMap([]map[string]any{{"id": "17553", "name": "娑娜", "picture": "https://game.gtimg.cn/images/sona.png"}}),
		Equips:          map[string]OfficialSeasonEntry{},
		Traits:          entries,
		Hexes:           map[string]OfficialSeasonEntry{},
	}
	if got := season.TraitPicture("84670101"); got != "https://game.gtimg.cn/images/trait.png" {
		t.Fatalf("数字 id 羁绊图查找失败：%q", got)
	}
	raw := SerializeOfficialSeasonSnapshot(season, 1_000_000)
	if !strings.Contains(raw, `"84670101"`) {
		t.Fatalf("精简快照应保留 JS 风格 id：%s", raw)
	}
	restored := ParseOfficialSeasonSnapshot(raw, 1_001_000, SeasonStorageTTLMs)
	if restored == nil || restored.TraitPicture("84670101") != "https://game.gtimg.cn/images/trait.png" {
		t.Fatalf("快照还原后数字 id 羁绊图丢失：%v", restored)
	}
}
