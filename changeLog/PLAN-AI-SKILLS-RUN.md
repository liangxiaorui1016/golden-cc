# PLAN-AI-SKILLS-RUN：AI Skills 卡片从「复制提示词」改为「直接分析」

## 目标（用户 2027-01-02 11:53 拍板）
- 不新增侧栏条目。AI Skills 那 6 张卡改成：点卡片进入技能页，直接用大模型分析，不复制提示词。
- 两种运行方式：**立即分析**（当场跑）；**每天定时分析**（后台到点自动跑，点开技能页直接看最近结果）。
- 提示词就是 6 张卡原有的 `Prompt`（`data.AiSkills`），在技能页可当场看、可临时改，也能改后保存为自定义，另有「恢复默认」。
- 模型：应用内配置（OpenAI 兼容 baseURL / API Key / 模型名），在设置页配置。
- 需要输入的卡：装备分配 / 海克斯选择 / 过渡与节奏 → 选阵容（默认当前最强那套）；手牌反查 → 填手牌（英雄/装备）；对局复盘 → 填最近战绩。版本强势阵容无需输入。

## 一、设置页加「AI 模型」面板（internal/ui/pages/settings.go）
- 新增一段 Panel：标题「AI 模型」。
  - 输入框：接口地址（占位 `https://api.openai.com/v1`）、API Key（遮蔽显示）、模型（占位如 `deepseek-chat`）。
  - 保存按钮；保存后提示「已保存」；当前状态行：「已配置 / 未配置」。
- 存储：preferences key `ai.model.config`，JSON `data.AiConfig{BaseURL, APIKey, Model string}`。API Key 不回显明文到日志或 toast。
- 输入框组件用 mygo ui 现成控件（先查 `ui` 包有什么：SearchField / TextField / TextEditor 之类；没有多行就用单行）。

## 二、数据层 internal/data/ai_run.go
- `type AiConfig struct { BaseURL string; APIKey string; Model string }`，`func (c AiConfig) Ready() bool`（三项都非空）。
- `type AiChatMessage struct { Role string; Content string }`
- `func RunAiChat(ctx context.Context, cfg AiConfig, messages []AiChatMessage) (string, error)`：
  - POST `strings.TrimRight(cfg.BaseURL,"/") + "/chat/completions"`，Header `Authorization: Bearer <key>`、`Content-Type: application/json`。
  - body: `{model, messages, stream:false}`；解析 `choices[0].message.content`。
  - 非 2xx 返回错误（含状态码和响应体前 200 字符）；超时 120s；ctx 取消可中断。
- 上下文拼装 `func BuildAiContext(ctx context.Context, input AiInput) (string, error)`：
  - `AiInput{ SkillID string; CompID, CompName string; HandText string; ReviewText string }`
  - 通用部分（所有技能都带）：当前版本名；当前阵容排行（`FetchCompRank`）每套一行：名称 / 场均排名 / 前四率 / 登顶率 / 出场率 / 场次；近 7 天趋势摘要（`FetchCompTrends`）：每套「近3天 vs 前3天」的 前四率Δ、出场率Δ、场均排名Δ（复用 `data.RankTrends` 的三指标或自己算）。总长限制约 6000 字，超长按行截断并加说明。
  - 指定阵容时（equip-plan / hex-plan / pacing）：加该阵容详情（`FetchCompDetail`：英雄/羁绊/装备/说明）+ `FetchCompEquips` 的携带装备统计 + `FetchCompHexes` 的海克斯统计（这两个接口有就带上，失败不影响主流程）。
  - reverse-comp：加「我的手牌：<HandText>」，并从排行里挑出包含所填英雄的阵容（按名字包含匹配）列出来。
  - review：加「我的最近战绩：<ReviewText>」。
- 数据拉取失败时仍返回能拿到的部分，不整体报错。

## 三、应用层 internal/app/ai.go
- `type AiKV interface { Get(key string) (string, bool); Set(key, value string) error }`（main.go 的 `prefKV` 已满足，直接传）。
- `type AiRunResult struct { At string; Model string; Text string; Err string; Summary string; Prompt string }`
- `type AiSkillState struct { Prompt string; ScheduleOn bool; ScheduleTime string; LastRunDate string; Results []AiRunResult }`（Results 只留最近 5 条，新的在前）。
- `type AiStore struct { kv AiKV; ... }`：
  - `AiConfig() (data.AiConfig, bool)` / `SetAiConfig(cfg) error`（key `ai.model.config`）
  - `SkillState(id string) AiSkillState` / `SaveSkillState(id, st) error`（key `ai.skill.<id>`）
  - `DueSkills(now time.Time, states map[string]AiSkillState) []string` 纯函数：ScheduleOn 且 `now.HH:MM >= ScheduleTime` 且 `LastRunDate != now 的 YYYY-MM-DD` 的技能 id（到点未跑、今天没跑过）。
  - `DefaultScheduleTime = "08:00"`。
- 调度器 `func (s *AiStore) StartScheduler(...)` 或一个独立函数：goroutine 每 30s 检查一次 DueSkills，对到点技能在后台串行跑（正在跑的跳过）；跑完写入 Results + LastRunDate 并 bump 一个 `*ui.Signal[int]` 版本号通知界面刷新。main.go 在创建 app 后启动它（仅真实运行时；测试不启动 goroutine，只测纯函数）。
- 立即分析：页面调用同一个执行函数 `RunAiSkill(ctx, store, app, skill, input, prompt)`（可放 app 包或单独文件，自行定），流程：取配置（未配置直接报错「请先在设置页配置 AI 模型」）→ BuildAiContext → messages = [system: "你是金铲铲之战（金铲铲国服）的数据分析助手，只依据给定数据回答，用简洁中文、要点式输出。"，user: 技能提示词 + "\n\n以下是当前数据：\n" + context] → RunAiChat → 写 Results。
- 6 个技能 id 见 `data.AiSkills`：meta-comps / equip-plan / hex-plan / pacing / reverse-comp / review。

## 四、页面
### AI Skills 页（internal/ui/pages/ai_skills.go）
- 点卡片改为进入技能页：`a.OpenAiSkill(skill.ID)`；不再复制提示词、不再 toast「已复制提示词」；右侧图标由 copy 改成 chevron-right。
- 副标题改：「点开卡片，用 AI 直接分析；也可以设成每天定时分析。」
- 卡片加一行状态小字（TextMuted 11–12px）：有定时 → 「每天 08:00」；有上次结果 → 「上次分析 01-02 08:00」；都没有则显示原 Summary 即可（保持简洁，自行取舍）。
- 悬停卡仍显示技能说明与提示词。
- 顶部引导条（去 MCP 那条）可保留但文案改成说明「AI 分析在设置页配置模型后可用」。

### 技能页（新文件 internal/ui/pages/ai_skill.go，路由 NavAiSkill，Route.SkillID 或复用现有字段）
- 头部：返回按钮「返回 AI Skills」→ a.AiSkills()；标题技能名；副标题技能 Summary。路由 NavKey(NavAiSkill) 要映射回 "ai-skills"（侧栏高亮留在 AI Skills）。
- 提示词卡：多行/单行输入框（初始 = 已保存的自定义提示词，否则默认 `skill.Prompt`）；「保存提示词」/「恢复默认」。
- 输入卡（按技能显示）：
  - equip-plan / hex-plan / pacing：阵容下拉（`overlay.SelectMenu`，选项来自 `FetchCompRank`，默认选场均排名最好的那套；label「分析阵容」）。
  - reverse-comp：输入框「我的英雄和装备」，占位提示如「例：娑娜、蒙多医生 / 蓝霸符、珠光护手」。
  - review：输入框「最近几局的名次和阵容」，占位提示如「例：1-娑娜95、3-琴女17 …」。
  - meta-comps：无输入。
  - 输入内容保存在页面信号里即可（不强制持久化；若顺手可以持久化到 SkillState）。
- 运行卡：按钮「立即分析」（分析中显示「分析中…」并禁用）；未配置模型时按钮旁提示「请先在设置页配置 AI 模型」+ 一个「去设置」按钮。结果区：最近一次结果（时间、模型、正文），正文按换行渲染（若 ui 支持多行 Text 就保留 `\n`），正文过长可滚动；历史记录列出最近 5 次（时间 + 首行摘要），点开可看。
- 定时卡：开关「每天定时分析」+ 时间输入 `HH:MM`（默认 08:00）+ 状态「今日已分析 / 未分析」。改动即保存（SaveSkillState）。

## 五、路由 / 导航
- `app/route.go`：`NavAiSkill RouteName = "ai-skill"`；Route 加 `SkillID string`；`NavKey` 把 NavAiSkill 映射为 "ai-skills"；NavGroups 不变（不加侧栏条目）。
- `app/app.go`：`OpenAiSkill(id string)`、`AiSkills()` 已有。
- `pages.go` 加 `case app.NavAiSkill: return AiSkillPage(a)`；app_test 同步（routeNames 计数、NavKey 断言）。
- main.go：创建 AiStore（传 prefKV）挂到 app（`a.SetAiStore(...)` 或构造时注入，风格照 Favorites()/Overlay() 现有写法），并启动定时调度器。

## 六、测试（headless）
- data：`RunAiChat` 用 `httptest.Server` 验请求体（model/messages/Authorization）与解析成功、HTTP 500 报错、非 JSON 报错；`BuildAiContext` 含阵容排行与趋势摘要、指定阵容详情、手牌/战绩片段。
- app：AiStore 存取（用内存 KV）、DueSkills 各种时间（未到点、到点、今天已跑、开关关）、Results 只留 5 条。
- pages：Settings 保存模型配置写入 KV；AI Skills 点卡进入 NavAiSkill 且 Route.SkillID 正确；技能页显示默认提示词、改提示词保存后回到默认可恢复；未配置模型点「立即分析」显示提示；配置后用 httptest 假模型服务点「立即分析」显示结果；定时开关与时间保存；阵容下拉默认选最强阵容。
- `go vet ./...` 0 错、`go test ./... -p 1 -count=1` 全绿（TestOfficialLineupDetailStagesAndCopy 既有偶发，挂了单跑确认）。

## 七、硬约束
- 全仓库禁止新增注释。
- 界面文案中文，术语沿用现有叫法（阵容、前四率、场均排名、海克斯、羁绊、装备）。
- 只改 desktop-mygo，不碰 desktop/、gateway、CLI；不新增第三方依赖（Go 标准库 net/http 直接调模型接口）。
- 测试无头 go test，禁止启动 dev 窗口/弹窗；不要真实请求外部模型接口，全部用 httptest 桩。
- 工作树已有未提交改动（阵容趋势页、返回来源页），保留并在此基础上改；若同期有别的子代理改 comp_trend.go / trends.go 不要动那两个文件。
