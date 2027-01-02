# 云顶（TFT）数据集：哪些直取上游、哪些自己算、能不能全改直取

- 日期：2027-01-03（本机时区，实测请求时间 00:11–00:23）
- 范围：`E:\workspace\golden-cc`（NSH/TS，`desktop/src/data/tft.ts` 等）与 `E:\workspace\golden-cc-mygo`（Go `desktop-mygo/internal/data/tft*.go`、Python `src/tft_cli/*`）
- 方式：只读代码 + 真实请求（`POST https://mlol.qt.qq.com/go/exploit/proxy`，每次间隔 ≥1.3s）+ 跑既有单测（只跑相关用例）
- 未改动任何源码，未 commit；临时探针脚本与响应落盘放在临时目录并在文末清理
- 文中标「已验证」= 本次真实请求或代码行核对过；标「未验证/未确认」= 只能推断，需上游或后续确认

---

## 0. 结论先行

1. **绝大多数云顶数据集本来就已经是直取上游**：版本表、对局概览、阵容排行、阵容详情、站位、英雄/装备/羁绊排行、数据检索、官方推荐阵容、公告，都是 `tft_*` alias 或 `game.gtimg.cn` 静态 JSON 的原始字段，本地只做「补中文名 / 拼标题 / 拼 params key / 单位换算」。
2. **真正的「自算」只有 3 项 + 2 处小聚合**：
   - **海克斯（强化符文）排行**：`tft_augment_rank` 恒 `result=101`，现改为对 361 个符文逐个请求 `tft_match_overview?filterOptions=[{type:augment,key:…}]` 汇总（已验证 101 与算法）。
   - **云顶阵容趋势**：逐日拉 7 天 `tft_lineup_rank` 自拼（已验证算法与单测；且上游**忽略 `stime`**，一次区间查询 ≠ 多日，直取不可能）。
   - **数据检索的概览卡片**（`battleCount/avgPlacement/top4Rate/topRate`）：对筛出的阵容行本地聚合。
   - 另有 **阵容详情的「装备」聚合**（按 `use_num` 加权平均）与**「站位选格」**（坐标翻转 + 每弈子选一个格）。
3. **自算数据可信度**：
   - 海克斯自算：**口径自洽、算术无误**（44 个抽样符文里 43 个有样本，`top4_cnt ≤ total_games`、`top1_cnt ≤ top4_cnt`、`avg_rank ∈ [1,8]`、`rank_dist` 求和恰好等于 `total_games`，0 例矛盾）。**但有三处需要修**：① 榜单**没有最小样本阈值**（代码只有 `sample > 0`；榜单按均排升序，样本极小的符文理论上会被顶到榜首 —— 本次抽样最小样本 193，未观测到该现象，风险来自代码无闸门）；② `PlayRate` 的分母是玩家条目总数，全表加起来约 350%，叫「出场率」会误读；③ 本地缓存只按 `updatedAt` 取最新、TTL 24h，**不校验版本/日期**，跨版本后会先展示旧榜单最多 24h。
   - 阵容趋势：**算法正确**（同日去重取样本最大、按当日所属版本查、跨版本区间可用、单日失败只少一个点、6 点/100 样本阈值），Go 单测 `TestTftCompTrends*` 全绿（本次实跑）。唯一「设计如此但要注意」：显式 `--version` 会被逐日版本解析覆盖。
   - **本次新发现 2 个可验证的偏差**（都不属于「自算公式错」，而是**取上游四舍五入后的比率字段**）：
     - `pickRate = comp_rate × 100`：`comp_rate` 上游**只保留 3 位小数**，100 行里**中位相对误差 14.3%，最大 66.7%**（`comp_s=331` 显示 0.10%，真实 0.06%）；同行就有 `comp_s`/`total`，改成 `comp_s/total×100` 即可精确。
     - 英雄/装备/羁绊的 `unit_rate/build_rate/trait_rate`（同样 3 位小数）：中位误差 0.28%/0.74%/0.57%，最大 3.6%/6.1%/7.7%，影响小但同样的修法。
   - **TS 与 Go 有一处真实的口径分歧（parity bug）**：详情 `time_type` 常量 TS/Python 用 `d_grouping_v3`，Go 用 `d_grouping_v5`。实测两者都能出数据，但 `key_champion_data` 一个返回 **4 条**、一个返回 **20 条** → Go 版「核心英雄/星级」列表条数与 TS 不同。
4. **不能全改直取**（均已验证）：海克斯全局排行（白名单受限）、阵容级名次分布（上游详情无此字段）、阵容级日趋势（上游只按日，不认区间）。其余都能直取，而且**现状已经是直取**。
5. 优先级建议见第 5 节：先修 `pickRate` 精度（1 行改动 + 无风险）、统一 `time_type`、海克斯榜补最小样本阈值与版本校验；直取问题上网关白名单，技术上无解。

---

## 1. 数据集总表（云顶模式，桌面端 Go/TS 行为一致，标注差异）

| # | 数据集 | 来源（req_alias / URL） | 直取 / 自算 | 代码位置 | 上游是否有直接接口 |
|---|---|---|---|---|---|
| 1 | 统计版本表 | `tft_recent_versions` `{env:"0"}`，`version_id=v1` | 直取（本地按 start_time 倒序） | Go `tft.go:660 TftVersions`；TS `tft.ts:363 tftVersions` | 有（即此接口） |
| 2 | 版本↔日期窗口 | 本地用 #1 的 `start_time/end_time` 匹配 | **自算**（含「今天无数据回退到最新版本 endDate」+ note） | Go `tft.go:703 TftResolveWindow`；TS `tft.ts:404 tftResolveWindow` | 无 |
| 3 | 对局概览 | `tft_match_overview`（cube 参数：`queueId/version/stime/etime/tier/level/threeStarCount/artifactCount/emblemCount/radiantCount/filterOptions`） | 半直取：`total_games/top4_cnt/top1_cnt/avg_rank/avg_level` 直取；`top4Rate/top1Rate` 本地 `cnt/total*100`；`rank_dist/level_dist` 直取但需解析 JSON 字符串 | Go `tft_stats.go:724 TftOverview`；TS `tft.ts:1751 tftOverview` | 有（计数与分布），**比率字段没有** |
| 4 | 阵容排行 | `tft_lineup_rank` + `minSampleSize=10&limit=100` | 半直取：行与数值直取；`pickRate = comp_rate×100`；`top4Rate/topRate = top4_cnt/comp_s×100`；标题「主C · lineup_tag」、`params` key 本地拼；英雄/装备/羁绊引用本地补名 | Go `tft_stats.go:55 tftCompSummaryOf` / `:158 TftCompRank`；TS `tft.ts:996 compSummaryOf` / `:1061 tftCompRank` | 有（榜单），**率字段没有** |
| 5 | 阵容详情 | `tft_lineup_all_detail`（`champion_content_id/main_traits_id/mc_champion_id/minor_traits_id/queue_id/tier_part/time_type`，**无 date 参数**） | 直取为主 + 本地聚合：装备加权平均（自算）、标题本地拼、静态表补名 | Go `tft_stats.go:516 TftCompDetail`/`:441 tftDetailOf`/`:225 tftDetailHeroes`/`:300 tftDetailEquips`/`:369 tftDetailHexes`；TS `tft.ts:1501/1236/1296/1359` | 有（详情）；**名次分布没有** |
| 6 | 站位 | `tft_lineup_position`（同详情 7 参数） | 直取（`x,y,use_rate,win_rate,score`）+ 本地 `y` 翻转与每弈子选一格 | Go `tft_stats.go:586 TftCompPosition` + `tft.go` `TftBoardCell/TftPositionCells`；TS `tft.ts:1604/1620/1654` | 有（直接给归一化坐标） |
| 7 | 英雄排行 | `tft_hero_rank` + `limit=100` | 半直取（`unit_rate×100`；`top4/top1 = cnt/unit_s×100`） | Go `tft_stats.go:770`；TS `tft.ts:1781` | 有 |
| 8 | 装备排行 | `tft_equip_rank` + `limit=100` | 同上（`build_rate`） | Go `tft_stats.go:814`；TS `tft.ts:1808` | 有 |
| 9 | 羁绊排行 | `tft_trait_rank` + `limit=100` | 同上（`trait_rate`） | Go `tft_stats.go:859`；TS `tft.ts:1834` | 有 |
| 10 | 海克斯（强化符文）排行 | **无直取**；361× `tft_match_overview`（`filterOptions=[{"type":"augment","key":"DA_*"}]`） | **自算**（样本量、出场占比、前四/登顶率、按均排排序、24h 本机缓存） | Go `tft_augment.go:310 tftAugmentCompute`；TS `tft.ts:1994 tftAugmentBoard`；Python `service.py:656 augment_rank` | **无**（`tft_augment_rank` 恒 101，见 §3） |
| 11 | 海克斯详情（资料库-海克斯） | 同上榜单（本地缓存） | **自算**（依赖 #10） | TS `HexDetailPage.tsx:21 platformStatsData("hex")`；Go `PlatformHexStats`→`TftAugmentCache` | 无 |
| 12 | 资料库（弈子/装备/羁绊/强化符文静态表） | `game.gtimg.cn/.../tft/js/{chess,equip,hex,job,race}.js` + `versionconfig.json` | 直取静态 | Go `tft_season.go:112 TftSeason`；TS `tft.ts` `tftSeason` | 不适用（非统计） |
| 13 | 装备速查 | `equip.js` + `versionconfig.json` | 直取静态（合成路线本地组装） | TS `components/equipQuick/catalog.ts`；Go `internal/ui/pages/equip_quick.go` | 不适用 |
| 14 | 阵容趋势 | 7× `tft_lineup_rank`（`stime=etime=当日`，逐日） | **自算**（拼日点 + Δ） | Go `tft_trends.go:63 tftCompTrendsBuild`、`trends.go:216 PlatformRankTrends`；TS `tft.ts:1134/1189` + `trends.ts:120 rankTrends` | **无**（且上游忽略 `stime`，见 §3） |
| 15 | 趋势 Δ / 排行 | 本地 | **自算**（见 §2.2 公式） | 同上 | 无 |
| 16 | 数据检索 explorer | `tft_lineup_rank` + `filterOptions`（hero/equip/trait/augment，AND） | 直取行 + 本地概览聚合（§2.5） | Go `tft_season.go:578 tftExplorerOverviewOf`/`:618 TftExplorer`；TS `tft.ts:2594 explorerOverviewOf`/`:2621 tftExplorer` | 有（同一接口） |
| 17 | 官方推荐阵容（32 套） | `https://game.gtimg.cn/images/lol/act/tftzlkauto/json/lineupJson/s19/6/lineup_detail_total.json` | 直取（`detail` 是转义 JSON 字符串，宽松解析；文本清洗） | Go `tft_lineup.go:239 tftLoadLineups`；TS `tft.ts:2524/2786` | 有（官方静态；**s19/6 是硬编码**） |
| 18 | 公告列表 / 正文 | `apps.game.qq.com/cmc/cross?serviceId=245&source=zm&tagids=118531&typeids=1…` + `complexDetail?sign=md5("zmzm245"+ts)` | 直取 + HTML→文本 | Go `tft_lineup.go:296 TftNewsList`/`:338 TftNewsDetail`；TS `tft.ts:2806/2834` | 有 |
| 19 | 阵容分组（全量分组） | `tft_lineup_group_list`（`version_id=dgroup_v5`，`time_type=d_grouping_v5`） | 直取（`top_4_rate/top_1_rate/use_rate/avg_rank/use_num` 上游直接给） | Go `tft_stats.go:1099 TftGroupList`（**UI 无引用，仅 CLI 用**）；Python `service.py:279 groups` | 有 |
| 20 | 英雄 / 装备 日趋势 | `tft_hero_ranking` / `tft_equip_ranking`（A 组，`time_type=d`） | 直取（上游直接给 `cycle` 序列） | Python `service.py:429 _hero_trend` / `:496 _equip_trend`（**桌面端两版都未接入**） | **有** |
| 21 | 羁绊强度趋势 | `tft_trait_strength_trend`（`tier_part/battletype`） | 未接入（README 标注「语义未确认」） | 无 | **有**（实测返回 `main_buff_data`，见 §3 附录） |
| 22 | 版本变动 CHANGES | — | 功能关闭（`PLATFORM_FEATURES.tft.changes=false`） | TS `data/platform.ts:209` | 无 |

---

## 2. 自算项逐条核对

### 2.1 海克斯（强化符文）排行（自算，361 个符文）

**算法**（Go `tft_augment.go:310`、TS `tft.ts:1994`、Python `service.py:656`，三处口径一致）：

1. 取 `TftResolveWindow` 的当日窗口（默认版本 + 该版本区间内的最新可用日）。
2. 从 `hex.js`（官方静态表）取 `augments` 字段非空的条目 = **361 个**（本次实测：`type` 分布 1/2/3 = 97/144/120）。Go/TS 用 `season.Hexes`（同源）。
3. 基线：`tft_match_overview` 不带 filter → `total_games = 516170`（实测）。
4. 对每个符文发一次 `tft_match_overview`，`filterOptions = [{"type":"augment","key":"DA_xxx"}]`，读 `total_games`（样本）、`avg_rank`、`top4_cnt`、`top1_cnt`。
5. 换算：`sampleCount=total_games`；`playRate=round(sample/baseline*100,2)`；`avgPlacement=round(avg_rank,3)`；`top4Rate=round(top4_cnt/sample*100,2)`；`topRate=round(top1_cnt/sample*100,2)`。
6. `sample > 0` 才入榜；排序：`avgPlacement` 升序 → 样本降序 → 符文 ID 升序。
7. 缓存：`golden-cc.tft.augment.v1.<version>-<date>`，TTL 24h，同时写索引键；读取时在所有未过期条目里取 `updatedAt` 最大的一条。UI 需用户点「开始统计」（文案：「云顶没有现成的强化符文排行接口…首次约 9 分钟」，Go `internal/ui/pages/stats.go:43-49`，TS `pages/StatsPage.tsx:479` 同文）。

**真实请求核对（已验证，2027-01-03 00:14–00:15）**

- 窗口：`version=19.2.6202275`、`stime=etime=2027-01-02`（今天 2027-01-03 不在任何版本区间 → 代码按 `TftResolveWindow` 回退到最新版本 `endDate`，与实测一致）。
- 基线 `tft_match_overview`：`total_games=516170`，`top4_cnt=282665`，`top1_cnt=75128`，`avg_rank=4.257`，`avg_level=8.614`，`rank_dist` 8 段、`level_dist` 7 段。
- **内部自洽（算术复算全部命中）**：
  - `rank_dist` 求和 = 516170 = `total_games`；`level_dist` 求和 = 516170。
  - `top4_cnt` = rank 1..4 之和 = 282665；`top1_cnt` = rank1 = 75128。
  - 加权均排 = 2197533/516170 = 4.2574 → 上游 `4.257`；加权均级 = 4446444/516170 = 8.6143 → `8.614`。
  - → 代码的 `top4Rate=54.76%`、`top1Rate=14.55%` 是**这两个计数的正确换算**。
- **抽样 44 个符文**（每 8 个取 1 个，43 个有样本）：样本区间 **193 – 18555**，43 行全部满足 `top4_cnt ≤ total_games`、`top1_cnt ≤ top4_cnt`、`avg_rank ∈ [1,8]`，**0 例矛盾**；1 个符文（`DA_19_PyramidScheme_Level8`）返回 `total_games:"0"` 且其余字段为空串 → 代码 `sample>0` 判定后正确剔除。
- **语义交叉验证**：44 个符文样本合计 224180 = 基线 43.4%，占符文总数的 12.2% → 外推全表 ≈ 3.5×基线，与「每个玩家 3–4 个强化符文回合」吻合，说明 filter 的语义是「含该符文的玩家条目」，不是「场次」。
- 抽样里的最优点：`DA_Ascension` 样本 11475、`avg_rank 3.975`（不在小样本上），本轮**没有**抽到「小样本高名次」的极端行；因此「小样本顶榜」是**代码缺闸门**（无 `minSampleSize`），不是已观测到的现象 —— 标「风险已验证代码、现象未观测」。

**判读：口径合理，但有 3 个要改的点（按严重度）**

| 问题 | 证据 | 定性 |
|---|---|---|
| 无最小样本阈值 | `tft_augment.go:351` 只有 `if sample > 0`；对比 `tft_lineup_rank` 默认 `minSampleSize=10` | 设计缺陷（实测最小样本 193，尚无伤害） |
| `playRate` 命名/量纲 | `sample/baseline`，全表合计约 3.5×100%；它是「拿到该符文的玩家占比」，不是「选取率」，也不是 0–100% 分布 | 文案/口径风险 |
| 缓存不校验版本/日期 | `TftAugmentCache()` 只按 `updatedAt` 取最新未过期条目（`tft_augment.go:168`）；`tftAugmentCacheWrite`（`:194`）只清理超 24h 的键 | 跨版本/跨日会先展示旧榜 ≤24h |
| TS 版写了 `rarity`、Go 版没写 | TS `tft.ts:2031-2032` `const rarity = asInt(entry["level"]); … row.rarity = rarity`；Go `HexStatsRow` 无该字段，UI 走 `TftHexQuality(season,…)`（`pages/stats.go:263`） | 表现一致、实现不同（非 bug） |

**Python CLI 与之差异（记录，不影响桌面端）**：`service.py:656` 同样是 361 次 `tft_match_overview`，但落盘为 `rows_by_key` 支持断点续跑；输出比率用 0–1（`stat.rate`，`stat.py:229`），与桌面端 0–100 不同；`tft augment` 直连 `tft_augment_rank` 时明确报 101，不伪造。

### 2.2 云顶阵容趋势（自算，逐日 7 天）

**算法**（Go `tft_trends.go:63`、TS `tft.ts:1134`；两处逐行等价）：

1. 取窗口 `end = window.date`，回溯 **7 天**（`tftTrendDays=7`）逐日调用 `TftCompRank{Date: day, Limit: 100}` → 即 7 次 `tft_lineup_rank`（`minSampleSize=10&limit=100`）。
2. 每一天内部按 `params` key 去重，**同键保留 `comp_s` 更大的那条**（Go `tft_trends.go:78-88`）；`sequence` 保序，跨日按首次出现排。
3. 日点字段：`date/playRate(pickRate)/avgPlacement/top4Rate/sampleCount` 直接取当日排行行。
4. 某日请求失败 → `continue`（记 `lastErr`）；全失败才报错；`loaded==0` 抛「云顶阵容趋势没有可用数据」。
5. 版本：**逐日解析**（`TftCompRank{TftWindowOptions{Date: day}}`，不传 `Version`）→ 跨版本区间的 7 天会分别落到各自版本；日期不在任何版本区间则该日被跳过。
6. Δ 与成行（Go `trends.go:216 PlatformRankTrends`、TS `trends.ts:120`）：
   - 过滤：单点 `sampleCount < 10` 丢弃；`CompEnoughSamples(comp)` = `sampleCount < 10` 丢弃（`dataj.go:246 CompMinSamples=10`）。
   - 窗口：`head = 前 3 点`、`tail = 后 3 点`；要求有效点 ≥6，且两个窗口各自样本和 ≥100。
   - `delta = tailMean − headMean`；`place` 指标反向（`headMean − tailMean`，均排下降=变好）。
   - `pick` 指标量纲上限：**TFT 用 100**（`TREND_PICK_MAX_TFT`），金铲铲用 8 —— 因为 TFT 的 `pickRate` 是 0–100 百分比、金铲铲是字面 `/8`。这一条有单测守着（`tft_trends_test.go:152`）。

**核对结论（已验证）**

- Go 单测实跑：`go test ./internal/data/ -run 'TestTftCompTrends|TestTftAugment' -count=1` → `ok … 0.354s`。覆盖：7 次请求且参数逐日正确、按 params key 成键、跨版本区间、日期无版本覆盖则跳过、同日同键取样本大的、单日失败只少一点、缓存命中/force 重取、少天不入榜、阈值（6 点 / 100 样本）。
- 代码复核：TS 与 Go 的日期回溯、去重、Δ 方向、阈值完全一致（`tft.ts:1108-1187` vs `tft_trends.go:24-108`）。
- **上游语义实测（关键，决定「不能直取」）**：区间查询只认 `etime`。同一窗口下：
  - `stime=2027-01-02, etime=2027-01-02` → `total_games=516170`；`stime=2026-12-31, etime=2027-01-02` → **同样 516170**（逐字段相同）。
  - `stime=2026-12-31, etime=2026-12-31` → `comp_s=20353, avg_rank=3.365, comp_rate=0.022`；`stime=2027-01-01, etime=2027-01-01` → `8451 / 3.482 / 0.016`；`stime=2026-12-31, etime=2027-01-01` → **8451 / 3.482 / 0.016（== 单日 01-01）**。
  - → `stime` 被上游忽略，**一次请求只能拿一天**，趋势只能逐日拉。（`已验证`）
- 日期不在版本区间时上游返回空数组（`data:[]`，`result:0`），与代码里「该日跳过」的行为一致（实测 `stime=etime=2026-12-28` → `[]`）。

### 2.3 所有本地换算公式与量纲（云顶）

| 字段（本地输出） | 公式 | 量纲 | 上游原始量纲 | 核对 |
|---|---|---|---|---|
| 概览 `top4Rate` / `top1Rate` | `top4_cnt/total_games*100` / `top1_cnt/total_games*100` | 0–100，2 位 | 上游只给计数 | 54.76 / 14.55，算术已复算 ✓ |
| 概览 `rankDist` / `levelDist` | `parse_dist`：解析上游 JSON **字符串**，`"1,75128"` → `{key:"1",count:75128}` | 计数 | JSON 字符串 | 求和 = total_games ✓ |
| 排行 `pickRate` | `comp_rate*100` | 0–100，2 位 | `comp_rate` 是 0–1 分数，**3 位小数** | **精度损失**：中位 14.3%、最大 66.7%（改用 `comp_s/total*100` 可精确，`total` 字段就在同行且 = 当日概览 `total_games`） |
| 排行 `top4Rate` / `topRate` | `top4_cnt/comp_s*100` / `top1_cnt/comp_s*100` | 0–100，2 位 | 只给计数 | 例：2563/2292/715 → 89.43% / 27.90% ✓ |
| 排行 `avgPlacement` / `avgRankDelta` | `avg_rank`/`avg_rank_delta` 取 3 位 | 名次 1–8 | 直取 | ✓ |
| 英雄 `playRate` | `unit_rate*100` | 0–100 | 0–1，3 位 | 0.378×100=37.8，且 `unit_s/total=195340/516170=0.3784` ✓（误差中位 0.28%，最大 3.6%） |
| 英雄/装备/羁绊 `top4Rate`/`topRate` | `cnt/sample*100` | 0–100 | 只给计数 | ✓ |
| 装备 `playRate` | `build_rate*100` | 0–100 | 0–1，3 位 | 0.739 ↔ 381693/516170=0.7395 ✓（误差中位 0.74%，最大 6.1%） |
| 羁绊 `playRate` | `trait_rate*100` | 0–100 | 0–1，3 位 | 0.442 ↔ 228343/516170=0.4424 ✓（误差中位 0.57%，最大 7.7%） |
| 详情 `*_rate` / `use_rate` | 一律 `×100` | 0–100 | 0–1（3–6 位小数） | ✓（`top_4_rate 0.9412`→94.12） |
| 详情英雄星级 `1/2/3_star_percent` | `×100` | 0–100 | 0–1 | ✓（0.055831/0.915667/0.029928 → 5.58/91.57/2.99） |
| 站位 `useRate` / `winRate` | `use_rate×100` / `win_rate×100` | 0–100 | 0–1 | ✓（0.142782 → 14.28） |
| 站位格 `TftBoardCell` | `y 翻转`：`row = 5 − y`（棋盘 7×4） | `"col,row"` | `x,y ∈ 1..7 / 1..4` | ✓ 代码 `tft.go`（越界返回空串，不猜） |
| 数据检索 `top4Rate`/`topRate` | `Σtop4_cnt/Σcomp_s*100` | 0–100，**1 位** | 只给计数 | 见 §2.5（口径注意） |
| 趋势 Δ | 见 §2.2 | 与指标同量纲 | — | ✓ 单测 |

**口径提醒（已验证，非 bug 但会被误读）**：
- `tft_match_overview` 的 `total_games = 516170` 不是「对局数」：`rank_dist` 8 段求和恰为它，且 rank1 占 **14.55%**（8 人局理论 12.5%）、前四占 **54.76%**（理论 50.00%）。所以它是「参与统计的玩家条目」，且样本本身有偏态。成因**未确认**（上游未给定义）。UI 把它标为「场次」时应留意（Go `comp_detail.go:198`、TS `StatsDetail.tsx:275` 等处把 `sampleCount` 显示成「场次」）。
- 详情的 `use_rate` 分母在同一个响应里就有 **3 种以上**（推算，标注「未验证成因」）：推算。

| 段 | 样本字段 | `use_rate` 隐含分母 |
|---|---|---|
| `lineup_data` | `use_num=12823`，`use_rate=0.0038` | ≈3.37M（≈ 当日 `total_games` 的 6.5 倍，像是多日 `period` 累计） |
| `level_data` | `use_num` 合计 52439、`use_num_percent` 合计 1.0000 | ≈52.4k（阵容级 `period` 样本） |
| `augment_data` | `use_num=672`，`use_rate=0.012942` | ≈51.9k（与 `key_champion_units_data` 同分母） |
| `equip_data` | 逐行不同（GoldCollector ≈2941、InfinityEdge ≈47500、Manazane ≈514） | 逐行不同 |
| `key_champion_data` | `use_rate ≈ 0.9994–1.0` | ≈1（阵内占比，几乎恒为 100%） |

→ 详情是**上游自己的统计周期**（本次 `dtstatdate=20270101`，而窗口请求的是 2027-01-02），**不能与当日排行同名指标直接相除比较**。

### 2.4 阵容详情的「装备」聚合（自算加权平均）

代码：Go `tft_stats.go:300 tftDetailEquips`；TS `tft.ts:1296 detailEquips`（等价）。

- 输入两处：`equip_data[].list[].list[]`（按 `equip_type → equip_id → 各弈子`）与 `key_champion_units_data[].equip_list[]`（按主C装备）。
- 同 `equip_id` 汇一个桶：`sample += use_num`；对 `avgPlacement/top4Rate/topRate/playRate` **各字段独立**做 `Σ(value×use_num)/Σuse_num`，结果保留 4 位。
- 输出再按 `sample` 降序。

**核对到的问题（已验证，量纲没错，但混合了两个不同分母）**：

- 两处来源的分母不同：`equip_data` 逐行分母 ≈ 514 / 2941 / 47500 不等；`key_champion_units_data` 分母 ≈ 51925。实测本次响应里 12 个 `equip_data` 装备与 31 个主C装备**重叠 7 个**（如 `DA_InfinityEdge`：`equip_data` 11 行、use_num 合计 889、per-row use_rate 0.04%–0.3%；`keyUnits` 1 行 `use_num=44384, use_rate=0.854771`）。
- 结果：同一装备的 `playRate` 变成「不同分母的比率按 use_num 加权平均」（严格说不是可合并的比率），`sampleCount` 也把两个样本域直接相加（实测 `equip_data` 合计 181155、`keyUnits` 合计 216808、阵容 `use_num` 12823 —— 三个量级互不相同）。
- 实践中因主C行的 use_num 压倒性大，输出仍被主C行主导（≈85%），所以**数值不荒谬**，但口径需写清或改为「分区展示」。
- `top4Rate/topRate` 只有 `equip_data` 有 → 权重只来自那一侧，未混源 ✓。

### 2.5 数据检索（explorer）概览聚合（自算）

Go `tft_season.go:578`、TS `tft.ts:2594`（等价）：

- `battleCount = Σ comp_s`（筛出的最多 100 条阵容行之和）
- `avgPlacement = Σ(avg_rank×comp_s)/Σcomp_s`，保留 3 位
- `top4Rate = Σtop4_cnt/Σcomp_s×100`，`topRate` 同理，**保留 1 位**

核对：这是对「筛选后前 100 条阵容」的加权聚合，**分母是这些阵容样本之和，不是当日 `total_games`**（实测当日 `total_games=516170`，而 100 条阵容 `comp_s` 合计只有 **115306**，占 22.3%）。所以检索页的「前四率」不能与概览页的「前四率」对比 —— 属口径差异，需在 UI 上区分（`标：未验证 UI 是否已提示`）。

---

## 3. 能不能全部改成直取

### 3.1 枚举与探测（`已验证`）

方法说明（重要）：该代理对**不存在的 alias 返回 `result:0` + `data:{}`**（实测 `tft_totally_fake_alias_probe` → `{"result":0,"data":{}}`），因此**无法用「是否报错」枚举 alias 宇宙**，只能验证「代码已用在用的 + 猜测的候选」。本次共探测 **13 个在用 alias + 3 个历史记录 alias + 23 个候选**。

| alias | 参数要点 | 结果 | 结论 |
|---|---|---|---|
| `tft_recent_versions` | `{env:"0"}` v1 | `result 0`，`list` 5 条（最新 `19.2.6202275`，区间 `2026123111~2027010222`） | 可用 |
| `tft_match_overview` | cube 参数 | `result 0`，`avg_level/avg_rank/level_dist/rank_dist/top1_cnt/top4_cnt/total_games` | 可用（概览，含 2 个分布） |
| `tft_match_overview` + `filterOptions` | above/equip/trait/augment | `result 0`；augment 抽样 43/44 有样本 | 可用（海克斯自算的数据源） |
| `tft_lineup_rank` | `minSampleSize/limit` | `result 0`，100 行、23 字段 | 可用 |
| `tft_lineup_all_detail` | 7 参数，`d_grouping_v3` / `d_grouping_v5` | 两者都 `result 0`，14 个顶层键 | 可用（**无 date 参数**） |
| `tft_lineup_position` | 同详情 | `result 0`，`content_pos_data/final_pos_data/excessive_content_data/excessive_content_data_top5` | 可用 |
| `tft_hero_rank` / `tft_equip_rank` / `tft_trait_rank` | `limit=100` | `result 0`，94 / 100 / 100 行 | 可用 |
| `tft_lineup_group_list` | v `dgroup_v5`、`time_type=d_grouping_v5` | `result 0`，`main_traits_data/transfer_traits_data`，`dtstatdate=20270102` | 可用（桌面端未接入） |
| `tft_hero_ranking` / `tft_equip_ranking` | `tier_part/base_price(或 itemtype)/iqueue_id/time_type=d` | `result 0`，`details[].list[]` 带 `cycle` 日序列 | **可用：上游有英雄/装备日趋势** |
| `tft_trait_strength_trend` | `{tier_part:"255",battletype:"1100"}` | `result 0`，`main_buff_data`（`1/2/3_avg_rank\|top_4_rate\|top_1_rate\|use_rate`） | 可用（未接入） |
| `tft_key_equip_recommend_chess` | `main_traits_id/mc_champion_id/...` | `result 0`，`equip_data` | 可用（Python 定义、未接入 CLI 服务层） |
| **`tft_augment_rank`** | cube + `limit=100`；`v1` 与 `dgroup_v5` **都试** | **`result 101`，`err_msg="请求失败:not in white list, invalid acctype:"`** | **受限，无解** |
| 容器候选：`tft_augment_ranking` / `tft_augment_list` / `tft_augment_detail` / `tft_augment_rank_detail` / `tft_augment_stats` / `tft_augment_rank_list` / `tft_augment_overview` / `tft_augment_summary` / `tft_hex_rank` / `tft_hex_ranking` / `tft_hex_augment_rank` / `tft_match_augment` / `tft_match_augment_rank` / `tft_lineup_augment` / `tft_lineup_augment_rank`（共 15 个） | B 组或 A 组参数各试 | 全部 `result 0` + `data:{}` | **没找到能直取海克斯统计的 alias** |
| 趋势候选：`tft_lineup_trend` / `tft_lineup_trends` / `tft_lineup_rank_trend` / `tft_comp_trend` / `tft_lineup_rank_history` / `tft_lineup_rank_daily` / `tft_lineup_history` / `tft_lineup_all_detail_trend` | B 组或详情参数 | 全部 `{}` | **没有区间/历史趋势 alias** |
| 名次分布候选：`tft_lineup_rank_distribution` / `tft_lineup_rank_dist` / `tft_lineup_placement_distribution` | 详情 7 参数 | 全部 `{}` | **没有阵容级名次分布** |

### 3.2 逐项结论：哪些能直取、哪些不能

| 自算/换算项 | 能否改直取 | 依据 | 状态 |
|---|---|---|---|
| 海克斯（强化符文）全局排行 | **不能** | `tft_augment_rank` 恒 101（两种 `version_id` 都试过）；15 个候选 alias 全 `{}`；上游唯一「符文统计」入口是 `tft_match_overview` 的 `augment` filter（即现有做法） | 已验证 |
| 阵容级日趋势（7 日自拼） | **不能（只能逐日）** | 无趋势 alias；`tft_lineup_rank` **忽略 `stime`**（区间==`etime` 单日，数值逐字段相同） | 已验证 |
| 阵容级名次分布 | **不能** | `all_detail`/`position` 响应里没有该字段（14 / 7 个顶层键列过）；3 个候选 alias 全 `{}`。只有**全局** `rank_dist`（概览）能给 | 已验证 |
| 前四率 / 登顶率 / 出场率（排行、英雄、装备、羁绊） | **不能「直接读」，但属于换算不属自算** | 上游只给 `cnt` 与 `sample`，没有 rate 字段 | 已验证 |
| `pickRate` | 无需直取，**应改用同行 `comp_s/total`** | `comp_rate` 3 位小数 → 最大 66.7% 相对误差 | 已验证 |
| 数据检索概览聚合 | 不能（上游没有「筛选后概览」） | 无对应 alias；只能自己汇总 | 已验证 |
| 详情装备加权平均 | 不能（上游只在 `equip_data`/`key_champion_units_data` 分域给数） | 响应结构确认 | 已验证 |
| 站位选格/坐标翻转 | 不能（上游给归一化 `x,y`，棋盘映射是客户端概念） | 响应结构确认 | 已验证 |
| 英雄/装备日趋势 | **本来就能直取**（`tft_hero_ranking`/`tft_equip_ranking`），桌面端两版未接入 | 实测有 `cycle` 序列 | 已验证 |
| 羁绊强度趋势 | 可直取（`tft_trait_strength_trend`），未接入 | 实测有 `main_buff_data` | 已验证（语义待确认） |

**替代路线（未验证）**：若一定要「海克斯直取」，只能从非本代理的来源找（如掌盟 App/H5 云顶页、`tft.qq.com` 的公开 JSON），或申请白名单。本次**未验证**其存在，不做承诺。

---

## 4. 问题 / 风险清单

| # | 问题 | 严重度 | 证据 | 状态 |
|---|---|---|---|---|
| 1 | `pickRate = comp_rate×100` 精度损失（`comp_rate` 上游 3 位小数） | 中（可见数值错） | 100 行中位相对误差 14.3%、最大 **66.7%**（`comp_s=331` 显示 0.10%，真实 0.057%）；同行 `comp_s`/`total` 可精确算 | 已验证 |
| 2 | TS/Python 用 `d_grouping_v3`、**Go 用 `d_grouping_v5`**（`tft.go:37 TftTimeTypeDetail`） | 中（两版显示不同条数） | 同一 params 下 `key_champion_data`：v3 = **4 条**、v5 = **20 条**；`final_pos_data` 顺序不同；`excessive_content_data[].diff.added` v3 有值 / v5 为空 | 已验证 |
| 3 | 海克斯榜无最小样本阈值 | 中（长期会出怪榜） | `tft_augment.go:336` 仅 `sample>0`；实测样本区间 193–18555 | 代码已验证，现象未观测 |
| 4 | 海克斯榜缓存不校验版本/日期 | 中低 | `tft_augment.go:163 TftAugmentCache` 取 `updatedAt` 最大者；TTL 24h | 已验证 |
| 5 | 详情与排行**不在同一统计口径**（详情 `period/dtstatdate=20270101`，排行按当日 2027-01-02；详情无 `date` 参数） | 中（跨页面比较会矛盾） | 实测 `dtstatdate=20270101`；`lineup_data.use_rate=0.0038` 隐含分母 ≈3.37M vs 当日 516170 | 已验证 |
| 6 | `total_games`(516170) 被当「场次」展示，但 `rank1` 占 14.55%、前四 54.76% | 中低（文案/口径） | 分布求和 = total_games，算术闭合；成因未确认 | 数值已验证，语义未确认 |
| 7 | 详情装备聚合混用两个分母域 | 低 | 重叠 7 个 equip_id；样本域 181155 / 216808 / 12823 | 已验证 |
| 8 | `unit_rate/build_rate/trait_rate` 3 位小数取整 | 低 | 中位 0.28/0.74/0.57%，最大 3.6/6.1/7.7% | 已验证 |
| 9 | 官方推荐阵容 URL 硬编码 `s19/6` | 低（换季会 404） | Go `tft.go:25`、TS `tft.ts:2524`；今日实测 `32` 套、768884 bytes 正常 | 已验证 |
| 10 | 海克斯榜约 361 次请求、~9 分钟（1.3s 间隔实测 44 个 = 80s → 361 个约 11 分钟） | 低（体验；改为后台任务已是现状） | 实测 44 请求耗时 79.8s | 已验证 |
| 11 | 浏览器/客户端并发：`withTftBurst` 会绕过 1s 节流（详情 5 连发） | 低（防限流风险） | Go `tft.go:479 tftThrottle`、`tft.go:470 withTftBurst` | 代码已验证 |
| 12 | 阵容级名次分布缺失（`placementDistribution` 恒 null） | 低（功能已知关闭） | TS `tft.ts:1484`、`pages/CompDetail.tsx:61` | 已验证 |

---

## 5. 结论与建议（按优先级）

**结论**：云顶模式**没有大面积「自己算统计」**。真实自算只有海克斯排行、7 日趋势（+ 2 处小聚合）；这三处里有两处（海克斯、趋势）**技术上都无法改直取**（101 受限 / 上游只按日）。自算的算术本身核对通过（基线/分布/计数/样本全部自洽，0 例矛盾），主要问题不在「算错」而在**取上游三位小数的比率字段**和**缺阈值/缺版本校验**。

**P0（1 行改动，零风险，立刻做）**
1. `pickRate` 改用同行 `comp_s/total*100`（Go `tft_stats.go:127`、TS `tft.ts:1049` `pickRate: asPercent(row.comp_rate)`），把中位 14.3% 的误差降到 0；顺带把英雄/装备/羁绊的 `*_rate` 也换成 `s/total*100`（最大 3.6–7.7% → 0）。`comp_rate` 仍可保留作对照。

**P1（口径一致性）**
2. 统一 `time_type`：Go `TftTimeTypeDetail=d_grouping_v5` 与 TS/Python `d_grouping_v3` 二选一，并在常量名旁写清差异（v3 关键弈子 4 条 / v5 20 条）。选 v5 还是 v3 取决于产品要「4 条关键弈子」还是「全部 20 条」，但两版必须一致。
3. 海克斯榜加最小样本阈值（建议 `minSampleSize` 与排行的 10 对齐，或取 `≥ 基线×0.1%` ≈ 516 条样本），并把列名从「出场率」改成「拿到率 / 样本占比」，同时在榜单头部显示基线与日期。
4. `TftAugmentCache()` 加版本+日期校验（只接受 `board.Version == 当前窗口版本 且 board.Date == 当前窗口日期`），避免跨版本先展示旧榜。

**P2（口径说明/可选功能）**
5. 详情页显式标注统计周期（用响应里的 `dtstatdate`/`period` 显示「数据截至 2027-01-01」），避免与当日排行对照。
6. 检索页概览与概览页的「前四率」分母不同（阵容样本之和 vs 当日玩家条目），UI 上加一句脚注。
7. 详情装备聚合：把 `equip_data`（按装备组）与 `key_champion_units_data`（按主C）分成两段展示，或只对单一来源做加权（避免混合分母）。
8. 官方阵容 URL 的 `s19/6` 改成按 `versionconfig.json` 的当前赛季推导（现在是硬编码，换季必坏）。
9. 有余力时可把上游现成的 `tft_hero_ranking`/`tft_equip_ranking`（英雄/装备日趋势）与 `tft_trait_strength_trend` 接进桌面端 —— 属于「能直取而没用」的部分。

---

## 6. 证据附录

### 6.1 真实响应片段（2027-01-03 00:12–00:17，`version=19.2.6202275`，`stime=etime=2027-01-02`）

`tft_match_overview`（无 filter）：

```json
{"avg_level":"8.614","avg_rank":"4.257",
 "level_dist":"[\"5,1100\",\"6,8573\",\"7,48413\",\"8,152838\",\"9,226362\",\"10,77071\",\"11,1813\"]",
 "rank_dist":"[\"1,75128\",\"2,71569\",\"3,68928\",\"4,67040\",\"5,61877\",\"6,60112\",\"7,57862\",\"8,53654\"]",
 "top1_cnt":"75128","top4_cnt":"282665","total_games":"516170"}
```

`tft_match_overview` + `filterOptions=[{"type":"augment","key":"DA_AdvancedLoan"}]`：

```json
{"avg_level":"8.877","avg_rank":"4.275",
 "level_dist":"[\"6,43\",\"7,346\",\"8,1385\",\"9,3638\",\"10,1294\",\"11,41\"]",
 "rank_dist":"[\"1,932\",\"2,913\",\"3,904\",\"4,916\",\"5,858\",\"6,783\",\"7,806\",\"8,635\"]",
 "top1_cnt":"932","top4_cnt":"3665","total_games":"6747"}
```

样本为 0 的符文（被代码正确剔除）：

```json
{"avg_level":"","avg_rank":"","level_dist":"","rank_dist":"","top1_cnt":"","top4_cnt":"","total_games":"0"}
```

`tft_lineup_rank` 第 1 行（`comp_rate` 3 位小数、`total` 即当日基线）：

```json
{"id":"winlineup_MTEwMCNEQV9KYXp6MTk7…","lineup_tag":"8级D牌","avg_rank":"2.563","avg_rank_delta":"-1.507",
 "comp_rate":"0.005","comp_s":"2563","top4_cnt":"2292","top1_cnt":"715","total":"516170",
 "tier":"A","score":3.106642997474039,"final_level":"9",
 "lineup":{"main_c_chess_id":"DA_Jhin19","chess_ids":["DA_Galio19","DA_Jhin19", …]},
 "champion_content_id_num":["100593","100602", …],"main_traits_num":[{"trait_id":"10560","chess_num":"4"},…],
 "mc_champion_id_num":"100602"}
```

`tft_lineup_all_detail`（`d_grouping_v3`）：顶层键
`augment_data, designate_equip_data, dtstatdate(=20270101), equip_data, id, key_champion_data, key_champion_units_data, level_change_lineup_data, level_data, lineup_data, mechanictrait_data, more_lineup_add_data, more_lineup_data, period(=20270101), v_version_id` —— **没有名次分布类字段**。

`tft_lineup_position` 顶层键：`content_pos_data, dtstatdate, excessive_content_data, excessive_content_data_top5, final_pos_data, period, v_version_id`；点位样例 `{"position":{"x":"5","y":"3"},"rank":"1","score":"0.233479","use_rate":"0.142782","win_rate":"0.324176"}`。

`tft_hero_rank` 首行字段：`unit_id, unit_rate=0.378, unit_s=195340, avg_rank=4.034, top4_cnt=114258, top1_cnt=34615, total=516170, tier=A`。
`tft_equip_rank` 首行：`item_id, build_rate=0.739, build_s=381693, avg_rank=5.123, top4_cnt=269547, top1_cnt=72379, total=516170`。
`tft_trait_rank` 首行：`trait_id, trait_rate=0.442, trait_s=228343, avg_rank=4.208, top4_cnt=126335, top1_cnt=35128, total=516170`。

`tft_augment_rank`（两种 `version_id`）：

```
v1        → {"result":101,"err_msg":"请求失败:not in white list, invalid acctype:"}
dgroup_v5 → {"result":101,"err_msg":"请求失败:not in white list, invalid acctype:"}
```

区间查询语义（`tft_lineup_rank`，`limit=3`）：

| 请求 | 首行 `comp_s` / `avg_rank` / `comp_rate` |
|---|---|
| `stime=2026-12-31, etime=2026-12-31` | 20353 / 3.365 / 0.022 |
| `stime=2027-01-01, etime=2027-01-01` | 8451 / 3.482 / 0.016 |
| `stime=2026-12-31, etime=2027-01-01` | **8451 / 3.482 / 0.016**（== 单日 01-01） |
| `stime=2026-12-31, etime=2027-01-02`（概览） | **516170**（== 单日 01-02） |
| `stime=etime=2026-12-28`（不在版本区间） | `{"result":0,"data":[]}` |

`tft_hero_ranking`（A 组，直取趋势样例）：

```json
{"dtstatdate":"20270101","details":[{"hero_id":"DA_19_Ahri","list":[
 {"avg_rank":"3.458193","cycle":"20270101","top_1_rate":"0.245881","top_4_rate":"0.692371","use_rate":"0.01432"},
 {"avg_rank":"3.458518","cycle":"20261231","top_1_rate":"0.246679", …}]}]}
```

`tft_trait_strength_trend` 片段：`{"dtstatdate":"20270101","main_buff_data":[{"1_avg_rank":"5.2","1_top_1_rate":"0.0804","1_top_4_rate":"0.3369","1_use_rate":"0.1523","2_avg_rank":"5.2", …}]}`

### 6.2 抽样的 44 个符文（`样本=total_games / top4_cnt / top1_cnt / avg_rank`）

```
DA_AdvancedLoan 6747/3665/932/4.275      DA_Ascension 11475/6956/1875/3.975
DA_BlindBoxIIPlus 14583/7723/2244/4.349   DA_BoosterPackPlus 9764/5016/1257/4.423
DA_CalculatedLoss 3441/1899/480/4.267     DA_StaffSmith1 1010/577/153/4.16
DA_ChampionAirdrop 4262/2392/619/4.21     DA_CommerceCore 15027/8077/2506/4.275
DA_GoldDestiny 5952/3395/955/4.138        DA_DuoQueue 13371/7365/2127/4.232
DA_FeelingLucky 6579/3680/988/4.195       DA_FourFourTime 4701/2574/648/4.254
DA_GlassCannon_Silver 1282/751/202/4.074  DA_HealingOrbsII 5206/2933/726/4.183
DA_KickStart 2780/1479/345/4.343          DA_MakeshiftArmorI 326/168/43/4.42
DA_OneTwoFive 1469/767/208/4.344          DA_PrismaticTicket 11053/5507/1618/4.508
DA_19_PyramidScheme_Level8 0/–/–/–        DA_ShoppingSpree 1488/808/267/4.197
DA_StrangeDuet 787/431/108/4.258          DA_TheDropGold 9182/5398/1504/4.033
DA_TwinGuardians 2336/1370/366/4.07       DA_WorththeWaitII 2704/1457/346/4.261
DA_BeltOverflow 5180/2765/536/4.384       DA_CognitiveOverload 5219/2889/762/4.233
DA_DeadlierBlades 1957/1051/259/4.338     DA_ForgedInStrength 2287/1284/298/4.231
DA_HeroicGrabBagPlus 7105/3775/826/4.385  DA_LegionOfThrees 3052/1589/414/4.376
DA_MaxBuild 18555/10113/3271/4.222        DA_Pilfer 4245/2274/756/4.327
DA_SalvageBinPlus 9388/5128/1202/4.277    DA_SpeedyDoubleKill 12914/6989/2036/4.283
DA_TheGoldenDragon 1926/954/247/4.581     DA_Warpath 7241/3746/1566/4.27
DA_Renekton19_HeroAugment 1705/909/107/4.428   DA_19_DemonVisionCrown 193/89/13/4.756
DA_19_HeartsteelPrismaticTourPlus 905/524/95/4.234  DA_19_IonicSparkCrown 393/198/43/4.45
DA_Jazz19_DigOnThis 1855/869/206/4.707    DA_Augment19_Manager_ManagementTrack 3178/1749/708/4.101
DA_19_PentakillCirclet 942/546/104/4.1    DA_19_SwiftstrikerCirclet 415/232/37/4.308
```

（样本合计 224180 / 基线 516170 = 43.4%，占符文总数 44/361 = 12.2%）

`hex.js` 静态表：361 条，`type` 分布 1/2/3 = 97/144/120（`1→白银 2→黄金 3→棱彩`，Code 映射见 `tft.go:114 TftAugmentRarityLabels`）。

### 6.3 本次跑的既有单测（原始输出）

```
$ cd desktop-mygo && go test ./internal/data/ -run 'TestTftCompTrends|TestTftAugment' -count=1
ok  github.com/liangxiaorui1016/golden-cc/desktop-mygo/internal/data  0.354s

$ cd golden-cc-mygo && python -X utf8 -m pytest tests/test_tft_augment.py tests/test_tft_stat.py -q
58 passed
```

### 6.4 复现方式

- 请求体（照抄 `src/tft_cli/stat.py:36 proxy`）：

```json
{"req_alias":"tft_match_overview","is_return_source":0,"version_id":"v1",
 "req_params":{"queueId":"[\"1100\"]","version":"19.2.6202275","stime":"2027-01-02","etime":"2027-01-02",
 "tier":"","level":"","threeStarCount":"","artifactCount":"","emblemCount":"","radiantCount":"",
 "filterOptions":"[{\"type\":\"augment\",\"key\":\"DA_AdvancedLoan\"}]"}}
```

- 头：`Content-Type: application/json; charset=utf-8`、`Accept: application/json, text/plain, */*`、`Origin: https://lol.qq.com`、`Referer: https://lol.qq.com/`、Chrome UA。
- 间隔：本次所有代理请求间隔 1.3s（`TFT_MIN_INTERVAL=1.3`），共发 **101 次** proxy 请求 + 2 次静态表 GET（`hex.js`、`lineup_detail_total.json`），无 429、无封禁。
- 探针脚本与响应 JSON（`probe1..5`）为临时文件，已删除，未进仓库。

### 6.5 未验证 / 待确认清单

1. `total_games` 的确切语义（为何 rank1 = 14.55% 而非 12.5%）：**上游无定义，未确认**。
2. 详情 `use_rate` 隐含分母 ≈3.37M 的成因（是否 7 日/整周期）：**推算，未确认**。
3. 是否存在本次没猜到的海克斯统计/趋势 alias：**无法穷举**（未知 alias 返回 `{}`，网关不回错）。
4. `tft_trait_strength_trend` 的 `main_buff_data` 字段语义（`1_/2_/3_` 疑似连胜/连败档）：**未确认**，README 亦标注「语义未确认」。
5. 非本代理来源（掌盟 H5、tft.qq.com）是否有海克斯排行 JSON：**未验证**。
