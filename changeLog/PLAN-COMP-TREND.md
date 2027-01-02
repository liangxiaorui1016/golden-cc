# PLAN-COMP-TREND：独立「阵容趋势」页面（金铲铲）

## 目标
侧栏「阵容」组新增独立页面「阵容趋势」，按最近几天对比最早几天的变化给阵容排行，指标可切换：前四率 / 出场率 / 场均排名。只做金铲铲（dataj）；云顶没有逐日趋势数据，不做。

## 数据事实（2027-01-02 实测）
- `GET https://www.dataj.cc/api/web/comp/rank?setId=19&gameVersion=19.2d` → `data.comps` 35 套（现有 `data.FetchCompRank`）。
- `GET https://www.dataj.cc/api/web/comp/{compId}/trend` → `data.trend[]`：`{date:"2026-12-26", playRate:0.25, avgPlacement:3.86, top4Rate:57.13, topRate:41.25, sampleCount:800}`，逐日 7 个点。
  - `top4Rate/topRate` 是百分数（57.13 = 57.13%）；`playRate` 是 0–1 比值（要 ×100 转百分比）；`avgPlacement` 均排，越小越好。
  - 现有 `data.FetchCompTrend(ctx, compID, force)` 已实现（`dataj.go`，`PieceTrend`，`pieceCache` TTL 4 分钟，inflight 去重）。它属于 `fetchCompPiece`，key 含 setId=19 与 gameVersion。

## 数据层
1. 新增批量拉取 `data.FetchCompTrends(ctx, setId, force) (CompTrendsResult, error)`（新文件 `internal/data/trends.go`）：
   - 先 `FetchCompRank(ctx, setId, force)` 拿 35 套；对每套调 `FetchCompTrend(ctx, compID, force)`。
   - 并发上限 6，单套失败不拖垮整体（该套 points 为空，另记 failed 数）。
   - 结果 `CompTrendsResult { SetID, GameVersion, Comps []CompTrend}`，`CompTrend { Comp CompSummary, Points []TrendPoint }`。
   - 该批量函数自身不做长缓存（复用底层 `pieceCache` 的 4 分钟缓存即可）；inflight 去重。
2. 纯函数 `data.RankTrends(res CompTrendsResult, metric string) []TrendRow`（或放在 `trends.go`，供页面与单测）：
   - 点按 `Date` 升序。
   - 窗口：`n >= 6` → 后 3 天均值 − 前 3 天均值；`n == 2..5` → 最后一点 − 最早一点；`n < 2` → 没有 Δ，排最后。
   - 三个指标，统一“**正值 = 变好/变热**”：
     - `top4`：后均值 − 前均值（百分点）。
     - `pick`：后均值 − 前均值，playRate 先 ×100（百分点）。
     - `place`：**前均值 − 后均值**（均排变小是变好，所以取反）。
   - 输出 `TrendRow { Comp, Delta, Current(最近 3 天或最后一点的当前值), Points }`，按 Delta 降序，无 Δ 的按名字排最后。

## 页面（`internal/ui/pages/comp_trend.go`）
- `CompTrendPage(a *app.App) ui.Element`，模式照 `comp_list.go`（resource + `PageHeader` Eyebrow「金铲铲国服 · 当前版本」，标题「阵容趋势」，副标题说明「近 3 天对比前 3 天」）。
- 指标切换：`choice.Segments(compTrendMetricField, []string{"前四率", "出场率", "场均排名"}, metric)`，字段 accessibility label「趋势指标」。默认前四率。
- 主体：`ui.ScrollView` 列表（每行：名次 → 阵容名 + 英雄头像（复用 CompCard 或紧凑行，参考 comp_list 表格视图）→ 当前值 → Δ 值带符号，涨绿跌红用主题色变量；Δ 文案如 `+4.2%` / `-1.3%`，场均排名用 `-0.31` 这种）。点击行 `a.OpenComp(compID, gameVersion, name)` 进阵容详情。
- 0 条趋势时给空态文案「暂无趋势数据」；加载中「正在读取趋势…」；失败给重试（照 comp_list 的错误态）。
- 不改动阵容排行页现有行为。

## 路由 / 导航 / App
- `app/route.go`：`NavTrend RouteName = "trend"`；`NavGroups` 的「阵容」组在「阵容排行」后加 `{ID:"trend", Label:"阵容趋势", Icon:"activity"}`（图标可用已存在的名字）；`RouteForNav` 加 `case "trend"`；`NavKey`/`routeFor` 自然落到 `string(r.Name)`。
- `app/app.go` 加 `func (a *App) Trend()`。
- `internal/ui/pages/pages.go` 的 `Route` 加 `case app.NavTrend: return CompTrendPage(a)`。
- 侧栏标题映射如有（shell 里按 route 取顶栏标题的映射）同步补「阵容趋势」。

## 测试（headless，不弹窗）
- `internal/data/trends_test.go`：窗口算法（7 天 3v3、2 点首尾、1 点无 Δ）、三指标方向（均排取反）、playRate ×100、排序。
- `internal/ui/pages/comp_trend_test.go`：照 `comp_list_test.go` 的 `useNetwork/fixtureRoutes` 桩补 trend 路由夹具；断言列表渲染、切三个指标后顺序变化、点行触发 OpenComp（跳到 NavComp）、空态/错误态。
- `go test ./... -p 1` 全绿；`go vet ./...` 0 错。

## 硬约束
- 不写任何注释（主人硬要求）。
- 界面文案中文，术语沿用现有叫法：前四率 / 出场率 / 场均排名 / 阵容。
- 不新增依赖，不改 `desktop/`（NSH 旧版），不动 gateway/CLI。
- 测试一律无头 `go test`，不启动 dev 弹窗。
