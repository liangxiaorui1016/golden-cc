# 全站数字口径审计 · AUDIT-STAT-CONSISTENCY

审计对象：`desktop-mygo`（金铲铲助手 MyGo 版，Go + MyGo + CrychicUI，只有金铲铲 / 国服）
审计日期：2027-01-02　方式：**只读**（未改任何 `.go`，只写本文件）
触发：用户 2027-01-02 13:09 发现「阵容详情页」与「阵容趋势页」同一套阵容（赌德莱文）数字对不上：

| 字段 | 详情页 | 趋势页 | 差异根因 |
|---|---|---|---|
| 前四率 | 33.0% | 63.6% | 详情=`/comp/128` 版本累计 `top4Rate`=32.99；趋势=`/comp/128/trend` 逐日最后一日的 63.64（样本 11 场） |
| 均排 | 5.43 | 3.91 | 累计 `avgPlacement`=5.43 vs 2027-01-01 单日均排 3.91 |
| 出场率 | 0.0% | （列为「—」） | 累计 `pickRate`=0 vs 窗口内 `playRate` 全为 0；但**别的阵容会显示 100%+**，见 🔴-1 |
| 场次 | 97 | 无 | 累计 97 vs 逐日 13/13/7/8/9/13/11（过滤 <10 后剩 4 点） |

已实测复现：把 Go 的 `RankTrends` 逻辑用真实接口数据跑一遍，赌德莱文输出 **前四率 63.64 / 均排 3.91**，与用户看到的一字不差（复现口径见 §9）。

---

## 1. 方法与数据快照

- 真实接口拉取（浏览器 UA，非缓存），全部原始响应落盘在临时目录，只回读摘要：
  - `GET https://www.dataj.cc/api/web/gamedata/gameVersion?setId=19`
  - `GET https://www.dataj.cc/api/web/comp/rank?setId=19&gameVersion=19.2d`
  - `GET https://www.dataj.cc/api/web/comp/128?setId=19&gameVersion=19.2d`
  - `GET https://www.dataj.cc/api/web/comp/{id}/trend`（35 套全量）
  - `GET https://www.dataj.cc/api/web/comp/128/{heroes,equips,hexes}?setId=19&gameVersion=19.2d`
  - `GET https://www.dataj.cc/api/web/comp/{128,153}/battle-builds?setId=19&gameVersion=19.2d`
  - `POST https://www.dataj.cc/api/web/explorer/query`（英雄德莱文 / 羁绊主唱 / 海克斯 / 装备 4 组）
  - `GET https://www.dataj.cc/{hero,equip,hex,trait}?setId=19&gameVersion=19.2d`（SSR `initialRows`）
- 快照要点：最新版本 `19.2d`（`startTime 2026-12-24`，`battleCount 192524`）；`/comp/rank` 共 **35 套**阵容；趋势末端日期 `2027-01-01`。
- 代码证据范围：`internal/data/{dataj,types,trends,ai_run,statinfo}.go`、`internal/ui/pages/{home,comp_list,comp_detail,comp_trend,explorer,favorites,stats,hex_detail,profile,official_lineups,overlay}.go`、`internal/ui/components/{comp_card,comp_table_row,stat_bars,stats_detail,stats_preview,trend_bars,format}.go`、`internal/ui/overlay/{overlay,card,quick,tabs}.go`、`internal/overlay/derive.go`。
- 旧版对照：`desktop/src/**`（NSH/TSX，仍在 git 里，138 个文件）。

---

## 2. 实测字段语义表（后面所有结论的地基）

| 接口 / 字段 | 实测值域 | 真实语义（实测推导） | 证据 |
|---|---|---|---|
| `/comp/rank`·`/comp/{id}` → `top4Rate` | 14.29–63.39 | 百分数 0–100（前四率） | 赌德莱文 32.99 = 8+11+4+9 / 97 = 32.99 ✓ |
| 同上 → `topRate` | 0–43.58 | 百分数 0–100（登顶率/吃鸡率） | — |
| 同上 → `avgPlacement` | 3.53–6.46（全部 35 套，1–8 内） | 名次均值 1–8 | 赌德莱文 (8·1+11·2+4·3+9·4+8·5+16·6+15·7+26·8)/97 = 5.43 ✓ |
| 同上 → `sampleCount` | 7–32891 | 局数（player-games） | — |
| 同上 → **`pickRate`** | 0–1.36 | **场均登场人数（0–8），不是百分数** | 爵士天使 sample 32891：`8×32891/192524 = 1.366` = `pickRate 1.36`；35 套 `ΣpickRate = 7.41`，而 `8×Σsample/192524 = 7.43`（8 人一局）✓ |
| `/comp/{id}/trend` → `playRate` | 0–1.48 | **与 pickRate 同量纲**（场均人数 0–8） | 爵士天使 逐日 1.03/1.20/1.29/1.42/1.44/1.48 对 rank `pickRate 1.36`；6护卫 逐日 1.04–1.11 对 `1.05`；赌艾希 0.68–0.78 对 `0.75` ✓ |
| 同上 → `top4Rate`/`topRate` | 0–63.64 | 百分数 0–100 | 与 rank 同尺度 ✓ |
| `/comp/{id}/heroes|equips|hexes` → `playRate` | 0–101.03 | **该阵容对局内的出现率 0–100(%)**（不同分母！） | 德莱文在赌德莱文里 `playRate=100`（97/97）✓；卡莎 101.03（98/97，上游噪声） |
| 同上 → `starBreakdown/equipCountBreakdown` → `playRate` | 4.26–77.32 | 百分数 0–100（各档在阵内占比，和 = 100） | 卡莎 6.12+32.65+61.22 = 99.99 ✓ |
| `/comp/{id}/battle-builds` → `winRate` | 37.5–71.6（avgPlacement/topRate/top4Rate 全为 `null`） | **量级 = 前四率**（同阵容整体 top4 46.73、top1 10.6，build 不可能 63% 登顶） | comp 153 三组 50.1–71.6；comp 128 组 37.5 |
| `/hero|/equip|/hex|/trait` 页 `initialRows` → `playRate` | hero 0–3.18 / equip 0.01–4.99 / hex 0.01–0.57 / trait 0.01–3.9 | **场均出现次数（sampleCount/(battleCount/8)），不是百分数** | 四类中位数 `sampleCount/playRate` = 24077 / 24531 / 24083 / 24104，而 `battleCount/8 = 24066` ✓（加里奥 76765/3.18 = 24140 ✓） |
| 同上 → `threeStarRate`/`threeStarPlacement` | 0–97.26 / 1–7.11 | 百分数 / 名次 | 应用未展示（见 🟢） |
| `/explorer/query` → `overview.battleCount` | 2564（德莱文条件） | **命中条件的 player-games 数** | 与 `/hero` 页德莱文行完全相等：`sampleCount 2564, avgPlacement 5.1, top4Rate 38.73, topRate 11.19` ✓ |
| `/explorer/query` → comps[].`pickRate` | 0.01–0.65 | **0–1 比值（sampleCount/battleCount），与 rank 的 0–8 尺度差 8 倍** | 主宰花射 1595/2564 = 0.622→0.65；赌德莱文 97/2564 = 0.0378→0.04；琴女17 0.0608→0.06 ✓ |

**一句话总结地基**：dataj 的 `pickRate` / `playRate`（排行、趋势、四张统计页）统一是「**场均登场人次（0–8）**」，只有 explorer 的 comps[].pickRate 是「**0–1 比值**」，而「出场率」这个中文标签被全站当成百分数渲染。

---

## 3. 🔴 同一概念不同数字 / 单位错误（必修）

### 🔴-1　趋势页「出场率」列与「出场率变化」被 ×100 双重放大，可直接显示 100%+
- 位置：`desktop-mygo/internal/data/trends.go:128-131`
  ```go
  case TrendMetricPick:
      if !point.PlayRate.Valid || point.PlayRate.Value < trendRateMin {
          return 0, false
      }
      return point.PlayRate.Value * 100, true   // ← 上游本就是「场均人数」，不该 ×100
  ```
  渲染：`internal/ui/pages/comp_trend.go:318`（值）与 `:143-152`（Δ 也带 `%`）。
- 数据源字段：`/comp/{id}/trend` → `playRate`（实测与 `/comp/rank` 的 `pickRate` 同尺度，见 §2）。
- 证据（真实数据 + 模拟 Go 逻辑）：
  | 阵容 | rank `pickRate` | 趋势尾窗口均值 ×100（页面会显示） |
  |---|---|---|
  | 爵士天使(153) | 1.36 | **117.33%** |
  | 6护卫(126) | 1.05 | **109.00%** |
  | 永恩亚索(159) | 1.12 | **103.67%** |
  | 赌艾希(156) | 0.75 | 72.33% |
  | 琴女17(150) | 0.27 | 30.67% |
  共 **3 套阵容显示超过 100% 的「出场率」**，物理上不可能；同一套阵容在排行/详情页是 1.0%/1.4%/1.1%。
- 对比旧 NSH：`desktop/src/format.ts` 顶部注释「dataj 的百分比字段本身已是百分数，**不再乘 100**」；NSH 没有趋势页，因此这个 ×100 是 **MyGo 迁移新增的错误**。
- 修复建议：删掉 `* 100`（`return point.PlayRate.Value, true`）；`trendRateMax/trailing` 校验补上 `> 8` 上限；`comp_trend.go:143-152` 的 `FormatDelta(...)+"%""` 去掉 `%` 或改叫「场均登场Δ」。若产品坚持要百分数，则在**所有**页面统一换算成「占玩家比例 = value/8*100」（爵士天使 = 17.1%），不能只有趋势页换算。

### 🔴-2　趋势页把「近 3 天窗口均值」当阵容当前值显示，与排行/详情累计口径裸并列
- 位置：
  - 窗口定义 `internal/data/trends.go:17-18`（`trendWindowDays=3`, `trendMinWindowPoints=6`）、`trends.go:163-171`（窗口切分）
  - 近值/Δ `trends.go:175-210`（`RankTrends`：`Current/Top4/Pick/Placement` 均为尾窗口均值）
  - 页面 `internal/ui/pages/comp_trend.go:27`（副标题「近 3 天对比前 3 天」）、`:120-141`（三列取值）、`:318-321`（渲染）
- 数据源：`/comp/{id}/trend`（逐日，最近 7 天，实测 2026-12-26…2027-01-01）。
- 证据（同一批 35 套阵容，两页同名同列对比）：
  | 阵容 | 排行页 前四率 / 均排 | 趋势页 前四率 / 均排 | 差值 |
  |---|---|---|---|
  | 赌德莱文(128) | 32.99 / 5.43 | 63.64 / 3.91 | +30.7 / −1.52 |
  | 编舞永恩(134) | 43.65 / 4.82 | 28.26 / 5.72 | −15.4 / +0.90 |
  | 主宰花射(152) | 33.96 / 5.32 | 27.21 / 5.70 | −6.8 / +0.38 |
  | 爵士天使(153) | 46.73 / 4.64 | 40.81 / 4.94 | −5.9 / +0.30 |
- 另外：Δt 的语义在两页也不同（趋势页是「近 3 天均值 − 前 3 天均值」，排行/详情根本没有 Δ 字段）。
- 修复建议（最小改动、不动口径）：列头改成带窗口的显式文案——首列「前四率（近 3 天）」、第三列「场均排名（近 3 天）」、Δ 列「前四率变化（近 3 天 vs 前 3 天）」，并把副标题补上样本门槛「仅统计单日 ≥10 场的日点」；更彻底的做法是行内再加一列「版本累计」（直接取 `CompSummary` 的累计值，数据已经在 `CompTrendsResult.Comps` 里，`trends.go:41` `Comp CompSummary`，零成本）。

### 🔴-3　同一个「出场率」在三个页面是三种量纲
| 页面 | 来源字段 | 量纲 | 25 套之外举例：主宰花射(152) |
|---|---|---|---|
| 阵容排行 / 详情 / 卡片 | `/comp/rank`·`/comp/{id}`.`pickRate` | 场均人数 0–8 | 0.09 → 显示 **0.1%** |
| 数据检索结果卡片 | `/explorer/query`.comps[].`pickRate` | 0–1 比值（除以命中 player-games） | 0.65 → 显示 **0.7%** |
| 阵容趋势页 | `/comp/{id}/trend`.playRate **×100** | 人次×100 | 爵士天使 117.3% |
- 位置：`internal/ui/pages/explorer.go`（结果直接复用 `components.CompCard`，`explorer.go:505-520`）+ `internal/ui/components/comp_card.go:283-287`（`Label: "出场率"`，`FormatPercent(comp.PickRate.Ptr())`）；对照 `pages/comp_list.go:50`（排序键 `pickRate`）与 `pages/comp_detail.go:186`。
- 证据：同一次 explorer 查询（英雄=德莱文）返回的 comps：主宰花射 `sampleCount 1595, top4Rate 36.49, pickRate 0.65`（相对被过滤的 2564 场），而 `/comp/rank` 同一套是 `sampleCount 2070, top4Rate 33.96, pickRate 0.09`（全版本）。二者 `top4Rate` 也不同（过滤口径），但 UI 上没有任何「已按条件过滤」的标注，都叫「前四率/出场率」。
- 修复建议：`CompCard` 增加「口径 tag」（如 `Scope` 参数，`出场率` 在检索页显示为「命中占比」），或检索页结果卡隐藏出场率、只保留场次/前四率；`explorer` 的 `pickRate` 若要显示为「占命中对局比例」应 ×100 并改标签。

### 🔴-4　详情页同屏两个「出场」，一个是全场口径、一个是阵内口径（0.0% vs 100.0%）
- 位置（同一屏、同一名词）：
  - `pages/comp_detail.go:186`　顶部指标条 `Label: "出场率"` ← `comp.PickRate`（`/comp/{id}` 的 `pickRate`，全版本场均人数 0–8）→ 赌德莱文显示 **0.0%**
  - `pages/comp_detail.go:434`　英雄数据表头 `{"场次","出场","均排","前四"}` ← `hero.PlayRate` → 德莱文那行显示 **100.0%**
  - `pages/comp_detail.go:509-512`　海克斯卡片 `FormatPercent(hex.PlayRate)` + 文案「出场率」← 阵内占比
  - `pages/comp_detail.go:580-583`　装备卡片 `FormatPercent(equip.PlayRate)` ← 阵内占比
- 证据（`/comp/128/heroes|hexes|equips`）：德莱文 `playRate 100`（97/97）、卡莎 `101.03`（98/97）；海克斯「便携锻炉」`playRate 11.34`；装备「石像鬼石板甲」`playRate 79.38` —— 全都是「这套阵容的对局里有多少比例带了它」。
- 修复建议：顶部指标条改成「场均登场」（并在 tooltip 写「每场约 0.00 名玩家走这套」），英雄/海克斯/装备三处表头统一改成「阵内占比」或「阵容内出现率」。命名不统一是这次用户「到处对不上」体感的主要来源之一。

### 🔴-5　`pickRate` / `playRate` 是「场均人次（0–8）」，全站当百分数渲染（单位错误）
受影响渲染点（全部 `FormatPercent`，无 ×100，因此数值与上游一致，但**单位标签是错的**）：
| 页面/组件 | 文件:行 | 标签 | 字段 |
|---|---|---|---|
| 阵容排行卡片 | `components/comp_card.go:283-287` | 出场率 | `CompSummary.PickRate` |
| 阵容排行表格 | `components/comp_table_row.go:30,50-51` | 出场（列头） | 同上 |
| 阵容详情指标条 | `pages/comp_detail.go:186` | 出场率 | `CompDetail.PickRate` |
| 收藏列表 | `pages/favorites.go:47-56` | （无标签，纯 %） | `FavoriteComp`（快照） |
| 悬浮窗指标 | `internal/overlay/derive.go:117-126` | 登场 | `CompDetail.PickRate` |
| 悬停预览/资料详情 | `components/stats_preview.go:136`、`components/stats_detail.go:402-405` | 登场 / 出场率 | `RowMetrics.PlayRate` |
| 资料库四页列表 | `pages/stats.go:64,614` | 出场（列头） | `RowMetrics.PlayRate` |
| 总览·资料榜单 | `pages/home.go:325,364` | 出场率 | `RowMetrics.PlayRate` |
| AI 上下文 | `data/ai_run.go:233,335,364,379` | 出场率 | `PickRate` / `PlayRate` |
- 证据：见 §2 最后三行。举例：爵士天使 `pickRate 1.36` 页面显示「1.4%」，真值含义是「每场约 1.36 名玩家走这套」（17.1% 的玩家）；加里奥 `playRate 3.18` 显示「3.2%」，真值「每场 3.18 个玩家玩加里奥」（39.8% 的玩家）。当作百分数时，全部被低估 **8 倍**（玩家占比 = value/8×100）。
- 影响面：不产生页面间矛盾（除 🔴-1/🔴-3），但会误导用户「出场率才 1.4%？」，也是文档 `changeLog/ai-result-mockup-notes.md` 里写「出场率 0–35%」这类假口径的根源。
- 修复建议：二选一，全站统一：
  (a) 保留原值，标签改「场均登场 1.36 人」（推荐，零换算风险），`FormatPercent` → 数值 + 「人/场」；
  (b) 换算成玩家占比 `value/8*100`，标签留「出场率」，则 1.36 → 17.0%。**必须同一 PR 内全站一起改**，否则回到 🔴-1/🔴-3。

---

## 4. 🟡 单位或口径可疑（可能有意，但需要标注/收紧）

### 🟡-1　AI 上下文标题写「近 7 天趋势」，正文写「近 3 天对比前 3 天」
- `data/ai_run.go:458` / `:461` → `"## 近 7 天趋势"`；`:275` → `"每套阵容：近 3 天对比前 3 天，正数表示变好。"`；窗口实际是 `trends.go:17` 的 3 天。上游返回 7 个日点，代码只用尾 3 天。
- 影响：喂给模型的 prompt 自相矛盾；模型很可能把 3 天窗口均值说成「近 7 天趋势」。建议两处统一为「近 3 天 vs 前 3 天（共 7 日日点）」。

### 🟡-2　趋势页第一列的 1..N 序号是「按 Δ 排序」的序号，不是强弱排名
- `data/trends.go:210-222`：`RankTrends` 的排序键是 `Delta`（`HasDelta` 优先 → `Delta` 降序 → 名称）。
- `pages/comp_trend.go:300-310`：第一列渲染 `strconv.Itoa(index+1)`。
- 证据（实测排序结果前两名）：琴女17（Δ 前四率 +35.2）、6护卫（+31.3），而前四率绝对值最高的是琴女17、6护卫，看似巧合；但第 12 名「爵士天使」（Δ 只有 +1.4）与第 11 名「永恩亚索」（Δ −0.2）顺序完全由 Δ 决定，与页面右侧「前四率」列不同序（爵士天使 40.81 > 永恩亚索 50.97 却排在后面）。用户会把序号读成「趋势排行」。
- 建议：序号列标题标注「按变化排序」，或改成按选中指标排序 + 单独的 Δ 列。

### 🟡-3　趋势页在日点不足 6 个时，窗口退化为「单日 vs 单日」，无任何提示
- `data/trends.go:163-171`（`size>=6` → 3v3；`size>=2` → 1v1）。
- 实测：`救生员值班中(146)` 有效日点 5 → 单日 vs 单日（前四率 45.0 → Δ 基于 1 天）；`摇滚VN(136)` 5 点；`赌德莱文(128)` 只有 4 点（13/13/13/11 场）→ 页面显示的 63.64/3.91 就是 2027-01-01 一天的值。
- 建议：`n<6` 的行把 Δ 显示为「—」并在副标题写「样本不足，未做对比」，或直接过滤掉（真实差距来自样本 11 场的单日波动）。

### 🟡-4　详情页「近况趋势」折线不做小样本过滤，与趋势页的 `sampleCount>=10` 门槛不一致
- `components/trend_bars.go:24-35`（`TrendPoints` 只取最后 10 个 `Top4Rate` 有效的日点，**不看 sampleCount**）；`data/trends.go:107-110` 则有 `>=10` 门槛。
- 证据：赌德莱文 12-28（7 场，top4 14.29）、12-29（8 场，top4 0）会画进详情页折线，但趋势页把它们丢掉了。
- 旧 NSH 同样如此（`desktop/src/components/TrendBars.tsx:9-12`，迁移属于照搬，非新增）。
- 建议：详情页折线也套 `trendMinSampleCount`，或对低样本日点画空心点并标注场次。

### 🟡-5　「阶段构筑」的 `winRate` 没有维度标签，实测量级 = 前四率
- `pages/comp_detail.go:690-695`：`FormatPercent(build.WinRate.Ptr())` + 下一行「N 场」，界面上没有任何字段名。
- 证据：`/comp/153/battle-builds` 全部 build 的 `winRate` 在 50.1–71.6（同阵容整体 top4Rate 46.73、topRate 10.60、`avgPlacement/topRate/top4Rate` 在 build 层全是 `null`）→ 只能是前四率口径的「胜率」；`/comp/128` 的一个 build `winRate 37.5`（8 场）。
- 风险：同一页上方「前四率 46.7% / 登顶率 10.6%」，下方突现「63.3%」，用户会当成吃鸡率或另一套口径。
- 建议：给该数字加标签「前四率（该构筑）」；若确实是胜率，请在 tooltip 写清定义。

### 🟡-6　悬浮窗 ★ 标记的过滤阈值假定 playRate 是 0–1（死判断）
- `internal/overlay/derive.go:21`（`starPlayRate = 1.0`）+ `:224`：`if row.PlayRate.Float() >= starPlayRate || row.StarLevel == 1`。
- 实测 `starBreakdown[].playRate` 是 0–100 百分数（卡莎 6.12/32.65/61.22）→ 条件恒真，等于没过滤（原意应是「占比 <1% 的星级不展示」）。
- 影响：目前只是多显示低占比星级（最多 3 个，`StarLimit`），不产生错数；但一旦上游把该字段改成比值就会立刻失效。
- 建议：阈值改成 `>= 1`（百分数口径下的 1%）并写注释，或换算成占比。

### 🟡-7　全站没有小样本门槛，榜单直接展示 7–12 场的阵容
- `pages/comp_list.go:140-165`（`compListRows` 只做 tier/关键词过滤，无 sampleCount 门槛）、`pages/comp_detail.go` 顶部、`components/comp_card.go`、`components/comp_table_row.go` 均无。
- 证据：`/comp/rank` 35 套里 `sampleCount < 200` 有 11 套，最小：`我又蹦又唱(143) 7 场 / top4Rate 14.29 / tier 空`、`月男璐璐(154) 12 场 / 41.67`、`K/DA阿狸(135) 22 场`、`齿痕(147) 29 场`。排行页把它们当正常卡片展示（前四率 14.3%），趋势页却对 <10 场的日点做过滤 —— 两页的「可信度门槛」不一致。
- 数据侧旁证：上游自己的 meta 描述写了「支持按版本与**样本量**筛选排序」，即 dataj 自身有该门槛，桌面端没做。
- 建议：加一个全局/页面级「最小场次」筛选（默认 100 或 20），或对 <N 场的行加「样本不足」灰标；至少让趋势页与榜单页门槛一致。

### 🟡-8　同名英雄多行不合并，资料库英雄页会同屏出现同名不同数字
- `data/dataj.go` 的 `statsGroupKey` / `NormalizeStatsRows`（`:618-742`）按 `EntityID`（heroId）分组，不做同名合并。
- 实测（hero 页 110 行 / 93 个唯一名，12 个重名）：`娑娜` 6 行；`萨勒芬妮` 3 行 → `sampleCount 37882 / 3594 / 292`，`avgPlacement 3.99 / 7.02 / 7.85`，`top4Rate 60.82 / 5.82 / 0.68`。`永恩` 35855 与 10807；`奥拉夫` 54061 与 89（`playRate 0`）。
- 加剧不一致的是：**总览「资料榜单·英雄」按下标名去重只留 playRate 最大那行**（`pages/home.go:254-270` `seen[row.Name]`），所以总览的萨勒芬妮 = 3.99/60.82，而英雄页三行并存含 7.85/0.68。
- 旧 NSH 有同样的按名取最大样本逻辑（dataj 侧「同名英雄多行」是已知数据特性）。
- 建议：资料库列表按名折叠（保留样本最大行 + 「+N 个同名条目」展开），或至少给重名行加副标题（heroId/费用区分）；并把总览的去重规则与列表统一。

### 🟡-9　排序口径未标注的三处（数值不矛盾，但用户会误判顺序含义）
1. `pages/home.go:254-270`：总览资料榜按 `playRate` 降序取 top5，页面没有任何「按出场率排序」的字样（只显示 前四率/出场率 两列）。
2. `pages/explorer.go:505-520`：检索结果卡按上游返回顺序（实测= `sampleCount` 降序：1595/156/146/97/72/37/13/11/8…），没有「按场次排序」说明。
3. `internal/overlay/derive.go:80-92` + `app/overlay.go:37`（`OverlayRankLimit=6`）：悬浮窗默认 6 套 = 上游 `/comp/rank` 原始顺序（实测= `top4Rate` 降序），而应用「阵容排行」页默认排序是 `avgPlacement` 升序 → 第 2/3 名顺序不同（悬浮窗：6护卫、国风95；排行页：卡密95、6护卫）。
- 建议：三处都在标题/表头写一句排序依据；悬浮窗与排行页用同一个排序函数（`compListRows` 默认键）。

### 🟡-10　值域未校验：详情英雄表会显示 101.0% 的「出场」
- `pages/comp_detail.go:380-390`（四个格子直接 `FormatPercent(hero.PlayRate.Ptr())`），无 clamp。
- 证据：`/comp/128/heroes` 卡莎 `sampleCount 98`（大于该阵容 `sampleCount 97`）→ `playRate 101.03` → 显示「101.0%」。
- 对照：悬浮窗 `internal/ui/overlay/overlay.go:423-429` 的 `equipRate` 有 `min(max(v,0), rateMax=100)` 钳制，所以悬浮窗的装备占比不会 >100%，而详情页同一字段会 → 同一数据两页表现不同（悬浮窗 100%，详情 101.0%）。
- 建议：抽一个公共 `ClampPercent` 在格式化层统一钳制 + 记一条告警日志。

### 🟡-11　收藏页显示的是「收藏那一刻的快照」，不随数据刷新
- 写入：`pages/comp_detail.go:826-836`（`store.ToggleComp(... AvgPlacement/Top4Rate/SampleCount ...)`）；存储：`internal/app/favorites.go:13-20`；展示：`pages/favorites.go:47-56`「均排 x · 前四 y% · N 场」。
- 证据：`pages/favorites_test.go:76` 断言 `"均排 3.70 · 前四 60.7% · 4,471 场"` 就是快照值；`normalizeFavorites`（`app/favorites.go:38-53`）只做空值过滤，没有过期/刷新逻辑。跨版本后同一套阵容的 `compId` 数据变了，收藏页仍是旧数字（与排行/详情/趋势都不一致）。
- 建议：收藏只存 id/名字/版本，数字每次进页面用 `FetchCompRank` 现算；或在收藏行加「截至 2027-01-01」的时间戳。

### 🟡-12　悬浮窗「上人口」表是硬编码常量，无数据源
- `internal/ui/overlay/quick.go:21-30`：`levelRows = {2级 1-3 0},{3级 1-4 2},{4级 2-1 8},{5级 2-5 18},{6级 3-2 32},{7级 3-5 52},{8级 4-2 88},{9级 5-1 136}`（等级 / 回合 / 金币）。
- 这些是经验值，随赛季经济改动会失真，且与 dataj 无对应字段（dataj 没有该维度）。属于「看起来像数据、其实是常量」。
- 建议：标注为「参考节奏（写死）」或移到设置项；若确定当前赛季（19.2d）不适用，应更新。

### 🟡-13　检索页指标条的「平均排名/前四率/登顶率」不是「命中阵容」的均值
- `pages/explorer.go:434-450`（`explorerStatStrip`）+ 常量 `:49-53`。
- 实测：英雄=德莱文的 `overview = {battleCount 2564, avgPlacement 5.1, top4Rate 38.73, topRate 11.19}`，与 `/hero` 页德莱文那一行**完全相同** —— 它是「带德莱文的那些玩家对局的整体成绩」，而不是「命中 21 套阵容」的汇总成绩；同屏下方 21 张阵容卡的均排是 3.79–5.7 不等。
- 另有同名不同义：这里的「平均排名」是**玩家名次**（含德莱文玩家的平均名次），与阵容卡上的「平均排名」（这套阵容的各局名次）不是同一总体。
- 建议：标签改成「命中英雄的对局均排 / 前四率」（或在 multi-rule 时写「条件命中对局」）；否则用户会拿 5.1 去和阵容卡的 3.79 比较。

### 🟡-14　AI 上下文把含 7 场样本的全量榜单直接喂给模型，措辞与 UI 不一致
- `data/ai_run.go:229-243`（`aiCompRankLines`：全 35 套、无样本门槛、「按场均排名从强到弱」）；UI 用词是「平均排名 / 均排」，prompt 用「场均排名」。
- `data/ai_run.go:284`（`前四率Δ / 出场率Δ / 场均排名Δ`）在 🔴-1/🟡-1 未修前会把 ×100 倍的出场率Δ 一起喂给模型。
- 建议：AI 侧加 minSample 过滤（如 `<50` 场标「样本不足」）；术语与 UI 对齐；修 🔴-1 后自动恢复。

### 🟡-15　趋势请求不带 `setId` / `gameVersion`（潜在跨赛季串数据）
- `data/dataj.go:327-332`：`if piece != PieceTrend` 才带 `setId/gameVersion`，趋势始终无参（`FetchCompTrend` 也传 `""`、`DefaultSetID`）。
- 实测：`/comp/128/trend` 与 `/comp/128/trend?setId=19&gameVersion=19.2d` **返回完全一致**（服务端忽略该参数），今天无害；但一旦上游改口径或应用到别的赛季，趋势不会跟着变。
- 建议：仍把 `setId`（和 `gameVersion`）带上，保留 `FetchCompTrends` 与 rank 的一致性；至少在注释里写明「上游 trend 端点不认参数，实测同值」。

---

## 5. 🟢 无问题（列出来备查）

| 检查项 | 位置 | 结论 / 证据 |
|---|---|---|
| 排行榜 5 个排序键与显示字段 1:1 | `pages/comp_list.go:42-50,109-127`；`components/comp_card.go:274-288`、`comp_table_row.go:27-30` | 排序键 `avgPlacement/top4Rate/topRate/pickRate/sampleCount` 与卡片/表格显示的 `AvgPlacement/Top4Rate/TopRate/PickRate/SampleCount` 一一对应；`avgPlacement` 升序、其余降序 ✓ |
| 资料库 5 个排序键与显示列 1:1 | `pages/stats.go:55-64,614-615` | `avgPlacement/top4Rate/topRate/playRate/sampleCount` ↔ 列头「均排/前四/登顶/出场/场次」✓（注意 comp 侧叫 `pickRate`、统计侧叫 `playRate`，两者确实是同一个 `RowMetrics.PlayRate` vs `CompSummary.PickRate`，各自内部一致） |
| 名次分布百分比 | `components/stat_bars.go:46-72` | `placementDistribution` 的 `count` 合计 = `sampleCount`（实测赌德莱文 8+11+4+9+8+16+15+26 = 97 = `sampleCount` ✓），`DistributionRows` 以 count 合计归一（`total<=0` 才回退 sampleCount），不会出现百分比不满 100 ✓ |
| 羁绊合并 / 样本加权 | `data/dataj.go:618-742`（`mergedMetrics`） | 与上游自己的聚合完全一致：主唱 3 档实测合并 `samples 108953 / avgP 4.46 / top4 49.85 / top1 14.52`，dataj explorer 同 tierId 返回 `battleCount 108953 / avgPlacement 4.46 / top4Rate 49.84 / topRate 14.52` ✓ 「出场率相加」也与设计相符（各档相加 = 该羁绊总人次） |
| 版本解析 | `data/dataj.go:203-226`（`ResolveVersion` 取 `startTime` 最大） | 实测 `/gamedata/gameVersion` 最新 = `19.2d`（2026-12-24），与页面「当前版本」一致 ✓ |
| 检索规则用 traitTierId 而非 traitId | `pages/explorer.go:236-247` | 实测 `type=trait, targetId=85970101(主唱 tier)` → 命中 33 套 / 2564…108953 场；`targetId=364(主唱 traitId)` → **0 套**。当前实现正确 ✓ |
| 悬浮窗指标与详情同源 | `internal/overlay/derive.go:112-128`；`internal/ui/overlay/overlay.go:312-350` | 均取 `FetchCompDetail`，含 均排/前四/登顶/登场 + 名次分布 + 阶段构筑，与详情页数字一致（仅「登场」措辞与别处「出场率」不同，见 🔴-4/🟢 备注）✓ |
| 资料库详情的档位行 | `components/stats_detail.go:584-624` | 羁绊每档显示「均排 + N 场」取自 `Tiers`（即上游每档原值，不参与合并）✓；`TraitTierStatsRow` 的 `sampleCount/avgPlacement` 与 `initialRows` 一致 |
| 海克斯阶段卡 | `components/stats_detail.go:517-556` | `roundStats[].top4Rate`（实测 40/50/0 等，0–100）与 `sampleCount` 直接 `FormatPercent/FormatCompact` ✓；但 `roundStats` 里 2 场的小样本（便携锻炉 4-2 只 2 场）无门槛 —— 归入 🟡-7 建议 |
| 个人数据页 | `pages/profile.go:317-330,1274-1299` | `前四率 = Top4/Total*100`、`吃鸡率 = Top1/Total*100`，用 `FormatPercent` ✓ 无重复 ×100；名次分布用最近 ≤35 场（`profileBattleLimit=35`，`profile.go:134`）与 `StatList` 的「总场次」不是同一总体 —— 属统计口径提示（可与 🟡-7/🟡-13 一并加说明），数值本身算得对 |
| 卡片/表格的场次单位 | `components/comp_card.go:171-176`、`comp_table_row.go:73-81`、`pages/comp_detail.go:132` | 都是 `FormatCompact(sampleCount) + " 场"` ✓ 一致 |
| 缓存一致性 | `data/dataj.go:20-23`（`compCacheTTL 4min` / `statsTTL 5min` / `versionTTL 5min`） | 同一次页面渲染中 rank / detail / pieces 走同一缓存键（`setId:gameVersion[:compId]`）✓ 不会出现「排行和详情取到不同批次」的抖动（🔴-2 的差异不是缓存造成的，是接口口径不同） |
| 详情→趋势接口的入参 | 见 🟡-15 | 实测带参/不带参同值，当前无影响 |

---

## 6. 逐页「界面数字 → 数据源字段 → 判定」清单

### 6.1 总览 `pages/home.go`
| 界面数字（文件:行） | 数据源 | 判定 |
|---|---|---|
| 赛季名（`:571-575`） | 官方 `LoadOfficialSeason` | 🟢 非统计数字 |
| 「阵容 N 套」（`:616`） | `len(FetchCompRank.Comps)` = 35 | 🟢 与排行页副标题同源同值 |
| 「英雄 N 位 / 装备 N 件」（`:617-618`） | `len(FetchHeroStats)` / `len(FetchEquipStats)`（合并后 110 / 140 行，其中 12 个重名未合并） | 🟡 见 🟡-8（口径=dataj 原始行数，含重名与 7 场小样本，不是「去重后的英雄数」） |
| 强势阵容卡片 均排/前四率/登顶率/出场率/场次 | `CompSummary.*`（rank） | 🔴 出场率单位（🔴-5）；其余 🟢 |
| 「当前版本强势阵容」取 4 套（`:770-782` 走 `homeTopComps` `:453-466`） | `tier` 升序 → `avgPlacement` 升序 | 🟢 与排行页默认排序一致 ✓ |
| 资料榜单 前四率/出场率（`:318,325,364-378`） | `RowMetrics.Top4Rate/PlayRate` | 🔴 出场率单位（🔴-5） |
| 资料榜单排序（`:254-270` `playRate` 降序 top5，按名去重） | `PlayRate` | 🟡 排序未标注（🟡-9.1）；沿用名去重与统计页不一致（🟡-8） |
| 收藏徽标「N 套」（`:365-378`） | `FavoriteList.Count()` | 🟢 |

### 6.2 阵容排行 `pages/comp_list.go`
| 界面数字 | 数据源 | 判定 |
|---|---|---|
| 副标题「35 套阵容」（`:163-168`） | `len(rank.Comps)` | 🟢 |
| 均排/前四/登顶/出场/场次（表格列 `comp_table_row.go:27-30`，卡片 `comp_card.go:274-288`） | `CompSummary.AvgPlacement/Top4Rate/TopRate/PickRate/SampleCount` | 🔴 出场率单位；🔴-5 |
| 排序（`:42-50,109-127`） | 同上字段 | 🟢 与显示一致 |
| 梯队筛选（`:32,74-88`） | `CompSummary.Tier`（含空 → 未定级） | 🟢 |
| （缺失）小样本提示 | — | 🟡-7 |

### 6.3 阵容详情 `pages/comp_detail.go`
| 界面数字（行） | 数据源 | 判定 |
|---|---|---|
| 头部「97 场」（`:132`） | `CompDetail.SampleCount` | 🟢 |
| 指标条 平均排名/前四率/登顶率/出场率/场次（`:183-187`） | `CompDetail.AvgPlacement/Top4Rate/TopRate/PickRate/SampleCount` | 🔴 出场率单位；🔴-4（同屏撞词） |
| 英雄数据表 场次/出场/均排/前四（`:380-390`，表头 `:434`） | `CompHeroStat.SampleCount/PlayRate/AvgPlacement/Top4Rate`（阵内 0–100） | 🔴-4 命名；🟡-10 未钳制（卡莎 101.0%） |
| 海克斯卡 均排 + 出场率（`:504,509-512`） | `CompHexStat.AvgPlacement/PlayRate`（阵内） | 🔴-4 命名 |
| 装备排行 均排 + 出场率 + N 场（`:575,580-583`） | `CompEquipStat.AvgPlacement/PlayRate/SampleCount`（阵内） | 🔴-4 命名 |
| 阶段构筑「N 人成型 / N 套构筑」（`:657-675`） | `BattleBuildGroup.PeopleNum`/`len(Builds)` | 🟢 |
| 阶段构筑 build「xx.x% + N 场」（`:690-695`） | `BattleBuild.WinRate`（量级=前四率） | 🟡-5 无标签 |
| 名次分布（`:307-318`） | `PlacementDistribution` + `SampleCount` | 🟢（合计=97 实测） |
| 近况趋势折线（`pages/comp_detail.go:730-741` → `trend_bars.go`） | `/comp/{id}/trend` 每日 `top4Rate`(+`avgPlacement` hover) 0–100 | 🟡-4 无样本过滤；🟢 单位正确 |
| 排序（英雄/海克斯/装备按 `sampleCount` 降序，`:412-414,459-461,530-532`） | `SampleCount` | 🟢 明确 |

### 6.4 阵容趋势 `pages/comp_trend.go` + `data/trends.go`
| 界面数字（行） | 数据源 | 判定 |
|---|---|---|
| 副标题「近 3 天对比前 3 天」（`:27`） | 常量 + `trendWindowDays=3` | 🟢 与实现一致（但与 AI 的「近 7 天」矛盾，🟡-1） |
| 「N 套阵容」（`:112-118`） | `len(RankTrends(res, top4))` | 🟢 |
| 首列 前四率/出场率/场均排名（`:120-141,318`） | 尾窗口均值：`Top4Rate`（0–100 ✓）/ `PlayRate×100`（❌）/ `AvgPlacement`（1–8 ✓） | 🔴-1、🔴-2 |
| 第二列 场均排名（`:138-141,319`） | 尾窗口 `AvgPlacement` 均值 | 🔴-2（口径）、🟢 单位 |
| 第三列 Δ（`:143-152,320`） | 尾均值 − 首均值（`avgPlacement` 反向） | 🔴-1/🔴-2；🟡-2（排序键）🟡-3（n<6 退化） |
| 序号 1..N（`:300-310`） | 排序位次（按 Δ） | 🟡-2 |
| 剔除 `sampleCount<10`（`trends.go:107-110`） | `TrendPoint.SampleCount` | 🟢（唯一做了样本门槛的页，但与详情折线不一致 🟡-4） |
| 0 值显示「—」（`:127-135,138`） | — | 🟢（与别页「0.0%」表现不同，属可接受） |

### 6.5 数据检索 `pages/explorer.go` + `data.FetchExplorer`
| 界面数字（行） | 数据源 | 判定 |
|---|---|---|
| 命中阵容「N 套」（`:443`） | `len(result.Comps)` | 🟢 |
| 相关对局（`:444`） | `overview.battleCount`（= 命中条件的 player-games，实测 2564 = `/hero` 德莱文行 sampleCount） | 🟢 标签可接受（是命中条件下的对局人次，**不是「局」**——建议写「相关对局人次」） |
| 平均排名/前四率/登顶率（`:445-447`） | `overview.avgPlacement/top4Rate/topRate`（= 命中英雄玩家的成绩） | 🟡-13 语义未标注 |
| 结果卡 均排/前四/登顶/出场/场次 | `comps[]` 的 `CompSummary.*`（已按条件过滤的聚合） | 🔴-3（出场率 0–1 比值）、🔴-5 |
| 下拉选项按 `sampleCount` 排序（`:118-131`） | `stats.sampleCount`（hero/equip/hex/trait 的 raw 行，按名去重取最大样本 `:95-111`） | 🟢 |
| 检索结果顺序（`explorer.go:505-520`） | 上游返回顺序（实测 sampleCount 降序） | 🟡-9.2 |

### 6.6 推荐阵容 `pages/official_lineups.go` / `official_lineup_detail.go`
| 界面数字 | 数据源 | 判定 |
|---|---|---|
| 「N 套」（`:73-81`） | `len(lineups)` | 🟢 |
| 「点赞 N」（`:127` `FormatInt(&like)`） | `OfficialLineup.Like`（RawValue→Float，实测为数字字符串） | 🟢 无单位问题（仅取整，四舍五入） |
| 「N 名英雄」（`:94-105`） | `LineupMainUnits` 长度 | 🟢 |
| 时间（`:122-125`） | `rel_time` 取前 16 位 | 🟢 |
| （推荐阵容页不含任何 dataj 统计数字） | — | 🟢 |

### 6.7 收藏 `pages/favorites.go` + `app/favorites.go`
- 「已收藏 N 套阵容」（`:41-43`）= `Count()` 🟢
- 每行「均排 x · 前四 y% · N 场」（`:47-56`）= 收藏时快照（`app/favorites.go:13-20`）→ 🔴 出场率不在此显示（无 Plays 字段 ✓）；🟡-11 快照过期；🟡-7 小样本（收藏可包含 12 场的阵容）。

### 6.8 悬浮窗 `internal/ui/overlay/*` + `internal/overlay/derive.go` + `app/overlay.go`
| 界面数字 | 数据源 | 判定 |
|---|---|---|
| 均排/前四/登顶/登场（`derive.go:117-126`，渲染 `card.go:254-275`） | `CompDetail`（与详情页同源） | 🔴-5 登场单位；🟢 数值与详情一致 |
| 装备优先「xx%」（`overlay.go:423-429` `equipRate` 钳 0–100 后取整） | `CompEquipStat.PlayRate`（阵内 0–100） | 🟢/🟡-10（与详情页的未钳制不一致） |
| 「N 人成型」（`derive.go:396-409` `ReadyLabel`）、构筑组「N 人」（`tabs.go:300-330`） | `BattleBuildGroup.PeopleNum` | 🟢 |
| 3★ 星级标记「3★ 4.68」（`derive.go:215-245` `StarMarks`） | `StarBreakdown.AvgPlacement` + 过滤 `PlayRate>=1.0` | 🟡-6（阈值按 0–1 写） |
| 上人口表 等级/回合/金币（`ui/overlay/quick.go:21-30`） | **硬编码** | 🟡-12 |
| 名次分布（`tabs.go:320-328`） | `PlacementDistribution` + `SampleCount` | 🟢 |
| 6 套默认来源与顺序（`derive.go:80-92`、`app/overlay.go:37`） | `/comp/rank` 原始顺序（top4Rate 降序） | 🟡-9.3 |
| 英雄格「★均排」由 `rosterRows`（`tabs.go:30-55`）取 `/comp/{id}/heroes` | `CompHeroStat.StarBreakdown` | 🟡-6 |

### 6.9 资料库 4 页 `pages/stats.go` + `components/stats_detail.go` + `pages/hex_detail.go`
| 界面数字 | 数据源 | 判定 |
|---|---|---|
| 副标题「N 条」（`stats.go:397-402`） | 合并后的行数（hero 110 / equip 140 / hex 300 / trait 96→48） | 🟡-8（hero 含重名；trait 是 96 行合并成 48 行，与 dataj 页面行数不同） |
| 列表 均排/前四/登顶/出场/场次（`stats.go:608-615`，列头 `:64`） | `RowMetrics.*`（`initialRows` 原值 / 合并后加权值） | 🔴-5 出场单位；🟢 前四/登顶 0–100 ✓ |
| 排序（`:55-59,352-375`） | 同字段 | 🟢 |
| 悬停预览 均排/前四/登场（`components/stats_preview.go:134-136`） | 同上 | 🔴-5；🟢 同源 |
| 详情指标条（`components/stats_detail.go:389-407`） | 同上 + `SampleCount` | 🔴-5 |
| 海克斯阶段卡 前四率 + N 场（`:517-556`） | `RoundStat.Top4Rate/SampleCount`（实测 0–100，样本可低至 2 场） | 🟢 单位；🟡-7 小样本 |
| 羁绊档位「均排 + N 场」（`:584-624`） | `TraitTierStatsRow.*`（上游每档原值） | 🟢 |
| 羁绊「激活 N档」/ 未激活文案（`stats.go:292-320`、`stats_detail.go`） | 官方 `season.Traits` 的 `numList`/`level`/`color` | 🟢 非统计数字 |
| 英雄「统一星级率/三星均排」（`threeStarRate/threeStarPlacement` 实测存在） | — | 🟢 **未展示**（缺失功能，非错误；如需展示注意 `threeStarRate` 是 0–100 百分数） |

### 6.10 AI 上下文 `data/ai_run.go`
- `aiCompRankLines:229-243`：均排/前四/登顶/出场/场次 = `CompSummary.*`（`aiPercentText(Top4Rate,1)` ✓ 不重复 ×100、`PickRate` 1 位小数按百分号输出 ❌ 单位同 🔴-5）、无小样本门槛（🟡-14）。
- `aiCompDetailLines:325-390`：阵容 + 装备/海克斯的阵内 `PlayRate` 当作「出场率 %」（🔴-4 命名）。
- `aiTrendLines:271-289`：窗口 Δ 与趋势页同源 → 继承 🔴-1（出场率Δ ×100）、🔴-2（3 天窗口）；标题「近 7 天趋势」错（🟡-1）。
- `aiHandLines:392-420`：手牌命中阵容的 前四率/均排（`CompSummary`）→ 单位 🟢。

---

## 7. 与旧 NSH 版（`desktop/src`）口径对照

| 项 | 旧 NSH | 新 MyGo | 结论 |
|---|---|---|---|
| 百分数是否 ×100 | `desktop/src/format.ts:1` 明确注释「dataj 的百分比字段本身已是百分数，**不再乘 100**」 | `components/format.go:20-26` 同（`FormatPercent` 无 ×100） | 🟢 迁移保持 |
| 趋势页 | **不存在**（只有详情页 `components/DetailExtra.tsx:132` 的 `TrendBars`） | 新增整页 `pages/comp_trend.go` + `data/trends.go` | ❌ **🔴-1 的 ×100 是迁移新增**（新页新逻辑） |
| 详情趋势折线 | `components/TrendBars.tsx:9-12` 取末 10 点、无样本过滤 | `components/trend_bars.go:24-35` 完全一致 | 🟢 照搬（🟡-4 是老问题） |
| `pickRate` 当百分数 | `components/CompCard.tsx:138`、`CompTableRow.tsx:110`、`pages/CompDetail.tsx:164` | 同（🔴-5） | 🟡 老毛病，迁移未纠正（建议这次一并修） |
| 排行排序键 | `desktop/src/pages/CompList.tsx:47,54` `pickRate` ↔「出场率（高→低）」 | `pages/comp_list.go:46,50` 相同 | 🟢 |
| 收藏 | `desktop/src/favorites.ts` | `internal/app/favorites.go`（同样存快照） | 🟡-11 老问题 |
| 同名多行 | dataj 侧特性（旧版同样存在） | 同 | 🟡-8 老问题 |
| trait 合并加权 | `desktop/src/data/dataj.ts` 系列合并逻辑 | `data/dataj.go:618-742` | 🟢 与上游自聚合实测一致（§5） |
| 悬浮窗等级表 | `desktop/src/components/overlay/OverlayContent.tsx`（同款硬编码） | `ui/overlay/quick.go:21-30` | 🟡-12 老问题 |

---

## 8. 修复优先级建议（不动代码，仅排序）

1. **🔴-1**（`trends.go:128` 删 `* 100`）—— 一行改动，消除「出场率 117%」这种硬错误。
2. **🔴-2**（趋势页列头/副标题加「近 3 天」，或行内补「版本累计」列）—— 直接回应本次投诉，且数据已在手（`TrendRow.Comp` 就是累计 `CompSummary`）。
3. **🔴-5 + 🔴-4 + 🔴-3**（全站统一 `pickRate/playRate` 的单位与命名：场均登场 vs 出场率 vs 阵内占比；explorer 的 0–1 比值单独命名）—— 一次全局文案/格式化层收口，之后 🟡-13/🟡-14 自动缓解。
4. **🟡-7 / 🟡-10**（样本门槛 + 值域钳制）—— 防「14.3% 前四率」「101% 出场」这类极端值上屏。
5. 其余 🟡 按页面归属分批（AI/悬浮窗/收藏/总览排序标注）。

---

## 9. 复现要点（供复核）

- 模拟 Go 趋势逻辑（Python 复刻 `trendFilterPoints` → `trendWindows` → `trendMean` → `round2`）对 35 套阵容的输出（节选，与页面一致）：
  `爵士天使 n=7 前四 40.81 出场(×100) 117.33 均排 4.94 | 排行 46.73 / 1.36 / 4.64`；
  `6护卫 n=7 62.12 / 109.00 / 4.01 | 59.23 / 1.05 / 4.11`；
  `赌德莱文 n=4 63.64 / — / 3.91 | 32.99 / 0.00 / 5.43`。
- `pickRate` 尺度验证：`8*32891/192524 = 1.366 ≈ pickRate 1.36`；`ΣpickRate(35 套) = 7.41 ≈ 8*178808/192524 = 7.43`。
- `playRate` 尺度验证（统计四页）：`sampleCount/playRate` 中位数 24077/24531/24083/24104，`battleCount/8 = 24066`。
- explorer 尺度验证：`overview` 与 `/hero` 德莱文行全字段相等；`comps[].pickRate ≈ sampleCount/overview.battleCount`（0–1 比值）。
- 全部原始响应当时落在临时目录（`rank.json / detail128.json / trend*.json / alltrends.json / heroes128.json / equips128.json / hexes128.json / builds*.json / explorer.json`），未写入仓库；复跑上面的 URL 即可重现（`setId=19&gameVersion=19.2d`，趋势端点不带参数亦同值）。
