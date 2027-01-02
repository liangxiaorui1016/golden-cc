package data

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const aiTestVersion = "19.2d"

const aiTestRank = `{"code":200,"data":[` +
	`{"compId":"150","name":"琴女17","heroes":[{"id":"2631","heroId":"7553","heroName":"娑娜","isCarry":true,"isCore":true,"price":5}],"traits":[{"id":"1","name":"爵士乐"}],"equips":[],"top4Rate":60.7,"topRate":42.27,"pickRate":0.26,"avgPlacement":3.7,"sampleCount":4471,"tier":"S"},` +
	`{"compId":"126","name":"6护卫","heroes":[{"id":"2419","heroId":"2563","heroName":"蕾欧娜","isCarry":true,"isCore":true,"price":2}],"traits":[{"id":"2","name":"护卫"}],"equips":[],"top4Rate":57.94,"topRate":11.54,"pickRate":1.03,"avgPlacement":4.15,"sampleCount":17707,"tier":"A"}` +
	`]}`

const aiTestDetail = `{"code":200,"data":{"compId":"150","name":"琴女17","heroes":[` +
	`{"id":"2631","heroId":"7553","heroName":"娑娜","isCarry":true,"isCore":true,"price":5},` +
	`{"id":"2632","heroId":"5563","heroName":"盖伦","isCore":true,"price":4,` +
	`"starNum":2}],"traits":[{"id":"1","name":"爵士乐"}],"equips":[],"top4Rate":60.7,"topRate":42.27,"pickRate":0.26,"avgPlacement":3.7,"sampleCount":4471,"tier":"S","desc":"测试阵容说明"}}`

const aiTestEquips = `{"code":200,"data":{"compId":"150","equips":[{"equipId":2022,"name":"蓝霸符","type":"成型装备","sampleCount":2675,"playRate":59.83,"avgPlacement":3.53,"top4Rate":63.4,"topRate":45.35}]}}`

const aiTestHexes = `{"code":200,"data":{"compId":"150","hexes":[{"hexId":3008,"name":"升级咯！","level":3,"sampleCount":1123,"playRate":25.12,"avgPlacement":3.74,"top4Rate":61.44,"topRate":40.61,"rounds":["2-1"],"tier":"S"}]}}`

const aiTestTrend = `{"code":200,"data":{"compId":"150","trend":[` +
	`{"date":"2026-12-26","playRate":0.24,"avgPlacement":3.6,"top4Rate":60,"topRate":40,"sampleCount":726},` +
	`{"date":"2026-12-27","playRate":0.25,"avgPlacement":3.58,"top4Rate":61,"topRate":40.5,"sampleCount":712},` +
	`{"date":"2026-12-28","playRate":0.26,"avgPlacement":3.56,"top4Rate":62,"topRate":41,"sampleCount":704},` +
	`{"date":"2026-12-29","playRate":0.27,"avgPlacement":3.54,"top4Rate":63,"topRate":41.5,"sampleCount":700},` +
	`{"date":"2026-12-30","playRate":0.28,"avgPlacement":3.52,"top4Rate":64,"topRate":42,"sampleCount":690},` +
	`{"date":"2026-12-31","playRate":0.29,"avgPlacement":3.5,"top4Rate":64.5,"topRate":42.2,"sampleCount":680},` +
	`{"date":"2027-01-01","playRate":0.3,"avgPlacement":3.48,"top4Rate":65,"topRate":42.4,"sampleCount":660}]}}`

func aiTestRoutes() map[string]string {
	return map[string]string{
		DatajAPI + "/gamedata/gameVersion?setId=19":                         `{"code":200,"data":[{"gameVersion":"` + aiTestVersion + `","startTime":"2026-12-24T01:00:00.000Z"}]}`,
		DatajAPI + "/comp/rank?setId=19&gameVersion=" + aiTestVersion:       aiTestRank,
		DatajAPI + "/comp/150?setId=19&gameVersion=" + aiTestVersion:        aiTestDetail,
		DatajAPI + "/comp/150/equips?setId=19&gameVersion=" + aiTestVersion: aiTestEquips,
		DatajAPI + "/comp/150/hexes?setId=19&gameVersion=" + aiTestVersion:  aiTestHexes,
		DatajAPI + "/comp/150/trend":                                        aiTestTrend,
	}
}

func useAiTestNetwork(t *testing.T, routes map[string]string) {
	t.Helper()
	ResetCompTrendCache()
	previous := HTTPClient
	HTTPClient = &http.Client{Transport: &trendsStub{routes: routes}}
	t.Cleanup(func() {
		HTTPClient = previous
		ResetCompTrendCache()
	})
}

func TestAiConfigReady(t *testing.T) {
	cases := []struct {
		cfg  AiConfig
		want bool
	}{
		{AiConfig{BaseURL: "https://api.openai.com/v1", APIKey: "sk-1", Model: "deepseek-chat"}, true},
		{AiConfig{BaseURL: "https://api.openai.com/v1", APIKey: "", Model: "deepseek-chat"}, false},
		{AiConfig{BaseURL: " ", APIKey: "sk-1", Model: "deepseek-chat"}, false},
		{AiConfig{BaseURL: "https://api.openai.com/v1", APIKey: "sk-1", Model: ""}, false},
	}
	for _, item := range cases {
		if got := item.cfg.Ready(); got != item.want {
			t.Errorf("Ready(%+v) = %v, want %v", item.cfg, got, item.want)
		}
	}
}

func TestAiChatEndpoint(t *testing.T) {
	if got := AiChatEndpoint("https://api.openai.com/v1/"); got != "https://api.openai.com/v1/chat/completions" {
		t.Fatalf("接口地址拼接错误：%q", got)
	}
	if got := AiChatEndpoint(" https://api.openai.com/v1 "); got != "https://api.openai.com/v1/chat/completions" {
		t.Fatalf("接口地址去空格错误：%q", got)
	}
}

type aiChatCapture struct {
	mu     sync.Mutex
	path   string
	auth   string
	kind   string
	body   aiChatRequest
	status int
	reply  string
}

func (c *aiChatCapture) server(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var parsed aiChatRequest
		_ = json.Unmarshal(raw, &parsed)
		c.mu.Lock()
		c.path = r.URL.Path
		c.auth = r.Header.Get("Authorization")
		c.kind = r.Header.Get("Content-Type")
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

func TestRunAiChatSendsRequestAndParsesReply(t *testing.T) {
	capture := &aiChatCapture{reply: `{"choices":[{"message":{"role":"assistant","content":"主C 娑娜先做蓝霸符。"}}]}`}
	server := capture.server(t)
	cfg := AiConfig{BaseURL: server.URL + "/v1/", APIKey: "sk-test", Model: "deepseek-chat"}
	text, err := RunAiChat(context.Background(), cfg, []AiChatMessage{
		{Role: "system", Content: "系统提示"},
		{Role: "user", Content: "用户提问"},
	})
	if err != nil {
		t.Fatalf("调用模型失败：%v", err)
	}
	if text != "主C 娑娜先做蓝霸符。" {
		t.Fatalf("模型回复解析错误：%q", text)
	}
	if capture.path != "/v1/chat/completions" {
		t.Errorf("请求路径错误：%q", capture.path)
	}
	if capture.auth != "Bearer sk-test" {
		t.Errorf("鉴权头错误：%q", capture.auth)
	}
	if !strings.Contains(capture.kind, "application/json") {
		t.Errorf("Content-Type 错误：%q", capture.kind)
	}
	if capture.body.Model != "deepseek-chat" {
		t.Errorf("模型名错误：%q", capture.body.Model)
	}
	if capture.body.Stream {
		t.Errorf("应当以非流式请求")
	}
	if len(capture.body.Messages) != 2 || capture.body.Messages[0].Role != "system" || capture.body.Messages[1].Content != "用户提问" {
		t.Errorf("消息体错误：%+v", capture.body.Messages)
	}
}

func TestRunAiChatHTTPError(t *testing.T) {
	capture := &aiChatCapture{status: http.StatusInternalServerError, reply: strings.Repeat("服务炸了", 100)}
	server := capture.server(t)
	_, err := RunAiChat(context.Background(), AiConfig{BaseURL: server.URL, APIKey: "sk-test", Model: "m"}, []AiChatMessage{{Role: "user", Content: "你好"}})
	if err == nil {
		t.Fatalf("HTTP 500 应当报错")
	}
	if !strings.Contains(err.Error(), "500") {
		t.Fatalf("错误信息应含状态码：%v", err)
	}
	if strings.Contains(err.Error(), strings.Repeat("服务炸了", 60)) {
		t.Fatalf("错误信息里的响应体应被截断：%v", err)
	}
}

func TestRunAiChatInvalidJSON(t *testing.T) {
	capture := &aiChatCapture{reply: "这不是 JSON"}
	server := capture.server(t)
	_, err := RunAiChat(context.Background(), AiConfig{BaseURL: server.URL, APIKey: "sk-test", Model: "m"}, []AiChatMessage{{Role: "user", Content: "你好"}})
	if err == nil {
		t.Fatalf("非 JSON 响应应当报错")
	}
	if !strings.Contains(err.Error(), "无法解析") {
		t.Fatalf("错误信息不符：%v", err)
	}
}

func TestRunAiChatEmptyChoices(t *testing.T) {
	capture := &aiChatCapture{reply: `{"choices":[]}`}
	server := capture.server(t)
	_, err := RunAiChat(context.Background(), AiConfig{BaseURL: server.URL, APIKey: "sk-test", Model: "m"}, []AiChatMessage{{Role: "user", Content: "你好"}})
	if err == nil {
		t.Fatalf("空 choices 应当报错")
	}
}

func TestRunAiChatNeedsBaseURLAndModel(t *testing.T) {
	if _, err := RunAiChat(context.Background(), AiConfig{APIKey: "sk-test", Model: "m"}, []AiChatMessage{{Role: "user", Content: "你好"}}); err == nil {
		t.Fatalf("缺接口地址应当报错")
	}
	if _, err := RunAiChat(context.Background(), AiConfig{BaseURL: "http://127.0.0.1:1", APIKey: "sk-test"}, []AiChatMessage{{Role: "user", Content: "你好"}}); err == nil {
		t.Fatalf("缺模型名应当报错")
	}
}

type aiModelsCapture struct {
	mu     sync.Mutex
	path   string
	accept string
	auth   string
	method string
	status int
	reply  string
}

func (c *aiModelsCapture) server(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		c.path = r.URL.Path
		c.accept = r.Header.Get("Accept")
		c.auth = r.Header.Get("Authorization")
		c.method = r.Method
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

func TestAiModelsEndpoint(t *testing.T) {
	if got := AiModelsEndpoint("https://api.openai.com/v1/"); got != "https://api.openai.com/v1/models" {
		t.Fatalf("接口地址拼接错误：%q", got)
	}
	if got := AiModelsEndpoint(" http://127.0.0.1:3425/v1 "); got != "http://127.0.0.1:3425/v1/models" {
		t.Fatalf("接口地址去空格错误：%q", got)
	}
}

func TestAiConfigOKProbesModelsList(t *testing.T) {
	capture := &aiModelsCapture{reply: `{"object":"list","data":[{"id":"deepseek-chat"}]}`}
	server := capture.server(t)
	cfg := AiConfig{BaseURL: server.URL + "/v1/", APIKey: "sk-test", Model: "deepseek-chat"}
	if err := TestAiConfig(context.Background(), cfg); err != nil {
		t.Fatalf("测试连接失败：%v", err)
	}
	if capture.method != http.MethodGet {
		t.Errorf("请求方法错误：%q", capture.method)
	}
	if capture.path != "/v1/models" {
		t.Errorf("请求路径错误：%q", capture.path)
	}
	if capture.auth != "Bearer sk-test" {
		t.Errorf("鉴权头错误：%q", capture.auth)
	}
	if !strings.Contains(capture.accept, "application/json") {
		t.Errorf("Accept 头错误：%q", capture.accept)
	}
}

func TestAiConfigFailOnHTTPError(t *testing.T) {
	capture := &aiModelsCapture{status: http.StatusInternalServerError, reply: strings.Repeat("服务炸了", 100)}
	server := capture.server(t)
	err := TestAiConfig(context.Background(), AiConfig{BaseURL: server.URL, APIKey: "sk-test", Model: "m"})
	if err == nil {
		t.Fatalf("HTTP 500 应当报错")
	}
	if !strings.HasPrefix(err.Error(), "接口返回 500：") {
		t.Fatalf("错误信息不符：%v", err)
	}
	if strings.Contains(err.Error(), strings.Repeat("服务炸了", 60)) {
		t.Fatalf("错误信息里的响应体应被截断：%v", err)
	}
	if strings.Contains(err.Error(), "sk-test") {
		t.Fatalf("错误信息不该回传 API Key：%v", err)
	}
}

func TestAiConfigNeedsEveryField(t *testing.T) {
	cfg := AiConfig{BaseURL: "http://127.0.0.1:1/v1", APIKey: "sk-test", Model: "m"}
	for name, broken := range map[string]AiConfig{
		"缺接口地址": {APIKey: cfg.APIKey, Model: cfg.Model},
		"缺 API Key": {BaseURL: cfg.BaseURL, Model: cfg.Model},
		"缺模型":    {BaseURL: cfg.BaseURL, APIKey: cfg.APIKey},
		"全是空格":   {BaseURL: " ", APIKey: " ", Model: " "},
	} {
		if err := TestAiConfig(context.Background(), broken); err == nil {
			t.Errorf("%s 应当报错", name)
		} else if err.Error() != "请先填写接口地址、API Key 和模型" {
			t.Errorf("%s 的错误信息不符：%v", name, err)
		}
	}
}

func TestAiRankOrderAndStrongest(t *testing.T) {
	comps := []CompSummary{
		{CompID: "1", Name: "弱的", AvgPlacement: Num(4.6)},
		{CompID: "2", Name: "强的", AvgPlacement: Num(3.7)},
		{CompID: "3", Name: "没有数据"},
	}
	ordered := AiRankOrder(comps)
	if ordered[0].Name != "强的" || ordered[1].Name != "弱的" || ordered[2].Name != "没有数据" {
		t.Fatalf("排序错误：%v", ordered)
	}
	best, ok := AiStrongest(comps)
	if !ok || best.Name != "强的" {
		t.Fatalf("最强阵容错误：%+v", best)
	}
	if _, ok := AiStrongest(nil); ok {
		t.Fatalf("空列表不应有最强阵容")
	}
}

func TestBuildAiContextRankAndTrends(t *testing.T) {
	useAiTestNetwork(t, aiTestRoutes())
	text, err := BuildAiContext(context.Background(), AiInput{SkillID: AiSkillMetaComps})
	if err != nil {
		t.Fatalf("拼装数据失败：%v", err)
	}
	for _, want := range []string{
		"当前版本：19.2d",
		"## 阵容排行",
		"1. 琴女17 | 场均排名 3.70 | 前四率 60.7% | 登顶率 42.3% | 出场率 0.26/8 | 场次 4471",
		"2. 6护卫",
		"## 近 3 天对比前 3 天",
		"琴女17 | 前四率Δ +3.5% | 出场率Δ +0.04 | 场均排名Δ +0.08",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("缺少 %q，实际：\n%s", want, text)
		}
	}
	if strings.Contains(text, "出场率Δ +0.04%") {
		t.Errorf("出场率Δ 不该带 %%，实际：\n%s", text)
	}
	if strings.Contains(text, "## 分析阵容") {
		t.Errorf("不带输入的技能不该有阵容详情")
	}
}

func TestBuildAiContextCompDetail(t *testing.T) {
	useAiTestNetwork(t, aiTestRoutes())
	text, err := BuildAiContext(context.Background(), AiInput{SkillID: AiSkillEquipPlan, CompID: "150", CompName: "琴女17"})
	if err != nil {
		t.Fatalf("拼装数据失败：%v", err)
	}
	for _, want := range []string{
		"## 分析阵容：琴女17",
		"英雄：娑娜(5费)[主C]",
		"盖伦(4费)",
		"羁绊：爵士乐",
		"说明：测试阵容说明",
		"## 携带装备统计",
		"蓝霸符 | 阵内占比 59.83%",
		"## 海克斯统计",
		"升级咯！(2-1)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("缺少 %q，实际：\n%s", want, text)
		}
	}
}

func TestBuildAiContextCompByName(t *testing.T) {
	useAiTestNetwork(t, aiTestRoutes())
	text, err := BuildAiContext(context.Background(), AiInput{SkillID: AiSkillPacing, CompName: "琴女17"})
	if err != nil {
		t.Fatalf("按名字匹配阵容失败：%v", err)
	}
	if !strings.Contains(text, "## 分析阵容：琴女17") {
		t.Fatalf("没有按名字找到阵容：\n%s", text)
	}
}

func TestBuildAiContextUnknownComp(t *testing.T) {
	useAiTestNetwork(t, aiTestRoutes())
	text, err := BuildAiContext(context.Background(), AiInput{SkillID: AiSkillHexPlan, CompName: "不存在的阵容"})
	if err != nil {
		t.Fatalf("找不到阵容不应整体报错：%v", err)
	}
	if !strings.Contains(text, "没有在阵容排行里找到这套阵容") {
		t.Fatalf("缺少提示：\n%s", text)
	}
}

func TestBuildAiContextHandText(t *testing.T) {
	useAiTestNetwork(t, aiTestRoutes())
	text, err := BuildAiContext(context.Background(), AiInput{SkillID: AiSkillReverseComp, HandText: "娑娜、盖伦 / 蓝霸符"})
	if err != nil {
		t.Fatalf("拼装手牌失败：%v", err)
	}
	for _, want := range []string{"## 我的手牌", "娑娜、盖伦 / 蓝霸符", "## 手牌命中的阵容", "琴女17", "命中英雄：娑娜"} {
		if !strings.Contains(text, want) {
			t.Errorf("缺少 %q，实际：\n%s", want, text)
		}
	}
	if strings.Contains(text, "6护卫 | 命中英雄") {
		t.Errorf("没填的羁绊棋子不该命中：\n%s", text)
	}
}

func TestBuildAiContextReviewText(t *testing.T) {
	useAiTestNetwork(t, aiTestRoutes())
	text, err := BuildAiContext(context.Background(), AiInput{SkillID: AiSkillReview, ReviewText: "1-娑娜95、3-琴女17"})
	if err != nil {
		t.Fatalf("拼装战绩失败：%v", err)
	}
	if !strings.Contains(text, "## 我的最近战绩") || !strings.Contains(text, "1-娑娜95、3-琴女17") {
		t.Fatalf("缺少战绩片段：\n%s", text)
	}
}

func TestBuildAiContextKeepsWhatItCanOnFailure(t *testing.T) {
	useAiTestNetwork(t, map[string]string{})
	text, err := BuildAiContext(context.Background(), AiInput{SkillID: AiSkillReview, ReviewText: "1-娑娜95"})
	if err != nil {
		t.Fatalf("数据读取失败时仍应返回能拿到的部分：%v", err)
	}
	if !strings.Contains(text, "1-娑娜95") {
		t.Fatalf("应保留战绩文本：\n%s", text)
	}
	if !strings.Contains(text, "阵容排行读取失败") {
		t.Fatalf("应说明排行读取失败：\n%s", text)
	}
}

func TestBuildAiContextTruncates(t *testing.T) {
	lines := make([]string, 0, 200)
	for i := 0; i < 200; i++ {
		lines = append(lines, strings.Repeat("数", 60))
	}
	text := aiTruncateContext(lines, AiContextRuneLimit)
	if len([]rune(text)) > AiContextRuneLimit+20 {
		t.Fatalf("截断后仍然过长：%d", len([]rune(text)))
	}
	if !strings.Contains(text, "已按行截断") {
		t.Fatalf("截断应加说明：%q", text[len(text)-40:])
	}
}

func TestAiContextLimitConstant(t *testing.T) {
	if AiContextRuneLimit != 6000 {
		t.Fatalf("上下文上限应为 6000，实际 %d", AiContextRuneLimit)
	}
}

func TestAiRankLinesSkipShortSamples(t *testing.T) {
	comps := []CompSummary{
		{CompID: "910", Name: "九场阵容", AvgPlacement: Num(3.4), Top4Rate: Num(62), TopRate: Num(24), PickRate: Num(0.3), SampleCount: Num(9)},
		{CompID: "911", Name: "十场阵容", AvgPlacement: Num(4.1), Top4Rate: Num(55), TopRate: Num(12), PickRate: Num(0.5), SampleCount: Num(10)},
	}
	lines := aiCompRankLines(CompRankResult{SetID: 19, GameVersion: aiTestVersion, Comps: comps})
	text := strings.Join(lines, "\n")
	if strings.Contains(text, "九场阵容") {
		t.Fatalf("9 场阵容不该进入排行行：\n%s", text)
	}
	if !strings.Contains(text, "共 1 套阵容") || !strings.Contains(text, "1. 十场阵容") {
		t.Fatalf("10 场阵容应保留：\n%s", text)
	}
	best, ok := AiStrongest(comps)
	if !ok || best.Name != "十场阵容" {
		t.Fatalf("最强阵容应取达标的十场阵容：%+v", best)
	}
}

func TestAiPickTextPlatforms(t *testing.T) {
	SetPlatformSource(func() Platform { return PlatformJcc })
	t.Cleanup(func() { SetPlatformSource(nil) })
	if got := aiPickText(Num(0.26)); got != "0.26/8" {
		t.Errorf("金铲铲 AI 出场率 = %q", got)
	}
	if got := aiPickText(Number{}); got != "—" {
		t.Errorf("空出场率 = %q", got)
	}
	SetPlatformSource(func() Platform { return PlatformTft })
	if got := aiPickText(Num(12.34)); got != "12.3%" {
		t.Errorf("云顶 AI 出场率 = %q", got)
	}
}

func TestAiTrendLinesTftPickDeltaPercent(t *testing.T) {
	SetPlatformSource(func() Platform { return PlatformTft })
	t.Cleanup(func() { SetPlatformSource(nil) })
	dates := []string{"2027-01-01", "2027-01-02", "2027-01-03", "2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07", "2027-01-08"}
	points := make([]TrendPoint, 0, len(dates))
	for index, date := range dates {
		points = append(points, TrendPoint{
			Date:         date,
			PlayRate:     Num(float64(31 + index)),
			Top4Rate:     Num(60),
			AvgPlacement: Num(4),
			SampleCount:  Num(500),
		})
	}
	res := CompTrendsResult{Comps: []CompTrend{{Comp: CompSummary{CompID: "901", Name: "云顶阵容", SampleCount: Num(4200)}, Points: points}}}
	text := strings.Join(aiTrendLines(res), "\n")
	if !strings.Contains(text, "出场率Δ +5.0%") {
		t.Errorf("云顶出场率Δ 应按百分比显示，实际：\n%s", text)
	}
	if strings.Contains(text, "/8") {
		t.Errorf("云顶 AI 文本不该出现 /8，实际：\n%s", text)
	}
}
