package pages

import (
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func newsDetailRouteKey() string {
	return data.NewsDetailURL + "*"
}

func newsDetailStub(title string, content string) string {
	return `{"status":0,"data":[{"sTitle":"` + title + `","sIdxTime":"2026-12-23 10:00:00","sContent":"` + content + `"}]}`
}

func TestNewsDetailParagraphsAndBack(t *testing.T) {
	routes := map[string]stubReply{
		newsDetailRouteKey(): {body: newsDetailStub("《金铲铲之战》版本活动公告", "<p>第一段公告正文。</p><p>第二段公告正文。</p>")},
	}
	useNetwork(t, routes)
	a := app.New()
	a.OpenNews("5258702461095106343", "版本活动公告")
	tester := pageTester(t, func() {
		NewsDetail(a)
	})
	waitText(t, tester, "《金铲铲之战》版本活动公告")
	waitText(t, tester, "2026-12-23 10:00")
	waitText(t, tester, "第一段公告正文。")
	waitText(t, tester, "第二段公告正文。")
	if rect, ok := tester.Find("第一段公告正文。"); !ok || rect.H > 40 {
		t.Errorf("paragraph rect = %+v", rect)
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("返回公告"); err != nil {
		t.Fatalf("back: %v", err)
	}
	if current := a.Current(); current.Name != app.NavNews {
		t.Errorf("route = %+v", current)
	}
}

func TestNewsDetailFailureThenRetry(t *testing.T) {
	routes := map[string]stubReply{
		newsDetailRouteKey(): {status: 404, body: "missing"},
	}
	useNetwork(t, routes)
	a := app.New()
	a.OpenNews("5258702461095106343", "版本活动公告")
	tester := pageTester(t, func() {
		NewsDetail(a)
	})
	waitText(t, tester, "公告正文加载失败")
	waitText(t, tester, "请检查网络连接后重试。")
	routes[newsDetailRouteKey()] = stubReply{body: newsDetailStub("版本活动公告", "<p>重试后的公告正文。</p>")}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry: %v", err)
	}
	waitText(t, tester, "重试后的公告正文。")
}

func TestNewsDetailEmptyText(t *testing.T) {
	routes := map[string]stubReply{
		newsDetailRouteKey(): {body: newsDetailStub("版本活动公告", "<p></p>")},
	}
	useNetwork(t, routes)
	a := app.New()
	a.OpenNews("5258702461095106343", "版本活动公告")
	tester := pageTester(t, func() {
		NewsDetail(a)
	})
	waitText(t, tester, "这份公告没有可读取的文本内容。")
	waitText(t, tester, "2026-12-23 10:00")
}
