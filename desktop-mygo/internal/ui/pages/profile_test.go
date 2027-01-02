package pages

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	profileQrPng        = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
	profileQrConnectURL = "https://open.weixin.qq.com/connect/sdk/qrconnect"
	profileQrPollURL    = "https://long.open.weixin.qq.com/connect/l/qrconnect"
)

type profileDelayTransport struct {
	routes map[string]stubReply
	prefix string
	delay  time.Duration
}

func (t *profileDelayTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.HasPrefix(req.URL.String(), t.prefix) {
		time.Sleep(t.delay)
	}
	return (&stubTransport{routes: t.routes}).RoundTrip(req)
}

func profileZmRoutes() map[string]stubReply {
	return map[string]stubReply{
		data.ZmOrigin + "/go/auth/get_sdk_ticket":                   {body: `{"result":0,"data":{"ticket":"TICKET"}}`},
		profileQrConnectURL + "*":                                   {body: profileQrConnectBody()},
		profileQrPollURL + "*":                                      {body: "wx_errcode=405&wx_code='CODE1'"},
		data.ZmOrigin + "/go/auth/login_by_wechat":                  {body: profileLoginReply()},
		data.ZmOrigin + "/go/auth/get_web_ticket":                   {body: `{"result":0,"data":{"wt":"WEBTICKET","refresh_wt_span":3600}}`},
		data.ZmOrigin + "/go/mine/card/get_list":                    {body: profileCardBody()},
		data.ZmOrigin + "/go/jgame/get_basic_info":                  {body: profileBasicBody()},
		data.ZmOrigin + "/go/jgame/get_battle_stat_entry":           {body: profileStatBody()},
		data.ZmOrigin + "/go/jgame/get_battle_list":                 {body: profileBattleListBody(8, "")},
		data.ZmOrigin + "/go/customize_search/search_type_keyword*": {body: profileSearchBody()},
	}
}

func profileQrConnectBody() string {
	return `{"errcode":0,"uuid":"UUID1","appname":"金铲铲助手","qrcode":{"qrcodebase64":"` + profileQrPng + `"}}`
}

func profileLoginReply() string {
	return `{"result":0,"data":{"ct":"CT1","user_id":"U77","access_token":"AT1","wt":"WT1","refresh_ct_span":3600,"refresh_wt_span":3600}}`
}

func profileCardBody() string {
	return `{"result":0,"data":{"jgCard":{"gameNickName":"小棋手","areaName":"国服","areaId":11,"level":30,` +
		`"intent":"jcc://bind?scene=SCENE1&x=1","fullRankTitle":"钻石I","gameId":"G1","gameName":"金铲铲之战"}}}`
}

func profileBasicBody() string {
	return `{"result":0,"data":{"nickname":"小棋手","area_name":"国服","icon_url":"","level":30,"tier":"钻石I",` +
		`"achievements":[{"name":"三连鸡","icon":""}]}}`
}

func profileStatBody() string {
	return `{"result":0,"data":{"stat_list":{"top1":1,"top4":4,"total":8},"game_rank":{"full_rank_title":"钻石I","rank_url":""}}}`
}

func profileSearchBody() string {
	return `{"result":0,"data":{"userList":[{"userId":"U88","userName":"棋手甲","userDesc":"国服 · 钻石","userAppNum":"88"}]}}`
}

func profileBattleJSON(ranking int) string {
	delta := `"+20"`
	if ranking > 4 {
		delta = `"-15"`
	}
	return `{"battle_id":"B` + strconv.Itoa(ranking) + `","set_name":"S20","game_match_type_name":"排位","end_time":1798700000,` +
		`"specific_user_battle":{"ranking":` + strconv.Itoa(ranking) + `,"lp_delta":` + delta + `,` +
		`"piece_list":[{"hero_name":"金克丝","star_num":3},{"hero_name":"蔚","star_num":2}]}}`
}

func profileBattleListBody(count int, baton string) string {
	items := make([]string, 0, count)
	for index := 0; index < count; index++ {
		items = append(items, profileBattleJSON(index%8+1))
	}
	return `{"result":0,"data":{"battle_list":[` + strings.Join(items, ",") + `],"next_baton":"` + baton + `","is_hide_battle":0}}`
}

func profileSessionFixture() *data.ZmSession {
	now := time.Now().UnixMilli()
	return &data.ZmSession{
		Channel:        "wx",
		AppID:          data.WxAppID,
		AccountType:    "wx",
		AccountTypeNum: 5,
		AccessToken:    "AT1",
		Ct:             "CT1",
		Wt:             "WT1",
		UserID:         "U77",
		RefreshCtSpan:  3600,
		RefreshWtSpan:  3600,
		RefreshAtSpan:  3600,
		LoggedInAt:     time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		CtAt:           now,
		WtAt:           now,
		AtAt:           now,
	}
}

func profileBindingFixture() *data.ZmBinding {
	return &data.ZmBinding{UserID: "U77", Scene: "SCENE1", GameNickName: "小棋手", AreaName: "国服"}
}

func profileSeedKV(t *testing.T, session *data.ZmSession, binding *data.ZmBinding) *officialTestKV {
	t.Helper()
	kv := &officialTestKV{data: map[string]string{}}
	if session != nil {
		raw, err := json.Marshal(session)
		if err != nil {
			t.Fatalf("session fixture: %v", err)
		}
		_ = kv.Set(data.SessionKey, string(raw))
	}
	if binding != nil {
		raw, err := json.Marshal(binding)
		if err != nil {
			t.Fatalf("binding fixture: %v", err)
		}
		_ = kv.Set(data.BindingKey, string(raw))
	}
	return kv
}

func profileAllRoutes(extra map[string]stubReply) map[string]stubReply {
	all := map[string]stubReply{}
	for key, reply := range officialRoutes() {
		all[key] = reply
	}
	for key, reply := range profileZmRoutes() {
		all[key] = reply
	}
	for key, reply := range extra {
		all[key] = reply
	}
	return all
}

func useProfileTransport(t *testing.T, kv data.KV, transport http.RoundTripper) {
	t.Helper()
	previous := data.HTTPClient
	basic, version, base := data.BasicConfigURL, data.VersionConfigURL, data.GtimgJSBase
	data.HTTPClient = &http.Client{Transport: transport}
	data.BasicConfigURL = officialBasicConfigURL
	data.VersionConfigURL = officialVersionConfigURL
	data.GtimgJSBase = officialJSBase
	data.SetStorage(kv)
	data.ResetOfficialSeasonCache()
	t.Cleanup(func() {
		data.HTTPClient = previous
		data.BasicConfigURL = basic
		data.VersionConfigURL = version
		data.GtimgJSBase = base
		data.SetStorage(nil)
		data.ResetOfficialSeasonCache()
	})
}

func useProfileNetwork(t *testing.T, kv data.KV, extra map[string]stubReply) {
	t.Helper()
	useProfileTransport(t, kv, &stubTransport{routes: profileAllRoutes(extra)})
}

func TestProfilePageLoginQrFlow(t *testing.T) {
	previous := profilePollInterval
	profilePollInterval = time.Millisecond
	t.Cleanup(func() { profilePollInterval = previous })
	kv := profileSeedKV(t, nil, nil)
	useProfileTransport(t, kv, &profileDelayTransport{
		routes: profileAllRoutes(nil),
		prefix: profileQrPollURL,
		delay:  200 * time.Millisecond,
	})
	a := app.New()
	tester := pageTester(t, func() {
		Profile(a)
	})
	waitText(t, tester, "登录")
	waitText(t, tester, "微信扫码登录")
	waitText(t, tester, "登录后查看个人段位、场次与近期对局图表。")
	if err := tester.Click("微信扫码登录"); err != nil {
		t.Fatalf("start login: %v", err)
	}
	waitText(t, tester, "请使用微信扫描二维码")
	waitText(t, tester, "我的数据")
	waitText(t, tester, "名次分布")
	waitText(t, tester, "最近对局")
	waitText(t, tester, "常用英雄")
	waitText(t, tester, "前四率与吃鸡率")
	waitText(t, tester, "近期对局")
	waitText(t, tester, "小棋手")
	waitText(t, tester, "总场次")
	waitText(t, tester, "50.0%")
	waitText(t, tester, "12.5%")
	waitText(t, tester, "第 1 名 12.5%")
	waitText(t, tester, "金克丝")
	waitText(t, tester, "8 次")
	waitText(t, tester, "+20")
	waitText(t, tester, "-15")
	waitText(t, tester, "排位")
	waitText(t, tester, "成就")
	waitText(t, tester, "由早到晚 · 数字为名次，前四高亮")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	stored := data.LoadStoredSession()
	if stored == nil || stored.UserID != "U77" {
		t.Errorf("stored session = %+v", stored)
	}
	bound := data.LoadStoredBinding()
	if bound == nil || bound.Scene != "SCENE1" {
		t.Errorf("stored binding = %+v", bound)
	}
}

func TestProfileLoginCardCentered(t *testing.T) {
	tester := pageTester(t, func() {
		st := newProfileState()
		st.qr.Set(profileQrExpired)
		profileLoginView(st)
	})
	waitText(t, tester, profileLoginAgain)
	for _, want := range []string{profileLoginCardTitle, profileLoginCardHint, profileLoginAgain} {
		rect, ok := tester.Find(want)
		if !ok {
			t.Fatalf("%q not shown", want)
		}
		if center := rect.X + rect.W/2; math.Abs(float64(center-640)) > 1 {
			t.Errorf("%q center = %.1f, want 640", want, center)
		}
	}
}

func TestProfilePageDashboardFromStorage(t *testing.T) {
	kv := profileSeedKV(t, profileSessionFixture(), profileBindingFixture())
	useProfileNetwork(t, kv, nil)
	a := app.New()
	tester := pageTester(t, func() {
		Profile(a)
	})
	waitText(t, tester, "我的数据")
	waitText(t, tester, "名次分布")
	waitText(t, tester, "最近对局")
	waitText(t, tester, "常用英雄")
	waitText(t, tester, "前四率与吃鸡率")
	waitText(t, tester, "近期对局")
	waitText(t, tester, "小棋手")
	waitText(t, tester, "国服 · Lv30 · 钻石I")
	waitText(t, tester, "钻石I")
	waitText(t, tester, "第 8 名 12.5%")
	waitText(t, tester, "12.5%")
	waitText(t, tester, "50.0%")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("更换角色"); err != nil {
		t.Fatalf("change binding: %v", err)
	}
	waitText(t, tester, "绑定角色")
	waitText(t, tester, "输入账号 ID 或完整游戏昵称。")
	if bound := data.LoadStoredBinding(); bound != nil {
		t.Errorf("binding not cleared: %+v", bound)
	}
	if err := tester.Click("退出登录"); err != nil {
		t.Fatalf("logout: %v", err)
	}
	waitText(t, tester, "登录")
	waitText(t, tester, "微信扫码登录")
	if stored := data.LoadStoredSession(); stored != nil {
		t.Errorf("session not cleared: %+v", stored)
	}
}

func TestProfilePageBindSearchChoosesCandidate(t *testing.T) {
	kv := profileSeedKV(t, profileSessionFixture(), nil)
	useProfileNetwork(t, kv, nil)
	a := app.New()
	tester := pageTester(t, func() {
		Profile(a)
	})
	waitText(t, tester, "绑定角色")
	waitText(t, tester, "搜索账号")
	if err := tester.Focus("搜索账号"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tester.Type("棋手甲")
	if err := tester.Click("搜索"); err != nil {
		t.Fatalf("search: %v", err)
	}
	waitText(t, tester, "棋手甲")
	waitText(t, tester, "国服 · 钻石")
	if err := tester.Click("选择棋手甲"); err != nil {
		t.Fatalf("choose candidate: %v", err)
	}
	waitText(t, tester, "名次分布")
	waitText(t, tester, "近期对局")
	bound := data.LoadStoredBinding()
	if bound == nil || bound.UserID != "U88" || bound.Scene != "SCENE1" {
		t.Errorf("binding = %+v", bound)
	}
}

func TestProfilePageSearchWithoutMatch(t *testing.T) {
	kv := profileSeedKV(t, profileSessionFixture(), nil)
	useProfileNetwork(t, kv, map[string]stubReply{
		data.ZmOrigin + "/go/customize_search/search_type_keyword*": {body: `{"result":0,"data":{"userList":[]}}`},
	})
	a := app.New()
	tester := pageTester(t, func() {
		Profile(a)
	})
	waitText(t, tester, "绑定角色")
	if err := tester.Focus("搜索账号"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tester.Type("查无此人")
	if err := tester.Click("搜索"); err != nil {
		t.Fatalf("search: %v", err)
	}
	waitText(t, tester, "没有找到匹配的账号。")
}

func TestProfilePageLoadFailure(t *testing.T) {
	kv := profileSeedKV(t, profileSessionFixture(), profileBindingFixture())
	useProfileNetwork(t, kv, map[string]stubReply{
		data.ZmOrigin + "/go/jgame/get_battle_stat_entry": {body: `{"result":100,"msg":"hide"}`},
	})
	a := app.New()
	tester := pageTester(t, func() {
		Profile(a)
	})
	waitText(t, tester, "个人数据加载失败")
	waitText(t, tester, "该账号的近期战绩未公开。")
	waitText(t, tester, "重试")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("退出登录"); err != nil {
		t.Fatalf("logout: %v", err)
	}
	waitText(t, tester, "微信扫码登录")
}

func TestProfilePageExpiredSessionReturnsToLogin(t *testing.T) {
	kv := profileSeedKV(t, profileSessionFixture(), profileBindingFixture())
	useProfileNetwork(t, kv, map[string]stubReply{
		data.ZmOrigin + "/go/jgame/get_basic_info": {body: `{"result":1001,"msg":"expired"}`},
	})
	a := app.New()
	tester := pageTester(t, func() {
		Profile(a)
	})
	waitText(t, tester, "登录已失效，请重新扫码登录。")
	waitText(t, tester, "微信扫码登录")
	if stored := data.LoadStoredSession(); stored != nil {
		t.Errorf("session kept: %+v", stored)
	}
	if bound := data.LoadStoredBinding(); bound != nil {
		t.Errorf("binding kept: %+v", bound)
	}
}

func TestProfilePageQrServiceUnavailable(t *testing.T) {
	previous := profilePollInterval
	profilePollInterval = time.Millisecond
	t.Cleanup(func() { profilePollInterval = previous })
	kv := profileSeedKV(t, nil, nil)
	useProfileNetwork(t, kv, map[string]stubReply{
		profileQrPollURL + "*": {body: "wx_errcode=500"},
	})
	a := app.New()
	tester := pageTester(t, func() {
		Profile(a)
	})
	waitText(t, tester, "微信扫码登录")
	if err := tester.Click("微信扫码登录"); err != nil {
		t.Fatalf("start login: %v", err)
	}
	waitText(t, tester, "登录服务暂时不可用，请稍后重试。")
	waitGone(t, tester, "刷新二维码")
}

func TestProfilePageEmptyBattles(t *testing.T) {
	kv := profileSeedKV(t, profileSessionFixture(), profileBindingFixture())
	useProfileNetwork(t, kv, map[string]stubReply{
		data.ZmOrigin + "/go/jgame/get_battle_list": {body: `{"result":0,"data":{"battle_list":[],"next_baton":"","is_hide_battle":0}}`},
	})
	a := app.New()
	tester := pageTester(t, func() {
		Profile(a)
	})
	waitText(t, tester, "最近没有可见的对局。")
	waitGone(t, tester, "名次分布")
}

func TestProfileQrBitmapDecodesDataURI(t *testing.T) {
	if bitmap := profileQrBitmap("data:image/png;base64," + profileQrPng); bitmap == nil {
		t.Fatalf("bitmap missing")
	}
	if bitmap := profileQrBitmap("data:image/png;base64,@@@"); bitmap != nil {
		t.Errorf("broken data uri decoded")
	}
	if bitmap := profileQrBitmap(""); bitmap != nil {
		t.Errorf("empty source decoded")
	}
}

func TestProfileBattleRows(t *testing.T) {
	star := 2
	rows := profileBattleRows([]data.ZmRawBattle{
		{
			BattleID:       "B1",
			SetName:        "S20",
			MatchTypeName:  "排位",
			EndTime:        pointerFloat(1798700000),
			SpecificBattle: &data.ZmSpecificBattle{Ranking: json.RawMessage(`1`), LpDelta: json.RawMessage(`"+20"`), PieceList: []data.ZmPiece{{HeroName: "金克丝", StarNum: &star}, {HeroName: ""}}},
		},
		{BattleID: "B2", SpecificBattle: &data.ZmSpecificBattle{Ranking: json.RawMessage(`9`)}},
		{BattleID: "B3", SpecificBattle: &data.ZmSpecificBattle{Ranking: json.RawMessage(`0`)}},
		{BattleID: "B4"},
		{SpecificBattle: &data.ZmSpecificBattle{Ranking: json.RawMessage(`"3"`), LpDelta: json.RawMessage(`null`), PieceList: []data.ZmPiece{{HeroName: "蔚"}}}},
	})
	if len(rows) != 2 {
		t.Fatalf("rows = %+v", rows)
	}
	if rows[0].Key != "B1" || rows[0].Ranking != 1 || rows[0].Mode != "排位" || rows[0].Season != "S20" {
		t.Errorf("row 0 = %+v", rows[0])
	}
	if rows[0].LpDelta == nil || *rows[0].LpDelta != 20 {
		t.Errorf("lp delta = %v", rows[0].LpDelta)
	}
	if rows[0].StartTime == nil || *rows[0].StartTime != 1798700000 {
		t.Errorf("start time = %v", rows[0].StartTime)
	}
	if len(rows[0].Units) != 1 || rows[0].Units[0].Name != "金克丝" || rows[0].Units[0].Star != 2 {
		t.Errorf("units = %+v", rows[0].Units)
	}
	if rows[1].Key != "row-4" || rows[1].Ranking != 3 || rows[1].LpDelta != nil {
		t.Errorf("row 1 = %+v", rows[1])
	}
	if len(rows[1].Units) != 1 || rows[1].Units[0].Star != 1 {
		t.Errorf("default star = %+v", rows[1].Units)
	}
}

func TestProfilePlacementAndHeroUsage(t *testing.T) {
	battles := profileBattleRows(profileBattleFixtures(30))
	entries := profilePlacementEntries(battles)
	if len(entries) != 8 {
		t.Fatalf("entries = %+v", entries)
	}
	total := 0.0
	for index, entry := range entries {
		if int(entry.Ranking) != index+1 {
			t.Errorf("entry ranking = %v", entry.Ranking)
		}
		total += entry.Count
	}
	if total != float64(len(battles)) {
		t.Errorf("distribution total = %v, battles = %d", total, len(battles))
	}
	recent := profileRecentBattles(battles)
	if len(recent) != profileRecentLimit {
		t.Fatalf("recent = %d", len(recent))
	}
	if recent[0].Ranking != battles[profileRecentLimit-1].Ranking {
		t.Errorf("recent not reversed: %+v", recent[0])
	}
	usage := profileHeroUsage(battles)
	if len(usage) != 2 {
		t.Fatalf("usage = %+v", usage)
	}
	if usage[0].Name != "金克丝" || usage[0].Games != len(battles) {
		t.Errorf("usage 0 = %+v", usage[0])
	}
	if usage[1].Name != "蔚" || usage[1].Games != len(battles) {
		t.Errorf("usage 1 = %+v", usage[1])
	}
	total4 := 0
	for _, battle := range battles {
		if battle.Ranking <= 4 {
			total4++
		}
	}
	if usage[0].Top4 != total4 {
		t.Errorf("top4 games = %d, want %d", usage[0].Top4, total4)
	}
}

func TestProfileHeroUsageDedupesAndLimits(t *testing.T) {
	units := make([]profileUnit, 0, 12)
	for index := 0; index < 12; index++ {
		units = append(units, profileUnit{Name: "英雄" + strconv.Itoa(index), Star: 1})
	}
	battles := []profileBattle{
		{Key: "a", Ranking: 1, Units: append([]profileUnit{{Name: "金克丝", Star: 2}, {Name: "金克丝", Star: 2}}, units...)},
		{Key: "b", Ranking: 6, Units: []profileUnit{{Name: "金克丝", Star: 1}}},
	}
	usage := profileHeroUsage(battles)
	if len(usage) != profileHeroLimit {
		t.Fatalf("usage length = %d", len(usage))
	}
	if usage[0].Name != "金克丝" || usage[0].Games != 2 || usage[0].Top4 != 1 {
		t.Errorf("usage 0 = %+v", usage[0])
	}
	for _, entry := range usage {
		if entry.Games != 1 && entry.Name != "金克丝" {
			t.Errorf("unexpected games: %+v", entry)
		}
	}
}

func TestProfileTotalsAndRates(t *testing.T) {
	total, top1, top4 := profileTotals(data.ZmStatEntry{})
	if total != 0 || top1 != 0 || top4 != 0 {
		t.Errorf("empty totals = %v %v %v", total, top1, top4)
	}
	if rate := profileRate(4, 0); rate != nil {
		t.Errorf("rate with zero total = %v", *rate)
	}
	top := 4.0
	four := 5.0
	total7 := 8.0
	total, top1, top4 = profileTotals(data.ZmStatEntry{StatList: &data.ZmStatList{Total: &total7, Top1: &top, Top4: &four}})
	if total != 8 || top1 != 4 || top4 != 5 {
		t.Errorf("totals = %v %v %v", total, top1, top4)
	}
	rate := profileRate(top4, total)
	if rate == nil || *rate != 62.5 {
		t.Errorf("top4 rate = %v", rate)
	}
	if rendered := profileBattleDate(nil); rendered != profileTimeDash {
		t.Errorf("nil date = %q", rendered)
	}
	zero := 0.0
	if rendered := profileBattleDate(&zero); rendered != profileTimeDash {
		t.Errorf("zero date = %q", rendered)
	}
	stamp := 1798700000.0
	if rendered := profileBattleDate(&stamp); len(rendered) != 11 || !strings.Contains(rendered, "-") || !strings.Contains(rendered, ":") {
		t.Errorf("date = %q", rendered)
	}
}

func TestProfileFetchSnapshotLimitsBattles(t *testing.T) {
	kv := profileSeedKV(t, nil, nil)
	useProfileNetwork(t, kv, map[string]stubReply{
		data.ZmOrigin + "/go/jgame/get_battle_list": {body: profileBattleListBody(40, "")},
	})
	snapshot, err := profileFetchSnapshot(context.Background(), *profileSessionFixture(), *profileBindingFixture())
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if len(snapshot.Battles) != profileBattleLimit {
		t.Errorf("battles = %d, want %d", len(snapshot.Battles), profileBattleLimit)
	}
	if snapshot.Basic.NickName != "小棋手" {
		t.Errorf("basic = %+v", snapshot.Basic)
	}
	if snapshot.UpdatedAt == 0 {
		t.Errorf("updated at missing")
	}
}

func TestProfileFetchSnapshotPagesSecondPage(t *testing.T) {
	kv := profileSeedKV(t, nil, nil)
	useProfileNetwork(t, kv, map[string]stubReply{
		data.ZmOrigin + "/go/jgame/get_battle_list": {body: profileBattleListBody(5, "BATON1")},
	})
	snapshot, err := profileFetchSnapshot(context.Background(), *profileSessionFixture(), *profileBindingFixture())
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if len(snapshot.Battles) != 10 {
		t.Errorf("battles = %d, want 10", len(snapshot.Battles))
	}
}

func TestProfileFetchSnapshotFails(t *testing.T) {
	kv := profileSeedKV(t, nil, nil)
	useProfileNetwork(t, kv, map[string]stubReply{
		data.ZmOrigin + "/go/jgame/get_battle_stat_entry": {body: `{"result":100,"msg":"hide"}`},
	})
	if _, err := profileFetchSnapshot(context.Background(), *profileSessionFixture(), *profileBindingFixture()); err == nil {
		t.Fatalf("expected failure")
	} else if data.ZmErrorCodeOf(err) != data.ZmErrorCodeRestricted {
		t.Errorf("code = %v", data.ZmErrorCodeOf(err))
	}
}

func pointerFloat(value float64) *float64 {
	return &value
}

func profileBattleFixtures(count int) []data.ZmRawBattle {
	items := make([]data.ZmRawBattle, 0, count)
	for index := 0; index < count; index++ {
		items = append(items, data.ZmRawBattle{
			BattleID:      data.FlexID("B" + strconv.Itoa(index)),
			SetName:       "S20",
			MatchTypeName: "排位",
			SpecificBattle: &data.ZmSpecificBattle{
				Ranking:   json.RawMessage(strconv.Itoa(index%8 + 1)),
				LpDelta:   json.RawMessage(`"+20"`),
				PieceList: []data.ZmPiece{{HeroName: "金克丝"}, {HeroName: "蔚"}},
			},
		})
	}
	return items
}
