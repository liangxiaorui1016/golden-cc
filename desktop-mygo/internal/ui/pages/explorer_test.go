package pages

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const fixtureExplorerResult = `{"overview":{"battleCount":21613,"avgPlacement":3.82,"top4Rate":58.41,"topRate":21.35},"comps":[` + fixtureCompS + `]}`

const fixtureExplorerEmpty = `{"overview":{"battleCount":0},"comps":[]}`

const fixtureExplorerShort = `{"overview":{"battleCount":21613,"avgPlacement":3.82,"top4Rate":58.41,"topRate":21.35},"comps":[` + fixtureCompNine + `,` + fixtureCompTen + `]}`

type explorerRecorder struct {
	routes map[string]stubReply
	body   string
	hits   int
}

func (r *explorerRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.HasSuffix(req.URL.String(), "/explorer/query") {
		r.hits++
		if req.Body != nil {
			raw, err := io.ReadAll(req.Body)
			if err == nil {
				r.body = string(raw)
			}
		}
	}
	return (&stubTransport{routes: r.routes}).RoundTrip(req)
}

func useExplorerNetwork(t *testing.T, routes map[string]stubReply) *explorerRecorder {
	t.Helper()
	recorder := &explorerRecorder{routes: routes}
	previous := data.HTTPClient
	data.HTTPClient = &http.Client{Transport: recorder}
	t.Cleanup(func() { data.HTTPClient = previous })
	return recorder
}

func explorerRoutes() map[string]stubReply {
	routes := fixtureRoutes()
	routes[fixtureAPI+"/explorer/query"] = stubReply{body: datajBody(fixtureExplorerResult)}
	return routes
}

func explorerPick(t *testing.T, tester *ui.Tester, field string, name string) {
	t.Helper()
	if err := tester.Click(field); err != nil {
		t.Fatalf("open %s: %v", field, err)
	}
	tester.Type(name)
	tester.Key(0, ui.KeyEnter)
}

func TestExplorerSearchFlow(t *testing.T) {
	recorder := useExplorerNetwork(t, explorerRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		Explorer(a)
	})
	waitText(t, tester, "按手牌反查阵容")
	waitText(t, tester, "检索条件")
	waitText(t, tester, "从手牌开始反查")
	waitText(t, tester, "选择英雄（可多选）")
	waitText(t, tester, "选择装备（可多选）")
	waitText(t, tester, "选择羁绊（可多选）")
	waitText(t, tester, "选择海克斯（可多选）")
	waitText(t, tester, "已选 0 项 · 多条件为「同时满足」")
	explorerPick(t, tester, "选择英雄（可多选）", "娑娜")
	waitText(t, tester, "已选 1 项 · 多条件为「同时满足」")
	explorerPick(t, tester, "选择装备（可多选）", "蓝霸符")
	waitText(t, tester, "已选 2 项 · 多条件为「同时满足」")
	if err := tester.Click("开始检索"); err != nil {
		t.Fatalf("start search: %v", err)
	}
	waitText(t, tester, "检索结果")
	waitText(t, tester, "命中阵容")
	waitText(t, tester, "1 套")
	waitText(t, tester, "琴女17")
	waitText(t, tester, "相关对局")
	waitText(t, tester, "前四率")
	waitText(t, tester, "登顶率")
	waitText(t, tester, "2.08/8")
	if recorder.hits != 1 {
		t.Fatalf("explorer hits = %d, want 1", recorder.hits)
	}
	for _, want := range []string{`"combinator":"and"`, `"targetId":"7553"`, `"targetId":"2022"`, `"type":"hero"`, `"type":"equip"`} {
		if !strings.Contains(recorder.body, want) {
			t.Errorf("request body missing %q: %s", want, recorder.body)
		}
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("清空条件"); err != nil {
		t.Fatalf("clear picks: %v", err)
	}
	waitGone(t, tester, "琴女17")
	waitText(t, tester, "已选 0 项 · 多条件为「同时满足」")
	waitText(t, tester, "从手牌开始反查")
}

func TestExplorerHidesShortSamples(t *testing.T) {
	routes := fixtureRoutes()
	routes[fixtureAPI+"/explorer/query"] = stubReply{body: datajBody(fixtureExplorerShort)}
	useExplorerNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		Explorer(a)
	})
	waitText(t, tester, "选择英雄（可多选）")
	explorerPick(t, tester, "选择英雄（可多选）", "娑娜")
	waitText(t, tester, "已选 1 项 · 多条件为「同时满足」")
	if err := tester.Click("开始检索"); err != nil {
		t.Fatalf("start search: %v", err)
	}
	waitText(t, tester, "检索结果")
	waitText(t, tester, "命中阵容")
	waitText(t, tester, "1 套")
	waitText(t, tester, "十场阵容")
	waitGone(t, tester, "九场阵容")
}

func TestExplorerEmptyResult(t *testing.T) {
	routes := fixtureRoutes()
	routes[fixtureAPI+"/explorer/query"] = stubReply{body: datajBody(fixtureExplorerEmpty)}
	useExplorerNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		Explorer(a)
	})
	waitText(t, tester, "选择海克斯（可多选）")
	explorerPick(t, tester, "选择海克斯（可多选）", "升级咯！")
	waitText(t, tester, "已选 1 项 · 多条件为「同时满足」")
	if err := tester.Click("开始检索"); err != nil {
		t.Fatalf("start search: %v", err)
	}
	waitText(t, tester, "没有同时满足这些条件的阵容，去掉一个条件再试一次。")
	waitText(t, tester, "0 套")
}

func TestExplorerFailureThenRetry(t *testing.T) {
	routes := fixtureRoutes()
	routes[fixtureAPI+"/explorer/query"] = stubReply{status: 500, body: "boom"}
	useExplorerNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		Explorer(a)
	})
	waitText(t, tester, "选择羁绊（可多选）")
	explorerPick(t, tester, "选择羁绊（可多选）", "爵士乐")
	waitText(t, tester, "已选 1 项 · 多条件为「同时满足」")
	if err := tester.Click("开始检索"); err != nil {
		t.Fatalf("start search: %v", err)
	}
	waitText(t, tester, "检索失败")
	routes[fixtureAPI+"/explorer/query"] = stubReply{body: datajBody(fixtureExplorerResult)}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry: %v", err)
	}
	waitText(t, tester, "琴女17")
	waitText(t, tester, "命中阵容")
}
