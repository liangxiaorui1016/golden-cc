package data

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const tftChessBody = `{"data":[
{"chessId":"100593","name":"da_galio19.png","displayName":"加里奥","raceIds":"DA_Jazz19","jobIds":"DA_Frontman19","price":"3","skillName":"奏响风暴","skillType":"主动","skillImage":"http://img/g.png","skillIntroduce":"获得护盾","races":"爵士乐","jobs":"主唱","hero_EN_name":"DA_Galio19","id":"45420"},
{"chessId":"100602","name":"da_jhin19.png","displayName":"烬","raceIds":"DA_Virtuosos19","jobIds":"DA_Encore19","price":"4","skillName":"弦乐四重奏","skillType":"主动","skillImage":"http://img/j.png","skillIntroduce":"被动：&lt;br&gt;攻击","races":"古典乐","jobs":"安可","hero_EN_name":"DA_Jhin19","id":"45429"},
{"chessId":"100639","name":"da_sona19.png","displayName":"娑娜","raceIds":"DA_Jazz19","jobIds":"DA_Hitmaker19","price":"5","skillName":"渐强","skillType":"主动","skillImage":"http://img/s.png","skillIntroduce":"加护盾","races":"爵士乐","jobs":"音乐制作人","hero_EN_name":"DA_Sona19","id":"45450"}]}`

const tftJobBody = `{"data":[
{"traitId":"10560","characterid":"DA_Encore19","name":"安可","imagePath":"http://img/encore.png","introduce":"安可介绍","level":{"2":"2个安可","4":"4个安可"},"job_color_list":"2:#aabbcc,4:#ddeeff"},
{"traitId":"10550","characterid":"DA_Hitmaker19","name":"音乐制作人","imagePath":"http://img/hit.png","introduce":"制作人介绍","level":{"1":"1个制作人"},"job_color_list":"1:#111111"}]}`

const tftRaceBody = `{"data":[
{"traitId":"10516","characterid":"DA_Jazz19","name":"爵士乐","imagePath":"http://img/jazz.png","introduce":"爵士介绍","level":{"2":"2个爵士","3":"3个爵士"},"race_color_list":"2:#222222,3:#333333"},
{"traitId":"10518","characterid":"DA_Virtuosos19","name":"古典乐","imagePath":"http://img/virt.png","introduce":"古典介绍","level":{"1":"1个古典"}}]}`

const tftEquipBody = `{"data":[
{"englishName":"DA_Deathblade","name":"死亡之刃","imagePath":"http://img/db.png","type":"2","equipId":"1001","effect":"+攻击力","keywords":"攻击","formula":"DA_BFSword,DA_BFSword","isShow":"1"},
{"englishName":"DA_BFSword","name":"暴风大剑","imagePath":"http://img/bf.png","type":"1","equipId":"1002","effect":"+攻击力","formula":"","isShow":"1"}]}`

const tftHexBody = `{"data":[
{"augments":"DA_LevelUp","name":"升级咯","imgUrl":"http://img/lv.png","type":"3","description":"获得经验","hexId":"2001","isShow":"1"},
{"augments":"DA_GoldenEgg","name":"金蛋","imgUrl":"http://img/egg.png","type":"2","description":"孵化","hexId":"2002","isShow":"1"}]}`

const tftVersionConfigBody = `{"data":[
{"idSeason":"S19","stringName":"音乐赛季","arrVersionLimit":["16.24","16.23"],"booleanPreVersion":false},
{"idSeason":"S18","stringName":"自然之力","arrVersionLimit":["16.20"],"booleanPreVersion":true},
{"idSeason":"S17","stringName":"X","arrVersionLimit":[],"booleanPreVersion":false}]}`

const tftRecentVersionsEnvelope = `{"result":0,"data":{"list":[
{"version_id":"16.24","start_time":"20261210 00:00:00","end_time":"20261231 23:59:59"},
{"version_id":"16.23","start_time":"20261128 00:00:00","end_time":"20261209 23:59:59"}]}}`

type tftStub struct {
	t          *testing.T
	server     *httptest.Server
	mu         sync.Mutex
	envelopes  map[string]string
	files      map[string]string
	proxyCalls []map[string]any
	queryLog   []string
	aliasHook  func(alias string, params map[string]string) (string, bool)
}

func newTftStub(t *testing.T) *tftStub {
	stub := &tftStub{t: t, envelopes: map[string]string{}, files: map[string]string{}}
	stub.server = httptest.NewServer(http.HandlerFunc(stub.serve))
	t.Cleanup(stub.server.Close)
	proxy, chess, equip, hex, job, race, config, lineup, newsList, newsDetail := TftProxyURL, TftChessURL, TftEquipURL, TftHexURL, TftJobURL, TftRaceURL, TftVersionConfigURL, TftLineupURL, NewsListURL, NewsDetailURL
	interval := tftMinInterval
	tftMinInterval = 0
	TftProxyURL = stub.server.URL + "/proxy"
	TftChessURL = stub.server.URL + "/chess"
	TftEquipURL = stub.server.URL + "/equip"
	TftHexURL = stub.server.URL + "/hex"
	TftJobURL = stub.server.URL + "/job"
	TftRaceURL = stub.server.URL + "/race"
	TftVersionConfigURL = stub.server.URL + "/versionconfig"
	TftLineupURL = stub.server.URL + "/lineup"
	NewsListURL = stub.server.URL + "/newslist"
	NewsDetailURL = stub.server.URL + "/newsdetail"
	ResetTftCaches()
	t.Cleanup(func() {
		TftProxyURL, TftChessURL, TftEquipURL, TftHexURL = proxy, chess, equip, hex
		TftJobURL, TftRaceURL, TftVersionConfigURL, TftLineupURL = job, race, config, lineup
		NewsListURL, NewsDetailURL = newsList, newsDetail
		tftMinInterval = interval
		ResetTftCaches()
	})
	stub.files["/chess"] = tftChessBody
	stub.files["/equip"] = tftEquipBody
	stub.files["/hex"] = tftHexBody
	stub.files["/job"] = tftJobBody
	stub.files["/race"] = tftRaceBody
	stub.files["/versionconfig"] = tftVersionConfigBody
	stub.setAlias("tft_recent_versions", tftRecentVersionsEnvelope)
	return stub
}

func (s *tftStub) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	path := r.URL.Path
	s.mu.Lock()
	s.queryLog = append(s.queryLog, r.URL.String())
	s.mu.Unlock()
	if path == "/proxy" {
		var payload map[string]any
		_ = json.Unmarshal(body, &payload)
		alias := jsString(payload["req_alias"])
		s.mu.Lock()
		s.proxyCalls = append(s.proxyCalls, payload)
		envelope, ok := s.envelopes[alias]
		hook := s.aliasHook
		s.mu.Unlock()
		if hook != nil {
			params := map[string]string{}
			if raw, isMap := payload["req_params"].(map[string]any); isMap {
				for key, value := range raw {
					params[key] = jsString(value)
				}
			}
			if hooked, hit := hook(alias, params); hit {
				_, _ = w.Write([]byte(hooked))
				return
			}
		}
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(envelope))
		return
	}
	s.mu.Lock()
	file, ok := s.files[path]
	s.mu.Unlock()
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	_, _ = w.Write([]byte(file))
}

func (s *tftStub) setAlias(alias string, envelope string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.envelopes[alias] = envelope
}

func (s *tftStub) setFile(path string, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[path] = body
}

func (s *tftStub) setAliasHook(hook func(alias string, params map[string]string) (string, bool)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.aliasHook = hook
}

func (s *tftStub) proxyParams(alias string) []map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]map[string]string, 0, len(s.proxyCalls))
	for _, call := range s.proxyCalls {
		if jsString(call["req_alias"]) != alias {
			continue
		}
		params := map[string]string{}
		if raw, ok := call["req_params"].(map[string]any); ok {
			for key, value := range raw {
				params[key] = jsString(value)
			}
		}
		out = append(out, params)
	}
	return out
}

func (s *tftStub) lastProxy(alias string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.proxyCalls) - 1; i >= 0; i-- {
		if jsString(s.proxyCalls[i]["req_alias"]) == alias {
			return s.proxyCalls[i]
		}
	}
	return nil
}

func (s *tftStub) lastProxyParams(alias string) map[string]string {
	call := s.lastProxy(alias)
	if call == nil {
		return nil
	}
	out := map[string]string{}
	params, ok := call["req_params"].(map[string]any)
	if !ok {
		return out
	}
	for key, value := range params {
		out[key] = jsString(value)
	}
	return out
}

func (s *tftStub) lastQuery() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queryLog) == 0 {
		return ""
	}
	return s.queryLog[len(s.queryLog)-1]
}

func TestTftNormalizeDateAndVersions(t *testing.T) {
	newTftStub(t)
	ctx := context.Background()
	cases := map[string]string{
		"2026-12-20":     "2026-12-20",
		"20261220":       "2026-12-20",
		"  2026-01-05  ": "2026-01-05",
	}
	for input, want := range cases {
		got, err := TftNormalizeDate(input)
		if err != nil {
			t.Fatalf("日期 %q 应解析成功：%v", input, err)
		}
		if got != want {
			t.Fatalf("日期 %q 应为 %s，实际 %s", input, want, got)
		}
	}
	if _, err := TftNormalizeDate(""); err != nil {
		t.Fatalf("空日期应回落今天：%v", err)
	}
	for _, bad := range []string{"2026-13-01", "2026-02-30", "202612", "2026/12/20"} {
		_, err := TftNormalizeDate(bad)
		if err == nil {
			t.Fatalf("非法日期 %q 应报错", bad)
		}
		if kind := TftErrorKindOf(err); kind != TftErrorUpstream {
			t.Fatalf("非法日期 %q 应为参数错误档：%s", bad, kind)
		}
		code, ok := TftErrorResultCode(err)
		if !ok || code != 100 {
			t.Fatalf("非法日期 %q 应带 result=100，实际 %v %v", bad, code, ok)
		}
	}
	versions, err := TftVersions(ctx)
	if err != nil {
		t.Fatalf("版本列表失败：%v", err)
	}
	if len(versions) != 2 {
		t.Fatalf("版本数应为 2，实际 %d", len(versions))
	}
	if versions[0].Version != "16.24" || versions[0].StartDate != "2026-12-10" || versions[0].EndDate != "2026-12-31" {
		t.Fatalf("版本解析错误：%+v", versions[0])
	}
	if versions[1].Version != "16.23" {
		t.Fatalf("版本应按开始时间倒序：%+v", versions)
	}
}

func TestTftResolveWindow(t *testing.T) {
	newTftStub(t)
	ctx := context.Background()
	window, err := TftResolveWindow(ctx, TftWindowOptions{Version: "16.23", Date: "2026-12-01"})
	if err != nil {
		t.Fatalf("指定版本窗口应成功：%v", err)
	}
	if window.Version != "16.23" || window.Date != "2026-12-01" || window.EndDate != "2026-12-09" || window.Note != nil {
		t.Fatalf("窗口错误：%+v", window)
	}
	if _, err := TftResolveWindow(ctx, TftWindowOptions{Version: "16.23", Date: "2026-12-20"}); err == nil ||
		!strings.Contains(err.Error(), "不在版本 16.23 的统计区间") {
		t.Fatalf("越界日期应报错：%v", err)
	}
	if _, err := TftResolveWindow(ctx, TftWindowOptions{Version: "9.9"}); err == nil ||
		!strings.Contains(err.Error(), "未知版本 9.9") {
		t.Fatalf("未知版本应报错：%v", err)
	}
	auto, err := TftResolveWindow(ctx, TftWindowOptions{Date: "2026-12-20"})
	if err != nil {
		t.Fatalf("自动匹配版本失败：%v", err)
	}
	if auto.Version != "16.24" || auto.Note != nil {
		t.Fatalf("自动匹配应命中 16.24：%+v", auto)
	}
	if _, err := TftResolveWindow(ctx, TftWindowOptions{Date: "2026-11-01"}); err == nil ||
		!strings.Contains(err.Error(), "不在任何版本统计区间内") {
		t.Fatalf("显式日期无区间应报错：%v", err)
	}
	stub := newTftStub(t)
	stub.setAlias("tft_recent_versions", `{"result":0,"data":{"list":[
{"version_id":"1.01","start_time":"20200101 00:00:00","end_time":"20200131 23:59:59"},
{"version_id":"1.00","start_time":"20191201 00:00:00","end_time":"20191231 23:59:59"}]}}`)
	fallback, err := TftResolveWindow(ctx, TftWindowOptions{})
	if err != nil {
		t.Fatalf("今日无区间应回退：%v", err)
	}
	if fallback.Version != "1.01" || fallback.Date != "2020-01-31" || fallback.Note == nil {
		t.Fatalf("回退窗口错误：%+v", fallback)
	}
	if !strings.Contains(*fallback.Note, "已回退到 2020-01-31") {
		t.Fatalf("回退说明错误：%s", *fallback.Note)
	}
	if _, err := TftResolveWindow(ctx, TftWindowOptions{Date: "2026-13-40"}); err == nil ||
		!strings.Contains(err.Error(), "日期") {
		t.Fatalf("非法日期应报日期错误：%v", err)
	}
}

func TestTftPercentAndRate(t *testing.T) {
	if got, ok := tftPercent(0.1234); !ok || got != 12.34 {
		t.Fatalf("百分数口径应为 x100：%v %v", got, ok)
	}
	if got, ok := tftPercentDigits("0.90925", 3); !ok || got != 90.925 {
		t.Fatalf("百分数位数错误：%v %v", got, ok)
	}
	if got, ok := tftPercent(nil); ok || got != 0 {
		t.Fatalf("空值不应产出百分数：%v %v", got, ok)
	}
	if got, ok := tftPercent(""); ok {
		t.Fatalf("空串不应产出百分数：%v", got)
	}
	if got, ok := tftRate("600", "1000"); !ok || got != 60 {
		t.Fatalf("率值口径错误：%v %v", got, ok)
	}
	if _, ok := tftRate("600", "0"); ok {
		t.Fatalf("分母为 0 不应产出率值")
	}
	if got, ok := tftFloatDigits("3.14159", 3); !ok || got != 3.142 {
		t.Fatalf("浮点位数错误：%v %v", got, ok)
	}
	if got, ok := tftIntValue("-0.146"); !ok || got != 0 {
		t.Fatalf("取整应截断：%v %v", got, ok)
	}
	if tftRound(1.235, 2) != 1.24 {
		t.Fatalf("四舍五入错误：%v", tftRound(1.235, 2))
	}
	if tftRound(1.005, 2) != 1 {
		t.Fatalf("二进制误差应与 JS Math.round 一致：%v", tftRound(1.005, 2))
	}
	if _, ok := tftNumber(true); !ok {
		t.Fatalf("布尔应可转数字")
	}
	if _, ok := tftNumber("abc"); ok {
		t.Fatalf("非数字串不应转换")
	}
}

func TestTftTextCleanup(t *testing.T) {
	if got := TftStatText("提升%i:scaleAD%和%i:scaleAP%"); got != "提升 攻击力和 法术强度" {
		t.Fatalf("百分比占位符清洗错误：%q", got)
	}
	if got := TftStatText("未知%i:scaleZZZ%值"); got != "未知值" {
		t.Fatalf("未知占位符应剔除：%q", got)
	}
	if got := TftStatText("护甲 ， 魔抗"); got != "护甲， 魔抗" {
		t.Fatalf("标点前空格应剔除：%q", got)
	}
	if got := tftStripTags("a<br>b<p>c"); got != "a b c" {
		t.Fatalf("去标签错误：%q", got)
	}
	if got := tftDecodeUnicode(`\u4e2d\u6587`); got != "中文" {
		t.Fatalf("unicode 解码错误：%q", got)
	}
	if got := tftCleanText("<b>烬</b>   <br>   技能"); got != "烬 技能" {
		t.Fatalf("文本清洗错误：%q", got)
	}
	names := tftSplitNames("爵士乐,古典乐")
	if len(names) != 2 || names[0] != "爵士乐" || names[1] != "古典乐" {
		t.Fatalf("名称拆分错误：%v", names)
	}
	if got := tftAlphaKey("DA_Jazz19"); got != "dajazz" {
		t.Fatalf("字母键错误：%q", got)
	}
	if got := TftBoardCell(Num(5), Num(3)); got != "2,5" {
		t.Fatalf("棋盘坐标错误：%q", got)
	}
	if got := TftBoardCell(Num(0), Num(3)); got != "" {
		t.Fatalf("越界坐标应为空：%q", got)
	}
	if got := TftBoardCell(Number{}, Num(1)); got != "" {
		t.Fatalf("缺坐标应为空：%q", got)
	}
	if got := TftLocationCell("1,3"); got != "1,3" {
		t.Fatalf("站点坐标应为恒等：%q", got)
	}
	if got := TftLocationCell("5，3"); got != "" {
		t.Fatalf("站点坐标越界应为空：%q", got)
	}
	if got := TftLocationCell("x;3"); got != "" {
		t.Fatalf("非数字站点坐标应为空：%q", got)
	}
	if got := TftLocationCell("3"); got != "" {
		t.Fatalf("单段站点坐标应为空：%q", got)
	}
}

func TestTftErrorKinds(t *testing.T) {
	code := func(value int) *TftError { return &TftError{Message: "x", Result: &value} }
	if got := TftErrorKindOf(&TftError{Message: "x"}); got != TftErrorNetwork {
		t.Fatalf("无 result 应为网络档：%s", got)
	}
	if got := TftErrorKindOf(code(101)); got != TftErrorUnavailable {
		t.Fatalf("result=101 应为接口不可用：%s", got)
	}
	if got := TftErrorKindOf(code(100)); got != TftErrorUpstream {
		t.Fatalf("result=100 应为接口异常：%s", got)
	}
	if got := TftErrorKindOf(errors.New("boom")); got != TftErrorNetwork {
		t.Fatalf("普通错误应为网络档：%s", got)
	}
	if got := TftErrorText(code(101)); got != TftErrorTextUnavailable {
		t.Fatalf("文案错误：%s", got)
	}
	if got := TftErrorText(code(500)); got != TftErrorTextUpstream {
		t.Fatalf("文案错误：%s", got)
	}
	if got := TftErrorText(errors.New("boom")); got != TftErrorTextNetwork {
		t.Fatalf("文案错误：%s", got)
	}
	if code, ok := TftErrorResultCode(code(100)); !ok || code != 100 {
		t.Fatalf("错误码提取失败：%v %v", code, ok)
	}
	if _, ok := TftErrorResultCode(errors.New("boom")); ok {
		t.Fatalf("普通错误不应带错误码")
	}
	if got := tftErrorCode(101, "%s 访问受限", "tft_lineup_rank").Error(); got != "tft_lineup_rank 访问受限" {
		t.Fatalf("错误文案错误：%s", got)
	}
}

func TestTftParamsKeyRoundTrip(t *testing.T) {
	params := TftDetailParams{Champions: "100593,100602", MainTraits: "10516,2;10560,4", Carry: "100602", Minors: "10550,1"}
	key := TftParamsKey(params)
	if key != "100593,100602|10516,2;10560,4|100602|10550,1" {
		t.Fatalf("参数键格式错误：%q", key)
	}
	parsed := TftParseParamsKey(key)
	if parsed.Champions != params.Champions || parsed.MainTraits != params.MainTraits ||
		parsed.Carry != params.Carry || parsed.Minors != params.Minors {
		t.Fatalf("参数键回读错误：%+v", parsed)
	}
	if parsed.Queue != TftQueueID || parsed.TierPart != TftTierPartAll || parsed.TimeType != TftTimeTypeDetail {
		t.Fatalf("详情请求默认值错误：%+v", parsed)
	}
	escaped := TftParamsKey(TftDetailParams{Champions: "a|b%c"})
	if escaped != "a%7Cb%25c|||" {
		t.Fatalf("转义错误：%q", escaped)
	}
	if got := TftParseParamsKey(escaped).Champions; got != "a|b%c" {
		t.Fatalf("反转义错误：%q", got)
	}
	request := TftDetailRequestOf(params)
	if request.Queue != TftQueueID || request.TimeType != TftTimeTypeDetail {
		t.Fatalf("详情请求构造错误：%+v", request)
	}
	query := tftDetailQuery(request)
	if query["champion_content_id"] != "100593,100602" || query["mc_champion_id"] != "100602" ||
		query["queue_id"] != "1100" || query["tier_part"] != "255" || query["time_type"] != "d_grouping_v5" {
		t.Fatalf("详情查询参数错误：%v", query)
	}
	built := TftParamsKey(tftBuildDetailParams(
		[]any{"100593", "100602"},
		[]any{map[string]any{"trait_id": "10516", "chess_num": "2"}},
		[]any{map[string]any{"trait_id": "10550"}},
		"100602",
	))
	if built != "100593,100602|10516,2|100602|10550" {
		t.Fatalf("参数装配错误：%q", built)
	}
}

func TestTftProxyEnvelope(t *testing.T) {
	stub := newTftStub(t)
	ctx := context.Background()
	stub.setAlias("ok_alias", `{"result":0,"data":{"value":1}}`)
	value, err := TftProxy(ctx, "ok_alias", map[string]string{"a": "1"}, "")
	if err != nil {
		t.Fatalf("正常代理应成功：%v", err)
	}
	if record, ok := value.(map[string]any); !ok || record["value"] != float64(1) {
		t.Fatalf("data 解包错误：%v", value)
	}
	call := stub.lastProxy("ok_alias")
	if jsString(call["version_id"]) != TftVersionID || jsString(call["is_return_source"]) != "0" {
		t.Fatalf("代理请求体错误：%v", call)
	}
	if _, err := TftProxy(ctx, "ok_alias", map[string]string{"a": "1"}, TftVersionIDGroup); err != nil {
		t.Fatalf("分组版本代理失败：%v", err)
	}
	if got := jsString(stub.lastProxy("ok_alias")["version_id"]); got != TftVersionIDGroup {
		t.Fatalf("version_id 应可覆盖：%s", got)
	}

	stub.setAlias("deny_alias", `{"result":101,"err_msg":"白名单未放开"}`)
	_, err = TftProxy(ctx, "deny_alias", nil, TftVersionID)
	if err == nil {
		t.Fatalf("101 应报错")
	}
	if TftErrorKindOf(err) != TftErrorUnavailable || !strings.Contains(err.Error(), "访问受限（result=101）") {
		t.Fatalf("101 错误分档错误：%v", err)
	}
	stub.setAlias("bad_param", `{"result":100}`)
	_, err = TftProxy(ctx, "bad_param", nil, TftVersionID)
	if err == nil || TftErrorKindOf(err) != TftErrorUpstream || !strings.Contains(err.Error(), "请求参数无效") {
		t.Fatalf("100 错误分档错误：%v", err)
	}
	stub.setAlias("other_alias", `{"result":-1,"msg":"系统错误"}`)
	_, err = TftProxy(ctx, "other_alias", nil, TftVersionID)
	if err == nil || !strings.Contains(err.Error(), "result=-1") || !strings.Contains(err.Error(), "系统错误") {
		t.Fatalf("未知 result 错误：%v", err)
	}
	if code, ok := TftErrorResultCode(err); !ok || code != -1 {
		t.Fatalf("未知 result 应带错误码：%v %v", code, ok)
	}
	stub.setAlias("shape_alias", `[]`)
	_, err = TftProxy(ctx, "shape_alias", nil, TftVersionID)
	if err == nil || err.Error() != "掌盟统计接口响应格式异常" {
		t.Fatalf("响应格式异常错误：%v", err)
	}
}

func TestTftCachedProxyDedupes(t *testing.T) {
	stub := newTftStub(t)
	ctx := context.Background()
	stub.setAlias("tft_match_overview", `{"result":0,"data":[{"total_games":"10"}]}`)
	first, err := tftCachedProxy(ctx, "tft_match_overview", map[string]string{"limit": "1"}, tftStatTTL, TftVersionID)
	if err != nil {
		t.Fatalf("首次代理失败：%v", err)
	}
	second, err := tftCachedProxy(ctx, "tft_match_overview", map[string]string{"limit": "1"}, tftStatTTL, TftVersionID)
	if err != nil {
		t.Fatalf("缓存代理失败：%v", err)
	}
	if jsString(first.([]any)[0].(map[string]any)["total_games"]) != jsString(second.([]any)[0].(map[string]any)["total_games"]) {
		t.Fatalf("缓存命中内容不一致")
	}
	count := 0
	stub.mu.Lock()
	for _, call := range stub.proxyCalls {
		if jsString(call["req_alias"]) == "tft_match_overview" {
			count++
		}
	}
	stub.mu.Unlock()
	if count != 1 {
		t.Fatalf("同参数应只请求一次，实际 %d", count)
	}
	if _, err := tftCachedProxy(ctx, "tft_match_overview", map[string]string{"limit": "2"}, tftStatTTL, TftVersionID); err != nil {
		t.Fatalf("不同参数代理失败：%v", err)
	}
}

const tftRankRowA = `{
"comp_s":"1000","top4_cnt":"600","top1_cnt":"100","avg_rank":"3.2","comp_rate":"0.1234","tier":"A",
"lineup":{"chess_ids":["100593","100602","100639"],"main_c_chess_id":"100602"},
"assist_chess_id":"100639","second_assist_chess_id":"100593",
"champion_content_id_num":["100593","100602","100639"],
"main_traits_num":[{"trait_id":"10516","chess_num":"2"}],
"minor_traits_num":[{"trait_id":"10560","chess_num":"2"}],
"mc_champion_id_num":"100602",
"main_traits":[{"trait_id":"10516","chess_num":"2"}],
"minor_traits":[{"trait_id":"10560","chess_num":"2"}],
"lineup_tag":"运营",
"main_c_chess_equip":["DA_Deathblade"],"assist_chess_equip":["DA_Deathblade"],"second_assist_chess_equip":[],
"avg_rank_delta":"-0.146","final_level":"8","total":"340115","score":"0.9134"}`

func TestTftCompRank(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_rank", `{"result":0,"data":[`+tftRankRowA+`]}`)
	ctx := context.Background()
	result, err := TftCompRank(ctx, TftCompRankOptions{TftWindowOptions: TftWindowOptions{Date: "2026-12-20"}})
	if err != nil {
		t.Fatalf("阵容排行失败：%v", err)
	}
	params := stub.lastProxyParams("tft_lineup_rank")
	if params["version"] != "16.24" || params["stime"] != "2026-12-20" || params["etime"] != "2026-12-20" {
		t.Fatalf("统计窗口参数错误：%v", params)
	}
	if params["minSampleSize"] != "10" || params["limit"] != "100" || params["queueId"] != TftQueueDefault {
		t.Fatalf("排行查询参数错误：%v", params)
	}
	if params["tier"] != "" || params["level"] != "" || params["filterOptions"] != "" {
		t.Fatalf("空筛选参数应为空串：%v", params)
	}
	if result.Version != "16.24" || result.Date != "2026-12-20" || result.StartDate != "2026-12-10" ||
		result.EndDate != "2026-12-31" || result.MinSampleSize != 10 || result.Total != 1 {
		t.Fatalf("排行窗口错误：%+v", result)
	}
	if len(result.Comps) != 1 {
		t.Fatalf("阵容数错误：%d", len(result.Comps))
	}
	comp := result.Comps[0]
	if string(comp.CompID) != "100593,100602,100639|10516,2|100602|10560,2" {
		t.Fatalf("阵容键错误：%s", comp.CompID)
	}
	if comp.Title != "烬 · 运营" || comp.Name != comp.Title || comp.Tag != "运营" {
		t.Fatalf("阵容标题错误：%q %q", comp.Title, comp.Tag)
	}
	if comp.Top4Rate.Float() != 60 || comp.TopRate.Float() != 10 || comp.PickRate.Float() != 12.34 {
		t.Fatalf("率值错误：%v %v %v", comp.Top4Rate, comp.TopRate, comp.PickRate)
	}
	if comp.AvgPlacement.Float() != 3.2 || comp.SampleCount.Float() != 1000 {
		t.Fatalf("名次样本错误：%v %v", comp.AvgPlacement, comp.SampleCount)
	}
	if comp.Tier != "A" || comp.DataMode != "tft" {
		t.Fatalf("档位与口径错误：%q %q", comp.Tier, comp.DataMode)
	}
	if comp.AvgRankDelta.Float() != -0.146 || comp.FinalLevel.Float() != 8 || comp.Total.Float() != 340115 || comp.Score.Float() != 0.9134 {
		t.Fatalf("附加指标错误：%v %v %v %v", comp.AvgRankDelta, comp.FinalLevel, comp.Total, comp.Score)
	}
	if len(comp.Heroes) != 3 {
		t.Fatalf("英雄数错误：%d", len(comp.Heroes))
	}
	if comp.Heroes[0].HeroName != "加里奥" || comp.Heroes[1].HeroName != "烬" || comp.Heroes[2].HeroName != "娑娜" {
		t.Fatalf("英雄名应查静态索引：%v", comp.Heroes)
	}
	if !comp.Heroes[1].IsCarry || !comp.Heroes[2].IsSubCarry || comp.Heroes[0].IsCarry {
		t.Fatalf("主C/副C标记错误：%+v", comp.Heroes)
	}
	if comp.Heroes[0].Price.Float() != 3 {
		t.Fatalf("英雄价格应取静态索引：%v", comp.Heroes[0].Price)
	}
	if len(comp.Traits) != 2 || comp.Traits[0].Name != "爵士乐" || comp.Traits[0].Count.Float() != 2 ||
		comp.Traits[1].Name != "安可" {
		t.Fatalf("羁绊错误：%+v", comp.Traits)
	}
	if len(comp.Equips) != 2 || string(comp.Equips[0].EquipID) != "DA_Deathblade" ||
		string(comp.Equips[0].HeroID) != "100602" || string(comp.Equips[1].HeroID) != "100639" {
		t.Fatalf("装备归属错误：%+v", comp.Equips)
	}
}

func TestTftCompRankOptions(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_rank", `{"result":0,"data":[]}`)
	ctx := context.Background()
	result, err := TftCompRank(ctx, TftCompRankOptions{
		TftWindowOptions: TftWindowOptions{Version: "16.23", Date: "2026-12-01"},
		Limit:            20,
		MinSampleSize:    3,
	})
	if err != nil {
		t.Fatalf("自定义排行失败：%v", err)
	}
	params := stub.lastProxyParams("tft_lineup_rank")
	if params["version"] != "16.23" || params["limit"] != "20" || params["minSampleSize"] != "3" {
		t.Fatalf("自定义参数未生效：%v", params)
	}
	if result.MinSampleSize != 3 || result.Total != 0 || len(result.Comps) != 0 {
		t.Fatalf("空结果字段错误：%+v", result)
	}
}

const tftDetailEnvelope = `{"result":0,"data":{
"id":"1",
"lineup_data":{"use_num":"1200","top_4_rate":"0.55","top_1_rate":"0.12","use_rate":"0.03","avg_rank":"2.5",
"core_chess":["100593","100602"],"assist_chess":["100639"],"second_assist_chess":"100593",
"main_c_chess_equip":["DA_Deathblade"],"assist_chess_equip":["DA_BFSword"],"second_assist_chess_equip":[]},
"key_champion_data":[{"chess_id":"100602","info":{"1_star_percent":"0.0552","2_star_percent":"0.9161","3_star_percent":"0.0305","use_rate":"0.5","avg_rank":"2.1","top_4_rate":"0.8","top_1_rate":"0.3"}}],
"augment_data":[{"rune_id":"DA_LevelUp","info":{"rune_id_rank":"3","use_num":"100","use_rate":"0.2","avg_rank":"3.1"}}],
"equip_data":[{"list":[{"info":{"equip_id":"DA_Deathblade"},"list":[
{"use_num":"100","avg_rank":"3.0","top_4_rate":"0.6","top_1_rate":"0.2","use_rate":"0.5"},
{"use_num":"300","avg_rank":"4.0","top_4_rate":"0.4","top_1_rate":"0.1","use_rate":"0.25"}]}]}],
"key_champion_units_data":[{"equip_list":[{"equip_id":"DA_BFSword","use_num":"0","avg_rank":"9.9","use_rate":"0.9"},{"equip_id":"DA_Deathblade","use_num":"0","avg_rank":"9.9","use_rate":"0.9"}]}],
"level_change_lineup_data":[{"level":"8","list":[{
"lineup":["100593","100602"],"main_trait_list":[{"trait_id":"10516","chess_num":"2"}],
"sub_trait_list":[{"trait_id":"10560","chess_num":"2"}],"main_c_chess":"100602",
"use_num":"200","avg_rank":"2.2","top_4_rate":"0.7","top_1_rate":"0.25","rank":"1"}]}]}}`

func TestTftCompDetail(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_all_detail", tftDetailEnvelope)
	ctx := context.Background()
	params := TftDetailParams{Champions: "100593,100602", MainTraits: "10516,2", Carry: "100602", Minors: "10560,2"}
	request := TftDetailRequestOf(params)
	result, err := TftCompDetail(ctx, request)
	if err != nil {
		t.Fatalf("阵容详情失败：%v", err)
	}
	query := stub.lastProxyParams("tft_lineup_all_detail")
	if query["champion_content_id"] != "100593,100602" || query["main_traits_id"] != "10516,2" ||
		query["mc_champion_id"] != "100602" || query["minor_traits_id"] != "10560,2" ||
		query["queue_id"] != "1100" || query["tier_part"] != "255" || query["time_type"] != "d_grouping_v5" {
		t.Fatalf("详情查询参数错误：%v", query)
	}
	if !result.Found || result.Params != TftParamsKey(params) {
		t.Fatalf("详情元信息错误：%+v", result.Params)
	}
	detail := result.Detail
	if detail.Name != "爵士乐 烬" {
		t.Fatalf("详情标题错误：%q", detail.Name)
	}
	if len(detail.Heroes) != 2 || !detail.Heroes[0].IsCore || detail.Heroes[0].IsCarry ||
		!detail.Heroes[1].IsCarry || !detail.Heroes[1].IsCore {
		t.Fatalf("详情英雄标记错误：%+v", detail.Heroes)
	}
	if len(detail.Equips) != 2 || string(detail.Equips[0].HeroID) != "100602" ||
		string(detail.Equips[1].HeroID) != "100639" || string(detail.Equips[1].EquipID) != "DA_BFSword" {
		t.Fatalf("详情装备归属错误：%+v", detail.Equips)
	}
	if len(detail.Traits) != 2 || string(detail.Traits[0].ID) != "10516" || detail.Traits[0].Name != "爵士乐" ||
		string(detail.Traits[1].ID) != "10560" || detail.Traits[1].Count.Float() != 2 {
		t.Fatalf("详情羁绊错误：%+v", detail.Traits)
	}
	if detail.Top4Rate.Float() != 55 || detail.TopRate.Float() != 12 || detail.PickRate.Float() != 3 ||
		detail.AvgPlacement.Float() != 2.5 || detail.SampleCount.Float() != 1200 {
		t.Fatalf("详情指标错误：%+v", detail.CompSummary)
	}
	if detail.DataMode != "tft" || detail.Tier != "" || detail.Desc != "" {
		t.Fatalf("详情口径错误：%+v", detail.CompSummary)
	}
	pieces := result.Pieces
	if len(pieces.Heroes.Heroes) != 1 {
		t.Fatalf("详情英雄分片错误：%d", len(pieces.Heroes.Heroes))
	}
	hero := pieces.Heroes.Heroes[0]
	if hero.PlayRate.Float() != 50 || hero.AvgPlacement.Float() != 2.1 || hero.Top4Rate.Float() != 80 ||
		hero.TopRate.Float() != 30 || !hero.IsCarry || !hero.IsCore {
		t.Fatalf("英雄分片指标错误：%+v", hero)
	}
	if len(hero.StarBreakdown) != 3 || hero.StarBreakdown[0].PlayRate.Float() != 5.52 ||
		hero.StarBreakdown[1].PlayRate.Float() != 91.61 || hero.StarBreakdown[2].PlayRate.Float() != 3.05 {
		t.Fatalf("星级分布错误：%+v", hero.StarBreakdown)
	}
	if len(pieces.Hexes.Hexes) != 1 {
		t.Fatalf("海克斯分片错误：%d", len(pieces.Hexes.Hexes))
	}
	hex := pieces.Hexes.Hexes[0]
	if hex.Name != "升级咯" || hex.Level.Float() != 3 || hex.SampleCount.Float() != 100 ||
		hex.PlayRate.Float() != 20 || hex.AvgPlacement.Float() != 3.1 || hex.Icon != "http://img/lv.png" {
		t.Fatalf("海克斯分片内容错误：%+v", hex)
	}
	if len(pieces.Equips.Equips) != 2 {
		t.Fatalf("装备分片数错误：%d", len(pieces.Equips.Equips))
	}
	equip := pieces.Equips.Equips[0]
	if string(equip.EquipID) != "DA_Deathblade" || equip.Name != "死亡之刃" || equip.Picture != "http://img/db.png" {
		t.Fatalf("装备分片内容错误：%+v", equip)
	}
	if equip.SampleCount.Float() != 400 || equip.AvgPlacement.Float() != 3.75 || equip.Top4Rate.Float() != 45 ||
		equip.TopRate.Float() != 12.5 || equip.PlayRate.Float() != 31.25 {
		t.Fatalf("装备加权平均错误：%+v", equip)
	}
	zeroEquip := pieces.Equips.Equips[1]
	if string(zeroEquip.EquipID) != "DA_BFSword" || zeroEquip.Name != "暴风大剑" || zeroEquip.PlayRate.Valid {
		t.Fatalf("零样本装备不应产出加权指标：%+v", zeroEquip)
	}
	if len(pieces.BattleBuilds) != 1 || pieces.BattleBuilds[0].PeopleNum != 8 {
		t.Fatalf("升级构筑组错误：%+v", pieces.BattleBuilds)
	}
	build := pieces.BattleBuilds[0].Builds[0]
	if build.BuildKey != "100593,100602|10516,2|100602|10560,2" || build.SampleCount.Float() != 200 ||
		build.AvgPlacement.Float() != 2.2 || build.Top4Rate.Float() != 70 || build.TopRate.Float() != 25 ||
		build.Rank.Float() != 1 || build.PeopleNum.Float() != 8 {
		t.Fatalf("升级构筑内容错误：%+v", build)
	}
	if len(build.Heroes) != 2 || build.Heroes[0].HeroType.Float() != 3 || build.Heroes[1].HeroType.Float() != 4 {
		t.Fatalf("构筑英雄职业取值错误：%+v", build.Heroes)
	}
	if len(pieces.Trend.Trend) != 0 || string(pieces.Trend.CompID) != result.Params {
		t.Fatalf("趋势分片应为空：%+v", pieces.Trend)
	}
	piece, err := TftCompPiece(ctx, request, PieceHexes)
	if err != nil {
		t.Fatalf("取分片失败：%v", err)
	}
	if _, ok := piece.(CompHexesPiece); !ok {
		t.Fatalf("分片类型错误：%T", piece)
	}
	if _, err := TftCompPiece(ctx, request, PieceKind("unknown")); err == nil {
		t.Fatalf("未知分片应报错")
	}
	all, err := TftCompPiecesOf(ctx, request)
	if err != nil || len(all.Heroes.Heroes) != 1 {
		t.Fatalf("取全部分片失败：%v", err)
	}
}

func TestTftCompDetailRejects(t *testing.T) {
	stub := newTftStub(t)
	ctx := context.Background()
	if _, err := TftCompDetail(ctx, TftDetailRequestOf(TftDetailParams{Champions: "100593"})); err == nil {
		t.Fatalf("缺参数应报错")
	} else if code, ok := TftErrorResultCode(err); !ok || code != 100 {
		t.Fatalf("缺参数错误码错误：%v", err)
	}
	stub.setAlias("tft_lineup_all_detail", `{"result":0,"data":{"lineup_data":{}}}`)
	result, err := TftCompDetail(ctx, TftDetailRequestOf(TftDetailParams{
		Champions: "100593", MainTraits: "10516,2", Carry: "100602",
	}))
	if err != nil {
		t.Fatalf("空详情应正常返回：%v", err)
	}
	if result.Found {
		t.Fatalf("空详情 found 应为 false")
	}
	if result.Detail.Name != "爵士乐 烬" || len(result.Detail.Heroes) != 0 || len(result.Detail.Traits) != 0 {
		t.Fatalf("空详情内容错误：%+v", result.Detail)
	}
	if len(result.Pieces.Heroes.Heroes) != 0 || len(result.Pieces.Equips.Equips) != 0 ||
		len(result.Pieces.Hexes.Hexes) != 0 || len(result.Pieces.BattleBuilds) != 0 {
		t.Fatalf("空详情分片应为空：%+v", result.Pieces)
	}
	stub.setAlias("tft_lineup_all_detail", `{"result":101,"err_msg":"白名单未放开"}`)
	if _, err := TftCompDetail(ctx, TftDetailRequestOf(TftDetailParams{
		Champions: "100593", MainTraits: "10516,2", Carry: "100602", Minors: "10550,1",
	})); err == nil || TftErrorKindOf(err) != TftErrorUnavailable {
		t.Fatalf("白名单错误应分档：%v", err)
	}
}

const tftPositionEnvelope = `{"result":0,"data":{
"dtstatdate":"20261231","period":"20261231",
"content_pos_data":[{"chess_id":"100593","position_data":[
{"position":{"x":"5","y":"3"},"rank":"1","score":"0.233056","use_rate":"0.14073","win_rate":"0.325382"},
{"position":{"x":"3","y":"4"},"rank":"2","score":"0.19968","use_rate":"0.111551","win_rate":"0.287809"}]}],
"final_pos_data":[{"chess_id":"100639","rank":1,"score":0.231359,"x":"7","y":"2"},
{"chess_id":"100611","rank":1,"score":0.235702,"x":"2","y":"3"}],
"excessive_content_data":[{"degree":"3","lineup":["100606","100602"],"use_rate":"0.044796","win_rate":"0.5038"}]}}`

func TestTftCompPosition(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_position", tftPositionEnvelope)
	ctx := context.Background()
	request := TftDetailRequestOf(TftDetailParams{Champions: "100593,100602", MainTraits: "10516,2", Carry: "100602"})
	result, err := TftCompPosition(ctx, request)
	if err != nil {
		t.Fatalf("站位失败：%v", err)
	}
	if params := stub.lastProxyParams("tft_lineup_position"); params["time_type"] != "d_grouping_v5" {
		t.Fatalf("站位查询参数错误：%v", params)
	}
	if result.Params != TftParamsKey(request.TftDetailParams) {
		t.Fatalf("站位 params 错误：%s", result.Params)
	}
	if len(result.Positions) != 1 {
		t.Fatalf("站位英雄数错误：%d", len(result.Positions))
	}
	champion := result.Positions[0]
	if string(champion.HeroID) != "100593" || champion.Name != "加里奥" || champion.Price.Float() != 3 ||
		champion.Picture != TftChampionImageBase+"da_galio19.png" {
		t.Fatalf("站位英雄信息错误：%+v", champion)
	}
	if len(champion.Spots) != 2 {
		t.Fatalf("站位点数错误：%d", len(champion.Spots))
	}
	spot := champion.Spots[0]
	if spot.Rank.Float() != 1 || spot.X.Float() != 5 || spot.Y.Float() != 3 ||
		spot.UseRate.Float() != 14.07 || spot.WinRate.Float() != 32.54 || spot.Score.Float() != 0.2331 {
		t.Fatalf("站位点内容错误：%+v", spot)
	}
	if len(result.FinalPositions) != 2 {
		t.Fatalf("终局站位数量错误：%d", len(result.FinalPositions))
	}
	final := result.FinalPositions[0]
	if string(final.HeroID) != "100639" || final.Name != "娑娜" || final.X.Float() != 7 ||
		final.Y.Float() != 2 || final.Score.Float() != 0.2314 {
		t.Fatalf("终局站位内容错误：%+v", final)
	}
	if result.FinalPositions[1].Name != "100611" {
		t.Fatalf("未知英雄应以 ID 兜底：%+v", result.FinalPositions[1])
	}
	if len(result.Excessive) != 1 || result.Excessive[0].Degree.Float() != 3 ||
		result.Excessive[0].UseRate.Float() != 4.48 || result.Excessive[0].WinRate.Float() != 50.38 {
		t.Fatalf("多余羁绊内容错误：%+v", result.Excessive)
	}
	if len(result.Excessive[0].Heroes) != 2 || string(result.Excessive[0].Heroes[1].ID) != "100602" {
		t.Fatalf("多余羁绊英雄错误：%+v", result.Excessive[0].Heroes)
	}
	cells := TftPositionCells(result)
	if len(cells) != 3 || cells["100593"] != "2,5" || cells["100639"] != "3,7" || cells["100611"] != "2,2" {
		t.Fatalf("站位坐标分配错误：%v", cells)
	}
}

func TestTftPositionCellsPrecedence(t *testing.T) {
	result := TftCompPositionResult{
		Positions: []TftChampionPosition{
			{HeroID: "a", Spots: []TftPositionSpot{{UseRate: Num(10), Rank: Num(2), X: Num(1), Y: Num(1)}}},
			{HeroID: "b", Spots: []TftPositionSpot{{UseRate: Num(30), Rank: Num(1), X: Num(1), Y: Num(1)}}},
		},
	}
	cells := TftPositionCells(result)
	if cells["b"] != "4,1" {
		t.Fatalf("高出场率应优先挑格：%v", cells)
	}
	if _, ok := cells["a"]; ok {
		t.Fatalf("同格应被先到者占用：%v", cells)
	}
}

func TestTftOverview(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_match_overview", `{"result":0,"data":[{"avg_level":"8.612","avg_rank":"4.285",
"level_dist":"[\"5,819\",\"6,5972\",\"7,31674\"]","rank_dist":"[\"1,48971\",\"2,46441\"]",
"top1_cnt":"48971","top4_cnt":"184473","total_games":"340115"}]}`)
	ctx := context.Background()
	result, err := TftOverview(ctx, TftWindowOptions{Date: "2026-12-20"})
	if err != nil {
		t.Fatalf("对局概览失败：%v", err)
	}
	if params := stub.lastProxyParams("tft_match_overview"); params["version"] != "16.24" || params["stime"] != "2026-12-20" {
		t.Fatalf("概览查询参数错误：%v", params)
	}
	if result.Version != "16.24" || result.Date != "2026-12-20" || result.StartDate != "2026-12-10" {
		t.Fatalf("概览窗口错误：%+v", result.TftWindow)
	}
	overview := result.Overview
	if overview.TotalGames != 340115 || overview.Top4Count.Float() != 184473 || overview.Top1Count.Float() != 48971 {
		t.Fatalf("概览计数错误：%+v", overview)
	}
	if overview.Top4Rate.Float() != 54.24 || overview.Top1Rate.Float() != 14.4 {
		t.Fatalf("概览率值错误：%v %v", overview.Top4Rate, overview.Top1Rate)
	}
	if overview.AvgRank.Float() != 4.285 || overview.AvgLevel.Float() != 8.612 {
		t.Fatalf("概览均值错误：%v %v", overview.AvgRank, overview.AvgLevel)
	}
	if len(overview.RankDist) != 2 || overview.RankDist[0].Key != "1" || overview.RankDist[0].Count != 48971 {
		t.Fatalf("名次分布错误：%+v", overview.RankDist)
	}
	if len(overview.LevelDist) != 3 || overview.LevelDist[2].Key != "7" || overview.LevelDist[2].Count != 31674 {
		t.Fatalf("等级分布错误：%+v", overview.LevelDist)
	}
	if got := tftParseDist(""); len(got) != 0 {
		t.Fatalf("空分布应返回空：%v", got)
	}
	if got := tftParseDist(`["1,2","bad"]`); len(got) != 1 || got[0].Count != 2 {
		t.Fatalf("分布解析容错错误：%v", got)
	}
}

func TestTftStatsRows(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_hero_rank", `{"result":0,"data":[
{"avg_rank":"4.061","unit_id":"100593","unit_rate":"0.383","unit_s":"1000","top4_cnt":"600","top1_cnt":"150","tier":"A"},
{"avg_rank":"4.228","unit_id":"100602","unit_rate":"0.348","unit_s":"2000","top4_cnt":"1000","top1_cnt":"200"}]}`)
	stub.setAlias("tft_equip_rank", `{"result":0,"data":[
{"avg_rank":"3.5","item_id":"DA_Deathblade","build_rate":"0.5","build_s":"1000","top4_cnt":"600","top1_cnt":"200"},
{"avg_rank":"4.5","item_id":"DA_Jazz19_Emblem","build_rate":"0.25","build_s":"400","top4_cnt":"100","top1_cnt":"20"}]}`)
	stub.setAlias("tft_trait_rank", `{"result":0,"data":[
{"avg_rank":"3.0","trait_id":"10516,2","trait_rate":"0.4","trait_s":"1000","top4_cnt":"600","top1_cnt":"150"},
{"avg_rank":"4.0","trait_id":"10516,3","trait_rate":"0.2","trait_s":"500","top4_cnt":"300","top1_cnt":"75"}]}`)
	ctx := context.Background()
	options := TftWindowOptions{Date: "2026-12-20"}

	heroes, err := TftHeroStats(ctx, options)
	if err != nil {
		t.Fatalf("英雄榜失败：%v", err)
	}
	if params := stub.lastProxyParams("tft_hero_rank"); params["limit"] != "100" || params["version"] != "16.24" {
		t.Fatalf("英雄榜查询参数错误：%v", params)
	}
	if len(heroes) != 2 {
		t.Fatalf("英雄榜行数错误：%d", len(heroes))
	}
	if string(heroes[0].HeroID) != "100593" || heroes[0].Name != "加里奥" ||
		heroes[0].Picture != TftChampionImageBase+"da_galio19.png" || heroes[0].Price.Float() != 3 {
		t.Fatalf("英雄榜静态信息错误：%+v", heroes[0])
	}
	if heroes[0].PlayRate.Float() != 38.3 || heroes[0].AvgPlacement.Float() != 4.061 ||
		heroes[0].Top4Rate.Float() != 60 || heroes[0].TopRate.Float() != 15 || heroes[0].SampleCount.Float() != 1000 {
		t.Fatalf("英雄榜指标错误：%+v", heroes[0].RowMetrics)
	}
	if heroes[1].Name != "烬" || heroes[1].Top4Rate.Float() != 50 || heroes[1].TopRate.Float() != 10 {
		t.Fatalf("英雄榜第二行错误：%+v", heroes[1])
	}

	equips, err := TftEquipStats(ctx, options)
	if err != nil {
		t.Fatalf("装备榜失败：%v", err)
	}
	if len(equips) != 2 {
		t.Fatalf("装备榜行数错误：%d", len(equips))
	}
	if equips[0].Name != "死亡之刃" || equips[0].Picture != "http://img/db.png" ||
		equips[0].PlayRate.Float() != 50 || equips[0].Top4Rate.Float() != 60 || equips[0].TopRate.Float() != 20 {
		t.Fatalf("装备榜指标错误：%+v", equips[0])
	}
	if equips[1].Name != "爵士乐" {
		t.Fatalf("纹章装备应以羁绊名兜底：%+v", equips[1])
	}

	traits, err := TftTraitStats(ctx, options)
	if err != nil {
		t.Fatalf("羁绊榜失败：%v", err)
	}
	if len(traits) != 1 {
		t.Fatalf("羁绊榜应按本体合并：%d", len(traits))
	}
	trait := traits[0]
	if string(trait.TraitID) != "10516" || trait.Name != "爵士乐" || string(trait.TraitTierID) != "10516,2" {
		t.Fatalf("羁绊榜合并字段错误：%+v", trait)
	}
	if trait.SampleCount.Float() != 1500 || trait.PlayRate.Float() != 60 ||
		trait.Top4Rate.Float() != 60 || trait.TopRate.Float() != 15 || trait.AvgPlacement.Float() != 3.33 {
		t.Fatalf("羁绊榜合并指标错误：%+v", trait.RowMetrics)
	}
	if len(trait.Tiers) != 2 {
		t.Fatalf("羁绊档位数错误：%d", len(trait.Tiers))
	}

	if _, err := TftAugmentStats(ctx); err == nil {
		t.Fatalf("海克斯榜应报受限")
	} else if code, ok := TftErrorResultCode(err); !ok || code != 101 || TftErrorKindOf(err) != TftErrorUnavailable {
		t.Fatalf("海克斯榜错误分档错误：%v", err)
	}
}

func TestTftGroupList(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_group_list", `{"result":0,"data":{"dtstatdate":"2027-01-01","period":"d1","main_traits_data":[
{"id":"901","group_id":"10560","score":"0.9134","main_trait_list":["10560"],
"info":{"main_c_chess_id":"DA_Jhin19","list":[{
"unit_id":"u1","lineup_rank":"1","avg_rank":"2.652","avg_rank_diff":"-1.473","top_4_rate":"0.9092","top_1_rate":"0.2988",
"use_rate":"0.005","use_num":"1706","num":"5000","unpopular_lineup":"0",
"lineup":["100593","100602","100639"],"core_chess":["100602","100639"],"free_chess":[],
"main_c_chess":"100602","assist_chess":["100639"],"second_assist_chess":"100593",
"main_c_chess_equip":["DA_Deathblade","DA_BFSword"],"assist_chess_equip":["DA_Deathblade"],"second_assist_chess_equip":["DA_BFSword"],
"main_trait_list":[{"trait_id":"10560","chess_num":"4"}],"sub_trait_list":[{"trait_id":"10516","chess_num":"2"}],
"rune_id_group":["DA_LevelUp"],
"star_dist_data":[{"chess_id":"100602","1_star_percent":"0.0552","2_star_percent":"0.9161","3_star_percent":"0.0305"}],
"designate_equip_data":[{"equip_name":"DA_Deathblade","equip_rank":"1","use_num":"1200","top_1_chess":"100602"}]}]}}]}}`)
	ctx := context.Background()
	result, err := TftGroupList(ctx)
	if err != nil {
		t.Fatalf("分组阵容失败：%v", err)
	}
	if params := stub.lastProxyParams("tft_lineup_group_list"); params["queue_id"] != "1100" ||
		params["tier_part"] != "255" || params["time_type"] != "d_grouping_v5" {
		t.Fatalf("分组查询参数错误：%v", params)
	}
	if got := jsString(stub.lastProxy("tft_lineup_group_list")["version_id"]); got != TftVersionIDGroup {
		t.Fatalf("分组应使用 dgroup 版本：%s", got)
	}
	if result.Dtstatdate != "2027-01-01" || result.Period != "d1" || result.TotalGroups != 1 {
		t.Fatalf("分组元信息错误：%+v", result)
	}
	group := result.Groups[0]
	if group.ID != "901" || group.GroupID != "10560" || group.Score.Float() != 0.9134 ||
		len(group.MainTraitIDs) != 1 || group.MainTraitIDs[0] != "10560" {
		t.Fatalf("分组内容错误：%+v", group)
	}
	if group.MainCarry == nil || group.MainCarry.HeroName != "烬" || !group.MainCarry.IsCarry {
		t.Fatalf("分组主C错误：%+v", group.MainCarry)
	}
	if len(group.Units) != 1 {
		t.Fatalf("分组单元数错误：%d", len(group.Units))
	}
	unit := group.Units[0]
	if unit.ID != "u1" || unit.Rank.Float() != 1 || unit.AvgRank.Float() != 2.652 ||
		unit.AvgRankDelta.Float() != -1.473 || unit.Top4Rate.Float() != 90.92 || unit.Top1Rate.Float() != 29.88 ||
		unit.PlayRate.Float() != 0.5 || unit.SampleCount.Float() != 1706 || unit.Population.Float() != 5000 ||
		unit.Unpopular {
		t.Fatalf("分组单元指标错误：%+v", unit)
	}
	if len(unit.Heroes) != 3 || len(unit.CoreHeroes) != 2 || !unit.CoreHeroes[0].IsCore {
		t.Fatalf("分组单元英雄错误：%+v", unit.Heroes)
	}
	if unit.MainCarry == nil || string(unit.MainCarry.ID) != "100602" || !unit.MainCarry.IsCarry {
		t.Fatalf("分组单元主C错误：%+v", unit.MainCarry)
	}
	if len(unit.Assist) != 1 || !unit.Assist[0].IsSubCarry || string(unit.Assist[0].ID) != "100639" {
		t.Fatalf("分组单元副C错误：%+v", unit.Assist)
	}
	if unit.SecondAssist == nil || string(unit.SecondAssist.ID) != "100593" || !unit.SecondAssist.IsSubCarry {
		t.Fatalf("分组单元第二副C错误：%+v", unit.SecondAssist)
	}
	if len(unit.Equips) != 4 {
		t.Fatalf("分组单元装备数错误：%d", len(unit.Equips))
	}
	if string(unit.Equips[0].HeroID) != "100602" || string(unit.Equips[2].HeroID) != "100639" ||
		string(unit.Equips[3].HeroID) != "100593" {
		t.Fatalf("分组单元装备归属错误：%+v", unit.Equips)
	}
	if len(unit.MainTraits) != 1 || unit.MainTraits[0].Name != "安可" || unit.MainTraits[0].Count.Float() != 4 {
		t.Fatalf("分组单元主羁绊错误：%+v", unit.MainTraits)
	}
	if len(unit.Augments) != 1 || unit.Augments[0].Name != "升级咯" || unit.Augments[0].Rank.Float() != 3 ||
		unit.Augments[0].Icon != "http://img/lv.png" {
		t.Fatalf("分组单元海克斯错误：%+v", unit.Augments)
	}
	if len(unit.StarDist) != 1 || string(unit.StarDist[0].HeroID) != "100602" ||
		unit.StarDist[0].OneStar.Float() != 5.52 || unit.StarDist[0].TwoStar.Float() != 91.61 ||
		unit.StarDist[0].ThreeStar.Float() != 3.05 {
		t.Fatalf("分组单元星级分布错误：%+v", unit.StarDist)
	}
	if len(unit.DesignateEquips) != 1 || unit.DesignateEquips[0].Name != "死亡之刃" ||
		unit.DesignateEquips[0].EquipRank.Float() != 1 || unit.DesignateEquips[0].SampleCount.Float() != 1200 ||
		string(unit.DesignateEquips[0].TopHeroID) != "100602" {
		t.Fatalf("分组单元指定装备错误：%+v", unit.DesignateEquips)
	}
	if unit.Params != "100593,100602,100639|10560,4|100602|10516,2" {
		t.Fatalf("分组单元参数键错误：%s", unit.Params)
	}
}

func TestTftSeason(t *testing.T) {
	stub := newTftStub(t)
	ctx := context.Background()
	season, err := TftSeason(ctx, true)
	if err != nil {
		t.Fatalf("赛季静态数据失败：%v", err)
	}
	if season.Mode != "tft" || season.Season != "S19" || season.Channel != "tft" {
		t.Fatalf("赛季元信息错误：%+v", season.OfficialSeason)
	}
	if season.SeasonName != "音乐赛季" || season.OfficialVersion != "16.24,16.23" {
		t.Fatalf("赛季名与版本错误：%q %q", season.SeasonName, season.OfficialVersion)
	}
	if len(season.OldSeasonNames) != 1 || season.OldSeasonNames[0] != "自然之力" {
		t.Fatalf("旧赛季名错误：%v", season.OldSeasonNames)
	}
	if len(season.Seasons) != 3 || season.Seasons[1].Season != "S18" || !season.Seasons[1].PreVersion ||
		len(season.Seasons[0].Versions) != 2 || season.Seasons[0].Name != "音乐赛季" {
		t.Fatalf("多季版本解析错误：%+v", season.Seasons)
	}
	hero := season.Heroes["100593"]
	if hero.Name() != "加里奥" || hero.Picture() != TftChampionImageBase+"da_galio19.png" ||
		hero.Num("price") != 3 || hero.Str("class") != "DA_Frontman19" || hero.Str("species") != "DA_Jazz19" {
		t.Fatalf("英雄条目错误：%v", hero)
	}
	if hero.Str("key") != "DA_Galio19" || hero.Str("contentId") != "100593" || hero.Str("heroType") != "主动" ||
		hero.Str("skillName") != "奏响风暴" || hero.Str("skillDesc") != "获得护盾" {
		t.Fatalf("英雄条目技能字段错误：%v", hero)
	}
	races, ok := hero.Value("races").([]string)
	if !ok || len(races) != 1 || races[0] != "爵士乐" {
		t.Fatalf("英雄种族错误：%v", hero.Value("races"))
	}
	traits, ok := hero.Value("traits").([]string)
	if !ok || len(traits) != 2 || traits[0] != "爵士乐" || traits[1] != "主唱" {
		t.Fatalf("英雄羁绊错误：%v", hero.Value("traits"))
	}
	equip := season.Equips["DA_Deathblade"]
	if equip.Name() != "死亡之刃" || equip.Str("type") != "成型装备" || equip.Str("equipTypeId") != "2" ||
		equip.Str("equipId") != "1001" || equip.Str("desc") != "+攻击力" || equip.Str("keywords") != "攻击" {
		t.Fatalf("装备条目错误：%v", equip)
	}
	formula, ok := equip.Value("formula").([]string)
	if !ok || len(formula) != 2 || formula[0] != "DA_BFSword" || equip.Str("synthesis1") != "DA_BFSword" {
		t.Fatalf("装备配方错误：%v", equip.Value("formula"))
	}
	if len(season.Recipes) != 1 || season.Recipes[0].EquipID != "DA_Deathblade" ||
		season.Recipes[0].Name != "死亡之刃" || len(season.Recipes[0].Components) != 2 {
		t.Fatalf("配方列表错误：%+v", season.Recipes)
	}
	trait, ok := season.Traits["10516|2"]
	if !ok {
		t.Fatalf("羁绊条目缺失：%d", len(season.Traits))
	}
	if trait.Name() != "爵士乐" || trait.Str("level") != "2" || trait.Str("num") != "2" ||
		trait.Str("color") != "#222222" || trait.Str("desc") != "爵士介绍" ||
		trait.Str("realDesc") != "2个爵士" || trait.Str("traitId") != "10516" ||
		trait.Str("characterid") != "DA_Jazz19" || trait.Str("kind") != "race" {
		t.Fatalf("羁绊条目字段错误：%v", trait)
	}
	levels, ok := trait.Value("levels").([]string)
	if !ok || len(levels) != 2 || levels[0] != "2" || levels[1] != "3" {
		t.Fatalf("羁绊档位顺序错误：%v", trait.Value("levels"))
	}
	heroIDs, ok := trait.Value("heroIds").([]string)
	if !ok || len(heroIDs) != 2 || heroIDs[0] != "100593" || heroIDs[1] != "100639" {
		t.Fatalf("羁绊英雄反查错误：%v", trait.Value("heroIds"))
	}
	thresh4, ok := season.Traits["10560|4"]
	if !ok || thresh4.Str("color") != "#ddeeff" || thresh4.Str("kind") != "job" || thresh4.Str("realDesc") != "4个安可" {
		t.Fatalf("职业羁绊条目错误：%v", thresh4)
	}
	hex := season.Hexes["DA_LevelUp"]
	if hex.Name() != "升级咯" || hex.Num("level") != 3 || hex.Str("desc") != "获得经验" ||
		hex.Str("hexId") != "2001" || hex.Str("key") != "DA_LevelUp" || hex.Str("isShow") != "1" {
		t.Fatalf("海克斯条目错误：%v", hex)
	}
	if len(stub.queryLog) == 0 {
		t.Fatalf("静态数据应发起请求")
	}

	again, err := TftSeason(ctx, false)
	if err != nil {
		t.Fatalf("缓存赛季失败：%v", err)
	}
	if again.SeasonName != "音乐赛季" {
		t.Fatalf("缓存赛季内容错误：%+v", again.OfficialSeason)
	}
}

func TestTftSeasonEntryLookup(t *testing.T) {
	newTftStub(t)
	ctx := context.Background()
	result, err := TftSeason(ctx, false)
	if err != nil {
		t.Fatalf("赛季静态数据失败：%v", err)
	}
	season := &result.OfficialSeason
	if entry := TftSeasonEntry(nil, SeasonKindHero, "100593"); entry != nil {
		t.Fatalf("空赛季应返回空条目：%v", entry)
	}
	if entry := TftSeasonEntry(season, SeasonKindHero, "  "); entry != nil {
		t.Fatalf("空 ID 应返回空条目：%v", entry)
	}
	if entry := TftSeasonEntry(season, SeasonKindHero, "100593"); entry == nil || entry.Name() != "加里奥" {
		t.Fatalf("英雄直查失败：%v", entry)
	}
	if entry := TftSeasonEntry(season, SeasonKindHero, "da_galio19"); entry == nil || entry.Name() != "加里奥" {
		t.Fatalf("英雄字母键查失败：%v", entry)
	}
	if entry := TftSeasonEntry(season, SeasonKindHero, "DA_GALIO19"); entry == nil || entry.Name() != "加里奥" {
		t.Fatalf("英雄大写键查失败：%v", entry)
	}
	if entry := TftSeasonEntry(season, SeasonKindEquip, "DA_Deathblade"); entry == nil || entry.Name() != "死亡之刃" {
		t.Fatalf("装备查失败：%v", entry)
	}
	if entry := TftSeasonEntry(season, SeasonKindTrait, "10516"); entry == nil || entry.Name() != "爵士乐" {
		t.Fatalf("羁绊查失败：%v", entry)
	}
	if entry := TftSeasonEntry(season, SeasonKindHex, "2001"); entry == nil || entry.Name() != "升级咯" {
		t.Fatalf("海克斯查失败：%v", entry)
	}
	if entry := TftSeasonEntry(season, SeasonKindHex, "不存在"); entry != nil {
		t.Fatalf("未知条目应为空：%v", entry)
	}
	if got := TftSeasonHeroPicture(season, "100593"); got != TftChampionImageBase+"da_galio19.png" {
		t.Fatalf("英雄图错误：%q", got)
	}
	if got := TftSeasonEquipPicture(season, "DA_Deathblade"); got != "http://img/db.png" {
		t.Fatalf("装备图错误：%q", got)
	}
	if got := TftSeasonTraitPicture(season, "10516"); got != "http://img/jazz.png" {
		t.Fatalf("羁绊图错误：%q", got)
	}
	if got := TftSeasonHexPicture(season, "DA_LevelUp"); got != "http://img/lv.png" {
		t.Fatalf("海克斯图错误：%q", got)
	}
	if got := TftSeasonHeroPicture(season, "不存在"); got != "" {
		t.Fatalf("未知英雄图应为空：%q", got)
	}
	if got := TftSeasonEntryName(season, SeasonKindHero, "100593", ""); got != "加里奥" {
		t.Fatalf("条目名错误：%q", got)
	}
	if got := TftSeasonEntryName(season, SeasonKindHero, "不存在", "备用"); got != "备用" {
		t.Fatalf("条目名兜底错误：%q", got)
	}
	if got := TftSeasonEntryName(season, SeasonKindHero, "不存在", ""); got != "不存在" {
		t.Fatalf("条目名末级兜底错误：%q", got)
	}
}

func TestTftExplorerChoicesAndOptions(t *testing.T) {
	newTftStub(t)
	ctx := context.Background()
	result, err := TftSeason(ctx, false)
	if err != nil {
		t.Fatalf("赛季静态数据失败：%v", err)
	}
	season := &result.OfficialSeason
	empty := TftExplorerChoices(nil)
	if len(empty.Hero) != 0 || len(empty.Equip) != 0 || len(empty.Trait) != 0 || len(empty.Augment) != 0 {
		t.Fatalf("空赛季下拉项应为空：%+v", empty)
	}
	choices := TftExplorerChoices(season)
	if len(choices.Hero) != 3 {
		t.Fatalf("英雄下拉项数量错误：%d", len(choices.Hero))
	}
	heroKeys := map[string]string{}
	for _, choice := range choices.Hero {
		heroKeys[choice.Key] = choice.Name
	}
	if heroKeys["DA_Galio19"] != "加里奥" || heroKeys["DA_Jhin19"] != "烬" || heroKeys["DA_Sona19"] != "娑娜" {
		t.Fatalf("英雄下拉项内容错误：%v", heroKeys)
	}
	for i := 1; i < len(choices.Hero); i++ {
		if choices.Hero[i-1].Name > choices.Hero[i].Name {
			t.Fatalf("下拉项应按名称排序：%v", choices.Hero)
		}
	}
	if len(choices.Equip) != 2 || choices.Equip[0].Key == "" {
		t.Fatalf("装备下拉项错误：%+v", choices.Equip)
	}
	if len(choices.Trait) != 4 {
		t.Fatalf("羁绊下拉项应按 characterid 去重：%v", choices.Trait)
	}
	traitKeys := map[string]string{}
	for _, choice := range choices.Trait {
		traitKeys[choice.Key] = choice.Name
	}
	if traitKeys["DA_Jazz19"] != "爵士乐" || traitKeys["DA_Encore19"] != "安可" {
		t.Fatalf("羁绊下拉项内容错误：%v", traitKeys)
	}
	if len(choices.Augment) != 2 {
		t.Fatalf("海克斯下拉项数量错误：%v", choices.Augment)
	}
	selection := ExplorerSelection{
		Heroes: []ExplorerTarget{{ID: "100593", Name: "加里奥"}, {ID: "  ", Name: "空"}},
		Equips: []ExplorerTarget{{ID: "DA_Deathblade", Name: "死亡之刃"}},
		Traits: []ExplorerTarget{{ID: "10516", Name: "爵士乐"}},
		Hexes:  []ExplorerTarget{{ID: "DA_LevelUp", Name: "升级咯"}},
	}
	options := TftFilterOptions(selection)
	if len(options) != 4 {
		t.Fatalf("筛选条件数错误：%+v", options)
	}
	if options[0].Type != "hero" || options[0].Key != "100593" || options[1].Type != "equip" ||
		options[2].Type != "trait" || options[3].Type != "augment" || options[3].Key != "DA_LevelUp" {
		t.Fatalf("筛选条件内容错误：%+v", options)
	}
}

func TestTftExplorer(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_lineup_rank", `{"result":0,"data":[
`+strings.Replace(tftRankRowA, `"comp_s":"1000"`, `"comp_s":"1000"`, 1)+`,
{"comp_s":"3000","top4_cnt":"2400","top1_cnt":"600","avg_rank":"4.0","comp_rate":"0.5","tier":"B",
"lineup":{"chess_ids":["100593"],"main_c_chess_id":"100593"},
"champion_content_id_num":["100593"],"mc_champion_id_num":"100593",
"main_traits":[{"trait_id":"10516","chess_num":"2"}],"minor_traits":[],
"lineup_tag":"","main_c_chess_equip":[],"assist_chess_equip":[],"second_assist_chess_equip":[]}]}`)
	ctx := context.Background()
	selection := ExplorerSelection{Heroes: []ExplorerTarget{{ID: "100593", Name: "加里奥"}}}
	result, err := TftExplorer(ctx, selection, TftWindowOptions{Date: "2026-12-20"})
	if err != nil {
		t.Fatalf("检索失败：%v", err)
	}
	params := stub.lastProxyParams("tft_lineup_rank")
	if params["limit"] != "100" || params["minSampleSize"] != "10" || params["version"] != "16.24" {
		t.Fatalf("检索参数错误：%v", params)
	}
	if params["filterOptions"] != `[{"type":"hero","key":"100593"}]` {
		t.Fatalf("检索筛选序列化错误：%q", params["filterOptions"])
	}
	if result.SetID != 0 || result.GameVersion != "16.24" || len(result.Comps) != 2 {
		t.Fatalf("检索结果字段错误：%+v", result)
	}
	if result.Overview == nil {
		t.Fatalf("检索概览不应为空")
	}
	if result.Overview.BattleCount.Float() != 4000 || result.Overview.AvgPlacement.Float() != 3.8 ||
		result.Overview.Top4Rate.Float() != 75 || result.Overview.TopRate.Float() != 17.5 {
		t.Fatalf("检索概览指标错误：%+v", result.Overview)
	}
	if result.Comps[0].Title != "烬 · 运营" || result.Comps[1].Name != "爵士乐 加里奥" {
		t.Fatalf("检索阵容标题错误：%v", result.Comps)
	}
	empty, err := TftExplorer(ctx, ExplorerSelection{}, TftWindowOptions{Date: "2026-12-20"})
	if err != nil {
		t.Fatalf("空筛选检索失败：%v", err)
	}
	if got := stub.lastProxyParams("tft_lineup_rank")["filterOptions"]; got != "" {
		t.Fatalf("空筛选应传空串：%q", got)
	}
	if empty.Overview == nil && len(empty.Comps) == 0 {
		t.Fatalf("空筛选结果错误：%+v", empty)
	}
	if got := tftExplorerOverviewOf([]map[string]any{{"comp_s": "0"}}); got != nil {
		t.Fatalf("零样本不应产出概览：%+v", got)
	}
}

func TestTftLenientParseAndDecodeBlock(t *testing.T) {
	raw := "{\"line_name\":\"第一行\n第二行\"}"
	parsed := tftLenientParse(raw)
	if got := jsString(parsed["line_name"]); got != "第一行\n第二行" {
		t.Fatalf("容错解析错误：%q", got)
	}
	if got := tftLenientParse(map[string]any{"a": 1}); got["a"] != 1 {
		t.Fatalf("对象应原样返回：%v", got)
	}
	if got := tftLenientParse(""); len(got) != 0 {
		t.Fatalf("空串应为空对象：%v", got)
	}
	if got := tftLenientParse("not json"); len(got) != 0 {
		t.Fatalf("非法文本应为空对象：%v", got)
	}
	if got := tftDecodeBlock("前期过渡：用<b>加里奥</b>带装备。<br>2-1上3人口"); got != "前期过渡：用 加里奥 带装备。\n2-1上3人口" {
		t.Fatalf("文本块解码错误：%q", got)
	}
	if got := tftDecodeBlock("<p>第一段</p><p>第二段</p>"); got != "第一段\n第二段" {
		t.Fatalf("段落分隔错误：%q", got)
	}
	if got := tftDecodeBlock("   "); got != "" {
		t.Fatalf("空白文本块应为空：%q", got)
	}
}

func TestTftLineupDetailOf(t *testing.T) {
	raw := map[string]any{
		"line_name":       "【爵士95】<b>3爵士</b>",
		"line_tag":        "运营",
		"line_feature":    "8级大成",
		"early_info":      "前期过渡：用<b>加里奥</b>带装备。<br>2-1上3人口",
		"d_time":          "3-2上8级",
		"equipment_info":  "烬：死亡之刃",
		"location_info":   "前排：加里奥",
		"enemy_info":      "对面物理多时换反甲",
		"hex_info":        "优先拿强化符文",
		"equipment_order": " 1,2,3 ",
		"hexbuff":         map[string]any{"recomm": " DA_LevelUp ", "replace": ""},
		"hero_location": []any{map[string]any{
			"hero_id": "100593", "chess_type": "1", "equipment_id": "DA_Deathblade",
			"location": "1,3", "is_carry_hero": false, "numStar": 2,
		}},
		"hero_location_l6":         []any{map[string]any{"hero_id": "100639", "chess_type": "1", "equipment_id": "", "location": "0,0"}},
		"hero_location_l8":         []any{map[string]any{"hero_id": "100602", "chess_type": "1", "equipment_id": "DA_Deathblade", "location": "4,2", "is_carry_hero": true, "numStar": 3}},
		"hero_location_l9":         []any{map[string]any{"hero_id": "100602", "location": "4,2", "is_carry_hero": true}},
		"y21_early_heros":          []any{map[string]any{"hero_id": "100639"}},
		"y21_metaphase_heros":      []any{map[string]any{"hero_id": "100593"}},
		"carry_hero_equip_replace": map[string]any{"main": "DA_Deathblade", "backup": "DA_BFSword"},
		"contact":                  []any{map[string]any{"id": "DA_Jazz19", "name": "爵士乐", "type": "race", "num": 3}},
		"hero_replace":             []any{map[string]any{"hero_id": "100602", "replace_heros": "100639"}},
		"needLevel":                8,
		"early_round":              "2-1",
		"metaphase_round":          "3-2",
		"shareCode":                "code-1",
		"hero_location_l7":         []any{map[string]any{"hero_id": "100602"}},
	}
	detail := TftLineupDetailOf(raw)
	if detail.LineName != "【爵士95】3爵士" || detail.LineTag != "运营" || detail.LineFeature != "8级大成" {
		t.Fatalf("标题字段错误：%+v", detail)
	}
	if detail.EarlyInfo != "前期过渡：用 加里奥 带装备。\n2-1上3人口" || detail.DTime != "3-2上8级" {
		t.Fatalf("说明字段解码错误：%q %q", detail.EarlyInfo, detail.DTime)
	}
	if detail.EquipmentOrder != "1,2,3" || detail.Hexbuff.Recomm != "DA_LevelUp" || detail.Hexbuff.Replace != "" {
		t.Fatalf("表头字段错误：%+v %+v", detail.EquipmentOrder, detail.Hexbuff)
	}
	if len(detail.HeroLocation) != 1 || detail.HeroLocation[0].NumStar.Float() != 2 ||
		string(detail.HeroLocation[0].HeroID) != "100593" || detail.HeroLocation[0].IsCarryHero {
		t.Fatalf("站位列表错误：%+v", detail.HeroLocation)
	}
	if len(detail.LevelMap) != 3 {
		t.Fatalf("等级站位分组错误：%v", detail.LevelMap)
	}
	if len(detail.LevelMap["6"]) != 1 || len(detail.LevelMap["8"]) != 1 || len(detail.LevelMap["9"]) != 1 {
		t.Fatalf("等级站位分组内容错误：%v", detail.LevelMap)
	}
	if !detail.LevelMap["8"][0].IsCarryHero || detail.LevelMap["8"][0].NumStar.Float() != 3 {
		t.Fatalf("等级站位标记错误：%+v", detail.LevelMap["8"][0])
	}
	if len(detail.Y21EarlyHeros) != 1 || len(detail.Y21MetaphaseHeros) != 1 {
		t.Fatalf("阶段英雄错误：%+v %+v", detail.Y21EarlyHeros, detail.Y21MetaphaseHeros)
	}
	if detail.CarryHeroEquipReplace.Main != "DA_Deathblade" || detail.CarryHeroEquipReplace.Backup != "DA_BFSword" {
		t.Fatalf("主C替换错误：%+v", detail.CarryHeroEquipReplace)
	}
	if len(detail.Contact) != 1 || detail.Contact[0].Name != "爵士乐" || detail.Contact[0].Num.Float() != 3 {
		t.Fatalf("羁绊联系错误：%+v", detail.Contact)
	}
	if len(detail.HeroReplace) != 1 || string(detail.HeroReplace[0].HeroID) != "100602" ||
		detail.HeroReplace[0].ReplaceHeros != "100639" {
		t.Fatalf("英雄替换错误：%+v", detail.HeroReplace)
	}
	if detail.NeedLevel.Float() != 8 || detail.EarlyRound != "2-1" || detail.MetaphaseRound != "3-2" ||
		detail.ShareCode != "" {
		t.Fatalf("附加字段错误：%+v", detail)
	}
	noPrimary := TftLineupDetailOf(map[string]any{
		"hero_location": []any{map[string]any{"hero_id": "100593", "location": "1,3"}},
	})
	if len(noPrimary.LevelMap) != 1 || len(noPrimary.LevelMap["9"]) != 1 {
		t.Fatalf("缺 9 级站位应回落主站位：%v", noPrimary.LevelMap)
	}
	if len(noPrimary.HeroLocation) != 1 {
		t.Fatalf("主站位应保留：%+v", noPrimary.HeroLocation)
	}
	skipped := TftLineupDetailOf(map[string]any{
		"hero_location": []any{map[string]any{"hero_id": "  "}, map[string]any{"hero_id": "100593"}},
	})
	if len(skipped.HeroLocation) != 1 {
		t.Fatalf("空 hero_id 应被剔除：%+v", skipped.HeroLocation)
	}
}

func TestTftOfficialLineups(t *testing.T) {
	stub := newTftStub(t)
	detail := `{\"line_name\":\"【爵士95】\",\"line_tag\":\"运营\",\"shareCode\":\"sc-9\",\"hero_location\":[{\"hero_id\":\"100593\",\"location\":\"1,3\"}]}`
	stub.setFile("/lineup", `{"time":"2026-12-20 10:00:00","lineup_list":[
{"id":" 10 ","detail":"`+detail+`","lineupauthor_data":{"name":"作者A"},"rel_time":"2026-12-19","like":123,"mode_type":"2","channel":"tft","quality":"<i>精品</i>"},
{"id":"11","detail":{"line_name":"【护卫95】","hero_location":[{"hero_id":"100602","location":"4,2"}]},"lineupauthor_data":{"name":"作者B"},"like":"88"},
{"id":"","detail":"{}"}]}`)
	ctx := context.Background()
	result, err := TftOfficialLineups(ctx)
	if err != nil {
		t.Fatalf("官方阵容失败：%v", err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("官方阵容条数错误：%d", len(result.Items))
	}
	first := result.Items[0]
	if string(first.ID) != "10" || first.Name != "【爵士95】" || first.Author != "作者A" ||
		first.RelTime != "2026-12-19" || first.ModeType != "2" || first.Channel != "tft" ||
		first.Quality != "精品" || first.ShareCode != "" {
		t.Fatalf("官方阵容字段错误：%+v", first)
	}
	if first.Like.String() != "123" {
		t.Fatalf("点赞字段错误：%q", first.Like.String())
	}
	if len(first.Detail.HeroLocation) != 1 || len(first.Detail.LevelMap) != 1 {
		t.Fatalf("官方阵容详情错误：%+v", first.Detail)
	}
	second := result.Items[1]
	if string(second.ID) != "11" || second.Name != "【护卫95】" || second.Author != "作者B" {
		t.Fatalf("内联详情阵容字段错误：%+v", second)
	}
	if second.Like.String() != "88" {
		t.Fatalf("字符串点赞字段错误：%q", second.Like.String())
	}
	found, err := TftOfficialLineup(ctx, " 11 ")
	if err != nil || found == nil || string(found.ID) != "11" {
		t.Fatalf("按 id 查找失败：%v %v", found, err)
	}
	missing, err := TftOfficialLineup(ctx, "12")
	if err != nil || missing != nil {
		t.Fatalf("未知 id 应返回空：%v %v", missing, err)
	}
	if empty, err := TftOfficialLineup(ctx, "  "); err != nil || empty != nil {
		t.Fatalf("空 id 应返回空：%v %v", empty, err)
	}
}

func TestTftNews(t *testing.T) {
	stub := newTftStub(t)
	if got := TftNewsSign(1700000000); got != "1ac5a2eeef2483edb98e3f957003afca" {
		t.Fatalf("公告签名错误：%s", got)
	}
	stub.setFile("/newslist", `{"data":{"total":3,"items":[
{"iDocID":" 1001 ","sTitle":"<b>公告</b>  标题","sAuthor":"作者","sCreated":"2026-12-01","sIdxTime":"2026-12-02"},
{"iDocID":"","sTitle":"无效"}]}}`)
	stub.setFile("/newsdetail", `{"data":{"sTitle":"<b>公告</b>","sAuthor":"作者","sCreated":"2026-12-01","sIdxTime":"2026-12-02","sContent":"<p>正文</p><p>第二行</p>"}}`)
	ctx := context.Background()
	list, err := TftNewsList(ctx, 2, 5)
	if err != nil {
		t.Fatalf("公告列表失败：%v", err)
	}
	query := stub.lastQuery()
	if !strings.Contains(query, "serviceId=245&source=zm&tagids=118531&typeids=1&logic=and&start=2&limit=5") {
		t.Fatalf("公告列表查询参数错误：%s", query)
	}
	if list.Total == nil || *list.Total != 3 || list.Start != 2 || list.Limit != 5 {
		t.Fatalf("公告列表元信息错误：%+v", list)
	}
	if len(list.Items) != 1 {
		t.Fatalf("公告列表条数错误：%d", len(list.Items))
	}
	item := list.Items[0]
	if item.ID != "1001" || item.Title != "公告 标题" || item.Author != "作者" ||
		item.Created != "2026-12-01" || item.PublishTime != "2026-12-02" {
		t.Fatalf("公告条目字段错误：%+v", item)
	}
	defaulted, err := TftNewsList(ctx, -3, 0)
	if err != nil {
		t.Fatalf("默认分页失败：%v", err)
	}
	if defaulted.Start != 0 || defaulted.Limit != TftNewsPageSize {
		t.Fatalf("默认分页错误：%+v", defaulted)
	}
	detail, err := TftNewsDetail(ctx, " 1001 ")
	if err != nil {
		t.Fatalf("公告详情失败：%v", err)
	}
	if !strings.Contains(stub.lastQuery(), "ibiz=245&source=zm&subBiz=0") ||
		!strings.Contains(stub.lastQuery(), "detailFlag=1") || !strings.Contains(stub.lastQuery(), "id=1001") {
		t.Fatalf("公告详情查询参数错误：%s", stub.lastQuery())
	}
	if detail.ID != "1001" || detail.Title != "公告" || detail.Author != "作者" {
		t.Fatalf("公告详情字段错误：%+v", detail)
	}
	if !strings.Contains(detail.HTML, "<p>正文</p>") || !strings.Contains(detail.Text, "正文") ||
		strings.Contains(detail.Text, "<p>") {
		t.Fatalf("公告详情正文错误：%q %q", detail.HTML, detail.Text)
	}
	if _, err := TftNewsDetail(ctx, "  "); err == nil {
		t.Fatalf("空公告 id 应报错")
	} else if code, ok := TftErrorResultCode(err); !ok || code != 100 {
		t.Fatalf("空公告 id 错误码错误：%v", err)
	}
	stub.setFile("/newsdetail", `{"data":[{"sTitle":"列表式","sDesc":"摘要<br>第二段"}]}`)
	fallback, err := TftNewsDetail(ctx, "2002")
	if err != nil {
		t.Fatalf("列表式公告详情失败：%v", err)
	}
	if fallback.Title != "列表式" || fallback.HTML != "" || fallback.Text != "摘要\n第二段" {
		t.Fatalf("摘要回退错误：%+v", fallback)
	}
	stub.setFile("/newsdetail", `{"data":null}`)
	if _, err := TftNewsDetail(ctx, "3003"); err == nil || err.Error() != "公告不存在或已下线" {
		t.Fatalf("下线公告错误：%v", err)
	}
}

func TestTftStaticRowsPayloadShapes(t *testing.T) {
	if got := tftRowsOfPayload(map[string]any{"data": []any{map[string]any{"a": 1}}}); len(got) != 1 {
		t.Fatalf("data 数组解析错误：%v", got)
	}
	if got := tftRowsOfPayload(map[string]any{"100593": map[string]any{"chessId": "100593"}, "100602": map[string]any{"chessId": "100602"}}); len(got) != 2 {
		t.Fatalf("对象映射解析错误：%v", got)
	}
	if got := tftRowsOfPayload([]any{map[string]any{"a": 1}}); len(got) != 1 {
		t.Fatalf("数组解析错误：%v", got)
	}
	if got := tftRowsOfPayload("text"); len(got) != 0 {
		t.Fatalf("非结构化载荷应为空：%v", got)
	}
}

func TestTftCachesReset(t *testing.T) {
	stub := newTftStub(t)
	stub.setAlias("tft_match_overview", `{"result":0,"data":[{"total_games":"10"}]}`)
	ctx := context.Background()
	if _, err := tftCachedProxy(ctx, "tft_match_overview", map[string]string{"x": "1"}, tftStatTTL, TftVersionID); err != nil {
		t.Fatalf("代理失败：%v", err)
	}
	ResetTftCaches()
	if _, err := tftCachedProxy(ctx, "tft_match_overview", map[string]string{"x": "1"}, tftStatTTL, TftVersionID); err != nil {
		t.Fatalf("重置后代理失败：%v", err)
	}
	count := 0
	stub.mu.Lock()
	for _, call := range stub.proxyCalls {
		if jsString(call["req_alias"]) == "tft_match_overview" {
			count++
		}
	}
	stub.mu.Unlock()
	if count != 2 {
		t.Fatalf("重置后应重新请求，实际 %d 次", count)
	}
	if _, ok := tftProxyCache.get("missing", tftStatTTL); ok {
		t.Fatalf("未命中缓存不应返回")
	}
}

func TestTftSeasonForceClearsStaticRows(t *testing.T) {
	stub := newTftStub(t)
	ctx := context.Background()
	if _, err := TftSeason(ctx, true); err != nil {
		t.Fatalf("首次赛季失败：%v", err)
	}
	stub.setFile("/chess", `{"data":[{"chessId":"100593","name":"da_galio19.png","displayName":"加里奥","raceIds":"DA_Jazz19","jobIds":"DA_Frontman19","price":"9","races":"爵士乐","jobs":"主唱","hero_EN_name":"DA_Galio19"}]}`)
	cached, err := TftSeason(ctx, false)
	if err != nil {
		t.Fatalf("缓存赛季失败：%v", err)
	}
	if cached.Heroes["100593"].Num("price") != 3 {
		t.Fatalf("非强制应命中缓存：%v", cached.Heroes["100593"])
	}
	forced, err := TftSeason(ctx, true)
	if err != nil {
		t.Fatalf("强制赛季失败：%v", err)
	}
	if forced.Heroes["100593"].Num("price") != 9 {
		t.Fatalf("强制刷新应重新拉取：%v", forced.Heroes["100593"])
	}
	if _, _, err := TftHeroOf(ctx, "100593"); err != nil {
		t.Fatalf("英雄索引查询失败：%v", err)
	}
}

func TestTftStaticIndexLookups(t *testing.T) {
	newTftStub(t)
	ctx := context.Background()
	info, ok, err := TftHeroOf(ctx, "DA_Galio19")
	if err != nil || !ok {
		t.Fatalf("英雄查询失败：%v %v", ok, err)
	}
	if info.Name != "加里奥" || info.Price.Float() != 3 || info.SkillName != "奏响风暴" ||
		len(info.Traits) != 2 || info.ContentID != "100593" {
		t.Fatalf("英雄信息错误：%+v", info)
	}
	equip, ok, err := TftEquipOf(ctx, "DA_Deathblade")
	if err != nil || !ok {
		t.Fatalf("装备查询失败：%v %v", ok, err)
	}
	if equip.Name != "死亡之刃" || equip.TypeLabel != "成型装备" || len(equip.Components) != 2 {
		t.Fatalf("装备信息错误：%+v", equip)
	}
	trait, ok, err := TftTraitOf(ctx, "10516,2")
	if err != nil || !ok {
		t.Fatalf("羁绊查询失败：%v %v", ok, err)
	}
	if trait.Name != "爵士乐" || trait.Kind != "race" || len(trait.Thresholds) != 2 {
		t.Fatalf("羁绊信息错误：%+v", trait)
	}
	hex, ok, err := TftHexOf(ctx, "DA_LevelUp")
	if err != nil || !ok {
		t.Fatalf("海克斯查询失败：%v %v", ok, err)
	}
	if hex.Name != "升级咯" || hex.Level.Float() != 3 || hex.HexID != "2001" {
		t.Fatalf("海克斯信息错误：%+v", hex)
	}
	if _, ok, _ := TftHeroOf(ctx, "不存在"); ok {
		t.Fatalf("未知英雄不应命中")
	}
	index, err := tftStaticIndexOf(ctx)
	if err != nil {
		t.Fatalf("索引构建失败：%v", err)
	}
	if got := tftEmblemName(index, "DA_Jazz19_Emblem"); got != "爵士乐" {
		t.Fatalf("纹章名解析错误：%s", got)
	}
	if got := tftEmblemName(index, "DA_Unknown"); got != "DA_Unknown" {
		t.Fatalf("未知纹章应回落原名：%s", got)
	}
}

func TestTftJSONShapes(t *testing.T) {
	summary := TftCompSummary{
		CompSummary: CompSummary{CompID: "a", Name: "n", DataMode: "tft"},
		Title:       "n",
		Tag:         "运营",
		Params:      "a",
	}
	encoded, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	text := string(encoded)
	for _, field := range []string{`"compId":"a"`, `"title":"n"`, `"tag":"运营"`, `"params":"a"`, `"dataMode":"tft"`} {
		if !strings.Contains(text, field) {
			t.Fatalf("序列化缺少 %s：%s", field, text)
		}
	}
	if !strings.Contains(text, `"avgRankDelta":null`) {
		t.Fatalf("缺省指标应序列化为 null：%s", text)
	}
	pieces := tftEmptyPieces("k")
	if len(pieces.Heroes.Heroes) != 0 || len(pieces.Equips.Equips) != 0 || len(pieces.Hexes.Hexes) != 0 ||
		len(pieces.BattleBuilds) != 0 || len(pieces.Trend.Trend) != 0 {
		t.Fatalf("空分片应为空集合：%+v", pieces)
	}
	if string(pieces.Heroes.CompID) != "k" || string(pieces.Trend.CompID) != "k" {
		t.Fatalf("空分片应带 compId：%+v", pieces)
	}
	if encoded, err := json.Marshal(pieces); err != nil || !strings.Contains(string(encoded), `"battle-builds":[]`) {
		t.Fatalf("分片序列化错误：%v %s", err, encoded)
	}
}
