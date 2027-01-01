# 金铲铲助手 · UI 第四轮（2026-12-31 夜）

目标：三处全部换成官方美术资源或官方组件，去掉自绘替代图形。不新增任何代码注释；颜色优先用现有 theme token。

## 分工（3 条 lane 并行，各自独立 git worktree + 分支）

| lane | 分支 / worktree | 负责文件 | 改动 |
| --- | --- | --- | --- |
| tier-art | `lane/tiers` · `E:\workspace\golden-cc-wt-tiers` | `desktop/src/components/StatsDetail.tsx`、`desktop/src/data/statInfo.ts`、可新增 `desktop/src/components/TraitTierIcon.tsx`，`desktop/src/theme-nsh.json`，`desktop/StatsDetail.test.tsx` | 羁绊详情的「激活档位」不再用自绘灰色圆圈数字。官方赛季 traits 数据每档自带 `color`（1/2/3/5）与 `picture` / `icon_dark`：先调研官方档位配色与是否有官方档位美术（gtimg 图床、官方页面渲染方式），把每档改成「官方羁绊图标（按档位官方色/官方素材）+ 阈值徽章 + 说明」的左图右文行；无图才回退首字 |
| mechanic-art | `lane/mechanic` · `E:\workspace\golden-cc-wt-mechanic` | `desktop/src/pages/ChangesPage.tsx`、`desktop/src/data/changes.ts`、可新增 `desktop/assets/*`，`desktop/changes-fixtures.ts`、`desktop/changes.test.tsx` | 版本变动「机制」类条目的图标不再是自绘齿轮（`Icon name="settings"`）。按名称在官方赛季数据（海克斯/装备/羁绊/英雄）里匹配回填官方图（处理「纹章之书 II」「贪欲恶魔 I」这类等级后缀、钥匙/密钥等写法差异）；能确认的其它官方来源（必须官方域名，需加 `nsh.json` network 白名单，或本地打包进 `assets/`）也可以；匹配不到的条目回退官方金铲铲 logo，不再出现齿轮 |
| tray-icon | `lane/tray` · `E:\workspace\golden-cc-wt-tray` | `desktop/App.tsx` 或新增 `desktop/src/tray.ts`、`desktop/nsh.json`、`desktop/App.test.tsx` | Windows 托盘现在是系统默认图标。在 App 启动时通过 `nsh/desktop` 的 `Tray` 设置图标为官方金铲铲 logo（`assets/jcc-logo.png`），带 tooltip 与菜单（显示主窗口 / 退出）；`onClick` 显示/聚焦主窗口；无头测试下不崩（`isAvailable` 守卫）。同时补 `nsh.json` 的 `icon` 字段 |

## 公共同步项（所有 lane 必须遵守）

1. 不新增任何注释（文件头、行内、doc、TODO 都不要）；已有注释不要扩写。
2. 只改上表列出的文件，不改其它 lane 的文件；`nsh.json` 仅 tray-icon lane 可改。
3. 颜色用 theme token 或已有语义色，不写字面色值；保持浅/深色适配。
4. 保持既有测试依赖的文案和 accessibilityLabel 不变（`激活档位`、`查看…的变动` 等）。
5. 每个 lane 在工作树里跑：`nsh check` → `nsh build` → `nsh test --target windows --headless` 定向测试；改 UI 的用临时截图（放 `desktop/tmp/`）自查浅色和深色，确认无溢出、无裁字。
6. 验证通过后只在各自分支 `git add` + `git commit`，不 push、不改 main。

## 合并与收尾（主会话做）

1. 依次 merge 3 个分支回 main，解决冲突（大概率在 `App.test.tsx` / `screenshots.test.tsx`）。
2. 跑全量 `nsh test --target windows --headless`，补拍受影响页面截图自查。
3. 同步 `desktop/README.md`、`desktop/DESIGN.md`。
4. 清理 worktree 与临时分支，推送 main。
