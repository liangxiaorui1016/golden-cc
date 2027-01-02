package pages

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

type overlayPageKV struct {
	mu   sync.Mutex
	data map[string]string
}

func newOverlayPageKV() *overlayPageKV {
	return &overlayPageKV{data: map[string]string{}}
}

func (k *overlayPageKV) Get(key string, value any) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, ok := k.data[key]
	if !ok {
		return false
	}
	if err := json.Unmarshal([]byte(raw), value); err != nil {
		return false
	}
	return true
}

func (k *overlayPageKV) Set(key string, value any) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	k.data[key] = string(raw)
	return nil
}

func overlayPageRoutes() map[string]stubReply {
	routes := fixtureRoutes()
	for key, value := range officialRoutes() {
		routes[key] = value
	}
	return routes
}

func openOverlayPage(t *testing.T) (*ui.Tester, *app.App, *app.OverlayState) {
	t.Helper()
	useLaneFNetwork(t, overlayPageRoutes())
	state := app.UseOverlay(newOverlayPageKV())
	app.UseFavorites(newFavoritePageKV())
	a := app.New()
	tester := pageTester(t, func() {
		Overlay(a)
	})
	waitText(t, tester, "对局悬浮窗")
	waitText(t, tester, "第 3 套 未定级阵")
	return tester, a, state
}

func overlayBox(t *testing.T, tester *ui.Tester, label string) ui.Rect {
	t.Helper()
	box, ok := tester.Find(label)
	if !ok {
		t.Fatalf("missing box %q", label)
	}
	return box
}

func TestOverlayPageControlsThreeLayers(t *testing.T) {
	tester, _, _ := openOverlayPage(t)
	texts := tester.Texts()
	for _, want := range []string{
		"悬浮窗", "对局悬浮窗", "开启悬浮窗", "样式", "阵容来源", "切换阵容",
		"紧凑条", "完整面板", "强势阵容", "我的收藏", "上一套", "下一套",
		"显示/隐藏", "下一套", "第 1 / 共 3 套",
	} {
		if !tester.HasText(want) {
			t.Errorf("控制条缺少文案 %q（现有 %v）", want, texts)
		}
	}
	for _, cap := range []string{"Ctrl", "Shift", "O", "I"} {
		if !tester.HasText(cap) {
			t.Errorf("快捷键键帽缺少 %q", cap)
		}
	}
	headline := overlayBox(t, tester, "对局悬浮窗")
	options := overlayBox(t, tester, "紧凑条")
	hotkeys := overlayBox(t, tester, "显示/隐藏")
	card := overlayBox(t, tester, "第 1 套 琴女17")
	if options.Y < headline.Y+headline.H-1 {
		t.Errorf("选项行 %v 挤到了主操作行 %v", options.Y, headline.Y+headline.H)
	}
	if hotkeys.Y < options.Y+options.H-1 {
		t.Errorf("快捷键行 %v 挤到了选项行 %v", hotkeys.Y, options.Y+options.H)
	}
	if card.Y < hotkeys.Y+hotkeys.H-1 {
		t.Errorf("卡片网格 %v 挤到了控制条 %v", card.Y, hotkeys.Y+hotkeys.H)
	}
	if card.W < overlayCardMinWidth-1 {
		t.Errorf("卡片宽度 %v 小于 %d", card.W, overlayCardMinWidth)
	}
	waitText(t, tester, "琴女17")
	waitText(t, tester, "6护卫")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
}

func TestOverlayPageSwitchStyleAndSource(t *testing.T) {
	tester, _, state := openOverlayPage(t)
	if err := tester.Click("下一套阵容"); err != nil {
		t.Fatalf("下一套：%v", err)
	}
	waitText(t, tester, "第 2 / 共 3 套")
	if state.Index().Peek() != 1 {
		t.Errorf("index = %d, want 1", state.Index().Peek())
	}
	if err := tester.Click("上一套阵容"); err != nil {
		t.Fatalf("上一套：%v", err)
	}
	waitText(t, tester, "第 1 / 共 3 套")
	if err := tester.Click("第 3 套 未定级阵"); err != nil {
		t.Fatalf("点卡片：%v", err)
	}
	waitText(t, tester, "第 3 / 共 3 套")
	if state.Index().Peek() != 2 {
		t.Errorf("index = %d, want 2", state.Index().Peek())
	}
	if err := tester.Click("完整面板"); err != nil {
		t.Fatalf("切样式：%v", err)
	}
	waitFor(t, tester, func() bool { return state.Style().Peek() == app.OverlayStylePanel })
	if state.Width() != app.OverlayPanelWidth {
		t.Errorf("panel width = %d", state.Width())
	}
	tester.Advance(700 * time.Millisecond)
	if err := tester.Click("我的收藏"); err != nil {
		t.Fatalf("切来源：%v", err)
	}
	waitText(t, tester, "还没有收藏阵容")
	waitGone(t, tester, "琴女17")
	if state.Source().Peek() != app.OverlaySourceFavorites {
		t.Errorf("source = %q", state.Source().Peek())
	}
	if state.Count().Peek() != 0 {
		t.Errorf("count = %d, want 0", state.Count().Peek())
	}
	tester.Advance(700 * time.Millisecond)
	if err := tester.Click("强势阵容"); err != nil {
		t.Fatalf("切回强势：%v", err)
	}
	waitText(t, tester, "琴女17")
	waitText(t, tester, "第 1 / 共 3 套")
}

func TestOverlayPageCardStats(t *testing.T) {
	tester, _, _ := openOverlayPage(t)
	waitText(t, tester, "均排")
	waitText(t, tester, "前四")
	waitText(t, tester, "登顶")
	waitText(t, tester, "登场")
	waitText(t, tester, "3.70")
	waitText(t, tester, "60.7%")
	waitText(t, tester, "42.3%")
	waitText(t, tester, "0.26/8")
	if err := tester.Click("悬浮窗开关"); err != nil {
		t.Fatalf("点开关：%v", err)
	}
	waitText(t, tester, "悬浮窗不可用")
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
}

func TestOverlayPageHidesShortSamples(t *testing.T) {
	data.ResetCompTrendCache()
	t.Cleanup(data.ResetCompTrendCache)
	routes := overlayPageRoutes()
	routes[rankURL()] = stubReply{body: datajBody(`[` + fixtureCompNine + `,` + fixtureCompTen + `]`)}
	useLaneFNetwork(t, routes)
	app.UseOverlay(newOverlayPageKV())
	app.UseFavorites(newFavoritePageKV())
	a := app.New()
	tester := pageTester(t, func() {
		Overlay(a)
	})
	waitText(t, tester, "对局悬浮窗")
	waitText(t, tester, "第 1 / 共 1 套")
	waitText(t, tester, "十场阵容")
	waitGone(t, tester, "九场阵容")
}

func TestOverlayPageFavoritesCards(t *testing.T) {
	useLaneFNetwork(t, overlayPageRoutes())
	state := app.UseOverlay(newOverlayPageKV())
	store := app.UseFavorites(newFavoritePageKV())
	store.AddComp(app.FavoriteComp{CompID: "150", GameVersion: fixtureVersion, Name: "琴女17"})
	state.SetSource(app.OverlaySourceFavorites)
	a := app.New()
	tester := pageTester(t, func() {
		Overlay(a)
	})
	waitText(t, tester, "第 1 套 琴女17")
	waitText(t, tester, "第 1 / 共 1 套")
	if err := tester.Click("下一套阵容"); err != nil {
		t.Fatalf("单套不该能切：%v", err)
	}
	waitText(t, tester, "第 1 / 共 1 套")
}

func TestOverlayPageKeepsSelectionOnStop(t *testing.T) {
	tester, _, state := openOverlayPage(t)
	if err := tester.Click("下一套阵容"); err != nil {
		t.Fatalf("下一套：%v", err)
	}
	waitText(t, tester, "第 2 / 共 3 套")
	state.Stop()
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("关闭悬浮窗后选中 %d / %q，期望 1 / 126", state.Index().Peek(), state.SelectedID())
	}
	waitText(t, tester, "第 2 / 共 3 套")
	if err := tester.Click("开启悬浮窗"); err != nil {
		t.Fatalf("开启悬浮窗：%v", err)
	}
	waitText(t, tester, "第 2 / 共 3 套")
}

func TestOverlayPageKeepsCompAcrossFavoriteRefresh(t *testing.T) {
	useLaneFNetwork(t, overlayPageRoutes())
	state := app.UseOverlay(newOverlayPageKV())
	store := app.UseFavorites(newFavoritePageKV())
	store.AddComp(app.FavoriteComp{CompID: "150", GameVersion: fixtureVersion, Name: "琴女17"})
	store.AddComp(app.FavoriteComp{CompID: "126", GameVersion: fixtureVersion, Name: "6护卫"})
	state.SetSource(app.OverlaySourceFavorites)
	a := app.New()
	tester := pageTester(t, func() {
		Overlay(a)
	})
	waitText(t, tester, "第 1 套 6护卫")
	waitText(t, tester, "第 2 套 琴女17")
	waitText(t, tester, "第 1 / 共 2 套")
	if err := tester.Click("第 2 套 琴女17"); err != nil {
		t.Fatalf("点卡片：%v", err)
	}
	waitText(t, tester, "第 2 / 共 2 套")
	store.AddComp(app.FavoriteComp{CompID: "777", GameVersion: fixtureVersion, Name: "未定级阵"})
	waitText(t, tester, "第 3 / 共 3 套")
	if state.Index().Peek() != 2 || state.SelectedID() != "150" {
		t.Fatalf("收藏新增后选中 %d / %q，期望 2 / 150", state.Index().Peek(), state.SelectedID())
	}
	store.RemoveComp("150")
	waitText(t, tester, "第 2 / 共 2 套")
	if state.Index().Peek() != 1 || state.SelectedID() != "126" {
		t.Fatalf("收藏消失后选中 %d / %q，期望 1 / 126", state.Index().Peek(), state.SelectedID())
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
}

func waitFor(t *testing.T, tester *ui.Tester, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if done() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("条件没在 5 秒内成立")
		}
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
}
