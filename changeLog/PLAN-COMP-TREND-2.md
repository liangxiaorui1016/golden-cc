# PLAN-COMP-TREND-2：趋势页三列数字 + 表头

## 背景
用户反馈（2027-01-02 11:51）：阵容趋势列表每行右边只有两列数字（当前值、变化），看不出啥意思；要新增一列「场均排名」，一共三列，并且三列都要有表头说明含义。

## 改动
1. 数据层 internal/data/trends.go 的 `TrendRow`：
   - 新增 `Top4 float64`、`Pick float64`、`Placement float64`（各自为窗口尾部均值，即「当前值」，与现有 `Current` 同口径：window=后3天均值或末点）；无有效点用 0 并在页面按有效判断显示「—」。可以保留 `Current` 或改为页面按指标取对应字段，二选一，保持简单。
   - 现有 `Delta / HasDelta` 不变（口径不变：后均值−前均值，场均排名取反）。
2. 页面 internal/ui/pages/comp_trend.go：
   - 列表上方加一行表头（与行同布局：名次列与阵容名列留空，三个数字列右对齐显示列名）。
   - 三个数字列固定含义：
     - 第一列：当前所选指标的「当前值」，表头随指标变化（前四率 / 出场率 / 场均排名）；**当所选指标是场均排名时，第一列改为显示前四率当前值（表头同步为「前四率」），避免两列重复**。
     - 第二列：场均排名（表头「场均排名」），显示该阵容窗口尾部均排（两位小数）。
     - 第三列：变化（表头「近3天变化」或「前四率变化」等跟随指标，取「<指标>变化」即可），带正负号与涨绿跌红。
   - 列宽与现有 `compTrendValueWidth` 对齐，三列都右对齐；表头文字 12px、TextMuted。
   - 无值的单元格显示「—」。
3. 测试同步：internal/data/trends_test.go 补字段断言；internal/ui/pages/comp_trend_test.go 断言三列表头文字出现、场均排名数值显示（fixture 里的值）、切到场均排名时第一列表头变「前四率」。
4. `go vet ./...` 0 错；`go test ./... -p 1 -count=1` 全绿（TestOfficialLineupDetailStagesAndCopy 既有偶发，挂了单跑确认）。

## 硬约束
- 禁止新增注释；中文文案；只改 desktop-mygo；测试无头 go test，不弹窗。
