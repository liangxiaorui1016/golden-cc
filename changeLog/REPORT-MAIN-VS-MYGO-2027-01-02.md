# main（NSH）与 mygo（MyGo/Go）分支功能差异对比报告

生成时间：2027-01-02 · 只读调研（未修改任何源码、未切分支、未 commit/push）
基准：`main = dbd850b`（NSH React/TS 版，代码在 `desktop/`），`mygo = 8fea944`（MyGo Go 版，代码在 `desktop-mygo/`，并在 `4018858` 恢复了 `desktop/`）

---

## 一、结论先行

**main 没有"落后于 mygo"。用户担心的方向只成立了一半，且不成立的那一半才是重点。**

1. **在 NSH `desktop/` 这条线上，main 不但不落后，反而领先 mygo 分支里的 `desktop/` 4 个实质提交**（`ee84c0a` / `bf2604b` / `c5c8ca7` / `2c6314b`），
   等价于 `git diff --shortstat 65851c4 main -- desktop/` = **41 个文件、+2581 / -414 行**。
   根因：`mygo` 分支的 `desktop/` 是 `4018858` 从 `65851c4` 整包拷回来的**快照**，其内容与 `5df3806`（main 双端切换那个提交）的 `desktop/` **逐字节相同**（`git diff --stat 7ea822e 65851c4 -- desktop/`、`git diff --stat 65851c4 5df3806 -- desktop/` 均为空）。
   而 `main..mygo` 的 48 个提交里，**`4018858` 之后没有任何一个提交再动过 `desktop/`**（逐提交 name-only 统计：全部 `nsh=0`）。所以 mygo 分支里的 NSH 副本自 2027-01-02 00:25 起被冻结。

2. **但在"产品功能"层面，accurately 说：两条线是两个不同技术栈的并行实现，`main` 缺 5–8 项 mygo 独有的用户可感知功能。**
   `main` 完全没有 `desktop-mygo/` 目录（181 个文件 / 86 个非测试 `.go`），所以 MyGo 桌面端本身就是 mygo 分支独有的东西。

3. **mygo 的主要工作量（`main..mygo` 48 个提交）绝大部分不是"main 落后"，而是并行实现 + 移植对齐。**
   仓库自带文档 `changeLog/PLAN-MAIN-PARITY.md`（mygo 分支）自己写明：来源是"main 比 mygo 多 7 个实质提交"，然后拆 T1–T13 逐票把这些功能**移植进 Go 版**。
   我在 main 的 `desktop/src` 里核对了 T1–T13 每一项的对应实现，**main 侧全部存在**，因此这批 ticket 不是"main 落后"，而是"mygo 在追赶 main"。

4. **真正"main 落后"的只有 mygo Go 版独有的少数新增**（详见第三节 A 类），核心是 3 条：
   - **AI Skills 直接分析（直连 LLM + 模型配置 + 连通性测试）** —— main 只能复制提示词。
   - **独立的「阵容趋势」页 + 云顶趋势真实数据** —— main 只有详情页内嵌折线小图，且云顶 `trend` 字段是空占位。
   - **阵容最小场次门槛 10 场 + 金铲铲出场率 X.XX/8 口径** —— main 都没有。

---

## 二、事实基线

| 项 | 值 | 证据命令 |
|---|---|---|
| merge-base | `ac5e32f`（2027-01-01 21:39 "过程文件夹改名：纯之log -> changeLog"） | `git merge-base main mygo` |
| `main..mygo` | **48 个提交** | `git rev-list --count main..mygo` |
| `mygo..main` | **11 个提交**（7 个实质 + 4 个合并） | `git rev-list --count mygo..main` |
| main 独有实质提交 | `ed7aa42` `5df3806` `ee84c0a` `915fb44` `bf2604b` `c5c8ca7` `2c6314b` | `git log --graph --oneline mygo..main` |
| mygo 独有目录 | `desktop-mygo/`（181 文件，86 个非测试 .go） | `git ls-tree -r --name-only mygo desktop-mygo \| wc -l` |
| main `desktop/` 文件数 | 144 | `git ls-tree -r --name-only main desktop \| wc -l` |
| mygo `desktop/` 文件数 | 138 | `git ls-tree -r --name-only mygo desktop \| wc -l` |
| mygo `desktop/` 内容基线 | = `5df3806` 的 `desktop/`（逐字节相同） | `git diff --stat 65851c4 5df3806 -- desktop/` → 空 |
| `4018858` 之后 mygo 是否改过 `desktop/` | **否**（48 个提交里 `desktop/` 命中数全为 0，除 `4018858` 自身 +138） | 逐提交 `--name-only` 统计 |
| `src/tft_cli/`（Python CLI/MCP） | **两侧完全一致**（T11 已同步 main 的 augment 实现） | `git diff --stat mygo main -- src/tft_cli/` → 空 |

---

## 三、mygo 有、main 没有（按用户可感知功能归类）

### A 类：真·mygo 独有（main 源码核对确认无对应实现）

#### A-1 AI Skills 直接分析（直连 LLM）

| | |
|---|---|
| mygo commit | `78b3a06`（AI Skills 改为直接分析）、`1beca15`（设置页 AI 模型加「测试」按钮） |
| mygo 文件 | `desktop-mygo/internal/ui/pages/ai_skills.go`（改为"进入技能页"）、`desktop-mygo/internal/ui/pages/ai_skill.go`（**新增 428 行**：提示词可编辑/保存/恢复默认、"选择分析阵容"、"我的手牌"、"最近几局的名次和阵容"、"立即分析"、"分析结果"）、`desktop-mygo/internal/data/ai_run.go`（**新增 448 行**，LLM 调用层）、`desktop-mygo/internal/app/ai.go`（**新增 385 行**）、`desktop-mygo/internal/ui/pages/settings.go`（模型配置） |
| main 核对 | `git show main:desktop/src/pages/AiSkillsPage.tsx`（92 行）**只能复制提示词**：`Clipboard.writeText(skill.prompt)` + toast「已复制提示词」，副标题仍是"点一下卡片，把提示词复制给 AI。" |
| main 是否有 LLM 调用 | **无**：`git grep -ln "chat/completions\|apiKey\|API_KEY\|Authorization\|openai\|model:" main -- desktop/src` → **0 命中** |
| main 设置页是否有模型配置 | **无**：`git show main:desktop/src/pages/SettingsPage.tsx`（73 行）只有「平台」两个 ToggleGroup 项 + 「外观」`

#### A-2 设置页 AI 模型「测试」连通性按钮

- commit：`1beca15`（探测 `/models`）
- mygo 文件：`desktop-mygo/internal/data/ai_run.go`(+38)、`desktop-mygo/internal/ui/pages/settings.go`(+32)
- main 核对：main 的 `SettingsPage.tsx` 没有 AI 模型输入框，`git grep -n "models" main -- desktop/src` → **0 命中**
- 结论：**真落后**（依附 A-1）

#### A-3 独立的「阵容趋势」页

| | |
|---|---|
| mygo commit | `78b3a06`（趋势页：三列数字 + 表头）、`0c5c877`（放大英雄/装备图标、过滤无效趋势点、三列左对齐、返回保留指标） |
| mygo 文件 | `desktop-mygo/internal/ui/pages/comp_trend.go`（**新增 310 行**）、`desktop-mygo/internal/data/trends.go`（**新增 207 行**）、`desktop-mygo/internal/ui/pages/comp_trend_test.go` |
| main 核对 | main **没有趋势页**。趋势只存在于阵容详情页内嵌区：`desktop/src/components/DetailExtra.tsx:116` 的 `CompTrend(props)` → `TrendBars.tsx`（85 行，NSH `Plot` 折线小图，`slice(-10)` 取近 10 个点）。`desktop/src/store.ts` 的 route 表（`comps/comp/explorer/official/official-detail/hex-detail/news/news-detail/changes/favorites/profile/stats/ai-skills/ai-mcp/about/settings/equip-quick/overlay/home`）**无 trend 路由** |
| 仓库自述 | `changeLog/PLAN-MAIN-PARITY.md`：「未做项：云顶下「阵容趋势」页仍为占位（**main 无此页，属 mygo 独有功能**，无对应云顶数据源）」 |

#### A-4 云顶（TFT）阵容趋势真实数据

| | |
|---|---|
| mygo commit | `d3a64e8`（T12：按日拉云顶排行拼日点）、`c5a3f57`（修"趋势只剩 1 套"） |
| mygo 文件 | `desktop-mygo/internal/data/tft_trends.go`（**新增**：`tftTrendDays = 7`、`tftTrendRankCap = 100`，逐日调 `TftCompRank`）、`desktop-mygo/internal/data/tft_platform.go` |
| main 核对 | main 的 `desktop/src/data/tft.ts` 云顶 detail 里 `trend` 是**硬编码空占位**：`trend: { compId, trend: [] }`（第 1099 行、1412 行两处） |
| main 是否有趋势抓取 | **无**：`grep -n "tftTrend\|TftTrend\|日排行" main:desktop/src/data/tft.ts` → **0 命中** |
| 结论：**真落后**（main 只有占位，mygo 有 7 天真实日点） | |

#### A-5 阵容最小场次门槛 10 场

| | |
|---|---|
| mygo commit | `0b054d1`「阵容最小场次门槛 10 场：不足的从全站列表隐藏，详情页给提示」 |
| mygo 文件 | `desktop-mygo/internal/data/dataj.go`：`const CompMinSamples = 10` + `CompShortSamples` / `CompShortCount` / `CompEnoughSamples` / `CompVisible`；接入 `comp_list.go`、`comp_detail.go`、`explorer.go`、`favorites.go`、`home.go`、`overlay/derive.go`、`data/trends.go`、`data/ai_run.go` |
| main 核对 | **无此门槛**：`grep -rn "minSamples\|MIN_SAMPLES\|最小场次\|MIN_GAMES" main:desktop/src/` → **0 命中**。`desktop/src/pages/CompList.tsx:94` 的 `rows` 过滤只按 `tier` + `query`，没有 sampleCount 过滤；`sampleCount` 在 `dataj.ts` 里只用于排序/取值 |
| 结论：**真落后** | |

#### A-6 金铲铲出场率显示为 `X.XX/8`（口径）

| | |
|---|---|
| mygo commit | `4d2e1f3`「数字口径统一：出场率按 dataj 口径显示为 X.XX/8」、`2ee9bfb`（T13：云顶按百分比显示、金铲铲保持 X.XX/8） |
| mygo 文件 | `desktop-mygo/internal/ui/components/format.go`：`FormatPickRate` → `+"/8"`（2 位小数）；`FormatPlayRate` 按 `data.CurrentPlatform()` 在 tft 下退回 `FormatPercent`。接入 `comp_card.go`/`comp_table_row.go`/`stat_bars.go`/`stats_detail.go`/`stats_preview.go` |
| main 核对 | **无 `/8` 口径**：`git grep -n '"/8"\|/8\b' main -- desktop/src` 只命中 `changes.ts:875` 的 `/ 86400000`（无关）。`desktop/src/components/CompCard.tsx:138`、`pages/CompDetail.tsx:164` 出场率一律走 `formatPercent(comp.pickRate)` → `"X.X%"` |
| 结论：**展示口径差异**（mygo 有 /8，main 全是 %）。算不算"main 落后"取决于口径选择——不是功能缺失，是设计分歧 | |

#### A-7 云顶详情+站位请求并发（免 1 秒排队）

| | |
|---|---|
| mygo commit | `b8998f5`「云顶详情+站位请求免 1 秒排队：实测并发不被掌盟限流（进详情 ~1.2s→~0.3s）」 |
| mygo 文件 | `desktop-mygo/internal/data/tft.go`(+15：`tftBurstKey` / `withTftBurst` / `tftBurstRequested`，在 `tftThrottle` 开头绕过节流)、`tft_burst_test.go`、`tft_platform.go` |
| main 核对 | main 的 `desktop/src/data/tft.ts:82` 仍是 `const TFT_MIN_INTERVAL_MS = 1000`，第 152–162 行的 `sleep` + `if (wait > 0) await sleep(wait)` 全局 1 秒节流；**无 burst 旁路**（`grep -n "queue\|enqueue\|serial\|burst" main:desktop/src/data/tft.ts` 只命中 `queue_id`/`queueId` 这类数据结构名） |
| 结论：**真落后**（main 云顶进详情仍是 1 秒排队） | |

#### A-8 详情页返回来源页

| | |
|---|---|
| mygo commit | `78b3a06`（"详情返回来源页"） |
| mygo 文件 | `desktop-mygo/internal/ui/pages/comp_detail.go`：`compDetailBackPre = "返回"`，返回按钮文案 = `"返回" + app.NavLabel(route.Back)`，动作 = `a.Back()` |
| main 核对 | main 写死：`git show main:desktop/src/pages/CompDetail.tsx` 第 85–86 行 `accessibilityLabel="返回阵容排行"` + `onPress={goComps}`（永远回阵容排行）。main `store.ts` 里只有 `hex-detail` 有 `hexDetailBack` 记忆机制，`comp` 路由没有 |
| 结论：**真落后**（小功能） | |

#### A-9 整个 MyGo/Go 桌面端实现

- `desktop-mygo/`：181 个文件 / 86 个非测试 `.go`（`internal/data`、`internal/ui/components`、`internal/ui/pages`、`internal/ui/overlay`、`internal/ui/shell`、`internal/app`、`internal/overlay`）
- main **完全没有** `desktop-mygo/` 目录（`git ls-tree --name-only main` 无此条目）
- 来源提交：`053986f`（Phase 0）→ `0de71f6`（Phase 2 数据层 Go 化）→ `0531303`（Phase 3 骨架）→ `c02bd44`…`17afbf3`（Phase 4 lane A–G）→ `2b34fb9`（Phase 6 打包收尾）
- 这是 mygo 分支**最大体量的独有资产**，但它不是"main 少了功能"，而是"main 没走 Go 这条技术栈"

#### A-10 全局静音（启动关闭 UI 组件提示音）

- commit `c93e7df`，文件 `desktop-mygo/main.go`（2 行）
- main 核对：`git grep -n "CrychicUI\|静音\|sound\|audio\|Sound" main -- desktop` → **0 命中**。NSH 侧没有 CrychicUI 组件音、也没有该音效机制
- 结论：**MyGo 栈独有的实现细节，NSH 侧不存在对应问题**（不算 main 落后，是 N/A）

---

### B 类：mygo 独有提交，但 main 侧**已有等价功能**（不能算"main 落后"）

判定方法：不看 commit message，直接 `git show main:desktop/src/...` 读源码核对。

| mygo commit | 声称的功能 | main 核对结论（源码级） |
|---|---|---|
| `0c5c877` | 趋势页放大图标/过滤无效点/三列左对齐/返回保留指标 | 依赖 A-3 的独立趋势页，main 无此页；其"过滤无效点"思想 main 的 `TrendBars.tsx` 有等价 `filter(point => point.top4Rate !== null && Number.isFinite(...))` |
| `1beca15` | 设置页 AI 模型「测试」按钮 | 见 A-2：main 无 AI 模型配置，属 A 类 |
| `2137a75` | 去掉标题栏外观切换按钮；左上角加 logo 按钮收起/展开侧栏 | **main 早已有**：`desktop/src/components/AppTitleBar.tsx`（与 mygo 的 `desktop/` 副本逐字节相同，89 行）就是 logo 按钮 + `toggleSidebar()`、`accessibilityLabel={sidebarCollapsed() ? "展开侧边栏" : "收起侧边栏"}`，本来就没有外观切换按钮。我的 mygo 提交只是把 Go 版对齐到 NSH 现状 |
| `0e9cde9` | PageHeader 补 Actions 槽，8 处页头按钮回到标题右侧同一行 | **main 早已有**：`desktop/src/ui/PageHeader.tsx`（两侧逐字节相同，28 行）签名就是 `props: { title, subtitle?, actions?: JSX.Element, eyebrow?, meta? }`，已渲染 `props.actions` 与 `props.meta`。属 Go 版补齐 |
| `c93e7df` | 全局静音 | 见 A-10 |
| `a3b2d57` | UI 回归三轮修复（头像铺满六边形、悬浮卡置顶、弹窗宽度、间距、登录页居中、收藏按钮、表格行点击、阶段构筑头像 id） | **NSH 侧无对应缺陷可查**：这些是 Go/CrychicUI 实现自身的排版问题。NSH 侧同名组件（`HeroPortrait.tsx`、`EntityDialog.tsx`、`PageHeader.tsx`）都在 main 里存在且未被此提交触及。**未逐像素验证**，标为「Go 实现差异」 |
| `3c11d2d` | 标题栏去掉应用名文字（两平台都不显示） | **main 早已不显示应用名文字**：`desktop/src/components/AppTitleBar.tsx` 的标题栏里只有 logo + `Icon` 窗口按钮，无任何应用名 `Text`。Go 版对齐 |
| `602db29` (T1) | 平台骨架：设置页平台切换 + preference 持久化 + 侧栏能力矩阵 | **main 已有**：`desktop/src/pages/SettingsPage.tsx` 有「平台」ToggleGroup（`jcc`/`tft`）+ `setPlatform`；`desktop/src/data/platform.ts` 有 `PLATFORM_FEATURES` 能力矩阵（main 的矩阵还比 mygo 的 desktop 副本更宽，见第四节） |
| `dc9de2b` (T2) | 云顶数据层移植（掌盟统计 + 腾讯官方静态 + 平台分派） | **main 已有**：`desktop/src/data/tft.ts` = **2744 行**（mygo 的 desktop 副本只有 2062 行）；`desktop/src/data/platform.ts` = 1090 行（mygo 副本 1042 行） |
| `4542662` (T3) | 云顶页面接入（各页走平台分派） | **main 已有**：`platform.ts` 的 `platformExplorer` / `platformExplorerChoices` / `platformNewsList` / `platformNewsDetail` / `platformOfficialLineups` / `platformOfficialLineup` 在 main 里全部 return 真实实现；mygo 的 desktop 副本里这些分支还是 `unsupported("...该入口在云顶模式隐藏")` |
| `fabf999` (T4) | 云顶海克斯自算排行：逐项统计 361 个强化符文 + 缓存 + 进度 | **main 已有**：`desktop/src/pages/StatsPage.tsx` 有 `platformAugmentTask` / `platformAugmentBoard`，文案与 mygo Go 版**逐字相同**（"正在统计 …/… 个强化符文，首次约 9 分钟。…"、"云顶没有现成的强化符文排行接口，需要按当前版本逐个统计…24 小时内再次打开可直接查看。"）；`tft.ts` 有 `tftAugmentRarityLabel` / `tftAugmentRows` / `tftAugmentCache` / `TFT_AUGMENT_TTL = 24h`。来自 main 的 `bf2604b` |
| `9d53b49` (T5) | 云顶悬浮窗接入与站位棋盘：position 接口补齐阵型 | **main 已有**：`desktop/src/data/platform.ts` 有 `platformCompPositionData`；`tft.ts` 有 `TFT_BOARD_COLS/ROWS`、`tftBoardCell`、`tftLocationCell`、`tftPositionCells`、`tftCompPosition`。来自 main 的 `2c6314b` |
| `15e785c` (T7) | 悬浮窗关掉再开保持上次选中的阵容（按 compId 记忆） | **main 已有**：来自 main `2c6314b`「开关保持选中阵容」 |
| `e21097d` (T9) | AI Skills 悬浮卡改右侧展开（对齐 main） | **main 已有且早于 mygo**：`desktop/src/pages/AiSkillsPage.tsx:25` 就是 `placement="right"`（mygo 的 desktop 副本还是 `placement="bottom"`）。来自 main `c5c8ca7`。commit message 自己写了"对齐 main" |
| `003262a` (T10) | 官方阵容详情对齐 main：阵容码移到阶段站位下方、条件文案与空块门控 | **main 已有**：`desktop/src/pages/OfficialLineupDetail.tsx` = **431 行**（mygo 副本 380 行）；第 217–218 行就是条件文案 `"这套阵容还没有提供分阶段站位，可以先看下方的阵容码与右侧的海克斯推荐。"` / `"...可以先看右侧的海克斯推荐。"`。来自 main `c5c8ca7` |
| `7b497c0` (T11) | 同步 main 的 `tft_cli` 海克斯自算排行实现 | **main 已有**：`git diff --stat mygo main -- src/tft_cli/` **为空**（两侧逐字节一致），`tests/test_tft_augment.py` 也在两侧一致。这是纯同步 |
| `d3a64e8` (T12) | 云顶阵容趋势 | 见 A-4：main 只有空占位，**属 A 类真落后** |
| `2ee9bfb` (T13) | 云顶出场率按百分比显示（对齐 main） | commit message 自己写"对齐 main"。main `bf2604b`「云顶统计率值统一为百分数」已在 main 里。**main 无落后**（T13 修的是 mygo 自己在 T3/T12 引入的缺陷——`PLAN-MAIN-PARITY.md` 原文："T3/T12 继承缺陷"） |
| `3665727` | 修阶段站位切等级不刷新的真因（偶发测试根因）+ 测试缓存隔离 | **Go/测试层问题**：改 `desktop-mygo/internal/data/dataj.go` 缓存 + `official_lineup_detail.go` 订阅。NSH 侧用 `resource()`/signal 响应式，无此代码路径 → Go 实现差异 |
| `38a6f5d` | 修云顶阵容详情站位棋盘空白：详情页接入 position 接口 + 补默认阵型 | **main 已有**：同 T5 / `2c6314b`（"position 接口+默认阵型"） |
| `255d530` | 修云顶详情棋盘点进先显示默认阵型再跳真实站位 | **main 侧同为 `2c6314b` 范畴**；Go 版独有的渐进渲染时序问题。**未逐帧验证** main 是否也有该闪烁，标「未验证」 |
| `c5a3f57` | 修云顶阵容趋势只剩 1 套与点进详情查不到（两处真因） | 依附 A-4（mygo 独有云顶趋势） |
| `d9fb418` / `8fea944` / `fdff8c5` | plan / 会话总结 / 迁移方案文档 | 纯文档，无功能 |

---

## 四、main 有、mygo 没有

**分两层看，答案不同。**

### 4.1 mygo 分支里的 NSH `desktop/` 副本 —— 确实落后 4 个实质提交

`mygo` 的 `desktop/` = `5df3806` 的 `desktop/`（逐字节）。main 在其后多了：

| main 独有提交 | 内容 | 触及文件（部分） |
|---|---|---|
| `ee84c0a` | 云顶模式补齐：数据检索 / 官方推荐阵容 / 公告（S1–S3） | `desktop/src/data/tft.ts`(+351)、`pages/Explorer.tsx`(+82)、`pages/OfficialLineupDetail.tsx`(193 变化)、`pages/OfficialLineups.tsx`(55)、`components/compView.ts`(+43) |
| `bf2604b` | 平台切换挪进设置页；云顶资料库-海克斯（自算排行）；云顶统计率值统一为百分数 | `data/tft.ts`(+273)、`pages/StatsPage.tsx`(128)、`components/StatsDetail.tsx`(104)、`pages/SettingsPage.tsx`(+30)、`components/Sidebar.tsx`(-32) |
| `c5c8ca7` | 云顶界面与数据修复：推荐阵容详情双栏版式、AI Skills 悬浮框朝右、报错条重试溢出、资料库首屏被 abort、错误文案分级、阶段构筑率值、装备出场率、悬浮窗星级标记 | `pages/OfficialLineupDetail.tsx`(52)、`data/tft.ts`(72)、`components/overlay/OverlayContent.tsx`(13)、`ui/errorText.ts`(+8)、`pages/Home.tsx`(+9) 等 20 个文件 |
| `2c6314b` | 云顶悬浮窗与详情修复：开关保持选中阵容、悬浮窗站位棋盘（position 接口+默认阵型）、官方阵容 row,col 站位、描述占位符解析 | `data/tft.ts`(+94)、`components/overlay/OverlayContent.tsx`(57)、`components/compView.ts`(+39)、`overlay.ts`(+35) |

另外 `915fb44`（tft-cli augment 自算）在 main 里，但 **mygo 已通过 `7b497c0` 完全同步，两侧 `src/tft_cli/` 逐字节一致** → 不算落后。

**结论：mygo 分支的 `desktop/` 落后 main 4 个实质提交 / 41 文件 / +2581 -414 行。**

### 4.2 产品功能层面（mygo 的 `desktop-mygo/` Go 版）—— 逐项核对后**基本无落后**

我把 main 那 4 个提交拆出的每条用户可感知功能，逐条在 mygo 的 Go 代码里找等价实现：

| main 侧功能 | mygo Go 侧等价 | 证据 |
|---|---|---|
| 设置页平台切换（金铲铲/云顶） | 有 | `602db29` T1，`desktop-mygo/internal/ui/pages/settings.go` + `internal/app/platform.go` |
| 云顶数据层（掌盟统计 + 腾讯官方静态 + 平台分派） | 有 | `dc9de2b` T2，`desktop-mygo/internal/data/{tft.go,tft_platform.go,tft_stats.go,tft_season.go,tft_lineup.go}` |
| 云顶数据检索 | 有 | `git grep -n "TftExplorer" mygo -- desktop-mygo/internal/data/tft_platform.go` → 第 287 行 `result, err := TftExplorer(...)` |
| 云顶官方推荐阵容 | 有 | 同上第 307 行 `TftOfficialLineups`、第 314 行 `TftOfficialLineup` |
| 云顶公告（S1–S3） | 有 | 同上第 343 行 `TftNewsList`、第 350 行 `TftNewsDetail` |
| 云顶海克斯自算排行（361 符文 + 缓存 + 进度） | 有 | `fabf999` T4，`desktop-mygo/internal/data/tft_augment.go` + `ui/pages/stats.go`（文案与 main 逐字相同） |
| 云顶站位棋盘 / position 接口 / 默认阵型 | 有 | `9d53b49` T5 + `38a6f5d`，`tft_platform.go`、`ui/components/comp_view.go`、`ui/overlay/card.go` |
| 悬浮窗关开保持选中阵容 | 有 | `15e785c` T7，`internal/app/overlay.go`、`ui/overlay/overlay.go`、`ui/pages/overlay.go` |
| 悬浮窗星级标记 | 有 | `git grep -n "1★\|2★\|3★" mygo -- desktop-mygo/internal/ui/overlay/overlay_test.go` → 有 `"1★ 4.20", "2★ 3.44", "3★ 2.10"` 断言 |
| AI Skills 悬浮框朝右 | 有 | `e21097d` T9，`desktop-mygo/internal/ui/pages/ai_skills.go`（`Side: ui.SideRight`，窄窗自动翻左） |
| 官方阵容详情双栏版式 / 条件文案 / 空块门控 | 有 | `003262a` T10，`desktop-mygo/internal/ui/pages/official_lineup_detail.go` |
| 阶段构筑率值 / 装备出场率 | 有（抽查） | `git grep -n "阶段构筑" mygo -- desktop-mygo/internal/ui/pages/comp_detail.go` → 第 665 行 `SectionHeader{Title: "阶段构筑"}` |
| 错误文案分级（三档） | 有 | `PLAN-MAIN-PARITY.md` T8 记录："`components.ErrorText` 已改走 `data.TftErrorText` 三档（T2 移植 + T3 接入各页）" → 已随 T2/T3 完成 |
| `%i:` 占位符清洗 | 有 | 同上 T6 记录："云顶侧 T2 已移植 `TftStatText(%i:)`/`cleanText`/`stripTags`"；金铲铲侧实测零命中 |
| `tft_cli` Python augment（`915fb44`） | 有且完全一致 | `git diff --stat mygo main -- src/tft_cli/` → 空 |

**未验证项（诚实标注）**：
- main `c5c8ca7` 里的"报错条重试溢出"、"资料库首屏被 abort"、"误差文案分级"在 Go 侧是否有等价修复，我只核对了错误文案分级（有），另外两条 **未逐条验证**。
- main `2c6314b` 的"官方阵容 row,col 恒等"对应 mygo `tftLocationCell` 移植，我核对了 mygo 有 `TftPosition*` 相关代码，**未逐一断言坐标恒等**。
- `255d530` 提到的"点进先显示默认阵型再跳真实站位"闪烁，**未验证 main 是否也有**。

---

## 五、判断标准：mygo 独有 48 个提交如何归类

`git log --oneline main..mygo` 共 48 条，归类如下（逐条 `git show --name-only` 统计路径前缀后判定）：

| 类别 | 数量 | 提交 |
|---|---|---|
| **MyGo 迁移建设**（新建 Go 桌面端，main 无此栈） | 15 | `fdff8c5` `053986f` `ed39731` `0de71f6` `0531303` `c02bd44` `c12bb7b` `fb9f306` `f72e7ac` `cf0306c` `c83c215` `b59db79` `8b89a1f` `17afbf3` `2b34fb9` |
| **NSH desktop/ 快照恢复 + 并行双端切换** | 3 | `4018858`(+138 行，整包拷贝) `7ea822e`(desktop/ 与 main `5df3806` 逐字节一致) `65851c4`(合并) |
| **Python tft_cli 建设**（`87d4703` 它与 main `ed7aa42` 是同一份工作） | 1 | `87d4703` |
| **Go 版对齐 main 的移植工作**（T1–T11，其中 T6/T8 自我关闭） | 13 | `602db29` `dc9de2b` `4542662` `fabf999` `9d53b49` `15e785c` `e21097d` `003262a` `7b497c0` `3665727` `d3a64e8`(T12，但见下) `2ee9bfb`(T13，对齐 main) `d9fb418`(plan) |
| **Go 版 UI/实现对齐修正**（NSH 早已如此） | 4 | `2137a75` `0e9cde9` `3c11d2d` `a3b2d57` |
| **真·mygo 独有新增功能** | 6 | `78b3a06`(趋势页 + AI 直接分析 + 返回来源页) `0c5c877`(趋势页 UI) `1beca15`(AI 模型测试) `4d2e1f3`(/8 口径) `0b054d1`(最小场次) `b8998f5`(免 1 秒排队) |
| **云顶 bug 修复（Go 版自身/独有趋势）** | 4 | `c5a3f57` `38a6f5d` `255d530` `d3a64e8`(T12 归此，真新增) |
| **杂项/文档** | 2 | `c93e7df`(全局静音，Go 栈独有) `8fea944`(会话总结) |

> 说明：按上面口径，"真·mygo 独有新增"实际是 7 条（`78b3a06` `0c5c877` `1beca15` `4d2e1f3` `0b054d1` `b8998f5` `d3a64e8`），对应第三节 A 类的 A-1…A-8。

**仓库自身的印证**：`mygo:changeLog/PLAN-MAIN-PARITY.md` 开头即写
> "来源：**main（dbd850b）比 mygo 多 7 个实质提交**（双端切换 5df3806 / 云顶资料库 ee84c0a / tft augment 自算 915fb44 / 平台切换进设置页+云顶海克斯 bf2604b / 云顶界面数据修复 c5c8ca7 / 云顶悬浮窗详情修复 2c6314b）"

即项目自己在 2027-01-02 14:50 就认定"**main 领先**，mygo 需要补齐"，并据此开了 T1–T13。这与我的源码核对一致。

---

## 六、总表（紧凑）

| 功能 | main(NSH) 状态 | mygo 状态 | 证据（commit / 文件） | 是否真落后 |
|---|---|---|---|---|
| AI Skills 直接分析（直连 LLM） | ❌ 只能复制提示词 | ✅ Go 版有（分析输入/立即分析/结果/提示词可编辑） | `78b3a06`；`desktop-mygo/internal/ui/pages/ai_skill.go`(+428)、`internal/data/ai_run.go`(+448)；main 核对 `desktop/src/pages/AiSkillsPage.tsx` = `Clipboard.writeText(skill.prompt)` | **是** |
| AI 模型配置 + 「测试」连通性 | ❌ 设置页无此项 | ✅ 有 | `1beca15`；`desktop-mygo/internal/ui/pages/settings.go`、`internal/data/ai_run.go`；`git grep -n "models" main -- desktop/src` → 0 | **是** |
| 独立「阵容趋势」页（三列 + 表头 + 返回保留指标） | ❌ 只有详情页内嵌折线（`TrendBars.tsx`，近 10 点） | ✅ `comp_trend.go` 310 行独立页 | `78b3a06` `0c5c877`；main `desktop/src/store.ts` 无 trend 路由；`PLAN-MAIN-PARITY.md` 自述"main 无此页，属 mygo 独有功能" | **是** |
| 云顶阵容趋势真实日点（7 天） | ❌ `trend: { compId, trend: [] }` 空占位 | ✅ `tft_trends.go` 逐日拉 `TftCompRank` | `d3a64e8` `c5a3f57`；`grep tftTrend main:desktop/src/data/tft.ts` → 0 | **是** |
| 阵容最小场次门槛 10 场 | ❌ 无（只按梯队/搜索过滤） | ✅ `CompMinSamples = 10` + `CompVisible` + 详情提示 | `0b054d1`；`desktop-mygo/internal/data/dataj.go`；main `CompList.tsx:94` 无 sample 过滤 | **是** |
| 金铲铲出场率 `X.XX/8` 口径 | ❌ 一律 `X.X%` | ✅ `FormatPickRate` → /8，云顶走 % | `4d2e1f3` `2ee9bfb`；`desktop-mygo/internal/ui/components/format.go`；main `CompCard.tsx:138` = `formatPercent` | **口径分歧**（非功能缺失） |
| 云顶详情+站位免 1 秒排队 | ❌ `TFT_MIN_INTERVAL_MS = 1000` 全局节流 | ✅ burst 旁路（~1.2s→~0.3s） | `b8998f5`；`desktop-mygo/internal/data/tft.go` `tftBurstRequested` | **是** |
| 详情返回来源页 | ❌ 写死"返回阵容排行" | ✅ 文案+目标随 `route.Back` | `78b3a06`；main `CompDetail.tsx:85` `accessibilityLabel="返回阵容排行" onPress={goComps}` | **是**（小） |
| 全局静音（CrychicUI 提示音） | N/A（NSH 无该音效机制） | ✅ `main.go` 启动静音 | `c93e7df`；`git grep "CrychicUI\|sound" main -- desktop` → 0 | **不适用** |
| 整个 MyGo Go 桌面端（`desktop-mygo/`，181 文件 / 86 非测试 .go） | ❌ main 无此目录 | ✅ | `053986f`…`2b34fb9`；`git ls-tree --name-only main` 无 `desktop-mygo` | **是**（栈差异） |
| 云顶数据检索 / 官方推荐阵容 / 公告 | ✅ 有（`ee84c0a`） | ✅ Go 版有（`dc9de2b`/`4542662`） | main `data/platform.ts` return 真实实现；mygo `tft_platform.go:287/307/314/343/350` | 否（等价） |
| 平台切换挪进设置页 | ✅ 有（`bf2604b`） | ✅ Go 版有（`602db29`） | main `SettingsPage.tsx` 平台 ToggleGroup | 否（等价） |
| 云顶海克斯自算排行（361 符文 + 24h 缓存 + 进度） | ✅ 有（`bf2604b`） | ✅ Go 版有（`fabf999`，文案逐字相同） | main `StatsPage.tsx` `platformAugmentTask`；mygo `stats.go:43-49` | 否（等价） |
| 云顶悬浮窗 + 站位棋盘（position 接口） | ✅ 有（`2c6314b`） | ✅ Go 版有（`9d53b49`/`38a6f5d`） | main `tft.ts` `tftCompPosition`/`tftBoardCell`/`tftPositionCells` | 否（等价） |
| 悬浮窗关开保持选中阵容 | ✅ 有（`2c6314b`） | ✅ Go 版有（`15e785c`） | — | 否（等价） |
| AI Skills 悬浮框朝右 | ✅ 有（`c5c8ca7`，`placement="right"`） | ✅ Go 版有（`e21097d`） | main `AiSkillsPage.tsx:25` | 否（等价；mygo 的 `desktop/` 副本反而是 `bottom`） |
| 官方阵容详情双栏版式 / 条件文案 / 空块门控 | ✅ 有（`c5c8ca7`，431 行） | ✅ Go 版有（`003262a`） | main `OfficialLineupDetail.tsx:217-218`；mygo 副本仅 380 行 | 否（等价） |
| `tft_cli` Python augment 自算 + 测试 | ✅ 有（`915fb44`） | ✅ 已完全同步（`7b497c0`） | `git diff --stat mygo main -- src/tft_cli/` → 空 | 否（一致） |
| PageHeader Actions 槽 / logo 收起侧栏 / 标题栏无应用名 | ✅ 早已如此 | ✅ Go 版已对齐（`0e9cde9`/`2137a75`/`3c11d2d`） | main `PageHeader.tsx`、`AppTitleBar.tsx` 与 mygo 的 `desktop/` 副本**逐字节相同** | 否（NSH 是先行方） |
| mygo 分支里的 NSH `desktop/` 副本 | ✅ 领先 4 个实质提交 / 41 文件 / +2581 -414 | ⚠️ 冻结在 `5df3806` 的 `desktop/`，自 `4018858` 起未再改动 | `git diff --shortstat 65851c4 main -- desktop/`；逐提交 name-only 统计 `nsh=0` | **mygo 的 NSH 副本落后（不等于产品落后）** |

---

## 七、给用户的判断建议

1. **"主线是 main（NSH）"这个前提成立，而且 main 在 NSH 这条线上更完整**——不存在"main 落后 mygo"的 NSH 代码问题。若哪天要把 mygo 分支合回 main，`desktop/` 采用 main 的即可（mygo 那 41 个文件是旧的）。
2. **"main 落后"只在产品功能上部分成立**：AI Skills 直连 LLM、独立趋势页、云顶趋势、最小场次 10 场、出场率 /8 口径、免 1 秒排队、返回来源页——这 7 项 main 确实没有。
3. **量级对比**：mygo 相对 main 的真正产品增量 ≈ 7 项功能（含 1 个全新 Go 桌面端）；main 相对 mygo 的产品增量 ≈ 0 项（mygo Go 版已全部对齐），但 NSH 源码领先 4 个提交。
4. 如果要在 NSH 主线补 that 7 项，工作量大致对应 mygo 已完成的 `78b3a06` / `1beca15` / `4d2e1f3` / `0b054d1` / `b8998f5` / `d3a64e8` 六个提交（其中 `ai_run` 直连 LLM 那部分最大：`ai_run.go` 448 行 + `ai.go` 385 行 + `ai_skill.go` 428 行）。

---

## 八、调研方法与不确定项

**使用的只读命令**（全程未 checkout / 未 reset / 未 commit）：
`git status`、`git branch -v`、`git merge-base`、`git rev-list --count`、`git log --oneline/--graph/--name-only/--stat`、`git show <rev>:<path>`、`git show --stat <rev>`、`git diff --stat/--shortstat <a> <b> -- <path>`、`git grep <pat> <rev> -- <path>`、`git ls-tree`。
main 侧关键文件通过 `git show main:desktop/src/...` 导出到临时目录后本地 `grep`/`diff` 核对。

**主要核对点**（每条都读了两侧源码，不依赖 commit message）：
- `desktop/src/components/DetailExtra.tsx`（两侧各 197 行，仅 1 行差异）
- `desktop/src/components/TrendBars.tsx`、`desktop/src/format.ts`、`desktop/src/data/dataj.ts`、`desktop/src/ui/PageHeader.tsx`、`desktop/src/components/AppTitleBar.tsx` —— **两侧逐字节相同**
- `desktop/src/data/platform.ts`（main 1090 行 vs mygo 1042 行）
- `desktop/src/data/tft.ts`（main 2744 行 vs mygo 2062 行）
- `desktop/src/pages/StatsPage.tsx`（538 vs 467）、`OfficialLineupDetail.tsx`（431 vs 380）、`SettingsPage.tsx`（73 vs 47）、`Sidebar.tsx`（161 vs 191）
- `desktop/src/pages/AiSkillsPage.tsx`（两侧各 92 行，仅 `placement="right"` vs `"bottom"` 一行差）

**不确定 / 未验证项**（明示，未猜）：
1. main `c5c8ca7` 中"报错条重试溢出"与"资料库首屏被 abort"在 Go 侧是否有等价修复 —— **未逐条验证**。
2. main `2c6314b` 的"官方阵容 row,col 恒等"坐标断言 —— 只见 mygo 有相关移植，**未逐一断言等价**。
3. `255d530`（点进先显示默认阵型再跳真实站位）该闪烁现象 main 是否也存在 —— **未验证**。
4. `a3b2d57`（Go 版 UI 回归三轮）的 8 项排版修复是否都在 Go 实现侧（而非 NSH 也有的缺陷）—— 按路径与组件判断属 Go 侧，**未逐像素验证**。
5. 两侧实际运行时界面表现（本报告全部为静态代码比对，**未启动任何一端 App 做截图对照**）。
