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
	if err := tester.Click("进入装备分配技能页"); err != nil {
		t.Fatalf("点技能卡片：%v", err)
	}
	if got := a.Current(); got.Name != app.NavAiSkill || got.SkillID != "equip-plan" {
		t.Fatalf("路由 = %+v，want skill equip-plan", got)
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
