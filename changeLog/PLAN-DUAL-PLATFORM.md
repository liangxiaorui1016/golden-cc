# PLAN — 桌面端双端切换（金铲铲 / 云顶之弈）

## 目标

在 NSH 桌面端 `desktop/` 左侧栏加一个平台切换按钮；切到「云顶」后所有页面数据换成云顶之弈（掌盟统计 + 腾讯官方云顶静态），界面 / 布局 / 交互与金铲铲一致。云顶数据源已在 `src/tft_cli/` 实现并实测（CLI `tft` + MCP `tft-mcp`），桌面端照它的请求构造与归一化口径移植。

## 工作方式

- 全程在 worktree：`E:\workspace\golden-cc-wt-dual`（分支 `lane/dual-platform`）；**不改 main 的 `desktop/`**；全部完成后合回 main。
- 所有代码零注释；界面文案中文、术语沿用现有（阵容排行 / 资料库 / 前四率 / 登场…），不新增中英混排、不自造词。
- 实现阶段不跑测试；等 S1、S2 都做完后在 S3 统一跑一次。
- 不动 `desktop-mygo/`、`src/jcc_cli/`、`src/tft_cli/`。

## 页面可用性矩阵（云顶模式）

| 入口 | 云顶 | 说明 |
|---|---|---|
| 总览 | ✅ | `tft_match_overview` + 阵容排行 |
| 阵容排行 / 阵容详情 | ✅ | `tft_lineup_rank` / `tft_lineup_all_detail` + `tft_lineup_position` |
| 资料库：英雄 / 装备 / 羁绊 | ✅ | `tft_hero_rank` / `tft_equip_rank` / `tft_trait_rank` |
| 资料库：海克斯 | ❌ 隐藏 | `tft_augment_rank` 恒 `result:101 访问受限` |
| 数据检索 | ❌ 隐藏 | 掌盟无检索器 |
| 推荐阵容 | ❌ 隐藏 | 官方阵容库是金铲铲（jcc.qq.com） |
| 版本变动 | ❌ 隐藏 | dataj changes 是金铲铲 |
| 公告 | ❌ 隐藏 | jcc.qq.com 公告 |
| 装备速查 | ✅ | 用云顶官方赛季静态（gtimg tft js） |
| 悬浮窗 | ✅ | 同阵容排行 / 详情数据 |
| 我的收藏 | ✅ | 收藏按平台分桶 |
| 登录 / 我的数据 | ❌ 隐藏 | 微信绑定是金铲铲 |
| AI：Skills / MCP | ✅ 改文案 | 云顶模式展示 `tft` / `tft-mcp` 配置 |
| 设置 / 关于 | ✅ | |

## 步骤（依次派子代理）

### S1 — 平台状态 + 云顶数据层（地基）

- `store.ts`：新增 `platform` signal（`"jcc" | "tft"`，默认 `jcc`）+ `setPlatform` + `Storage("golden-cc.platform")` 持久化；切平台时清掉按平台区分的模块级缓存。
- 新增 `data/tft.ts`（或 `data/tft/`）：移植 `src/tft_cli/stat.py`、`static.py` 的请求构造与归一化，对接：
  - `POST https://mlol.qt.qq.com/go/exploit/proxy`（`mlol.qt.qq.com`、`*.gtimg.cn` 都已在 `nsh.json` 白名单，确认即可）；
  - 静态：`game.gtimg.cn/images/lol/act/img/tft/js/{chess,equip,hex,job,race}.js` + `tfth5lib/v1/versionconfig.json` → 与 `OfficialSeason` 同形的云顶赛季静态（图标 / 中文名 / 装备合成表）。
  - 函数：`tftVersions`、`tftCompRank`、`tftCompDetail`、`tftCompPosition`、`tftHeroStats`、`tftEquipStats`、`tftTraitStats`、`tftOverview`、`tftGroupList`、`tftSeason`。
  - 归一化目标：`types.ts` 现有模型（`CompSummary` / `CompDetail` / `CompHeroesPiece` / `CompEquipsPiece` / `CompHexesPiece` / `BattleBuildPiece` / `StatsRowMap` / `OfficialSeason` …）。
- 新增 `data/platform.ts`：统一入口（`activePlatform()` + 分派 `platformCompRank` / `platformCompDetail` / `platformCompPiece` / `platformStats` / `platformSeason` / `platformHexComps` / `platformExplorer` / `platformChanges` / `platformNews` …）；云顶不支持的入口返回明确的「不支持」结果，不伪造数据。

### S2 — 界面接线

- `components/Sidebar.tsx`：导航区顶部加平台切换（ToggleGroup：金铲铲 / 云顶）。
- 所有页面里直接 import 的 dataj / official / zm / changes / media 调用，改为走 `data/platform.ts` 分派。
- 云顶模式下：按「页面可用性矩阵」隐藏侧栏入口；当前路由若落在被隐藏页面（例如切平台时正停在数据检索），自动 `goComps()`；资料库 `goStats("hex")` 在云顶回退到英雄。
- 收藏：`favorites.ts` 的 key 带平台前缀（金铲铲旧数据视为 jcc）。
- 悬浮窗：OverlayPage / OverlayContent 数据走 platform 分派。
- AI Skills / MCP 页：按当前平台切换文案与配置示例（云顶给 `tft` / `tft-mcp`）。
- 空数据按现有规则：整块不渲染 / 短提示，不写「暂无」。

### S3 — 统一验证（实现全做完后一次性跑）

- `nsh check` 0 错、`nsh build` 过。
- 测试：数据层纯函数测试（TFT 归一化 / 参数构造 / 离线 fixture）+ 受影响现有测试；无头（`--headless`），不跑全量、不跑 screenshots 测试。
- 失败路径：接口失败给短提示，不崩。

### S4 — 审查 + 合并

- 审查子代理只读审 diff（对照本计划与可用性矩阵；零注释；默认金铲铲行为与现状一致）。
- 修完红点后合并回 main，`nsh check` 复跑，提交推送，删 worktree。

## 验收清单

- 默认启动 = 金铲铲，原有页面数据与现状一致（回归）。
- 切到云顶：侧栏入口按矩阵显示；总览 / 阵容排行 / 阵容详情 / 资料库（英雄·装备·羁绊）/ 装备速查 / 悬浮窗 / 收藏 全部有真数据。
- 切回金铲铲恢复原样；重启后记住上次平台。
- 代码零注释。
