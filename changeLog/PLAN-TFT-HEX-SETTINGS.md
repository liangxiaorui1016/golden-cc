# PLAN — 平台切换挪进设置 + 云顶资料库-海克斯

## 范围

1. **平台切换挪到「设置」页**：从 `Sidebar.tsx` 顶部移除平台切换控件（金铲铲 / 云顶之弈），侧栏恢复成加双端之前的样子；在 `SettingsPage.tsx` 加一个「平台」Field（`ToggleGroup` 金铲铲 / 云顶之弈，样式跟现有「外观」一致），切换仍调 `setPlatform`，行为不变（缓存重置、路由守卫、Storage 记忆都照旧）。
2. **云顶模式补「资料库-海克斯（强化符文）」**：`PLATFORM_FEATURES.tft.statsHex` 改 `true`，把之前隐藏的入口放出来，数据用自算（与 `src/tft_cli` 的 `augment_rank` 同口径）。

不做：版本变动、登录/我的数据（暂不做）。

## 云顶海克斯排行（自算）口径

- 静态：`hex.js`（`game.gtimg.cn/images/lol/act/img/tft/js/hex.js`，361 个 `DA_*`，中文名/品质/描述/图标）——`tftSeason()` 里已有。
- 对每个 `DA_*` key 调 `tft_match_overview`（`filterOptions: "[{\"type\":\"augment\",\"key\":\"DA_xxx\"}]"`，B 组同现有 `tft.ts` 的窗口参数）→ `total_games, top4_cnt, top1_cnt, avg_rank`。
- 全量分母：同窗口不带 `filterOptions` 的 `tft_match_overview.total_games`。
- 行：`augmentId=DA_xxx`、`name`、`rarity(品质)`、`icon`、`avgPlacement=avg_rank`、`top4Rate=top4_cnt/total_games`、`topRate=top1_cnt/total_games`、`playRate=total_games/全量分母`、`sampleCount=total_games`；`sampleCount=0` 的过滤掉；按 `avgPlacement` 升序。
- 耗时：361 次请求、保持现有 1s 节流（`throttled`）→ 约 9 分钟，**一次**；结果按 `版本+日期` 存进 `Storage`（TTL 24 小时），之后页面秒开；提供「重新统计」按钮。
- 进度：`StatsPage`（kind=hex，云顶模式）首次进入无缓存时显示说明 + 「开始统计」按钮 + 进度（n/361）；可在页面内看进度，中途离开任务继续（模块级任务状态），完成后写 Storage 并刷新列表。有缓存直接显示表。
- 列表行沿用现有 `StatsPage` 的表格（列：排名/名称/均排/前四率/登顶率/登场率/场次）。点击行：云顶模式下 `HexDetailPage` 只显示能拿到的（图标/名称/品质/描述 + 排行数值），jcc 专属的「推荐英雄 / 适用阶段 / 视频 / 阵容」块在云顶整块不渲染；没有详情字段就不跳转也行（由实现决定，保持不出现「暂无」空块）。
- `platformStats("hex")` 云顶分支：读缓存（没有就空 + 由页面引导统计）。

## 步骤（worktree）

worktree：`E:\workspace\golden-cc-wt-hex`，分支 `lane/tft-hex`（从 main 拉）；完成后合回 main。

### S1 — 实现（1 个子代理）
- `Sidebar.tsx`：删掉平台切换块（`platform-switch` testID、ToggleGroup、相关 import），侧栏恢复原样。
- `SettingsPage.tsx`：加「平台」Field（ToggleGroup：金铲铲 / 云顶之弈，`accessibilityLabel` 分别文件名），说明文案简短。
- `tft.ts`：`tftAugmentRankBoard`（自算 + 进度回调 + 缓存/断点续跑可简化为整体缓存）；`platform.ts`：`PLATFORM_FEATURES.tft.statsHex = true`、`platformStats` 云顶分支接上（读缓存）。
- `StatsPage.tsx`：云顶 hex 的统计引导/进度 UI（开始统计、进度、完成刷新）；其它 kind 不变。
- `HexDetailPage.tsx`：云顶模式按可得数据渲染、缺的块不渲染。
- 顺带自查：对照 `5df3806^`（加双端之前）的 desktop，确认金铲铲/云顶界面除了「设置页多一项平台切换」外没有其它不该有的变化；有的话报告。

### S2 — 统一测试（同子代理，实现完一次性跑）
- `nsh check` 0 错、`nsh build` 过；更新受影响的测试（Platform.test 里 `platform-switch` 相关、能力矩阵 statsHex=true、旧断言）+ 新增云顶海克斯测试（离线夹具）；无头跑受影响测试文件（不跑全量、不跑 screenshots）到绿。
- 之后由另一个子代理审查 → 修 → 合并 main → push → 删 worktree。

## 验收
- 侧栏顶部没有平台切换；设置页里有「平台」切换，切了立即生效、重启记住。
- 云顶模式资料库「海克斯」可见；首次点进有「开始统计」引导（~9 分钟、带进度），完成后出排行；第二天/重开有缓存直接看。
- 金铲铲模式一切照旧（海克斯页原样）。
- 代码零注释。
