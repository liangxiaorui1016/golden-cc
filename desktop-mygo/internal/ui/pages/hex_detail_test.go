package pages

import (
	"io"
	"net/http"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	hexCompsURL     = fixtureAPI + "/stats/hex/3008/comps?setId=19&gameVersion=" + fixtureVersion
	hexCompsBody    = `[{"compId":"150","name":"琴女17","sampleCount":4471,"avgPlacement":3.7,"top4Rate":60.7,"heroes":[{"heroId":"7553","heroName":"娑娜","price":5,"isCarry":true},{"heroId":"5563","heroName":"盖伦","price":4}]}]`
	hexVideoTitle   = "金铲铲 升级咯！海克斯讲解"
	hexVideoSearch  = `{"code":0,"data":{"result":[{"bvid":"BV1TEST","title":"` + hexVideoTitle + `","description":"","tag":"金铲铲","pic":"//i0.hdslb.com/test.jpg","author":"铲铲君","duration":"03:25","play":12345,"pubdate":1766966400}]}}`
	hexVideoCookie  = `{"code":0,"data":{"b_3":"b3","b_4":"b4"}}`
	hexVideoPageURL = "https://www.bilibili.com/video/BV1TEST/"
)

type artTransport struct{}

func (artTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: 404,
		Body:       io.NopCloser(strings.NewReader("")),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

func stubArtwork(t *testing.T) {
	t.Helper()
	netimage.SetClient(&http.Client{Transport: artTransport{}})
	t.Cleanup(func() { netimage.SetClient(nil) })
}

func openHexDetail(t *testing.T, routes map[string]stubReply, hexID string, title string) (*ui.Tester, *app.App) {
	t.Helper()
	useNetwork(t, routes)
	a := app.New()
	return pageTester(t, func() {
		a.OpenHexDetail(hexID, title)
		HexDetail(a)
	}), a
}

func openHexDetailTall(t *testing.T, routes map[string]stubReply, hexID string, title string) (*ui.Tester, *app.App) {
	t.Helper()
	useNetwork(t, routes)
	a := app.New()
	tester := ui.NewTester(func() {
		ui.Current().SetThemes(app.LightTheme(), app.DarkTheme())
		ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill))).Children(func() {
			a.OpenHexDetail(hexID, title)
			HexDetail(a)
		})
	}, 1280, 1600)
	return tester, a
}

func TestHexDetailHeroesAndRounds(t *testing.T) {
	stubArtwork(t)
	routes := fixtureRoutes()
	routes[hexCompsURL] = stubReply{body: datajBody(hexCompsBody)}
	tester, a := openHexDetail(t, routes, "3008", "升级咯！")
	for _, want := range []string{
		"升级咯！",
		"海克斯",
		"推荐英雄",
		"娑娜",
		"盖伦",
		"适用阶段",
		"暂无阶段数据",
		"返回推荐阵容",
	} {
		waitText(t, tester, want)
	}
	if tester.HasText("视频讲解") {
		t.Errorf("video section shown without videos, texts %q", tester.Texts())
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("返回推荐阵容"); err != nil {
		t.Fatalf("back click: %v", err)
	}
	if got := a.Current().Name; got != app.NavOfficial {
		t.Errorf("route = %v, want %v", got, app.NavOfficial)
	}
}

func TestHexDetailVideos(t *testing.T) {
	stubArtwork(t)
	routes := fixtureRoutes()
	routes[data.BilibiliAPI+"/x/frontend/finger/spi"] = stubReply{body: hexVideoCookie}
	routes[data.BilibiliAPI+"/x/web-interface/search/type*"] = stubReply{body: hexVideoSearch}
	tester, _ := openHexDetailTall(t, routes, "3008", "升级咯！")
	waitText(t, tester, "视频讲解")
	waitText(t, tester, hexVideoTitle)
	waitText(t, tester, "铲铲君 · 1.2万 播放")
	tester.Frame()
	if err := tester.Click("播放视频：" + hexVideoTitle); err != nil {
		t.Fatalf("video click: %v", err)
	}
	opened := tester.OpenedURLs()
	if len(opened) == 0 || opened[0] != hexVideoPageURL {
		t.Errorf("opened urls = %q, want %q", opened, hexVideoPageURL)
	}
}

func TestHexDetailUnknownHex(t *testing.T) {
	stubArtwork(t)
	tester, _ := openHexDetail(t, fixtureRoutes(), "777777", "")
	waitText(t, tester, "777777")
	waitText(t, tester, "暂无说明")
}
