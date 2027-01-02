# PLAN-COMP-TREND-3：趋势页放大英雄与装备图标、调整左右排布

## 问题（用户 2027-01-02 12:49 反馈）
阵容趋势列表每行：英雄头像（现 30px 六边形，来源 `components.CompTableCell(comp, season, 2)` → `CompTablePortrait=30`、`CompTableHeroWidth=46`、`CompTableGear=14`、上限 6 个）太小看不清，下面装备图标（14px）更小；左右排布也要理顺。

## 改动（只改趋势页，别动阵容排行表格页的现有大小）
1. internal/ui/pages/comp_trend.go 行内容自己画英雄条（不要再用 `components.CompTableCell(comp, season, 2)`，它的尺寸是表格页专用的），用现成导出物：`data.BuildCompView(comp).SortedHeroes`（或 comp.Heroes 排序规则照表格页 `BuildCompView`）、`components.CompHeroPicture(hero, season)`、`components.HeroPortrait`、`components.EntityHover`、`components.HeroGears` + `components.ItemIcon`（都和 comp_table_row.go 里的写法一致，可直接参照）。
   - 英雄头像：44–48px（推荐 46），六边形高约 50；装备图标：20–22px（推荐 20），最多 3 个；英雄上限 6 个，行内横向间距 6；装备行在头像正下方居中，间距 4。
   - 行高自适应（padding 上下 14–16），取消原来的紧凑 64 行高。
2. 排布：
   - 左侧：名次数字列宽 28、垂直居中；右侧紧接「阵容名 + 英雄条 + 装备行」这一列，阵容名 14px Medium。
   - 右侧三列数字（当前指标值 / 场均排名 / 变化）：列宽统一（如 88），右对齐、`tabular-nums`、垂直居中；表头行与数据行同布局同宽，表头贴右对齐（目前表头就是右对齐，确认三列表头和数字列像素对齐）。
   - 卡片整体 padding 左右 16，圆角 14 不变；三列数字与左侧英雄区之间留足空白，不要挤在一起。
3. 测试同步：comp_trend_test.go 断言不破（文案/点击不变），补充断言（如英雄数量或装备图标存在可选）。跑 `go vet ./...` 与 `go test ./... -p 1 -count=1`。

## 硬约束
- 禁止新增注释；中文文案；只改 desktop-mygo；不改 comps 列表表格页的 `CompTablePortrait` 等常量（表格页保持原样）。
- 测试无头 go test，不弹窗。
