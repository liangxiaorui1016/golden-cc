package pages

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/app"
	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

type aiModelStub struct {
	reply  string
	status int
	bodies []string
}

func (s *aiModelStub) server(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		s.bodies = append(s.bodies, string(raw))
		if r.URL.Path != "/v1/chat/completions" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		status := s.status
		if status == 0 {
			status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(s.reply))
	}))
	t.Cleanup(server.Close)
	return server
}

func (s *aiModelStub) config(baseURL string) data.AiConfig {
	return data.AiConfig{BaseURL: baseURL + "/v1", APIKey: "sk-test-key", Model: "deepseek-chat"}
}

func aiSkillRoutes() map[string]stubReply {
	routes := fixtureRoutes()
	for key, value := range officialRoutes() {
		routes[key] = value
	}
	return routes
}

func openAiSkill(t *testing.T, kv *testAiKV, skillID string, cfg *data.AiConfig) (*ui.Tester, *app.App) {
	t.Helper()
	useLaneFNetwork(t, aiSkillRoutes())
	t.Cleanup(data.ResetCompTrendCache)
	a := aiTestApp(kv)
	if cfg != nil {
		if err := a.Ai().SetAiConfig(*cfg); err != nil {
			t.Fatalf("准备模型配置失败：%v", err)
		}
	}
	a.OpenAiSkill(skillID)
	tester := pageTester(t, func() {
		AiSkillPage(a)
	})
	return tester, a
}

func aiSkillOf(t *testing.T, id string) data.AiSkill {
	t.Helper()
	skill, ok := app.AiSkillByID(id)
	if !ok {
		t.Fatalf("缺少技能 %q", id)
	}
	return skill
}

func aiClearField(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	if err := tester.Focus(label); err != nil {
		t.Fatalf("聚焦 %q 失败：%v", label, err)
	}
	for i := 0; i < 24; i++ {
		tester.Key(0, ui.KeyBackspace)
	}
	for i := 0; i < 24; i++ {
		tester.Key(0, ui.KeyDelete)
	}
}

func aiTypeInto(t *testing.T, tester *ui.Tester, label string, text string) {
	t.Helper()
	aiClearField(t, tester, label)
	tester.Type(text)
	tester.Advance(16 * time.Millisecond)
}

func TestAiSkillPromptSaveAndReset(t *testing.T) {
	kv := newTestAiKV()
	skill := aiSkillOf(t, "equip-plan")
	tester, a := openAiSkill(t, kv, "equip-plan", nil)
	waitText(t, tester, "装备分配")
	waitText(t, tester, "提示词")
	waitText(t, tester, skill.Prompt)
	if tester.HasText("可以临时修改，也可以保存成自己的版本。") {
		t.Errorf("提示词面板不该再写说明")
	}
	if err := tester.Click("保存提示词"); err != nil {
		t.Fatalf("点保存提示词：%v", err)
	}
	waitText(t, tester, "已保存提示词")
	if got := a.Ai().SkillState("equip-plan").Prompt; got != "" {
		t.Fatalf("没改动时不该保存成自定义：%q", got)
	}
	aiTypeInto(t, tester, "技能提示词", "只讲主C装备")
	if err := tester.Click("保存提示词"); err != nil {
		t.Fatalf("点保存提示词：%v", err)
	}
	tester.Advance(32 * time.Millisecond)
	state := a.Ai().SkillState("equip-plan")
	if !strings.Contains(state.Prompt, "只讲主C装备") {
		t.Fatalf("自定义提示词没保存：%q", state.Prompt)
	}
	if err := tester.Click("恢复默认"); err != nil {
		t.Fatalf("点恢复默认：%v", err)
	}
	waitText(t, tester, "已恢复默认提示词")
	tester.Advance(32 * time.Millisecond)
	if got := a.Ai().SkillState("equip-plan").Prompt; got != "" {
		t.Fatalf("恢复默认后不该留自定义提示词：%q", got)
	}
	waitText(t, tester, skill.Prompt)
}

func TestAiSkillNeedsConfigHintAndGoesToSettings(t *testing.T) {
	kv := newTestAiKV()
	tester, a := openAiSkill(t, kv, "meta-comps", nil)
	waitText(t, tester, "版本强势阵容")
	waitText(t, tester, app.AiNoConfigMessage)
	waitText(t, tester, "暂无分析结果")
	for _, gone := range []string{
		"分析输入",
		"这个技能不需要额外输入，直接用当前版本数据全部分析。",
	} {
		if tester.HasText(gone) {
			t.Errorf("不需要输入的技能不该再显示 %q", gone)
		}
	}
	if err := tester.Click("立即分析"); err != nil {
		t.Fatalf("点立即分析：%v", err)
	}
	tester.Advance(96 * time.Millisecond)
	if len(a.Ai().SkillState("meta-comps").Results) != 0 {
		t.Fatalf("未配置模型不该产生结果")
	}
	if err := tester.Click("去设置"); err != nil {
		t.Fatalf("点去设置：%v", err)
	}
	if got := a.Current().Name; got != app.NavSettings {
		t.Fatalf("路由 = %v，want %v", got, app.NavSettings)
	}
	if tester.HasText("sk-") {
		t.Errorf("不该显示任何密钥")
	}
}

func TestAiSkillRunShowsResultAndHistory(t *testing.T) {
	kv := newTestAiKV()
	stub := &aiModelStub{reply: `{"choices":[{"message":{"content":"主C 娑娜先做蓝霸符。\n副C 盖伦补狂徒。"}}]}`}
	server := stub.server(t)
	cfg := stub.config(server.URL)
	tester, a := openAiSkill(t, kv, "equip-plan", &cfg)
	waitText(t, tester, "装备分配")
	waitText(t, tester, "琴女17")
	if err := tester.Click("立即分析"); err != nil {
		t.Fatalf("点立即分析：%v", err)
	}
	waitText(t, tester, "主C 娑娜先做蓝霸符。")
	tester.Advance(64 * time.Millisecond)
	state := a.Ai().SkillState("equip-plan")
	if len(state.Results) != 1 {
		t.Fatalf("结果条数应为 1，实际 %d", len(state.Results))
	}
	result := state.Results[0]
	if result.Model != "deepseek-chat" || !strings.Contains(result.Text, "副C 盖伦补狂徒。") {
		t.Fatalf("结果内容不符：%+v", result)
	}
	if state.LastRunDate == "" {
		t.Fatalf("应记录最后运行日期")
	}
	if len(stub.bodies) != 1 {
		t.Fatalf("应只请求一次模型，实际 %d", len(stub.bodies))
	}
	if !strings.Contains(stub.bodies[0], "以下是当前数据") || !strings.Contains(stub.bodies[0], "琴女17") {
		t.Fatalf("请求没带上数据上下文：%s", stub.bodies[0])
	}
	if strings.Contains(stub.bodies[0], "sk-test-key") {
		t.Fatalf("请求体不该带 API Key")
	}
	if err := tester.Click("立即分析"); err != nil {
		t.Fatalf("再点一次立即分析：%v", err)
	}
	waitText(t, tester, "历史记录 1")
	tester.Advance(96 * time.Millisecond)
	if got := len(a.Ai().SkillState("equip-plan").Results); got != 2 {
		t.Fatalf("第二次分析后应有 2 条结果，实际 %d", got)
	}
	if word := hasAnyText(tester, bannedWords()); word != "" {
		t.Errorf("出现禁用词 %q", word)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(stub.bodies[0]), &parsed); err != nil {
		t.Fatalf("请求体不是合法 JSON：%v", err)
	}
	if parsed["stream"] != false {
		t.Errorf("应以非流式请求：%v", parsed["stream"])
	}
}

func TestAiSkillRunFailureShowsError(t *testing.T) {
	kv := newTestAiKV()
	stub := &aiModelStub{status: http.StatusInternalServerError, reply: `{"error":"boom"}`}
	server := stub.server(t)
	cfg := stub.config(server.URL)
	tester, a := openAiSkill(t, kv, "review", &cfg)
	waitText(t, tester, "对局复盘")
	if err := tester.Click("立即分析"); err != nil {
		t.Fatalf("点立即分析：%v", err)
	}
	waitText(t, tester, "模型接口返回 500")
	state := a.Ai().SkillState("review")
	if len(state.Results) != 1 || !state.Results[0].Failed() {
		t.Fatalf("失败结果应记录下来：%+v", state.Results)
	}
}

func TestAiSkillCompDropdownDefaultsToStrongest(t *testing.T) {
	kv := newTestAiKV()
	tester, a := openAiSkill(t, kv, "pacing", nil)
	waitText(t, tester, "过渡与节奏")
	waitText(t, tester, "选择分析阵容")
	waitText(t, tester, "琴女17")
	for i := 0; i < 10; i++ {
		tester.Advance(32 * time.Millisecond)
	}
	state := a.Ai().SkillState("pacing")
	if state.CompName != "琴女17" {
		t.Fatalf("默认应选最强阵容，实际 %q", state.CompName)
	}
	if state.CompID != "150" {
		t.Fatalf("应记住阵容 id，实际 %q", state.CompID)
	}
}

func TestAiSkillHandInputSavedAndUsed(t *testing.T) {
	kv := newTestAiKV()
	stub := &aiModelStub{reply: `{"choices":[{"message":{"content":"推荐琴女17。"}}]}`}
	server := stub.server(t)
	cfg := stub.config(server.URL)
	tester, a := openAiSkill(t, kv, "reverse-comp", &cfg)
	waitText(t, tester, "手牌反查")
	waitText(t, tester, "我的英雄和装备")
	aiTypeInto(t, tester, "我的手牌", "娑娜、盖伦")
	for i := 0; i < 10; i++ {
		tester.Advance(32 * time.Millisecond)
	}
	if got := a.Ai().SkillState("reverse-comp").Input; got != "娑娜、盖伦" {
		t.Fatalf("手牌应保存进状态，实际 %q", got)
	}
	if err := tester.Click("立即分析"); err != nil {
		t.Fatalf("点立即分析：%v", err)
	}
	waitText(t, tester, "推荐琴女17。")
	tester.Advance(64 * time.Millisecond)
	if len(stub.bodies) != 1 || !strings.Contains(stub.bodies[0], "我的手牌") || !strings.Contains(stub.bodies[0], "娑娜、盖伦") {
		t.Fatalf("请求没带上手牌：%v", stub.bodies)
	}
}

func TestAiSkillScheduleToggleAndTime(t *testing.T) {
	kv := newTestAiKV()
	tester, a := openAiSkill(t, kv, "hex-plan", nil)
	waitText(t, tester, "定时分析")
	waitText(t, tester, "今日未分析")
	if tester.HasText("时间格式 24 小时制，例如 08:00。") {
		t.Errorf("定时分析不该再写时间格式说明")
	}
	if err := tester.Click("每天定时分析"); err != nil {
		t.Fatalf("点定时开关：%v", err)
	}
	for i := 0; i < 10; i++ {
		tester.Advance(32 * time.Millisecond)
	}
	state := a.Ai().SkillState("hex-plan")
	if !state.ScheduleOn {
		t.Fatalf("定时开关应打开")
	}
	if state.ScheduleTime != app.DefaultScheduleTime {
		t.Fatalf("默认时间应为 %q，实际 %q", app.DefaultScheduleTime, state.ScheduleTime)
	}
	aiTypeInto(t, tester, "定时时间", "07:30")
	for i := 0; i < 10; i++ {
		tester.Advance(32 * time.Millisecond)
	}
	if got := a.Ai().SkillState("hex-plan").ScheduleTime; got != "07:30" {
		t.Fatalf("定时时间应为 07:30，实际 %q", got)
	}
	if err := tester.Click("每天定时分析"); err != nil {
		t.Fatalf("再点定时开关：%v", err)
	}
	for i := 0; i < 10; i++ {
		tester.Advance(32 * time.Millisecond)
	}
	if a.Ai().SkillState("hex-plan").ScheduleOn {
		t.Fatalf("定时开关应关闭")
	}
}

func TestAiSkillTodayStatusAfterRun(t *testing.T) {
	kv := newTestAiKV()
	stub := &aiModelStub{reply: `{"choices":[{"message":{"content":"结论"}}]}`}
	server := stub.server(t)
	cfg := stub.config(server.URL)
	tester, _ := openAiSkill(t, kv, "meta-comps", &cfg)
	waitText(t, tester, "今日未分析")
	if err := tester.Click("立即分析"); err != nil {
		t.Fatalf("点立即分析：%v", err)
	}
	waitText(t, tester, "结论")
	for i := 0; i < 10; i++ {
		tester.Advance(32 * time.Millisecond)
	}
	waitText(t, tester, "今日已分析")
}

func TestAiSkillMissingRoute(t *testing.T) {
	kv := newTestAiKV()
	tester, a := openAiSkill(t, kv, "nope", nil)
	waitText(t, tester, "没有找到这个技能")
	if tester.HasText("回到 AI Skills 重新选一个。") {
		t.Errorf("找不到技能时不该再写引导句")
	}
	if err := tester.Click("返回 AI Skills"); err != nil {
		t.Fatalf("点返回：%v", err)
	}
	if got := a.Current().Name; got != app.NavAiSkills {
		t.Fatalf("路由 = %v，want %v", got, app.NavAiSkills)
	}
}

func TestAiSkillBackButton(t *testing.T) {
	kv := newTestAiKV()
	tester, a := openAiSkill(t, kv, "meta-comps", nil)
	waitText(t, tester, "版本强势阵容")
	if err := tester.Click("返回 AI Skills"); err != nil {
		t.Fatalf("点返回 AI Skills：%v", err)
	}
	if got := a.Current().Name; got != app.NavAiSkills {
		t.Fatalf("路由 = %v，want %v", got, app.NavAiSkills)
	}
}
