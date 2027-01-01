package pages

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func aiMcpTester(t *testing.T) *ui.Tester {
	t.Helper()
	useLaneFNetwork(t, equipQuickRoutes())
	a := app.New()
	tester := pageTester(t, func() {
		AiMcp(a)
	})
	waitText(t, tester, "MCP")
	waitSeasonLoaded(t, tester)
	return tester
}

func TestAiMcpGroupsAndCopy(t *testing.T) {
	tester := aiMcpTester(t)
	waitText(t, tester, "jcc 服务 · 16 个工具")
	waitText(t, tester, "jcc MCP")
	waitText(t, tester, "阵容、统计、推荐阵容、公告与资料，一个服务全部接通。")
	for _, name := range []string{"阵容", "统计与检索", "推荐阵容", "公告与资料", "补充排行", "版本变动", "系统"} {
		waitText(t, tester, name)
	}
	waitText(t, tester, "复制配置 → 粘贴到 AI 客户端的 MCP 设置 → 重启会话即可使用。")
	if err := tester.Click("复制配置"); err != nil {
		t.Fatalf("点复制配置：%v", err)
	}
	waitText(t, tester, "已复制 MCP 配置")
	if got := tester.Clipboard(); got != data.DefaultMcpConfig() {
		t.Errorf("剪贴板配置不符：%q", got)
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
}

func TestAiMcpConfigDialog(t *testing.T) {
	previous := data.McpPythonPath
	data.McpPythonPath = "C:\\tools\\golden-cc\\src"
	t.Cleanup(func() { data.McpPythonPath = previous })
	tester := aiMcpTester(t)
	if err := tester.Click("查看配置"); err != nil {
		t.Fatalf("点查看配置：%v", err)
	}
	waitText(t, tester, "MCP 接入配置")
	waitText(t, tester, "把这段配置粘贴到支持 MCP 的 AI 客户端。")
	shown := false
	for _, text := range tester.Texts() {
		if strings.Contains(text, "C:\\\\tools\\\\golden-cc\\\\src") && strings.Contains(text, "jcc_cli.mcp") {
			shown = true
		}
	}
	if !shown {
		t.Errorf("配置框没有用可配置的 PYTHONPATH：%q", tester.Texts())
	}
	if err := tester.Click("关闭"); err != nil {
		t.Fatalf("关闭配置弹窗：%v", err)
	}
	waitGone(t, tester, "MCP 接入配置")
	tester.Advance(200 * time.Millisecond)
	if tester.HasText("把这段配置粘贴到支持 MCP 的 AI 客户端。") {
		t.Errorf("弹窗没有关掉")
	}
}
