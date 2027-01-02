# PLAN-MAIN-PARITY：mygo 分支补齐 main 的新功能（ticket 列表）

来源：main（dbd850b）比 mygo 多 7 个实质提交（双端切换 5df3806 / 云顶资料库 ee84c0a / tft augment 自算 915fb44 / 平台切换进设置页+云顶海克斯 bf2604b / 云顶界面数据修复 c5c8ca7 / 云顶悬浮窗详情修复 2c6314b）。
执行规则（用户 2027-01-02 14:50）：**一张 ticket 一个 commit，做完测试过就推 origin/mygo**，不搞大 commit；差异点全部对齐 main；每张 commit 前先预查该问题在 mygo 是否真实存在（不存在就关单并在文件里记结论）。

## 已预查（2027-01-02 14:51）
- T6 `%i:` 占位符：mygo 代码零命中、无对应清洗函数；**金铲铲数据是否含 `%i:` 待 T6 开工时实测**（若 jcc 数据没有则不立项，只给云顶数据用）。
- T7 悬浮窗回第 1 套：`internal/app/overlay.go:159/230/393` 三处 `o.index.Set(0)` 确认存在。
- T9 AI Skills 悬浮框：`internal/ui/pages/ai_skills.go:103` 仍是 `Side: ui.SideTop`（main 已改 right）。
- T10 官方阵容详情：`official_lineup_detail.go:47` 旧文案、`:62` 固定侧栏 288，确认与 main 新版有差。
- 错误文案：`internal/ui/components/panel.go:10` 只有单一兜底句，确认无分级。

## Tickets（按执行顺序）

### T1 平台骨架：设置页「平台」切换 + preference 持久化 + 侧栏 / 能力矩阵（仅骨架，不接云顶数据）（✅ 已完成 602db29）
- 参照 main `desktop/src/store.ts` platform、`data/platform.ts` 的 `PLATFORM_FEATURES` 与 `SettingsPage.tsx` 平台 ToggleGroup。
- mygo：app 层平台状态（默认 jcc，preferences 持久化，key 自定如 `view.platform`）；设置页加「平台」控件（金铲铲之战 / 云顶之弈）；侧栏条目与页面按能力矩阵门控（对照 main 最终矩阵：tft 支持 数据检索/官方阵容/公告/海克斯/首页/排行/详情/收藏/悬浮窗？以 main platform.ts 为准，缺的条目隐藏）。
- 此单只保证骨架 + 切回 jcc 一切照旧；tft 数据层下一页接。
- 验收：设置页切换能存能读、jcc 行为零变化；测试更新；vet/test 全绿。

### T2 云顶数据层移植（Go）（✅ 已完成 dc9de2b）
- 移植 main `desktop/src/data/tft.ts`（掌盟统计 + 腾讯官方静态 + 掌盟代理 + 多季版本 + 率值百分数）到 `desktop-mygo/internal/data/tft.go`，平台分派层（platform.go 等价物）按 T1 的平台状态路由。
- 口径沿用 main 最终版（率值统一百分数; tftLocationCell 等以 main 为准）。测试覆盖同 main 的 TftData 用例 + 网络桩。

### T3 云顶页面接入（✅ 已完成 4542662）
- 数据检索 / 官方推荐阵容 / 公告 / 统计各页走平台分派；对照 main 的 Explorer/OfficialLineups/OfficialLineupDetail/NewsList/NewsDetail/StatsPage/StatsDetail/DetailExtra 适配。
- 测试 + vet。

### T4 云顶海克斯自算排行（✅ 已完成 fabf999）
- 移植 main tft.ts `tftAugmentBoard` + tftAugmentTask + Storage 缓存 TTL + StatsPage 云顶 hex 引导/进度/重试；界面文案沿用 main。

### T5 云顶悬浮窗：站位棋盘 + 官方阵容坐标站位（✅ 已完成 9d53b49）
- 移植 main `withBoardPositions`/`tftPositionCells`/`tftBoardCell`（position 接口+默认阵型补齐）、`tftLocationCell`（官方 row,col 恒等）。
- 对照 main 的 Board/Overlay 测试做几何断言。

### T6 `%i:` 占位符解析清洗（已实测关闭，2027-01-02 16:2x）
- 实测金铲铲侧数据零命中：官方静态 mode19/19.19.4-S20 的 chess/trait/hex/equip.js 全 0 次；dataj rank / comp/150 / heroes / hexes 也 0 次。云顶侧 T2 已移植 TftStatText(%i:)/cleanText/stripTags。**关闭，不单独做。**

### T7 悬浮窗关掉再开保持上次选中的阵容（✅ 已完成 15e785c）
- 照 main `2c6314b`：不按 index 记忆改成按 compId 记忆，关开不跳回第 1 套；jcc/云顶共用。

### T8 错误文案分级（已随 T3 关闭）
- components.ErrorText 已改走 data.TftErrorText 三档（T2 移植 + T3 接入各页）；jcc 非 TftError 仍走「请检查网络连接后重试。」。**关闭，不再单独做。**

### T9 AI Skills 悬浮框位置（已做完）
- 实测旧 `SideTop` 在两行网格里上下都没位置：第 1 行卡上方只有约 86（卡高 98），全部翻到卡下方 Y=209/204 压住第 2 行卡；第 2 行翻到上方 Y=111/115 压住第 1 行卡。照 main `c5c8ca7`（`placement="right" align="start" class="w-96"`）改 `ai_skills.go` 的 `Side: ui.SideRight`。
- 改后实测 1280 宽三列：第 1/2 列悬停卡在卡右侧（X=432 / 848，右缘 1232 ≤ 1280），第 3 列 mygo Placement 自动翻左（X=464，右缘 848 ≤ 卡片 856）；最小窗口 1024（内容 816）两列都不裁切。jcc/云顶共用 `pages.AiSkills`，无平台分支。
- 测试：`ai_skills_test.go` 加 `TestAiSkillsHoverPanelOpensBesideCard`（第 1/2 张右侧、第 3 张翻左、不越窗）和 `TestAiSkillsHoverPanelFitsNarrowWindow`（816 最小内容宽）；原 `TestAiSkillsHoverPreview` 悬停断言后加移开指针，右侧面板会盖住第 2 张卡，直接点会被挡。

### T10 官方阵容详情版式 + 空站位文案（✅ 已完成 003262a）
- 对照 main c5c8ca7：双栏版式、空站位文案改为条件文案；只补确有差的部分。

### T11 tft_cli Python 侧 augment 自算补齐（✅ 已完成 7b497c0）
- 把 main 的 `src/tft_cli` augment 新实现 + tests/test_tft_augment.py 同步到 mygo 分支。

## 不做（NSH 专有，MyGo 已有等价实现）
报错条 w-auto、AbortSignal、sharedTask、untracked、nsh-ui ToggleGroup、NSH 测试脚手架。

## 完成记录（2027-01-02）
- 全部 ticket 完成；另加修既有偶发 TestOfficialLineupDetailStagesAndCopy 的真因（3665727）。
- 未做项：云顶下「阵容趋势」页仍为占位（main 无此页，属 mygo 独有功能，无对应云顶数据源）。

## T12 云顶阵容趋势（mygo 独有页在 tft 下解锁）
- 实测：掌盟云顶排行 tft_lineup_rank 按日查询（stime=etime=某天）每天返回不同数据（2027-01-02/01、2026-12-31/28 各不同）。
- 做法：数据层按当前版本区间取最近 7 天逐日调 TftCompRank，按阵容归一化键拼每日点（sampleCount/top4Rate/pickRate/avgPlacement），复用 jcc 趋势口径（≥6 有效日点、前后窗样本各 ≥100、行需 ≥10 场），展示值取云顶排行同源；comp_trend 页走平台分派；摘掉占位；测试无头。

## T13 云顶出场率显示口径修复（T3/T12 继承缺陷）
- 云顶 comp_rate/playRate 经 tftPercent 已是 0–100 百分比，但页面仍走 FormatPickRate 显示成「31.00/8」。main 用 formatPercent（1 位小数 + %）。
- 要求：tft 下所有出场率/登场率显示为百分比（对齐 main formatPercent）；jcc 保持「X.XX/8」不变；趋势页 Δ 单位随之统一。
