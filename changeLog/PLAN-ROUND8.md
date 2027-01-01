# 悬浮窗第 8 轮：速览/变阵/英雄 与统计区修正

## 用户原话拆解（7 条）

1. 顶部四统计（均排 / 前四 / 登顶 / 登场，标签在上、数值在下）没对齐，改成居中对齐。
2. 速览里「主C」整块没了（卡密95），别的阵容有 —— bug。
3. 速览变阵行的 `N 场`、`X%` 全部删掉（327 场 / 1,342 场 / 73.5% · 117 场 / 80.7% · 296 场）。
4. 装备 tab 的 91% / 76% 不管，装备 tab 不改。
5. 英雄 tab 里的 `3件`（装备件数）看不懂，删掉。
6. 变阵 tab 卡片太小、点不开，要能点开放大看。
7. 变阵 tab 卡片上的 `N 场`、`X%` 也不要。

## 实施

### A. StatCell 居中（`src/components/overlay/OverlayContent.tsx`）
- `StatCell` 的容器 `items-end` → `items-center`；每个 cell 给固定宽度（如 `w-14`）让四列等宽，标签中心与数值中心上下对齐。
- 只影响 `CoreBand` 里的四统计，其它布局不动。

### B. 主C 缺失 bug（`carries()`）
- 根因（已核实数据）：dataj `/comp/161`（卡密95）的 `heroes[]` 里所有 `isCarry` / `isSubCarry` / `isCore` 全是 false（35 套里 4 套如此：卡密95、永恩亚索、真实伤害、K/DA阿狸）→ `carries()` 过滤后为空 → `QuickLower` 只剩装备块，主C块整个不渲染。
- 修法：`carries()` 先走旗标；旗标为空时退回 `comp.equips` —— 按 `compHeroId` 分组计数（每件装备 1 次），件数降序、同件数按英雄顺序，取前 3 个，和 `units()` 里的格子对上。role 仍写「主C」。
- 卡密95 预期：崔斯特(3) / 史密奇(3) / 约里克(3) 三张主C卡，各带 comp.equips 里属于他的装备。
- 顺带：装备里点击展开的 items 等其它已有逻辑不动。

### C. 变阵去掉场次/胜率
- 速览 `BuildSummary`：删掉 `N 场` 与百分比两段（和中间的 `·`），只留 `N 人成型` + 头像行。
- 变阵 tab `GroupCard`：删掉 `overlay-win-rate` 与 `N 场` 两段，只留 `N 人`。
- 清理因此不再使用的变量与 testID。

### D. 英雄 tab 去掉 `N件`
- 删 `UnitRow` 里的 `gear` 文本、`roster` 的 `gear` 字段、`gearMark()` 函数。星星 `2★ 4.20` 保留。

### E. 变阵 tab 点开放大
- 新增 `signal` 记录当前放大的 peopleNum；默认列表 2 列小卡（现状 `GROUP_BOARD=20`）。
- 点卡片 → 只渲染这一个卡片，占满面板宽，`Board` 不传 `size`（走 fitSize 自动铺满，跟速览棋盘一样大），标题行 `N 人` + 右侧「收起」。
- 点「收起」回列表；切 tab、切阵容时重置放大态。
- 卡片 `role="button"`，accessibilityLabel 保持 `N 人变阵`。

### F. 不动
- 装备 tab（`ItemsSection`）、条件 tab、装备 91%/76% 一律不碰。

## 测试（只跑定向单文件，无头）
- `Overlay.test.tsx`：
  - 速览变阵行不含「场」「%」；
  - 变阵 tab 不含「%」「场」；
  - 英雄 tab 不含「件」；
  - 无旗标阵容 fixture（isCarry 全 false + `equips[].compHeroId`）渲染出主C块；
  - 点变阵卡片出现放大棋盘，点「收起」回列表；
  - 四统计数据对齐：`items-center` 类出现在 StatCell 上。
- `overlay-page.test.tsx`：断言受影响处同步。
- `nsh check` 0 错。
