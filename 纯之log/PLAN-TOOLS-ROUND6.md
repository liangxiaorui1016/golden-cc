# PLAN-TOOLS-ROUND6 — 悬浮窗页去掉预览 + 阵容卡片头像放大（2027-01-01）

用户 12:54 原话：
- 「我不需要界面的预览。你界面重新排版一下好吧」
- 「下面那些英雄头像在阵容的时候能大一点，哪怕一排少放几个呢，不然我都看不清楚好吧。」

## 任务

### 1. OverlayPage 去掉预览并重排

- **整块删除「预览」**（`预览` 标题 + 1:1 `OverlayContent` 预览框 + 预览列容器，含 `overlay-preview` / `overlay-preview-col` 这类 testID 一并去掉）。页面不再渲染悬浮窗内容的副本。
- 新布局（自上而下）：
  1. 页头（不动）。
  2. 控制条 Panel（保持现在的整行一行，含 logo+对局悬浮窗、开启/关闭按钮、样式 `ToggleGroup`（紧凑条/完整面板）、来源 `ToggleGroup`（强势阵容/我的收藏）、上一套/下一套、热键键帽、状态文案）；高度固定、不随样式变。
  3. 主体：当前来源的**阵容卡片栅格铺满整行**（按可用宽自适应 2–3 列等宽，区域内部 `Scroll`，页面整体不滚）。当前套仍描金边、点击切套。
- 页面不得出现大片空白（卡片铺满宽度与剩余高度）。

### 2. 阵容卡片：头像放大

- 卡片内英雄头像从 26px 放大到 **44–48px**（按卡片宽度自适应，最多 5–6 个一行，10 人排两行，允许换行不留空列），仍然落在卡片框内不溢出、不被窗口边裁。
- 卡片高度跟着放大（行内对齐，等宽等高，破除「一行只放 5 个还看不清」）。
- 其余照旧：等宽网格、官方头像、名字小字、点击切套、当前套金边；文字仍然极少。
- 悬浮窗本体（紧凑条 / 完整面板）的尺寸、样式、拖动、位置记忆、tab 等**全部不动**（只改 OverlayPage 页面 + 卡片）。

### 3. 测试与文档

- `Overlay.test.tsx`：删掉依赖预览的断言，改成用合适方式（如渲染 `OverlayContent` 的测试宿主 / `OverlayHarness`）继续覆盖紧凑条与完整面板的渲染、样式切换、tab、窗口尺寸、拖动把手；OverlayPage 相关断言改为：没有「预览」、有控制条、卡片网格在、卡片头像尺寸 ≥44 且不越界、点击卡片切套。
- 截图落 `tmp/overlay-r6-page-strip.png`、`tmp/overlay-r6-page-panel.png`、`tmp/overlay-r6-card.png`（卡片放大近看），自己 Read 核对：无预览、卡片铺满、头像清楚、无越界无大片空白。
- README / DESIGN 同步（页面去掉预览、卡片头像尺寸）。
- 只跑 `nsh test Overlay.test.tsx --target windows --headless`；`nsh check` 0 错、`nsh build` 过。

## 硬规则（同前）

代码零注释；只用 nsh-ui + 现有 `src/ui/*` + theme token；官方美术用数据 picture；不新增依赖；不动装备速查/Board/EntityDialog/data 层；无头不抢前台。

单条 lane：worktree `E:\workspace\golden-cc-wt-overlay6`（分支 `lane/overlay-r6`），负责 `src/pages/OverlayPage.tsx`、`src/components/overlay/*`（如需）、`Overlay.test.tsx`、`OverlayHarness.tsx`、README/DESIGN 对应段落。

## 合并后

- 主控合并、check/build/定向测试；派真机验证（r5+r6 一起：完整面板 tab 能否点、呼出焦点、拖动、clamp、去预览后页面观感、卡片头像大小）+ 审查子代理；推送。
