# PLAN-COMP-TREND-4：趋势页三处修正（均排数据校验 / 三列左对齐 / 返回保留指标）

## 一、场均排名出现 0.33 的根因与修法
实测（2027-01-02 12:50）：dataj `/comp/154/trend`（月男璐璐，全站才 12 场）逐日点：
`12-26 avg4 sample1`、`12-27 avg0 sample0`、`12-28 avg7 sample1`、`12-29 avg8 sample1`、`12-30 avg0 sample0`、`12-31 avg0 sample0`、`01-01 avg1 sample1`。
dataj 对**没有对局的日子返回 avgPlacement=0、sampleCount=0**；现有 `RankTrends` 把所有点都平均进去 → (0+0+1)/3 = 0.33，变化 +3.33。1 局样本的 1.0/7/8 也是噪声。

修法（internal/data/trends.go）：
- 新增趋势点有效性规则，`RankTrends` 之前先过滤：
  - `SampleCount.Valid && SampleCount.Value < 10` → 丢点（1 局级样本不当一天数据；缺失 sampleCount 的保留）。
  - 指标值合法性：`place` 要求 `AvgPlacement` 有效且 ∈ [1,8]；`top4` ∈ [0,100]；`pick` ≥ 0；不合法按该点该指标无效处理。
  - 过滤后点数 < 2 的阵容无 Δ；0 点的直接不进行（沿用现有「0 点剔除」）。
- 结果：月男璐璐这类小样本阵容不再出现 0.33 这种值；均排永远不会 <1。
- 单测：构造 0 样本 0 均排的点、1 局点、正常点，断言不参与窗口、均排值域 ∈ [1,8]、无点时剔除。
- 注意：`comp_trend.go` 里「值为 0 显示 —」的判定保留，但均排 0 不会再出现。

## 二、三列数字改左对齐
comp_trend.go：三个数字列（当前指标值 / 场均排名 / 变化）的表头与数据单元格都改左对齐（去掉 `s.TextAlign(s.End)`），三列同宽（例如 88），保证表头文字与数字左边缘对齐。与上一轮「放大图标」的布局改动合并保留。

## 三、从详情返回时保留指标选择
问题：在「出场率」档点进阵容再返回，页面重建后指标回到默认「前四率」。
修法：指标选择持久化（preferences，key 例如 `view.trend.metric`，值 `top4/pick/place`，非法值回退 top4）。`CompTrendPage` 初始化时读取，切换时写入；切换已用 signal，`ui.Effect`/回调里落盘即可。
- 测试：在趋势页选「出场率」→ 调 a.OpenComp → a.Back() → 重建 CompTrendPage，断言仍是「出场率」档（用隔离的 preferences 或 app 存储，别污染其它测试）。

## 验证
`go vet ./...` 0 错；`go test ./... -p 1 -count=1` 全绿（TestOfficialLineupDetailStagesAndCopy 既有偶发，单跑确认）。
硬约束：禁止注释；只改 desktop-mygo；测试无头 go test 不弹窗。
