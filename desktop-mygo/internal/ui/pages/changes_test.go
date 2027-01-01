package pages

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

const (
	changesFixtureSite = "http://stub.local"
	changesBasicURL    = changesFixtureSite + "/basicConfig.js"
	changesVersionURL  = changesFixtureSite + "/versiondataconfig.js"
	changesJSBase      = changesFixtureSite + "/js"
	changesNewsURL     = changesFixtureSite + "/news"
	changesDetailURL   = changesFixtureSite + "/detail"
)

const changesBasicBody = "var mode = '19'\nvar season = 'S20'\nvar channel = '11';"

func changesVersionBody() string {
	return `[{"mode":"19","version":"19.19.3","season":"S20","name":"S20赛季","version_start_time":"2026-12-16","is_newest_version":"0","herourl":"/js/v3/chess.js","equipurl":"/js/v3/equip.js","traiturl":"/js/v3/trait.js","hexurl":"/js/v3/hex.js"},` +
		`{"mode":"19","version":"19.19.4","season":"S20","name":"S20赛季","version_start_time":"2026-12-23","is_newest_version":"1","herourl":"/js/v4/chess.js","equipurl":"/js/v4/equip.js","traiturl":"/js/v4/trait.js","hexurl":"/js/v4/hex.js"}]`
}

const changesChessV3 = `{"data":{"11550":{"id":"11550","name":"安妮","skillDesc":"造成300点伤害","price":"4","picture":"https://game.gtimg.cn/images/annie.png"}}}`

const changesChessV4 = `{"data":{"11550":{"id":"11550","name":"安妮","skillDesc":"造成300点伤害","price":"4","picture":"https://game.gtimg.cn/images/annie.png"},` +
	`"11551":{"id":"11551","name":"乙","skillDesc":"新英雄","price":"5","picture":"https://game.gtimg.cn/images/yi.png"}}}`

const changesHexV3 = `{"data":{"20629":{"id":"20629","name":"旧海克斯","desc":"旧效果"}}}`

const changesEmptyRows = `{"data":{}}`

func changesNewsBody() string {
	return `{"status":0,"data":{"total":2,"items":[` +
		`{"iDocID":"9001","sTitle":"《金铲铲之战》19.19.4 版本更新公告","sIdxTime":"2026-12-23 10:00:00"},` +
		`{"iDocID":"9002","sTitle":"《金铲铲之战》19.19.3 版本更新公告","sIdxTime":"2026-12-16 10:00:00"}]}}`
}

func changesNewsLooseBody() string {
	return `{"status":0,"data":{"total":1,"items":[` +
		`{"iDocID":"9100","sTitle":"版本活动公告","sIdxTime":"2026-12-20 10:00:00"}]}}`
}

func changesDetailBody() string {
	return `{"status":0,"data":[{"sTitle":"《金铲铲之战》19.19.4 版本更新公告","sIdxTime":"2026-12-23 10:00:00","sContent":` +
		`"<p>【棱彩音乐盛典·调整】</p><p>——英雄调整</p><p>安妮</p><p>护盾值：325 ⇒ 300</p>` +
		`<p>——装备调整</p><p>蓝霸符</p><p>法术加成：10 ⇒ 20</p>` +
		`<p>——羁绊调整</p><p>爵士乐</p><p>伤害：50 ⇒ 60</p>` +
		`<p>——强化符文调整</p><p>测试符文</p><p>生命值：100 ⇒ 120</p>` +
		`<p>——卡牌新增</p><p>纹章之书II</p><p>3-5阶段你所有的资源会被转化。</p>"}]}`
}

func changesRoutes() map[string]stubReply {
	routes := officialRoutes()
	routes[changesBasicURL] = stubReply{body: officialBasicConfigBody()}
	routes[changesVersionURL] = stubReply{body: changesVersionBody()}
	for key, reply := range map[string]stubReply{
		changesJSBase + "/v3/chess.js": {body: changesChessV3},
		changesJSBase + "/v4/chess.js": {body: changesChessV4},
		changesJSBase + "/v3/equip.js": {body: changesEmptyRows},
		changesJSBase + "/v4/equip.js": {body: changesEmptyRows},
		changesJSBase + "/v3/trait.js": {body: changesEmptyRows},
		changesJSBase + "/v4/trait.js": {body: changesEmptyRows},
		changesJSBase + "/v3/hex.js":   {body: changesHexV3},
		changesJSBase + "/v4/hex.js":   {body: changesEmptyRows},
		changesNewsURL + "*":           {body: changesNewsBody()},
		changesDetailURL + "*":         {body: changesDetailBody()},
	} {
		routes[key] = reply
	}
	return routes
}

func useChangesNetwork(t *testing.T, routes map[string]stubReply) {
	t.Helper()
	basic, version, base := data.BasicConfigURL, data.VersionConfigURL, data.GtimgJSBase
	news, detail := data.NewsListURL, data.NewsDetailURL
	data.BasicConfigURL = changesBasicURL
	data.VersionConfigURL = changesVersionURL
	data.GtimgJSBase = changesFixtureSite
	data.NewsListURL = changesNewsURL
	data.NewsDetailURL = changesDetailURL
	data.SetStorage(&officialTestKV{data: map[string]string{}})
	data.ResetOfficialSeasonCache()
	useNetwork(t, routes)
	t.Cleanup(func() {
		data.BasicConfigURL = basic
		data.VersionConfigURL = version
		data.GtimgJSBase = base
		data.NewsListURL = news
		data.NewsDetailURL = detail
		data.SetStorage(&officialTestKV{data: map[string]string{}})
		data.ResetOfficialSeasonCache()
	})
}

func TestChangesPageGroupsAndFilters(t *testing.T) {
	useChangesNetwork(t, changesRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		ChangesPage(a)
	})
	waitText(t, tester, "19.19.3 → 19.19.4 · 7 条")
	waitText(t, tester, "英雄")
	waitText(t, tester, "装备")
	waitText(t, tester, "羁绊")
	waitText(t, tester, "海克斯")
	waitText(t, tester, "机制")
	waitText(t, tester, "安妮")
	waitText(t, tester, "蓝霸符")
	waitText(t, tester, "爵士乐")
	waitText(t, tester, "测试符文")
	waitText(t, tester, "旧海克斯")
	waitText(t, tester, "纹章之书II")
	waitText(t, tester, "乙")
	waitText(t, tester, "护盾值：325 ⇒ 300")
	if err := tester.Click("筛选类别"); err != nil {
		t.Fatalf("category select: %v", err)
	}
	waitText(t, tester, "英雄类别")
	if err := tester.Click("英雄类别"); err != nil {
		t.Fatalf("pick category: %v", err)
	}
	waitText(t, tester, "19.19.3 → 19.19.4 · 2 条")
	waitGone(t, tester, "蓝霸符")
	if err := tester.Click("筛选类别"); err != nil {
		t.Fatalf("category select again: %v", err)
	}
	waitText(t, tester, "全部类别")
	if err := tester.Click("全部类别"); err != nil {
		t.Fatalf("pick all category: %v", err)
	}
	waitText(t, tester, "19.19.3 → 19.19.4 · 7 条")
	if err := tester.Click("筛选增强或削弱"); err != nil {
		t.Fatalf("only select: %v", err)
	}
	waitText(t, tester, "仅削弱")
	if err := tester.Click("仅削弱"); err != nil {
		t.Fatalf("pick nerf: %v", err)
	}
	waitText(t, tester, "19.19.3 → 19.19.4 · 1 条")
	waitText(t, tester, "安妮")
	waitGone(t, tester, "蓝霸符")
	if err := tester.Click("筛选增强或削弱"); err != nil {
		t.Fatalf("only select again: %v", err)
	}
	waitText(t, tester, "全部变化")
	if err := tester.Click("全部变化"); err != nil {
		t.Fatalf("pick all only: %v", err)
	}
	waitText(t, tester, "19.19.3 → 19.19.4 · 7 条")
	if err := tester.Focus("搜索版本变动"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	tester.Type("纹章")
	waitText(t, tester, "19.19.3 → 19.19.4 · 1 条")
	waitGone(t, tester, "安妮")
	tester.Type("不存在的")
	waitText(t, tester, "没有匹配的变更")
	waitText(t, tester, "换一个关键词，或清空筛选条件。")
	if err := tester.Click("清除筛选"); err != nil {
		t.Fatalf("clear filters: %v", err)
	}
	waitText(t, tester, "19.19.3 → 19.19.4 · 7 条")
	if err := tester.Click("查看安妮的变动"); err != nil {
		t.Fatalf("open change detail: %v", err)
	}
	waitText(t, tester, "英雄 · 19.19.3 → 19.19.4")
	waitText(t, tester, "护盾值：325 ⇒ 300")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
}

func TestChangesPageMechanicArt(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "assets", "mechanic-crest-book.png"))
	if err != nil {
		t.Skipf("asset missing: %v", err)
	}
	SetMechanicArtAssets(map[string][]byte{"assets/mechanic-crest-book.png": raw})
	t.Cleanup(func() { SetMechanicArtAssets(nil) })
	useChangesNetwork(t, changesRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		ChangesPage(a)
	})
	waitText(t, tester, "19.19.3 → 19.19.4 · 7 条")
	waitText(t, tester, "纹章之书II")
	if err := tester.Click("筛选类别"); err != nil {
		t.Fatalf("category select: %v", err)
	}
	waitText(t, tester, "机制类别")
	if err := tester.Click("机制类别"); err != nil {
		t.Fatalf("pick mechanic category: %v", err)
	}
	waitText(t, tester, "19.19.3 → 19.19.4 · 1 条")
	waitText(t, tester, "纹章之书II")
	if err := tester.Click("查看纹章之书II的变动"); err != nil {
		t.Fatalf("open mechanic detail: %v", err)
	}
	waitText(t, tester, "机制 · 19.19.3 → 19.19.4")
	waitText(t, tester, "3-5阶段你所有的资源会被转化。")
	if err := tester.Click("关闭"); err != nil {
		t.Fatalf("close detail: %v", err)
	}
	waitGone(t, tester, "机制 · 19.19.3 → 19.19.4")
}

func TestChangesPageFailureThenRetry(t *testing.T) {
	routes := changesRoutes()
	routes[changesVersionURL] = stubReply{status: 404, body: "missing"}
	useChangesNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		ChangesPage(a)
	})
	waitText(t, tester, "版本变动加载失败")
	waitText(t, tester, "请检查网络连接后重试。")
	routes[changesVersionURL] = stubReply{body: changesVersionBody()}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry: %v", err)
	}
	waitText(t, tester, "19.19.3 → 19.19.4 · 7 条")
	waitText(t, tester, "安妮")
}

func TestChangesPageWithoutAnnouncement(t *testing.T) {
	routes := changesRoutes()
	routes[changesNewsURL+"*"] = stubReply{body: changesNewsLooseBody()}
	useChangesNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		ChangesPage(a)
	})
	waitText(t, tester, "19.19.3 → 19.19.4 · 2 条")
	waitText(t, tester, "解析提示")
	waitText(t, tester, "未找到当前版本对应的官方更新公告，仅比较官方版本数据")
	waitText(t, tester, "乙")
	waitText(t, tester, "旧海克斯")
	waitGone(t, tester, "安妮")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
}

func TestChangesPageMechanicLogoFallback(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "assets", "jcc-logo.png"))
	if err != nil {
		t.Skipf("asset missing: %v", err)
	}
	SetMechanicArtAssets(map[string][]byte{changesLogoAsset: raw})
	t.Cleanup(func() { SetMechanicArtAssets(nil) })
	useChangesNetwork(t, changesRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		ChangesPage(a)
	})
	waitText(t, tester, "19.19.3 → 19.19.4 · 7 条")
	waitText(t, tester, "纹章之书II")
	if err := tester.Click("筛选类别"); err != nil {
		t.Fatalf("category select: %v", err)
	}
	waitText(t, tester, "机制类别")
	if err := tester.Click("机制类别"); err != nil {
		t.Fatalf("pick mechanic category: %v", err)
	}
	waitText(t, tester, "19.19.3 → 19.19.4 · 1 条")
	if err := tester.Click("查看纹章之书II的变动"); err != nil {
		t.Fatalf("open mechanic detail: %v", err)
	}
	waitText(t, tester, "机制 · 19.19.3 → 19.19.4")
}
