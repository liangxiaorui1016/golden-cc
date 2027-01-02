package pages

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const tftFixtureChess = `{"data":[
{"chessId":"100593","name":"da_galio19.png","displayName":"加里奥","raceIds":"DA_Jazz19","jobIds":"DA_Frontman19","price":"3","skillName":"奏响风暴","skillType":"主动","skillImage":"http://img/g.png","skillIntroduce":"获得护盾","races":"爵士乐","jobs":"主唱","hero_EN_name":"DA_Galio19","id":"45420"},
{"chessId":"100602","name":"da_jhin19.png","displayName":"烬","raceIds":"DA_Virtuosos19","jobIds":"DA_Encore19","price":"4","skillName":"弦乐四重奏","skillType":"主动","skillImage":"http://img/j.png","skillIntroduce":"被动","races":"古典乐","jobs":"安可","hero_EN_name":"DA_Jhin19","id":"45429"},
{"chessId":"100639","name":"da_sona19.png","displayName":"娑娜","raceIds":"DA_Jazz19","jobIds":"DA_Hitmaker19","price":"5","skillName":"渐强","skillType":"主动","skillImage":"http://img/s.png","skillIntroduce":"加护盾","races":"爵士乐","jobs":"音乐制作人","hero_EN_name":"DA_Sona19","id":"45450"}]}`

const tftFixtureJob = `{"data":[
{"traitId":"10560","characterid":"DA_Encore19","name":"安可","imagePath":"http://img/encore.png","introduce":"安可介绍","level":{"2":"2个安可","4":"4个安可"},"job_color_list":"2:#aabbcc,4:#ddeeff"},
{"traitId":"10550","characterid":"DA_Hitmaker19","name":"音乐制作人","imagePath":"http://img/hit.png","introduce":"制作人介绍","level":{"1":"1个制作人"},"job_color_list":"1:#111111"}]}`

const tftFixtureRace = `{"data":[
{"traitId":"10516","characterid":"DA_Jazz19","name":"爵士乐","imagePath":"http://img/jazz.png","introduce":"爵士介绍","level":{"2":"2个爵士","3":"3个爵士"},"race_color_list":"2:#222222,3:#333333"},
{"traitId":"10518","characterid":"DA_Virtuosos19","name":"古典乐","imagePath":"http://img/virt.png","introduce":"古典介绍","level":{"1":"1个古典"}}]}`

const tftFixtureEquip = `{"data":[
{"englishName":"DA_Deathblade","name":"死亡之刃","imagePath":"http://img/db.png","type":"2","equipId":"1001","effect":"+攻击力","keywords":"攻击","formula":"DA_BFSword,DA_BFSword","isShow":"1"},
{"englishName":"DA_BFSword","name":"暴风大剑","imagePath":"http://img/bf.png","type":"1","equipId":"1002","effect":"+攻击力","formula":"","isShow":"1"}]}`

const tftFixtureHex = `{"data":[
{"augments":"DA_LevelUp","name":"升级咯","imgUrl":"http://img/lv.png","type":"3","description":"获得经验","hexId":"2001","isShow":"1"},
{"augments":"DA_GoldenEgg","name":"金蛋","imgUrl":"http://img/egg.png","type":"2","description":"孵化","hexId":"2002","isShow":"1"}]}`

const tftFixtureVersionConfig = `{"data":[
{"idSeason":"S19","stringName":"音乐赛季","arrVersionLimit":["16.24","16.23"],"booleanPreVersion":false},
{"idSeason":"S18","stringName":"自然之力","arrVersionLimit":["16.20"],"booleanPreVersion":true}]}`

const tftFixtureVersions = `{"result":0,"data":{"list":[
{"version_id":"16.24","start_time":"20261210 00:00:00","end_time":"20261231 23:59:59"},
{"version_id":"16.23","start_time":"20261128 00:00:00","end_time":"20261209 23:59:59"}]}}`

const tftFixtureRankRow = `{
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

const tftFixtureDetail = `{"result":0,"data":{
"id":"1",
"lineup_data":{"use_num":"1200","top_4_rate":"0.55","top_1_rate":"0.12","use_rate":"0.03","avg_rank":"2.5",
"core_chess":["100593","100602"],"assist_chess":["100639"],"second_assist_chess":"100593",
"main_c_chess_equip":["DA_Deathblade"],"assist_chess_equip":["DA_BFSword"],"second_assist_chess_equip":[]},
"key_champion_data":[{"chess_id":"100602","info":{"1_star_percent":"0.0552","2_star_percent":"0.9161","3_star_percent":"0.0305","use_rate":"0.5","avg_rank":"2.1","top_4_rate":"0.8","top_1_rate":"0.3"}}],
"augment_data":[{"rune_id":"DA_LevelUp","info":{"rune_id_rank":"3","use_num":"100","use_rate":"0.2","avg_rank":"3.1"}}],
"equip_data":[{"list":[{"info":{"equip_id":"DA_Deathblade"},"list":[
{"use_num":"100","avg_rank":"3.0","top_4_rate":"0.6","top_1_rate":"0.2","use_rate":"0.5"}]}]}],
"key_champion_units_data":[{"equip_list":[{"equip_id":"DA_BFSword","use_num":"0","avg_rank":"9.9","use_rate":"0.9"}]}],
"level_change_lineup_data":[{"level":"8","list":[{
"lineup":["100593","100602"],"main_trait_list":[{"trait_id":"10516","chess_num":"2"}],
"sub_trait_list":[{"trait_id":"10560","chess_num":"2"}],"main_c_chess":"100602",
"use_num":"200","avg_rank":"2.2","top_4_rate":"0.7","top_1_rate":"0.25","rank":"1"}]}]}}`

const tftFixturePosition = `{"result":0,"data":{
"dtstatdate":"20270101","period":"20270101","v_version_id":"",
"content_pos_data":[{"chess_id":"100593","position_data":[
{"AssignedBy":0,"position":{"x":"2","y":"4"},"rank":"1","score":"0.643213","use_rate":"0.332578","win_rate":"0.330739"},
{"AssignedBy":0,"position":{"x":"5","y":"4"},"rank":"2","score":"0.498448","use_rate":"0.205759","win_rate":"0.334906"}]}],
"final_pos_data":[{"chess_id":"100593","rank":1,"score":0.338552,"x":"2","y":"4"},
{"chess_id":"100602","rank":1,"score":0.18444,"x":"7","y":"1"}],
"excessive_content_data":[{"degree":"3","lineup":["100593","100602"],"use_rate":"0.044796","win_rate":"0.5038",
"equip_data":[],"final_pos_data":[{"chess_id":"100602","rank":1,"score":0.18444,"x":"7","y":"1"}],
"pos_data":[{"chess_id":"100602","position_data":[{"AssignedBy":0,"position":{"x":"7","y":"1"},"rank":"1","score":"0.18444","use_rate":"0.5","win_rate":"0.4"}]}]}]}}`

const tftFixtureLineupDetail = `{\"line_name\":\"【爵士95】\",\"line_tag\":\"运营\",\"hero_location\":[{\"hero_id\":\"100593\",\"location\":\"1,3\"},{\"hero_id\":\"100602\",\"location\":\"4,2\"}]}`

const tftFixtureLineups = `{"time":"2026-12-20 10:00:00","lineup_list":[
{"id":"10","detail":"` + tftFixtureLineupDetail + `","lineupauthor_data":{"name":"作者A"},"rel_time":"2026-12-19","like":123,"mode_type":"2","channel":"tft","quality":"精品"},
{"id":"11","detail":{"line_name":"【护卫95】","hero_location":[{"hero_id":"100602","location":"4,2"}]},"lineupauthor_data":{"name":"作者B"},"like":"88"}]}`

const tftFixtureBareLineups = `{"time":"2026-12-20 10:00:00","lineup_list":[
{"id":"21","detail":{"line_name":"【裸阵容】","line_tag":"运营"},"lineupauthor_data":{"name":"作者C"},"quality":"精品"}]}`

const tftFixtureRichLineups = `{"time":"2026-12-20 10:00:00","lineup_list":[
{"id":"22","like":7,"rel_time":"2026-12-19 08:00:00","detail":{"line_name":"【带攻略阵容】","hexbuff":{"recomm":"2001"},"early_info":"前期用加里奥打工。","hero_location":[{"hero_id":"100593","location":"1,3"}]},"lineupauthor_data":{"name":"作者D"}}]}`

const tftFixtureNewsList = `{"data":{"total":2,"items":[
{"iDocID":"7001","sTitle":"云顶之弈 16.24 版本更新公告","sAuthor":"云顶之弈","sCreated":"2026-12-20 10:00:00","sIdxTime":"2026-12-20 10:00:00"},
{"iDocID":"7002","sTitle":"云顶之弈活动公告","sAuthor":"云顶之弈","sCreated":"2026-12-18 10:00:00","sIdxTime":"2026-12-18 10:00:00"}]}}`

const tftFixtureNewsDetail = `{"data":{"sTitle":"云顶之弈 16.24 版本更新公告","sAuthor":"云顶之弈","sCreated":"2026-12-20 10:00:00","sIdxTime":"2026-12-20 10:00:00","sContent":"<p>云顶16.24改动</p><p>第二段</p>"}}`

const tftFixtureCompKey = "100593,100602,100639|10516,2|100602|10560,2"

type tftPageStub struct {
	mu        sync.Mutex
	server    *httptest.Server
	envelopes map[string]string
	files     map[string]string
	hook      func(alias string, params map[string]string) (string, bool)
}

func (s *tftPageStub) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	path := r.URL.Path
	if path == "/proxy" {
		var payload map[string]any
		_ = json.Unmarshal(body, &payload)
		alias, _ := payload["req_alias"].(string)
		s.mu.Lock()
		envelope, ok := s.envelopes[alias]
		hook := s.hook
		s.mu.Unlock()
		if hook != nil {
			params := map[string]string{}
			if raw, isMap := payload["req_params"].(map[string]any); isMap {
				for key, value := range raw {
					if text, isText := value.(string); isText {
						params[key] = text
					}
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

func (s *tftPageStub) setHook(hook func(alias string, params map[string]string) (string, bool)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hook = hook
}

func (s *tftPageStub) setFile(path string, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[path] = body
}

func (s *tftPageStub) setAlias(alias string, envelope string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.envelopes[alias] = envelope
}

func newTftPageStub(t *testing.T) *tftPageStub {
	t.Helper()
	stub := &tftPageStub{envelopes: map[string]string{}, files: map[string]string{}}
	stub.server = httptest.NewServer(http.HandlerFunc(stub.serve))
	t.Cleanup(stub.server.Close)
	proxy, chess, equip, hex, job, race, config := data.TftProxyURL, data.TftChessURL, data.TftEquipURL, data.TftHexURL, data.TftJobURL, data.TftRaceURL, data.TftVersionConfigURL
	lineup, newsList, newsDetail := data.TftLineupURL, data.NewsListURL, data.NewsDetailURL
	data.TftProxyURL = stub.server.URL + "/proxy"
	data.TftChessURL = stub.server.URL + "/chess"
	data.TftEquipURL = stub.server.URL + "/equip"
	data.TftHexURL = stub.server.URL + "/hex"
	data.TftJobURL = stub.server.URL + "/job"
	data.TftRaceURL = stub.server.URL + "/race"
	data.TftVersionConfigURL = stub.server.URL + "/versionconfig"
	data.TftLineupURL = stub.server.URL + "/lineup"
	data.NewsListURL = stub.server.URL + "/newslist"
	data.NewsDetailURL = stub.server.URL + "/newsdetail"
	data.SetTftMinInterval(0)
	data.ResetTftCaches()
	t.Cleanup(func() {
		data.TftProxyURL, data.TftChessURL, data.TftEquipURL, data.TftHexURL = proxy, chess, equip, hex
		data.TftJobURL, data.TftRaceURL, data.TftVersionConfigURL = job, race, config
		data.TftLineupURL, data.NewsListURL, data.NewsDetailURL = lineup, newsList, newsDetail
		data.SetTftMinInterval(time.Second)
		data.ResetTftCaches()
	})
	stub.files["/chess"] = tftFixtureChess
	stub.files["/equip"] = tftFixtureEquip
	stub.files["/hex"] = tftFixtureHex
	stub.files["/job"] = tftFixtureJob
	stub.files["/race"] = tftFixtureRace
	stub.files["/versionconfig"] = tftFixtureVersionConfig
	stub.files["/lineup"] = tftFixtureLineups
	stub.files["/newslist"] = tftFixtureNewsList
	stub.files["/newsdetail"] = tftFixtureNewsDetail
	stub.setAlias("tft_recent_versions", tftFixtureVersions)
	stub.setAlias("tft_lineup_rank", `{"result":0,"data":[`+tftFixtureRankRow+`]}`)
	stub.setAlias("tft_hero_rank", `{"result":0,"data":[{"avg_rank":"4.061","unit_id":"100593","unit_rate":"0.383","unit_s":"1000","top4_cnt":"600","top1_cnt":"150"}]}`)
	stub.setAlias("tft_equip_rank", `{"result":0,"data":[{"avg_rank":"3.5","item_id":"DA_Deathblade","build_rate":"0.5","build_s":"1000","top4_cnt":"600","top1_cnt":"200"}]}`)
	stub.setAlias("tft_trait_rank", `{"result":0,"data":[{"avg_rank":"3.0","trait_id":"10516,2","trait_rate":"0.4","trait_s":"1000","top4_cnt":"600","top1_cnt":"150"}]}`)
	stub.setAlias("tft_lineup_all_detail", tftFixtureDetail)
	stub.setAlias("tft_lineup_position", tftFixturePosition)
	return stub
}

func tftTestApp(t *testing.T) *app.App {
	t.Helper()
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	data.SetStorage(nil)
	data.ResetTftAugmentTask()
	t.Cleanup(func() {
		data.SetStorage(nil)
		data.ResetTftAugmentTask()
		_ = preferences.Delete("view.platform")
	})
	a := app.New()
	a.SetPlatform(app.PlatformTft)
	return a
}

func TestPlatformSignalFollowsAppSwitch(t *testing.T) {
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	t.Cleanup(func() { _ = preferences.Delete("view.platform") })
	a := app.New()
	if got := data.CurrentPlatform(); got != data.PlatformJcc {
		t.Fatalf("默认数据平台 = %q, want %q", got, data.PlatformJcc)
	}
	a.SetPlatform(app.PlatformTft)
	if got := data.CurrentPlatform(); got != data.PlatformTft {
		t.Fatalf("切到云顶后数据平台 = %q, want %q", got, data.PlatformTft)
	}
	a.SetPlatform(app.PlatformJcc)
	if got := data.CurrentPlatform(); got != data.PlatformJcc {
		t.Fatalf("切回金铲铲后数据平台 = %q, want %q", got, data.PlatformJcc)
	}
}

func TestPlatformPendingSkipsWiredRoutes(t *testing.T) {
	wired := []app.Route{
		{Name: app.NavHome}, {Name: app.NavComps}, {Name: app.NavComp},
		{Name: app.NavExplorer}, {Name: app.NavTrend}, {Name: app.NavOfficial}, {Name: app.NavOfficialDetail},
		{Name: app.NavNews}, {Name: app.NavNewsDetail}, {Name: app.NavHexDetail},
		{Name: app.NavStats, Kind: app.StatsHero}, {Name: app.NavStats, Kind: app.StatsHex},
		{Name: app.NavEquipQuick}, {Name: app.NavFavorites}, {Name: app.NavOverlay},
	}
	for _, route := range wired {
		if PlatformPending(app.PlatformTft, route) {
			t.Errorf("已接入的页面 %v 仍占位", route.Name)
		}
		if PlatformPending(app.PlatformJcc, route) {
			t.Errorf("金铲铲页面 %v 不该占位", route.Name)
		}
	}
	pending := []app.Route{{Name: app.NavChanges}, {Name: app.NavProfile}}
	for _, route := range pending {
		if !PlatformPending(app.PlatformTft, route) {
			t.Errorf("未接入的页面 %v 应保持占位", route.Name)
		}
		if PlatformPending(app.PlatformJcc, route) {
			t.Errorf("金铲铲页面 %v 不该占位", route.Name)
		}
	}
}

func TestTftCompListShowsCloudComps(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "云顶之弈 · 当前版本")
	waitText(t, tester, "烬 · 运营")
	waitText(t, tester, "1 套阵容")
	if tester.HasText("金铲铲国服 · 当前版本") {
		t.Errorf("云顶页面仍显示金铲铲 eyebrow, texts %q", tester.Texts())
	}
}

func TestTftCompListKeepsJccAfterSwitch(t *testing.T) {
	newTftPageStub(t)
	useNetwork(t, fixtureRoutes())
	a := tftTestApp(t)
	a.SetPlatform(app.PlatformJcc)
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "金铲铲国服 · 当前版本")
	waitText(t, tester, "琴女17")
	if tester.HasText("烬 · 运营") {
		t.Errorf("切回金铲铲后仍显示云顶阵容, texts %q", tester.Texts())
	}
}

func TestTftCompDetailShowsCloudDetail(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenComp(tftFixtureCompKey, "16.24", "烬 · 运营")
		CompDetail(a)
	})
	waitText(t, tester, "英雄数据")
	waitText(t, tester, "海克斯推荐")
	waitText(t, tester, "装备排行")
	waitText(t, tester, "阶段构筑")
	waitText(t, tester, "近况趋势")
	waitText(t, tester, "烬")
	if tester.HasText("阵容详情加载失败") {
		t.Errorf("云顶阵容详情加载失败, texts %q", tester.Texts())
	}
}

func TestTftCompDetailBoardPlacesHeroesByPosition(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenComp(tftFixtureCompKey, "16.24", "烬 · 运营")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitFor(t, tester, func() bool {
		tank, ok := tester.Find("预览加里奥")
		if !ok {
			return false
		}
		carry, ok := tester.Find("预览烬")
		if !ok {
			return false
		}
		return carry.Y > tank.Y && carry.X > tank.X
	})
	tank, ok := tester.Find("预览加里奥")
	if !ok {
		t.Fatalf("站位棋盘没有加里奥，texts %q", tester.Texts())
	}
	carry, ok := tester.Find("预览烬")
	if !ok {
		t.Fatalf("站位棋盘没有烬，texts %q", tester.Texts())
	}
	if carry.Y <= tank.Y {
		t.Fatalf("烬应在加里奥下方（第 4 排 vs 第 1 排）：烬 %+v，加里奥 %+v", carry, tank)
	}
	if carry.X <= tank.X {
		t.Fatalf("烬应在加里奥右侧（第 7 列 vs 第 2 列）：烬 %+v，加里奥 %+v", carry, tank)
	}
}

func TestTftCompDetailBoardFallsBackToFormation(t *testing.T) {
	stub := newTftPageStub(t)
	stub.setAlias("tft_lineup_position", `{"result":101,"err_msg":"白名单未放开"}`)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenComp(tftFixtureCompKey, "16.24", "烬 · 运营")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitFor(t, tester, func() bool {
		tank, ok := tester.Find("预览加里奥")
		if !ok {
			return false
		}
		carry, ok := tester.Find("预览烬")
		if !ok {
			return false
		}
		return carry.Y == tank.Y && carry.X > tank.X
	})
	tank, ok := tester.Find("预览加里奥")
	if !ok {
		t.Fatalf("站位接口失败后加里奥没上盘，texts %q", tester.Texts())
	}
	carry, ok := tester.Find("预览烬")
	if !ok {
		t.Fatalf("站位接口失败后烬没上盘，texts %q", tester.Texts())
	}
	if carry.Y != tank.Y {
		t.Fatalf("默认阵型应把两个英雄排在第 1 排：烬 %+v，加里奥 %+v", carry, tank)
	}
	if carry.X <= tank.X {
		t.Fatalf("默认阵型应按顺序补位：烬 %+v，加里奥 %+v", carry, tank)
	}
}

func boardHeroRect(tester *ui.Tester, name string) (ui.Rect, bool) {
	header, ok := tester.Find("站位棋盘")
	if !ok {
		return ui.Rect{}, false
	}
	roster, ok := tester.Find("英雄与装备")
	if !ok {
		return ui.Rect{}, false
	}
	rect, ok := tester.Find("预览" + name)
	if !ok || rect.W <= 0 || rect.H <= 0 {
		return ui.Rect{}, false
	}
	if rect.Y <= header.Y || rect.Y >= roster.Y {
		return ui.Rect{}, false
	}
	return rect, true
}

func TestTftCompDetailBoardWaitsForPosition(t *testing.T) {
	stub := newTftPageStub(t)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	stub.setHook(func(alias string, params map[string]string) (string, bool) {
		if alias == "tft_lineup_position" {
			<-release
		}
		return "", false
	})
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenComp(tftFixtureCompKey, "16.24", "烬 · 运营")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitText(t, tester, "英雄与装备")
	waitText(t, tester, "加里奥")
	for i := 0; i < 30; i++ {
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	for _, name := range []string{"加里奥", "烬", "娑娜"} {
		if rect, ok := boardHeroRect(tester, name); ok {
			t.Fatalf("站位接口未返回就先按默认阵型把 %s 画上盘：%+v", name, rect)
		}
	}
	unblock()
	waitFor(t, tester, func() bool {
		_, tank := boardHeroRect(tester, "加里奥")
		_, carry := boardHeroRect(tester, "烬")
		return tank && carry
	})
	tank, _ := boardHeroRect(tester, "加里奥")
	carry, _ := boardHeroRect(tester, "烬")
	if carry.Y <= tank.Y {
		t.Fatalf("站位返回后烬应在加里奥下方（第 4 排 vs 第 1 排）：烬 %+v，加里奥 %+v", carry, tank)
	}
	if carry.X <= tank.X {
		t.Fatalf("站位返回后烬应在加里奥右侧（第 7 列 vs 第 2 列）：烬 %+v，加里奥 %+v", carry, tank)
	}
}

func TestTftCompDetailBoardFallsBackWithoutPositionData(t *testing.T) {
	stub := newTftPageStub(t)
	stub.setAlias("tft_lineup_position", `{"result":0,"data":{}}`)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenComp(tftFixtureCompKey, "16.24", "烬 · 运营")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitFor(t, tester, func() bool {
		_, tank := boardHeroRect(tester, "加里奥")
		_, carry := boardHeroRect(tester, "烬")
		return tank && carry
	})
	tank, _ := boardHeroRect(tester, "加里奥")
	carry, _ := boardHeroRect(tester, "烬")
	if carry.Y != tank.Y {
		t.Fatalf("站位数据为空时默认阵型应把两个英雄排在第 1 排：烬 %+v，加里奥 %+v", carry, tank)
	}
	if carry.X <= tank.X {
		t.Fatalf("站位数据为空时默认阵型应按顺序补位：烬 %+v，加里奥 %+v", carry, tank)
	}
}

func TestTftCompDetailMissingCompShowsHint(t *testing.T) {
	stub := newTftPageStub(t)
	stub.setAlias("tft_lineup_all_detail", `{"result":0,"data":{"lineup_data":{}}}`)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenComp("100602,100602|10516,2|100602|", "16.24", "已下线阵容")
		CompDetail(a)
	})
	waitText(t, tester, compMissingTft)
}

func TestTftStatsPagesShowCloudRows(t *testing.T) {
	cases := []struct {
		name  string
		kind  app.StatsKind
		title string
		want  []string
	}{
		{"hero", app.StatsHero, "资料库 · 棋子", []string{"加里奥", "1 条"}},
		{"equip", app.StatsEquip, "资料库 · 成装", []string{"死亡之刃", "1 条"}},
		{"trait", app.StatsTrait, "资料库 · 羁绊", []string{"爵士乐", "1 条"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			newTftPageStub(t)
			a := tftTestApp(t)
			tester := pageTester(t, func() {
				a.Stats(tc.kind)
				Stats(a)
			})
			waitText(t, tester, tc.title)
			for _, want := range tc.want {
				waitText(t, tester, want)
			}
		})
	}
}

func TestTftHexStatsShowsAugmentGuide(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.Stats(app.StatsHex)
		Stats(a)
	})
	waitText(t, tester, "强化符文排行")
	waitText(t, tester, "云顶没有现成的强化符文排行接口")
	waitText(t, tester, "开始统计")
	if tester.HasText("海克斯数据加载失败") {
		t.Errorf("云顶海克斯无缓存时不应报错：%q", tester.Texts())
	}
}

func TestTftStatsUpstreamErrorText(t *testing.T) {
	stub := newTftPageStub(t)
	stub.setAlias("tft_hero_rank", `{"result":100,"err_msg":"参数不对"}`)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.Stats(app.StatsHero)
		Stats(a)
	})
	waitText(t, tester, "英雄数据加载失败")
	waitText(t, tester, data.TftErrorTextUpstream)
}

func TestTftStatsNetworkErrorText(t *testing.T) {
	stub := newTftPageStub(t)
	stub.setAlias("tft_hero_rank", `[]`)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.Stats(app.StatsHero)
		Stats(a)
	})
	waitText(t, tester, "英雄数据加载失败")
	waitText(t, tester, data.TftErrorTextNetwork)
}

func TestTftExplorerUsesCloudChoices(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		Explorer(a)
	})
	waitText(t, tester, "按手牌反查阵容")
	waitText(t, tester, "强化符文")
	waitText(t, tester, "选择强化符文（可多选）")
	if tester.HasText("选择海克斯（可多选）") {
		t.Errorf("云顶仍显示海克斯字段, texts %q", tester.Texts())
	}
	explorerPick(t, tester, "选择英雄（可多选）", "烬")
	waitText(t, tester, "已选 1 项 · 多条件为「同时满足」")
	if err := tester.Click("开始检索"); err != nil {
		t.Fatalf("start search: %v", err)
	}
	waitText(t, tester, "检索结果")
	waitText(t, tester, "命中阵容")
	waitText(t, tester, "烬 · 运营")
}

func TestTftOfficialLineupsShowCloudLineups(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		OfficialLineups(a)
	})
	waitText(t, tester, "推荐阵容")
	waitText(t, tester, "云顶之弈")
	waitText(t, tester, "【爵士95】")
	waitText(t, tester, "【护卫95】")
	waitText(t, tester, "作者A")
	waitText(t, tester, "精品")
	waitText(t, tester, "2 套阵容")
	if err := tester.Click("查看【爵士95】"); err != nil {
		t.Fatalf("open lineup: %v", err)
	}
	if got := app.NavKey(a.Current()); got != "official" {
		t.Errorf("nav key = %q, want official", got)
	}
}

func TestTftOfficialLineupDetailShowsCloudLineup(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenOfficial("10", "【爵士95】")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "【爵士95】")
	waitText(t, tester, "强化符文推荐")
	waitText(t, tester, "加里奥")
	waitText(t, tester, "烬")
	if tester.HasText("没有找到这套阵容") {
		t.Errorf("云顶官方阵容详情未命中, texts %q", tester.Texts())
	}
}

func TestTftOfficialLineupDetailHidesEmptyBlocks(t *testing.T) {
	stub := newTftPageStub(t)
	stub.setFile("/lineup", tftFixtureBareLineups)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenOfficial("21", "【裸阵容】")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "【裸阵容】")
	waitText(t, tester, "作者C")
	waitText(t, tester, officialDetailNoStage)
	waitText(t, tester, officialNoStageWithoutCode+"强化符文推荐。")
	waitText(t, tester, "强化符文推荐")
	if tester.HasText(officialDetailCodeHead) {
		t.Errorf("云顶无阵容码仍显示阵容码面板, texts %q", tester.Texts())
	}
	if tester.HasText(officialDetailGuide) {
		t.Errorf("云顶运营攻略全空仍显示区块, texts %q", tester.Texts())
	}
	if tester.HasExactText(officialDetailNone) {
		t.Errorf("云顶空强化符文分组仍显示「%s」, texts %q", officialDetailNone, tester.Texts())
	}
}

func TestTftOfficialLineupDetailKeepsFilledBlocks(t *testing.T) {
	stub := newTftPageStub(t)
	stub.setFile("/lineup", tftFixtureRichLineups)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenOfficial("22", "【带攻略阵容】")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "【带攻略阵容】")
	waitText(t, tester, "2026-12-19 08:00 · 作者D · 赞 7")
	waitText(t, tester, "强化符文推荐")
	waitText(t, tester, "推荐")
	waitText(t, tester, "升级咯")
	waitText(t, tester, "当前 9 级 · 1 名英雄")
	waitText(t, tester, officialDetailGuide)
	waitText(t, tester, officialDetailEarly)
	waitText(t, tester, "前期用加里奥打工。")
	if tester.HasText(officialDetailCodeHead) {
		t.Errorf("云顶详情仍显示阵容码面板, texts %q", tester.Texts())
	}
	if tester.HasText(officialDetailTime) {
		t.Errorf("云顶空运营节奏卡仍显示, texts %q", tester.Texts())
	}
	if tester.HasExactText(officialDetailEmptyText) {
		t.Errorf("云顶空攻略卡仍显示「%s」, texts %q", officialDetailEmptyText, tester.Texts())
	}
}

func TestTftNewsListAndDetail(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		NewsList(a)
	})
	waitText(t, tester, "云顶之弈 16.24 版本更新公告")
	waitText(t, tester, "云顶之弈活动公告")
	if err := tester.Click("查看公告云顶之弈活动公告"); err != nil {
		t.Fatalf("open news: %v", err)
	}
	detail := pageTester(t, func() {
		a.OpenNews("7001", "云顶之弈 16.24 版本更新公告")
		NewsDetail(a)
	})
	waitText(t, detail, "云顶16.24改动")
	waitText(t, detail, "第二段")
}

func TestTftHomeShowsCloudOverview(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		Home(a)
	})
	waitText(t, tester, "云顶之弈 · 当前版本")
	waitText(t, tester, "烬 · 运营")
	waitText(t, tester, "云顶之弈 16.24 版本更新公告")
	waitText(t, tester, "加里奥")
	waitText(t, tester, "38.3%")
	if tester.HasText("38.30/8") {
		t.Errorf("云顶首页出场率仍按 /8 显示, texts %q", tester.Texts())
	}
	if tester.HasText("金铲铲国服") {
		t.Errorf("云顶首页仍显示金铲铲国服, texts %q", tester.Texts())
	}
}

func TestTftEquipQuickShowsCloudEquips(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		EquipQuick(a)
	})
	waitText(t, tester, "装备速查")
	waitText(t, tester, "死亡之刃")
}

func TestTftHexDetailShowsCloudAugment(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenHexDetail("DA_LevelUp", "升级咯")
		HexDetail(a)
	})
	waitText(t, tester, "升级咯")
	waitText(t, tester, "获得经验")
}

func TestTftFavoritesPageUsesCloudBucket(t *testing.T) {
	newTftPageStub(t)
	store := app.UseFavorites(newFavoritePageKV())
	a := tftTestApp(t)
	store.AddComp(app.FavoriteComp{CompID: "100593", Name: "烬 · 运营", GameVersion: "16.24"})
	tester := pageTester(t, func() {
		ui.DynamicOn(func() app.Platform { return a.Platform().Get() }, func(p app.Platform) {
			Favorites(a)
		})
	})
	waitText(t, tester, "烬 · 运营")
	waitText(t, tester, "1 套阵容")
	a.SetPlatform(app.PlatformJcc)
	tester.Advance(100 * time.Millisecond)
	waitGone(t, tester, "烬 · 运营")
	waitText(t, tester, "0 套阵容")
}

func tftPageTrendRow(carry string, sample int, top4 int, avg string, rate string) string {
	return fmt.Sprintf(`{"comp_s":"%d","top4_cnt":"%d","top1_cnt":"0","avg_rank":"%s","comp_rate":"%s","tier":"A",`+
		`"lineup":{"chess_ids":["100593","100602","100639"],"main_c_chess_id":"%s"},`+
		`"assist_chess_id":"100639","second_assist_chess_id":"100593",`+
		`"champion_content_id_num":["100593","100602","100639"],`+
		`"main_traits_num":[{"trait_id":"10516","chess_num":"2"}],`+
		`"minor_traits_num":[{"trait_id":"10560","chess_num":"2"}],`+
		`"mc_champion_id_num":"%s",`+
		`"main_traits":[{"trait_id":"10516","chess_num":"2"}],`+
		`"minor_traits":[{"trait_id":"10560","chess_num":"2"}],`+
		`"lineup_tag":"运营"}`, sample, top4, avg, rate, carry, carry)
}

func tftPageTrendDay(day string, withSteady bool) (string, bool) {
	if len(day) != 10 {
		return "", false
	}
	number, err := strconv.Atoi(day[8:10])
	if err != nil {
		return "", false
	}
	rows := tftPageTrendRow("100602", 1000, 500+10*number, fmt.Sprintf("%.2f", 5.00-0.05*float64(number)), fmt.Sprintf("%.2f", 0.01*float64(number)))
	if !withSteady {
		return rows, true
	}
	return rows + "," + tftPageTrendRow("100639", 1000, 400, "4.50", "0.10"), true
}

func tftPageTrendStub(t *testing.T, stub *tftPageStub, withSteady bool) {
	t.Helper()
	stub.setHook(func(alias string, params map[string]string) (string, bool) {
		if alias != "tft_lineup_rank" {
			return "", false
		}
		rows, ok := tftPageTrendDay(params["stime"], withSteady)
		if !ok {
			return "", false
		}
		return `{"result":0,"data":[` + rows + `]}`, true
	})
}

func tftPageTrendDayNumber(t *testing.T) (string, int) {
	t.Helper()
	window, err := data.TftResolveWindow(context.Background(), data.TftWindowOptions{})
	if err != nil {
		t.Fatalf("解析云顶窗口失败：%v", err)
	}
	number, err := strconv.Atoi(window.Date[8:10])
	if err != nil {
		t.Fatalf("窗口日期错误：%s", window.Date)
	}
	return window.Date, number
}

func TestTftCompTrendPageRendersDailyRows(t *testing.T) {
	resetCompTrend(t)
	stub := newTftPageStub(t)
	tftPageTrendStub(t, stub, true)
	a := tftTestApp(t)
	_, number := tftPageTrendDayNumber(t)
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "阵容趋势")
	waitText(t, tester, "云顶之弈 · 当前版本")
	waitText(t, tester, "近 3 天对比前 3 天")
	compTrendWaitHeader(t, tester, []string{compTrendTop4Label, compTrendPlaceLabel, compTrendTop4Label + compTrendDeltaSuffix})
	waitText(t, tester, "烬 · 运营")
	waitText(t, tester, "娑娜 · 运营")
	waitText(t, tester, "2 套阵容")
	waitText(t, tester, "+4.0%")
	waitText(t, tester, fmt.Sprintf("%d.0%%", 50+number))
	waitText(t, tester, fmt.Sprintf("%.2f", float64(5*100-5*number)/100))
	compTrendOrder(t, tester, []string{"烬 · 运营", "娑娜 · 运营"})
	if tester.HasText("金铲铲国服 · 当前版本") {
		t.Errorf("云顶趋势页仍显示金铲铲 eyebrow, texts %q", tester.Texts())
	}
	if tester.HasText(pendingText) {
		t.Errorf("云顶趋势页仍占位, texts %q", tester.Texts())
	}
}

func TestTftCompTrendPageMetricSwitchKeepsPreference(t *testing.T) {
	resetCompTrend(t)
	stub := newTftPageStub(t)
	tftPageTrendStub(t, stub, false)
	a := tftTestApp(t)
	_, number := tftPageTrendDayNumber(t)
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	compTrendWaitHeader(t, tester, []string{compTrendTop4Label, compTrendPlaceLabel, compTrendTop4Label + compTrendDeltaSuffix})
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click(compTrendPickLabel); err != nil {
		t.Fatalf("pick metric: %v", err)
	}
	compTrendWaitHeader(t, tester, []string{compTrendPickLabel, compTrendPlaceLabel, compTrendPickLabel + compTrendDeltaSuffix})
	waitText(t, tester, fmt.Sprintf("%d.0%%", number))
	waitText(t, tester, "+4.0%")
	var saved string
	if !preferences.Get(compTrendMetricPref, &saved) || saved != data.TrendMetricPick {
		t.Fatalf("出场率偏好未保存：%q", saved)
	}
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click(compTrendPlaceLabel); err != nil {
		t.Fatalf("place metric: %v", err)
	}
	compTrendWaitHeader(t, tester, []string{compTrendTop4Label, compTrendPlaceLabel, compTrendPlaceLabel + compTrendDeltaSuffix})
	waitText(t, tester, "+0.20")
	if !preferences.Get(compTrendMetricPref, &saved) || saved != data.TrendMetricPlace {
		t.Fatalf("场均排名偏好未保存：%q", saved)
	}
}

func TestTftCompTrendPageRowOpensCompDetail(t *testing.T) {
	resetCompTrend(t)
	stub := newTftPageStub(t)
	tftPageTrendStub(t, stub, false)
	a := tftTestApp(t)
	_, number := tftPageTrendDayNumber(t)
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "烬 · 运营")
	waitText(t, tester, "+4.0%")
	if err := tester.Click(fmt.Sprintf("%d.0%%", 50+number)); err != nil {
		t.Fatalf("click row value: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	route := a.Current()
	if route.Name != app.NavComp || route.CompID != "100593,100602,100639|10516,2|100602|10560,2" || route.Title != "烬 · 运营" {
		t.Fatalf("行点击后的路由错误：%+v", route)
	}
}

func TestTftCompTrendPageFailureThenRetry(t *testing.T) {
	resetCompTrend(t)
	stub := newTftPageStub(t)
	stub.setHook(func(alias string, params map[string]string) (string, bool) {
		if alias != "tft_lineup_rank" {
			return "", false
		}
		return `{"result":100,"err_msg":"参数不对"}`, true
	})
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "阵容趋势")
	waitText(t, tester, "阵容趋势加载失败")
	if tester.HasText("烬 · 运营") {
		t.Errorf("失败时仍列出阵容, texts %q", tester.Texts())
	}
	tftPageTrendStub(t, stub, false)
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry click: %v", err)
	}
	waitText(t, tester, "烬 · 运营")
	waitText(t, tester, "+4.0%")
}

func TestTftCompListShowsPickRatePercent(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "烬 · 运营")
	waitText(t, tester, "12.3%")
	if tester.HasText("12.34/8") {
		t.Errorf("云顶出场率仍按 /8 显示, texts %q", tester.Texts())
	}
}

func TestTftCompListTableShowsPickRatePercent(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "烬 · 运营")
	tester.Advance(200 * time.Millisecond)
	if err := tester.Click(compViewTable); err != nil {
		t.Fatalf("switch table view: %v", err)
	}
	waitText(t, tester, compViewTable)
	waitText(t, tester, "12.3%")
	if tester.HasText("12.34/8") {
		t.Errorf("云顶表格出场率仍按 /8 显示, texts %q", tester.Texts())
	}
}

func TestTftCompDetailShowsPickRatePercent(t *testing.T) {
	newTftPageStub(t)
	a := tftTestApp(t)
	tester := pageTester(t, func() {
		a.OpenComp(tftFixtureCompKey, "16.24", "烬 · 运营")
		CompDetail(a)
	})
	waitText(t, tester, "3.0%")
	if tester.HasText("3.00/8") {
		t.Errorf("云顶阵容详情出场率仍按 /8 显示, texts %q", tester.Texts())
	}
}

func TestTftStatsPickRateShownAsPercent(t *testing.T) {
	cases := []struct {
		name string
		kind app.StatsKind
		want string
		raw  string
	}{
		{"hero", app.StatsHero, "38.3%", "38.30/8"},
		{"equip", app.StatsEquip, "50.0%", "50.00/8"},
		{"trait", app.StatsTrait, "40.0%", "40.00/8"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			newTftPageStub(t)
			a := tftTestApp(t)
			tester := pageTester(t, func() {
				a.Stats(tc.kind)
				Stats(a)
			})
			waitText(t, tester, tc.want)
			if tester.HasText(tc.raw) {
				t.Errorf("云顶资料库出场率仍按 /8 显示, texts %q", tester.Texts())
			}
		})
	}
}

func TestJccPickRateKeepsSlashEight(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := tftTestApp(t)
	a.SetPlatform(app.PlatformJcc)
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "琴女17")
	waitText(t, tester, "0.26/8")
	if tester.HasText("0.3%") {
		t.Errorf("金铲铲出场率被按百分比显示, texts %q", tester.Texts())
	}
}

func TestTftCompTrendPageKeepsJccAfterSwitch(t *testing.T) {
	resetCompTrend(t)
	stub := newTftPageStub(t)
	tftPageTrendStub(t, stub, false)
	useNetwork(t, compTrendRoutes())
	a := tftTestApp(t)
	a.SetPlatform(app.PlatformJcc)
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "金铲铲国服 · 当前版本")
	waitText(t, tester, "六法阵容")
	waitText(t, tester, "+6.0%")
	if tester.HasText("烬 · 运营") {
		t.Errorf("切回金铲铲后仍显示云顶趋势, texts %q", tester.Texts())
	}
}
