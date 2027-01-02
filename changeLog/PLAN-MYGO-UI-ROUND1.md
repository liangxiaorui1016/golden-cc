# PLAN-MYGO-UI-ROUND1：MyGo 版三处 UI 回归（对照旧 NSH 桌面端 desktop/）

来源：2027-01-02 主人切到 MyGo 版后报的三张截图问题。
对照基准：同仓库 `desktop/`（旧 NSH 版，`desktop/src/pages/*.tsx`）。

## 问题 1：MCP 页排版错乱

现象：顶部「jcc MCP」面板和 6 张分组卡都变成纵向堆叠 + 居中（图标一行、文字一行、工具数一行），不像旧版那样一行横排。

根因：`internal/ui/components/panel.go` 的 `components.Panel` 用的是 `ui.Column()`；旧版 `desktop/src/ui/Panel.tsx` 是 `<View>`，方向由调用方 class 决定，`AiMcpPage.tsx` 写的是 `flex-row`。`ai_mcp.go` 照搬旧版参数（`s.Wrap / s.Align(s.Center) / s.Gap`）却没给横向方向，于是列方向居中。

同款：`ai_skills.go` 的 `aiSkillsGuidePanel`（旧版 `AiSkillsPage.tsx` 是 `flex-row items-center gap-3 p-3`）。

修法：
- `ai_mcp.go` 的 `aiMcpHeaderPanel`、`aiMcpGroupCard` 与 `ai_skills.go` 的 `aiSkillsGuidePanel` 改成横向行（`ui.Row()` 或给 Panel 传横向方向 attr，按 MyGo style API 的实际写法）。
- 逐项对照旧版 `AiMcpPage.tsx`：header（logo 64 / 标题+摘要 flex-1 / 两个按钮）、组卡（图标 52 / 名称+摘要 flex-1 / 右侧计数 18+12 右对齐、min-w 260、gap 16、padding 16）、「接入方式」面板、配置弹窗。
- 扫一遍 `internal/ui/pages` 里其它把 `components.Panel` 当行用的地方（带 `s.Wrap / s.Align(s.Center) / s.Justify` 的 Panel），有同样问题的按旧版纠正。

## 问题 2：版本变动详情弹窗「一长条」

现象：点开某条变动，弹窗横向撑满整个窗口（~1900px），内容扁长。

根因：CrychicUI `overlay.Modal` 的 `dialog()` 只设 `s.MaxWidth(440)`，而 `changes.go` 的 `changeDetailBody` 顶层是 `ui.Column().Style(s.Of(s.Width(s.Fill), ...))`，被 Fill 撑到窗口宽（MaxWidth 没兜住，需实测确认）。`entity_dialog.go` 的 `EntityDialogBody`、`ai_mcp.go` 的 `aiMcpConfigBody` 同一写法。

修法：
- 弹窗内容顶层不要用 `Width(Fill)` 撑窗口：给固定宽度（如 400，440 面板减去 20×2 padding）或等效约束，让面板落回 ~440 宽。
- 对照旧版 `ChangesPage.tsx` 的 `ChangeDetailDialog`：`DialogContent max-w-lg`（512）；art 64 + 列（名字、pill、`类别 · 版本`）、changes 卡片（`rounded-xl border border-border bg-background px-3 py-2`，text-sm）、底部关闭按钮。
- 同款的三处（changes / entity dialog / ai_mcp 配置弹窗）一起核对修掉。

## 问题 3：首页 hero 右侧发空

现象：hero 右侧的「查看强势阵容」按钮文字近黑、在深色 hero 上几乎看不见；右侧整体显得空。

根因：`home.go` 的 `homeBanner` 用 `button.Soft`（浅色主题下文字 = Accent `#1f3a5c`、底 = Accent 12%），放在深色 hero 背景上看不见。旧版 `Home.tsx` 是 `<Button variant="secondary" size="sm">` → `bg-secondary #efe9db` + `text-secondary-foreground #3a3427`（浅色主题）。

修法：
- 「查看强势阵容」换成与旧版 secondary 一致的样式（SurfaceHover 底 + Text 字 + sm 小按钮），颜色只用 Palette/Tokens。
- 用布局数据确认右侧组是否贴右（左列 Grow(1) 应把右侧推到右缘并留 24 padding）；没贴右就修。
- 对照旧版 hero 其余细节（4 个 58px 六边形头像 gap 6、`stack` 间距 gap 20、按钮尺寸）。

## 约束

- 零注释（不给任何代码加注释）。
- 不引入新依赖；不写字面量颜色，只用 `s.Palette.*` / `app.Tokens.*`。
- 只在 `E:\workspace\golden-cc-mygo`（分支 mygo）改动，不碰 main 工作区。
- 改完自测：`go vet ./...`、相关包 `go test`，再起 dev 版截图核对三处画面。
