# PLAN-STATS-UNITS：全站数字口径统一（依据 AUDIT-STAT-CONSISTENCY.md）

审计报告：`changeLog/AUDIT-STAT-CONSISTENCY.md`（2027-01-02）。dataj 官网口径已实测：
- 阵容榜：`出场率 1.36`（裸数字，不带 %）｜英雄页：`出场率 3.18/8`｜`登顶率 10.6%`｜`前四率 46.7%`｜`平均排名 4.64`。
- `pickRate`（rank/detail）与 `playRate`（trend 逐日、hero/equip/hex/trait 统计）都是「场均登场人数 0–8」（Σ=7.41≈8，8×32891/192524=1.366）。**不是百分数**。
- 阵容内各组件（`/comp/{id}/heroes|equips|hexes` 的 `playRate`、`starBreakdown.playRate`）是阵内占比 0–100 百分数（会偶发 >100，如 101.03）。
- `explorer` 结果的 `comps[].pickRate` 是 0–1 比值（sampleCount/命中 player-games），×8 后与 `/8` 同量纲。
- `battle-builds.winRate` 是前四率量级（37–72）。

## 批次 A：趋势页 + trends.go（核心投诉）
文件：`internal/data/trends.go`、`internal/ui/pages/comp_trend.go` + 测试。
1. 删掉 `TrendMetricPick` 的 `* 100`；pick 的量纲校验改为 0–8。
2. 展示值改用 comp 的整体（版本累计）数据，与排行/详情同源：`TrendRow.Top4 = Comp.Top4Rate`、`Pick = Comp.PickRate`、`Placement = Comp.AvgPlacement`、`Current` 按指标取对应字段；不再用趋势窗口均值当"当前值"。
3. 变化 Δ 仍用趋势窗口（后 3 天 vs 前 3 天；place 取反），但门槛收紧：
   - 点数必须 ≥ 6（不足不再退化为 1v1，直接没有 Δ）；
   - 前窗、后窗各自的 sampleCount 合计都 ≥ 100（每边），否则没有 Δ；
   - 只保留有 Δ 的行（无 Δ 不进趋势榜）。排序仍按 Δ 降序。
4. 页面：第一/二/三列按新字段显示（前四率 `63.4%`；出场率 `1.36/8`（2 位小数）；场均排名 `4.64`；变化：前四率 `+2.1%`、出场率 `+0.09`（2 位小数，不带 %）、场均排名 `+0.12`）。列宽/左对齐/46px 头像/20px 装备保持现状。`compTrendCount` 仍是 len(RankTrends)。
5. 测试：trends_test / comp_trend_test 同步（含展示值 == comp 累计字段、窗口门槛、出场率 0–8 量纲、Δ 格式）。

## 批次 B：其余页面单位与命名（同一口径）
1. 新增 `components.FormatPickRate(v *float64) string` → `"1.36/8"`（2 位小数，空/无效显示「—」）；`FormatPickDelta` 同口径（`+0.09`，2 位小数）。以下全部改用：
   - `components/comp_card.go`（卡片「出场率」）、`comp_table_row.go`（列头「出场」，值 `1.36/8`）；
   - `pages/comp_detail.go` 顶部指标「出场率」→ 值 `1.36/8`；
   - `pages/favorites.go` 收藏行（只显示均排/前四/场次的话不用动）；
   - `pages/home.go` 资料榜「出场率」；
   - `pages/stats.go` 列表列头「出场」、`components/stats_preview.go`「登场」、`components/stats_detail.go`「出场率」→ 都改 `3.18/8` 格式（dataj 英雄页样式）；`pages/hex_detail.go` 如涉及同样处理；
   - `internal/overlay/derive.go` 悬浮窗「登场」→ `/8` 格式。
2. 阵内占比（0–100%）保留 `%`，但改名字与顶部区分：
   - `comp_detail.go` 英雄表列头「出场」→「阵内占比」；海克斯/装备卡的「出场率」→「阵内占比」；数值钳到 0–100。
   - `battle-builds` 的 winRate 数字上加标签「前四率」。
3. `pages/explorer.go` 结果卡：explorer 的 `comps[].pickRate` 是 0–1 比值 → 显示时 ×8 转成 `X.XX/8`（与排行同量纲；给 CompCard 加个可选覆盖或在 explorer 里拷贝 CompSummary 改 PickRate×8，自行选最小改动）。
4. `data/ai_run.go`：AI 上下文里 pick 值也按 `/8` 口径写（「出场率 1.36/8」），标题「## 近 7 天趋势」改为「## 近 3 天对比前 3 天」，正文措辞与 UI 一致。
5. `components/trend_bars.go`（详情页近况趋势折线）：套用 `sampleCount >= 10` 过滤（与趋势页一致）。
6. `internal/overlay/derive.go` 的 `starPlayRate` 阈值按百分数语义修（playRate 0–100，`< 1` 的档不显示，1★ 恒显示）。
7. 测试：受影响组件/页面测试同步更新（格式变 `/8`），补 FormatPickRate 单测；`go vet ./...` + `go test ./... -p 1 -count=1` 全绿。

## 不做（写进汇报，留给用户定）
- 全站最小样本门槛（🟡-7）、同名英雄多行合并（🟡-8）、排序口径标注（🟡-9）、收藏快照（🟡-11）、悬浮窗硬编码上人口表（🟡-12）、explorer overview 语义标注（🟡-13）。

## 硬约束
- 禁止新增注释；只改 desktop-mygo；测试无头 go test 不弹窗。
