package pages

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui/netimage"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func TestCompDetailPage(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("150", fixtureVersion, "琴女17")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitText(t, tester, "平均排名")
	waitText(t, tester, "42.3%")
	waitText(t, tester, "0.26/8")
	waitText(t, tester, "阵内占比")
	waitText(t, tester, "前四率 · 103 场")
	waitText(t, tester, "73.1%")
	waitText(t, tester, "名次分布")
	waitText(t, tester, "阵容码")
	waitText(t, tester, "【阵容码】#琴女17#TEST")
	waitText(t, tester, "英雄与装备")
	waitText(t, tester, "海克斯推荐")
	waitText(t, tester, "升级咯！")
	waitText(t, tester, "蓝霸符")
	waitText(t, tester, "近况趋势")
	waitText(t, tester, "英雄数据")
	waitText(t, tester, "阶段构筑")
	waitText(t, tester, "测试阵容说明")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("复制阵容码"); err != nil {
		t.Fatalf("copy click: %v", err)
	}
	waitText(t, tester, "已复制阵容码")
	if got := tester.Clipboard(); got != "【阵容码】#琴女17#TEST" {
		t.Errorf("clipboard = %q", got)
	}
}

type buildHeroTransport struct {
	data []byte
}

func (tr buildHeroTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{
		Status:     "200 OK",
		StatusCode: 200,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     http.Header{"Cache-Control": {"max-age=3600"}},
		Body:       io.NopCloser(bytes.NewReader(tr.data)),
		Request:    r,
	}, nil
}

func buildHeroPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetRGBA(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func buildHeroRedPixels(img *image.RGBA) int {
	count := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a > 200 && r > 180 && g < 100 && bl < 100 {
				count++
			}
		}
	}
	return count
}

func TestCompDetailBuildHeroPortrait(t *testing.T) {
	netimage.SetClient(&http.Client{Transport: buildHeroTransport{data: buildHeroPNG(t)}})
	t.Cleanup(func() { netimage.SetClient(nil) })
	season := &data.OfficialSeason{
		Heroes: map[string]data.OfficialSeasonEntry{
			"17553": {
				"id":      float64(17553),
				"name":    "娑娜",
				"price":   float64(5),
				"picture": "https://portrait.test/build.png",
			},
		},
	}
	tester := pageTester(t, func() {
		compBuildHero(data.BattleBuildHero{HeroID: "17553", HeroStarNum: data.Num(2)}, season)
	})
	count := 0
	deadline := time.Now().Add(2 * time.Second)
	for {
		tester.Frame()
		count = buildHeroRedPixels(tester.Image())
		if count > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if count == 0 {
		t.Fatalf("build hero portrait never painted, texts %q", tester.Texts())
	}
	if tester.HasExactText("娑") {
		t.Fatalf("build hero portrait shows initial letter, texts %q", tester.Texts())
	}
}

func TestCompDetailBuildHeroIDFormsMatch(t *testing.T) {
	season := &data.OfficialSeason{
		Heroes: map[string]data.OfficialSeasonEntry{
			"17553": {"id": float64(17553), "name": "娑娜", "price": float64(5)},
		},
	}
	render := func(id string) []byte {
		tester := pageTester(t, func() {
			compBuildHero(data.BattleBuildHero{HeroID: data.FlexID(id)}, season)
		})
		tester.Frame()
		var b bytes.Buffer
		if err := png.Encode(&b, tester.Image()); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	if !bytes.Equal(render("17553"), render("7553")) {
		t.Fatal("official id and base id render different build heroes")
	}
}

func detailRoutesWithSamples(compID string, name string, samples string) map[string]stubReply {
	body := strings.Replace(fixtureDetailS, `"compId":"150","name":"琴女17"`, `"compId":"`+compID+`","name":"`+name+`"`, 1)
	body = strings.Replace(body, `"sampleCount":4471`, `"sampleCount":`+samples, 1)
	routes := fixtureRoutes()
	routes[detailURL(compID)] = stubReply{body: datajBody(body)}
	routes[pieceURL(compID, "heroes")] = stubReply{body: datajBody(fixtureCompHeroes)}
	routes[pieceURL(compID, "hexes")] = stubReply{body: datajBody(fixtureCompHexes)}
	routes[pieceURL(compID, "equips")] = stubReply{body: datajBody(fixtureCompEquips)}
	routes[pieceURL(compID, "battle-builds")] = stubReply{body: datajBody(fixtureCompBuilds)}
	routes[trendURL(compID)] = stubReply{body: datajBody(fixtureCompTrend)}
	return routes
}

func TestCompDetailShortSampleNotice(t *testing.T) {
	useNetwork(t, detailRoutesWithSamples("910", "九场阵容", "9"))
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("910", fixtureVersion, "九场阵容")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitText(t, tester, "样本不足（仅 9 场），已从榜单隐藏")
	waitText(t, tester, "平均排名")
	waitText(t, tester, "阵容码")
}

func TestCompDetailEnoughSamplesNoNotice(t *testing.T) {
	useNetwork(t, detailRoutesWithSamples("911", "十场阵容", "10"))
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("911", fixtureVersion, "十场阵容")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	if tester.HasText("样本不足") {
		t.Errorf("10 场阵容不该提示样本不足，texts %q", tester.Texts())
	}
}

func TestCompDetailFailureThenRetry(t *testing.T) {
	routes := fixtureRoutes()
	routes[detailURL("404")] = stubReply{status: 404, body: "not found"}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("404", fixtureVersion, "缺失阵容")
		CompDetail(a)
	})
	waitText(t, tester, "阵容详情加载失败")
	routes[detailURL("404")] = stubReply{body: datajBody(fixtureDetailS)}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry click: %v", err)
	}
	waitText(t, tester, "站位棋盘")
	waitText(t, tester, "琴女17")
}

func TestJccCompDetailBoardShowsDataPositions(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("150", fixtureVersion, "琴女17")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	waitFor(t, tester, func() bool {
		_, sona := boardHeroRect(tester, "娑娜")
		_, garen := boardHeroRect(tester, "盖伦")
		return sona && garen
	})
	sona, _ := boardHeroRect(tester, "娑娜")
	garen, _ := boardHeroRect(tester, "盖伦")
	if sona.Y <= garen.Y {
		t.Fatalf("金铲铲站位应按数据坐标（娑娜 4,7 vs 盖伦 1,2）：娑娜 %+v，盖伦 %+v", sona, garen)
	}
	if sona.X <= garen.X {
		t.Fatalf("金铲铲站位应按数据坐标（娑娜 4,7 vs 盖伦 1,2）：娑娜 %+v，盖伦 %+v", sona, garen)
	}
}

func TestJccBoardUnitsDoNotWaitForPosition(t *testing.T) {
	data.SetPlatformSource(func() data.Platform { return data.PlatformJcc })
	t.Cleanup(func() { data.SetPlatformSource(nil) })
	comp := data.CompDetail{Heroes: []data.HeroRef{
		{ID: "2631", HeroID: "7553", HeroName: "娑娜", Position: "4,7"},
		{ID: "2632", HeroID: "5563", HeroName: "盖伦", Position: "1,2"},
	}}
	units := compBoardUnits(comp, nil, asyncKey[map[string]string]{})
	if len(units) != 2 {
		t.Fatalf("金铲铲棋盘在站位资源未返回时也该有英雄：%+v", units)
	}
	if units[0].Position != "4,7" || units[1].Position != "1,2" {
		t.Fatalf("金铲铲站位应保持数据坐标：%+v", units)
	}
}

func TestCompDetailBackToComps(t *testing.T) {
	useNetwork(t, fixtureRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenComp("150", fixtureVersion, "琴女17")
		CompDetail(a)
	})
	waitText(t, tester, "站位棋盘")
	if err := tester.Click("返回阵容排行"); err != nil {
		t.Fatalf("back click: %v", err)
	}
	if got := a.Current().Name; got != app.NavComps {
		t.Errorf("route = %v, want %v", got, app.NavComps)
	}
}

func TestCompDetailBackToOrigin(t *testing.T) {
	cases := []struct {
		name  string
		open  func(*app.App)
		label string
		want  app.RouteName
	}{
		{"trend", (*app.App).Trend, "返回阵容趋势", app.NavTrend},
		{"explorer", (*app.App).Explorer, "返回数据检索", app.NavExplorer},
		{"home", (*app.App).Home, "返回总览", app.NavHome},
		{"comps", (*app.App).Comps, "返回阵容排行", app.NavComps},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			useNetwork(t, fixtureRoutes())
			a := app.New()
			c.open(a)
			tester := pageTester(t, func() {
				a.OpenComp("150", fixtureVersion, "琴女17")
				CompDetail(a)
			})
			waitText(t, tester, "站位棋盘")
			if err := tester.Click(c.label); err != nil {
				t.Fatalf("back click: %v", err)
			}
			if got := a.Current().Name; got != c.want {
				t.Errorf("route = %v, want %v", got, c.want)
			}
		})
	}
}
