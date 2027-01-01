# 金铲铲助手 · UI 第五轮（2026-12-31 夜）

目标：① 再挖官方「激活档位」美术资源并落地；② 全应用范围内英雄/装备/海克斯（符文）/羁绊的悬停简介卡与点击详情弹窗。不新增任何代码注释；颜色优先用现有 theme token。

## 分工（2 条 lane 并行，各自独立 git worktree + 分支）

| lane | 分支 / worktree | 负责文件 | 改动 |
| --- | --- | --- | --- |
| tier-art2 | `lane/tier2` · `E:\workspace\golden-cc-wt-tier2` | `desktop/src/components/StatsDetail.tsx`、`desktop/src/components/TraitTierIcon.tsx`、可新增档位组件/资源、`desktop/src/data/statInfo.ts`、`desktop/theme-nsh.json`、`desktop/StatsDetail.test.tsx`、`desktop/assets/*` | 深挖官方档位美术：官方资料库 SPA、官方配置/图片目录、官方赛季数据其它字段与其它 mode 数据、官方 App/官网素材、Riot/TFT 官方系素材；每个候选 URL 要 200 且肉眼确认是官方档位图。找到就替换现在自绘的档位色环/徽章，用官方档位图；找不到要给出搜索证据并保留现有方案 |
| entity-cards | `lane/entity` · `E:\workspace\golden-cc-wt-entity` | 新增 `desktop/src/components/EntityHover.tsx` / `EntityDialog.tsx` / `src/data/entity.ts` 等共享模块；改 `CompCard.tsx`、`CompTableRow.tsx`、`CompDetail.tsx`、`DetailExtra.tsx`、`DetailSections.tsx`、`Board.tsx`、`HeroPortrait.tsx`、`OfficialLineups.tsx`、`OfficialLineupDetail.tsx`、`Explorer.tsx`、`Favorites.tsx`、`Home.tsx`、`ChangesPage.tsx`（如需）及对应测试 | 英雄 / 装备 / 海克斯 / 羁绊出现在任何地方（阵容卡片与表格行、阵容详情棋盘与推荐、推荐阵容列表与详情、数据检索结果、收藏、总览、版本变动卡片），鼠标悬停弹出简介卡（官方图 + 名称 + 类别 + 一句简介）；点击弹出详情弹窗（大图、名称、类别/费用/强化等级、完整官方描述、羁绊档位、装备合成路径等可得信息），关闭按钮 + ESC；资料库列表保留现有悬浮预览与点击进详情页；AI 页已有悬浮复制提示词不动 |

## 公共同步项

1. 不新增任何注释（文件头、行内、doc、TODO 都不要）。
2. 只改自己 lane 的文件，不改对方 lane 文件；`nsh.json` 两条 lane 都不改。
3. 探查一次拿全；联网/文件查找优先走 MCP（ai-search / scrapling / everything-search），不可用再退回命令行。
4. 验证：`nsh check` → `nsh build` → `nsh test --target windows --headless` 相关测试；改 UI 要浅/深截图自查（放 `desktop/tmp/`，不提交）。
5. 通过后只在各自分支 commit，不 push、不改 main。

## 合并与收尾（主会话做）

1. merge 两条分支回 main，解决冲突（重点关注 `StatsDetail.tsx`）。
2. 全量 `nsh test --target windows --headless`，补拍截图自查并发送给用户。
3. 同步 README / DESIGN；清理 worktree 与分支；推送 main。
