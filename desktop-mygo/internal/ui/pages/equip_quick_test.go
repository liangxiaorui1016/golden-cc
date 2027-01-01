package pages

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/ui/components"
)

const equipQuickEquipRows = `{"data":[
 {"id":"1001","name":"暴风之剑","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1002","name":"反曲之弓","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1003","name":"无用大棒","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1004","name":"女神之泪","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1005","name":"锁子甲","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1006","name":"负极斗篷","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1007","name":"巨人腰带","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1008","name":"金铲铲","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1009","name":"拳套","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"1010","name":"金锅锅","picture":"","type":"基础装备","basicDesc":"","desc":""},
 {"id":"2045","name":"锐利之刃","picture":"","type":"成型装备","basicDesc":"","desc":"","synthesis1":"1001","synthesis2":"1001"},
 {"id":"2046","name":"巨人捕手","picture":"","type":"成型装备","basicDesc":"","desc":"","synthesis1":"1001","synthesis2":"1002"},
 {"id":"2009","name":"红霸符","picture":"","type":"成型装备","basicDesc":"","desc":"","synthesis1":"1002","synthesis2":"1002"},
 {"id":"2036","name":"金铲铲冠冕","picture":"","type":"成型装备","basicDesc":"","desc":"","synthesis1":"1008","synthesis2":"1008"},
 {"id":"2050","name":"中娅悖论","picture":"","type":"神器装备","basicDesc":"","desc":""},
 {"id":"3001","name":"英雄复制器","picture":"","type":"-1","basicDesc":"","desc":""}
]}`

const (
	equipQuickMinWidth  = 1024
	equipQuickMinHeight = 680
)

func useLaneFNetwork(t *testing.T, routes map[string]stubReply) {
	t.Helper()
	useOfficialNetwork(t, routes)
	t.Cleanup(func() {
		data.SetStorage(nil)
		data.ResetOfficialSeasonCache()
	})
}

func equipQuickRoutes() map[string]stubReply {
	routes := officialRoutes()
	routes[officialJSBase+"/equip.json"] = stubReply{body: equipQuickEquipRows}
	return routes
}

func openEquipQuick(t *testing.T) (*ui.Tester, *app.App) {
	t.Helper()
	useLaneFNetwork(t, equipQuickRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		EquipQuick(a)
		components.EntityDialog(func() *data.OfficialSeason {
			return data.HydrateOfficialSeason()
		})
	})
	waitText(t, tester, "装备速查")
	waitSeasonLoaded(t, tester)
	waitMatrix(t, tester)
	return tester, a
}

func waitMatrix(t *testing.T, tester *ui.Tester) {
	t.Helper()
	waitText(t, tester, "合成矩阵")
	waitExact(t, tester, "暴风之剑加反曲之弓合成巨人捕手")
}

func waitExact(t *testing.T, tester *ui.Tester, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if tester.HasExactText(want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("text %q missing, texts %q", want, tester.Texts())
		}
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
}

func waitExactGone(t *testing.T, tester *ui.Tester, gone string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if !tester.HasExactText(gone) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("text %q still shown, texts %q", gone, tester.Texts())
		}
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
}

func equipCount(tester *ui.Tester, want string) int {
	total := 0
	for _, text := range tester.Texts() {
		if text == want {
			total++
		}
	}
	return total
}

func equipDismissHover(tester *ui.Tester) {
	tester.MoveTo(ui.Point{X: 2, Y: 2})
	tester.Advance(400 * time.Millisecond)
}

func TestEquipQuickMatrixPickAndResult(t *testing.T) {
	tester, _ := openEquipQuick(t)
	if tester.HasExactText("查看巨人捕手") {
		t.Fatalf("没点格子前不该有成品")
	}
	if err := tester.Click("暴风之剑加反曲之弓合成巨人捕手"); err != nil {
		t.Fatalf("点矩阵格：%v", err)
	}
	waitExact(t, tester, "查看巨人捕手")
	if tester.HasExactText("查看红霸符") {
		t.Errorf("结果区混进了别的成品")
	}
	equipDismissHover(tester)
	if err := tester.Click("反曲之弓加暴风之剑合成巨人捕手"); err != nil {
		t.Fatalf("点对称格：%v", err)
	}
	waitExact(t, tester, "查看巨人捕手")
	equipDismissHover(tester)
	if err := tester.Click("暴风之剑加暴风之剑合成锐利之刃"); err != nil {
		t.Fatalf("点另一个格子：%v", err)
	}
	waitExact(t, tester, "查看锐利之刃")
	waitExactGone(t, tester, "查看巨人捕手")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
}

func TestEquipQuickSameItemSynthesisAndDialog(t *testing.T) {
	tester, _ := openEquipQuick(t)
	if err := tester.Click("反曲之弓加反曲之弓合成红霸符"); err != nil {
		t.Fatalf("点同件合成格：%v", err)
	}
	waitExact(t, tester, "查看红霸符")
	equipDismissHover(tester)
	if err := tester.Click("查看红霸符"); err != nil {
		t.Fatalf("点成品：%v", err)
	}
	waitText(t, tester, "合成路径")
	waitText(t, tester, "成型装备")
	if err := tester.Click("关闭"); err != nil {
		t.Fatalf("关闭详情：%v", err)
	}
	waitGone(t, tester, "合成路径")
	equipDismissHover(tester)
	if err := tester.Click("金铲铲加金铲铲合成金铲铲冠冕"); err != nil {
		t.Fatalf("点金铲铲同件格：%v", err)
	}
	waitExact(t, tester, "查看金铲铲冠冕")
}

func TestEquipQuickHoverShowsResultName(t *testing.T) {
	tester, _ := openEquipQuick(t)
	before := equipCount(tester, "金铲铲冠冕")
	if err := tester.Hover("金铲铲加金铲铲合成金铲铲冠冕"); err != nil {
		t.Fatalf("悬停成品格：%v", err)
	}
	tester.Frame()
	tester.Advance(200 * time.Millisecond)
	after := equipCount(tester, "金铲铲冠冕")
	if after <= before {
		t.Errorf("悬停没有多显示成品名：before=%d after=%d", before, after)
	}
}

func TestEquipQuickTabsFilterCards(t *testing.T) {
	tester, _ := openEquipQuick(t)
	waitExact(t, tester, "中娅悖论")
	waitExact(t, tester, "英雄复制器")
	if err := tester.Click("神器装备"); err != nil {
		t.Fatalf("切神器装备：%v", err)
	}
	waitExactGone(t, tester, "巨人捕手")
	waitExact(t, tester, "中娅悖论")
	if err := tester.Click("其他"); err != nil {
		t.Fatalf("切其他：%v", err)
	}
	waitExact(t, tester, "英雄复制器")
	waitExactGone(t, tester, "中娅悖论")
	if err := tester.Click("成型装备"); err != nil {
		t.Fatalf("切成型装备：%v", err)
	}
	waitExact(t, tester, "红霸符")
	waitExactGone(t, tester, "英雄复制器")
	if err := tester.Click("基础装备"); err != nil {
		t.Fatalf("切基础装备：%v", err)
	}
	waitExact(t, tester, "金锅锅")
	waitExactGone(t, tester, "红霸符")
	if err := tester.Click("全部"); err != nil {
		t.Fatalf("切全部：%v", err)
	}
	waitExact(t, tester, "中娅悖论")
	waitExact(t, tester, "英雄复制器")
	waitExact(t, tester, "红霸符")
}

func TestEquipQuickSearchCards(t *testing.T) {
	tester, _ := openEquipQuick(t)
	if err := tester.Focus("搜索装备"); err != nil {
		t.Fatalf("聚焦搜索：%v", err)
	}
	tester.Type("霸符")
	waitExactGone(t, tester, "巨人捕手")
	waitExact(t, tester, "红霸符")
	if err := tester.Focus("搜索装备"); err != nil {
		t.Fatalf("再次聚焦搜索：%v", err)
	}
	tester.Type("-不存在的")
	waitText(t, tester, "没有匹配的装备")
	waitExactGone(t, tester, "红霸符")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
}

func TestEquipQuickMinWindowNoOverflow(t *testing.T) {
	tester, _ := openEquipQuick(t)
	tester.Resize(equipQuickMinWidth, equipQuickMinHeight)
	for i := 0; i < 40; i++ {
		tester.Advance(16 * time.Millisecond)
	}
	matrix, matrixOK := tester.Find(components.EquipMatrixLabel)
	bar, barOK := tester.Find(components.EquipResultLabel)
	list, listOK := tester.Find(components.EquipListLabel)
	cards, cardsOK := tester.Find(components.EquipCardListLabel)
	if !matrixOK || !barOK || !listOK || !cardsOK {
		t.Fatalf("布局元素缺失：matrix=%v bar=%v list=%v cards=%v", matrixOK, barOK, listOK, cardsOK)
	}
	if matrix.W > 640 || matrix.W < 300 {
		t.Errorf("矩阵宽度 %v 越界", matrix.W)
	}
	if matrix.X+matrix.W > list.X-8 {
		t.Errorf("矩阵右边缘 %v 挤到了列表 %v", matrix.X+matrix.W, list.X)
	}
	if list.X+list.W > equipQuickMinWidth-20 {
		t.Errorf("列表右边缘 %v 超出最小窗 %d", list.X+list.W, equipQuickMinWidth)
	}
	if list.W < 300 {
		t.Errorf("列表宽度 %v 过窄", list.W)
	}
	if bar.Y+bar.H > equipQuickMinHeight-20 {
		t.Errorf("结果条底部 %v 超出最小窗 %d", bar.Y+bar.H, equipQuickMinHeight)
	}
	if list.Y+list.H > equipQuickMinHeight-20 {
		t.Errorf("列表底部 %v 超出最小窗 %d", list.Y+list.H, equipQuickMinHeight)
	}
	if bar.Y < matrix.Y+matrix.H {
		t.Errorf("结果条 %v 盖住了矩阵底部 %v", bar.Y, matrix.Y+matrix.H)
	}
	if cards.X+cards.W > list.X+list.W+1 {
		t.Errorf("卡片右边缘 %v 溢出列表 %v", cards.X+cards.W, list.X+list.W)
	}
	if _, ok := tester.Find("暴风之剑加反曲之弓合成巨人捕手"); !ok {
		t.Errorf("最小窗下矩阵格子不见了")
	}
}
