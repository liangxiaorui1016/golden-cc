package pages

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func TestCompListRankFailureThenRetry(t *testing.T) {
	routes := fixtureRoutes()
	routes[rankURL()] = stubReply{status: 404, body: "not found"}
	useNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		CompList(a)
	})
	waitText(t, tester, "阵容排行")
	waitText(t, tester, "阵容排行加载失败")
	if tester.HasText("琴女17") {
		t.Errorf("comp cards shown while the rank request failed, texts %q", tester.Texts())
	}
	routes[rankURL()] = stubReply{body: datajBody(`[` + fixtureCompS + `,` + fixtureCompA + `,` + fixtureCompNone + `]`)}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry click: %v", err)
	}
	waitText(t, tester, "琴女17")
	waitText(t, tester, "3 套阵容")
}
