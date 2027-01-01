package data

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSessionCookie(t *testing.T) {
	session := ZmSession{
		AppID:          "",
		OpenID:         "OPENID",
		AccessToken:    "AT",
		Wt:             "WT",
		UserID:         "U1",
		AccountTypeNum: 0,
	}
	want := "clientType=9; appid=wx5a4a8ac0fd48303a; acctype=wx; openid=OPENID; access_token=AT; userId=U1; accountType=5; tid=WT;"
	if got := SessionCookie(session); got != want {
		t.Fatalf("cookie 错误：%q", got)
	}
	fallbackToken := session
	fallbackToken.AccessToken = ""
	fallbackToken.AccountTypeNum = 2
	if got := SessionCookie(fallbackToken); !strings.Contains(got, "access_token=WT") || !strings.Contains(got, "accountType=2") {
		t.Fatalf("空 access_token 应回退到 wt：%q", got)
	}
}

func TestParseLooseObject(t *testing.T) {
	if _, ok := parseLooseObject(`{"result":0,"data":{"a":1}}`); !ok {
		t.Fatalf("正常 JSON 应解析")
	}
	joined := `{"result":0,"data":{"a":1}}{"result":1,"data":null}`
	cleaned, ok := parseLooseObject(joined)
	if !ok {
		t.Fatalf("拼接 JSON 应截断后解析")
	}
	var env zmEnvelope
	if err := json.Unmarshal(cleaned, &env); err != nil {
		t.Fatalf("截断结果不是合法 JSON：%v", err)
	}
	if result, ok := env.resultNumber(); !ok || result != 0 {
		t.Fatalf("截断结果字段错误：%+v", env)
	}
	if _, ok := parseLooseObject("not json at all"); ok {
		t.Fatalf("非 JSON 应失败")
	}
	if _, ok := parseLooseObject("[1,2,3]"); ok {
		t.Fatalf("数组不应被视为对象")
	}
	if _, ok := parseLooseObject("null"); ok {
		t.Fatalf("null 不应被视为对象")
	}
}

func TestZmEnvelopeResultMapping(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		code    ZmErrorCode
		message string
	}{
		{"登录失效", `{"result":1001}`, ZmErrorCodeExpired, "登录已失效，请重新扫码登录。"},
		{"战绩未公开", `{"result":100}`, ZmErrorCodeRestricted, "该账号的近期战绩未公开。"},
		{"搜索频繁", `{"result":3,"err_msg":"Search limit exceeded"}`, ZmErrorCodeLimited, "搜索太频繁，请稍后再试。"},
		{"搜索频繁大小写", `{"result":3,"msg":"SEARCH LIMIT"}`, ZmErrorCodeLimited, "搜索太频繁，请稍后再试。"},
		{"其它错误", `{"result":3,"errMsg":"未知"}`, ZmErrorCodeUnknown, "请求失败，请稍后重试。"},
		{"空响应", `{}`, ZmErrorCodeUnknown, "请求失败，请稍后重试。"},
	}
	for _, item := range cases {
		var env zmEnvelope
		if err := json.Unmarshal([]byte(item.body), &env); err != nil {
			t.Fatalf("%s：解析失败 %v", item.name, err)
		}
		_, err := requireData(env)
		if err == nil {
			t.Fatalf("%s：应报错", item.name)
		}
		zmErr, ok := err.(*ZmError)
		if !ok {
			t.Fatalf("%s：应返回 ZmError", item.name)
		}
		if zmErr.Code != item.code || zmErr.Message != item.message {
			t.Fatalf("%s：应为 %s/%s，实际 %s/%s", item.name, item.code, item.message, zmErr.Code, zmErr.Message)
		}
		if ZmErrorCodeOf(err) != item.code {
			t.Fatalf("%s：错误码读取不一致", item.name)
		}
	}
	var okEnv zmEnvelope
	if err := json.Unmarshal([]byte(`{"result":0,"data":{"x":1}}`), &okEnv); err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if _, err := requireData(okEnv); err != nil {
		t.Fatalf("成功响应不应报错：%v", err)
	}
	falsyData := zmEnvelope{Result: float64(0), Data: json.RawMessage(`0`)}
	if _, err := requireData(falsyData); err == nil {
		t.Fatalf("data 为 0 时应按缺失处理")
	}
	if _, err := requireData(zmEnvelope{Result: float64(0), Data: json.RawMessage(`{}`)}); err != nil {
		t.Fatalf("data 为空对象应视为有值：%v", err)
	}
}

func TestRequestWxQr(t *testing.T) {
	var ticketBody map[string]any
	var pollPath string
	var pollQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/go/auth/get_sdk_ticket":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
				ticketBody = body
			}
			if cookie := r.Header.Get("Cookie"); cookie != zmAnonCookie {
				t.Errorf("取票 cookie 错误：%q", cookie)
			}
			if agent := r.Header.Get("User-Agent"); agent != zmUserAgent {
				t.Errorf("取票 UA 错误：%q", agent)
			}
			_, _ = w.Write([]byte(`{"result":0,"data":{"ticket":"TICKET"}}`))
		default:
			pollPath = r.URL.Path
			pollQuery = r.URL.Query()
			_, _ = w.Write([]byte(`{"errcode":0,"uuid":"UUID-1","appname":"金铲铲之战","qrcode":{"qrcodebase64":"BASE64DATA"}}`))
		}
	}))
	defer server.Close()
	previousOrigin, previousQR := ZmOrigin, ZmQrConnect
	ZmOrigin = server.URL
	ZmQrConnect = server.URL + "/qrconnect"
	t.Cleanup(func() {
		ZmOrigin = previousOrigin
		ZmQrConnect = previousQR
	})

	qr, err := RequestWxQr(context.Background())
	if err != nil {
		t.Fatalf("取二维码失败：%v", err)
	}
	if qr.UUID != "UUID-1" || qr.Image != "data:image/jpeg;base64,BASE64DATA" || qr.AppName != "金铲铲之战" {
		t.Fatalf("二维码结果错误：%+v", qr)
	}
	if pollPath != "/qrconnect" {
		t.Fatalf("二维码请求路径错误：%q", pollPath)
	}
	raw := ticketBody["config_params"].(map[string]any)
	if ticketBody["clienttype"] != float64(9) || raw["client_dev_name"] != "Mac" || raw["lang_type"] != float64(0) {
		t.Fatalf("取票请求体错误：%v", ticketBody)
	}
	if pollQuery.Get("appid") != WxAppID || pollQuery.Get("scope") != "snsapi_userinfo" {
		t.Fatalf("二维码查询参数错误：%v", pollQuery)
	}
	nonce := pollQuery.Get("noncestr")
	timestamp := pollQuery.Get("timestamp")
	if len(nonce) != 16 {
		t.Fatalf("noncestr 应为 16 位十六进制：%q", nonce)
	}
	sum := sha1.Sum([]byte("appid=" + WxAppID + "&noncestr=" + nonce + "&sdk_ticket=TICKET&timestamp=" + timestamp))
	if pollQuery.Get("signature") != hex.EncodeToString(sum[:]) {
		t.Fatalf("二维码签名错误：%q", pollQuery.Get("signature"))
	}
}

func TestRequestWxQrFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/go/auth/get_sdk_ticket" {
			_, _ = w.Write([]byte(`{"result":0,"data":{}}`))
			return
		}
		_, _ = w.Write([]byte(`{"errcode":40013,"uuid":"","qrcode":{"qrcodebase64":""}}`))
	}))
	defer server.Close()
	previousOrigin, previousQR := ZmOrigin, ZmQrConnect
	ZmOrigin = server.URL
	ZmQrConnect = server.URL + "/qrconnect"
	t.Cleanup(func() {
		ZmOrigin = previousOrigin
		ZmQrConnect = previousQR
	})
	if _, err := RequestWxQr(context.Background()); err == nil || err.Error() != "获取二维码失败，请稍后重试。" {
		t.Fatalf("缺 ticket 应报指定错误：%v", err)
	}
}

func TestPollWxQr(t *testing.T) {
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("f") != "json" || r.URL.Query().Get("uuid") != "UUID-1" {
			t.Errorf("轮询参数错误：%s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(bodies[0]))
	}))
	defer server.Close()
	previousPoll := ZmQrPollURL
	ZmQrPollURL = server.URL
	t.Cleanup(func() { ZmQrPollURL = previousPoll })

	bodies = []string{`window.wx_errcode=408;window.wx_code='';`}
	idle := PollWxQr(context.Background(), "UUID-1", nil)
	if idle.Errcode == nil || *idle.Errcode != 408 || idle.Code != "" {
		t.Fatalf("等待扫码结果错误：%+v", idle)
	}
	last := 408
	bodies = []string{`{"wx_errcode":405,"wx_code":"CODE123"}`}
	scanned := PollWxQr(context.Background(), "UUID-1", &last)
	if scanned.Errcode == nil || *scanned.Errcode != 405 || scanned.Code != "CODE123" {
		t.Fatalf("已扫码结果错误：%+v", scanned)
	}
	bodies = []string{`no fields here`}
	empty := PollWxQr(context.Background(), "UUID-1", nil)
	if empty.Errcode != nil || empty.Code != "" {
		t.Fatalf("缺字段应返回空结果：%+v", empty)
	}
}

func TestExchangeWxCode(t *testing.T) {
	var ticketCookie string
	var ticketBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/go/auth/login_by_wechat":
			if cookie := r.Header.Get("Cookie"); cookie != zmAnonCookie {
				t.Errorf("登录 cookie 错误：%q", cookie)
			}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			info := body["login_info"].(map[string]any)
			if info["appid"] != WxAppID || info["code"] != "WXCODE" || info["check_third_type"] != float64(1) {
				t.Errorf("登录请求体错误：%v", body)
			}
			_, _ = w.Write([]byte(`{"result":0,"data":{"login_info":{"ct":"CT1","user_id":"U1","wt":"WT1","uin":"10001","access_token":"AT1","refresh_ct_span":"7200"},"third_openid":"OPENID1"}}`))
		case "/go/auth/get_web_ticket":
			ticketCookie = r.Header.Get("Cookie")
			_ = json.NewDecoder(r.Body).Decode(&ticketBody)
			_, _ = w.Write([]byte(`{"result":0,"data":{"wt":"WT2","refresh_wt_span":4321}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	previousOrigin := ZmOrigin
	ZmOrigin = server.URL
	t.Cleanup(func() { ZmOrigin = previousOrigin })

	session, err := ExchangeWxCode(context.Background(), "WXCODE")
	if err != nil {
		t.Fatalf("登录失败：%v", err)
	}
	if session.Ct != "CT1" || session.Wt != "WT2" || session.UserID != "U1" || session.OpenID != "OPENID1" {
		t.Fatalf("会话字段错误：%+v", session)
	}
	if session.AccessToken != "AT1" || session.Uin != "10001" || session.AccountTypeNum != 5 || session.AccountType != "wx" {
		t.Fatalf("会话令牌字段错误：%+v", session)
	}
	if session.RefreshCtSpan != 7200 || session.RefreshWtSpan != 4321 || session.RefreshAtSpan != 3600 {
		t.Fatalf("刷新间隔错误：%+v", session)
	}
	if session.CtAt == 0 || session.CtAt != session.WtAt || session.CtAt != session.AtAt {
		t.Fatalf("时间戳应一致：%+v", session)
	}
	if !strings.HasSuffix(session.LoggedInAt, "Z") || len(session.LoggedInAt) != 24 {
		t.Fatalf("登录时间应为 ISO 毫秒串：%q", session.LoggedInAt)
	}
	if !strings.Contains(ticketCookie, "userId=U1") || !strings.Contains(ticketCookie, "tid=WT1") || !strings.Contains(ticketCookie, "access_token=AT1") {
		t.Fatalf("换票 cookie 错误：%q", ticketCookie)
	}
	if ticketBody["user_id"] != "U1" || ticketBody["ct"] != "CT1" {
		t.Fatalf("换票请求体错误：%v", ticketBody)
	}
}

func TestExchangeWxCodeFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"result":1,"data":{"login_info":{"ct":"","user_id":""}}}`))
	}))
	defer server.Close()
	previousOrigin := ZmOrigin
	ZmOrigin = server.URL
	t.Cleanup(func() { ZmOrigin = previousOrigin })
	if _, err := ExchangeWxCode(context.Background(), "X"); err == nil || err.Error() != "登录失败，请重新扫码。" {
		t.Fatalf("缺会话字段应报指定错误：%v", err)
	}
}

func TestExchangeWxCodeWithoutTicket(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/go/auth/login_by_wechat" {
			_, _ = w.Write([]byte(`{"result":0,"data":{"login_info":{"ct":"CT1","user_id":"U1"}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"result":0,"data":{}}`))
	}))
	defer server.Close()
	previousOrigin := ZmOrigin
	ZmOrigin = server.URL
	t.Cleanup(func() { ZmOrigin = previousOrigin })
	if _, err := ExchangeWxCode(context.Background(), "X"); err == nil || err.Error() != "登录校验失败，请重新扫码。" {
		t.Fatalf("换票全失败应报指定错误：%v", err)
	}
}

func TestRefreshSession(t *testing.T) {
	var hits []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, r.URL.Path)
		switch r.URL.Path {
		case "/go/auth/refresh_client_ticket":
			_, _ = w.Write([]byte(`{"result":0,"data":{"ct_info":{"ct":"CT2","wt":"WT-SIDE","refresh_ct_span":5400}}}`))
		case "/go/auth/get_web_ticket":
			_, _ = w.Write([]byte(`{"result":0,"data":{"ct_info":{"wt":"WT2","refresh_wt_span":5400}}}`))
		case "/go/auth/refresh_third_token":
			_, _ = w.Write([]byte(`{"result":0,"data":{"access_token":"AT2","time_interval":7200}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	previousOrigin := ZmOrigin
	ZmOrigin = server.URL
	t.Cleanup(func() { ZmOrigin = previousOrigin })

	now := nowMs()
	past := utfTime(now - int64(3*time.Hour/time.Millisecond))
	expired := ZmSession{
		Ct:            "CT1",
		Wt:            "WT1",
		UserID:        "U1",
		OpenID:        "O1",
		AccessToken:   "AT1",
		LoggedInAt:    past,
		RefreshCtSpan: 3600,
		RefreshWtSpan: 3600,
		RefreshAtSpan: 3600,
	}
	refreshed, err := RefreshSession(context.Background(), expired)
	if err != nil {
		t.Fatalf("续期失败：%v", err)
	}
	if refreshed.Ct != "CT2" || refreshed.Wt != "WT-SIDE" || refreshed.AccessToken != "AT2" {
		t.Fatalf("续期字段错误：%+v", refreshed)
	}
	if refreshed.RefreshCtSpan != 5400 || refreshed.RefreshWtSpan != 3600 || refreshed.RefreshAtSpan != 7200 {
		t.Fatalf("续期间隔错误：%+v", refreshed)
	}
	if refreshed.CtAt != refreshed.WtAt || refreshed.WtAt != refreshed.AtAt || refreshed.CtAt == 0 {
		t.Fatalf("续期时间戳错误：%+v", refreshed)
	}
	if len(hits) != 2 || hits[0] != "/go/auth/refresh_client_ticket" || hits[1] != "/go/auth/refresh_third_token" {
		t.Fatalf("ct 续期后 wt 不应再续：%v", hits)
	}

	hits = nil
	wtonly := expired
	wtonly.CtAt = now
	wtonly.AtAt = now
	wtonly.WtAt = 0
	ticketRefreshed, err := RefreshSession(context.Background(), wtonly)
	if err != nil {
		t.Fatalf("换票续期失败：%v", err)
	}
	if ticketRefreshed.Wt != "WT2" || ticketRefreshed.RefreshWtSpan != 5400 || ticketRefreshed.Ct != "CT1" {
		t.Fatalf("换票续期字段错误：%+v", ticketRefreshed)
	}
	if len(hits) != 1 || hits[0] != "/go/auth/get_web_ticket" {
		t.Fatalf("仅 wt 到期时只应换票：%v", hits)
	}

	hits = nil
	fresh := expired
	fresh.CtAt = now
	fresh.WtAt = now
	fresh.AtAt = now
	same, err := RefreshSession(context.Background(), fresh)
	if err != nil {
		t.Fatalf("未到期不应报错：%v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("未到期不应请求网络：%v", hits)
	}
	if same.Ct != fresh.Ct || same.Wt != fresh.Wt || same.AccessToken != fresh.AccessToken {
		t.Fatalf("未到期应原样返回：%+v", same)
	}
}

func TestRefreshSessionExpired(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"result":1,"data":{"ct_info":{"ct":""}}}`))
	}))
	defer server.Close()
	previousOrigin := ZmOrigin
	ZmOrigin = server.URL
	t.Cleanup(func() { ZmOrigin = previousOrigin })
	now := nowMs()
	session := ZmSession{
		Ct:            "CT1",
		UserID:        "U1",
		LoggedInAt:    utfTime(now - int64(3*time.Hour/time.Millisecond)),
		RefreshCtSpan: 3600,
	}
	if _, err := RefreshSession(context.Background(), session); err == nil || err.Error() != "登录已失效，请重新扫码登录。" {
		t.Fatalf("续期失败应报已失效：%v", err)
	}
	if ZmErrorCodeOf(&ZmError{Code: ZmErrorCodeExpired}) != ZmErrorCodeExpired {
		t.Fatalf("错误码读取不一致")
	}
}

func TestStoredSessionAndBinding(t *testing.T) {
	kv := newTestKV()
	SetStorage(kv)
	t.Cleanup(func() { SetStorage(newMemoryKV()) })
	if got := LoadStoredSession(); got != nil {
		t.Fatalf("空存储应返回 nil：%+v", got)
	}
	session := ZmSession{Channel: "wx", AppID: WxAppID, AccountType: "wx", AccountTypeNum: 5, Ct: "CT1", UserID: "U1", Wt: "WT1", LoggedInAt: "2026-01-01T00:00:00.000Z", CtAt: 1, WtAt: 2, AtAt: 3}
	if err := SaveStoredSession(session); err != nil {
		t.Fatalf("保存会话失败：%v", err)
	}
	restored := LoadStoredSession()
	if restored == nil || restored.Ct != "CT1" || restored.UserID != "U1" || restored.AccountTypeNum != 5 || restored.CtAt != 1 {
		t.Fatalf("会话还原错误：%+v", restored)
	}
	_ = kv.Set(SessionKey, `{"ct":"","user_id":"U1"}`)
	if got := LoadStoredSession(); got != nil {
		t.Fatalf("缺 ct 应视为无效：%+v", got)
	}
	_ = kv.Set(SessionKey, "{bad json")
	if got := LoadStoredSession(); got != nil {
		t.Fatalf("坏 JSON 应视为无效：%+v", got)
	}
	ClearStoredSession()
	if _, ok := kv.Get(SessionKey); ok {
		t.Fatalf("清除后不应残留")
	}

	areaID := 7
	binding := ZmBinding{UserID: "U1", AppID: WxAppID, Scene: "scene-1", GameNickName: "弈士", AreaName: "微信区", AreaID: &areaID, GameID: "g1"}
	if err := SaveStoredBinding(binding); err != nil {
		t.Fatalf("保存绑定失败：%v", err)
	}
	restoredBinding := LoadStoredBinding()
	if restoredBinding == nil || restoredBinding.Scene != "scene-1" || restoredBinding.UserID != "U1" || restoredBinding.AreaID == nil || *restoredBinding.AreaID != 7 {
		t.Fatalf("绑定还原错误：%+v", restoredBinding)
	}
	_ = kv.Set(BindingKey, `{"scene":"","userId":"U1"}`)
	if got := LoadStoredBinding(); got != nil {
		t.Fatalf("缺 scene 应视为无效：%+v", got)
	}
	ClearStoredBinding()
	if _, ok := kv.Get(BindingKey); ok {
		t.Fatalf("清除后不应残留")
	}
}

func TestSceneFromIntentAndBindingFromCard(t *testing.T) {
	cases := []struct {
		intent string
		want   string
	}{
		{"https://example.com/page?scene=abc123&x=1", "abc123"},
		{"https://example.com/page?x=1&scene=abc%20123", "abc 123"},
		{"weixin://dl?scene=s1", "s1"},
		{"not a url?scene=raw", "raw"},
		{"https://example.com/page", ""},
		{"", ""},
	}
	for _, item := range cases {
		if got := SceneFromIntent(item.intent); got != item.want {
			t.Fatalf("SceneFromIntent(%q) 应为 %q，实际 %q", item.intent, item.want, got)
		}
	}
	if got := BindingFromCard(nil, "U1", WxAppID); got != nil {
		t.Fatalf("空卡片不应绑定：%+v", got)
	}
	areaID := 11
	card := &ZmCard{
		GameNickName: "弈士",
		AreaName:     "微信区",
		AreaID:       &areaID,
		Intent:       "https://example.com/page?scene=scene-9",
		GameID:       "g9",
	}
	binding := BindingFromCard(card, "U1", WxAppID)
	if binding == nil || binding.Scene != "scene-9" || binding.UserID != "U1" || binding.AppID != WxAppID {
		t.Fatalf("绑定提取错误：%+v", binding)
	}
	if binding.GameNickName != "弈士" || binding.AreaName != "微信区" || binding.GameID != "g9" || binding.AreaID == nil || *binding.AreaID != 11 {
		t.Fatalf("绑定字段错误：%+v", binding)
	}
	noScene := &ZmCard{Intent: "https://example.com/page"}
	if got := BindingFromCard(noScene, "U1", WxAppID); got != nil {
		t.Fatalf("无 scene 不应绑定：%+v", got)
	}
}

func TestSearchZmUsersAndAPIs(t *testing.T) {
	var searchQuery string
	var searchHeaders http.Header
	var cardBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/go/customize_search/search_type_keyword":
			searchQuery = r.URL.RawQuery
			searchHeaders = r.Header
			_, _ = w.Write([]byte(`{"result":0,"data":{"userList":[{"userId":"U9","userName":"弈士甲","areaName":"微信区"}],"tail":1}}`))
		case "/go/mine/card/get_list":
			_ = json.NewDecoder(r.Body).Decode(&cardBody)
			_, _ = w.Write([]byte(`{"result":0,"data":{"jgCard":{"gameNickName":"弈士","areaName":"微信区","areaId":11,"intent":"https://x/y?scene=s1"}}}`))
		case "/go/jgame/get_basic_info":
			_, _ = w.Write([]byte(`{"result":0,"data":{"nickname":"弈士","area_name":"微信区","level":30,"achievements":[{"id":"a1","name":"成就"}]}}`))
		case "/go/jgame/get_battle_stat_entry":
			_, _ = w.Write([]byte(`{"result":0,"data":{"stat_list":{"top1":3,"total":100,"win_rate":0.03},"game_rank":{"tier_rank_text":"白银"},"badge_list":[{"badge_id":1,"name":"徽章"}]}}`))
		case "/go/jgame/get_battle_list":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["filter"] != "all" || body["scene"] != "s1" || body["baton"] != "B2" {
				t.Errorf("战绩列表请求体错误：%v", body)
			}
			_, _ = w.Write([]byte(`{"result":0,"data":{"battle_list":[{"battle_id":"777","set_name":"S20","game_match_type_name":"排位","end_time":1798700000,"specific_user_battle":{"ranking":1,"lp_delta":"+20","piece_list":[{"hero_name":"金克丝","star_num":3}]}}],"next_baton":"B3","is_hide_battle":0}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	previousOrigin := ZmOrigin
	ZmOrigin = server.URL
	t.Cleanup(func() { ZmOrigin = previousOrigin })

	users, err := SearchZmUsers(context.Background(), "COOKIE", "弈士", "g1")
	if err != nil {
		t.Fatalf("搜索失败：%v", err)
	}
	if len(users) != 1 || users[0].UserID != "U9" || users[0].UserName != "弈士甲" {
		t.Fatalf("搜索结果错误：%+v", users)
	}
	if !strings.Contains(searchQuery, "keyWord="+encodeURIComponent("弈士")) || !strings.Contains(searchQuery, "searchType=1") ||
		!strings.Contains(searchQuery, "page=0") || !strings.Contains(searchQuery, "pageSize=10") || !strings.Contains(searchQuery, "gameId=g1") {
		t.Fatalf("搜索查询串错误：%s", searchQuery)
	}
	if searchHeaders.Get("cookie") != "COOKIE" || searchHeaders.Get("Accept") != "application/json" || searchHeaders.Get("Content-Type") != "application/text" {
		t.Fatalf("搜索请求头错误：%v", searchHeaders)
	}
	if !strings.HasSuffix(searchHeaders.Get("If-Modified-Since"), "GMT") {
		t.Fatalf("If-Modified-Since 格式错误：%q", searchHeaders.Get("If-Modified-Since"))
	}

	card, err := ZmGetCard(context.Background(), "COOKIE", "U1")
	if err != nil {
		t.Fatalf("取卡片失败：%v", err)
	}
	if card == nil || card.GameNickName != "弈士" || card.AreaID == nil || *card.AreaID != 11 || card.Intent == "" {
		t.Fatalf("卡片字段错误：%+v", card)
	}
	if cardBody["gameToken"] != "$GAME_TOKEN$" || cardBody["scene"] != "" || cardBody["uuid"] != "U1" {
		t.Fatalf("取卡片请求体错误：%v", cardBody)
	}
	binding := BindingFromCard(card, "U1", WxAppID)
	if binding == nil || binding.Scene != "s1" || binding.Scene != SceneFromIntent(card.Intent) {
		t.Fatalf("卡片绑定错误：%+v", binding)
	}

	basic, err := ZmBasicInfo(context.Background(), "COOKIE", "s1")
	if err != nil {
		t.Fatalf("取基础信息失败：%v", err)
	}
	if basic.NickName != "弈士" || basic.AreaName != "微信区" || basic.Level == nil || *basic.Level != 30 || len(basic.Achievements) != 1 {
		t.Fatalf("基础信息错误：%+v", basic)
	}

	stat, err := ZmBattleStat(context.Background(), "COOKIE", "s1")
	if err != nil {
		t.Fatalf("取战绩统计失败：%v", err)
	}
	if stat.StatList == nil || stat.StatList.Total == nil || *stat.StatList.Total != 100 || stat.StatList.Top1 == nil || *stat.StatList.Top1 != 3 {
		t.Fatalf("战绩统计错误：%+v", stat)
	}
	if stat.GameRank == nil || stat.GameRank.TierRankText != "白银" || len(stat.BadgeList) != 1 {
		t.Fatalf("段位与徽章错误：%+v", stat)
	}

	page, err := ZmBattleList(context.Background(), "COOKIE", "s1", "B2")
	if err != nil {
		t.Fatalf("取战绩列表失败：%v", err)
	}
	if len(page.BattleList) != 1 || page.BattleList[0].BattleID != "777" || page.NextBaton != "B3" {
		t.Fatalf("战绩列表错误：%+v", page)
	}
	battle := page.BattleList[0]
	if battle.SetName != "S20" || battle.MatchTypeName != "排位" || battle.EndTime == nil || *battle.EndTime != 1798700000 {
		t.Fatalf("战绩字段错误：%+v", battle)
	}
	if battle.SpecificBattle == nil || len(battle.SpecificBattle.PieceList) != 1 || battle.SpecificBattle.PieceList[0].HeroName != "金克丝" {
		t.Fatalf("战绩棋子错误：%+v", battle.SpecificBattle)
	}
	if battle.SpecificBattle.PieceList[0].StarNum == nil || *battle.SpecificBattle.PieceList[0].StarNum != 3 {
		t.Fatalf("棋子星级错误：%+v", battle.SpecificBattle.PieceList[0])
	}
}

func TestZmPostServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			time.Sleep(10 * time.Millisecond)
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	previousOrigin := ZmOrigin
	ZmOrigin = server.URL
	t.Cleanup(func() { ZmOrigin = previousOrigin })
	_, err := zmPost(context.Background(), "/route", map[string]any{"a": 1}, "")
	if err == nil || err.Error() != "服务暂时不可用，请稍后重试。" {
		t.Fatalf("5xx 应报服务不可用：%v", err)
	}
	if ZmErrorCodeOf(err) != ZmErrorCodeNetwork {
		t.Fatalf("5xx 错误码应为 network：%v", err)
	}
}
