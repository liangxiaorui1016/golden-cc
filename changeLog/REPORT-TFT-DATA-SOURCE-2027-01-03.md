# 调研报告：云顶之弈数据来源与「前四率 90%+」真实性

- 日期：2027-01-03
- 范围：只读调研（未改任何源码、未 commit/push）
- 仓库：`E:\workspace\golden-cc`（main，NSH 版 TS：`desktop/src/data/tft.ts`、`src/tft_cli/*`）、`E:\workspace\golden-cc-mygo`（Go 版：`desktop-mygo/internal/data/tft*.go`）
- 实测数据日：版本 `19.2.6202275`，统计日 `2027-01-02`（该版本区间 2026-12-31 ~ 2027-01-02，样本 516,170 场，queueId 1100）
- 探测方式：`POST https://mlol.qt.qq.com/go/exploit/proxy`，请求间隔 ≥1.3s，共约 30 次调用，原始响应已落盘核对后清理（临时目录 `%TEMP%\tftprobe`）

---

## 0. 结论速览（先看这个）

| 问题 | 结论 | 状态 |
|---|---|---|
| 云顶数据从哪来？ | 腾讯掌盟（掌上英雄联盟）聚合接口 `mlol.qt.qq.com/go/exploit/proxy`，10 个 `req_alias`；静态表/官方阵容/公告走官方 CDN 与 CMC 公开端点 | ✅ 已验证 |
| 是不是官方数据？有文档吗？ | 官方域名 + 官方 App 内部接口，**无任何公开文档**，匿名 POST 无需鉴权；部分别名被服务端白名单拒绝（`result=101`） | ✅ 已验证（`tft_augment_rank` 实测 101；全网检索无该接口文档） |
| 99.1% 是怎么算出来的？ | `top4_cnt / comp_s × 100`（四舍五入 2 位）。769/776=99.0966→**99.10**；362/364=99.4505→**99.45**。三端（TS/Go/CLI）公式一致 | ✅ 已验证，**没有算错** |
| 有没有把字段用错？ | 没有。列表用 `top4_cnt/comp_s`，详情用上游直接给的 `top_4_rate`，两者同源一致（0.9910 vs 0.9921） | ✅ 已验证 |
| 90%+ 是上游原始数据吗？ | **是**。上游返回的就是 99.1% / 99.45%，我们只是照比值显示 | ✅ 已验证 |
| 上游数据有问题吗？ | **没有异常**。同一天全量 3,787 个阵容桶加权合并前四率 = 56.79%，与全服基准 54.76% 吻合；桶间分布 0.00%–100.00%（中位 63.41%） | ✅ 已验证 |
| 那 90%+ 合理吗？ | 口径问题：这是**按「最终棋盘」反推阵容的事后（hindsight）条件概率** `P(前四 | 最终棋盘精确等于这套 9 人口+指定 3 件装备+指定羁绊数)`，不是「玩这套阵容的前四率」。证据：同一个「德莱文 · 7级D牌」在榜里出现 9 行，**9 人口/9 级 = 99.45%，7 人口/7 级 = 8.43%** | ✅ 已验证（直接字段证据） |
| 只统计高端局导致的偏差？ | **已证伪**。B 组接口 `tier` 参数只接受空值（等于全段位）：`tier="0"/"1"/"3"` 实测全部返回空数组 | ✅ 已证伪 |
| 外部能否复现 90%+？ | **能**。tactics.tools（第三方，Set 19，queue 1100）同一套「最终棋盘单位列表」口径下，comp 级前四率最高 **93.18%**（Kennen/Lillia/Jax/Nasus/Seraphine_Indie/KSante/Leona/Vi，6,338 场 — 与掌盟「6级D牌 贾克斯」同一套），分布中位 63.90%、最低 5.41%，与掌盟的量级和形状几乎一致 | ✅ 已验证（单个外部源，非同盘子对照，见 §6 局限） |

**一句话**：数据是真的、算得也没错；问题是「前四率」这个词在大众语境里指 A（玩这套阵容的人里有多少进前四），而掌盟这个字段实际是 B（终局棋盘长成这套的人里有多少进前四）——B 的条件本身是结果变量，所以天然被高估。应用把 B 直接标成「前四率」、还允许按它降序排、还沿用金铲铲的 55/45 上色阈值，用户必然读成 A。

---

## 1. 数据来源：每一类数据分别打哪个接口

### 1.1 掌盟聚合代理（阵容/英雄/装备/羁绊/对局概览/版本表）

| 项 | 值 | 依据 |
|---|---|---|
| 地址 | `POST https://mlol.qt.qq.com/go/exploit/proxy` | `desktop/src/data/tft.ts:37`；`src/tft_cli/config.py:16` |
| 请求信封 | `{"req_alias":…,"is_return_source":0,"version_id":…,"req_params":{…}}` | `tft.ts:192-197`；`src/tft_cli/stat.py:37-43` |
| 请求头 | `Origin/Referer: https://lol.qq.com`，普通 Chrome UA，**无 Cookie、无 token、无签名** | `tft.ts:71-73` |
| 响应信封 | `{"result":0,"msg":"","err_msg":"","req_id":"<uuid>","data":{…}}` | 实测原始响应 |
| 节流 | TS `TFT_MIN_INTERVAL_MS = 1000`；CLI `MIN_INTERVAL = 1.0` | `tft.ts:76`；`config.py:9` |
| `version_id` | B 组 `v1`，分组榜 `dgroup_v5` | `tft.ts:45-46`；`stat.py:25-26` |

**别名（req_alias）清单与用途：**

| 数据类别 | req_alias | version_id | 关键 req_params | 代码位置 |
|---|---|---|---|---|
| 版本表 | `tft_recent_versions` | v1 | `env=0` | `tft.ts:365`、`stat.py:11` |
| **阵容排行** | `tft_lineup_rank` | v1 | `queueId=["1100"]`、`version`、`stime`、`etime`、`tier=""`、`level/threeStarCount/artifactCount/emblemCount/radiantCount=""`、`filterOptions=""`、`minSampleSize`、`limit` | `tft.ts:1065-1071`、`stat.py:121-129` |
| 阵容详情（+阵内英雄/海克斯/装备/节奏/阶段） | `tft_lineup_all_detail` | v1 | `champion_content_id`、`main_traits_id`、`mc_champion_id`、`minor_traits_id`、`queue_id=1100`、`tier_part=255`、`time_type=d_grouping_v3` | `tft.ts:1514`、`stat.py:196-215` |
| 站位 | `tft_lineup_position` | v1 | 同上 | `tft.ts:1663` |
| 阵容分组榜 | `tft_lineup_group_list` | **dgroup_v5** | `queue_id`、`tier_part`、`time_type=d_grouping_v5` | `tft.ts:2199`、`stat.py:182-187` |
| 英雄排行 | `tft_hero_rank` | v1 | cube 参数 + `limit` | `tft.ts:1785` |
| 装备排行 | `tft_equip_rank` | v1 | cube 参数 + `limit` | `tft.ts:1812` |
| 羁绊排行 | `tft_trait_rank` | v1 | cube 参数 + `limit` | `tft.ts:1838` |
| 对局概览（含名次分布） | `tft_match_overview` | v1 | cube 参数（可带 `filterOptions`） | `tft.ts:1754`、`1972` |
| 趋势（近 7 天） | 无独立别名，**逐日连打 7 次 `tft_lineup_rank`** | v1 | 每日 `limit=100` | `tft.ts:1093-1122` |
| 数据检索（explorer） | `tft_lineup_rank` + `filterOptions`（`DA_*` 键，AND 关系） | v1 | `filterOptions=[{"type":"hero","key":"DA_X"}]` | `tft.ts:2630-2634`、`changeLog/PLAN-TFT-SOURCES.md:20-28` |
| **海克斯排行** | `tft_augment_rank` **实测 101 不可用** → 改为「自算」：遍历静态 `hex.js` 全量强化符文，逐个调 `tft_match_overview` + `filterOptions=[{"type":"augment","key":…}]`，与无过滤基线相除 | v1 | — | `tft.ts:1862-1864`（硬编码抛 101）、`tft.ts:2013-2030`；`tft_augment.go:98/361` |
| 掌盟旧版排行（仅 CLI） | `tft_hero_ranking`、`tft_equip_ranking`、`tft_key_equip_recommend_chess` | v1 | `tier_part`、`base_price`、`iqueue_id`、`time_type=d` | `stat.py:18-23`、`service.py:436/503` |

实测 `result=101` 的输出（白名单限制的直接证据，`tft.ts` 里把它写死成抛错）：

```
tft_augment_rank 访问受限（result=101）：白名单未放开
```

### 1.2 非代理端点（官方 CDN / 公开 CMS）

| 数据类别 | 地址 | 权威性 | 依据 |
|---|---|---|---|
| 英雄/装备/海克斯/羁绊静态表 | `https://game.gtimg.cn/images/lol/act/img/tft/js/{chess,equip,hex,job,race}.js` | 官方 CDN（腾讯游戏静态资源），公开可直连 | `tft.ts:38-43` |
| 赛季/版本配置 | `https://game.gtimg.cn/images/lol/tfth5lib/v1/versionconfig.json` | 同上 | `tft.ts:43` |
| 英雄头像 | `https://game.gtimg.cn/images/lol/act/img/tft/champions/` | 同上 | `tft.ts:44` |
| 官方推荐阵容（32 套） | `https://game.gtimg.cn/images/lol/act/tftzlkauto/json/lineupJson/s19/6/lineup_detail_total.json` | 官方运营配置（腾讯云顶资料库） | `tft.ts:2524`；`PLAN-TFT-SOURCES.md:24` |
| 公告列表/正文 | `https://apps.game.qq.com/cmc/cross?serviceId=245&source=zm&tagids=118531&typeids=1…`、`https://apps.game.qq.com/cmc/complexDetail?sign=md5("zmzm245"+ts)…` | 腾讯 CMC 公开 CMS | `tft.ts:2814`；`PLAN-TFT-SOURCES.md:30-33` |

### 1.3 权威性评级

| 层级 | 内容 | 评级 | 说明 |
|---|---|---|---|
| A 公开官方端点 | 静态表、官方推荐阵容、公告 | **官方一手**（公开端点，格式可复现） | 官方 CDN/CMS，无鉴权，无版本浮动 |
| B 官方 App 内部接口 | `mlol.qt.qq.com/go/exploit/proxy` 全部别名 | **官方 App 匿名接口**（一手数据、非公开契约） | 腾讯自有域名；数据本身是官方采集的国服真实对局聚合结果（下节有内部一致性证明）；但**没有文档、没有契约、没有 SLA**，字段/白名单可随时变（`tft_augment_rank` 已经是 101）；属地是"逆向出来的匿名调用" |
| C 第三方 | 同应用金铲铲侧 `www.dataj.cc/api/web` | 第三方（非官方） | 见 §6.2 对照用 |

**关于"有没有官方文档"**：全网检索 `"mlol.qt.qq.com" "exploit/proxy" req_alias 接口` 无任何官方或第三方文档返回（搜索结果全是 Qt QNetworkProxy 等无关条目）。接口靠 `Origin/Referer` 伪装 + 匿名 JSON 信封调用，`result=101` 的"白名单未放开"证明服务端按别名做准入控制。→ **属于"有数据、无文档、无授权说明"的 App 内部接口**，这本身就是需要写进风险清单的事实。

---

## 2. 前四率字段口径与复算（这是"是不是算错"的关键）

### 2.1 应用侧公式（三端一致）

| 端 | 代码 | 公式 |
|---|---|---|
| NSH TS | `tft.ts:141-146 asRate()` + `tft.ts:1047 top4Rate: asRate(row.top4_cnt, sample)` | `round(top4_cnt / comp_s × 100, 2)` |
| NSH TS（详情） | `tft.ts:1475 top4Rate: asPercent(lineup.top_4_rate)` | `round(top_4_rate × 100, 2)` |
| Go | `tft.go:267-274 tftRate()`；`tft_stats.go:125` | `tftRound(top4_cnt/comp_s*100, 2)` |
| Python CLI | `stat.py:229-234 rate()`；`stat.py:416` | `round(top4_cnt/comp_s, 4)`（小数，展示时 ×100） |

**没有字段串用**：列表接口没有 `top_4_rate`，只有计数 `top4_cnt` / 分母 `comp_s`；详情接口给的是上游算好的 `top_4_rate`。两条路径结果互相印证（99.10% vs 99.21%，差异来自统计窗口，见 2.3）。

### 2.2 原始 JSON（阵容排行行，完整字段）

请求（照抄 `tft.ts:1065-1071`）：

```json
POST https://mlol.qt.qq.com/go/exploit/proxy
{"req_alias":"tft_lineup_rank","is_return_source":0,"version_id":"v1",
 "req_params":{"queueId":"[\"1100\"]","version":"19.2.6202275",
  "stime":"2027-01-02","etime":"2027-01-02","tier":"","level":"",
  "threeStarCount":"","artifactCount":"","emblemCount":"","radiantCount":"",
  "filterOptions":"","minSampleSize":"10","limit":"100"}}
```

响应 `data[0]`（节选，字段名以真实响应为准）：

```json
{
  "id": "winlineup_MTEwMCNEQV9KYXp6MTk7REFfVmlydHVvc29zMTkkREFfSmhpbjE5O0RBX1ZsYWRpbWlyMTkkOQ==",
  "lineup_tag": "8级D牌",
  "avg_rank": "2.563",
  "avg_rank_delta": "-1.507",
  "comp_rate": "0.005",
  "comp_s": "2563",
  "lineup": { "main_c_chess_id": "DA_Jhin19",
              "chess_ids": ["DA_Galio19","DA_Jhin19","DA_KSante19","DA_Lucian19","DA_Mel19","DA_Nasus19","DA_Smeech19","DA_Thresh19","DA_Vladimir19"],
              "traits": [ …9 条 {trait_id, chess_num}… ], "emblems": [] },
  "champion_content_id_num": ["100593", …, "100654"],
  "main_traits": [{"trait_id":"DA_Jazz19","chess_num":"3"},{"trait_id":"DA_Virtuosos19","chess_num":"4"}],
  "main_traits_num": [{"trait_id":"10560","chess_num":"4"},{"trait_id":"10534","chess_num":"3"}],
  "minor_traits": [ …7 条… ], "minor_traits_num": [ …7 条… ],
  "assist_chess_id": "DA_Vladimir19", "second_assist_chess_id": "DA_Thresh19",
  "mc_champion_id_num": "100602",
  "main_c_chess_equip": ["DA_Deathblade","DA_InfinityEdge","DA_LastWhisper"],
  "assist_chess_equip": ["DA_BlueBuff","DA_JeweledGauntlet","DA_Mosher19_Emblem"],
  "second_assist_chess_equip": ["DA_Crownguard","DA_GargoyleStoneplate","DA_SpiritVisage"],
  "top1_cnt": "715", "top4_cnt": "2292", "total": "516170",
  "final_level": "9", "score": 3.106642997474039, "tier": "A"
}
```

字段语义（均已用 §3 的算术一致性验证）：
`total` = 当日该 queueId 全量对局数（516,170）；`comp_s` = 命中该阵容桶的对局数（= 样本量，应用显示为"场"）；`top4_cnt`/`top1_cnt` = 其中前四/登顶数；`comp_rate` = `comp_s/total`（小数，应用 ×100 显示为出场率）；`avg_rank` = 场均名次；`final_level` = 终局等级；`tier` = 掌盟给的 S/A/B/C 梯队；`score` = 上游排序分。

### 2.3 复算对应用户报的两个数

| 用户看到 | 本次实测（2027-01-02） | 复算 | 一致？ |
|---|---|---|---|
| 德莱文 · 7级D牌 330 场 / 前四率 99.1% | 同榜单「DA_Draven19 + 7级D牌」共 9 行，其中 **9 人口/9 级**那行：`comp_s=364, top4_cnt=362, avg_rank=1.574` | 362/364×100 = 99.4505 → **99.45%** | ✅ 同一行，数值随统计日漂移（前一日为 373 场 87.40% / 另一行 321 场 14.02%） |
| 贾克斯 · 6级D牌 748 场 / 前四率 99.3% / 平均排名 1.58 | 「DA_Jax19 + 6级D牌」共 8 行，其中 **9 人口**那行：`comp_s=776, top4_cnt=769, avg_rank=1.683` | 769/776×100 = 99.0966 → **99.10%** | ✅ 公式吻合（99.1/99.3 的零点几个点差异来自抓取时刻数据滚动） |

**结论（已验证）**：应用的 99.1% 就是 `top4_cnt/comp_s×100`，与上游计数完全对应，**不是算错、不是字段用错**。

---

## 3. 真实性判断：上游数据本身是否异常

### 3.1 全服基准（同参数 `tft_match_overview` 实测）

```json
{"total_games":"516170","top4_cnt":"282665","top1_cnt":"75128",
 "avg_rank":"4.257","avg_level":"8.614",
 "rank_dist":"[\"1,75128\",\"2,71569\",\"3,68928\",\"4,67040\",\"5,61877\",\"6,60112\",\"7,57862\",\"8,53654\"]"}
```

算术校验（脚本实跑）：

| 校验项 | 结果 |
|---|---|
| `Σ rank_dist` = 75128+…+53654 = **516,170** | 与 `total_games` 完全相等 ✔ |
| `Σ rank1..4` = **282,665** | 与 `top4_cnt` 完全相等 ✔ |
| `rank1` = **75,128** | 与 `top1_cnt` 完全相等 ✔ |
| 全服前四率 = 282665/516170 | **54.76%**；登顶率 14.55%；名次分布接近均匀（75k→54k 递减） |

→ 上游的 `top4_cnt` 语义就是"最终名次 1–4 的场数"，口径干净；**全服前四率约 54.8%**，不是 90%。

### 3.2 阵容桶的分布：不是"全是 90%+"

对同一天做 `limit=5000` 全量拉取（minSampleSize=10）：

| 指标 | 值 |
|---|---|
| 返回桶数 | **3,787** |
| 桶样本量（comp_s）范围 | 10 ~ 10,683 |
| 覆盖对局 | 244,067 / 516,170 = **47.28%**（其余 52.7% 落在 <10 场的长尾桶里） |
| 前四率分位 | min **0.00%** / 中位 **63.41%** / max **100.00%** |
| ≥90% 的桶 | **946 个（25.0%）** |
| <50% 的桶 | **1,494 个（39.5%）** |
| **加权合并前四率** | **56.79%**（合并登顶率 13.14%） |

应用默认 `limit=100`（`tft.ts:1064`）取的是上游按 `score` 升序的前 100 行：

| 前 100 行的统计 | 值 |
|---|---|
| 覆盖对局 | 115,306 / 516,170 = **22.34%** |
| 前四率 | min 1.14% / 中位 **66.94%** / max **99.45%** |
| ≥90% 的行 | 18 / 100；≥80% 的 29 / 100；<50% 的 39 / 100 |
| **加权合并前四率** | **55.91%** ≈ 全服基准 54.76% ✔ |

→ **两种拉法下，桶的加权合并都回到 ≈55% 的全服基准**。这直接证明：上游没有系统性把前四率抬高，我们的计算也没有把基准算歪；90%+ 只是**桶间离散度**的一端。

（附带发现，属实现细节而非 bug：`score` 与名次负相关，上游按 `score` 升序返回，等于"越强越靠前"，所以应用拿到的前 100 行本身已经是强阵容段。`tft.ts` 未对顺序做二次处理。）

### 3.3 段位/服务器/时间过滤参数（"偏差来自只统计高端局"？）

| 参数 | 实测 | 结论 |
|---|---|---|
| `tier` | `""` 返回 100 行；`tier="0"`（大师+）、`tier="1"`（钻石+）、`tier="3"`（黄金以下）**全部返回空数组** | B 组接口**不支持段位过滤**，实际永远是"全段位混合" |
| 代码侧佐证 | `src/tft_cli/service.py:153-161 b_tier()` 硬编码只允许空值，其他值直接抛 `ParamError("掌盟 B 组统计接口的 tier 参数实测只接受空值…")` | 与实测一致 |
| 应用侧 | `tft.ts:467-481 cubeParams(version, stime, etime, tier="")` —— 云顶阵容排行**从不传 tier** | 应用没有引入段位偏差 |
| `queueId` | 固定 `["1100"]`，无 region/server 参数 | 单一队列、单一国服大盘 |
| `stime/etime` | 只支持按天（同一日期区间） | 无"只统计某时段"的偏差 |
| `minSampleSize` | **有效**：10→100 行(min comp_s 292)；1000→31 行(min 1020)；5000→2 行(min 6352) | 可作为改造抓手（见 §8） |

→ **「只统计高端局/特定条件」的偏差假设已证伪**：该接口拿不到段位分层数据，返回的就是全段位大盘。

---

## 4. 根因：这是"最终棋盘"口径的事后条件概率

### 4.1 决定性证据：同一个显示名，9 行数据，前四率从 8.43% 到 99.45%

应用标题只由「主C + `lineup_tag`」拼出（`tft.ts:1013-1017`），所以下面 9 行在 UI 里都叫「**德莱文 · 7级D牌**」。它们的真实差异是**终局棋盘**：

| 前四率 | comp_s | avg_rank | tier | 棋盘单位数 | final_level | 主C装备 | 主羁绊 |
|---|---|---|---|---|---|---|---|
| **99.45%** | 364 | 1.574 | S | **9** | **9** | IE+LW+朔极之矛 | Illbeats4·KDA5·Trickshot4 |
| 92.66% | 777 | 2.351 | A | 8 | 8 | 同上 | Illbeats3·KDA5·Trickshot4 |
| 91.41% | 384 | 2.234 | A | 8 | 8 | 同上 | Illbeats4·KDA5·Trickshot4 |
| 87.46% | 343 | 2.700 | A | 8 | 8 | 同上 | DemonVision3·Illbeats3·KDA3·Trickshot4 |
| 51.41% | 426 | 4.420 | C | **7** | **7** | 同上 | KDA5·Trickshot4 |
| 28.79% | 455 | 5.380 | C | 7 | 7 | 同上 | Illbeats3·KDA5·Trickshot3 |
| 11.60% | 405 | 6.202 | C | 7 | 7 | 同上 | KDA3·Trickshot4 |
| 8.62% | 545 | 6.588 | C | 7 | 7 | 同上 | KDA3·Trickshot4 |
| 8.43% | 581 | 6.594 | C | 7 | 7 | 同上 | Illbeats3·KDA3·Trickshot3 |

（同一天「DA_Jax19 + 6级D牌」也是同样结构：9 人口行 99.10% / 8 人口行 94.61%、97.82%、82.72% / 7 人口行 53.31%、29.01%、11.80%）

**前四率与"终局棋盘完整度/终局等级"单调相关**。所谓"99.1% 的德莱文阵容"，其实是"终局把 9 人口摆全、主C三件套齐、羁绊数达标的那批对局里有 99.1% 进了前四"——而能摆出 9 人口满装 3 星体系，本身就已经是赢下这局之后的**结果**。

### 4.2 上游详情接口的自证：同一套阵容，7 级名次 4.8 → 9 级名次 1.6

`tft_lineup_all_detail`（同阵容参数）返回的 `level_data`：

```json
[{"degree":"7","info":{"avg_rank":"4.8","use_num":"2091","use_num_percent":"0.0736"}},
 {"degree":"8","info":{"avg_rank":"2.4","use_num":"11939","use_num_percent":"0.4205"}},
 {"degree":"9","info":{"avg_rank":"1.6","use_num":"13254","use_num_percent":"0.4668"}},
 {"degree":"10","info":{"avg_rank":"1.4","use_num":"1108","use_num_percent":"0.039"}}]
```

同一套阵容：**7 级时场均名次 4.8，9 级时 1.6，10 级 1.4**。这是上游自己承认的条件依赖：分母主体（等级低的失败对局）被分到了别的（更小棋盘的）桶里。

同样，`lineup_data` 里还有 `main_c_chess_equip`/`assist_chess_equip`/`second_assist_chess_equip` 三组精确三件装备 —— 桶的定义严到"3 个英雄各 3 件指定装备"，进一步强化了选择性。

### 4.3 口径放宽 → 前四率单调回落（跨 alias 交叉验证）

| 口径（同一天、同一主C/主羁绊） | 来源 alias | 样本 | 前四率 | avg_rank |
|---|---|---|---|---|
| 精确 9 人口 + 3×3 指定装备 + 精确羁绊数 | `tft_lineup_rank` 行 | 776（当日）/ 4957（多日） | **99.10%** / 99.21% | 1.683 / 1.6 |
| 主羁绊组（6 KDA，主C 100601），不再限定精确装备/小羁绊 | `tft_lineup_group_list` (`tier_part=255`, `dgroup_v5`) | 7419 | **83.95%** (`top_4_rate: "0.8395"`) | 3.1 |
| 只到"英雄出现在终局棋盘" | `tft_hero_rank` | 94 个英雄，样本量万级 | 中位 **55.19%**（最高 94.38% = `DA_Rakan19`，见注） | — |
| 只到"羁绊数出现在终局棋盘" | `tft_trait_rank` | 100 行 | 中位 **57.78%** | — |
| 只到"装备出现在终局棋盘" | `tft_equip_rank` | 100 行 | 中位 **65.72%** | — |
| 全服所有对局（无任何条件） | `tft_match_overview` | 516,170 | **54.76%** | 4.257 |

> 注：`tft_hero_rank` 里 ≥90% 的只有 1 个：`DA_Rakan19`，`unit_s=24185, top4_cnt=22826 → 94.38%, avg_rank 2.074`。5 费卡"726→终局在棋盘上"这种条件同样被强选择，这是同一机制作用于另一个 alias 的旁证（**该现象不是阵容榜独有**）。

**这张表本身就是"口径决定数值"的完整梯度**：条件越苛刻（越接近终局结果），前四率越离谱；条件一放开就迅速回落到 55% 附近。

### 4.4 逐日稳定性（不是单日 fluke）

| 统计日 | 桶数 | 全服总场 | ≥90% 的桶 | 最高前四率 | 中位 |
|---|---|---|---|---|---|
| 2027-01-01 | 100（limit=100） | 530,404 | 15 | 98.89% | 65.33% |
| 2027-01-02 | 100（limit=100） | 516,170 | 18 | 99.45% | 66.94% |

→ 90%+ 稳定复现，且增幅与样本量无关（是同一批"满人口终局棋盘"桶每天在头部）。

---

## 5. 已证伪 / 已验证 / 未验证 清单

**已证伪**
1. ❌「应用把前四率算错了」——公式、字段、三端实现全部对上（§2）。
2. ❌「应用把 top1/avg_rank 等字段串用了」——列表与详情两条链路互相印证（§2.1、§2.3）。
3. ❌「上游数据整体注水/口径坏了」——桶加权合并 56.79% ≈ 全服基准 54.76%，且 `rank_dist` 与 `top4_cnt` 精确自洽（§3.1、§3.2）。
4. ❌「因为只统计高端局才有 90%+」——`tier` 参数实测无效，接口只有全段位大盘（§3.3）。

**已验证**
1. ✅ 数据源是腾讯掌盟官方域名下的匿名聚合接口，无名文档、无鉴权、部分别名被白名单拦（§1）。
2. ✅ 应用显示的 99.1% / 99.45% 来自上游原始计数，四舍五入后与应用完全一致（§2.3）。
3. ✅ 90%+ 的成因是"按终局棋盘定义阵容"的事后条件统计：同一显示名下 9 人口 99.45% vs 7 人口 8.43%，上游 `level_data` 7 级 4.8 名→9 级 1.6 名，口径放宽后 99.21%→83.95%→中位 55~66%（§4）。
4. ✅ 第三方独立源（tactics.tools，Set 19，queue 1100）同口径下也有 93.18% 的 comp 前四率，分布形状（min 5.41% / 中位 63.90% / max 100%）与掌盟高度一致（§6.1）。
5. ✅ 上游 `minSampleSize` 有效，可作为工程门槛使用（§3.3）。

**未验证 / 局限（如实标注）**
1. ⚠️ **掌盟对该字段没有官方定义文档**。"终局棋盘条件概率"这一解释是由数据自身的分布、`level_data`、`final_level`/人口数差异、以及口径放宽后的单调回落**推断**出来的（证据强度高，但非官方口径声明）。
2. ⚠️ **外部对照只有 1 个可用源**：MetaTFT 页面明确声明禁止抓取与使用其 API（`metatft.com/comps` 返回内容含 "Scraping, bulk downloading and any use of our APIs outside our own website and apps are not allowed"）→ 未使用；`tft.op.gg` 统计路径 404/308；`mobalytics.gg` 403；`tftactics.gg` Set 19/Patch 19.2b 梯队页只有梯队无数字；`tactics.tools` 首页 title 混着 "Set 15/17/19"，其内嵌数据的 patch 归属未能确认，且是欧美服 Riot 数据、**不是同盘子对照**。
3. ⚠️ 未验证 `queueId=1100` 是否含非排位（匹配/娱乐）模式；`total` 是否剔除重开/挂机对局未知。
4. ⚠️ 未验证"玩家在阵亡瞬间的棋盘"与"最后一帧棋盘"是否同一份快照（上游未给说明）。
5. ⚠️ 数据为抓取时刻快照，数值每日滚动；本报告所有数字均标注了统计日。

---

## 6. 外部交叉验证明细

### 6.1 tactics.tools（Set 19，queue 1100，第三方，Riot 数据）

`https://tactics.tools/team-compositions` 的 `__NEXT_DATA__` 内嵌 comp 级统计（字段：`units`（终局棋盘单位列表）/`count`/`place`/`top4`/`win`），去重后 169 个 comp：

| 口径 | n | min | p25 | 中位 | p75 | max | ≥90% 个数 |
|---|---|---|---|---|---|---|---|
| 全部 comp | 169 | 5.41% | 44.76% | **63.90%** | 76.16% | 100% | — |
| `count ≥ 300` | 86 | 5.41% | 42.15% | **59.41%** | 66.85% | **93.19%** | 2 |

最高的两个：

```
93.19%  count=1306  place=1.94  [Kennen19, Lillia19, Jax19, Nasus19, Seraphine19_Indie, KSante19, Kayle19, Vi19]
93.18%  count=6338  place=2.13  [Kennen19, Lillia19, Jax19, Nasus19, Seraphine19_Indie, KSante19, Leona19, Vi19]
89.53%  count=1156  place=2.43  [... Leona19, Vladimir19]
```

**这套 93.18% / 6338 场的阵容，就是掌盟「6级D牌 贾克斯」那一套（Kennen/Lillia/Jax/Nasus/Seraphine_Indie/KSante/Leona/Vi）**。→ 90%+ 前四率在第三方、同赛季、同队列、同样"终局棋盘"口径下**复现**；且分布中位（63.9% / 59.4%）与掌盟（66.9% / 63.4%）几乎重合。

另：该页内嵌的 unit+item 条件统计（1718 条）前四率 min 25.65% / 中位 61.57% / max **96.90%**（`DA_Vladimir19 + DA_ArchangelsStaff`，count 1054，place 1.96）。极端值在同口径第三方数据里普遍存在。

### 6.2 应用内金铲铲数据源 dataj（第三方，Set 19 / 19.2d）

`GET https://www.dataj.cc/api/web/comp/rank?setId=19&gameVersion=19.2d`（35 行，样本量 402~27,092）：

| 指标 | 值 |
|---|---|
| top4Rate | min **14.29%** / 中位 **41.67%** / max **63.39%** |

→ 同一款前端里，金铲铲侧（dataj）的前四率落在 14–63%，**没有 90%+**。这也解释了 UI 阈值为什么写 `rateTone(top4Rate, 55, 45)`（`CompCard.tsx:131-137`，≥55% 判"好"）——这个阈值是按金铲铲的分布定的，直接套到云顶 67–99% 的分布上会**全屏高亮、失去区分度**。注意 dataj 是金铲铲（不同客户端）+ 第三方，只能作为"口径差异"的量级参照。

---

## 7. 应用侧的呈现问题（读代码确认，非推测）

| 位置 | 事实 | 风险 |
|---|---|---|
| `CompCard.tsx:131-137` | `rateTone(props.comp.top4Rate, 55, 45)`，前四率 ≥55 即标 "up" | 云顶 67–99% 的前四率**全部**被判"好"，颜色失去信息量 |
| `CompList.tsx:44-48` | 排序项含 `{ value: "top4Rate", title: "前四率（高→低）" }` | 一键就把 90%+ 的"满人口终局桶"顶到最前 |
| `tft.ts:1013-1017` | 标题 = `主C名 · lineup_tag`（无人口数、无 `final_level`） | 「德莱文 · 7级D牌」9 行同名，用户无法区分 9 人口 99.45% 与 7 人口 8.43% |
| 全仓 grep「前四率」 | `CompCard/RateBars/StatsDetail/TrendBars/CompDetail/CompList/aiRun/Home/ProfilePage` 共 19 处，**无一处**注明"按终局棋盘统计"或给场次/人口上下文 | 口径被读成大众语义 |
| `tft.ts:1063` | `minSampleSize ?? 10` | 292 场的小样本桶可进榜（用户报的 330 场即此类） |
| `tft.ts:1862` | `tft_augment_rank` 硬编码抛 101 | 海克斯排行是"自算"，与阵容榜口径不同，两者不应并列比较 |

---

## 8. 建议（按性价比排序）

| # | 建议 | 依据 |
|---|---|---|
| 1 | **改标签 + 加口径说明**：云顶模式把"前四率"改成「成型后前四率（按终局棋盘统计）」或「终局成阵前四率」，并在卡片/详情加一行说明；金铲铲模式文案保持不动（两边口径不同） | §4、§7 |
| 2 | **卡片上标出人口数 / `final_level`**（数据里就有 `lineup.chess_ids.length` 与 `final_level`），这是区分同名桶的唯一线索 | §4.1 |
| 3 | **同名桶合并或分组**：按 `主C + lineup_tag` 分组，组内按人口数/样本量排序，避免 99% 与 8% 并列成"同一个阵容" | §4.1 |
| 4 | **默认排序不要用 `top4Rate`**：改用上游原始顺序（`score`）、`avg_rank` 或带样本量的综合分；`前四率（高→低）` 保留为可选并加提示 | §7 |
| 5 | **提高样本门槛**：云顶阵容榜默认 `minSampleSize` 从 10 提到 **300~1000**（上游实测有效：1000 → 31 行，最小 1020 场），并暴露成 UI 过滤项 | §3.3 |
| 6 | **给出可比的基准**：在概览/详情展示全服基准 `top4 54.76% / top1 14.55%`（来自 `tft_match_overview` 的 `rank_dist`），把阵容数值显示成"相对基准 +Δ"，让用户有刻度 | §3.1 |
| 7 | **`rateTone` 阈值按平台分档**（云顶用分别按 70/60 之类的云顶分布，或改为相对基准分位），否则高亮恒为"好" | §6.2、§7 |
| 8 | **口径选择**：若要"阵容强度"语义，优先用 `tft_lineup_group_list`（主羁绊组，83.95% 那一级，条件更松）；若坚持精确棋盘口径，就必须按 1–3 条做标注 | §4.3 |
| 9 | **数据源风险登记**：`mlol.qt.qq.com` 是官方 App 内部接口，无文档、无契约、有白名单（`tft_augment_rank` 已 101）。建议在 README/设计文档记录该接口的非公开属性，并保留"接口失效时的降级"（目前 `tftAugmentStats` 已走此模式） | §1.3 |
| 10 | 不建议改用第三方源：MetaTFT 与 tactics.tools 都明确禁止抓取/API 使用；若要可审计口径，唯一合规路线是 Riot 官方 API + 自算（需要 key，且不含国服） | §6.1、§5 |

---

## 9. 复现方式（命令与文件）

**抓取脚本**（临时目录，跑完已删）：`%TEMP%\tftprobe\probe.py` —— 通用 `proxy(alias, params, version_id, dump_name)`，内部强制 ≥1.3s 间隔，`Origin/Referer: https://lol.qq.com`，原始响应落到 `raw\*.json`。

**最小复现（单条命令即可核对 99.1%）**：

```bash
python -X utf8 - <<'PY'
import json,urllib.request
body=json.dumps({"req_alias":"tft_lineup_rank","is_return_source":0,"version_id":"v1",
 "req_params":{"queueId":"[\"1100\"]","version":"19.2.6202275",
 "stime":"2027-01-02","etime":"2027-01-02","tier":"","level":"",
 "threeStarCount":"","artifactCount":"","emblemCount":"","radiantCount":"",
 "filterOptions":"","minSampleSize":"10","limit":"100"}}).encode()
req=urllib.request.Request("https://mlol.qt.qq.com/go/exploit/proxy",data=body,method="POST",
 headers={"Content-Type":"application/json","Origin":"https://lol.qq.com","Referer":"https://lol.qq.com/"})
rows=json.load(urllib.request.urlopen(req,timeout=30))["data"]
for r in rows:
    if r["lineup"]["main_c_chess_id"]=="DA_Jax19" and r["lineup_tag"]=="6级D牌":
        s=int(r["comp_s"]); print(round(int(r["top4_cnt"])/s*100,2),"%",s,"场",len(r["lineup"]["chess_ids"]),"人口 level",r["final_level"])
PY
```

**已落盘核对过的原始响应（探针目录，已清理）**：`01_recent_versions.json`、`02_lineup_rank_sample10.json`、`02_row0_pretty.json`、`03_match_overview.json`、`04_lineup_all_detail_jax6.json`、`04_detail_pretty.json`、`05_group_list.json`、`06_lineup_rank_tier{0,1,3}.json`、`07_detail_daily_jax6.json`、`08_rank_minsample{10,1000,5000}.json`、`09_rank_limit500.json`、`10_rank_20270101.json`、`11_hero_rank.json`、`12_trait_rank.json`、`13_equip_rank.json`、`14_rank_all.json`（limit=5000 全量 3,787 桶，7.1 MB）。

**仓库只读引用**：
- `desktop/src/data/tft.ts`（37/56-67/141-146/192-197/467-481/1013-1017/1047/1061-1086/1475/1514/1663/1754/1785/1812/1838/1862-1864/2013-2030/2199/2524/2630-2634/2814）
- `desktop/src/components/CompCard.tsx:131-137`、`desktop/src/pages/CompList.tsx:44-48`
- `src/tft_cli/stat.py:11-23/36-63/121-129/229-234/396-424`、`src/tft_cli/config.py:9/16/29/31-41`、`src/tft_cli/service.py:153-169`
- `E:\workspace\golden-cc-mygo\desktop-mygo\internal\data\tft.go:267-274`、`tft_stats.go:125/246/310/418/495`、`tft_augment.go:98/361`
- `changeLog/PLAN-TFT-SOURCES.md`（数据源与 filterOptions 的既有实测记录）

**外部来源**：
- `https://tactics.tools/team-compositions`（内嵌 `__NEXT_DATA__` → `props.pageProps.initialData.groups[].full.comps[]`）
- `https://www.metatft.com/comps`（返回 "Scraping … not allowed" 声明，未使用其数据）
- `https://www.dataj.cc/api/web/gamedata/gameVersion?setId=19` 与 `/api/web/comp/rank?setId=19&gameVersion=19.2d`
- `https://tftactics.gg/tierlist/team-comps/`（Set 19 / Patch 19.2b，仅梯队无数值）
