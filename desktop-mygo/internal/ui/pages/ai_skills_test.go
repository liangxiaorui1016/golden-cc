package pages

import (
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

type testAiKV struct {
	mu    sync.Mutex
	items map[string]string
}

func newTestAiKV() *testAiKV {
	return &testAiKV{items: map[string]string{}}
}

func (k *testAiKV) Get(key string) (string, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	value, ok := k.items[key]
	return value, ok
}

func (k *testAiKV) Set(key, value string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.items[key] = value
	return nil
}

func aiTestApp(kv *testAiKV) *app.App {
	a := app.New()
	a.SetAiStore(app.NewAiStore(kv))
	return a
}

func waitSeasonLoaded(t *testing.T, tester *ui.Tester) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for data.HydrateOfficialSeason() == nil {
		if time.Now().After(deadline) {
			t.Fatalf("赛季数据没加载完")
		}
		tester.Advance(16 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	for i := 0; i < 6; i++ {
		tester.Advance(16 * time.Millisecond)
	}
}

func aiSkillsTester(t *testing.T) (*ui.Tester, *app.App) {
	t.Helper()
	useLaneFNetwork(t, equipQuickRoutes())
	t.Cleanup(data.ResetCompTrendCache)
	a := aiTestApp(newTestAiKV())
	tester := pageTester(t, func() {
		AiSkills(a)
	})
	waitText(t, tester, "AI Skills")
	waitSeasonLoaded(t, tester)
	return tester, a
}

func TestAiSkillsCardsOpenSkillPage(t *testing.T) {
	tester, a := aiSkillsTester(t)
	for _, gone := range []string{
		"点开卡片，用 AI 直接分析；也可以设成每天定时分析。",
		"AI 分析在设置页配置模型后可用。",
		"去设置",
	} {
		if tester.HasText(gone) {
			t.Errorf("技能列表页不该再写 %q", gone)
		}
	}
	for _, name := range []string{"版本强势阵容", "装备分配", "海克斯选择", "过渡与节奏", "手牌反查", "对局复盘"} {
		waitText(t, tester, name)
	}
	waitText(t, tester, "主C / 副C / 前排装备优先级")
	if err := tester.Click("进入装备分配技能页"); err != nil {
		t.Fatalf("点技能卡片：%v", err)
	}
	if got := a.Current(); got.Name != app.NavAiSkill || got.SkillID != "equip-plan" {
		t.Fatalf("路由 = %+v，want skill equip-plan", got)
	}
	if got := a.ActiveNav(); got != "ai-skills" {
		t.Errorf("侧栏高亮应留在 ai-skills，实际 %q", got)
	}
	if tester.HasText("已复制提示词") {
		t.Errorf("不该再复制提示词")
	}
	if err := tester.Click("进入手牌反查技能页"); err != nil {
		t.Fatalf("点另一张卡片：%v", err)
	}
	if got := a.Current().SkillID; got != "reverse-comp" {
		t.Fatalf("技能 id = %q，want reverse-comp", got)
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
}

func TestAiSkillsHoverPreview(t *testing.T) {
	tester, a := aiSkillsTester(t)
	if err := tester.Hover("进入版本强势阵容技能页"); err != nil {
		t.Fatalf("悬停技能卡片：%v", err)
	}
	tester.Frame()
	tester.Advance(300 * time.Millisecond)
	waitText(t, tester, "核心英雄、主C装备、成型人口")
	if tester.HasText("点击卡片进入技能页") {
		t.Errorf("悬停卡不该再写点击说明")
	}
	tester.MoveTo(ui.Point{X: 2, Y: 2})
	tester.Frame()
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("进入装备分配技能页"); err != nil {
		t.Fatalf("点技能卡片：%v", err)
	}
	if got := a.Current(); got.Name != app.NavAiSkill || got.SkillID != "equip-plan" {
		t.Fatalf("路由 = %+v，want skill equip-plan", got)
	}
}

func aiSkillsHoverPanel(t *testing.T, tester *ui.Tester, skill data.AiSkill) (ui.Rect, ui.Rect) {
	t.Helper()
	if err := tester.Hover(aiSkillCardLabel(skill)); err != nil {
		t.Fatalf("悬停 %s 技能卡片：%v", skill.Name, err)
	}
	tester.Frame()
	tester.Advance(400 * time.Millisecond)
	if !tester.HasText(skill.Prompt) {
		t.Fatalf("%s 悬停卡没显示提示词", skill.Name)
	}
	anchor, ok := tester.Find(aiSkillCardLabel(skill))
	if !ok {
		t.Fatalf("找不到 %s 技能卡片", skill.Name)
	}
	panel, ok := tester.Find(skill.Name)
	if !ok {
		t.Fatalf("找不到 %s 悬停卡", skill.Name)
	}
	tester.MoveTo(ui.Point{X: 2, Y: 2})
	tester.Frame()
	tester.Advance(400 * time.Millisecond)
	return anchor, panel
}

func TestAiSkillsHoverPanelOpensBesideCard(t *testing.T) {
	const windowWidth = 1280
	tester, _ := aiSkillsTester(t)
	if len(data.AiSkills) < 3 {
		t.Fatalf("技能不足三张：%d", len(data.AiSkills))
	}
	for _, index := range []int{0, 1} {
		anchor, panel := aiSkillsHoverPanel(t, tester, data.AiSkills[index])
		if panel.W < aiSkillsHoverW {
			t.Fatalf("第 %d 张卡悬停卡宽 = %v，want %v", index+1, panel.W, aiSkillsHoverW)
		}
		if panel.X < anchor.X+anchor.W {
			t.Fatalf("第 %d 张卡悬停卡应在卡片右侧：卡片 %+v，悬停卡 %+v", index+1, anchor, panel)
		}
		if panel.X+panel.W > windowWidth {
			t.Fatalf("第 %d 张卡悬停卡越出窗口右缘：悬停卡 %+v", index+1, panel)
		}
	}
	anchor, panel := aiSkillsHoverPanel(t, tester, data.AiSkills[2])
	if panel.X+panel.W > anchor.X {
		t.Fatalf("第 3 张卡悬停卡应翻到卡片左侧：卡片 %+v，悬停卡 %+v", anchor, panel)
	}
	if panel.X < 0 || panel.X+panel.W > windowWidth {
		t.Fatalf("第 3 张卡悬停卡越出窗口：悬停卡 %+v", panel)
	}
}

func TestAiSkillsHoverPanelFitsNarrowWindow(t *testing.T) {
	const windowWidth = 816
	tester, _ := aiSkillsTester(t)
	tester.Resize(windowWidth, 820)
	for _, index := range []int{0, 1} {
		anchor, panel := aiSkillsHoverPanel(t, tester, data.AiSkills[index])
		if panel.X < 0 || panel.X+panel.W > windowWidth {
			t.Fatalf("最小窗口下第 %d 张卡悬停卡越出窗口：卡片 %+v，悬停卡 %+v", index+1, anchor, panel)
		}
		if panel.X < anchor.X+anchor.W && panel.X+panel.W > anchor.X {
			t.Fatalf("最小窗口下第 %d 张卡悬停卡压住了卡片：卡片 %+v，悬停卡 %+v", index+1, anchor, panel)
		}
	}
}

func TestAiSkillsCardShowsScheduleAndLastRun(t *testing.T) {
	useLaneFNetwork(t, equipQuickRoutes())
	kv := newTestAiKV()
	a := aiTestApp(kv)
	store := a.Ai()
	if err := store.SaveSkillState("pacing", app.AiSkillState{
		ScheduleOn:   true,
		ScheduleTime: "07:30",
		Results: []app.AiRunResult{{
			At:      "2027-01-02 08:00",
			Model:   "deepseek-chat",
			Text:    "先稳血量",
			Summary: "先稳血量",
		}},
	}); err != nil {
		t.Fatalf("准备技能状态失败：%v", err)
	}
	tester := pageTester(t, func() {
		AiSkills(a)
	})
	waitText(t, tester, "AI Skills")
	waitSeasonLoaded(t, tester)
	waitText(t, tester, "每天 07:30 · 上次分析 01-02 08:00")
}
