# 金铲铲助手 · UI 第三轮优化计划（2026-12-31）

目标：继续收紧文字、加强视觉层次。不改数据层、不加新数据源、不改接口；颜色只用现有 theme token；所有改动不新增任何代码注释（含文件头、行内、TODO）。

## 分工（4 条 lane 并行，各自独立 git worktree + 分支）

| lane | 分支 / worktree | 负责文件 | 改动 |
| --- | --- | --- | --- |
| lineup | `lane/ui-lineup` · `E:\workspace\golden-cc-wt-lineup` | `desktop/src/pages/OfficialLineupDetail.tsx` | ① 删除顶部 4 格 StatStrip（发布时间/点赞已在页头副标题、阵容码有独立面板、可用阶段由阶段开关表达）；②「运营攻略」4 张卡默认折叠，只显示标题 + 一行摘要 +「展开」按钮，点击后展开全文并可「收起」 |
| home-news | `lane/ui-home-news` · `E:\workspace\golden-cc-wt-home-news` | `desktop/src/pages/Home.tsx`、`desktop/src/pages/NewsList.tsx`、新增 `desktop/src/newsMeta.ts` | ① 总览 4 个快捷入口从白色胶囊按钮改成等宽快捷卡：圆角图标块（chart-1..4 色）+ 标题 + 一行说明 + 箭头；保留 `打开数据检索` / `打开推荐阵容` / `打开公告` / `打开我的收藏` accessibilityLabel 与收藏数量徽章；② 公告列表与总览「最新公告」每行加类型徽章：版本更新 / 问题修复 / 活动 / 公告，版本公告带版本号（如 19.2d）；规则抽到 `src/newsMeta.ts` 两处共用 |
| cards-nav | `lane/ui-cards-nav` · `E:\workspace\golden-cc-wt-cards-nav` | `desktop/src/components/CompCard.tsx`、`desktop/src/components/CompTableRow.tsx`、`desktop/src/components/Sidebar.tsx` | ① 卡片与表格行的前四率/登顶率/出场率按阈值给 `up`/`down` 语义色（前四率 ≥55% up、<45% down；登顶率 ≥15% up；出场率不染色）；② 侧边栏分组标题加强层级（更深的字色 + 小金色圆点/色条，替代现在很淡的分隔线），保持分组名不变 |
| density | `lane/ui-density` · `E:\workspace\golden-cc-wt-density` | `desktop/src/components/DistributionBars.tsx`、`desktop/src/pages/CompDetail.tsx` | 名次分布从 8 行横条压成「一条堆叠比例条 + 下方 4 列紧凑图例（名次 + 百分比）」；保留 `名次分布` 标题与每行 `第 N 名 X%` 的 accessibilityLabel；数据与配色（rank-1..8）不变 |

## 公共同步项（所有 lane 必须遵守）

1. **不新增任何注释**（文件头、行内、doc、TODO 都不要）；碰到已有注释不要扩写。
2. 只改上表列出的文件（新增 `newsMeta.ts` 仅限 home-news lane），不改其它 lane 的文件。
3. 颜色只用 theme token 类或已有语义色（`text-up` / `text-down` / `text-gold` / `chart-*` / `rank-*` 等），不写字面色值；保留既有浅/深色适配。
4. 保持既有测试依赖的文案和 accessibilityLabel 不变：`运营攻略`、`前期过渡`、`最新公告`、`打开数据检索`、`打开推荐阵容`、`打开公告`、`打开我的收藏`、`名次分布`、`查看…`、`复制阵容码` 等。
5. 每个 lane 在工作树里跑：`nsh check` → `nsh build` → 定向 `nsh test <相关测试文件> --target windows --headless --filter "<测试名>"`；不跑全量。改完 UI 需用临时测试截图（放 `desktop/tmp/`，git 忽略）自查浅色与深色，确认无溢出、无裁字。
6. 验证通过后只在各自分支 `git add` + `git commit`，不 push、不改 main。

## 合并与收尾（主会话做）

1. 依次把 4 个分支 merge 回 main，解决冲突（大概率出现在 `App.test.tsx` / `screenshots.test.tsx`）。
2. 跑全量 `nsh test --target windows --headless`，再跑版本变动 live 截图相关测试确认无回归；补拍受影响页面截图自查。
3. 更新 `desktop/README.md`、`desktop/DESIGN.md` 对应描述；清理临时截图与 worktree/分支。
4. 推送 main 到远端。
