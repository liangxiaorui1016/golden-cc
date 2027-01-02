package pages

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	fixtureVersion = "19.2d"
	fixtureAPI     = "https://www.dataj.cc/api/web"
	fixtureSite    = "https://www.dataj.cc"
)

type stubReply struct {
	status int
	body   string
}

type stubTransport struct {
	routes map[string]stubReply
}

func (t *stubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	url := req.URL.String()
	reply, ok := t.routes[url]
	if !ok {
		for key, value := range t.routes {
			if strings.HasSuffix(key, "*") && strings.HasPrefix(url, strings.TrimSuffix(key, "*")) {
				reply, ok = value, true
				break
			}
		}
	}
	if !ok {
		reply = stubReply{status: 404, body: "not found"}
	}
	status := reply.status
	if status == 0 {
		status = 200
	}
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(reply.body)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Request:    req,
	}, nil
}

func useNetwork(t *testing.T, routes map[string]stubReply) {
	t.Helper()
	previous := data.HTTPClient
	data.HTTPClient = &http.Client{Transport: &stubTransport{routes: routes}}
	data.ResetCompDetailCache()
	t.Cleanup(func() {
		data.HTTPClient = previous
		data.ResetCompDetailCache()
	})
}

func pageTester(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	return ui.NewTester(func() {
		ui.Current().SetThemes(app.LightTheme(), app.DarkTheme())
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(view)
	}, 1280, 820)
}

func waitText(t *testing.T, tester *ui.Tester, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if tester.HasText(want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("text %q missing, texts %q", want, tester.Texts())
		}
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
}

func waitGone(t *testing.T, tester *ui.Tester, gone string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if !tester.HasText(gone) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("text %q still shown, texts %q", gone, tester.Texts())
		}
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
}

func hasAnyText(tester *ui.Tester, words []string) string {
	for _, word := range words {
		if tester.HasText(word) {
			return word
		}
	}
	return ""
}

func bannedWords() []string {
	return []string{"样" + "本", "胜" + "率", "散" + "件"}
}

func datajBody(payload string) string {
	return `{"code":200,"data":` + payload + `}`
}

func ssrBody(rows string) string {
	chunk, err := json.Marshal(`{"initialRows":` + rows + `}`)
	if err != nil {
		return ""
	}
	return `<html><body><script>self.__next_f.push([1, ` + string(chunk) + `])</script></body></html>`
}

func versionURL() string {
	return fixtureAPI + "/gamedata/gameVersion?setId=19"
}

func rankURL() string {
	return fixtureAPI + "/comp/rank?setId=19&gameVersion=" + fixtureVersion
}

func detailURL(compID string) string {
	return fixtureAPI + "/comp/" + compID + "?setId=19&gameVersion=" + fixtureVersion
}

func pieceURL(compID string, piece string) string {
	return fixtureAPI + "/comp/" + compID + "/" + piece + "?setId=19&gameVersion=" + fixtureVersion
}

func trendURL(compID string) string {
	return fixtureAPI + "/comp/" + compID + "/trend"
}

const fixtureSona = `{"id":"2631","heroId":"7553","heroName":"娑娜","heroType":0,"isCarry":true,"isSubCarry":false,"isCore":true,"price":5,"heroStarNum":null}`

const fixtureGaren = `{"id":"2632","heroId":"5563","heroName":"盖伦","heroType":0,"isCarry":false,"isSubCarry":false,"isCore":true,"price":4,"heroStarNum":2}`

const fixtureRell = `{"id":"2419","heroId":"2563","heroName":"蕾欧娜","heroType":0,"isCarry":true,"isSubCarry":false,"isCore":true,"price":2,"heroStarNum":3}`

const fixtureCompS = `{"compId":"150","name":"琴女17","heroes":[` + fixtureSona + `,` + fixtureGaren + `],"traits":[{"id":"85760102","name":"爵士乐"}],"equips":[{"heroId":"7553","equipId":"2022","compHeroId":"2631"}],"conditions":[],"top4Rate":60.7,"topRate":42.27,"pickRate":0.26,"avgPlacement":3.7,"sampleCount":4471,"tier":"S","dataMode":"stats"}`

const fixtureCompA = `{"compId":"126","name":"6护卫","heroes":[` + fixtureRell + `],"traits":[{"id":"84770103","name":"护卫"}],"equips":[{"heroId":"2563","equipId":"2010","compHeroId":"2419"}],"conditions":[],"top4Rate":57.94,"topRate":11.54,"pickRate":1.03,"avgPlacement":4.15,"sampleCount":17707,"tier":"A","dataMode":"stats"}`

const fixtureCompNone = `{"compId":"777","name":"未定级阵","heroes":[` + fixtureSona + `],"traits":[{"id":"85760102","name":"爵士乐"}],"equips":[],"conditions":[],"top4Rate":51.2,"topRate":8.3,"pickRate":0.12,"avgPlacement":4.49,"sampleCount":96,"tier":null,"dataMode":"stats"}`

const fixtureCompNine = `{"compId":"910","name":"九场阵容","heroes":[` + fixtureSona + `],"traits":[{"id":"85760102","name":"爵士乐"}],"equips":[],"conditions":[],"top4Rate":60.1,"topRate":20.2,"pickRate":0.2,"avgPlacement":3.6,"sampleCount":9,"tier":"C","dataMode":"stats"}`

const fixtureCompTen = `{"compId":"911","name":"十场阵容","heroes":[` + fixtureGaren + `],"traits":[{"id":"84770103","name":"护卫"}],"equips":[],"conditions":[],"top4Rate":55.5,"topRate":18.1,"pickRate":0.4,"avgPlacement":4.1,"sampleCount":10,"tier":"B","dataMode":"stats"}`

const fixtureDetailS = `{"compId":"150","name":"琴女17","heroes":[` +
	`{"id":"2631","heroId":"7553","heroName":"娑娜","heroType":0,"isCarry":true,"isCore":true,"price":5,"heroStarNum":null,"position":"4,7"},` +
	`{"id":"2632","heroId":"5563","heroName":"盖伦","heroType":0,"isCarry":false,"isCore":true,"price":4,"heroStarNum":2,"position":"1,2"}` +
	`],"traits":[{"id":"85760102","name":"爵士乐"}],"equips":[{"heroId":"7553","equipId":"2022","compHeroId":"2631"}],"conditions":[],"top4Rate":60.7,"topRate":42.27,"pickRate":0.26,"avgPlacement":3.7,"sampleCount":4471,"tier":"S","dataMode":"stats","gameCode":"【阵容码】#琴女17#TEST","desc":"测试阵容说明","placementDistribution":[{"ranking":1,"count":1890},{"ranking":2,"count":363},{"ranking":3,"count":229},{"ranking":4,"count":232},{"ranking":5,"count":206},{"ranking":6,"count":302},{"ranking":7,"count":514},{"ranking":8,"count":735}]}`

const fixtureCompHeroes = `{"compId":"150","heroes":[` +
	`{"id":"2631","heroId":"7553","heroName":"娑娜","isCarry":true,"isCore":true,"price":5,"position":"4,7","sampleCount":3268,"playRate":73.09,"avgPlacement":3.44,"top4Rate":64.63,"topRate":45.99},` +
	`{"id":"2632","heroId":"5563","heroName":"盖伦","isCarry":false,"isCore":true,"price":4,"heroStarNum":2,"position":"1,2","sampleCount":1500,"playRate":34.1,"avgPlacement":3.9,"top4Rate":58.1,"topRate":20.2}` +
	`]}`

const fixtureCompHexes = `{"compId":"150","hexes":[{"hexId":3008,"name":"升级咯！","level":3,"sampleCount":1123,"playRate":25.12,"avgPlacement":3.74,"top4Rate":61.44,"topRate":40.61,"rounds":["2-1"],"tier":"S"}]}`

const fixtureCompEquips = `{"compId":"150","equips":[{"equipId":2022,"name":"蓝霸符","type":"成型装备","sampleCount":2675,"playRate":59.83,"avgPlacement":3.53,"top4Rate":63.4,"topRate":45.35}]}`

const fixtureCompBuilds = `[{"peopleNum":4,"builds":[{"id":"b1","gameVersion":"19.2d","peopleNum":4,"sampleCount":103,"winRate":79.61,"heroes":[{"heroId":17553,"heroStarNum":1,"position":"4,7"},{"heroId":15563,"heroStarNum":2,"position":"1,2"}],"rank":1}]}]`

const fixtureCompTrend = `{"compId":"150","trend":[{"date":"2026-12-28","playRate":0.27,"avgPlacement":3.56,"top4Rate":63.36,"topRate":43.94,"sampleCount":726},{"date":"2026-12-29","playRate":0.29,"avgPlacement":3.56,"top4Rate":63.64,"topRate":42.76,"sampleCount":704}]}`

const fixtureHeroRows = `[{"heroId":7553,"name":"娑娜","price":5,"sampleCount":55045,"playRate":3.21,"avgPlacement":3.39,"top4Rate":62.73,"topRate":22.84},{"heroId":2563,"name":"蕾欧娜","price":2,"sampleCount":48000,"playRate":2.9,"avgPlacement":4.39,"top4Rate":52.73,"topRate":12.84},{"heroId":5563,"name":"盖伦","price":4,"sampleCount":40000,"playRate":2.3,"avgPlacement":4.2,"top4Rate":55.0,"topRate":14.0}]`

const fixtureEquipRows = `[{"equipId":2022,"name":"蓝霸符","sampleCount":100231,"playRate":5.06,"avgPlacement":4.46,"top4Rate":50.52,"topRate":12.85},{"equipId":2010,"name":"鬼索的狂暴之刃","sampleCount":90000,"playRate":4.6,"avgPlacement":4.2,"top4Rate":54.1,"topRate":14.2}]`

const fixtureHexRows = `[{"hexId":3008,"name":"升级咯！","sampleCount":9720,"playRate":0.57,"avgPlacement":4.89,"top4Rate":41.9,"topRate":10.45},{"hexId":20629,"name":"杖之工匠","sampleCount":8000,"playRate":0.44,"avgPlacement":4.1,"top4Rate":55.9,"topRate":15.45}]`

const fixtureTraitRows = `[{"traitTierId":85970101,"traitId":"364","name":"爵士乐","sampleCount":64986,"playRate":3.79,"avgPlacement":4.59,"top4Rate":47.06,"topRate":14.01},{"traitTierId":85970102,"traitId":"365","name":"护卫","sampleCount":60000,"playRate":3.3,"avgPlacement":4.3,"top4Rate":52.1,"topRate":12.0}]`

const fixtureNews = `{"status":0,"data":{"total":2,"items":[{"iDocID":"5258702461095106342","sTitle":"《金铲铲之战》19.2d版本 12月24日更新公告","sAuthor":"金铲铲之战","sCreated":"2026-12-23 10:00:00","sIdxTime":"2026-12-23 10:00:00"},{"iDocID":"5258702461095106343","sTitle":"版本活动公告","sAuthor":"金铲铲之战","sCreated":"2026-12-20 10:00:00","sIdxTime":"2026-12-20 10:00:00"}]}}`

func fixtureRoutes() map[string]stubReply {
	return map[string]stubReply{
		versionURL():                     {body: datajBody(`[{"gameVersion":"` + fixtureVersion + `","startTime":"2026-12-24T01:00:00.000Z","battleCount":137070}]`)},
		rankURL():                        {body: datajBody(`[` + fixtureCompS + `,` + fixtureCompA + `,` + fixtureCompNone + `]`)},
		detailURL("150"):                 {body: datajBody(fixtureDetailS)},
		pieceURL("150", "heroes"):        {body: datajBody(fixtureCompHeroes)},
		pieceURL("150", "hexes"):         {body: datajBody(fixtureCompHexes)},
		pieceURL("150", "equips"):        {body: datajBody(fixtureCompEquips)},
		pieceURL("150", "battle-builds"): {body: datajBody(fixtureCompBuilds)},
		trendURL("150"):                  {body: datajBody(fixtureCompTrend)},
		fixtureSite + "/hero?setId=19&gameVersion=" + fixtureVersion:  {body: ssrBody(fixtureHeroRows)},
		fixtureSite + "/equip?setId=19&gameVersion=" + fixtureVersion: {body: ssrBody(fixtureEquipRows)},
		fixtureSite + "/hex?setId=19&gameVersion=" + fixtureVersion:   {body: ssrBody(fixtureHexRows)},
		fixtureSite + "/trait?setId=19&gameVersion=" + fixtureVersion: {body: ssrBody(fixtureTraitRows)},
		"https://apps.game.qq.com/cmc/cross*":                         {body: fixtureNews},
	}
}
