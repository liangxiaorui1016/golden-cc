# PLAN-NSH-GO-PARITY：把 Go 版独有功能补回 NSH 主线

- 来源：`changeLog/REPORT-MAIN-VS-MYGO-2027-01-02.md`（main=dbd850b NSH 版 vs mygo=8fea944 Go 版）
- 目标分支：`main`（工作树 `E:\workspace\golden-cc`），只改 `desktop/`（NSH React/TS）
- 参考实现：`E:\workspace\golden-cc-mygo\desktop-mygo\`（mygo 分支上的 Go 版，只读参考）
- 规则：禁止新增注释；不新增 npm 依赖；不改 `src/`（Python CLI）；jcc 功能不因云顶改动回退；每张票一个 commit 直接推 `origin/main`；`nsh check` 0 错 + 受影响测试 `nsh test <file> --target windows --headless` 通过才算完

## 票据清单（按此顺序执行，一次一张）

### NSH-1 详情页返回来源页
- 参考 Go：`78b3a06`（`desktop-mygo/internal/ui/pages/comp_detail.go` 返回文案 `"返回" + app.NavLabel(route.Back)`、`app.Back()`；`Route.Back` 记来源页）
- NSH 改动：`desktop/src/store.ts` 给 `comp` 路由加来源记忆（参照已有 `hexDetailBack` 机制）、`openComp` 记录当前页、`backFromComp` 返回来源；`CompDetail.tsx` 返回按钮文案「返回<来源页名>」（阵容排行/首页/数据检索/收藏/阵容趋势等），点击回来源页
- 验收：从排行/首页/检索/收藏/趋势进入详情再返回，都回原页；测试覆盖 store 记忆 + 按钮文案

### NSH-2 云顶详情+站位请求免 1 秒排队
- 参考 Go：`b8998f5`（`tft.go` `withTftBurst` / `tftBurstRequested`，`tft_platform.go` 仅 `PlatformCompDetail`/`PlatformCompPosition` 走 burst；全局 1s 限速保留；实测 0ms 并发 8/8 成功）
- NSH 改动：`desktop/src/data/tft.ts` 的 1 秒节流加 burst 旁路，仅云顶详情 `tftCompDetail` 与站位 `tftCompPosition` 免排队；其它云顶请求（趋势/海克斯/排行等）与 jcc 照旧限速
- 验收：测试断言 detail+position 并发不互相等 1s、普通请求仍受 1s 限速

### NSH-3 阵容最小场次门槛 10 场
- 参考 Go：`0b054d1`（`CompMinSamples = 10`、`CompShortSamples`/`CompVisible`；不足者全站隐藏 + 计数同步 + 详情提示「样本不足（仅 N 场），已从榜单隐藏」；sampleCount 缺失按达标）
- NSH 改动：`desktop/src/data/dataj.ts` 加常量与判定；排行/首页/数据检索/收藏/悬浮窗/趋势/AI 上下文统一过滤；详情页顶部提示
- 验收：<10 场阵容在各列表消失且计数一致，详情页出提示；缺失 sampleCount 的老条目不被误藏

### NSH-4 金铲铲出场率显示 `X.XX/8`
- 参考 Go：`4d2e1f3` + `2ee9bfb`（`FormatPickRate` → 2 位小数 + `/8`；`FormatPlayRate` 按平台：tft 退百分比 1 位小数；数据检索 `pickRate ×8`；AI 上下文同口径）
- NSH 改动：`desktop/src/format.ts` 新增 `formatPickRate`/`formatPlayRate`；排行卡、详情、统计、数据检索、悬浮窗等金铲铲出场率展示统一 `/8`；云顶保持 `X.X%`
- 验收：jcc 显示 `X.XX/8`，tft 显示 `X.X%`，趋势 Δ 随之正确；测试覆盖 format 与关键组件

### NSH-5 独立「阵容趋势」页（金铲铲）
- 参考 Go：`78b3a06` + `0c5c877`（`internal/data/trends.go`、`internal/ui/pages/comp_trend.go`：侧栏「阵容趋势」、指标切换 前四率/出场率/场均排名 + 偏好 `view.trend.metric`、三列数字与表头左对齐、Δ 需 ≥6 有效日点且前后窗样本各 ≥100、只保留有 Δ 的行、过滤 <10 场与越界、图标加大、点行进详情且返回回趋势页、返回保留指标）
- NSH 改动：新增 `desktop/src/data/trends.ts` + `desktop/src/pages/CompTrend.tsx`（或按 NSH 页面风格命名）、`store.ts` 加路由与侧栏项、复用展示口径
- 验收：金铲铲侧栏出现趋势页，三指标切换正常，数值与 Go 版口径一致；测试覆盖 Δ 规则与渲染

### NSH-6 云顶阵容趋势真实日点
- 参考 Go：`d3a64e8` + `c5a3f57`（`internal/data/tft_trends.go`：逐日按当日所属版本调 `tft_lineup_rank` 取近 7 天、同日按 params 去重留样本最大、详情 `d_grouping_v5`、复用 6 日点/窗样本 100 阈值）
- NSH 改动：`desktop/src/data/tft.ts` 增加云顶趋势拉取（去掉 `trend: []` 空占位），`platformCompTrends` 分派云顶真实实现，趋势页在云顶模式可用（依 NSH-5）
- 验收：云顶模式趋势页显示多套阵容与日点，不只剩 1 套；测试覆盖版本解析/去重/阈值

### NSH-7 设置页 AI 模型配置 + 「测试」按钮
- 参考 Go：`1beca15` + `78b3a06`（`internal/app/ai.go`、`internal/data/ai_run.go`：配置存 preferences `ai.model.config`：接口地址/API Key（遮蔽显示）/模型；「测试」请求 `{接口地址}/models` 探连通性）
- NSH 改动：`SettingsPage.tsx` 增加「AI 模型」面板（接口地址、API Key 输入遮蔽显示、模型名、测试按钮 + 结果提示）；`src/data/` 新增 AI 配置读写（localStorage）
- 验收：保存后重开仍在；测试按钮对假 HTTP 200/失败给出对应提示；测试覆盖

### NSH-8 AI Skills 直接分析
- 参考 Go：`78b3a06`（`internal/ui/pages/ai_skill.go`、`internal/data/ai_run.go`、`internal/app/ai.go`：6 张卡点开进技能页——提示词可改/保存/恢复默认、按技能输入（阵容下拉默认最强 / 我的手牌 / 最近几局战绩）、立即分析、结果展示、最近 5 次历史、每天定时开关 + HH:MM、30s 调度；`BuildAiContext` 拼阵容排行 + 7 天趋势 + 指定阵容详情 ≤6000 字；OpenAI 兼容 `/chat/completions` 非流式）
- NSH 改动：`AiSkillsPage.tsx` 改为点卡进入技能页；新增技能页组件 + `src/data/aiRun.ts` 调用层 + 定时调度；沿用 NSH-7 的模型配置
- 验收：配置模型后能出分析结果并留历史；定时开关可保存；测试用假接口覆盖上下文拼装与请求

## 完成记录（2027-01-02）

| 票 | 提交 | 说明 |
|---|---|---|
| 计划 | `609afa8` | 本文件 |
| NSH-1 | `3a1eb92` | 详情返回来源页（返回文案与去向跟来源） |
| NSH-2 | `09b6081` | 云顶详情+站位免 1 秒排队（1.2s→0.3s） |
| NSH-3 | `9db3a51` | 最小场次门槛 10 场（全站隐藏+计数+详情提示） |
| NSH-4 | `ad06ff3` | 金铲铲出场率 `X.XX/8`，云顶保持百分比 |
| NSH-5 | `7c82fb5` | 独立「阵容趋势」页（金铲铲） |
| NSH-6 | `09a5fda` | 云顶阵容趋势真实日点（7 天/版本解析/去重） |
| NSH-7 | `6282f41` | 设置页 AI 模型配置 + 测试连通性 |
| NSH-8 | `8fb1db3` | AI Skills 直接分析（技能页/上下文/历史/定时） |

全部推送到 `origin/main`；`nsh check` 0 错，各票新增/受影响测试全过（仅既有 `screenshot("tmp/…")` 用例因 tmp 目录缺失失败，与改动无关）。遗留：NSH 里「详情块 出场/**阵内占比** 标签」文案与 Go 版改名未对齐（数值口径正确），AI 结果图片化未做。

## 执行顺序与提交
- 每票派 opencode-2 实现 → 子代理自测 → 我复跑 `nsh check` + 受影响测试 + 审 diff → 通过即 `git add desktop/` 单独 commit 推 `origin/main`
- 遗留项（非本计划）：`desktop/` 里 Go 版没有的 CrychicUI 音效等属栈差异；favorites 隐藏项取消收藏等历史审计遗留另议
