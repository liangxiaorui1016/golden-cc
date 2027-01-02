# PLAN-MYGO-UI-ROUND2：推荐阵容详情页空旷 + 悬浮卡位置/观感

来源：2027-01-02 主人截图两点（推荐阵容详情页太空、鼠标悬停弹框跑下面且难看），并要求整体细节对齐旧 NSH 版。
对照基准：`desktop/`（旧 NSH 版）。

## 问题 1：推荐阵容详情页太空旷

现状（`desktop-mygo/internal/ui/pages/official_lineup_detail.go`）：
- `officialStagePanel` 里 `components.Board(components.BoardProps{Units: units, Season: season})` 不传 Size/Width → `boardSize` 退回 `BoardDefaultSize=48` → 棋盘约 420 逻辑像素宽，面板 ~700 宽，右侧空出约 280 逻辑像素空白（截图一眼明显）。
- `comp_detail.go` 的 `compBoardPanel` 同样不传宽度。

旧版做法（`desktop/src/components/Board.tsx`）：外层 `View onLayout` 量到父容器可用宽度 → `available` signal → `fitSize(available)` = `BoardFitSize`（上限 80，下限 16），棋盘随面板宽度自适应。

MyGo 侧可用机制：`ui.Element.Size() Reader[ui.Size]`（mygo ui/elsize.go）——返回元素布局后尺寸的响应式 reader（`.Get().Width`），需在 binding 中读取以保持响应。给 Board 外层套一个 `Width(Fill)` 的 Box，取它的 Size 宽度再喂 `BoardFitSize`；窗口缩放时应自动重排。`BoardProps.Width` 已支持，补齐传值即可；也可让 Board 内部自持自适应（若调用方没有固定宽度诉求）。

顺带对照旧版同页细节（只改这页，不动悬浮卡）：
- `StrategyCard`：旧版展开按钮是 ghost xs + `chevron-up/down` 图标 + 「展开/收起」+ accessibilityLabel「展开/收起+标题」；收起态文字单行截断（`truncate text-sm`），展开态 `15px / leading-6`；新版现在只有纯文字 Ghost、展开文本无行高与截断差异。
- 其余间距/字号/色调按旧版逐项核（`officialDetailSideW=288` 对 w-72；面板 padding/gap 等一致就不用改）。

## 问题 2：悬浮卡在下方、显得被削

根因：`desktop-mygo/internal/ui/components/entity_hover.go` 用 CrychicUI `overlay.HoverCard`，其实现（`overlay/hover_card.go`）写死：
- `Placement: below(8)` → 卡片永远在锚点下方，到底部就被窗口边缘挤出/裁切；
- 面板 `Width(288)`（旧版 `w-80` = 320）；
- `openDelay` 固定用 `Delay: -1`（立即）非 180ms。

旧版（`desktop/src/components/EntityHover.tsx` 等）：
- `HoverCard class="w-80" openDelay={180} closeDelay={120} placement="right" align="start"` —— 英雄悬浮卡出现在右侧、顶对齐；
- 官方详情页海克斯 chip 的 HoverCard：`placement="left" align="start"` `w-80`，内容是专用 `HexPreview`（icon 48 + 名称 + 强化等级 + 描述 + 「点击查看完整数据」）；
- AI Skills：`HoverCard class="w-96" placement="bottom" align="start"`（w-96 = 384）。

修法：
- 在 components 里自建 HoverCard（用 mygo `ui.PreviewCardBase` + `ui.PreviewCardOptions{Placement: ui.Placement{Side: ..., Align: ..., Offset: 8}, Delay: 180ms, CloseDelay: 120ms}`，样式沿用 CrychicUI 那套 popped 外观），参数化 side/align/width，飞边由 PreviewCard 自己翻面。
- `EntityHover` 改用它（右侧、顶对齐、宽 320）；`grep overlay.HoverCard` 找到全仓库调用点，逐个按旧版对应 placement/宽度替换（AI Skills 底部对齐、官方详情海克斯左侧顶对齐等）。
- 官方详情页海克斯 chip 若旧版是专用 HexPreview 内容，也一起对齐；chip 名称 `max-w-24 truncate` 的旧细节一并补。

## 约束

- 零注释；颜色只用 `s.Palette.*` / `app.Tokens.*`；不新增依赖。
- 只改 `E:\workspace\golden-cc-mygo`（分支 mygo），不碰 main 工作区，不提交。
- 改完 `go vet ./...`、`go test ./...`；dev 已后台 watch 运行，改完自动重建；用 mygo-automation 截图核对（棋盘随宽度、悬浮卡位置）。
