package pages

import (
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const fixtureTrendCompSix = `{"compId":"901","name":"六法阵容","heroes":[` + fixtureSona + `],"traits":[{"id":"85760102","name":"爵士乐"}],"equips":[],"conditions":[],"top4Rate":63.4,"topRate":12,"pickRate":1.36,"avgPlacement":4.64,"sampleCount":4200,"tier":"A","dataMode":"stats"}`

const fixtureTrendCompDash = `{"compId":"902","name":"双刺阵容","heroes":[` + fixtureRell + `],"traits":[{"id":"84770103","name":"护卫"}],"equips":[],"conditions":[],"top4Rate":58.2,"topRate":16,"pickRate":1.05,"avgPlacement":3.21,"sampleCount":3800,"tier":"S","dataMode":"stats"}`

const fixtureTrendCompGuard = `{"compId":"903","name":"铁卫阵容","heroes":[` + fixtureGaren + `],"traits":[{"id":"84770103","name":"护卫"}],"equips":[],"conditions":[],"top4Rate":49.7,"topRate":14,"pickRate":0.75,"avgPlacement":5.43,"sampleCount":2600,"tier":null,"dataMode":"stats"}`

const fixtureTrendSix = `{"compId":"901","trend":[` +
	`{"date":"2026-12-26","playRate":0.10,"avgPlacement":4.0,"top4Rate":50,"topRate":10,"sampleCount":700},` +
	`{"date":"2026-12-27","playRate":0.10,"avgPlacement":4.0,"top4Rate":50,"topRate":10,"sampleCount":700},` +
	`{"date":"2026-12-28","playRate":0.10,"avgPlacement":4.0,"top4Rate":50,"topRate":10,"sampleCount":700},` +
	`{"date":"2026-12-29","playRate":0.15,"avgPlacement":3.9,"top4Rate":53,"topRate":11,"sampleCount":700},` +
	`{"date":"2026-12-30","playRate":0.20,"avgPlacement":3.7,"top4Rate":56,"topRate":12,"sampleCount":700},` +
	`{"date":"2026-12-31","playRate":0.20,"avgPlacement":3.7,"top4Rate":56,"topRate":12,"sampleCount":700},` +
	`{"date":"2027-01-01","playRate":0.20,"avgPlacement":3.7,"top4Rate":56,"topRate":12,"sampleCount":700}]}`

const fixtureTrendDash = `{"compId":"902","trend":[` +
	`{"date":"2026-12-26","playRate":0.30,"avgPlacement":3.5,"top4Rate":60,"topRate":15,"sampleCount":620},` +
	`{"date":"2026-12-27","playRate":0.30,"avgPlacement":3.5,"top4Rate":60,"topRate":15,"sampleCount":620},` +
	`{"date":"2026-12-28","playRate":0.30,"avgPlacement":3.5,"top4Rate":60,"topRate":15,"sampleCount":620},` +
	`{"date":"2026-12-29","playRate":0.25,"avgPlacement":3.2,"top4Rate":61,"topRate":15,"sampleCount":620},` +
	`{"date":"2026-12-30","playRate":0.20,"avgPlacement":3.0,"top4Rate":62,"topRate":16,"sampleCount":620},` +
	`{"date":"2026-12-31","playRate":0.20,"avgPlacement":3.0,"top4Rate":62,"topRate":16,"sampleCount":620},` +
	`{"date":"2027-01-01","playRate":0.20,"avgPlacement":3.0,"top4Rate":62,"topRate":16,"sampleCount":620}]}`

const fixtureTrendGuard = `{"compId":"903","trend":[` +
	`{"date":"2026-12-26","playRate":0.10,"avgPlacement":4.4,"top4Rate":55,"topRate":13,"sampleCount":540},` +
	`{"date":"2026-12-27","playRate":0.10,"avgPlacement":4.4,"top4Rate":55,"topRate":13,"sampleCount":540},` +
	`{"date":"2026-12-28","playRate":0.10,"avgPlacement":4.4,"top4Rate":55,"topRate":13,"sampleCount":540},` +
	`{"date":"2026-12-29","playRate":0.18,"avgPlacement":4.2,"top4Rate":55,"topRate":14,"sampleCount":540},` +
	`{"date":"2026-12-30","playRate":0.25,"avgPlacement":4.0,"top4Rate":55,"topRate":14,"sampleCount":540},` +
	`{"date":"2026-12-31","playRate":0.25,"avgPlacement":4.0,"top4Rate":55,"topRate":14,"sampleCount":540},` +
	`{"date":"2027-01-01","playRate":0.25,"avgPlacement":4.0,"top4Rate":55,"topRate":14,"sampleCount":540}]}`

const fixtureTrendGear = `{"compId":"904","trend":[` +
	`{"date":"2026-12-26","playRate":0.10,"avgPlacement":4.0,"top4Rate":50,"topRate":10,"sampleCount":700},` +
	`{"date":"2026-12-27","playRate":0.10,"avgPlacement":4.0,"top4Rate":50,"topRate":10,"sampleCount":700},` +
	`{"date":"2026-12-28","playRate":0.10,"avgPlacement":4.0,"top4Rate":50,"topRate":10,"sampleCount":700},` +
	`{"date":"2026-12-29","playRate":0.15,"avgPlacement":3.9,"top4Rate":53,"topRate":11,"sampleCount":700},` +
	`{"date":"2026-12-30","playRate":0.20,"avgPlacement":3.7,"top4Rate":56,"topRate":12,"sampleCount":700},` +
	`{"date":"2026-12-31","playRate":0.20,"avgPlacement":3.7,"top4Rate":56,"topRate":12,"sampleCount":700},` +
	`{"date":"2027-01-01","playRate":0.20,"avgPlacement":3.7,"top4Rate":56,"topRate":12,"sampleCount":700}]}`

func compTrendGearComp() string {
	equips := `[{"heroId":"7553","equipId":"3001","compHeroId":"2631"},` +
		`{"heroId":"7553","equipId":"3002","compHeroId":"2631"},` +
		`{"heroId":"7553","equipId":"3003","compHeroId":"2631"},` +
		`{"heroId":"7553","equipId":"3004","compHeroId":"2631"},` +
		`{"heroId":"5563","equipId":"3001","compHeroId":"2632"}]`
	return `{"compId":"904","name":"装备阵容","heroes":[` + fixtureSona + `,` + fixtureGaren + `],"traits":[{"id":"85760102","name":"爵士乐"}],"equips":` + equips + `,"conditions":[],"top4Rate":56,"topRate":12,"pickRate":0.2,"avgPlacement":3.7,"sampleCount":4200,"tier":"A","dataMode":"stats"}`
}

func compTrendTextCount(tester *ui.Tester, want string) int {
	count := 0
	for _, text := range tester.Texts() {
		if text == want {
			count++
		}
	}
	return count
}

func compTrendRoutes() map[string]stubReply {
	routes := fixtureRoutes()
	routes[rankURL()] = stubReply{body: datajBody(`[` + fixtureTrendCompSix + `,` + fixtureTrendCompDash + `,` + fixtureTrendCompGuard + `]`)}
	routes[trendURL("901")] = stubReply{body: datajBody(fixtureTrendSix)}
	routes[trendURL("902")] = stubReply{body: datajBody(fixtureTrendDash)}
	routes[trendURL("903")] = stubReply{body: datajBody(fixtureTrendGuard)}
	return routes
}

func compTrendOrder(t *testing.T, tester *ui.Tester, names []string) {
	t.Helper()
	texts := tester.Texts()
	last := -1
	for _, name := range names {
		index := -1
		for i, text := range texts {
			if text == name {
				index = i
				break
			}
		}
		if index < 0 {
			t.Fatalf("缺少 %q，当前文本 %q", name, texts)
		}
		if index <= last {
			t.Fatalf("%q 顺序错误，当前文本 %q", name, texts)
		}
		last = index
	}
}

func compTrendHasHeader(tester *ui.Tester, want []string) bool {
	texts := tester.Texts()
	for i := 0; i+len(want) <= len(texts); i++ {
		match := true
		for j, item := range want {
			if texts[i+j] != item {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func compTrendWaitHeader(t *testing.T, tester *ui.Tester, want []string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if compTrendHasHeader(tester, want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("表头 %q 缺失，当前文本 %q", want, tester.Texts())
		}
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
}

func resetCompTrend(t *testing.T) {
	t.Helper()
	data.ResetCompTrendCache()
	t.Cleanup(data.ResetCompTrendCache)
	_ = preferences.Delete(compTrendMetricPref)
	t.Cleanup(func() { _ = preferences.Delete(compTrendMetricPref) })
}

func TestCompTrendPageSwitchesMetricOrder(t *testing.T) {
	resetCompTrend(t)
	useNetwork(t, compTrendRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "阵容趋势")
	waitText(t, tester, "近 3 天对比前 3 天")
	waitText(t, tester, "3 套阵容")
	waitText(t, tester, "+6.0%")
	waitText(t, tester, "63.4%")
	waitText(t, tester, "4.64")
	waitText(t, tester, "0.0%")
	compTrendOrder(t, tester, []string{"六法阵容", "双刺阵容", "铁卫阵容"})
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("出场率"); err != nil {
		t.Fatalf("pick metric: %v", err)
	}
	waitText(t, tester, "+0.15")
	waitText(t, tester, "-0.10")
	waitText(t, tester, "1.36/8")
	waitText(t, tester, "0.75/8")
	compTrendOrder(t, tester, []string{"铁卫阵容", "六法阵容", "双刺阵容"})
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("场均排名"); err != nil {
		t.Fatalf("place metric: %v", err)
	}
	waitText(t, tester, "+0.50")
	waitText(t, tester, "3.21")
	compTrendOrder(t, tester, []string{"双刺阵容", "铁卫阵容", "六法阵容"})
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("前四率"); err != nil {
		t.Fatalf("top4 metric: %v", err)
	}
	waitText(t, tester, "63.4%")
	compTrendOrder(t, tester, []string{"六法阵容", "双刺阵容", "铁卫阵容"})
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
}

func TestCompTrendPageColumnHeaders(t *testing.T) {
	resetCompTrend(t)
	useNetwork(t, compTrendRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	compTrendWaitHeader(t, tester, []string{compTrendTop4Label, compTrendPlaceLabel, compTrendTop4Label + compTrendDeltaSuffix})
	waitText(t, tester, "4.64")
	waitText(t, tester, "3.21")
	waitText(t, tester, "5.43")
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click(compTrendPlaceLabel); err != nil {
		t.Fatalf("place metric: %v", err)
	}
	compTrendWaitHeader(t, tester, []string{compTrendTop4Label, compTrendPlaceLabel, compTrendPlaceLabel + compTrendDeltaSuffix})
	waitText(t, tester, "58.2%")
	waitText(t, tester, "+0.50")
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click(compTrendPickLabel); err != nil {
		t.Fatalf("pick metric: %v", err)
	}
	compTrendWaitHeader(t, tester, []string{compTrendPickLabel, compTrendPlaceLabel, compTrendPickLabel + compTrendDeltaSuffix})
	waitText(t, tester, "0.75/8")
	waitText(t, tester, "+0.15")
}

func TestCompTrendPageRowOpensCompDetail(t *testing.T) {
	resetCompTrend(t)
	useNetwork(t, compTrendRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "双刺阵容")
	waitText(t, tester, "+2.0%")
	if err := tester.Click("+2.0%"); err != nil {
		t.Fatalf("click row delta: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	route := a.Current()
	if route.Name != app.NavComp || route.CompID != "902" || route.Title != "双刺阵容" || route.GameVersion != fixtureVersion {
		t.Fatalf("route after row delta click = %+v", route)
	}
	if err := tester.Click("六法阵容"); err != nil {
		t.Fatalf("click row name: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if route := a.Current(); route.Name != app.NavComp || route.CompID != "901" {
		t.Fatalf("route after row name click = %+v", route)
	}
}

func TestCompTrendPageColumnsAlignLeft(t *testing.T) {
	resetCompTrend(t)
	useNetwork(t, compTrendRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	compTrendWaitHeader(t, tester, []string{compTrendTop4Label, compTrendPlaceLabel, compTrendTop4Label + compTrendDeltaSuffix})
	waitText(t, tester, "63.4%")
	headDelta, ok := tester.Find(compTrendTop4Label + compTrendDeltaSuffix)
	if !ok {
		t.Fatalf("缺少变化列表头，当前文本 %q", tester.Texts())
	}
	first, ok := tester.Find("63.4%")
	if !ok {
		t.Fatalf("缺少当前指标列，当前文本 %q", tester.Texts())
	}
	delta, ok := tester.Find("+6.0%")
	if !ok {
		t.Fatalf("缺少变化列，当前文本 %q", tester.Texts())
	}
	if diff := delta.X - headDelta.X; diff < -0.5 || diff > 0.5 {
		t.Fatalf("变化列表头与数据应左对齐，表头 x = %v，数据 x = %v", headDelta.X, delta.X)
	}
	if want := first.X + 2*(compTrendValueWidth+compTrendRowGap); delta.X != want {
		t.Fatalf("三列应同宽同距，变化列 x = %v，期望 %v", delta.X, want)
	}
}

func TestCompTrendPageKeepsMetricAfterDetailBack(t *testing.T) {
	resetCompTrend(t)
	useNetwork(t, compTrendRoutes())
	a := app.New()
	a.Trend()
	tester := pageTester(t, func() {
		ui.DynamicOn(a.Route().Get, func(route app.Route) {
			if route.Name == app.NavComp {
				ui.Text("详情占位")
				return
			}
			CompTrendPage(a)
		})
	})
	compTrendWaitHeader(t, tester, []string{compTrendTop4Label, compTrendPlaceLabel, compTrendTop4Label + compTrendDeltaSuffix})
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click(compTrendPickLabel); err != nil {
		t.Fatalf("click pick metric: %v", err)
	}
	compTrendWaitHeader(t, tester, []string{compTrendPickLabel, compTrendPlaceLabel, compTrendPickLabel + compTrendDeltaSuffix})
	waitText(t, tester, "+0.15")
	if err := tester.Click("铁卫阵容"); err != nil {
		t.Fatalf("click row: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	waitText(t, tester, "详情占位")
	if route := a.Current(); route.Name != app.NavComp || route.CompID != "903" {
		t.Fatalf("route after row click = %+v", route)
	}
	a.Back()
	tester.Advance(16 * time.Millisecond)
	compTrendWaitHeader(t, tester, []string{compTrendPickLabel, compTrendPlaceLabel, compTrendPickLabel + compTrendDeltaSuffix})
	waitText(t, tester, "+0.15")
	waitText(t, tester, "铁卫阵容")
}

func TestCompTrendPageHeroesEnlarged(t *testing.T) {
	resetCompTrend(t)
	useNetwork(t, compTrendRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "六法阵容")
	waitText(t, tester, "娑")
	waitText(t, tester, "蕾")
	waitText(t, tester, "盖")
	for _, label := range []string{"预览娑娜", "预览蕾欧娜", "预览盖伦"} {
		rect, ok := tester.Find(label)
		if !ok {
			t.Fatalf("缺少头像 %q，当前文本 %q", label, tester.Texts())
		}
		if rect.W != compTrendHeroSize {
			t.Errorf("头像 %q 宽 = %v，期望 %v", label, rect.W, compTrendHeroSize)
		}
		if rect.H < 50 || rect.H > 56 {
			t.Errorf("头像 %q 高 = %v，期望 50~56", label, rect.H)
		}
	}
}

func TestCompTrendPageHeroGears(t *testing.T) {
	resetCompTrend(t)
	routes := compTrendRoutes()
	routes[rankURL()] = stubReply{body: datajBody(`[` + compTrendGearComp() + `]`)}
	routes[trendURL("904")] = stubReply{body: datajBody(fixtureTrendGear)}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "装备阵容")
	waitText(t, tester, "预览娑娜")
	waitText(t, tester, "预览盖伦")
	if got := compTrendTextCount(tester, "装"); got != 4 {
		t.Fatalf("装备图标数量 = %d，期望 4，当前文本 %q", got, tester.Texts())
	}
	portrait, ok := tester.Find("预览娑娜")
	if !ok {
		t.Fatalf("缺少头像，当前文本 %q", tester.Texts())
	}
	gear, ok := tester.Find("装")
	if !ok {
		t.Fatalf("缺少装备图标，当前文本 %q", tester.Texts())
	}
	bottom := portrait.Y + portrait.H
	if gear.Y <= bottom || gear.Y > bottom+12 {
		t.Errorf("装备行 y = %v，期望紧贴头像底部 %v 之下", gear.Y, bottom)
	}
}

func TestCompTrendPageEmptyState(t *testing.T) {
	resetCompTrend(t)
	routes := compTrendRoutes()
	for _, id := range []string{"901", "902", "903"} {
		routes[trendURL(id)] = stubReply{status: 404, body: "not found"}
	}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "暂无趋势数据")
	if tester.HasText("六法阵容") {
		t.Errorf("趋势全失败时不该列出阵容，当前文本 %q", tester.Texts())
	}
}

func TestCompTrendPageDropsRowsWithoutDelta(t *testing.T) {
	resetCompTrend(t)
	routes := compTrendRoutes()
	routes[trendURL("903")] = stubReply{body: datajBody(`{"compId":"903","trend":[` +
		`{"date":"2026-12-28","playRate":0.10,"avgPlacement":4.4,"top4Rate":55,"sampleCount":540},` +
		`{"date":"2026-12-29","playRate":0.18,"avgPlacement":4.2,"top4Rate":55,"sampleCount":540},` +
		`{"date":"2026-12-30","playRate":0.25,"avgPlacement":4.0,"top4Rate":55,"sampleCount":540},` +
		`{"date":"2026-12-31","playRate":0.25,"avgPlacement":4.0,"top4Rate":55,"sampleCount":540},` +
		`{"date":"2027-01-01","playRate":0.25,"avgPlacement":4.0,"top4Rate":55,"sampleCount":540}]}`)}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "2 套阵容")
	waitText(t, tester, "六法阵容")
	waitText(t, tester, "双刺阵容")
	if tester.HasText("铁卫阵容") {
		t.Errorf("有效点数不足 6 的阵容不该进榜，当前文本 %q", tester.Texts())
	}
}

func TestCompTrendPageFailureThenRetry(t *testing.T) {
	resetCompTrend(t)
	routes := compTrendRoutes()
	routes[rankURL()] = stubReply{status: 404, body: "not found"}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		CompTrendPage(a)
	})
	waitText(t, tester, "阵容趋势")
	waitText(t, tester, "阵容趋势加载失败")
	if tester.HasText("六法阵容") {
		t.Errorf("失败时仍列出阵容，当前文本 %q", tester.Texts())
	}
	routes[rankURL()] = stubReply{body: datajBody(`[` + fixtureTrendCompSix + `,` + fixtureTrendCompDash + `,` + fixtureTrendCompGuard + `]`)}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry click: %v", err)
	}
	waitText(t, tester, "六法阵容")
	waitText(t, tester, "+6.0%")
}
