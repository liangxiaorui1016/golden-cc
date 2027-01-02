package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data"
)

type fakeAiKV struct {
	mu     sync.Mutex
	items  map[string]string
	setErr error
}

func newFakeAiKV() *fakeAiKV {
	return &fakeAiKV{items: map[string]string{}}
}

func (k *fakeAiKV) Get(key string) (string, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	value, ok := k.items[key]
	return value, ok
}

func (k *fakeAiKV) Set(key, value string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.setErr != nil {
		return k.setErr
	}
	k.items[key] = value
	return nil
}

type aiStubTransport struct {
	routes map[string]string
}

func (t *aiStubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := t.routes[req.URL.String()]
	status := http.StatusOK
	if !ok {
		status = http.StatusNotFound
		body = "not found"
	}
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Request:    req,
	}, nil
}

func useAiStub(t *testing.T, routes map[string]string) {
	t.Helper()
	previous := data.HTTPClient
	data.HTTPClient = &http.Client{Transport: &aiStubTransport{routes: routes}}
	t.Cleanup(func() { data.HTTPClient = previous })
}

func TestAiStoreConfigRoundTrip(t *testing.T) {
	kv := newFakeAiKV()
	store := NewAiStore(kv)
	if _, ok := store.AiConfig(); ok {
		t.Fatalf("空存储不该有配置")
	}
	cfg := data.AiConfig{BaseURL: " https://api.openai.com/v1 ", APIKey: " sk-test ", Model: " deepseek-chat "}
	if err := store.SetAiConfig(cfg); err != nil {
		t.Fatalf("保存配置失败：%v", err)
	}
	raw, ok := kv.Get(AiConfigKey)
	if !ok || raw == "" {
		t.Fatalf("配置应写在 %q", AiConfigKey)
	}
	got, ready := store.AiConfig()
	if !ready {
		t.Fatalf("配置应已就绪")
	}
	if got.BaseURL != "https://api.openai.com/v1" || got.APIKey != "sk-test" || got.Model != "deepseek-chat" {
		t.Fatalf("配置读回不符：%+v", got)
	}
	if !strings.Contains(raw, `"model":"deepseek-chat"`) {
		t.Fatalf("配置应以 JSON 存储：%q", raw)
	}
}

func TestAiStoreConfigIncomplete(t *testing.T) {
	store := NewAiStore(newFakeAiKV())
	if err := store.SetAiConfig(data.AiConfig{BaseURL: "https://api.openai.com/v1", Model: "deepseek-chat"}); err != nil {
		t.Fatalf("保存半份配置失败：%v", err)
	}
	if _, ok := store.AiConfig(); ok {
		t.Fatalf("缺 API Key 不该视为已配置")
	}
}

func TestAiStoreConfigBrokenJSON(t *testing.T) {
	kv := newFakeAiKV()
	_ = kv.Set(AiConfigKey, "不是 JSON")
	store := NewAiStore(kv)
	if _, ok := store.AiConfig(); ok {
		t.Fatalf("坏 JSON 不该视为已配置")
	}
}

func TestAiStoreSkillStateRoundTrip(t *testing.T) {
	kv := newFakeAiKV()
	store := NewAiStore(kv)
	empty := store.SkillState("pacing")
	if empty.ScheduleTime != DefaultScheduleTime {
		t.Fatalf("默认定时时间应为 %q，实际 %q", DefaultScheduleTime, empty.ScheduleTime)
	}
	if empty.Results == nil || len(empty.Results) != 0 {
		t.Fatalf("默认结果应为空切片：%+v", empty.Results)
	}
	state := AiSkillState{
		Prompt:       "自定义提示词",
		ScheduleOn:   true,
		ScheduleTime: "07:30",
		CompName:     "琴女17",
		CompID:       "150",
		Input:        "娑娜、盖伦",
		Results:      []AiRunResult{{At: "2027-01-02 07:30", Model: "m", Text: "结论", Summary: "结论"}},
	}
	if err := store.SaveSkillState("equip-plan", state); err != nil {
		t.Fatalf("保存技能状态失败：%v", err)
	}
	if _, ok := kv.Get(AiSkillKeyPrefix + "equip-plan"); !ok {
		t.Fatalf("技能状态应写在 %q", AiSkillKeyPrefix+"equip-plan")
	}
	got := store.SkillState("equip-plan")
	if got.Prompt != state.Prompt || !got.ScheduleOn || got.ScheduleTime != "07:30" || got.CompName != "琴女17" || got.CompID != "150" || got.Input != "娑娜、盖伦" {
		t.Fatalf("技能状态读回不符：%+v", got)
	}
	if len(got.Results) != 1 || got.Results[0].Text != "结论" {
		t.Fatalf("结果读回不符：%+v", got.Results)
	}
}

func TestAiStoreSkillStateNormalizesTime(t *testing.T) {
	store := NewAiStore(newFakeAiKV())
	if err := store.SaveSkillState("review", AiSkillState{ScheduleTime: "25:99"}); err != nil {
		t.Fatalf("保存技能状态失败：%v", err)
	}
	if got := store.SkillState("review").ScheduleTime; got != DefaultScheduleTime {
		t.Fatalf("非法时间应回落到默认，实际 %q", got)
	}
}

func TestAiStoreRecordResultKeepsFive(t *testing.T) {
	store := NewAiStore(newFakeAiKV())
	for i := 0; i < 7; i++ {
		at := "2027-01-0" + string(rune('2'+i)) + " 08:00"
		store.RecordResult("review", AiRunResult{At: at, Text: "结果" + at, Summary: "结果" + at})
	}
	state := store.SkillState("review")
	if len(state.Results) != AiResultLimit {
		t.Fatalf("结果应只留 %d 条，实际 %d", AiResultLimit, len(state.Results))
	}
	if state.Results[0].At != "2027-01-08 08:00" {
		t.Fatalf("新的结果应排在最前：%+v", state.Results[0])
	}
	if state.Results[4].At != "2027-01-04 08:00" {
		t.Fatalf("最旧的结果应为第 5 条：%+v", state.Results[4])
	}
	if state.LastRunDate != "2027-01-08" {
		t.Fatalf("最后运行日期错误：%q", state.LastRunDate)
	}
}

func TestAiStoreRecordResultKeepsOtherFields(t *testing.T) {
	store := NewAiStore(newFakeAiKV())
	_ = store.SaveSkillState("equip-plan", AiSkillState{
		Prompt:       "自定义",
		ScheduleOn:   true,
		ScheduleTime: "09:15",
		CompName:     "琴女17",
	})
	store.RecordResult("equip-plan", AiRunResult{At: "2027-01-02 09:15", Text: "结论", Summary: "结论"})
	state := store.SkillState("equip-plan")
	if state.Prompt != "自定义" || !state.ScheduleOn || state.ScheduleTime != "09:15" || state.CompName != "琴女17" {
		t.Fatalf("记录结果不应丢弃已有字段：%+v", state)
	}
	if state.LastRunDate != "2027-01-02" {
		t.Fatalf("最后运行日期错误：%q", state.LastRunDate)
	}
}

func TestAiValidScheduleTime(t *testing.T) {
	cases := map[string]bool{
		"08:00":  true,
		"23:59":  true,
		" 07:30": true,
		"24:00":  false,
		"8:00":   false,
		"08:60":  false,
		"":       false,
		"abc":    false,
	}
	for text, want := range cases {
		if got := AiValidScheduleTime(text); got != want {
			t.Errorf("AiValidScheduleTime(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestDueSkills(t *testing.T) {
	now := time.Date(2027, 1, 2, 8, 0, 0, 0, time.Local)
	today := "2027-01-02"
	cases := []struct {
		name  string
		state AiSkillState
		want  bool
	}{
		{"到点未跑", AiSkillState{ScheduleOn: true, ScheduleTime: "08:00"}, true},
		{"早于定时", AiSkillState{ScheduleOn: true, ScheduleTime: "08:01"}, false},
		{"已过定时", AiSkillState{ScheduleOn: true, ScheduleTime: "07:00"}, true},
		{"今天已跑", AiSkillState{ScheduleOn: true, ScheduleTime: "07:00", LastRunDate: today}, false},
		{"昨天跑的", AiSkillState{ScheduleOn: true, ScheduleTime: "07:00", LastRunDate: "2027-01-01"}, true},
		{"开关关闭", AiSkillState{ScheduleOn: false, ScheduleTime: "07:00"}, false},
		{"时间留空用默认", AiSkillState{ScheduleOn: true}, true},
		{"时间非法用默认", AiSkillState{ScheduleOn: true, ScheduleTime: "99:99"}, true},
		{"开关关闭且已过点", AiSkillState{ScheduleOn: false, ScheduleTime: "00:01", LastRunDate: "2026-12-31"}, false},
	}
	for _, item := range cases {
		got := DueSkills(now, map[string]AiSkillState{"pacing": item.state})
		if (len(got) == 1) != item.want {
			t.Errorf("%s：到期判定错误，得到 %v", item.name, got)
		}
	}
	states := map[string]AiSkillState{
		"meta-comps":   {ScheduleOn: true, ScheduleTime: "08:00"},
		"equip-plan":   {ScheduleOn: true, ScheduleTime: "08:00", LastRunDate: today},
		"hex-plan":     {ScheduleOn: false, ScheduleTime: "08:00"},
		"reverse-comp": {ScheduleOn: true, ScheduleTime: "08:00"},
	}
	due := DueSkills(now, states)
	if want := []string{"meta-comps", "reverse-comp"}; !reflect.DeepEqual(due, want) {
		t.Fatalf("到期技能应为 %v，实际 %v", want, due)
	}
	if got := DueSkills(now, map[string]AiSkillState{}); len(got) != 0 {
		t.Fatalf("没有技能时不该有到期项：%v", got)
	}
}

func TestAiSkillByIDAndInput(t *testing.T) {
	skill, ok := AiSkillByID("equip-plan")
	if !ok || skill.Name != "装备分配" {
		t.Fatalf("技能查找错误：%+v", skill)
	}
	if _, ok := AiSkillByID("nope"); ok {
		t.Fatalf("未知技能不该找到")
	}
	state := AiSkillState{CompID: "150", CompName: "琴女17", Input: "娑娜、盖伦"}
	comp := AiSkillInput(skill, state)
	if comp.SkillID != "equip-plan" || comp.CompID != "150" || comp.CompName != "琴女17" || comp.HandText != "" {
		t.Fatalf("装备分配输入错误：%+v", comp)
	}
	reverse, _ := AiSkillByID("reverse-comp")
	hand := AiSkillInput(reverse, state)
	if hand.HandText != "娑娜、盖伦" || hand.ReviewText != "" {
		t.Fatalf("手牌反查输入错误：%+v", hand)
	}
	review, _ := AiSkillByID("review")
	entry := AiSkillInput(review, state)
	if entry.ReviewText != "娑娜、盖伦" || entry.HandText != "" {
		t.Fatalf("对局复盘输入错误：%+v", entry)
	}
	meta, _ := AiSkillByID("meta-comps")
	plain := AiSkillInput(meta, state)
	if plain.CompName != "" || plain.HandText != "" || plain.ReviewText != "" {
		t.Fatalf("版本强势阵容不该带输入：%+v", plain)
	}
}

func TestAiResultSummary(t *testing.T) {
	text := "\n\n  第一行结论  \n第二行\n"
	if got := AiResultSummary(text); got != "第一行结论" {
		t.Fatalf("摘要错误：%q", got)
	}
	long := strings.Repeat("字", aiSummaryRunes+10)
	got := AiResultSummary(long)
	if len([]rune(got)) != aiSummaryRunes+1 {
		t.Fatalf("长摘要应截断：%d", len([]rune(got)))
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("截断应加省略号：%q", got)
	}
	if got := AiResultSummary("   \n  "); got != "" {
		t.Fatalf("空文本摘要应为空：%q", got)
	}
}

func TestRunAiSkillWithoutConfig(t *testing.T) {
	useAiStub(t, map[string]string{})
	store := NewAiStore(newFakeAiKV())
	skill, _ := AiSkillByID("meta-comps")
	result := RunAiSkill(context.Background(), store, skill, data.AiInput{}, "")
	if !result.Failed() {
		t.Fatalf("未配置模型应当报错：%+v", result)
	}
	if result.Err != AiNoConfigMessage {
		t.Fatalf("错误文案应为 %q，实际 %q", AiNoConfigMessage, result.Err)
	}
	if len(store.SkillState("meta-comps").Results) != 0 {
		t.Fatalf("未配置时不该写结果")
	}
}

func TestRunAiSkillWritesResult(t *testing.T) {
	useAiStub(t, map[string]string{})
	capture := &aiChatCapture{reply: `{"choices":[{"message":{"content":"第一行结论\n细节"}}]}`}
	server := capture.server(t)
	kv := newFakeAiKV()
	store := NewAiStore(kv)
	if err := store.SetAiConfig(data.AiConfig{BaseURL: server.URL + "/v1", APIKey: "sk-test", Model: "deepseek-chat"}); err != nil {
		t.Fatalf("保存配置失败：%v", err)
	}
	skill, _ := AiSkillByID("review")
	result := RunAiSkill(context.Background(), store, skill, data.AiInput{SkillID: "review", ReviewText: "1-娑娜95"}, "自定义提示词")
	if result.Failed() {
		t.Fatalf("分析失败：%v", result.Err)
	}
	if result.Model != "deepseek-chat" || result.Text != "第一行结论\n细节" || result.Summary != "第一行结论" {
		t.Fatalf("结果字段不符：%+v", result)
	}
	state := store.SkillState("review")
	if len(state.Results) != 1 || state.Results[0].Text != result.Text {
		t.Fatalf("结果没写进状态：%+v", state.Results)
	}
	if state.LastRunDate == "" {
		t.Fatalf("应记录最后运行日期")
	}
	prompt := capture.body.Messages[len(capture.body.Messages)-1].Content
	if !strings.HasPrefix(prompt, "自定义提示词") {
		t.Fatalf("用户消息应以提示词开头：%q", prompt)
	}
	if !strings.Contains(prompt, "以下是当前数据") {
		t.Fatalf("用户消息应带数据说明：%q", prompt)
	}
	if capture.body.Messages[0].Role != "system" || !strings.Contains(capture.body.Messages[0].Content, "金铲铲") {
		t.Fatalf("系统提示不符：%+v", capture.body.Messages[0])
	}
	raw, _ := kv.Get(AiSkillKeyPrefix + "review")
	if strings.Contains(raw, "sk-test") {
		t.Fatalf("API Key 不该写进技能状态")
	}
}

func TestRunAiSkillRecordsFailure(t *testing.T) {
	useAiStub(t, map[string]string{})
	capture := &aiChatCapture{status: http.StatusBadGateway, reply: "上游挂了"}
	server := capture.server(t)
	store := NewAiStore(newFakeAiKV())
	_ = store.SetAiConfig(data.AiConfig{BaseURL: server.URL, APIKey: "sk-test", Model: "deepseek-chat"})
	skill, _ := AiSkillByID("pacing")
	result := RunAiSkill(context.Background(), store, skill, data.AiInput{SkillID: "pacing"}, "")
	if !result.Failed() {
		t.Fatalf("模型报错应写进结果：%+v", result)
	}
	if !strings.Contains(result.Err, "502") {
		t.Fatalf("错误信息应含状态码：%q", result.Err)
	}
	state := store.SkillState("pacing")
	if len(state.Results) != 1 || !state.Results[0].Failed() {
		t.Fatalf("失败结果应保留在历史里：%+v", state.Results)
	}
	if state.LastRunDate == "" {
		t.Fatalf("失败也要记录日期，避免每 30 秒重试")
	}
}

func TestRunAiSkillEmptyPromptUsesDefault(t *testing.T) {
	useAiStub(t, map[string]string{})
	capture := &aiChatCapture{reply: `{"choices":[{"message":{"content":"结论"}}]}`}
	server := capture.server(t)
	store := NewAiStore(newFakeAiKV())
	_ = store.SetAiConfig(data.AiConfig{BaseURL: server.URL, APIKey: "sk-test", Model: "deepseek-chat"})
	skill, _ := AiSkillByID("meta-comps")
	result := RunAiSkill(context.Background(), store, skill, data.AiInput{}, "  ")
	if result.Failed() {
		t.Fatalf("分析失败：%v", result.Err)
	}
	if result.Prompt != skill.Prompt {
		t.Fatalf("空提示词应回落到默认：%q", result.Prompt)
	}
	raw, _ := json.Marshal(result)
	if strings.Contains(string(raw), "sk-test") {
		t.Fatalf("结果里不该有 API Key：%s", raw)
	}
}

func TestAiScheduleTickSkipsRunning(t *testing.T) {
	useAiStub(t, map[string]string{})
	store := NewAiStore(newFakeAiKV())
	if !store.begin("pacing") {
		t.Fatalf("第一次应能占用")
	}
	if store.begin("pacing") {
		t.Fatalf("正在跑时应跳过")
	}
	store.end("pacing")
	if !store.begin("pacing") {
		t.Fatalf("跑完后应能再次占用")
	}
	store.end("pacing")
}

func TestAiStoreNotifyWithoutHost(t *testing.T) {
	store := NewAiStore(newFakeAiKV())
	store.notify()
	if got := store.Version().Peek(); got != 0 {
		t.Fatalf("没有宿主时不该改版本号：%d", got)
	}
	posted := 0
	store.mu.Lock()
	store.post = func(fn func()) {
		posted++
		fn()
	}
	store.mu.Unlock()
	store.notify()
	if posted != 1 {
		t.Fatalf("应把版本号改动交给宿主线程：%d", posted)
	}
	if got := store.Version().Peek(); got != 1 {
		t.Fatalf("版本号应加一：%d", got)
	}
}

type aiTestChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type aiTestChatBody struct {
	Model    string              `json:"model"`
	Messages []aiTestChatMessage `json:"messages"`
	Stream   bool                `json:"stream"`
}

type aiChatCapture struct {
	mu     sync.Mutex
	body   aiTestChatBody
	status int
	reply  string
}

func (c *aiChatCapture) server(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var parsed aiTestChatBody
		_ = json.Unmarshal(raw, &parsed)
		c.mu.Lock()
		c.body = parsed
		status := c.status
		reply := c.reply
		c.mu.Unlock()
		if status == 0 {
			status = http.StatusOK
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(server.Close)
	return server
}
