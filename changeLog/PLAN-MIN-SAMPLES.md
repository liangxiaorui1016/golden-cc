# PLAN-MIN-SAMPLES：阵容最小场次 10 场门槛（用户 2027-01-02 14:16 选定 A 方案）

## 规则
- 阵容的 `sampleCount < 10`（样本有效时）视为样本不足：**全站列表隐藏**，详情页给提示。
- 常量放 `internal/data`（如 `CompMinSamples = 10`）并给一个过滤函数/判断函数（如 `CompEnoughSamples(comp) bool`），各页统一用。

## 要过滤的位置
1. 阵容排行 `pages/comp_list.go`：`compListRows` 过滤掉不足的（梯队下拉的选项 `compTierLabels` 也要基于过滤后的列表；页头「N 套阵容」计数一致）。
2. 首页 `pages/home.go`：所有用到排行 comps 的地方（强势阵容、榜单等）过滤。
3. 数据检索 `pages/explorer.go`：结果 `result.Comps` 里不足 10 场的过滤（"N 套" 计数同步）。
4. 收藏 `pages/favorites.go`：收藏里快照 SampleCount < 10 的不显示（或者保留显示但计数一致——统一隐藏）。
5. 悬浮窗 `internal/overlay/derive.go`（6 套默认列表来源）过滤。
6. 趋势页 `comp_trend.go` / `trends.go`：RankTrends 里同样剔除（现状已被窗口门槛挡住，兜底加一道）。
7. AI 上下文 `data/ai_run.go` 的阵容排行行：不足的跳过（并可在段首说明已过滤）。

## 详情页提示
`pages/comp_detail.go`：详情数据加载后若 `comp.SampleCount < 10`，在顶部（头部下方）显示一条提示：「样本不足（仅 N 场），已从榜单隐藏」；其余内容照常（不额外删）。用现有 pageAlert/提示样式，文案简洁。

## 测试
- 更新受影响测试的夹具（现有夹具里 sampleCount 有 <10 的，要补到 ≥10 或断言其被隐藏）；新增用例：
  - 排行/首页/检索/收藏/悬浮窗/趋势：sampleCount 9 的阵容不出现、10 的出现；
  - 详情页：sampleCount 9 显示「样本不足」提示，≥10 不显示。
- `go vet ./...` 0 错；`go test ./... -p 1 -count=1` 全绿（TestOfficialLineupDetailStagesAndCopy 既有偶发，挂了单跑确认）。

## 硬约束
禁止新增注释；只改 desktop-mygo；测试无头 go test 不弹窗；文案术语沿用现有叫法。
