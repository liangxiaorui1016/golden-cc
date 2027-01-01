package pages

import (
	"sync"
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const officialFixtureSite = "http://stub.local"

const (
	officialBasicConfigURL   = officialFixtureSite + "/basicConfig.js"
	officialLineupURL        = officialFixtureSite + "/lineupJson/11/lineup_detail_total.json"
	officialVersionConfigURL = officialFixtureSite + "/versiondataconfig.js"
	officialJSBase           = officialFixtureSite + "/js"
)

const officialLineupPayload = `{"time":"2026-12-29 15:27:37","lineup_list":[
 {"id":"9001","author":"官方","rel_time":"2026-12-28 10:20:00","like":"12","mode_type":"1","channel":"11",
  "detail":"{\"line_name\":\"爵士拼多多-金克丝\",\"shareCode\":\"CODE-A\",\"hexbuff\":{\"recomm\":\"20629\",\"replace\":\"10631\"},\"levelMap\":{\"6\":[{\"hero_id\":\"13557\",\"equipment_id\":\"2022\",\"location\":\"1,2\",\"is_carry_hero\":true}],\"9\":[{\"hero_id\":\"13557\",\"equipment_id\":\"2022\",\"location\":\"1,2\"},{\"hero_id\":\"20001\",\"location\":\"4,7\"}]},\"early_info\":\"前期用低费打工牌过渡，尽量保住连胜血量，不要去强行追求三星，把经济留给中期的成型核心，中期再换成金克丝当主C输出。\",\"d_time\":\"3-2 拉到 6 人口成型。\",\"location_info\":\"金克丝站后排，前排顶住。\",\"enemy_info\":\"对面有刺客时缩角站位。\",\"hex_info\":\"优先拿经济海克斯。\",\"equipment_info\":\"蓝霸符优先给金克丝。\"}"},
 {"id":"9002","author":"官方","name":"原始名称阵容","rel_time":"2026-12-27","like":5,"detail":"{}"}
]}`

const officialHeroSeasonRows = `{"data":[{"id":"13557","name":"金克丝","picture":"","price":5},{"id":"20001","name":"蔚","picture":"","price":3}]}`

const officialEquipSeasonRows = `{"data":[{"id":"2022","name":"蓝霸符","picture":""}]}`

const officialTraitSeasonRows = `{"data":[{"id":"85760102","name":"爵士乐","picture":""}]}`

const officialHexSeasonRows = `{"data":[{"id":"20629","name":"升级咯！","icon":""}]}`

type officialTestKV struct {
	mu   sync.Mutex
	data map[string]string
}

func (k *officialTestKV) Get(key string) (string, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	value, ok := k.data[key]
	return value, ok
}

func (k *officialTestKV) Set(key string, value string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.data[key] = value
	return nil
}

func (k *officialTestKV) Delete(key string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.data, key)
	return nil
}

func officialBasicConfigBody() string {
	return "var mode = '19'\nvar season = 'S20'\nvar channel = '11';\nvar lineup_url = { 'Mode19_S20':`" + officialLineupURL + "` };\n"
}

func officialVersionConfigBody() string {
	return `[{"mode":"19","version":"19.2d","season":"S20","name":"S20赛季","version_start_time":"2026-12-24","is_newest_version":"1","herourl":"/hero.json","equipurl":"/equip.json","traiturl":"/trait.json","hexurl":"/hex.json"}]`
}

func officialRoutes() map[string]stubReply {
	return map[string]stubReply{
		officialBasicConfigURL:         {body: officialBasicConfigBody()},
		officialLineupURL:              {body: officialLineupPayload},
		officialVersionConfigURL:       {body: officialVersionConfigBody()},
		officialJSBase + "/hero.json":  {body: officialHeroSeasonRows},
		officialJSBase + "/equip.json": {body: officialEquipSeasonRows},
		officialJSBase + "/trait.json": {body: officialTraitSeasonRows},
		officialJSBase + "/hex.json":   {body: officialHexSeasonRows},
	}
}

func useOfficialNetwork(t *testing.T, routes map[string]stubReply) {
	t.Helper()
	basic, version, base := data.BasicConfigURL, data.VersionConfigURL, data.GtimgJSBase
	data.BasicConfigURL = officialBasicConfigURL
	data.VersionConfigURL = officialVersionConfigURL
	data.GtimgJSBase = officialJSBase
	data.SetStorage(&officialTestKV{data: map[string]string{}})
	data.ResetOfficialSeasonCache()
	useNetwork(t, routes)
	t.Cleanup(func() {
		data.BasicConfigURL = basic
		data.VersionConfigURL = version
		data.GtimgJSBase = base
		data.ResetOfficialSeasonCache()
	})
}

func TestOfficialLineupsCardsAndSearch(t *testing.T) {
	useOfficialNetwork(t, officialRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		OfficialLineups(a)
	})
	waitText(t, tester, "2 套阵容")
	waitText(t, tester, "爵士拼多多-金克丝")
	waitText(t, tester, "原始名称阵容")
	waitText(t, tester, "赞 12")
	waitText(t, tester, "赞 5")
	waitText(t, tester, "2 名英雄")
	waitText(t, tester, "CODE-A")
	waitText(t, tester, "无阵容码")
	waitText(t, tester, "站位数据待补充")
	waitText(t, tester, "更新于")
	if err := tester.Focus("搜索推荐阵容"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tester.Type("CODE-A")
	waitGone(t, tester, "原始名称阵容")
	if err := tester.Focus("搜索推荐阵容"); err != nil {
		t.Fatalf("focus search again: %v", err)
	}
	tester.Type("-不存在的")
	waitText(t, tester, "没有匹配的阵容")
	waitText(t, tester, "换一个关键词，或清空搜索框。")
	if err := tester.Click("清空搜索"); err != nil {
		t.Fatalf("clear search: %v", err)
	}
	waitText(t, tester, "原始名称阵容")
	waitText(t, tester, "爵士拼多多-金克丝")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("查看爵士拼多多-金克丝"); err != nil {
		t.Fatalf("open lineup: %v", err)
	}
	if current := a.Current(); current.Name != app.NavOfficialDetail || current.LineupID != "9001" {
		t.Errorf("route = %+v", current)
	}
}

func TestOfficialLineupsFailureThenRetry(t *testing.T) {
	routes := officialRoutes()
	routes[officialBasicConfigURL] = stubReply{status: 500, body: "boom"}
	useOfficialNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		OfficialLineups(a)
	})
	waitText(t, tester, "推荐阵容加载失败")
	routes[officialBasicConfigURL] = stubReply{body: officialBasicConfigBody()}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry: %v", err)
	}
	waitText(t, tester, "2 套阵容")
	waitText(t, tester, "爵士拼多多-金克丝")
}
