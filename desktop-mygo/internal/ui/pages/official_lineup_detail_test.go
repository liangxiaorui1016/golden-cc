package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
)

func TestOfficialLineupDetailStagesAndCopy(t *testing.T) {
	useOfficialNetwork(t, officialRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenOfficial("9001", "推荐阵容")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "爵士拼多多-金克丝")
	waitText(t, tester, "2026-12-28 10:20 · 赞 12")
	waitText(t, tester, "阶段站位")
	waitText(t, tester, "9 级")
	waitText(t, tester, "6 级")
	waitText(t, tester, "当前 9 级 · 2 名英雄")
	if err := tester.Click("6 级"); err != nil {
		t.Fatalf("pick level: %v", err)
	}
	waitText(t, tester, "当前 6 级 · 1 名英雄")
	if err := tester.Click("9 级"); err != nil {
		t.Fatalf("pick level back: %v", err)
	}
	waitText(t, tester, "当前 9 级 · 2 名英雄")
	waitText(t, tester, "海克斯推荐")
	waitText(t, tester, "推荐")
	waitText(t, tester, "可替换")
	waitText(t, tester, "升级咯！")
	waitText(t, tester, "海克斯 10631")
	waitText(t, tester, "阵容码")
	waitText(t, tester, "CODE-A")
	waitText(t, tester, "在游戏内阵容导入处粘贴使用。")
	waitText(t, tester, "运营攻略")
	waitText(t, tester, "前期过渡")
	waitText(t, tester, "运营节奏")
	waitText(t, tester, "站位与对位")
	waitText(t, tester, "海克斯与装备")
	waitText(t, tester, "金克丝站后排，前排顶住。")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	if err := tester.Click("复制阵容码"); err != nil {
		t.Fatalf("copy code: %v", err)
	}
	waitText(t, tester, "已复制阵容码")
	if got := tester.Clipboard(); got != "CODE-A" {
		t.Errorf("clipboard = %q, want CODE-A", got)
	}
}

func TestOfficialLineupDetailCodeSitsUnderStage(t *testing.T) {
	useOfficialNetwork(t, officialRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenOfficial("9001", "推荐阵容")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "当前 9 级 · 2 名英雄")
	waitText(t, tester, "CODE-A")
	tester.Frame()
	stage, ok := tester.Find(officialDetailStage)
	if !ok {
		t.Fatalf("找不到阶段站位面板")
	}
	code, ok := tester.Find(officialDetailCodeHead)
	if !ok {
		t.Fatalf("找不到阵容码面板")
	}
	hexPanel, ok := tester.Find(platformHexLabel() + officialHexTitleTail)
	if !ok {
		t.Fatalf("找不到%s面板", platformHexLabel()+officialHexTitleTail)
	}
	if code.X != stage.X {
		t.Errorf("阵容码应在左栏与阶段站位同列：阶段 %+v，阵容码 %+v", stage, code)
	}
	if code.Y <= stage.Y {
		t.Errorf("阵容码应在阶段站位下方：阶段 %+v，阵容码 %+v", stage, code)
	}
	if hexPanel.X <= code.X || hexPanel.Y >= code.Y {
		t.Errorf("海克斯推荐应在右栏顶部：阶段 %+v，阵容码 %+v，海克斯 %+v", stage, code, hexPanel)
	}
}

func TestOfficialLineupDetailFavoritesToggle(t *testing.T) {
	store := app.UseFavorites(newFavoritePageKV())
	useOfficialNetwork(t, officialRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenOfficial("9001", "推荐阵容")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "阶段站位")
	waitText(t, tester, officialDetailFavAddA11y)
	waitText(t, tester, officialDetailFavAdd)
	if err := tester.Click(officialDetailFavAddA11y); err != nil {
		t.Fatalf("favorite: %v", err)
	}
	waitText(t, tester, officialDetailFavOnA11y)
	waitText(t, tester, officialDetailFavOn)
	if !tester.HasText(officialDetailFavToastOn) {
		t.Errorf("toast %q missing, texts %q", officialDetailFavToastOn, tester.Texts())
	}
	if !store.ContainsOfficial("9001") {
		t.Fatalf("store misses the lineup: %+v", store.List())
	}
	if entry := store.List().Official[0]; entry.Name != "爵士拼多多-金克丝" {
		t.Errorf("entry = %+v", entry)
	}
	if err := tester.Click(officialDetailFavOnA11y); err != nil {
		t.Fatalf("unfavorite: %v", err)
	}
	waitGone(t, tester, officialDetailFavOnA11y)
	waitText(t, tester, officialDetailFavAddA11y)
	waitText(t, tester, officialDetailFavOff)
	if store.ContainsOfficial("9001") {
		t.Errorf("store still holds the lineup")
	}
}

func TestOfficialLineupDetailGuideExpand(t *testing.T) {
	useOfficialNetwork(t, officialRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenOfficial("9001", "爵士拼多多-金克丝")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "运营攻略")
	waitText(t, tester, "展开")
	waitGone(t, tester, "中期再换成金克丝当主C输出。")
	tester.Scroll(ui.Point{X: 640, Y: 500}, 0, -600)
	tester.Advance(120)
	if err := tester.Click("展开"); err != nil {
		t.Fatalf("expand: %v", err)
	}
	waitText(t, tester, "中期再换成金克丝当主C输出。")
	waitText(t, tester, "收起")
}

const officialEmptyStagePayload = `{"time":"2026-12-29 15:27:37","lineup_list":[
 {"id":"9100","author":"官方","rel_time":"2026-12-28 10:20:00","like":"3","mode_type":"1","channel":"11",
  "detail":"{\"line_name\":\"空站位阵容\",\"shareCode\":\"CODE-B\"}"}]}`

func TestOfficialLineupDetailEmptyStageHintMentionsCode(t *testing.T) {
	routes := officialRoutes()
	routes[officialLineupURL] = stubReply{body: officialEmptyStagePayload}
	useOfficialNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenOfficial("9100", "空站位阵容")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, officialDetailNoStage)
	waitText(t, tester, officialNoStageWithCode+"海克斯推荐。")
	waitText(t, tester, officialDetailCodeHead)
	waitText(t, tester, "CODE-B")
	waitText(t, tester, officialDetailCodeHint)
	waitText(t, tester, officialDetailGuide)
	for _, title := range []string{officialDetailEarly, officialDetailTime, officialDetailPlace, "海克斯与装备"} {
		waitText(t, tester, title)
	}
	waitText(t, tester, officialDetailEmptyText)
}

func TestOfficialLineupDetailMissingLineup(t *testing.T) {
	useOfficialNetwork(t, officialRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenOfficial("404", "缺失阵容")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "没有找到这套阵容")
	waitText(t, tester, "它可能已从推荐阵容中移除。")
	if err := tester.Click("返回推荐阵容"); err != nil {
		t.Fatalf("back: %v", err)
	}
	if got := a.Current().Name; got != app.NavOfficial {
		t.Errorf("route = %v, want %v", got, app.NavOfficial)
	}
}

func TestOfficialLineupDetailFailureThenRetry(t *testing.T) {
	routes := officialRoutes()
	routes[officialBasicConfigURL] = stubReply{status: 500, body: "boom"}
	useOfficialNetwork(t, routes)
	a := app.New()
	tester := pageTester(t, func() {
		a.OpenOfficial("9001", "推荐阵容")
		OfficialLineupDetail(a)
	})
	waitText(t, tester, "阵容加载失败")
	routes[officialBasicConfigURL] = stubReply{body: officialBasicConfigBody()}
	if err := tester.Click("重试"); err != nil {
		t.Fatalf("retry: %v", err)
	}
	waitText(t, tester, "阶段站位")
	waitText(t, tester, "爵士拼多多-金克丝")
	if err := tester.Click("返回推荐阵容"); err != nil {
		t.Fatalf("back: %v", err)
	}
	if got := a.Current().Name; got != app.NavOfficial {
		t.Errorf("route = %v, want %v", got, app.NavOfficial)
	}
}
