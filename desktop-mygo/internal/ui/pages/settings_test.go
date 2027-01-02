package pages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

func settleSegments(tester interface{ Advance(time.Duration) }) {
	for i := 0; i < 10; i++ {
		tester.Advance(50 * time.Millisecond)
	}
}

func settingsTypeInto(t *testing.T, tester *ui.Tester, label string, text string) {
	t.Helper()
	if err := tester.Click(label); err != nil {
		t.Fatalf("点字段 %q：%v", label, err)
	}
	tester.Advance(16 * time.Millisecond)
	tester.Type(text)
	tester.Advance(16 * time.Millisecond)
}

func TestSettingsPageSwitchesAppearance(t *testing.T) {
	a := app.New()
	start := a.Dark().Peek()
	tester := pageTester(t, func() {
		Settings(a)
	})
	waitText(t, tester, "设置")
	waitText(t, tester, "外观")
	waitText(t, tester, "浅色")
	waitText(t, tester, "深色")
	if tester.HasText("立即生效并记在本机。") {
		t.Errorf("外观面板不该再写说明")
	}
	if err := tester.Click("深色"); err != nil {
		t.Fatalf("pick dark: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if !a.Dark().Peek() {
		t.Errorf("dark = %v, want true", a.Dark().Peek())
	}
	settleSegments(tester)
	if err := tester.Click("浅色"); err != nil {
		t.Fatalf("pick light: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if a.Dark().Peek() {
		t.Errorf("dark = %v, want false", a.Dark().Peek())
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("banned word %q shown", word)
	}
	a.Dark().Set(start)
}

func TestSettingsPageSwitchesPlatform(t *testing.T) {
	a := app.New()
	t.Cleanup(func() { _ = preferences.Delete("view.platform") })
	tester := pageTester(t, func() {
		Settings(a)
	})
	waitText(t, tester, "平台")
	waitText(t, tester, "金铲铲之战")
	waitText(t, tester, "云顶之弈")
	if a.Platform().Peek() != app.PlatformJcc {
		t.Fatalf("platform = %q, want %q", a.Platform().Peek(), app.PlatformJcc)
	}
	if err := tester.Click("云顶之弈"); err != nil {
		t.Fatalf("pick tft: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if a.Platform().Peek() != app.PlatformTft {
		t.Fatalf("platform = %q, want %q", a.Platform().Peek(), app.PlatformTft)
	}
	var saved string
	if !preferences.Get("view.platform", &saved) || saved != "tft" {
		t.Fatalf("preference = %q, want tft", saved)
	}
	settleSegments(tester)
	if err := tester.Click("金铲铲之战"); err != nil {
		t.Fatalf("pick jcc: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if a.Platform().Peek() != app.PlatformJcc {
		t.Fatalf("platform = %q, want %q", a.Platform().Peek(), app.PlatformJcc)
	}
	if !preferences.Get("view.platform", &saved) || saved != "jcc" {
		t.Fatalf("preference = %q, want jcc", saved)
	}
}

func TestSettingsPageFollowsAppearance(t *testing.T) {
	a := app.New()
	a.Dark().Set(true)
	tester := pageTester(t, func() {
		Settings(a)
	})
	waitText(t, tester, "外观")
	if err := tester.Click("浅色"); err != nil {
		t.Fatalf("pick light: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if a.Dark().Peek() {
		t.Fatalf("dark stayed true")
	}
	settleSegments(tester)
	if err := tester.Click("深色"); err != nil {
		t.Fatalf("pick dark: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if !a.Dark().Peek() {
		t.Errorf("dark = %v, want true", a.Dark().Peek())
	}
	a.Dark().Set(false)
}

func TestSettingsSavesAiModelConfig(t *testing.T) {
	kv := newTestAiKV()
	a := aiTestApp(kv)
	tester := pageTester(t, func() {
		Settings(a)
	})
	waitText(t, tester, "AI 模型")
	waitText(t, tester, "未配置")
	waitText(t, tester, "接口地址")
	waitText(t, tester, "API Key")
	waitText(t, tester, "模型")
	for _, gone := range []string{
		"AI Skills 的立即分析与每天定时分析都用这里的模型。",
		"（OpenAI 兼容）",
		"（只存在本机）",
	} {
		if tester.HasText(gone) {
			t.Errorf("AI 模型面板不该再写 %q", gone)
		}
	}
	settingsTypeInto(t, tester, "接口地址", "https://api.openai.com/v1")
	settingsTypeInto(t, tester, "API Key", "sk-test-key")
	settingsTypeInto(t, tester, "模型", "deepseek-chat")
	if err := tester.Click("保存"); err != nil {
		t.Fatalf("点保存：%v", err)
	}
	waitText(t, tester, "已保存")
	waitText(t, tester, "已配置")
	cfg, ok := a.Ai().AiConfig()
	if !ok {
		t.Fatalf("配置没保存成功")
	}
	if cfg.BaseURL != "https://api.openai.com/v1" || cfg.APIKey != "sk-test-key" || cfg.Model != "deepseek-chat" {
		t.Fatalf("配置内容不符：%+v", cfg)
	}
	if tester.HasText("sk-test-key") {
		t.Errorf("API Key 不该明文显示")
	}
	if raw, _ := kv.Get(app.AiConfigKey); !strings.Contains(raw, "deepseek-chat") {
		t.Errorf("配置应写进 %q，实际 %q", app.AiConfigKey, raw)
	}
}

func settingsAiStub(t *testing.T, status int, reply string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("not found"))
			return
		}
		if r.Header.Get("Authorization") != "Bearer sk-test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("bad key"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(server.Close)
	return server
}

func settingsAiType(t *testing.T, tester *ui.Tester, baseURL string) {
	t.Helper()
	waitText(t, tester, "AI 模型")
	settingsTypeInto(t, tester, "接口地址", baseURL+"/v1")
	settingsTypeInto(t, tester, "API Key", "sk-test-key")
	settingsTypeInto(t, tester, "模型", "deepseek-chat")
}

func TestSettingsTestsAiModelConnection(t *testing.T) {
	server := settingsAiStub(t, http.StatusOK, `{"object":"list","data":[{"id":"deepseek-chat"}]}`)
	a := aiTestApp(newTestAiKV())
	tester := pageTester(t, func() {
		Settings(a)
	})
	settingsAiType(t, tester, server.URL)
	if err := tester.Click("测试"); err != nil {
		t.Fatalf("点测试：%v", err)
	}
	waitText(t, tester, "连接成功")
	waitGone(t, tester, "测试中…")
	if _, ok := a.Ai().AiConfig(); ok {
		t.Errorf("测试不该把配置保存下来")
	}
	if tester.HasText("sk-test-key") {
		t.Errorf("API Key 不该明文显示")
	}
}

func TestSettingsReportsAiModelTestFailure(t *testing.T) {
	server := settingsAiStub(t, http.StatusInternalServerError, strings.Repeat("服务炸了", 100))
	a := aiTestApp(newTestAiKV())
	tester := pageTester(t, func() {
		Settings(a)
	})
	settingsAiType(t, tester, server.URL)
	if err := tester.Click("测试"); err != nil {
		t.Fatalf("点测试：%v", err)
	}
	waitText(t, tester, "连接失败")
	waitText(t, tester, "接口返回 500")
	waitGone(t, tester, "测试中…")
}

func TestSettingsReportsAiModelTestMissingInput(t *testing.T) {
	a := aiTestApp(newTestAiKV())
	tester := pageTester(t, func() {
		Settings(a)
	})
	waitText(t, tester, "AI 模型")
	if err := tester.Click("测试"); err != nil {
		t.Fatalf("点测试：%v", err)
	}
	waitText(t, tester, "连接失败：请先填写接口地址、API Key 和模型")
	waitGone(t, tester, "测试中…")
}

func TestSettingsShowsSavedAiConfig(t *testing.T) {
	kv := newTestAiKV()
	a := aiTestApp(kv)
	if err := a.Ai().SetAiConfig(data.AiConfig{BaseURL: "https://api.openai.com/v1", APIKey: "sk-test-key", Model: "deepseek-chat"}); err != nil {
		t.Fatalf("准备配置失败：%v", err)
	}
	tester := pageTester(t, func() {
		Settings(a)
	})
	waitText(t, tester, "AI 模型")
	waitText(t, tester, "已配置")
	waitText(t, tester, "deepseek-chat")
	if tester.HasText("sk-test-key") {
		t.Errorf("API Key 不该明文显示")
	}
}
