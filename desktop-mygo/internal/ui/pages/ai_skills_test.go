package pages

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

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
	a := app.New()
	tester := pageTester(t, func() {
		AiSkills(a)
	})
	waitText(t, tester, "AI Skills")
	waitSeasonLoaded(t, tester)
	return tester, a
}

func TestAiSkillsCardsAndCopy(t *testing.T) {
	tester, _ := aiSkillsTester(t)
	waitText(t, tester, "点一下卡片，把提示词复制给 AI。")
	waitText(t, tester, "先在 MCP 页接入数据，再复制提示词发送。")
	for _, name := range []string{"版本强势阵容", "装备分配", "海克斯选择", "过渡与节奏", "手牌反查", "对局复盘"} {
		waitText(t, tester, name)
	}
	waitText(t, tester, "主C / 副C / 前排装备优先级")
	if err := tester.Click("复制版本强势阵容提示词"); err != nil {
		t.Fatalf("点技能卡片：%v", err)
	}
	waitText(t, tester, "已复制提示词")
	if got := tester.Clipboard(); got != data.AiSkills[0].Prompt {
		t.Errorf("剪贴板内容不符：%q", got)
	}
	if err := tester.Click("复制海克斯选择提示词"); err != nil {
		t.Fatalf("点另一张卡片：%v", err)
	}
	waitText(t, tester, "已复制提示词")
	if got := tester.Clipboard(); got != data.AiSkills[2].Prompt {
		t.Errorf("剪贴板内容不符：%q", got)
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
}

func TestAiSkillsHoverPreviewAndMcpShortcut(t *testing.T) {
	tester, a := aiSkillsTester(t)
	if err := tester.Hover("复制版本强势阵容提示词"); err != nil {
		t.Fatalf("悬停技能卡片：%v", err)
	}
	tester.Frame()
	tester.Advance(300 * time.Millisecond)
	waitText(t, tester, "点击卡片复制提示词")
	waitText(t, tester, "核心英雄、主C装备、成型人口")
	if err := tester.Click("去 MCP"); err != nil {
		t.Fatalf("点去 MCP：%v", err)
	}
	if current := a.Current(); current.Name != app.NavAiMcp {
		t.Errorf("路由 = %+v", current)
	}
}

func TestAiSkillsCopyFailureToast(t *testing.T) {
	tester, _ := aiSkillsTester(t)
	tester.FailClipboard(errors.New("clipboard refused"))
	if err := tester.Click("复制对局复盘提示词"); err != nil {
		t.Fatalf("点技能卡片：%v", err)
	}
	waitText(t, tester, "复制失败，请手动选择提示词")
	if got := tester.Clipboard(); got == data.AiSkills[5].Prompt {
		t.Errorf("失败时不该写进剪贴板")
	}
}
